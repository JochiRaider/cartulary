# Report builder authoring libraries tracker

Plan written 2026-12-26 on `main` at `dbc05f8d8`; G-11 to G-14 were added
the same day with `main` at `e36ebde4d`. WS-0, the baseline, ran the same
day at `c113eaef6`, and section 3.3 holds its results.

Every step of the plan's order is done since 2026-12-30: the last
workstream, WS-13, is on `main` as `ebf8431dc`, and the closing
validation, WS-V, passed on that commit (section 12). The whole release
check passed the same day on `8bfda7936`, `main`'s newest commit then.
Section 8.3 lists what stands beside the order: small pieces, and what
waits on the maintainer. On 2026-12-31 one workstream was added: WS-22
builds AL-17, which replaces ELK, whose license the maintainer does not
admit. It is built, commit `9e45b686f`, and on `main` since that day.

Built in the worktree `.claude/worktrees/rb-authoring-ws0` and on `main`
since 2026-12-27, through the merge commit `0ce536b91` (section 12):

- WS-1, diagram colors: `0fba5600a` (G-1).
- WS-2, ribbon icons: `eb6a79c08` (G-2).
- WS-5, bar, line and pie charts of AL-2: `5cb651729` (G-5).
- WS-12, the further diagram types of AL-8: `ecfbc60d2` (G-12).
- WS-4, the notices: `a7926e039` for the reporting runtime and the web
  client, `b98cc5a7b` for the Go binaries of AL-11, with `gcc-16-base`
  pinned (G-4).
- WS-6, the forty diagram icons of AL-3: `baf9fa7de` (G-6).
- WS-7, the diagram text field of AL-4 and AL-4a on CodeMirror 6:
  `cd4625356` (G-7).
- WS-14, the marked changes of AL-10 on `diff` 9.0.0: `bce2e1ee6` (G-14).
- Q-9, the system package pin at the snapshot of 2026-12-27: `4e8261186`.

With these every build the adopted units open is done. The Mermaid patch
gained one hunk (D-17).

WS-3, the five deck fonts and the rule that variation selectors are not
drawn (G-3), is on `main` since 2026-12-27, by fast-forward from
`a95e59b84`: commit `6f2cee4e3` of the worktree branch
`rb-authoring-ws3-symbols-font`, and above it the commit that records
the adoption of AL-1a and AL-12 (sections 7.11, 7.12 and 12).

Specification: AL-2, AL-3, AL-4, AL-4a, AL-8, AL-10 and AL-11 are adopted.
They are applied as Report Composition 2.7.0 to 2.9.0, Design 0.19.0 and
0.19.1, three passages of Core 04 and one requirement of the Testing
Harness NLSpec, with their Appendix J records (sections 7 and 7.10). They
were committed on `main` on 2026-12-27, in the commit that added this
tracker to the repository (section 12). Part AL-1b of AL-1 was adopted
later that day and is applied to the Testing Harness NLSpec with its
Appendix J record, committed on `main` the same day (sections 7.11 and
12). Part AL-1a and unit AL-12 were adopted after WS-3 was built and are
applied as the font manifest digest of the Testing Harness NLSpec and as
Report Composition 2.10.0, with one Appendix J record, committed on
`main` the same day (section 12). `main`'s product meets that text
since WS-3 merged.

Decided by the maintainer on 2026-12-27: the notices cover everything
that ships, and the `elkjs` text ships with a legal reading still owed
(Q-5); the renderer stays on `pdf-lib` 1.17.1, so G-11 is declined (Q-6);
the Go license texts ship as files in the image (Q-7); `gcc-16-base` is
pinned (Q-8); the system package pin moved (Q-9).

AL-9, the table in slide text, was adopted on 2026-12-29 in all three
parts, as Report Composition 2.14.0, Design 0.29.0 and two passages of
Core 04, with one Appendix J record (section 7.19). Q-17, whether
`prosemirror-tables` is authorized, was answered the same day: yes
(D-101). WS-13 was built and merged into `main` on 2026-12-30
(section 12).

Q-16, whether the editor library of WS-10 is authorized, was answered
on 2026-12-29: yes, seven packages of ProseMirror (D-92). Q-15, which tokenizer colors a code
block, was answered on 2026-12-29: the slide kit's own readers, and Shiki
is not added (F-109, D-81). Q-4 was answered on 2026-12-28: colored
code, then visual text editing, then tables (D-79). Its first unit,
AL-6, was adopted on 2026-12-29 in parts AL-6a and AL-6b, with two
sentences corrected, as Report Composition 2.12.0 and Design 0.25.1
(D-82, section 7.17), and is committed on `main` as `e6ffef900`. WS-9
built it on 2026-12-29: the slide kit reads a code block itself, in
one pass, and draws each token in one of six inks (G-9, F-111, D-83 to
D-88, K-72). It is on `main` since the merge `46999753b` of the same
day, so `main`'s product meets the unit (section 12). The second unit,
AL-7, was adopted the same day in all three parts, as Report
Composition 2.13.0 and Design 0.26.0, and is committed on `main` with
this tracker (section 7.18): a typed character stays a character, the
builder's commands give text its forms, and the ribbon holds the text
tools (F-112 to F-114, D-89, K-74). A prototype
of the editor in scratch space, 2026-12-29, drew every tried text where
the slide kit draws it, and AL-7b's sentence was redrafted for the
lines a document cannot hold (F-115 to F-118, D-90, D-91; K-73 is
closed). WS-10 built the editor on 2026-12-29 in the worktree (F-119 to
F-125, D-93 to D-98), and it is on `main` since the merge of the same
day, so `main`'s product meets AL-7 (section 12).
Q-13, which WS-15
raised, was answered on
2026-12-28: the server labels every file of the web build with its
digest, and a browser checks before it uses a kept copy. The Core
requirement for it, unit AL-14, was adopted the same day in both parts
as Core 01 REQ-01-722 and Core 04 AC-703, and is committed on `main`
(section 7.15). WS-16 built it on 2026-12-28, and it is on `main` since
the merge `6a1bcda09` of the same day, so `main`'s product meets the
requirement. Its measurements say what
the check costs on a slow link (F-77 to F-83, D-62 to D-64, K-49 and
K-54 to K-58). K-54 was answered on 2026-12-28: the maintainer chose to
examine an offer of HTTP/2 by the server, and to leave the fonts as
they are. The examination is F-84 to F-89. Its unit, AL-15, was adopted
on 2026-12-28 in both parts as Core 04 REQ-04-177 and AC-704, with
three passages corrected by the recheck made before it was applied
(section 7.16, F-91, F-92, D-69), and is committed on `main`. WS-17
built it on 2026-12-28: the listener offers HTTP/2 and closes idle
connections (F-93 to
F-96, D-70, D-71, K-59, K-62 to K-64). The build raised Q-14: what the
WebSocket route answers to a request that arrives over HTTP/2. It was
answered on 2026-12-28: a plain `400` from the WebSocket transport,
with no unit (F-97, D-72). WS-18 built it the same day (F-98, D-73,
K-65). Both are on `main` since the merge `c8e96db84` of the same
day, so `main`'s product meets the requirement. K-63 asked whether
the release smokes hold on it, and was answered on 2026-12-28: the
three smoke rows, run once. They failed before any server started,
on a second file that WS-8 left behind: the release package tool
copies a contract deck under its old name, so the release smokes
fail on `main` since WS-8's merge (F-99, D-74, K-66). The repair,
three lines in the tool and the render probe, is commit `a5c1cbc95`,
on `main` by fast-forward the same day. On its tree the three smoke
rows pass, with the packaged image behind the HTTP/2 listener (F-100,
D-75, K-67). The whole release check passed on 2026-12-30. K-67 was
answered on 2026-12-28: the tool's own test, which every `make ci`
runs, is to perform the fixture copy. WS-19 built that on 2026-12-28:
the copy is one function that the test runs, and the two staged files
have fixed names that carry no version (F-102, D-77). It is commit
`c309dd686`, on `main` by fast-forward the same day, with K-58's
one-word repair above it (`cfe4d69c0`, F-104). K-65 was answered the
same day: the WebSocket wrapper's row is to move into `make check`,
as WS-20 (F-103, D-78). WS-20 built it on 2026-12-28 in the worktree
and committed it on its branch on 2026-12-29 (`a09138b64`, F-105), and
`main` was fast-forwarded to that commit the same day. A
browser row of Recovery failed on `main` from
WS-8's merge until 2026-12-28, in a fixture this plan did not update
(F-90, K-61). The repair is commit `af5eb6585` (D-68), on `main` by
fast-forward the same day; the row passes on that commit's tree, run
in the worktree.
Q-1 and Q-2 were
answered on 2026-12-28: slide text is stored as a tree, and no deck is
converted or deleted, because none exists outside tests. WS-8 built
that (`8a5920047`). Its unit AL-5 was adopted the same day and is on
`main` as commit `c21a987b4`: Report Composition 2.11.0, one sentence
and one clause of Core 04, one glossary cell and its Appendix J record
(sections 7.14 and 12). WS-8 and WS-15 reached `main` on 2026-12-28 in
the merge `5efa0f2a4`, so `main`'s product meets that text (G-8, F-73
to F-76, D-53 to D-61, K-50 to K-53).
Q-3, Q-10 and Q-11 were answered on 2026-12-27: the deck fonts
gain four Noto fonts and a closing face, the kit draws without
variation selectors, and the five files join the runtime's one font
set, so generated reports draw with them too (F-56, F-57, F-59, G-3).
AL-1b is adopted and applied (section 7.11). WS-3 is built, and raised
Q-12, answered on 2026-12-27: the builder page sends the diagram frame
its fonts by message. That is a step of its own, WS-15, and it waits on
the Core 04 unit AL-13, adopted, applied and committed on `main` the
same day (F-68, sections 7.13 and 8). WS-15 is built (`f2e547249`)
and on `main` since the merge `5efa0f2a4` of 2026-12-28 (G-3, F-70
to F-72, D-49 to D-52). Q-13 asked how a
browser's kept copy of the frame document and of a font file is
replaced after an upgrade (F-71); its answer is above.

This tracker plans thirteen improvements to the report builder and one to
the renderer that prints its decks. Ten come from a library survey of
2026-12-26, whose report the maintainer passed to this session, and from a
check of that report against the code and the adopted text. G-11 to G-14
and the tools named in G-4 come from a second search for libraries on the
same day, and the maintainer asked for each to be added.
Section 3 records what was checked. Section 4 holds the findings and
section 5 one entry per gap. Each entry gives the remediation, the areas it
changes, the rationale, the long-term benefit, the compatibility and
migration impact, the risk of leaving it, and the criteria that prove it
done. Section 6 holds the decisions, section 7 the specification units,
section 8 the workstreams, and sections 9 to 11 the rules, risks and the
items considered and not planned. Section 12 is the ledger.

## 1. Scope

In scope, in the order of work:

1. **G-1. Diagram colors.** Uncolored flowchart boxes draw in Mermaid's
   default lavender.
2. **G-2. Ribbon icons.** The builder's ribbon is words only, although the
   client's icon family is installed.
3. **G-3. Symbols in the deck font.** The survey reports that ✓, ✗ and ⚠
   print as empty boxes in a PDF.
4. **G-4. Third-party notices.** No license notice for an npm package or a
   Go module ships with the product.
5. **G-5. Charts.** The pinned Mermaid draws bar, line and pie charts; the
   deck refuses those types.
6. **G-6. Icons in diagrams.** The deck refuses every icon, so an attack map
   is boxes of text only.
7. **G-7. The diagram text editor.** Mermaid text is typed in a plain box
   with no line numbers, no mark at the failing line and no suggestions.
8. **G-8. The stored form of slide text.** The text format has no way to
   hold a literal pair of `*` or of backticks, and text copied from the
   incident is not protected from it.
9. **G-9. Colored code.** A code block cannot name its language and prints
   in one color.
10. **G-10. Visual text editing.** Slide text is typed as Markdown source,
    with no format controls.
11. **G-11. The renderer's PDF library.** The renderer reads and rewrites
    every exported PDF with `pdf-lib` 1.17.1, whose last release was in
    November 2021. Declined on 2026-12-27 (Q-6): the renderer stays on it.
12. **G-12. Further diagram types.** The pinned Mermaid also holds a
    quadrant chart, a Sankey diagram and a fishbone diagram; the deck
    refuses all three.
13. **G-13. Tables in slide text.** Slide text has no table.
14. **G-14. Marked changes.** Where the analyst picks between two versions
    of a text, nothing marks what differs.

Six of these add a library: CodeMirror 6 (G-7), Shiki (G-9), ProseMirror
(G-10), the Noto Sans Symbols 2 font (G-3), `prosemirror-tables` (G-13) and
`diff` (G-14). G-6 adds icon data as a development dependency, and G-4
adds one build tool, `go-licenses`; WS-0 ruled out the other it tried
(D-14). G-11 would have replaced one library with its maintained fork,
`@cantoo/pdf-lib`; it is declined (Q-6). The others add none.

G-11 to G-14 are numbered as they were added, not in the order of work.
G-12 follows G-5 and G-6, and G-13 follows G-10. G-14 needs only WS-0, WS-4
and its unit.

G-11 is not builder work. The renderer also prints Reporting's generated
reports, and Reporting owns its installation and pins (Composition NLSpec
§1). It needed none of the others. The maintainer declined it on
2026-12-27 (Q-6), and WS-11 is not planned.

Out of scope: every item of section 11, fonts for further scripts and
emoji, and charts that read their numbers from the incident.

## 2. Authority and working rules

- Adopted NLSpecs govern ([Core 00 precedence](../spec/00_document_set_status_and_precedence.md)).
  Adopted text changes only when the maintainer adopts a unit by name. An
  adoption is recorded in Appendix J (§J.1 paragraph, §J.2 row) and in
  section 12.
- Units are named AL-n and are drafted in this tracker under section 7,
  each as proposed text. Before a unit is offered, every requirement it
  cites is read whole with its criteria, and a Design draft is rechecked
  against Design §2.1 and §12.1.
- A migration needs the maintainer's explicit authorization. G-8 is the only
  gap that might need one (Q-2).
- A dependency is added with an exact version in the package that imports
  it, and the lockfile is regenerated with `make frontend-lockfile-update`.
  `pnpm-lock.yaml` is never edited by hand.
- Never hand-edit generated outputs. Update the authored inputs and run
  `make generate`.
- Tests never read `docs/`.
- Each workstream runs the smallest rows that cover it, found with
  `make task-guide OWNER=<owner-id>`, and proves each new test with a
  mutation run. One `make check` closes the effort (WS-V).
- A workstream that changes how a slide is drawn takes the visual baseline
  first, including the explicit-only visual rows, and refreshes goldens
  under the [maintenance guide](../guides/cartulary_visual_golden_maintenance.md).
- No source edits while a harness run is in flight; Markdown edits are fine.
- Nothing is committed or pushed unless the maintainer asks.
- **Update this tracker after completing each workstream and before starting
  the next.** Record the status (TODO, DOING, BLOCKED, DONE, DROPPED), the
  checks run and their results, and any decision taken.
- If the code contradicts this file, trust the code and correct this file.

Identifiers: findings F-n, gaps G-n, decisions Q-n, decisions settled by
recommendation D-n, specification units AL-n, workstreams WS-n, risks K-n.

## 3. Baseline and method

### 3.1 Method

The baseline was read on 2026-12-26 from the working tree: searches of
tracked files, the files named below, and the installed packages under
`node_modules/.pnpm`. Nothing was built, run or exported for it. WS-0 then
measured what that reading left open. Four kinds of statement are kept
apart:

- **Read** means the code or the adopted text was read at the place named.
- **Survey** means the library survey reported it and this session did not
  measure it again. The survey states that it checked licenses in the npm
  registry and measured compressed download sizes in a scratch folder.
- **Registry** means this session read it on 2026-12-26 from the npm
  registry, from the GitHub advisory database, or from a package's
  published files, unpacked in a scratch folder and not run.
- **Measured** means WS-0 ran it on 2026-12-26 at `c113eaef6`. Section 3.3
  gives each result and how it was taken.

### 3.2 Facts

| Subject | Fact | Kind | Where |
| --- | --- | --- | --- |
| Composition NLSpec | Version 2.6.1. Text is §8, diagrams are §9. | Read | `docs/report-composition-nlspec.md` |
| Slide text | A text block's body is `markdown`, a `block_text` of 0 to 5,000 scalar values, in the deck document `cartulary.report_composition.v2`. | Read | NLSpec Table 7-F1, line 427 |
| Slide text | One parser and one drawing function serve the builder and the renderer. | Read | `packages/slide-kit/src/text.ts:68`, `:151`, `:273` |
| Slide text | Any two `*` on a line draw the text between them as emphasis, and any two backticks as code. No character is an escape. | Read | `text.ts:80-100` |
| Slide text | Text copied from a record is put into the Markdown unchanged apart from control characters. | Read | `apps/web/src/reportBuilder/drawer/recordInsertion.ts:58-93` |
| Slide text | A text block is edited in a plain text box that holds the Markdown source. | Read | `apps/web/src/reportBuilder/editor/SlideEditor.tsx:1323-1350` |
| Code blocks | A code block opens only at a line that is exactly three backticks. It is drawn as one `pre` element of text. | Read | `text.ts:42`, `:162`, `:286-289` |
| Mermaid text | The diagram's text is a plain text box in the drawer. The failing line is already computed and is shown in a sentence under the box. | Read | `editor/DiagramEditor.tsx:143`, `view/diagramErrorLine.ts` |
| Ribbon | A ribbon button draws its label only. No file under `apps/web/src/reportBuilder` imports the icon module. WS-2 changes this on its branch (G-2). | Read | `editor/ToolButton.tsx:21-30`, `editor/canvasToolbar.tsx:243-304` |
| Icon family | `lucide-react` 1.18.0, ISC. One module may import it, and a lint rule holds that. | Read | `apps/web/src/shared/controls/icons.tsx`, `tools/frontend_import_boundaries.json:162` |
| Diagram types | Five types are allowed. The slide kit and the diagram frame both hold the list. | Read | REQ-RC-110, `packages/slide-kit/src/diagram-checks.ts:44-61`, `apps/web/vite.config.ts:42-48` |
| Mermaid | 12.2.0, MIT, with a local patch. Its build holds `xychartDiagram` and `pieDiagram` chunks. | Read | `pnpm-workspace.yaml:6-7`, `node_modules/.pnpm/mermaid@12.2.0*` |
| Mermaid icons | An icon is drawn from a pack the host registers: inline data, or a loader the host writes. Mermaid's build holds no icon download address. A name with no pack draws a placeholder. | Read | Mermaid `src/rendering-util/icons.ts` in the installed build |
| Diagram frame | The builder draws diagrams in a sandboxed frame whose policy allows no network source. The frame holds the five types' chunks and four Liberation Sans faces as inline data. | Read | `apps/web/vite.config.ts:17-34`, `:114-122`, `internal/platform/httpapi/httpapi.go:28-35` |
| Diagram colors | The deck profile uses Mermaid's `default` theme and sets no box fill or border. It does set sequence participants to `#f4f4f5` on `#52525b`. | Read | `packages/slide-kit/src/mermaid-profile.ts:65-91` |
| Deck fonts | Liberation Sans and Liberation Mono, six files. The builder loads them by address, the renderer from its runtime, the frame inline. | Read | `packages/slide-kit/src/fonts.ts`, `view/slideViewContext.ts:44`, `packages/report-renderer/src/deck-page.ts:53` |
| Font pins | The font manifest's digest is pinned in the visual renderer profile, in the Testing Harness NLSpec's sentence on that profile, and in the renderer installation, which checks `runtime/fonts/` against it. | Read | `tools/frontend_visual_renderer_profile.json:9`, `internal/platform/renderprocess/installation_linux.go:223` |
| Font notice | The font notice says the bundle leaves out Noto script packs on purpose, since no profile declares those scripts. | Read | `apps/web/public/assets/fonts/NOTICE.fonts.md` |
| Missing symbols | A deck exported through the installed renderer with the product's font configuration prints the missing-glyph box for 37 of 71 symbols tried, ✓, ✗ and ⚠ among them. With the host's fonts in reach the same deck prints none. | Measured | Section 3.3, item 3 |
| Harness fonts | The harness's browser installation adds further font families, so a page there can fall back to a font the product runtime may not hold. | Read | `tools/harness/browser/playwright-install.sh:16-26` |
| Shiki | 4.5.0, MIT, is in the lockfile, and no workspace package declares it. It has a synchronous highlighter, a JavaScript regex engine, and grammars for PowerShell, Kusto, Splunk, log files, shell, JSON and SQL. | Read | `node_modules/.pnpm/@shikijs+core@4.5.0`, `@shikijs+langs@4.5.0` |
| Editor libraries | No ProseMirror or CodeMirror package is in the lockfile. | Read | `pnpm-lock.yaml` |
| Slide kit imports | A lint rule keeps UI frameworks, Slidev, Node builtins and network packages out of the slide kit; hosts supply Mermaid. | Read | `tools/frontend_import_boundaries.json`, rule `frontend-slide-kit-runtime-dependency-boundary` |
| Typing measure | The timed criterion AC-693 marks an accepted key in the canvas text box, and its code takes a text box element. | Read | `editor/typingAcknowledgement.ts`, Core 04 `perf.report_builder_typing_ack.v1` |
| Undo | Ctrl+Z inside a text field is left to the field. Elsewhere it is the deck's undo. | Read | `apps/web/src/reportBuilder/deck/OpenDeck.tsx:1206-1219` |
| Tests | Seven files name the canvas text box's test ID and six the Mermaid text box's. | Read | `git grep` for `canvas-text-editor` and `diagram-text` |
| Shell policy | The search found a content security policy only on the diagram frame and on stored downloads. | Read | `git grep` over `internal`, `cmd`, `deploy`, `apps/web` |
| License inventory | A release producer writes an SBOM and a license report. It flags weak-copyleft licenses and licenses that need a notice. The report written on 2026-12-26 holds 231 Go modules, 9 workspace packages, 8 fonts and 2 container images, and no third-party npm package. | Read, Measured | TH-HARNESS-REQ-817, `tools/release-evidence/generate-sbom-license-evidence.mjs:245-260`, `:418`; section 3.3, item 13 |
| Notices | The tracked tree holds the project's `LICENSE` and the fonts' notice and license files. It holds no notice file for npm packages or Go modules. | Read | `git ls-files` |
| Bundled licenses | `elkjs` 0.9.3 is EPL-2.0 and `dompurify` is MPL-2.0 or Apache-2.0. React, Mermaid, KaTeX and Cytoscape are MIT; `d3` and `lucide-react` are ISC. | Read | `package.json` of each installed package |
| Library sizes | Minified and gzipped, each bundled alone: ProseMirror 68 KB, CodeMirror 6 113 KB, Shiki with seven languages 77 KB. Noto Sans Symbols 2 is 672 KB as a hinted TrueType file and 304 KB gzipped. The survey gave 64 KB, 112 KB, 80 KB and 368 KB. | Measured | Section 3.3, items 3 and 6 |
| Library licenses | Every ProseMirror, CodeMirror 6 and Shiki package tried is MIT, holds its license file and declares no install script. Noto Sans Symbols 2 is OFL-1.1. | Registry, Measured | Section 3.3, item 6 |
| PDF library | `pdf-lib` 1.17.1, MIT, is a dependency of the renderer and a development dependency of the web client. Five renderer files and two e2e support files import it. | Read | `packages/report-renderer/package.json:14`, `apps/web/package.json:29`, `git grep` |
| PDF library use | The renderer rewrites each PDF Chromium prints: it checks the page count, sets or removes the dates, sets the file identifier and saves without object streams. For a deck it loads the saved bytes again and refuses a forbidden name. One function serves decks and one Reporting's generated reports. | Read | `packages/report-renderer/src/pdf.ts:22`, `:89`, `:139` |
| PDF library name | `pdf-lib` is one of six required package names in the installation manifest contract, in the server's installation check and its test, and in the pin registry. Two release-evidence test fixtures list it. The search found the name in no adopted document. | Read | `contracts/reporting/runtime-installation.v1.schema.json:74-81`, `internal/platform/renderprocess/installation_linux.go:139-146`, `tools/toolchain_pins.json:342-349`, `git grep` |
| Server's PDF check | The server reads a deck export with a reader of its own, refuses the same names, and refuses object streams and encryption. It does not use the renderer's library. | Read | `internal/modules/reportcomposition/deckpdf/deckpdf.go:1-33` |
| Toolchain snapshot | Reporting binds the renderer's packages through the lockfile's digest and the package store's digest. Its table names the Slidev, Mermaid and Chromium versions and no PDF library. | Read | Reporting REQ-RPT-097, Table 20-A |
| Image | The image copies the renderer installation beside the server, so the manifest and the check that reads it ship together. | Read | `deploy/mvp/Containerfile:9` |
| `pdf-lib` releases | 85 releases from 2017. The last three are 1.16.0 of 2021-01-27, 1.17.0 of 2021-10-16 and 1.17.1 of 2021-11-06. The advisory database lists no advisory for it. | Registry | npm registry, GitHub advisory database |
| Fork | `@cantoo/pdf-lib` 2.11.1, MIT, published 2026-09-15, with 122 releases from 2021 and its license file in the package. It depends on `culori`, `fflate`, `node-html-better-parser` and `tslib`, each by an open range, and on the peer `html-entities`. The lockfile holds only `tslib` of these. The advisory database lists no advisory for it. | Registry, Read | npm registry, GitHub advisory database, `pnpm-lock.yaml` |
| Fork interface | Its declarations hold every member the renderer and the e2e support use, and the load and save options the renderer passes. It adds the load options `password`, `forIncrementalUpdate`, `warnOnInvalidObjects` and `preserveXFA`, and the save option `rewrite`. WS-0 ran it: section 3.3, item 11. | Registry | The published package's `cjs/api/PDFDocumentOptions.d.ts` and each member's declaration |
| Second fork | `@pdfme/pdf-lib` 6.2.8, MIT, published 2026-10-21. Its package was not read. | Registry | npm registry |
| Further diagram types | The pinned Mermaid's build holds chunks for the quadrant chart, the Sankey diagram and the fishbone diagram, detected as `quadrantChart`, `sankey` and `ishikawa`. Each parses in its own chunk. The chunks are 34 KB, 24 KB and 18 KB minified, or 10 KB, 9 KB and 7 KB gzipped, shared chunks not counted. | Read | `node_modules/.pnpm/mermaid@12.2.0*`, `dist/chunks/mermaid.esm.min/` |
| Further diagram types | The quadrant drawer appends `g`, `rect`, `line`, `circle` and `text`. The fishbone drawer appends `defs`, `marker`, `g`, `line`, `path`, `text` and `tspan`. The Sankey drawer also appends `linearGradient` and `stop` when its link color is `gradient`, which is Mermaid's default, and gives each link a blend style. | Read | The same chunks and Mermaid's default configuration |
| Passive SVG | The conversion's element list holds no gradient, and Table 9-B refuses every `url()` value but a reference to a marker in the same SVG. | Read | `packages/slide-kit/src/passive-svg.ts:58-73`, Composition NLSpec Table 9-B |
| Frame chunks | The frame build keeps a diagram chunk only when its name is in one list, and fails when a listed name matches no chunk. | Read | `apps/web/vite.config.ts:42-83` |
| Text forms | The text format has paragraphs, bold, italic, code, code blocks, two kinds of list and line breaks. It has no table, and the slide kit draws none. | Read | REQ-RC-100, `packages/slide-kit/src/text.ts`, `slide.ts` |
| Changed records | The menu names a changed record with its text now, cut to 60 characters. A change holds the record, its kind, that text and whether `Update` is offered. `Update` gives a text block the text the Incident panel would insert for the record now. | Read | `editor/ChangedMenu.tsx:27-30`, `deck/recordChecks.ts:114-121`, REQ-RC-106 |
| Conflicted slides | The conflict view draws this browser's version and the saved version side by side, each with one action, and marks no difference. Design requires the two versions at one scale and the two actions. | Read | `deck/ConflictView.tsx`, Design §13.2, REQ-RC-141 |
| Table library | `prosemirror-tables` 1.8.5, MIT, published 2025-12-24, with 78 releases from 2017. Its five dependencies are ProseMirror packages. | Registry | npm registry |
| Comparison library | `diff` 9.0.0, BSD-3-Clause, published 2026-04-13, with no dependencies. Versions 10.0.0 and 10.0.1 were published on 2026-12-23. | Registry | npm registry |
| Notice tools | `rollup-plugin-license` 3.8.0, MIT, published 2026-12-19. It declares Rollup as a peer, works through the `renderChunk` and `generateBundle` hooks, and has eight dependencies, `lodash` and `moment` among them. `go-licenses` 2.0.1, Apache-2.0, tagged 2025-09-08. WS-0 ran both: section 3.3, item 13. | Registry | npm registry, the plugin's published `dist/index.js`, the Go module proxy, the GitHub repository record |
| Bundler | The web build bundles with Rolldown, and no Rollup package is installed. | Read | `apps/web/vite.config.ts:95`, `node_modules/.pnpm` |
| Go tool pins | Go tools are pinned by module path and version in one object: sqlc, goose, staticcheck, govulncheck, gosec, cyclonedx-gomod and syft. | Read | `tools/toolchain_pins.json:20-28` |

### 3.3 WS-0 results

WS-0 ran on 2026-12-26 with `main` at `c113eaef6`, three commits after the
facts above were read. One of those commits changed three builder files:
`view/slideViewController.ts`, its test and `view/README.md`. Rows and the
web build ran through `make test-slice` in a separate worktree at that
commit, `.claude/worktrees/rb-authoring-ws0`, so that no run shared files
with the session working in the main checkout. Everything else ran in a
scratch folder outside the tree, with the worktree's Node, Vite and pinned
Chromium and with the renderer installation the baseline run built. No
tracked file changed. The scratch folder is not kept, so the figures here
are the record. A KB is 1,000 bytes. Run times were taken beside another
session's run and are not a timing baseline.

- **Item 1, rows.** `OWNER=module.reportcomposition` selects 98 rows in 32
  units, and all passed (run `rb-ws0-owner-20261226a`). The owner has 104
  rows: 17 Go, 61 Vitest and 26 Playwright. Six are explicit-only: five
  visual rows and one measurement row. The five visual rows and the visual
  fixture registry row passed (`rb-ws0-visual-20261226a`). Ten
  `module.reporting` renderer rows, the `package.ui` selector row and two
  `harness.browser` rows passed in three further runs. No row came from a
  cache. Two rows were not run. The typing measurement row,
  `module.reportcomposition.measurement.report_builder_typing_ack`, needs a
  quiet host, and WS-10 takes it at its start. The Recovery browser row
  that reopens a deck is left to WS-V.
- **Item 2, sizes today.** Raw and gzipped: the entry chunk 700,289 and
  181,757 bytes; the chunk that holds the builder 389,735 and 120,740; the
  diagram frame document 5,935,721 and 2,155,205. The 18 script files of
  the build are 6,928,911 and 1,214,404 bytes together, and its 56 font
  files 5,969,533 bytes.
- **Item 3, symbols.** A scratch deck with 71 symbols in five groups was
  exported through the installed deck stage with the product's font
  configuration. Its PDF embeds Liberation Sans, its bold face and
  Liberation Mono, and draws the missing-glyph box 43 times: for 37
  symbols in body text, and for ✓, ✗ and ⚠ again in a bold title and in a
  code block. The 37 are all fifteen marks tried (✓ ✔ ✗ ✘ ⚠ ☑ ☐ ☒ ★ ☆ ⚑ ⚡
  ☠ ⛔ ℹ), all twelve emoji, six arrows (⇒ ⇐ ➜ ➔ ↳ ⟶) and four shapes (◆ ◇
  ▶ ◀). The same deck exported with the host's fonts in reach draws no
  box: three other families fill in. Noto Sans Symbols 2 v2.008, OFL-1.1,
  holds 25 of the 37. It lacks ⇒ ⇐ ↳ ⟶, which Noto Sans Math holds
  (991 KB); ⚑, which Noto Sans Symbols holds (227 KB); and ℹ ✅ ❌ 🔑 🔥 🚩
  📧, which the monochrome Noto Emoji holds (1,983 KB). Its hinted TrueType
  file is 672 KB, 304 KB gzipped; the full build is 1,233 KB.
- **Item 4, charts.** `xychart-beta`, `xychart`, `pie` and `pie showData`
  are accepted, and each drew under the deck profile with no request and
  no console error. All convert to passive SVG, to the same bytes in two
  drawings. The pie chart is admitted. The bar and line chart is refused
  at admission: its text carries `dominant-baseline="text-before-edge"`,
  a value the admission's keyword list in `admit-svg.ts` lacks. Reporting
  Table 24-E already allows the attribute with such a value, so no SVG
  allowance is needed. Chart text is drawn at Mermaid's 14, 16 and 20 px.
- **Item 5, icons.** A flowchart with three icons (server, user, mail)
  from an inline pack built from the client's icon family drew under ELK
  and under the placed layout, with no request. Both drawings convert, are
  admitted with their nested `svg` elements, and are byte-identical in two
  drawings. Printed by the installed browser, the icons are vector paths:
  184 and 186 curve operators against none in the same chart without
  icons, and no raster image. The PDF was read by its operators and not
  looked at, since the host has no PDF rasterizer. A name with no
  registered pack draws a `?` in Arial.
- **Item 6, candidates.** Each bundled alone and minified, raw and
  gzipped: the ProseMirror editor (nine packages and their three
  dependencies) 220,875 and 67,876 bytes; CodeMirror 6 (six packages and
  their dependencies) 356,528 and 113,377; Shiki 4.5.0 with seven
  languages and one theme 275,641 and 76,697. All are MIT, each package
  holds its license file, and none declares an install script. Together
  they are 258 KB gzipped, about twice the builder's chunk. The seven
  grammars of D-5 hold 446 patterns, and all compile under the JavaScript
  regex engine in its strict mode; a sample of each language tokenizes.
  The registry's latest Shiki is 4.8.2; the lockfile holds 4.5.0.
- **Item 7, what ships.** The built browser bundle keeps no license
  comment of any package and holds no notice file but the fonts'. The
  renderer installation holds a license file for 640 of its 706 packages
  and for its browser. It holds none for its Node binary or for the twelve
  font files in `runtime/fonts`. Sixty-six modules are linked into the
  three binaries, 64 of them third-party; each has a license file in the
  module cache, and the image copies none of them.
- **Item 8, jsdom.** A ProseMirror view, a table in one and a CodeMirror
  view each mount in jsdom 26.1.0, and the test library's keyboard changes
  the document at every step tried: text, Enter, Backspace, Ctrl+B, a
  list from `- `, Ctrl+Z, Tab between cells, and a marked error range.
  Typed `*a*` stays three characters. Without help the editors throw 25
  errors from layout calls jsdom lacks; with `Range.getClientRects`,
  `Range.getBoundingClientRect` and `Document.elementFromPoint` stubbed
  they throw none. `user.type` clicks first, which puts the caret at the
  start, so a test sets the caret through the editor and then uses
  `user.keyboard`.
- **Item 9, `markdown`.** The builder's areas name it on 238 lines of 60
  files: 78 lines in 19 product source files, 137 in 32 test and
  test-support files, 19 in the six fixture decks, two in the OpenAPI
  document and two in generated code. Some of the product lines are about
  Reporting's Markdown source and not the deck's field. The server holds
  the field in `document.go:59`, `document_decode.go:215-220` and
  `document_limits.go:13` and `:85`; the slide kit in `document.ts` and
  `slide.ts:241`.
- **Item 10, font files.** No tool writes the font manifest or the font
  notice. Both are authored files, and the font bundle check
  (`tools/harness/static-analysis/font-bundle-check-cli.mjs`) requires of
  each family an OFL-1.1 license, a license file, a `SOURCE.json` and the
  size and digest of each file. The deck font reaches the two drawings by
  two routes. The builder serves six vendored files; the renderer's
  runtime build copies twelve files from the pinned Ubuntu package
  `fonts-liberation` (`tools/report-renderer/build-runtime.mjs:200-205`).
  The five files compared are the same bytes.
- **Item 11, PDF libraries.** The renderer's five PDF tests and the e2e
  support's five pass against `@cantoo/pdf-lib` 2.11.1 with only the
  import name changed, as they do against 1.17.1. Five prints kept before
  normalization (three fixture decks in steps mode, the symbols deck and
  a three-page generated report) were normalized by each library. Each
  pair has the same length and differs in one byte: the fork keeps the
  header Chromium wrote, `%PDF-1.4`, where 1.17.1 writes `%PDF-1.7`. Page
  and object counts agree and neither output holds a forbidden name. The
  server's reader admits every deck output of the fork with the same page
  count. The fork's added options default to off. No tracked file is a
  PDF and no test pins a PDF's digest; tests and fixtures write
  `%PDF-1.7` only in synthetic files of their own. The fork brings
  `culori` 4.0.2, `fflate` 0.8.4, `node-html-better-parser` 1.5.9 and
  `html-entities` 2.6.0, all MIT with license files, and `tslib` 2.9.1,
  0BSD. These runs used Vitest and `go test` directly, not harness rows.
- **Item 12, further types.** The quadrant chart and the fishbone
  (`ishikawa-beta` and `ishikawa`) draw, convert, are admitted and are
  byte-identical in two drawings. The Sankey (`sankey-beta` and `sankey`)
  fails the conversion under its default link color, on the gradient
  elements. With `linkColor` set to `source`, `target` or a fixed color it
  converts and is admitted, and the passive bytes are the same in two
  drawings although Mermaid's own output differs between them. The
  conversion drops the links' `mix-blend-mode: multiply`.
- **Item 13, notice tools.** `rollup-plugin-license` 3.8.0 runs under the
  web build's bundler. For the application bundle it names the eight
  packages whose modules the bundle holds, each with its license text, and
  writes the same 12,921 bytes in two builds. For the diagram frame it
  names one package, `mermaid` (F-17). `go-licenses` 2.0.1 is not in the
  project's module cache, so installing it needed the network. Installed,
  it runs with `GOPROXY=off`: it names all 64 third-party modules in 83
  rows (Apache-2.0 45, BSD-3-Clause 25, MIT 11, BSD-2-Clause 1, ISC 1),
  saves 74 license and notice files, and writes the same bytes twice. Its
  versions agree with the release license report for 64 of 64 modules.
  The report holds no npm package to compare (F-16).
- **Item 14, tables and comparison.** `prosemirror-tables` 1.8.5, MIT,
  adds 27,449 bytes raw and 8,310 gzipped to the ProseMirror editor.
  `diff` 9.0.0, BSD-3-Clause, is 8,278 and 3,041 bytes. Both hold their
  license file. Typing into a cell, Tab to the next cell and adding a row
  work in jsdom, with item 8's stubs.

## 4. Findings

Each finding is classed as a defect (the product does something wrong
today), a limit (the adopted text forbids something useful) or a usability
gap.

- **F-1. Uncolored boxes are lavender.** Usability gap. The deck profile
  leaves box colors to Mermaid's `default` theme. A box the analyst has
  colored uses the deck palette, so one drawing mixes two color systems.
  WS-1 found Mermaid's colors in all five allowed types, not only in boxes
  (G-1).
- **F-2. The ribbon is words only.** Usability gap. Design §13.2 requires the
  builder to use the shell's iconography, and Design §3.10 allows an icon
  beside or in place of a label. The builder draws none.
- **F-3. Symbols are missing from the deck fonts.** Defect, measured. The
  deck declares only the Liberation faces, and the renderer draws with the
  fonts of its own runtime, which holds those faces and no other. Of 71
  symbols tried, 37 print as the missing-glyph box, ✓, ✗ and ⚠ among them.
  In the builder the analyst's machine can supply a fallback, so the canvas
  and the PDF differ, against RC-AC-BUILDER-001: with the host's fonts in
  reach the same deck printed no box.
- **F-4. No third-party notice ships.** Defect of packaging, measured. The
  built browser bundle keeps no license text of any npm package, and the
  image copies the three binaries with no license file for the 64
  third-party Go modules linked into them. The renderer installation holds
  a license file for its browser and for 640 of its 706 packages, and none
  for its Node binary or its twelve font files. `elkjs` is EPL-2.0, which
  asks for more than a notice, and REQ-RC-115 requires ELK.
- **F-5. Charts are refused.** Limit. REQ-RC-110 allows five types and says
  that adding a type is a revision with a test diagram. The pinned Mermaid
  already holds the two chart types. WS-0 drew both: each converts to
  passive SVG, the pie chart is admitted, and the bar and line chart is
  refused at admission for one attribute value that the adopted table
  already allows.
- **F-6. Icons are refused for a reason that does not hold here.** Limit.
  Table 9-A refuses a box's `icon` because "Mermaid fetches the icon while
  drawing". As read in its build, the pinned Mermaid fetches nothing: it
  draws an icon from a pack the host registered, and with inline data no
  loader runs. WS-0 ran it: a flowchart with three icons from an inline
  pack drew under both layouts with no request, converted and was
  admitted.
- **F-7. The diagram text box gives no help where the analyst types.**
  Usability gap. The builder knows the failing line, the refused construct
  and the first line the drawing editor cannot read, and shows each as a
  sentence under the box.
- **F-8. The text format cannot hold literal marks.** Defect. `del *.log
  *.tmp` draws as `del .log .tmp` with `.log` in italics, and both `*` are
  lost. Text copied from an event's synopsis or a note's title is drawn the
  same way, so an incident record can change shape on the slide. No escape
  exists, so the analyst cannot repair it.
- **F-9. Code prints in one color.** Usability gap. A fence with a language
  word after it is not a fence today, so the analyst who types one sees the
  backticks on the slide.
- **F-10. Slide text is typed as source.** Usability gap. Design §13.2
  requires text to be edited in place; the place holds the Markdown source,
  not the text as it prints, and the badge, swatch and strip forms of
  REQ-RC-102 must be typed from memory.
- **F-11. An editor library meets four existing contracts.** Constraint. The
  typing measure of AC-693 reads a text box element. Undo inside a field is
  the field's own. Unit rows drive the two boxes through jsdom, which has no
  layout. The selector contract lint and the production dead-code pass bind
  every new test ID and export. WS-0 found that jsdom drives both editors
  once three layout calls are stubbed.
- **F-12. The renderer's PDF library has had no release for five years.**
  Maintenance risk. The renderer gives `pdf-lib` every PDF Chromium prints
  and relies on its reading for the page count and, for a deck, for the
  forbidden names. Nothing is known to be wrong today: no advisory is
  published against it, its input is Chromium's own output, and the server
  checks a deck's PDF again with a reader of its own. The exposure is a
  later Chromium whose output the frozen library refuses or reads wrongly.
  Exports would then fail, or the renderer's check would pass over an
  object it did not see, and nobody upstream would fix either. WS-0 ran
  the maintained fork over the same prints: its output differs from
  today's in one byte.
- **F-13. Three more diagram types are held and refused.** Limit. The
  pinned Mermaid holds a quadrant chart, a Sankey diagram and a fishbone
  diagram, and REQ-RC-110 allows none. As read in their chunks, the
  quadrant and fishbone drawers append only elements the passive
  conversion already takes. The Sankey drawer appends a gradient for each
  link unless its link color is set otherwise. WS-0 drew all three: the
  quadrant chart and the fishbone are admitted as they are, and the Sankey
  under any link color but the default.
- **F-14. Slide text has no table.** Limit. REQ-RC-100 lists the forms of
  text and a table is not among them, so lines that look like one are
  shown as the characters typed.
- **F-15. A choice between two versions shows no difference.** Usability
  gap. `Update` replaces a text block's copy with the record's text now,
  the analyst's own edits to it included, and the menu shows 60 characters
  of the new text and nothing of what would go. A conflicted slide shows
  two drawings side by side with no mark on what differs. REQ-RC-141 says
  nothing is dropped without the analyst seeing it; today they see it only
  by comparing two pictures.
- **F-16. The release license report names no npm package.** Defect in the
  release producer, found by WS-0. It is outside this plan's gaps, and
  G-4's comparison depends on it. The producer walks the output of `pnpm
  list --recursive --depth Infinity --json` and skips an entry that has no
  `name`. Under pnpm 10.33.0 a dependency entry carries `from` and no
  `name`, so the walk records the nine workspace packages and none of the
  553 package versions below them. The report and the SBOM written on
  2026-12-26 hold no React, Mermaid, `elkjs` or `pdf-lib`. The producer's
  code was read and its listing command was run; the producer itself was
  not.
- **F-17. A bundler cannot see what Mermaid holds.** Constraint, found by
  WS-0. The pinned Mermaid's distributed files import no package by name:
  its 23 dependencies, `elkjs`, `dompurify` and `d3` among them, are
  already merged into its own files. A tool that reads the bundler's
  module list therefore names one package, `mermaid`, for the diagram
  frame.
- **F-18. A label is not always drawn as typed.** Looseness in adopted
  text against the pinned Mermaid, found by WS-S. It is outside this
  plan's units and is reported, not changed. REQ-RC-112 and Core 04
  AC-680 say that HTML tags in a label are drawn as the characters typed
  and that a `<br>` breaks a line, for each allowed type. In scratch
  drawings under the deck profile, a flowchart or state label that is
  only a script tag is drawn empty and an image tag loses its handler
  attribute, and a Gantt chart draws `<br>` as typed. In every type
  nothing ran, no element was made from a label and no request started,
  so what the two clauses protect holds; their words are wider than the
  drawing. The five types of AL-2 and AL-8 fall in the same range, and
  `<br>` breaks a line in none of them (sections 7.2 and 7.5). The
  drawings were read by their text and not looked at.
- **F-19. A failed export names a construct by its raw name.** Usability
  gap, found by WS-5; it predates this plan and is not changed. The
  builder's drawer says "The diagram uses xychart_values, which slides do
  not draw." for a chart past its bound, as it does for the eighteen
  earlier names (`drawer/exportRuns.ts`). The builder's own sentence for
  the same construct, "A bar and line chart plots at most 400 values.",
  is in `editor/diagramFaults.ts`. RC-FIX-125 asks only that the failed
  export name the construct, which it does.
- **F-20. Two lists hold the construct names.** Constraint, found by WS-5.
  The Go export stage keeps its own copy of the slide kit's list, and a
  name it lacks fails an export as `render_failed`. No contract joins the
  two. A Go test now holds all twenty names; a name added to the kit alone
  is not caught by it.
- **F-21. The pie's parser is a language server library.** Constraint,
  found by WS-5. The five earlier types and the bar and line chart are
  read by parsers inside their own chunks. The pie is read by Mermaid's Langium parser, which serves twelve
  grammars and brings 1.2 MB of source, 684 KB in the built frame. It
  holds the method name `telemetry/event`, which the telemetry conformance
  check refuses in a built bundle (D-17). The quadrant chart, the Sankey
  and the fishbone of G-12 do not use it.
- **F-22. Mermaid draws some chart text wrongly instead of failing.**
  Defect in the pinned Mermaid, found by WS-5's browser rows. It writes
  `NaN` for a category without a value and a negative length for a bar
  before the start of its axis; the kit refuses both (D-16), and the
  analyst reads only "The diagram could not be laid out." A sentence that
  names the cause would need a reason or construct the adopted text does
  not have. Four more things are drawn as Mermaid draws them, and the
  guide says so: several `bar` statements lie one over another; without a
  range the axis starts at the smallest value, whose bar then has no
  length; a bar past the far end of a range runs out of the plot; and the
  percentages of thin neighboring slices overlap.
- **F-23. The affected selection for `check` holds no browser row.**
  Process, found by WS-5. `AFFECTED=check` chose 1,719 rows for the chart
  change and none of the builder's 27 browser rows: 21 have the placement
  `full` and six run only when named. WS-2 ran that selection, the accessibility row and the visual
  rows, and left one browser row failing: the drafted-map row compares
  two boxes' edges exactly, and at the slide scale the ribbon's second
  row produces they differ by a rounding of that scale. WS-5 gave the
  comparison one layout unit of slack. That WS-2 is the cause is a
  reading of the figures, since the row was not rerun at WS-2's commit:
  it passed at WS-0, WS-5 changes no layout, and the entries' right edge
  equals the body's to two decimals. Section 9 now requires the owner's
  rows.
- **F-24. The PDF alignment measure read a curve's edge as a shift.**
  Defect in test support, found by the first pie in a PDF row. Where a
  curve's edge crossed a tile's corner, the tile held two part-covered
  pixels, and sliding one picture two pixels along the edge fitted them
  better by a few grey levels; the measure reported a 2 px shift for a
  page that sits at 0, 0. A tile is now placed beyond the tolerance only
  when that fits it better than every nearer place by a whole pixel of
  ink. The rows that compare the six shared decks use the same measure
  and pass.
- **F-25. Mermaid draws every Sankey at one size.** Defect in the pinned
  Mermaid, found by WS-12's edge probe. A Sankey is 600 by 400 whatever it
  holds. With its values shown, each node after a column's first stands
  27 px below the one before, so a column of sixteen or more leaves its
  nodes no height. A rounding below zero is then written as a negative
  height, which a browser reports as an error. The kit sizes each Sankey
  by its columns (D-18).
- **F-26. Mermaid writes `NaN` for Sankey values it cannot scale.** Defect
  in the pinned Mermaid, same probe. A value below zero, a word in place
  of a number, rows whose values are all zero, and values beyond what its
  arithmetic holds each end as `translate(0,NaN)`, which a browser reports
  and does not draw. Mermaid reads a value with `parseFloat`, so `12k` is
  12. The kit refuses the four before Mermaid draws (D-19), and the
  analyst reads "The diagram could not be laid out", as for F-22.
- **F-27. A Sankey's colors go by node name.** Constraint, found by WS-12.
  Mermaid colors nodes from a ten-color scale of its own unless its
  settings give each node's name a color, and it draws a link as a
  gradient unless told otherwise. The names are known only once the text
  is parsed, so for a Sankey the drawer sets Mermaid's settings a second
  time, from the parsed text. Those settings keep no member named
  `__proto__`: a node of that name took the text color and its link was
  not drawn. The kit refuses that text (D-19). Names that only resemble
  it, `__x`, `constructor` and `prototype` among them, are colored as any
  other.
- **F-28. A fishbone's layout and its text disagree on size.** Defect in
  the pinned Mermaid, found by looking at the first drawing. The layout
  spaces lines for 16 px while the text takes the theme's font size,
  23 px in the deck, so causes ran into each other. The profile sets a
  fishbone's text to 16 px.
- **F-29. Two notes on `<br>` in these types were wrong.** Correction to
  section 7.5 and to G-12's draft note, found by WS-12's probes. In a
  fishbone `<br>` breaks a line; the notes said it was dropped or broke
  none. In a quadrant chart it is drawn as typed in the title and in a
  quoted name, and an unquoted axis, field or point name that holds it
  does not parse; the note said only that it was drawn as typed. The
  Sankey draws it as typed, as noted. No adopted sentence rests on the
  notes: REQ-RC-112 keeps `<br>` a line break where Mermaid makes it one.
  Both notes are corrected in place, and the guide gives the behaviors.
- **F-30. What these three types draw as Mermaid draws them.** Recorded by
  WS-12 for the guide, as F-22 was for charts.
  - Sankey: a name holds printable ASCII only, so one with an accented
    letter does not parse. A name passes through Mermaid's sanitizer, so
    `a<b` is drawn as `a` (F-18). Labels are Mermaid's fixed 14 px.
  - Quadrant chart: an axis, field or point name with brackets, a colon
    or `@` parses only in double quotes, and a quoted title shows its
    quotes. A point's name is drawn under the point and can run over a
    field's name. A point with a large radius is drawn over its own name.
  - Fishbone: a first cause is drawn on one line in a box as wide as its
    words. A long effect widens the head until it covers the cause drawn
    nearest to it.
- **F-31. The 66 renderer packages without a license file were two
  groups of 33.** Found by WS-4. Thirty-three are published with their
  license in a Markdown file, `LICENSE.md` for 32 and `license.markdown`
  for one, and the installation build left every Markdown file out.
  `elkjs`, `pdf-lib` and `vite` are among them. Admission refuses a
  Markdown name (Core 04 REQ-04-046c), so the text is installed under
  its plain name. The other 33 are published with no license text at
  all: 21 `@unocss/*` packages and `unocss`, three `@iconify-json/*`,
  two `@fix-webm-duration/*`, `@oxc-parser/binding-linux-x64-gnu`,
  `@rolldown/binding-linux-x64-gnu`, `@polka/url`, `sirv`, `https` and
  `isarray`. Each declares a license in its manifest and gives no text.
- **F-32. WS-0 did not count the runtime's system files.** The
  installation holds files of 40 pinned Ubuntu packages: 50 libraries,
  the loader, `bwrap` and the fonts. None came with its copyright file.
  Thirty-seven packages hold their own. `libatomic1`, `libgcc-s1` and
  `libstdc++6` link theirs to `gcc-16-base`, which was not pinned. It
  is pinned since 2026-12-27 (Q-8), and all 41 packages have a text.
- **F-33. The release packager leaves out a notice file over 1 MiB and
  says nothing.** `tools/release-evidence/package-release.mjs` reads
  each notice file of an image into a 1 MiB buffer and skips one that
  overflows it. Chromium's `LICENSE.headless_shell` is 2,257,005 bytes,
  so it is in the image and not among the release archive's notices. No
  adopted text was found for the limit. It is older than this plan and
  not changed by it (K-27).
- **F-34. The image holds four Go binaries, not three.** The reporting
  runtime's sandbox launcher, `bin/cartulary-render-sandbox` in the
  installation, is built from this repository with `golang.org/x/sys`
  and `golang.org/x/text`. The binaries' own build information names 64
  third-party modules across the four: 64 in the server and 63 in each
  of migrate and operator. This was read from the migrate and operator
  binaries, the harness build of the server and the launcher.
- **F-35. Neither tool of D-14 fits the Go half.** `go-licenses` names
  no Go standard library: its WS-0 report has 83 rows and none for the
  distribution, so it fails D-14's own rule that a tool names every
  package the build holds. The release license report gives a Go module
  a version and no license, so G-4's comparison has nothing to compare.
- **F-36. Adopted text fixes what the image is made from.**
  TH-HARNESS-REQ-884: "The application image is a function of its
  inputs: the image file, the three binaries, the reporting-runtime
  installation and the build's fixed options." License texts of the Go
  modules, as files in the image, are none of these. The reporting
  runtime and the web client need no such change: one is the
  installation and the other is inside the server binary.
- **F-37. Smaller things WS-4 met.**
  - The image holds no copy of Cartulary's own `LICENSE`. That is
    outside this plan, which covers third-party notices.
  - The web notices list more than the client holds. A dependency of a
    bundled package is listed whether or not its code is bundled, since
    nothing says which of Mermaid's merged dependencies a file holds.
  - `khroma` declares no license in its manifest and is published with
    a license text; its entry says "not declared" and carries the text.
  - The preview server answers a missing asset path with the
    application's page and status 200, so a test of a served file has
    to check its type or content.
  - No screen of the product links to the notices text. A link is a
    Design matter and is not planned here.
- **F-38. The pinned system packages are behind their updates.** Found
  while pinning `gcc-16-base` (Q-8). The pin takes every package from
  one archive snapshot, 2026-12-02. Against the archive's signed index
  of 2026-12-27, 18 of the 40 packages pinned before this step have a
  newer build, 11 of them from the security pocket: `libc6` and
  `libc6-dev`, `libstdc++6`, `libgcc-s1`, `libatomic1`, `libexpat1`,
  `libdbus-1-3`, `libasound2t64`, `libblkid1`, `libmount1` and `libxi6`.
  Six were already behind on the snapshot's own day. What the updates
  fix was not read then; F-53 holds the reading of 2026-12-27. Files of
  these packages ship in the reporting runtime, where Chromium runs on
  them. TH-HARNESS-REQ-886: "A newer set of builds is a change of the
  pin, reviewed like any other." When found, the plan did not move the
  pin; Q-9 moved it on 2026-12-27 (K-29).
- **F-39. The renderer row reuses a pass when only the installation's
  build tool changes.** `module.reporting.integration.renderer_slidev`
  is the row that reads the installation's files. With one line of
  `tools/report-renderer/build-runtime.mjs` changed, the build
  operation made a different installation and the row's unit reported a
  cache hit. `make test-affected` for that file alone lists 44 units
  and not this one. Two mutations passed that way and failed with
  `CARTULARY_HARNESS_CACHE_MODE=off`. The key is harness work outside
  this plan and is not changed (K-30).
- **F-40. Smaller things the Go half met.**
  - `node --test` on the producer tests' file fails two tests where
    they try a failed cleanup, in the committed code too. The
    registered row passes. Mutations were therefore judged by comparing
    a direct run's outcome with a saved one, and one was repeated
    through the row.
  - The release package was built twice from one tree, by
    `make package-release` and by `make package-inspect`. A check run
    between them rebuilt the migrate binary: the same size and build
    information, and 4,020 differing bytes. The image's key holds the
    binaries, so the two images differ. Their license files are the
    same bytes. Why the two builds differ was not looked into.
  - The name rule for a Go module's texts leaves out a Go source file,
    because `license.go` is an ordinary file name (D-24). The
    installation's rule for an npm package has no such exception and
    was not changed. One installed package, `cytoscape`, has such a
    file, `license-update.mjs`, beside its real `LICENSE`, so nothing
    is miscounted today.

- **F-41. Mermaid applies a box's form late.** In the pinned Mermaid's
  grammar, a box's `@{ }` form inside an `&` list takes effect only after
  the next box of the list is read, and the last box's at the list's
  end. Where one box has two forms, or a form and a bracket label, in
  one list, the label it shows depends on that order. The flowchart
  reader follows the order: 300 generated charts with forms read as
  Mermaid reads them. The writer puts a form on a line of its own when
  it rewrites a list in a way that would change what the form does.
  Measured with the parser on the way:
  - A form without `label` drops a label equal to the box's ID, so
    `a@{ icon: "deck:server" }` shows the icon and no text.
  - `icon:"deck:server"`, with no space after the colon, parses and
    gives no icon.
  - These do not parse: `a @{`, brackets or a class after a form, two
    forms in a row, a comment after a form, and a space between a form
    and an arrow ID.
  - A box whose icon no registered pack holds draws a `?` in `#087ebf`,
    which is why an unlisted name is refused before drawing.
- **F-42. A generator could not reach the icon family.** Generation
  runs in a scratch tree that receives each declared input and a link to
  the root `node_modules`. `lucide-react` is installed for `apps/web`
  only, so a generator needs a second pin of the family at the root and
  a lockfile change. The slide kit's generated root admits only `.ts`
  files that carry the generated marker, so a license file cannot sit
  beside generated glyphs. A first `make generate` with a generator
  step failed on the missing module and changed nothing (D-26).
- **F-43. Smaller things the icons met.**
  - The builder's menus had no height bound. Shape now holds 55 items:
    14 shapes, 40 icons and `No icon`. `.rb-menu` gets a largest height
    and scrolls; a menu shorter than that is drawn as before.
  - A slide's SVG holds no class and no ID after the kit's conversion,
    so a test finds a drawn icon by its nested `svg` on the icon grid,
    `viewBox="0 0 24 24"`.
  - The frame script and the renderer needed no change. Both hand the
    whole Mermaid engine to the kit's drawer, which registers the icon
    data before the first drawing.
  - Mermaid draws an icon box as a group of class `icon-shape`, not
    `node`, so the drawer's search for a box's element names both.
- **F-44. A typed arrow lost its shaft.** The mono font joins `-->`
  into one arrow sign. Typed key by key in Chromium, the sign's shaft
  was not drawn until the line was laid out again, and a probe showed
  the same in a plain text box of that font, so the old box had it too.
  The application's font rules turn the joining off for code text and
  not for a text box. The old golden shows the joined arrow.
- **F-45. The library watches its scroller's size only.** CodeMirror
  6.44 measures its lines again when the scroller's box changes. With a
  least height on the text, the box of a short text stays the same when
  a style sheet changes its line height, and the numbers and marks then
  stand off their lines until the next edit. The browser row found it
  under 200% zoom and wider text spacing.
- **F-46. The library takes a press on the text only.** A press in the
  frame's blank part or on a number is not the library's. Chromium puts
  the caret in the nearest text for a press in the blank part, so that
  much worked before the field had a handler of its own. I first read a
  failed check as a defect there; the check had failed because the test
  tool refuses a click that another element covers.
- **F-47. The library takes focus from a view it removes.** That blur
  reached the drawer as the analyst leaving the text, after the drawer
  had already dropped the placements of boxes gone from the text, so
  closing on Escape made two such edits.
- **F-48. Smaller things the text field met.**
  - One undo in the field takes back a new line and the line typed
    after it, since the library joins adjacent typing.
  - A new line starts with the indentation of the line before it. That
    is the library's Enter.
  - jsdom drives the field once three layout calls are stubbed in the
    DOM test setup, as K-2 expected. A press on a number needs real
    layout and is held by the browser row.
  - The browser rows' helper that fills the Mermaid text works on the
    field unchanged, so the rows that type through it did not change.
  - The build puts the slide kit in a chunk of its own, named
    `src-*.js`, once two chunks read it.
  - Nothing in the application answers a chunk that fails to load. The
    builder itself is loaded that way, so this is older than the step
    (K-34).
  - Two dim pixels show under the field, near its right edge, in
    pictures taken while the field holds focus. Two probes found no
    element at that place, and the cause is not known.
  - The telemetry check refuses, in any built file, the words
    `opentelemetry`, `otlp`, `telemetry`, `datadog`, `honeycomb`,
    `newrelic`, `prometheus`, `sentry`, `splunk`, `jaeger` and
    `zipkin`, and four longer forms (K-33).

- **F-49. The comparison library's search grows with the square of the
  difference.** Class: a hazard met and designed out (D-38). `diff`
  9.0.0 compares two lists exactly, and its time rises steeply with the
  number of units in which they differ. Measured in scratch space with
  the library alone, on the deck's own limits: two text blocks of 5,000
  values took up to 371 ms, two speaker notes of 10,000 up to 1,580 ms,
  two Mermaid texts of 2,700 lines with no line in common 501 ms, and
  two Mermaid texts of 32,768 one-byte lines 135,559 ms. A text with one
  changed word took 0.1 ms.
  A slide in conflict would have held the tab for as long. The library
  takes a bound on the edits it searches (`maxEditLength`) and returns
  nothing past it.
- **F-50. Punctuation belongs to its word.** Class: an accepted limit
  of D-37. A word is what white space parts, so `benign.` and `benign`
  are two words: when a sentence gains a clause before its full stop,
  the word before the stop is marked on both sides with the clause. The
  mark is wider than the change by one word and never narrower.
- **F-51. At 1280 × 720 the list of differences starts below the two
  drawings and is reached by scrolling.** Class: observation. The
  conflict view there is 577 px high. The two drawings, 530 × 298 px
  each, their headings and their actions fill it, and with three
  differing parts the content is 763 px. The view already scrolled
  (`overflow: auto`); before this step its content fitted. The drawings'
  size and the two actions are as before.
- **F-52. Smaller things the comparison met.**
  - The `del`, `ins` and `mark` roles take no accessible name, so a
    marked run is a named group (D-41).
  - A catalog row's last name part holds at most 63 characters; three
    new rows were renamed after `make generate` refused them.
  - The functional browser rows write no contrast record; the figures
    below came from a probe run.
  - A hidden description inside a menu item would have become part of
    the item's text, which tests and assistive technology read as its
    label. The descriptions are rendered beside the items.
  - A line pattern that tries each blank line from every start would
    have taken quadratic time on a long run of spaces; lines are split
    by index.

- **F-53. What the security updates of F-38 fix.** Class: observation,
  read on 2026-12-27 from the distribution's public changelogs; not a
  security assessment. The twelve packages from the security pocket
  come from seven sources, whose entries above the pinned builds name
  27 CVE ids:
  - `glibc` (`libc6`, `libc6-dev`), nine: double frees after a failed
    allocation in `regcomp`, `regexec` and `glob`; a one-byte overflow
    in wide `scanf`; character-set converters that read past their
    input; a privilege escalation in set-user-ID programs through
    `OUTPUT_CHARSET`; a message catalog loaded from a path in `LANG`;
    an overflow in `wcrtomb` under two code pages; a crash on a crafted
    DNS answer.
  - `expat` (`libexpat1`), three: an out-of-bounds write through a DTD
    shared between parsers, a denial of service, and parser state
    confusion on suspension.
  - `dbus` (`libdbus-1-3`), six: three denials of service of the bus,
    and a privilege escalation and denial of service through forged
    replies.
  - `libxi` (`libxi6`), five: out-of-bounds reads of an X server's
    replies.
  - `util-linux` (`libblkid1`, `libmount1`), two: a mount helper's exit
    status, and a descriptor leaked by `nsenter`.
  - `gcc-16` (`gcc-16-base`, `libstdc++6`, `libgcc-s1`, `libatomic1`),
    one: a use-after-free in a container of the extension library.
  - `alsa-lib` (`libasound2t64`), one: an out-of-bounds read in an
    audio plugin.

  My reading is that deck content reaches none of these in the render
  sandbox, which has no network, no X server, no bus and no
  set-user-ID program. The question put to the maintainer summarized
  the list without the two privilege escalations and the double frees;
  the note after it corrected that.
- **F-54. The application image has a second C library, under another
  pin.** Class: observation, found while checking the built image. The
  image's base is `gcr.io/distroless/base-debian12:nonroot`, pinned by
  digest in `deploy/mvp/Containerfile`. Its `libc.so.6` is Debian's
  2.36-9+deb12u14 and serves the Go binaries' own needs; the reporting
  runtime's root holds the Ubuntu library this pin governs. Whether the
  base's digest is behind its own updates was not checked, and Q-9 does
  not cover it (K-39).
- **F-55. A release check started beside other sessions' runs timed
  out, and a smoke cut off by its limit leaves folders the harness
  cannot remove.** Class: observation, outside this plan. The one
  release check of Q-9 began while two other sessions' runs were
  active; I launched it in the same command that listed them. The
  host's CPU pressure averaged 67% during its smokes, and every stage
  took about twice as long as in three earlier passing runs, the stage
  that only unpacks the package included (62 s against 17 to 22 s).
  The package smoke passed in 576 s; the other two reached their 600 s
  limit. Their own cleanup was cut short, so six folders that the
  product's containers made as user 65532 stay in the run's runtime
  folder under the machine cache. The next run released the failed
  run's host admission and removed its Docker network and volumes, and
  printed `[RECOVERY-FAIL]` for the folders, which later runs in the
  worktree will print again (K-40).
- **F-56. A closing face makes the canvas show the box that prints.**
  Class: observation, measured in scratch on 2026-12-27 with the
  installed renderer's browser; no project file changed. Two fonts
  that map every character to a box were tried as the last face of the
  deck's family. Adobe NotDef 1.001 works: OFL-1.1, no reserved font
  name, embedding unrestricted, last released 2019-07-23, 20,896 bytes
  as OpenType and 219,320 as TrueType. On a page, in an SVG inside a
  frame and in the printed PDF, a character no deck font holds is
  drawn from it. Last Resort HE 18.000 (OFL-1.1, 587,864 bytes) is not
  used by this Chromium: the box still came from Liberation or from
  the machine's fonts.
  Declared first under the deck's own family name, the face is checked
  last, so no family name written into a slide or a drawing changes;
  Latin text stayed in Liberation.
  Sixteen samples outside Liberation were drawn twice: with only the
  product's fonts in reach, as the renderer draws, and with this
  machine's fonts in reach, as an analyst's browser does. Today
  fifteen differ. With the closing face four differ, all written with
  the emoji selector U+FE0F (F-57); ✓, ⚠, ℹ, ❤, a Han and an Arabic
  letter, ✅, 🔥, a flag, a skin tone and a joined emoji are the box in
  both places.
  What prints changes: today's box is Liberation's hollow rectangle,
  0.75 em wide; this one is crossed and 1 em wide, so a line holding
  such a character can wrap elsewhere than today, alike in both
  places. Thirteen invisible, space and dash characters beside
  Liberation text keep their widths and draw no box. A flag, a skin
  tone, a joined emoji or a keycap that no font holds draws two boxes;
  the keycap's digit, which Liberation draws today, becomes a box too.
  One result is worse than today. A variation selector after a
  character no font holds draws a second box that has no width of its
  own, so it prints over the text that follows: `⚠️ next` prints a box
  over the n when no deck font holds ⚠. Leaving selectors and joiners
  out of the face's `unicode-range` does not change that, because the
  face that takes the character draws its whole cluster.
  In the PDF the OpenType file becomes unnamed Type 3 fonts (a
  one-page sample grew from 5.4 KB to 17.6 KB); the TrueType file
  becomes one named subset, as Liberation does (25.3 KB). The
  renderer's deck PDF check and the server's reader admit both.
  Not tried: bold text, the mono family (its cells are 0.6 em wide, the
  box 1 em), any browser but this Chromium, and the builder itself.
- **F-57. A character written with the emoji selector is drawn from
  the analyst's machine.** Class: defect in waiting, measured with
  F-56. It holds with or without a closing face and with the Noto
  fonts of Q-3. When U+FE0F follows a character (⚠️, ℹ️, ❤️ and a
  keycap, as emoji pickers write them), this Chromium takes a colour
  emoji font of the machine ahead of every face the page declares,
  none of which is a colour font. On the canvas the symbol is then a
  colour picture 40 px wide at 32 px text; the PDF draws the deck's
  own glyph, 30 to 41 px wide, or a box. The same four written without
  the selector drew from the same deck face in both places. Emoji that
  need no selector (✅, 🔥, a flag, a skin tone, a joined emoji) drew
  from the deck's face in both places.
  A keycap draws from the emoji font only when that face's
  `unicode-range` holds its base (`#`, `*`, 0 to 9).
- **F-58. Adopted text bounds where the reporting runtime takes a font
  from, in two places the plan had not read.** Class: plan defect,
  found on 2026-12-27 while drafting AL-1. TH-HARNESS-REQ-886 says the
  runtime's fonts MUST come from pinned distribution packages, and G-3
  has the runtime build copy the vendored files. Core 04 REQ-04-046b
  says a deck export resolves fonts only from the runtime's one pinned
  font set, which is also the set a generated report falls back to, and
  AC-680 checks every font in a deck PDF against it. The pinned
  snapshot's main component names no package for a monochrome emoji
  font or for Adobe NotDef. AL-1 therefore has three parts, and Q-11
  asks whether reports take the fonts too (section 7.11).
- **F-59. What a generated report draws when the five fonts join the
  runtime's font set.** Class: measurement, made in scratch on
  2026-12-27 for Q-11. The installed renderer's Chromium drew
  report-style text at 32 px with the runtime's own font configuration
  and, beside it, with the five files added to the directory that
  configuration names. No report was generated.
  - Ordinary Latin text draws from the same Liberation face at the same
    width under eight font family lists, generic families and families
    the runtime lacks among them.
  - Of twelve samples eleven change. Today each character Liberation
    lacks prints its hollow box. With the five fonts `✓` and `⇒` draw
    from Noto Sans Math, `⚑` from Noto Sans Symbols, and `⚠`, `ℹ`, `🔥`
    and `✅` from Noto Emoji. The font configuration picks the font; in
    a deck the slide kit's order does.
  - Widths change: `⚠ next` is 111 px where it is 94 px today, `⇒ next`
    102 px and `✓ next` 95 px. A line that holds such a character can
    wrap differently than it does today.
  - A Han character prints the closing face's crossed box, 102 px for
    94 px, and with a variation selector two boxes, the second over the
    next letter (F-56).
  - An Arabic letter draws as one unjoined glyph from Noto Sans Math,
    whose character map holds the letter. The same follows in a deck
    once the kit declares that font; WS-3 examines it.
  - With the four Noto fonts and no closing face, nine of twelve change
    and the Han samples draw as today.
  - Two runs of the five-font form agree.
- **F-60. The selector rule as built, and the adopted words it meets.**
  Class: built behavior ahead of adopted text, WS-3. The kit's
  `drawnText` leaves out every character with the Unicode property
  `Variation_Selector`, 260 of them, in each of the ten places the kit
  writes text into a slide (plain, bold, slanted and code text, a badge,
  a key's words, a strip's segment, a code block, the slide's title, an
  image's caption and a mark's label) and in the Mermaid text it hands
  to the drawer and the frame. The stored text keeps them: saving, the
  limits and the checks read what was typed. The flowchart model
  compares a box's label, an arrow's label and a group's title as drawn,
  and names as written. Composition REQ-RC-100, REQ-RC-102 and
  REQ-RC-112 say text is "shown as the characters typed", so AL-12 is
  drafted (section 7.12). A deck PDF names the digest of its stored
  document, so two decks that differ only in selectors print different
  files; their page content streams are the same bytes.
- **F-61. How the five fonts reach the three hosts.** Class: design as
  built, WS-3. One list in the kit's `fonts.ts` gives each style its
  files in the order they are looked in: its Liberation file, Noto Sans
  Symbols 2, Noto Sans Math, Noto Sans Symbols, Noto Emoji, Adobe
  NotDef. That is 38 faces from eleven files, 24 of them the sans
  family's from nine. A face declared later is looked in first (F-56),
  so each list is added in reverse.
  - The builder page takes the files by address from the web build's
    fonts directory, the renderer by installed name from the runtime's
    font set, and the frame from bytes its document holds (F-66).
  - The mono family looks in Liberation Sans before the five: a double
    bar is in Liberation Sans and not in Liberation Mono.
  - Noto Sans Math is declared for every character but U+0600 to U+06FF.
    It holds Arabic letters and cannot join them (F-59), so in a deck an
    Arabic letter draws the crossed box. In a generated report the font
    configuration picks the font, and the unjoined letter stays (K-42).
  - The symbol fonts have one weight and no slant. In bold or slanted
    text a symbol keeps its shape; only Noto Emoji, a variable font,
    draws heavier in bold.
  - Coverage read from the files in scratch: Greek, Cyrillic, Hebrew and
    Vietnamese letters are in Liberation Sans. Thai, Devanagari, Han,
    kana, Hangul, Armenian and Georgian are in no file and draw the
    crossed box.
- **F-62. A zero-width joiner after a character no font holds prints a
  second box.** Class: measurement, made in scratch during WS-3 with the
  renderer's Chromium and the runtime's fonts. After a character drawn
  from the closing face, U+200D draws a second glyph from that face at
  no width, as a variation selector did (F-56). A non-joiner, a
  zero-width space, a word joiner and a soft hyphen there draw from
  Liberation Sans and print nothing. An emoji sequence joined by U+200D
  draws its parts from Noto Emoji, one glyph each. The rule of Q-10
  covers selectors only, so the joiner case stays (K-45).
- **F-63. The web build's configuration can import no source.** Class:
  harness constraint met, WS-3. `apps/web/vite.config.ts` is a declared
  read of every Vitest unit, and what it imports is in no unit's key and
  outside the read boundary. A first form that imported the kit's list
  of the frame's files failed the renderer row with `[READ-BOUNDARY]`.
  The configuration therefore names the frame's nine files itself, and
  the kit names them again (K-44).
- **F-64. The installed-renderer test drew with the host's fonts.**
  Class: test defect found and repaired, WS-3.
  `deck-stage.integration.test.ts` starts the stage's Chromium in the
  test's own process, outside the render sandbox, so it read the host's
  font configuration. It passed before only because the host has
  Liberation installed. With five fonts the host lacks, all six exports
  failed `deck_fonts_missing`. The test now hands Chromium the
  installation's own font configuration, with the installation's path in
  place of the sandbox path, so it draws from the installed runtime's
  fonts on any host.
- **F-65. Chromium writes two of the five fonts into the PDF as Type
  3.** Class: observation, WS-3. Noto Emoji, a variable font, and Adobe
  NotDef, an OpenType file with CFF outlines, come out as Type 3 fonts,
  which have no `BaseFont`; their names are in the font descriptor
  (`NotoEmoji-Regular`, `AND-Regular`). Both test helpers that list a
  PDF's fonts now read the descriptor too. The server's deck PDF reader
  admits such a file: the browser row exports through the product's
  route.
- **F-66. Base64 in the frame document fails the built-bundle scan by
  chance.** Class: defect found and repaired, WS-3. The frame can fetch
  nothing, so its document holds the nine files of the sans family.
  Written as base64, as `main` writes the four Liberation files, the
  document was 11,948,626 bytes for 6,755,592 before, and
  `harness.otel_conformance` failed: the scan of built browser files
  (`contracts/otel/import_boundary.json`) found its pattern `otlp` once,
  in font text. Base64 spells any four letters about once in a megabyte
  when case is ignored, so `main` passes by the same chance. The frame
  now holds each file compressed with gzip and written as hex digits. No
  pattern of the scan can be spelled with hex digits, and the text is
  5,991,646 characters for 7,390,704. The document is 10,550,345 bytes,
  4,670,443 with gzip, for 6,755,592 and 2,335,899 before WS-3. From a
  loopback server in the pinned headless shell, medians of six rounds:
  the frame is ready in 443 ms for 373 ms before, and its first
  flowchart then takes 138 ms for 102 ms. A second flowchart takes 23 ms
  in both. The frame's script reads each file once, and a test holds the
  text to hex digits.
- **F-67. Faces that share a file share one fetch only when the answer
  can be cached.** Class: measurement, made in scratch during WS-3; no
  project file changed. The builder page declares 38 faces that name
  eleven files by address, where it declared six faces of six files.
  With the headers a plain file server sends for a file that has a
  modification time, Chromium fetched each file once, 6,170,712 bytes
  for 2,278,108 before, and the faces loaded in 70 ms for 39 ms. With no
  `Last-Modified`, no `ETag` and no `Cache-Control` it fetched a file
  once for every face that names it, 25.6 MB. The product's file server
  sends `Last-Modified`: the embedded web build's entries carry one
  fixed time. A page that fetched each file itself and made its faces
  from the bytes would not depend on that; Q-12 names that form.
- **F-68. Without its fonts the frame document is 4,557,751 bytes.**
  Class: measurement, made for Q-12 on the web build of `main`'s tree;
  no project file changed. The built frame document is 10,550,345 bytes.
  Its nine font blocks hold 5,991,646 characters; without them the
  document is 4,557,751 bytes, 1,294,923 with gzip, for 6,755,592 before
  WS-3. The nine files are 5,543,020 bytes and are among the eleven,
  6,170,712 bytes, that the builder page fetches for its own canvas, so
  a builder session that draws a diagram downloads them twice. A search
  of `internal` and `cmd` found no code that compresses a response or
  sets `Content-Encoding`, so such a session downloads 16.7 MB of fonts
  and frame, would download 10.7 MB with the fonts sent by message, and
  downloaded 9.0 MB before WS-3. A proxy in front of the server that
  compresses would change these figures; none was examined. Not
  measured: the time to the first diagram with the fonts sent by
  message. F-70 holds that measurement, and F-71 qualifies the download
  figures: they are a browser's first visit.
- **F-69. The frame already receives more than a diagram's text.**
  Class: specification wording, found while drafting AL-13; not a
  product defect. Core 04 REQ-04-046e says "The frame receives a
  diagram's text". The page's request to the frame carries the block's
  `block_id` and four members of its body, `mermaid`, `positions`,
  `reveals` and `dimmed_boxes` (`diagramFrame.ts`,
  `diagramFrameProtocol.ts`). `marks` are not sent. The sentence and the
  request's shape entered the repository in one commit, `ffcc13d71`, so
  the history does not show which came first. The Appendix J record of
  SU-12 says that unit let the frame return where it drew each box; it
  names nothing the frame receives. WS-3 read the sentence as a closed
  list (D-43), which is stricter than the product has been since that
  commit. Part AL-13b offers the exact sentence (section 7.13).
- **F-70. With its fonts sent by message the frame is ready sooner and
  the page's own faces load later.** Class: measurement, WS-15, made in
  scratch on the web build of each tree. A page does what an open
  builder does: it declares the kit's 38 faces, read from the kit's
  module, opens the built frame document and asks it for two
  flowcharts. Before, the faces name files by address and the frame
  holds its fonts; after, the page reads eleven files once, makes its
  faces from the bytes and sends the frame nine. Loopback server, the
  pinned headless shell, a new browser context for each load, medians
  of six rounds of three loads with the order alternated. One or two
  other sessions' harness runs loaded the host throughout, so the
  figures stand above F-66's and only each pair compares.

  | With the headers the product sends | Before | After |
  | --- | --- | --- |
  | Frame document | 10,550,345 bytes | 4,557,276 bytes (1,289,831 with gzip) |
  | Fonts and frame downloaded, first visit | 16,721,057 bytes | 10,727,988 bytes |
  | Frame ready | 555 ms | 448 ms |
  | First flowchart, asked to answered | 150 ms | 184 ms |
  | Opening to first flowchart answered | 705 ms | 639 ms |
  | Second flowchart | 24 ms | 24 ms |
  | The page's 38 faces loaded | 89 ms | 140 ms |

  Measured as for F-66, with `Cache-Control: no-store`: the frame is
  ready in 510 ms for 635 ms, the first flowchart takes 212 ms for
  192 ms, the opening to the first answer 733 ms for 816 ms, the page's
  faces 128 ms for 100 ms, and a second flowchart 30 ms in both. With
  those headers the earlier page downloads 37,009,465 bytes in 39
  answers, one for each face (F-67); the new one downloads 10,727,988
  in 12 whatever the headers. The first flowchart now includes making
  the frame's 24 faces from the bytes, which the earlier frame did
  before it said it was ready. The page's faces cost 30 to 50 ms more
  because Chromium decodes a face made from bytes for each face, where
  faces by address share one decoding of a file. Memory does not grow:
  the browser's processes gain 155 MB in a session for 165 MB before
  (proportional set size, medians of five). Not measured: the builder
  itself, any browser but the pinned Chromium, and a slow link.
- **F-71. A browser keeps the frame document and the font files for
  years.** Class: finding on the server's static files, older than this
  plan; met while timing WS-15. Not repaired. A scratch program served
  the packaged web build as the product does (`http.FileServerFS` over
  the archive, `internal/platform/httpapi`): each answer carries
  `Last-Modified: Tue, 01 Jan 1980 00:00:00 GMT` and no `Cache-Control`,
  and a request with `If-Modified-Since` of that time is answered 304.
  The time is the fixed one the embedding tool writes for every entry of
  every build (`tools/embedwebassets`). With those headers Chromium
  treats a file as current for a tenth of its age, so some years: in
  F-70's runs a second page in the same browser context asked for no
  font file and not for the new frame document. It did download the
  earlier, 10.5 MB frame document again; that context's cache is in
  memory and held no entry of that size, and an ordinary profile's disk
  cache was not tried. Files whose names carry a digest are not
  affected. The frame document, the font files and `fonts.css` have
  fixed names, so after an upgrade a browser that has opened the builder
  before keeps the earlier build's frame, with its Mermaid, kit and
  fonts, while the page and the PDF use the new build. Two mixed cases
  were run for WS-15: the new page with the earlier frame document
  draws, because that frame holds its fonts and leaves the fonts message
  unread; an earlier page with the new frame document gets no answer,
  because nothing sends that frame its fonts, and the page gives up
  after its 30 s limit. The second arises only when a release is rolled
  back. Q-13 asks how the kept copies are replaced.
- **F-72. A frame that drew without waiting for its fonts passed every
  row.** Class: test gap, found by a mutation during WS-15 and closed.
  With the wait for the fonts taken out of the frame's script, the
  symbols row still passed: faces made from bytes load in a few
  milliseconds, before Mermaid has drawn. The row now opens a second
  frame, asks it for a diagram before it has been sent any file, and
  then sends it nine files that are no font. The frame must refuse the
  diagram. The mutation, and one that draws after the faces failed to
  load, now fail the row with a drawing where a refusal is expected.
- **F-73. AL-5 need not be a major version.** Class: plan correction,
  found by WS-8. The plan named AL-5 a major, since Extensions Table
  14-B asks a contract major for a removed or changed required member
  of a public schema. Composition 2.3.0 changed the deck document the
  same way without one: "The v2 document and contract major `3` had not
  been released, so the new members are part of them under a
  pre-release cutover: a deck stored before 2.3.0 is not a supported
  input". Contract major `3` is still not released: the 2.0.0 OpenAPI
  release change set is open and WS-8 added to it. Put to the
  maintainer on 2026-12-28, who answered "Yes, use a cut over". AL-5 is
  drafted as a Composition minor that keeps contract major `3`.
- **F-74. Core 04 and the domain glossary restate what AL-5 replaces.**
  Class: specification restatement, found by the sweep before the
  draft. Core 04 REQ-04-046d says Composition §8 "defines the small
  Markdown subset that is interpreted", and AC-680 names "the contents
  of `:badge`, `:swatch` and `:seg` items". The glossary row of "Deck"
  in `docs/domain.md` names `cartulary.report_composition.v2`. They are
  parts AL-5b and AL-5c. No other adopted document names the form of
  slide text: Design §13.2 says only that text is edited in place, and
  every other "Markdown" is Reporting's generated Slidev deck.
- **F-75. The server serves a stored document without reading it.**
  Class: behavior read from the code, not run. A read returns the
  stored canonical bytes. The server decodes a document only when one
  is saved and when an export starts (`decodeStoredDeck`). A deck
  stored in the v2 form would therefore be served as stored; the kit
  would refuse it and the builder would not open it; its export would
  fail as a server fault. No such deck exists (Q-2), and no test
  stores one.
- **F-76. The text field reads all of its text at every edit.** Class:
  known limit of the text field, by design until G-10. Text copied
  from a record is stored and drawn as its characters. The text field
  shows a block's content as text, and an edit stores the content read
  from the field's whole text. So when an analyst edits a block that
  holds copied text, a `*` pair or a line that starts with `- ` in the
  copy becomes formatting at that edit. Before WS-8 the same characters
  were misread at once, with no edit (F-8). The visual editing of G-10
  has no such field and ends this (K-50).
- **F-77. The adopted text has no rule on how a browser may keep a file
  of the web build.** Class: reading for Q-13 on 2026-12-28, of every
  adopted document with white space normalized, of the server's handler
  and of the web client built on the merged tree. Not run in a browser.
  `Cache-Control`, `ETag` and the 304 answer appear in the adopted text
  only for API routes and downloads, where each is fixed as `no-store`
  or forbidden. No sentence covers the files under `/assets/`, and Core
  04 REQ-04-046e does not name the frame's address. Extensions
  EXT-REQ-220 gives every served static file a row with its `sha256` in
  the client asset-set manifest, and the server checks each file
  against its row when it starts, so a validator needs no new digest.
  The handler is one place: `registerAssets` in
  `internal/platform/httpapi/httpapi.go` passes every file to
  `http.FileServerFS`, and wraps the frame document to add its two
  security headers. No test of the server's handler and no browser
  test asserts a caching header of a static file.
  The root document is answered apart from them and without a
  validator, so by Chromium's rule a browser fetches it at every load;
  it names the scripts by digest. The built client holds 127 files
  beside it: 53 whose names carry a digest (26 scripts, one stylesheet
  and their 26 maps), 42 font files, and 32 other files with fixed
  names, among them `fonts.css`, the frame document and the
  third-party notices. Opening the application asks for 16 files (14
  scripts, `fonts.css` and one font); the builder asks for 12 more
  (eleven font files and the frame document, F-70).
- **F-78. A server rule does not reach a copy a browser stored before
  the rule.** Class: limit of Q-13's answer, found while AL-14 was
  drafted on 2026-12-28. Reasoned from F-71's runs, the handler, the
  `net/http` source of the pinned Go and RFC 9110; not run. A copy stored from a build without AL-14a carries
  no entity tag and the fixed date. Chromium counts it as current for
  years (F-71) and does not ask the server, so no header and no `304`
  rule reaches it. When the browser does ask, it sends
  `If-Modified-Since` with that date and nothing else. Every build
  answers that `304` today (F-71), and Go's file handler goes on doing
  so beside an entity tag, because it reads the date when the request
  holds no `If-None-Match`. The copy would then be confirmed and
  labelled with the new build's entity tag for good. AL-14a therefore
  forbids a `304` without a matching entity tag and drops the date.
  Only a changed address, or a fetch by the page that passes the
  cache, replaces a copy that is already kept; Q-13's second option
  was the first of these and was not chosen (K-55).
- **F-79. The server answered two files of the build with 500, and a
  request for a part of any file with 416.** Class: defect older than
  this plan, found by WS-16 on 2026-12-28 and closed by its build.
  Observed: a scratch test asked `main`'s handler and the new one for
  each of the 101 files of the worktree's built archive (22,566,971
  bytes). `main`'s handler read a file through `http.FileServerFS` from
  the archive, whose entries cannot seek. For a name without an
  extension Go reads the first bytes to tell the type and then seeks
  back, so `assets/fonts/liberation/LICENSE` and
  `assets/fonts/adobe-notdef/LICENSE` were answered `500`. A `Range`
  request for any file was answered `416`, beside `Accept-Ranges:
  bytes`. Both handlers answer the other 99 files with the same status,
  type, length and bytes. The type of a name with an extension comes
  from the host's media type table, before and after. On this host
  the desktop's table gives `.otf` an OpenDocument type. The newest
  local release image holds `/etc/mime.types` and no desktop table
  (its file list was read; the image was not run). WS-16 does not
  change that.
- **F-80. The server listed the build's folders.** Class: behaviour
  older than this plan, found by the same comparison and closed by
  WS-16. `GET /assets/` was answered `200` with a listing of 2,233
  bytes, `/assets/fonts/` with one of 795 bytes and
  `/assets/report-builder/` with one of 201 bytes. A listing is no row
  of the manifest, so REQ-01-722 gives it no validator. The new handler
  answers each of these `404`. No test, browser file or release script
  asks for one (searched).
- **F-81. The check before each use costs a returning browser as many
  round trips as a first visit, without the bytes.** Class: measured
  cost of AL-14a (K-54). Scratch run of 2026-12-28, as for F-70: the
  pinned headless shell, a loopback server that answers the worktree's
  built archive once as `main`'s handler does and once through the new
  handler, HTTP/1.1 without TLS, a new browser context per round, the
  order of the two alternated, medians of six rounds. The server waits
  a set time before each answer to stand for a link's round trip.
  Another session's browser run was active on the host; CPU pressure
  was under 1 percent before and after.

  | Wait per answer | Application, first visit (old, new) | Application, return visit (old, new) | Builder session, first visit (old, new) | Builder session, return visit (old, new) |
  | --- | --- | --- | --- | --- |
  | 0 ms | 74, 73 | 70, 71 | 698, 704 | 686, 709 |
  | 50 ms | 256, 261 | 131, 253 | 854, 858 | 736, 822 |
  | 150 ms | 653, 654 | 222, 644 | 902, 925 | 600, 900 |

  The application's figure is the time to its load event in
  milliseconds, with the first paint 22 to 32 ms later in every case.
  The builder's is the time until its first diagram is drawn. Opening
  the application takes 17 answers and 4,893,076 bytes on a first visit.
  On a return visit `main`'s answers leave one request, for the root
  document; the new ones leave that and 16 more, each answered `304`,
  and 2,524 bytes either way. A builder session (eleven font files, the
  frame document, two diagrams) takes 12 answers and 10,728,023 bytes on
  a first visit; on a return visit none under `main`'s answers and 12
  under the new ones, each `304`. Not measured: HTTP/2, TLS, a real
  link, a browser other than the pinned Chromium.
- **F-82. A line in a face the root document does not preload stands
  in the fallback face for one round trip at each load.** Class:
  measured effect of AL-14a with `font-display: swap` (K-54). Scratch
  run of 2026-12-28 on the same server: a page of the application's
  origin links `fonts.css` and shows one line in IBM Plex Sans
  Condensed, and one in JetBrains Mono, and measures the line's width
  at each frame; five rounds. On a return visit under `main`'s answers
  the line stood in the fallback face for 18 to 32 ms at every wait.
  Under the new answers it stood there for 19 to 33 ms at no wait,
  65 ms at 50 ms an answer and 166 to 168 ms at 150 ms, the same as on
  a first visit. The root document preloads Inter, the face of the
  first screen. Its answer ended 77 to 360 ms before the first paint in
  every case of F-81, and the layout shift recorded was the same
  (0.0146) under both answers. The screens behind the session check
  were not opened: the scratch server has no session.
- **F-83. No browser row asks the Go server for a static file.**
  Class: limit of the checks, read on 2026-12-28. The browser stack
  hands the web build to the browser through `vite preview`
  (`tools/harness/browser/start-web-e2e.sh`), and only the API reaches
  the server. The affected set of WS-16's eight paths holds 1,043 Go
  rows and 8 shell rows. The product's handler meets a browser only in
  a released image. The release package smoke asks for the root
  document and the first static file it names, with `curl -f` over
  TLS 1.3 (`tools/release-evidence/check-standup-package-smoke.sh`);
  both stay `200` (read, not run).
- **F-84. The product speaks HTTP/1.1 only, and a browser needs three
  round trips to open each connection.** Class: fact older than this
  plan, found on 2026-12-28 while K-54 was weighed. Read:
  `httpruntime.Serve` wraps its listener with `tls.NewListener` and the
  policy of `cryptography.TLSServer`, which names no application
  protocol, and the pinned Go serves HTTP/2 only on a connection that
  agreed `h2`. Run: a scratch test started the product's `Serve` with a
  test identity, and a client that offers `h2` and `http/1.1` was
  answered over HTTP/1.1. The policy also turns session tickets off and
  admits P-256 and P-384 alone, as Core 04's transport row has it.
  Measured in the pinned Chromium through a relay that adds latency
  (F-85): the first connection is open after 153 ms at a round trip of
  50 ms and after 454 ms at 150 ms, three round trips. My reading, not
  captured: one for TCP and two for TLS, because the browser's first
  key shares are for other curves and the server asks again. No adopted
  sentence names the HTTP version; Core and the NLSpecs were searched
  for HTTP/2, HTTP/1.1 and ALPN.
- **F-85. In the product's transport the check before each use costs a
  returning browser more than F-81 measured.** Class: measured cost of
  AL-14a (K-54). Scratch run of 2026-12-28, not kept in the tree. A
  scratch server answers the merged build's archive through the real
  handler over TLS 1.3 with the product's policy (F-84), in five forms:
  as before WS-16, as now, as now with `h2` offered, with the files the
  bundler named marked as never changing, and both. A relay in front of
  each form delays every flight by half the round trip in each
  direction and the first one by a round trip more, for TCP; it adds no
  loss and no limit on bandwidth. The pinned headless shell trusts the
  scratch certificate by its key, opens the application, has all its
  connections closed, and opens it again; six rounds, the order
  rotated, medians. The load event, in milliseconds, as first visit and
  return visit:

  | Round trip | Before WS-16 | Now | HTTP/2 offered | Never-changing files | Both |
  | --- | --- | --- | --- | --- | --- |
  | 0 ms | 101, 84 | 97, 89 | 92, 88 | 104, 99 | 98, 87 |
  | 50 ms | 566, 286 | 565, 557 | 337, 335 | 564, 347 | 348, 295 |
  | 150 ms | 1,566, 684 | 1,568, 1,558 | 842, 833 | 1,567, 948 | 840, 798 |

  The widest spread in a cell of the two slower rows is 65 ms. A first
  visit takes 18 answers and 4,960,371 bytes in every form. A return
  visit took one request before WS-16, for the root document. It now
  takes that and 17 more, each answered `304`, over six connections;
  over one connection with HTTP/2; and three checks with never-changing
  files. The merged build asks for one file more at its opening than
  F-81's. A builder session opened inside the application, with its
  connections open, draws its first diagram on a return visit after
  768 ms before WS-16, 1,047 now, 896 with HTTP/2 and 1,016 with
  never-changing files at 150 ms, and after 724, 770, 770 and 774 at
  50 ms. Not measured: loss, a limit on bandwidth, a real link, a
  browser other than the pinned Chromium, a proxy in front of the
  server, the screens behind the session check.
- **F-86. What an offer of HTTP/2 touches.** Class: examination for
  K-54's answer (D-65), 2026-12-28; read, and run in scratch where it
  says so.
  - One place: the server's TLS configuration gains the two protocol
    names. `tlsPolicy()` also serves the clients (database, object
    store, sign-in, telemetry), so the names belong to the server's
    side alone. Run: the product's `Serve` and its listener gate, given
    a configuration that offers `h2` and `http/1.1`, answered a client
    that offers both over HTTP/2 and a client that offers HTTP/1.1
    alone over HTTP/1.1.
  - The collaboration session's WebSocket stays on HTTP/1.1. The
    pinned Go 1.27.5 accepts no WebSocket over HTTP/2 unless a debug
    setting turns that on (`net/http/internal/http2`, read). Run: in
    the pinned Chromium a page served over HTTP/2 opened the product's
    `ws.Accept` on its own origin over a second connection, HTTP/1.1,
    and got its echo.
  - **The server's one time limit does not apply to HTTP/2.** The
    product sets `ReadHeaderTimeout` alone. Go's HTTP/2 server does not
    read it (no use in its source); it reads `IdleTimeout`,
    `ReadTimeout` and `WriteTimeout`, which the product leaves unset.
    Run against the product's `Serve` with the limit at one second: a
    connection that sent half an HTTP/1.1 header was closed after
    1,000 ms; an HTTP/2 connection that sent a header frame without
    its end, and one that sent the preface alone, were still open when
    the test gave up after six seconds. An offer of HTTP/2 therefore
    needs a limit of its own for a connection that stalls (K-59).
  - Read, not run under HTTP/2: the attachment handler's write
    deadline and the security guard's flush use
    `http.ResponseController`, which Go's HTTP/2 writer implements. No
    handler hijacks a connection but the WebSocket accept. No code
    reads the connection's state or the request's protocol. Go allows
    250 streams at once on a connection unless told otherwise.
  - No test, script or browser file pins the HTTP version (searched).
    The browser rows reach the server through the preview server's
    proxy; what that speaks to the server was not read.
- **F-87. Nothing in the build says which files the bundler named.**
  Class: fact for K-54's second way, read on 2026-12-28. A row of the
  client asset-set manifest holds a path, a length and a digest. The
  web build writes no bundler manifest, and the tool that makes the
  archive walks the build's folder. A name pattern cannot tell: two
  font files with fixed names end as a bundler's name does. Marking a
  file as never changing would so need a new member in the manifest
  (Extensions EXT-REQ-220, its schema, the archive tool and the
  loader) beside the change to REQ-01-722 and AC-703.
- **F-88. Two roles use a face the root document does not preload.**
  Class: fact for K-54's fonts, read on 2026-12-28. The design tokens
  give Inter to the grid, buttons, headings and metadata, and the root
  document preloads it. `compact-metadata` is IBM Plex Sans Condensed,
  named in ten source files (the shared data table and the workbook's
  forms among them), and `mono` is JetBrains Mono, named in thirteen.
  Their regular weights are 63 KB and 92 KB. F-82's swap applies to
  text in those two roles.
- **F-89. What an idle limit closes and what it leaves alone.** Class:
  examination for AL-15, run on 2026-12-28; scratch, not kept in the
  tree. The product's `Serve`, through an overlay copy of `runtime.go`
  that passes one more setting to Go's server, the idle limit. The
  listener offered `h2` and `http/1.1`, with the header limit at
  1 second and the idle limit at 2 seconds.
  - HTTP/2, the preface and settings and no request: `GOAWAY` with
    `NO_ERROR` at 2,000 ms, closed at 3,000 ms. The same for a header
    block that never ended (2,001 and 3,001 ms) and for one answered
    request followed by nothing (`GOAWAY` naming that request at
    2,001 ms, closed at 3,001 ms).
  - HTTP/2, the preface without settings: closed at 2,003 ms, and at
    2,001 ms with the idle limit at 15 seconds. Nothing sent at all:
    closed at 10,008 ms, and at 10,017 ms with the idle limit at 15
    seconds. Both are limits fixed in Go's source (read).
  - A request answered after 4 seconds completed on both protocols,
    and a WebSocket that was silent for 4 seconds carried its message
    afterwards.
  - HTTP/1.1: a connection that sent nothing was closed at 1,000 ms
    and one that sent half a header at 1,001 ms, by the header limit.
    One whose request had been answered was closed at 2,000 ms, by the
    idle limit. Without an idle limit, as the product is today, such a
    connection was still open when the test gave up after six seconds,
    and Go sets no deadline for it (read).
  - The listener's settings frame announces 250 concurrent streams and
    does not hold the setting of the extended CONNECT protocol
    (identifier 8).
  - A client that offered one unknown protocol alone failed the
    handshake with `no application protocol`. Against a listener that
    offers none, as today, the same client was accepted with no
    protocol selected. A client that offered no protocol was accepted
    by the listener that offers the two.
  - A stop request while an HTTP/2 request was in flight and a second
    HTTP/2 connection was idle: the request completed, the idle
    connection received `GOAWAY` at the stop and was closed a second
    later, `Serve` returned without an error after 3,118 ms, and a
    new connection was refused.
- **F-90. The Recovery browser fixture still seeds a deck in the old
  text form.** Class: defect left by WS-8, reported by the
  other-surfaces thread on 2026-12-28, confirmed here by reading and
  then by a run of the row on the unchanged tree (below). At
  `075f6b9e3`, `internal/testutil/recoverybrowsertest/deck_seed.go`,
  line 101, writes a text block with the members `markdown` and
  `size`. Commit `8a5920047` made the stored form a tree and did not
  change this file, which no later commit touched. That thread saw the
  row `module.recovery.browser.a_harness_owned_browser_fixture_captures_a_retai_d8973973b0`
  fail in a run of the functional browser suite: the server answered
  the fixture's deck `400` `invalid_request` with details code
  `composition_schema_invalid`. A search of `internal`, `cmd`,
  `apps/web`, `packages` and `tools` for a `markdown` member finds no
  other fixture in the old form. Run here on the unchanged tree at
  `075f6b9e3`, the row fails as reported: the fixture stops at
  `create source deck`, and the answer names the field
  `document.slides[0].rows[0].columns[0].blocks[0].text.markdown`.
  Why WS-8's runs passed: the catalog places the row `full`, outside
  the check set, under the owner `module.recovery`, and WS-8 ran
  `make test-slice AFFECTED=check` and
  `make test-slice OWNER=module.reportcomposition`, which hold neither.
  `make test-affected TARGET=ci` lists the row for any change, because
  the row is keyed on the whole repository. Of 3,083 catalog rows, six
  of other owners name `module.reportcomposition` as a collaborator,
  and two of those six are placed `full`: this row and
  `harness.browser.boundary_support.report_builder_fixture_admission`,
  which passes. This file was the only Go file outside the module that
  built a deck document. The fixture seeds the deck only when it is
  given no incident bundle, so of the three rows of `restore.spec.ts`
  only this one runs the seed; the two `ir_` rows do not. The repair
  is D-68.
- **F-91. No WebSocket of the product stays open through 120 seconds
  of silence.** Class: defect in AL-15's draft, found on 2026-12-28 by
  the recheck made before the unit was applied; read. The draft's
  criterion ended "a WebSocket that is silent for longer than the
  limit stays open". Core 01 REQ-01-276 has the server consider a
  collaboration connection dead after 45 seconds without an inbound
  frame, and Core 04 AC-131 closes it then. The collaboration stream
  is the product's only WebSocket, so the case could not be shown on
  the product without breaking REQ-01-276. The scratch run of F-89
  kept a WebSocket silent for twice its shortened limit through
  `ws.Accept` alone, without the collaboration layer and its
  heartbeat, which is why the case passed there. The draft's sweep
  said "No adopted sentence limits a connection"; these two limit a
  WebSocket by its heartbeat, and the sweep did not find them. The
  adopted sentence names a WebSocket whose client answers each ping
  (D-69).
- **F-92. AL-15b's draft read as closing an open WebSocket, and
  counted a later request header from the wrong byte.** Class: defect
  in AL-15's draft, found on 2026-12-28 by the same recheck; read, and
  run in scratch where it says so.
  - The draft's paragraph closed "a connection when 120 seconds pass
    after a response without the first bytes of a further request". A
    WebSocket's opening handshake ends with a response, and the
    connection then carries no further request. By its words the
    sentence closed a WebSocket 120 seconds after it opened, against
    the requirement's own "The limit MUST NOT end an open request or
    an open WebSocket". Go does not do that: a connection handed to
    the WebSocket has its deadlines cleared (`hijackLocked` in
    `net/http/server.go`, read; F-89's silent WebSocket, run).
  - The draft counted the 5 seconds of a later request header from
    "its first bytes". Read in the pinned Go: between two requests the
    server waits under the idle limit until four bytes can be read,
    and only then sets the header limit. Run against the product's
    `Serve` through F-89's overlay, with the header limit at 1 second
    and the idle limit at 3 seconds, the first request answered and
    the later bytes sent 500 ms after the answer. Two bytes, and three
    bytes: closed 3,001 ms after the answer, by the idle limit. Four
    bytes: answered `400` and closed 1,000 ms after them. Half a
    header: closed 1,000 ms after it. Half a header sent 2,500 ms
    after the answer: closed 1,000 ms after it, 3,501 ms after the
    answer, so the header limit runs past the idle limit.
  - The adopted paragraph excepts a connection on which a WebSocket is
    open and says "the first four bytes"; the criterion gains the case
    of half a later header (D-69). The scratch test is not in the
    tree.
- **F-93. How the test of AC-704 runs, and what it caught in itself.**
  Class: build finding, WS-17, 2026-12-28; run.
  - The idle cases run at the adopted values, 120 and 5 seconds, on
    Go's test clock (`testing/synctest`) with connections held in
    memory. No case waits and none shortens a limit, so the listener's
    two limits are constants with no option (D-70). Each case issues
    its TLS test identity inside the clock's bubble: that clock starts
    in the year 2000, and a certificate issued outside is not yet
    valid there.
  - The protocol cases go through `Serve` on a loopback socket: which
    protocol each of four client offers selects, the settings frame,
    and a WebSocket opened by a client that offers `http/1.1` alone.
  - Two faults of the first run were in the test's own client. Its
    settings acknowledgement arrived inside the unfinished header
    block, which HTTP/2 answers with `PROTOCOL_ERROR`; the client now
    exchanges settings first. And both ends of an in-memory
    connection sent their TLS close alert at once and waited on each
    other; the WebSocket case no longer performs a close handshake,
    since its assertion is the message that arrives after 150 seconds.
  - Eight one-line faults in the listener, run with `go test -overlay`
    so that the tree stays as it is: no offer, the offer's order
    swapped, `h2` offered alone, HTTP/2 offered and not served, no
    idle limit, no header limit, the idle limit at 119 seconds and the
    header limit at 6. The first run let the last two pass, because
    the test compared against the listener's own constants. It now
    states 120 and 5 seconds itself, and all eight fail, each in 2 to
    13 of the 16 cases. With Go's switch that announces the extended
    CONNECT protocol turned on (`GODEBUG=http2xconnect=1`), the
    settings assertion fails.
- **F-94. The built listener on the real clock, in a browser and on a
  slow link.** Class: build finding, WS-17, 2026-12-28; scratch runs
  through the built `Serve`, none kept in the tree.
  - On the real clock and loopback sockets: half an HTTP/1.1 header
    was closed after 5.001 s; an answered HTTP/1.1 connection after
    2 min 0.011 s; an HTTP/2 connection with no request received
    `GOAWAY` after 2 min 0.012 s and was closed a second later; a
    request answered after 150 s completed over HTTP/2 and its
    connection received `GOAWAY` 120 s after the answer; a WebSocket
    whose client answered ten pings carried its message after
    2 min 30 s.
  - The pinned Chromium, with the product's handler and the embedded
    build behind the listener: the page and its 17 files came over
    HTTP/2 on one connection, and a WebSocket on the same origin
    opened over HTTP/1.1.
  - The opening time, behind K-54's relay, medians of six. With a
    round trip of 150 ms the application opens in 855 ms on a first
    visit and 846 ms on a return visit, on one connection. With
    HTTP/2 turned off in the browser, which is what `main` serves
    today: 1,569 and 1,556 ms, on six connections. With 50 ms: 352
    and 342 against 570 and 557. These are F-85's figures within
    20 ms. A builder session's first diagram was not timed again.
  - A stop request with an HTTP/2 connection open takes one second
    longer: the listener sends `GOAWAY` at once and Go closes the
    connection a second later. Run on the test clock: `Serve` returned
    after 1.06 s with an idle or an answered HTTP/2 connection open,
    and at once with an HTTP/1.1 connection or none. The product's
    stop limit is 5 seconds.
  - `curl` selects HTTP/2 now: it was answered `200` over HTTP/2. The
    development stack's readiness probes and the release smokes call
    `curl` without naming a version (K-63).
  - The browser rows reach the server through the preview server's
    proxy. Its client is Node's `https.Agent` (read in
    `apps/web/vite.config.ts`), which speaks HTTP/1.1 and is created
    without kept connections, so no browser row asks the listener for
    HTTP/2. Section 7.16's note 9 left this unread.
- **F-95. A WebSocket request over HTTP/2 is answered with a field
  that HTTP/2 forbids.** Class: defect that WS-17 makes reachable,
  found 2026-12-28; run in scratch, and read.
  - `ws.Accept`, which the collaboration route calls after its
    admission, hands the request to the WebSocket library. The
    library answers a request without `Connection: Upgrade` with `426`
    and the fields `Connection` and `Upgrade`; over HTTP/1.1 that is
    its answer to a request that is no upgrade. HTTP/2 carries no
    `Connection` field, so every request over HTTP/2 gets this answer,
    and Go sends its `Upgrade` field, which RFC 9113 §8.2.2 forbids.
  - Run with the host's `curl` 8.18 against the same `ws.Accept`
    behind the built listener: status `426`, and curl's error 16,
    "Invalid HTTP header field was received", naming `upgrade`. With
    `--http1.1` the same request is answered `101`.
  - Who meets it: a client that asks the WebSocket route over HTTP/2
    and passes its admission, that is, a signed-in member of the
    incident who sends a hand-made request. A browser does not: the
    listener does not announce the extended CONNECT protocol, and
    Chromium opened its WebSocket over HTTP/1.1 (F-94). The tree's Go
    clients of the route are unaffected: the rows that open it passed
    (section 12).
  - The release package smoke sends two hand-made WebSocket requests
    with `curl`. By reading, both end before `ws.Accept`: the first at
    the Origin check with `403`, the second at session authentication,
    and the smoke asks of the second only that it is not `403`. Not
    run (K-63).
  - Corrected 2026-12-28 (F-97). This bullet said that no adopted
    sentence covers a request that passes admission and is not an
    HTTP/1.1 upgrade. One does: the last sentence of Core 01
    REQ-01-708 gives it to the WebSocket transport, "outside this
    contract". Q-14 asked, and is answered.
- **F-96. The threat model named the header limit as the only control
  on slow and idle connections.** Class: projection that WS-17 makes
  false, found 2026-12-28 by a search for the removed option's name;
  repaired (D-71). `contracts/security/threat-model.v1.json`, entry
  B01-D2, "Slow-body and idle-connection exhaustion", had the control
  "`ReadHeaderTimeout` only", no verification hook and the status
  `gap`. With the idle limit that sentence is false. The model has no
  entry for abuse of HTTP/2 itself (K-64). Nothing else in
  `contracts/`, in the telemetry code or in the schemas records or
  assumes a request's HTTP version (searched).
- **F-97. The candidate answers to a WebSocket request over HTTP/2,
  and what the adopted text already says of it.** Class: examination
  for Q-14, 2026-12-28; read, and run in scratch against the built
  listener of WS-17 with the host's `curl` 8.18.
  - The adopted text. Core 01 REQ-01-708 ends: "A request admitted
    through step 5 that is not a valid WebSocket opening handshake
    (RFC 6455 §4.2.1) is rejected by the WebSocket transport outside
    this contract." A request over HTTP/2 is no such handshake: RFC
    6455 §4.2.1 asks for an `Upgrade` and a `Connection` field, and
    HTTP/2 carries neither. So the transport's rejection of it is
    already outside the route's contract, and a well-formed plain
    rejection needs no unit. F-95 and the first form of Q-14 said
    otherwise, and were wrong in that. An answer in the common error
    envelope would be a step of REQ-01-708, and would need a unit.
  - What reaches the handler. `curl` leaves the `Connection` and
    `Upgrade` fields out of a request it sends over HTTP/2, so the
    handler sees `Sec-WebSocket-Key` and `Sec-WebSocket-Version`
    alone. By reading Go's source, not run: an HTTP/2 request that
    does carry one of those two fields never reaches a handler, and
    Go's server answers it `400` itself
    (`checkValidHTTP2RequestHeaders`).
  - The library's answers over HTTP/1.1, read: `426` with the
    `Connection` and `Upgrade` fields for a request without the
    upgrade tokens, `405` for a method other than `GET`, `400` for a
    wrong version or a faulty key. All are plain text.
  - Four forms, run over HTTP/2. Today's: `426` with the `Upgrade`
    field, and `curl` ends with error 16. A plain `400`, a plain `426`
    and a plain `505`, each sent before the library and without the
    field: `curl` ends with 0 and holds the body. Over HTTP/1.1 every
    form answers `101`.
  - Why not the other three. RFC 9110 §15.5.22 says a `426` MUST
    carry an `Upgrade` field, which HTTP/2 forbids, so no `426` over
    HTTP/2 conforms. The HTTP telemetry counts a status of 500 or
    above as `failed`, and the server does support HTTP/2 on its
    other routes, so `505` would report a server failure that is
    none. HTTP/2's own refusal, `RST_STREAM` with
    `HTTP_1_1_REQUIRED`, is not open to a handler in the pinned Go:
    its server never sends that code, and a handler that panics
    resets the stream with `INTERNAL_ERROR`.
  - What the route records. The collaboration route counts a failed
    accept as lifecycle result `failed`, whatever the transport
    answered. Not examined: whether that word fits a client's faulty
    request. It is as it was before WS-17.
  - The wrapper has one registered row, with one test
    (`TestConnectionFrameIOAndOrigin`); no test asks `ws.Accept` with
    a request that is no upgrade.
- **F-98. What the build of WS-18 found.** Class: build findings,
  2026-12-28; run, and read.
  - The answer, through WS-17's built listener with the host's `curl`
    8.18 (scratch): over HTTP/2 the hand-made request is answered
    `400` with the fields `content-type`, `x-content-type-options`,
    `content-length` and `date` and the line "a WebSocket opens over
    HTTP/1.1 only", and `curl` ends with 0. With `--http1.1` it is
    answered `101`, as before.
  - Go's HTTP/2 client hides the field the fix is about. The pinned
    Go's client deletes the connection-specific fields, `Upgrade`
    among them, from a response before its caller sees it
    (`transport.go`, after go.dev/issue/81115). The test's first form
    read the client's response for the field, and a planted fault
    that set `Upgrade` on the `400` passed it. The check now reads the
    header `Accept` wrote, taken in the handler. Go's server does send
    the field: `curl` named it (F-95).
  - Eight one-line faults in the wrapper, run through `go test
    -overlay`, each fail the registered test: no check; status `426`;
    status `505`; an `Upgrade` field on the `400`; HTTP/2 let through;
    HTTP/1.1 refused, which fails the two cases that open a
    WebSocket; no error returned; another body.
  - The registered row through Make, with the check removed from the
    tree's file: failed, `test_assertion_failure`, "status = 426, want
    400". The file was put back byte for byte, and the row then
    passed from the cache entry of the run before.
  - The wrapper's one row is placed `full`: `make check` does not run
    it, `make ci` and an owner's slice do (K-65).
  - A request over HTTP/1.0 stays with the library, which answers it
    `426` without the two fields. Not changed, and not run.
  - The threat model cites the wrapper by line. Its entry B01-T2
    names the Origin check as `ws.go:59-65`, exact before this change,
    which moves the function to lines 72 to 78. Thirteen entries of
    the model cite code by line, and no tool reads a citation against
    the code. Repaired (D-73).
  - Searched, as section 9 asks: `contracts/`,
    `tools/release-evidence/`, `tools/harness`, the web client,
    `internal` and `cmd` hold no sentence and no client that states or
    expects the library's `426`.
- **F-99. The release smokes fail on `main` since WS-8's merge: the
  package tool copies a contract deck under its old name.** Class:
  defect left by WS-8, found 2026-12-28 by the run that K-63 asked
  for; read, and run once.
  - Read before the run, what speaks to the packaged listener. `curl`
    without a version, so HTTP/2 now: the readiness wait of
    `deploy/mvp/scripts/package.sh` in all three smokes; the status
    waits, the asset request and the two WebSocket probes of
    `check-standup-package-smoke.sh`, which the package and the
    reference-pack rows both run; the status polls of
    `check-standup-operational-recovery-smoke.sh`. Node's
    `https.request` and `fetch` in the recovery and reference-pack
    scenarios, HTTP/1.1 by reading. No adopted sentence prescribes the
    two WebSocket probes.
  - The run. `make test-slice OWNER=harness.release ROWS=` the rows
    `harness.release.behavior.standup_package`,
    `harness.release.behavior.reference_pack_package` and
    `harness.release.behavior.operational_recovery_package`, in the
    worktree at `3b75c0d26` with a clean tree, run id
    `rb-k63-release-smokes-20261228a`. The host was quiet: CPU
    pressure 0.01 at the start, no other session's harness run, up
    1.1 days. It took 184 s. Of 16 units 13 passed, the application
    image (64 s) and the package (71 s) among them. The three smoke
    units failed, each `artifact` / `artifact_error`, 33 to 40 s after
    it began. The run's cleanup passed and left no container, network
    or volume.
  - Where. Each smoke installed the release, built the client probe
    and the render probe, and stopped 3 s later with "Package platform
    failed: artifact/artifact_error". The next statements of `prepare`
    in `tools/release-evidence/package-platform.mjs` copy two fixtures,
    and line 123 copies
    `contracts/report-composition/fixtures/full-map.v2.json`. Commit
    `8a5920047` (WS-8) renamed the shared contract decks from
    `.v2.json` to `.v3.json` and did not change this file. Node's
    `copyFileSync` on the absent path fails with `ENOENT`, which the
    tool classes as it reported (run). The tool prints a class and no
    path, so the line is read, not printed.
  - No server had started and the listener was never asked: the run
    says nothing on HTTP/2 (K-63).
  - Extent. Each of the 41 paths that `8a5920047` deleted or renamed
    was searched by its full old path over every tracked file outside
    `docs`: this line is the only one left. The old directory name
    `report-builder/v3` and the other `.v2.json` deck names occur
    nowhere. The render probe reads the copy as
    `/probe-fixtures/deck.v2.json` (`tools/renderprobe/main.go`, line
    78), a name of the probe's own; the deck stage request's schema id
    is `v1` in the product, the renderer and the probe alike. By
    reading, the repair is the one source path. Not run: the smokes
    with the path repaired.
  - Why no run caught it. `make test-affected`, for the tool and for
    the fixture, names none of the three smoke rows under
    `TARGET=check` or `TARGET=ci` (run 2026-12-28: 18 and 46 rows for
    the tool, 60 and 446 for the fixture). The rows run in
    `make release-check` and by name. The tool's own test,
    `tools/release-evidence/tests/test-package-platform.mjs`, calls
    the render probe's function and not `prepare`.
  - Since when: `main` from the merge `5efa0f2a4` (2026-12-28). This
    plan's last release check, on 2026-12-27, predates it.
- **F-100. The repaired tree's runs: the release smokes pass, with
  the packaged image behind the HTTP/2 listener.** Class: build
  finding, K-66, 2026-12-28; runs in the worktree on the branch
  `rb-authoring-k66-package-tool-deck`, the tree of `3b75c0d26` with
  the three changed lines of D-75.
  - `make lint CHECK=scripts` passes. `make test-slice AFFECTED=check`
    over the two changed files: 29 rows in 48 units passed, 25 of the
    units run fresh.
  - The release owner's three rows that `make test-affected TARGET=ci`
    names and the check set does not hold, run by name:
    `package_readiness_contract`, which runs the tool's own test,
    `release_license_report` and `release_sbom`. All three passed.
  - The three smoke rows, run id `rb-k66-release-smokes-20261228a`, on
    a quiet host (CPU pressure 0.47 at the start, no other session's
    harness run, up 1.1 days): all three passed, 485 s in all. The
    package took 85 s; the package smoke 290 s, the operational
    recovery smoke 341 s and the reference-pack smoke 395 s, run
    together.
  - The render probe exported the renamed deck inside the image: its
    qualification passed, `deck_pdf` among its three operations with
    62,758 bytes and two fresh attempts.
  - For K-63. Every request the smokes send was answered as each
    smoke expects by a listener that offers HTTP/2: the readiness and
    status waits, the root page and an asset, and the two WebSocket
    probes, `403` for the untrusted origin and not `403` for the
    configured one. The client probe's HTTPS and WebSocket exchange
    passed. The run keeps no record of a request's protocol: that
    `curl` 8.18 selects HTTP/2 from this listener is F-94's scratch
    run, and that the Go and Node clients speak HTTP/1.1 is read.
  - Not run: `make release-check` as a whole, so the release rows
    beyond these six; the other 25 rows that
    `make test-affected TARGET=ci` names for any change and the check
    set does not hold; `make check`; `make ci`.
  - What stays. `prepare` still runs nowhere before the release
    smokes: the tool's own test does not call it, and no check or ci
    unit holds the deck it copies (K-67).
- **F-101. What can meet a stale path of the package tool before
  release.** Class: reading and planning finding, K-67, 2026-12-28;
  the tree of `2f2b6a4ac`, with one probe line in one file for each
  probe, restored afterwards.
  - The tool's own test runs in every `make ci`.
    `tools/release-evidence/tests/test-package-platform.mjs` is a
    backing script of the operation
    `harness.assurance_release_readiness_evidence`, the row
    `harness.release.behavior.package_readiness_contract`, placed
    `full`. The unit's cache policy is `none`, so it runs each time it
    is selected, about 140 s. The test imports `rendererProbe` alone
    and never reaches `prepare`.
  - `prepare` cannot be called from a test as it stands: the copy of
    the two fixtures sits inside the tool's `main`, after the Go
    archive check and two probe builds.
  - The staged names are written twice: in the tool's copy, and in the
    render probe's read paths, in Go.
  - A reads directive alone catches nothing here. The harness
    specification has "A directive that names nothing in the snapshot
    fails planning with a configuration error naming the file; it
    never widens a key." That holds for a unit with a closure. This
    unit has none, since its result is never reused. Run with a
    directive in the tool that named the deck's old name: the
    readiness row passed (142 s), and so did the check rows the deck
    reaches (71 rows in 64 units). `make test-affected` listed the
    unit as `closure_unknown`, always selected, and reported no error.
  - What a directive does: the affected listing follows it. With one
    that names the two fixtures, a change to either picks the
    readiness unit for `TARGET=ci`: the deck, 92 to 93 units; the
    Reporting vector, 76 to 77; about 144 s estimated. For
    `TARGET=check` nothing changes, 49 units either way: no check unit
    follows the tool's module closure.
  - A smoke cannot join `check` or `ci` without a specification
    change. The harness specification has "`release-check` selects
    release-only work (the package producer and consumers, supply
    chain, cryptographic policy and SeaweedFS)" and "each through a
    fixed selection with no catalog tier".
  - A row in `make check` for a staging test would need a new
    operation in `tools/harness_work_graph_owner.json` and a catalog
    row. Not sized. An earlier edit of that file took the `ci`
    affected set from 66 to 97 units, once (2026-12-01).
  - Not run: nothing is built. The probes were ten planning
    listings and two runs.
- **F-102. The package tool's fixture copy runs in its own test.**
  Class: build finding, WS-19, 2026-12-28; branch
  `rb-authoring-ws19-package-staging-test` at `b9cc20ddd`, three
  files, since committed as `c309dd686`.
  - The render probe takes no argument, by design. Its package
    comment has "It accepts no commands, credentials, paths or product
    data.", and it answers any argument with `unexpected_arguments`.
    The option the maintainer chose for K-67 said the tool would pass
    the staged paths as arguments. That sentence was written before
    the probe was read and should not have been offered (D-77).
  - Built in `tools/release-evidence/package-platform.mjs`: one table
    of the two staged names and the repository file staged as each,
    with a reads directive that names both files, and an exported
    `stageRenderFixtures`, which `prepare` calls. A source is found
    from the tool's own place in the tree, no longer from the working
    directory.
  - The staged names are now `reporting-vector.json` and
    `contract-deck.json`; they were `slidev-source.v2.json` and
    `deck.v3.json`. `tools/renderprobe/main.go` reads the new names.
    No other tracked file outside `docs/` held the old staged names
    or the folder's two names.
  - New case in `tools/release-evidence/tests/test-package-platform.mjs`:
    it stages into a scratch folder and checks the folder's mode, the
    two names, each file's read-only mode, and what the probe requires
    of each file before it renders: two slides and source lines in the
    vector, a slide in the deck.
  - Runs, each through Make in the worktree:
    `make lint CHECK=scripts`, pass;
    the release owner's three rows of `ci` by name
    (`package_readiness_contract`, `release_license_report`,
    `release_sbom`), pass in 131 s;
    `make test-slice AFFECTED=check` over the three files, pass,
    29 rows.
  - Three planted defects, each in the tool's table, each restored
    with the tree's difference compared afterwards. Each time the
    readiness row failed, `test_assertion_failure`, in the new case
    alone:
    the deck under its old name `full-map.v2.json`, which is K-66's
    defect, "ENOENT: no such file or directory, copyfile";
    the deck staged as `deck.v3.json`, the comparison of the two
    names;
    the vector's source swapped for the deck, a `TypeError` at the
    vector's check, not an assertion's message.
  - The three smoke rows, once, run id
    `rb-ws19-release-smokes-20261228a`: pass in 519 s, beside three other sessions' harness runs with the
    host's CPU pressure low (3.3 over the last minute at the start).
    `standup_package` took 302 s, `operational_recovery_package` 347 s
    and `reference_pack_package` 409 s. The packaged probe read both
    files under their new names: its qualification passed, and the
    deck's PDF is 62,758 bytes, as in F-100.
  - The affected listing on the built tree: a change to the deck picks the
    readiness unit for `TARGET=ci`, 93 units, and no unit of it for
    `TARGET=check`, 49; a change to the Reporting vector, 77 units for
    `ci` with the unit and 45 for `check` without. The unit is listed
    as affected by the change, about 144 s estimated, not as always
    selected.
  - What stays outside every test before the smokes: the two paths
    the probe reads, in Go. A name changed in the probe alone stops
    the smokes and nothing earlier.
  - Seen in passing, not examined: the task surface's target
    `credential-capacity-assessment` lists the tool, the probe and the
    Reporting vector among its backing scripts, and not the contract
    deck (K-68).
  - Not run: `make check`, `make ci` and `make release-check` as
    wholes.
- **F-103. No adopted clause keeps the WebSocket wrapper's row out of
  `make check`; one sentence can be read to ask for a unit first.**
  Class: reading finding, K-65, 2026-12-28.
  - The row is
    `platform.ws.support_unit.generic_transport_frame_io_and_origin_f9129f9942`
    in `tools/test_families/platform.ws.json`: Go, the package
    `./internal/platform/ws`, evidence class `unit`, no service,
    placed `full`.
  - TH-HARNESS-REQ-800: "Every active test-family row MUST declare
    exactly one `aggregate_placement` from the closed set `fast`,
    `standard`, `full`, or `explicit_only`." A placement is the row's
    own declaration.
  - TH-HARNESS-REQ-054 names what MUST be `full`: "Other
    browser-support self-tests; Go fixture, lifecycle, and
    test-service self-tests; command-surface, evidence-accounting,
    and catalog regression suites; and shared test-utils self-tests",
    and "Raw Go groups testing configuration fixtures, suite services
    and failure helpers, integration helpers, and process helpers".
    The wrapper is product code under `internal/platform` and is none
    of these. The specification names neither the wrapper, its
    package nor its row.
  - TH-HARNESS-REQ-066 has "A move that changes command grammar,
    result schema, authorization outcome, runtime-binary use, public
    target membership, aggregate placement, graph topology, fixture
    lifecycle, or retained artifact shape is a public harness behavior
    change and MUST be specified in this NLSpec before
    implementation." The requirement opens "When production code or
    tests move across packages", and the sentence before this one is
    about "A path-only test move". Read so, it binds a test that
    moves, and this row's test stays where it is. Read wider, it
    binds any change of a placement, and K-65 then needs a unit of the
    harness specification first. The plan takes the first reading;
    the second is the maintainer's to name (D-78).
  - Counted in the family files: of the 97 Go unit rows of platform
    owners, 92 are `fast`, 4 `full` and 1 `standard`; of the 40 rows
    in families named `support_unit`, 12 are `fast`. The listener's
    row for AC-704, added by WS-17, is `fast`.
  - Six commits since 2026-11-24 changed the placement of a row that
    existed, two of them rows of product modules (`ffcc13d71`,
    `f7484bd7a`). Whether a specification change went with each was
    not read.
  - REQ-066's table gives the validation of a catalog-only change:
    "`make source-check CHECK=schema`, `make source-check
    CHECK=catalog`, and the affected owner slice"; a generated
    artifact adds `make source-check CHECK=generated`.
  - Not read: why the row was placed `full`.
- **F-104. The unused export is removed; a report builder test met on
  the way waits one timer tick for a digest.** Class: build finding,
  K-58, 2026-12-28; the worktree, one file beside WS-19's three,
  since committed as `cfe4d69c0` above WS-19's commit.
  - `textLimit` in `apps/web/src/reportBuilder/model/deckEdits.ts`
    loses its `export` keyword. `setTextContent`, in the same file,
    is its one caller. A search of every tracked file finds no other
    mention outside this tracker.
  - Runs, each through Make in the worktree:
    `make lint CHECK=types`, pass;
    `make frontend-fallow-static`, pass, where it had reported the
    export on `main` (K-58);
    `make test-slice AFFECTED=check` over the file, 150 rows in 40
    units: 149 pass and one fails.
  - The failing row is
    `module.reportcomposition.frontend.open_deck_holds_the_deck_states_regions_drawer_c_71c091dbf1`,
    in the case "inserts a record as a text block with a sources
    entry per copied field, and lists the drawing insertions as
    unavailable" of `deck/OpenDeck.test.tsx`: "expected [ '' ] to
    deeply equal [ '', …(1) ]" at line 1581, after 33 ms. One block
    where two are expected.
  - Read in the test and the product: the case selects the insertion
    and waits one zero-delay timer. The insertion first awaits a
    SHA-256 of the copied text from `crypto.subtle.digest`
    (`model/sha256.ts`), which does not end within a tick by any
    rule. When it ends after the timer, the block is not yet added.
    The lines are from `ffcc13d71` (2026-12-19); line 1648 of the
    file waits the same way.
  - When the unit was admitted, the host's CPU pressure was 23
    percent, with two other sessions' runs active.
  - Run alone on the same tree, the row passes: executed, not
    answered from the cache, in 2 s.
  - So, by reading: the failure is the case's own race, and not the
    removed keyword. It is not proved by a forced ordering (K-69).
  - Not run: the further 60 units that the listing gives the file for
    `ci`, 31 browser groups among them. The change removes a keyword
    that no file imports, and the types lint and the dead-code
    analysis are the checks that can tell.

- **F-105. The WebSocket wrapper's row is in the plan of `make
  check`.** Class: build finding, WS-20, 2026-12-28; the worktree,
  branch `rb-authoring-ws20-ws-row-in-check` cut at `3d0de61d1`, two
  files. Committed there on 2026-12-29 as `a09138b64`, on the tree the
  runs below passed on, and on `main` since the same day.
  - `tools/test_families/platform.ws.json`: the family's one row,
    `platform.ws.support_unit.generic_transport_frame_io_and_origin_f9129f9942`,
    has `aggregate_placement` `fast` where it had `full`.
    `make generate` then wrote two lines of
    `tools/execution_topology_render_index.json`, the input digest
    and one hash, and no other file.
  - `make target-plan` lists the row, placed `fast`, in the plans of
    `check`, `test-fast` and `ci`. The plan of `check` holds 2,110
    rows in 409 units.
  - `make test-affected` over the two files names 34 units for
    `check` and 65 for `ci`. Neither listing names the wrapper's own
    Go unit: the placement is not among that unit's inputs, so its
    key is the one WS-18's runs had.
  - Runs, each through Make in the worktree, in the order
    TH-HARNESS-REQ-066's table gives for a catalog change:
    `make source-check CHECK=schema`, pass;
    `make source-check CHECK=catalog`, pass;
    `make source-check CHECK=generated`, pass;
    `make test-slice OWNER=platform.ws`, pass, its one unit answered
    from the cache;
    the same slice with `CARTULARY_HARNESS_CACHE_MODE=off`, pass, the
    row executed in 397 ms;
    `make test-slice AFFECTED=ci` over the two files, pass: 56 rows in
    86 units, of which 32 executed on a cache miss, 5 were answered
    from the cache and 49 ran outside it, in 172 s.
  - The `ci` selection was run in place of the `check` one because
    five Go harness units that read the two files are in `ci` only
    (owners `harness.evidence_accounting`, `harness.browser` and
    `harness.command_surface`).
  - The run held 86 units where the listing names 65. Which units
    make the difference was not examined.
  - The host's CPU pressure was 2 percent when the runs ended.
  - Not run: `make check` and `make ci` as wholes. That `make check`
    runs the row rests on the planner's listing and on the owner's
    slice, not on a run of `make check`.

- **F-106. The telemetry check keeps one language's usual name out of
  the builder.** Class: constraint, found on 2026-12-28 while AL-6 was
  drafted. Read in `contracts/otel/import_boundary.json` and
  `tools/otel/check-otel-conformance.mjs`.
  - The check reads every authored source file under `apps/web/src`
    and `packages`, tests and generated files apart, and every text
    file of the built bundle. It lowers the text and refuses fifteen
    substrings, `splunk` among them.
  - The slide kit and the builder are under those two roots. So
    neither a stored value nor a label of the builder can hold that
    word, in any letter case.
  - The installed Shiki grammar for the language holds the word 19
    times, in its name and its scope names (K-33).
  - D-5 named the seven languages and not their stored names. The
    draft of AL-6 stores `spl`, the language's own short name (D-80).

- **F-107. The installed tokenizer takes cubic time on one hostile
  line of shell.** Class: hazard, measured in scratch space on
  2026-12-28 while AL-6 was drafted; nothing in the project changed.
  Shiki 4.5.0 from the lockfile's install, its JavaScript regex
  engine, the seven grammars of D-5, the library's own limits off.
  - Each grammar read 1,359 lines of about 5,000 scalar values: each
    of the 95 printable ASCII characters repeated, and 1,264 pairs and
    short sequences repeated.
  - Shell: a line of 5,000 `<` took 23.6 s. Halving the line divides
    the time by about eight: 2,500 took 3.0 s, 1,250 took 374 ms and
    625 took 54 ms. 77 of the 95 one-character lines and 535 of the
    1,264 others took over 50 ms, and four took over a second.
  - The other six stayed under 65 ms on every line tried: PowerShell
    65, SPL 57, log 25, SQL 21, Kusto 12, JSON 9.
  - The search is not a proof. A grammar is some hundreds of patterns
    for a backtracking engine, and another line may cost more in any
    of the seven.
  - Why it matters: a text block holds 5,000 scalar values and a whole
    document 4 MiB (Table 13-A), so one deck has room for about 800
    such lines, and Core 04 REQ-04-046d names deck documents hostile
    input. A deck saved without the builder could hold the tab of
    everyone who opens it, and its export.
  - The library has two limits. By default it gives up on a line after
    500 ms, so a drawing would depend on the machine, and the builder
    and an export could color one deck differently. The other is a
    line length at which a line is left in one color; it is off by
    default. Tried at 160 and 320: the long line is one uncolored
    token, and the lines after it keep their colors.
  - With lines of at most 160 the worst block found took 34 ms, with
    320 it took 103 ms, and with 640 it took 363 ms.
  - So the draft of AL-6 requires the work to grow in proportion to
    the text, and Q-15 asks which tokenizer WS-9 uses (K-70).

- **F-108. Design measures slide text against the slide background,
  and the slide kit draws text on fills too.** Class: specification
  gap, found on 2026-12-28 while AL-6 was drafted.
  - Design §13.2: "Every text color of the slide theme MUST have a
    contrast ratio of at least 4.5:1 against the slide background".
  - A code block's background is `#f0f4f8`, not the paper. A color at
    exactly 4.5:1 on the paper is 4.07:1 there.
  - Read as written, the sentence fails text the kit draws today: a
    badge's white label stands on its fill and has no contrast with
    the paper. The kit's tests measure such text against its fill
    (`drawing.test.ts`, `flowchart-edit.test.ts`).
  - The theme's four inks on the code background: red 5.91, blue 7.37,
    navy 13.92, grey 6.99.
  - G-9's criterion asks for 4.5:1 "on the code background". Only a
    Design sentence makes that a rule: Composition states no contrast
    and never cites Design. Part AL-6b drafts it.
  - Not checked: every text of every diagram type against the fill
    under it.

- **F-109. A prototype of the slide kit's own readers, measured
  beside the library.** Class: measurement for Q-15, 2026-12-29, in scratch
  space; nothing in the project changed and no dependency was added.
  Node on this host, not a browser.
  - The prototype: one scanner that passes over the text once, and a
    table for each of the seven languages (its comment marks, its
    string forms, a keyword list, a few flags). 125 lines, 8.4 KB,
    3.0 KB gzipped, no tests. Kinds: comment, string, constant,
    keyword, variable and command; the rest is plain.
  - Hostile lines of 5,000 scalar values: the 1,359 of F-107 and 60
    more aimed at this reader's own patterns. The worst took 2.1 ms
    (PowerShell); the other six languages stayed under 1.5 ms. The
    library's worst was 23.6 s.
  - Growth, on lines of 100,000 to 400,000 values, 68 per language: a
    fourfold line took at most 7.2 times as long. Proportional is 4
    and quadratic is 16. Why it is above 4 was not examined; the list
    of tokens grows with the line.
  - A full block of ordinary text, a sample repeated to 5,000 values:
    the prototype 0.3 to 0.8 ms, the library 0.8 to 4.3 ms. First use
    of a language: the library 2 to 69 ms, the prototype under 3 ms.
  - One trap met while writing it. A pattern for `${name}` that
    required the closing brace scanned to the line's end and failed,
    at every `$`: quadratic. The form that takes the brace as optional
    cannot fail after a long scan. The rule this gives WS-9: every
    step consumes at least one character, and no pattern scans without
    bound and then fails.
  - What the library reads and the prototype does not: text inside
    `$( )` within a string, a here-document (the prototype reads its
    body as commands), PowerShell member names and hashtable keys, SQL
    column references.
  - Compared kind for kind through one scope map, the two agree on 52
    to 97 percent of the characters of seven samples. The figure
    depends on that map, which was written in minutes. The library's
    grammars name their scopes differently (the log grammar marks a
    time stamp as a comment), so the kit would need a map for each.
  - The library's stock light theme uses nine colors on the samples,
    and four are under 4.5:1 on the code background (4.36, 4.19, 4.14
    and 3.16). Trial colors for the six kinds were all 6.4:1 or more
    there; they are not chosen.
  - Of the files the library would bundle, seven grammars and ten
    packages, only the SPL grammar holds a word the telemetry check
    refuses (F-106).
  - A picture of the seven samples colored both ways was shown to the
    maintainer with the question. The scratch files do not outlive the
    session; this entry is what remains of them.

- **F-110. Two sentences of the AL-6 draft did not hold.** Class: the
  recheck before applying, 2026-12-29. Both were corrected and the
  maintainer adopted the corrected words (D-82).
  - The draft of REQ-RC-100a said "every character of the block is
    drawn". REQ-RC-108 stores a variation selector and does not draw
    it. The adopted sentence says that a colored block draws the
    characters that the same block with `null` draws, each where that
    block draws it, and that coloring adds and drops none.
  - The draft of `RC-FIX-130` asked that coloring 5,000 scalar values
    take less than three times as long as 2,500. Run on the prototype
    of F-109, which is proportional by how it is built, the ratio was 3
    or more on 7 of 3,059 texts with the best of 5 timings and on 1
    with the best of 25: each timing is a tenth of a millisecond, and
    the timer's noise decides. A test of that sentence would fail some
    runs for no fault.
  - The adopted row compares a text repeated sixteen times with the
    text once and asks for less than sixty-four times as long.
    Proportional work gives 16 and quadratic work 256. Two passes over
    3,087 texts gave at most 28.1 and 22.3, and none at 32 or more.
  - The draft's own note 7 had read "MUST NOT move or resize a
    character" as leaving a token's weight and slant free. That still
    holds only where the weight changes no character's place. WS-9
    proves that for each weight it uses, by the positions of the
    characters and not by reasoning about the face.
- **F-111. Typing beside the largest colored block is far inside the
  budget, by a probe.** Class: measurement, 2026-12-29, WS-9. G-9
  asks that typing in a text block that holds a code block of the
  largest size still meet AC-693's budget: 100 ms at the 95th
  percentile, from the accepted key to the second painted frame.
  AC-693's own row types into a short block. It passes on WS-9's
  tree, at 31.4 ms over 100 keys. Its helper also asks that the text
  box lie inside the slide's frame, and a text box that holds 4,900
  characters is taller than the slide, so for such a block the helper
  never reports a paint.
  A temporary probe in the new browser test timed the same two marks
  without that condition: one text block that holds a code block of
  about 4,900 characters and a paragraph after it, the key `x` typed
  at the end of the text 60 times after one warm-up, at 1920 by 1080,
  in the harness's Chromium on this host.

  | Code block | Language | Tokens | p50 ms | p95 ms | Largest ms |
  | --- | --- | --- | --- | --- | --- |
  | `a 1` repeated, one line | none | 0 | 29 | 30 | 31 |
  | The same | `shell` | 1,226 | 24 | 26 | 31 |
  | `-'` repeated, one line | `shell` | 1,225 | 25 | 27 | 28 |
  | `"a":1,` repeated, one line | `json` | 1,632 | 28 | 28 | 39 |
  | `a 1` repeated, one line | `kql` | 1,225 | 25 | 26 | 34 |
  | A time and `x=1` repeated, one line | `log` | 1,128 | 24 | 25 | 25 |
  | `a 1` repeated, a line each | none | 0 | 29 | 29 | 29 |
  | The same | `sql` | 1,225 | 21 | 22 | 24 |

  Coloring adds no time that the probe can see: the blocks with no
  language are not the faster ones, and every figure is under a third
  of the budget. The probe was removed and the test file compared
  byte for byte with its copy. No registered row holds this
  measurement (K-72).
- **F-112. A list's numbers are typed today, and adopted text makes
  lists that start above 1.** Class: reading, 2026-12-29, the draft of
  AL-7. REQ-RC-109 reads "a number of at most 15 digits, `.` and a
  space" at a line start and stores it as the item's `marker`, so the
  analyst types every number, and a list starts and goes on as typed.
  REQ-RC-143 continues an event map's key "in the next block", and the
  builder writes each of its items' markers from the event's number
  (`drawer/eventMap.ts`), so a list whose first marker is above 1 is
  ordinary content that the builder itself makes. Those are the two
  places where the builder writes a numbered item's marker. An editor
  that numbers lists must therefore say where a list starts and when
  it is numbered again. The third paragraph of AL-7a's REQ-RC-109 says
  both, and AL-7c gives the analyst the start.
- **F-113. A paragraph stores no empty line, and an editor shows
  one.** Class: reading, 2026-12-29, the draft of AL-7. Table 7-F1a
  gives a paragraph 1 or more lines and a line 1 or more inline items,
  and a run's `text` holds at least one scalar value, so neither an
  empty paragraph nor an empty line inside one can be stored. A strip
  segment holds at least one scalar value too. A code block's `text`
  and a list item's `content` can be empty. While the caret stands in
  a new, empty paragraph, the editor shows a line that the document
  does not hold; D-57 already stores nothing for a line break typed at
  the end of a block. Three things follow. The draft does not promise
  that a command keeps every line end, since a code block's empty line
  has no place in a paragraph. A block in edit can be one line taller
  than its drawing, which is the first case for AL-7b's sentence on
  1 CSS px (K-73). And WS-10 has to keep the editor's state and the
  stored content apart for such a line.
- **F-114. The selector rule binds the editor.** Class: reading,
  2026-12-29, the draft of AL-7. REQ-RC-108: "The builder and the
  renderer MUST draw slide text … as the stored text without those
  characters". The slide kit meets it by leaving variation selectors
  out of the text nodes it makes. An editor's text nodes hold the
  stored characters, so it draws a selector unless it hides it, and a
  hidden character can still change the glyph before it. Not tried. It
  is one of the cases of K-73.
  Tried on 2026-12-29: hidden, a selector moves nothing and changes no
  pixel (F-116), and the caret beside one needs care (F-118).
- **F-115. The editor needs seven packages, not nine.** Class: run in
  scratch, 2026-12-29 (K-73). `prosemirror-model` 1.26.0,
  `prosemirror-state` 1.4.4, `prosemirror-view` 1.46.0,
  `prosemirror-transform` 1.14.0, `prosemirror-keymap` 1.2.3,
  `prosemirror-commands` 1.7.3 and `prosemirror-history` 1.5.3, with
  their dependencies `orderedmap` 2.1.1, `rope-sequence` 1.3.4 and
  `w3c-keyname` 2.2.8. Each is MIT, holds its license file and has no
  install script. `w3c-keyname` is in the lockfile at that version
  already, through CodeMirror, so nine entries are new. Bundled for the
  browser and minified they are 215,172 bytes, 65,972 gzipped.
  `prosemirror-schema-list` and `prosemirror-inputrules`, which WS-0
  counted, are not needed: a list of Table 7-F1 is flat, and AL-7a
  reads no typed form. With them the same bundle is 228,694 and 70,391
  bytes.
- **F-116. The editor draws text where the slide kit draws it.** Class:
  run in scratch, 2026-12-29, Chromium 153.0.8010.12 (K-73). The
  prototype gives the editor the kit's elements, classes and
  stylesheet, inside the slide's shadow root. It was compared with a
  fresh drawing by the kit, for each character's rectangle, each box,
  the block's height, the block below and the pixels.
  - Opening: 23 texts in 6 arrangements, 138 openings: small, normal
    and large text, a small column that is fitted, the editor in the
    drawn block, and the editor in a layer over it. The texts hold
    every form of Tables 7-F1 to 7-F1h, a list from 8 with markers of
    up to 14 digits, code in all seven languages, variation selectors
    in each place, other scripts, 5,000 characters and 2,000 parts.
    With the kit as it is on `main`, 24 openings move text, all of four
    kinds that F-117 names. With F-117 repaired in a scratch copy of
    the kit, none moves a character or a box, and no pixel differs.
  - Typing: 241 keys from a real keyboard in 21 cases, compared after
    each key, with F-117 repaired. 230 keys moved nothing. The other
    11 each left the caret in something the document cannot hold: a
    new paragraph or line without characters (9 keys, 27 or 37 px for
    what follows), an emptied badge and an emptied strip segment (1
    key each). Once the caret left or a character was typed, the two
    drawings were the same again, to the pixel.
  - The canvas at 41, 63, 77.7 and 100 percent and at three pixel
    densities: no character moves. The editor in the drawn block
    differs in no pixel; in a layer over it, in at most 33.
  - Time for one typed character with its layout, the editor alone:
    0.1 to 0.4 ms in uncolored text up to 5,000 characters, and about
    3 ms, 10.1 at most, in 5,000 characters of colored code (K-72).
- **F-117. The slide kit gives some lines without characters no
  room.** Class: run in scratch, 2026-12-29. A list item without
  content, and one that holds only a badge, has no height, so its
  marker or badge is drawn over the next item's: `2.` and `3.` print
  on each other. A code block whose text ends in a line end is drawn
  without its last line, and an empty one as a bar without a line.
  REQ-RC-100 has a list draw "each item after a bullet" or its
  `marker`, and a code block keep its line ends, so this is a defect
  of the drawing, on the canvas and in the PDF, and no adopted text
  has to change. An analyst reaches it today by typing `- ` with
  nothing after it. The scratch repair is one `min-height` on a list
  item and one line break at the end of such a code block. No fixture
  holds an item without content, by a search of `fixtures` and
  `contracts`; the goldens were not run against the repair.
- **F-118. What the library leaves to the builder.** Class: run in
  scratch, 2026-12-29. Each of these failed first and held after the
  prototype handled it, in under 200 lines in all.
  - A badge's or a swatch's edge has two places for the caret, inside
    it and outside, and the browser takes one for the other. The
    prototype moves the caret over an edge with the arrow keys and
    puts typed text where its own caret stands.
  - Composed text (an input method, or a dead key) went into the
    wrong place beside a badge or a hidden selector, and lost its last
    characters in an empty list item. One character without a width,
    held where the caret stands while the composition lasts, puts it
    right in all ten places tried. This was driven through the
    browser's debugging interface and not with a real input method
    (K-75).
  - A caret that would stand before a variation selector parts it from
    its character. The prototype moves it past.
  - Runs of one kind that stand side by side are joined unless a mark
    tells them apart. Two plain runs carry no mark and are joined, with
    no character moved. An unchanged block stores nothing (AL-7a), so
    this reaches a deck only with another change to that block.
  - The library takes back a caret that jumps to the start of the text
    within 200 ms of focus, so a browser row that presses Home at once
    sees no effect.
- **F-119. What else the caret needs, found while WS-10 was built.**
  Class: run in Chromium, 2026-12-29. Chromium puts no caret before a
  list's first marker and holds no selection that starts there, so
  Ctrl+Home and Ctrl+A in a list missed its first characters. The
  editor sets both itself.
- **F-120. Composed text went wrong in two more places.** Class: run in
  Chromium through its debugging interface, 2026-12-29.
  - The library reads a caret that a key moved only a moment after the
    key. A composition that started within that moment put its text
    where the caret had been, for example between an emoji and its
    hidden selector. The editor now reads the browser's caret when a
    composition starts.
  - While text is composed the library reads the changed run back from
    the page. The marks for bold, italic and code had no rule to be
    read by. Composing after an emoji in bold left the placeholder
    character of F-118 in the stored text, and composing between two
    bold emoji stored text twice. Each run now carries an attribute it
    is read back by, and nothing pasted or dropped is read that way.
  - 32 places are composed into at three speeds and with no pause, and
    each gives the same, right text.
- **F-121. Typing in a long block stays within a third of the budget.**
  Class: run in scratch, 2026-12-29, on the real builder in the pinned
  Chromium at 1920 by 1080, from the key to the second painted frame,
  30 keys a case. The largest time at the 95th percentile is 29.8 ms,
  against 100 ms in AC-693. The cases are code blocks of 4,900
  characters in four languages, with the caret in the code and after
  it, one paragraph of 4,900 characters, 490 lines, 200 list items and
  200 paragraphs. A short paragraph takes 29.7 ms. This is a probe and
  not a row (K-72).
- **F-122. A click on a text block opens its edit, so the block's tools
  left the ribbon.** Class: found by a visual row, 2026-12-29. The row
  clicks a text block and presses Dim. With the text tools alone in the
  ribbon there was no Dim to press. Section 13.2 of Design asks for the
  text tools while text is edited and for Step and Dim on the selected
  block, and the drawing editor already shows both kinds (D-94).
- **F-123. Beside a badge or a swatch, Home, End, Up and Down did not
  leave it.** Class: run in Chromium, 2026-12-29, while a page for the
  try of K-75 was made. Chromium takes each of these boxes for a line of
  its own. Home and End stopped at one, with one character in front of
  the caret where the badge had one, and Shift with them selected no
  further. Down from the first of a line of badges never left it. The
  tests of WS-10 had text between the badges and moved the caret with
  Left and Right, so none showed it. The editor now finds the row itself
  where the caret's row holds a badge or a swatch, from where the
  characters are drawn, and leaves every other row to the browser
  (`slideTextRows.ts`, D-98).
- **F-124. Composed text went wrong in three places more.** Class: as
  F-123.
  - At the first place in a badge or a swatch the browser composed into
    the text or the badge in front of it.
  - In a block that ends in a badge, text composed before the caret was
    moved went into the badge and not behind it.
  - Over a selection that held an emoji with its hidden selector, the
    first composed character stayed in the deck beside the text, and so
    did the selector. Shift+Left over such an emoji left its selector
    out of the selection, so typing over it left one behind as well.
  A composition now takes a selection's place as a typed character does,
  the placeholder of F-118 also holds the first place in a badge or a
  swatch, and no selection starts or ends between a character and its
  selector.
  Proof: 34 ways to move or select, in 13 kinds of line, each typed and
  composed into, at once and after a pause (1,768 cases). Before the
  repair 15 of 216 places in nine kinds of line differed. Of all 442 one
  does now: text composed within milliseconds of a second Ctrl+Left
  between two touching swatches goes to the near side of the gap.
- **F-125. A text block without content has no height on the canvas.**
  Class: run in Chromium and read, 2026-12-29. It was so before WS-10:
  the kit draws nothing for it. It is reached with Tab and not with the
  pointer. Not changed here.
- **F-126. The tables package expects a block of text inside each cell.**
  Class: run in Chromium in scratch space, 2026-12-29, with
  `prosemirror-tables` 1.8.5 over the library versions of WS-10. With a
  cell that holds its text directly, Tab, Shift+Tab and typing worked;
  Up and Down fell to the browser and landed in a neighbor cell, and
  Shift with an arrow key selected no cells. With one block of text
  inside each cell all of them worked, as did dragging across cells and
  Delete, which emptied the selected cells and kept them. A cell drawn
  with that inner block opened for editing with none of 5,013 characters
  moved, over five sample slides. One typed character in a table of 40
  rows and 12 columns took 0.2 ms at the median and 1.1 ms at worst, in
  the scratch editor without the builder around it.
- **F-127. A copy's plain text does not hold a table's cells safely.**
  Class: run in Chromium in scratch space, 2026-12-29. A table copied
  from a web page arrives as plain text with a tab between cells and a
  line end between rows, and a line end inside a cell looks the same as
  the end of a row. Its markup keeps the two apart. Paste without
  formatting hands over the plain text alone, so it gives characters. A
  markup's cells were read in a document of their own: the script and the
  error handler in them did not run, and no request was made. No copy
  from a real spreadsheet was at hand (K-76).
- **F-128. A table of stored widths prints where it is drawn, and a slide
  holds about 36 rows.** Class: run in Chromium in scratch space,
  2026-12-29, on a copy of the slide kit taught to draw a table. Five
  sample slides, one of them 40 rows by 12 columns and one with columns
  thinner than a character, were drawn, printed to PDF by the same
  browser and compared by the measure of `RC-FIX-101`: each page was
  aligned within 1 px. That held for a grid of the kit's own and for the
  browser's fixed table layout alike; the columns of the two differed by
  at most 0.12 px. The trial did not go through the export's own page or
  the sandbox. A titled slide held 33 rows at small text, which the kit
  shrank to 10 px, 17 at normal and 13 at large; without a title 36, 18
  and 14. Laid out as a grid, the browser's table elements kept the roles
  table, row, column heading and cell, in the drawing and in the editor.
- **F-129. The workbook's copy adds an apostrophe before some values, and
  a slide keeps it.** Class: read in Core 03 §11.1, Core 04 REQ-04-053 and
  `packages/grid-adapter/src/clipboardCodec.ts`, and the copy run in Node
  in scratch space, 2026-12-29. A value that starts with `=`, `+`, `-`,
  `@`, a tab or a carriage return is copied with `'` before it, so that a
  spreadsheet does not run it. The copy's markup carries a mark by which
  the workbook's own paste takes it off again; the plain text has none.
  The slide text editor reads the plain text, so a command such as
  `-enc ...` copied from one cell arrives in a slide with an apostrophe the
  record does not hold. By reading, this was so before WS-10 as well. The
  same section has the workbook read one table of a copy's markup
  inertly, and refuse merged cells.
- **F-130. One copied workbook cell carries its markup too.** Class: run
  in the builder's browser row in Chromium, 2026-12-30. A cell that is
  selected and not in edit is copied with the workbook's mark, so the
  builder takes the added apostrophe off for one cell as for several. A
  cell in edit is copied by the browser as the text of its field, without
  markup, so there is no mark and no apostrophe to take off.
- **F-131. A drag of selected slide text does not always start.** Class:
  seen in Chromium in scratch space, 2026-12-29. Whether the browser
  starts to drag a selected word depended on the pointer's timing. The
  editor of WS-10 did the same in one of the drags tried, so tables did
  not bring it. Not explained and not repaired. Cut and paste moves the
  same text.
- **F-132. A narrow column makes a slide's table high.** Class: read and
  run in Chromium, 2026-12-30. Nothing widens a column (REQ-RC-100b), so
  text in a column thinner than a word wraps letter by letter and the row
  grows with it. Only small text is fitted to the slide, as before tables,
  so rows of normal or large text past the slide's edge do not print. The
  slide on the canvas is cut the same way.
- **F-133. Opening a deck does not compare it with its digest.** Class:
  read and run, 2026-12-30. The resource route returns the stored
  document and, beside it, the digest stored with it, and computes none.
  A document changed in the database under an unchanged digest opened in
  the builder. An export does compare the two (`export_store.go`), and
  that deck's export ended in the panel's failure message. So a test that
  compares digests alone does not show that content is equal.
  Examined on 2026-12-31, at the maintainer's word ("Look into it"), in
  two runs of a throwaway test that changed a stored deck by SQL under
  its old digest; the test is removed.
  - Opening gives `200` with the altered document and the old digest.
    Saving what was opened gives `200` and a new digest that matches, so
    the alteration then looks sound and exports. Retiring gives `200`.
    A save of the title alone fails with `composition_digest_mismatch`.
  - An export started before a save had not ended after 16 seconds. By
    reading, it is tried three times, with waits of 5 and 30 seconds.
  - Table 6-G asks for the "REQ-RC-041 digest of `document`", which such
    an answer does not hold. No adopted sentence says what a read does
    then.
  - The server does not write such a deck: it checks each document it
    stores (REQ-RC-042). The database runs with page checksums, so a
    damaged page does not give one either. A change by hand or a faulty
    migration does. Nobody is kept out by it: who changes the document
    may change the digest too.
  - The SHA-256 of 4 MiB took 1.27 ms.
  Repaired by WS-21 the same day (D-111): the database refuses such a
  change. AL-16 (section 7.20) was drafted first and is not adopted.
- **F-134. A Sankey's links are painted over its names.** Class: run,
  2026-12-30. Mermaid appends the names, each with a halo of the slide's
  paper, and then the links at half opacity. So no halo showed, and a
  name took the color of what crossed it. Under one link a name had a
  contrast of 4.7 to 5.1:1, and where two links cross 2.1 to 2.4:1 by
  calculation, 2.2:1 in the pixels of a drawing of thirteen nodes. That
  is under the 4.5:1 of Design §13.2 (AL-6b). D-18 and a comment of the
  kit's test said that a name stands on its halo; it did not until the
  repair of D-105.
- **F-135. A navy box is white on white in Mermaid's comment shapes.**
  Class: run, 2026-12-30. The palette's navy class gives white text for a
  navy fill. The shapes `brace`, `brace-r` and `braces` draw no fill, so
  the label cannot be seen. Half of the label of a `cloud` stands
  outside its shape, in any color, and in navy that half cannot be seen.
  The `>_` that Mermaid draws in a `console` is grey on navy, 1.99:1. The
  builder offers none of these shapes and writes no `shape:` member, so
  an analyst has to type the shape and the class. Nothing is changed.
  Measured again on 2026-12-31 in all 53 shapes of the pinned Mermaid,
  without a color and in the five of the palette. No other shape fell
  short, but `bang` has the fault of `cloud`: Mermaid places both labels
  half their width too far to the left, in every color. The comment shapes
  have no fill in Mermaid's own drawing either: the class gives one, and
  their outline is drawn in short strokes that enclose nothing. Repaired
  by D-109.
- **F-136. A timeline from top to bottom is not drawn.** Class: run,
  2026-12-30. For `timeline TD` the pinned Mermaid names its arrowhead
  `undefined-arrowhead` and its lines ask for `arrowhead`. The kit's
  conversion refuses a line whose arrowhead is not in the drawing
  (`unsupported_svg_marker`), so the block says that the diagram is not
  drawn. REQ-RC-110 allows everything the pinned Mermaid draws within its
  types, but for Table 9-A. Run again on 2026-12-31 with the arrowhead
  named, the drawing had two more faults. A section's heading stood 30 px
  over the end of the slot above it: with one event in each section it
  covered the period and the event before it whole. Mermaid also sizes a
  slot without the lines that a period's name breaks into. And the axis
  began inside the title. Repaired by D-107.
- **F-137. The name of a Gantt marker is cut off.** Class: run,
  2026-12-30. Mermaid writes the name of a `vert` task under the axis and
  leaves no room for it in the drawing's view box. On a slide whose block
  fits its content the drawing ended 10 px above the bottom of the 17 px
  name, with three tasks and with twelve. The cause is the deck's own bar
  height: Mermaid puts the name 60 px under the last task and ends the
  marker's line two bars under it, which its own thin bars leave room for
  and the deck's do not. So the line also ran through the name, and
  through the date it stands on. A long name on the chart's first or last
  day was cut at the side as well, by up to 57 px. Of 50 drawings of the
  ten types no other text passed an edge. Repaired by D-106.
- **F-138. The names of two near markers overlap.** Class: run,
  2026-12-30. All markers write their names on one line. For markers a
  day apart, `Contained` and `Hosts reimaged` stand 54 px apart in a chart
  of seven days and overlap by 15 px in one of fourteen. Mermaid's
  placement; it was there before D-106, and D-106 makes it visible.
  Measured again on 2026-12-31 at five sizes of the slide: names of
  markers a day apart overlap by 15 to 20 px in a chart of fourteen days,
  and names of one day cover each other. Repaired by D-108.
- **F-139. A Reporting test can count garbage as live memory.** Class: run
  and read, 2026-12-31. `TestReleaseListAndContentReads_Integration`
  streams 64 MiB and asks that the live heap rise by less than 10 MiB. It
  collects garbage and then reads the heap, two steps; what is allocated
  between them counts. With another session's three stress runs on the
  host it read 13.1 MiB once and failed; alone, under the same load, it
  passed. That the load widened the gap is read, not proved. It draws no
  diagram. Nothing is changed: the test is Reporting's.
- **F-140. The packaging task's list decides no run (K-68).** Class: read,
  planned and tried in memory, 2026-12-31, at `ac0553fd6`.
  - The list is `backing_scripts` of `credential-capacity-assessment` in
    `tools/task_surface_owner.json`. The harness specification asks it for
    scripts only (TH-HARNESS-REQ-069: "each target-level repo-local
    script referenced by its rendered Make binding"). The deck is no
    script, and neither is the Reporting vector, which is listed.
  - Four things read the lists: the check that each listed file exists,
    the check that a recipe's own script is listed, Fallow's reachability,
    which takes script endings only, and the drift check, which copies the
    listed files to its scratch tree. None selects a run or keys a cache.
  - The task cannot answer from the cache: its operation names no cache
    profile. Each run stages the deck as it is.
  - `make test-affected TARGET=ci` with the deck as the change lists
    `harness.release.behavior.package_readiness_contract`, the row that
    stages it, by the reads directive of F-102.
  - What listing it would give: `make check` runs the check of
    existence, and that check fails with the deck's former name in the
    list. So a rename would be seen there and not first in `make ci`.
  - What it would cost: one line and its generated copy, after which 37
    rows of `check` and 709 of `ci` run again once.
- **F-141. The database can hold a deck's digest to its bytes.** Class:
  read and run, 2026-12-31.
  - `report_compositions` checks the length of `document_bytes` and the
    form of `document_sha256`, and not that one is the digest of the
    other. The export Job's frozen input and the stored export hold the
    same pair with the same two checks (migration 55).
  - One table already has the third check: Reference Pack's
    `rp_portable_catalogs_bytes_ck` (migration 26).
  - Tried on a table made like the deck's, in a scratch PostgreSQL 18.6
    that is removed: with `encode(sha256(document_bytes), 'hex') =
    document_sha256` as a check, changing the bytes alone and the digest
    alone were both refused, for the superuser too. Changing both together
    was not. Adding the check to a table that held an altered row failed.
  - The check runs on every write of the row. A new title for a deck of
    4 MiB took about 2 ms with it and under 0.2 ms without.
  - A restore turns off triggers and foreign keys while it loads rows
    (`session_replication_role`), and not checks. So a restored deck meets
    it too.
  - One test alters stored decks,
    `TestCompositionSaveVerifiesPersistedDocument_Integration`, and one
    seeds stored exports whose digest is made up. The second is a reason
    to leave the two export tables as they are.

- **F-142. ELK ships under a license the maintainer does not want, and
  adopted text requires it.** Class: read and run, 2026-12-31 at
  `dea6cb00f`.
  - `elkjs` 0.9.3 is EPL-2.0. Mermaid 12.2.0 depends on it. Composition
    REQ-RC-112 and REQ-RC-115 and Reporting REQ-RPT-081 require ELK.
  - The 65 Go modules linked into the programs are all permissive. In
    the browser bundle only `elkjs` is not; `dompurify` may be taken
    under Apache-2.0.
  - In the renderer's installation `lightningcss` 1.33.0 is MPL-2.0. It
    comes with Slidev's Vite, by the lockfile; no built image was read.
    About a dozen of the 41 pinned system packages are LGPL and two are
    MPL-2.0.
  - Used in development and not shipped: `axe-core` (MPL-2.0), another
    `lightningcss` and the libvips of `sharp` (LGPL).
- **F-143. Dagre draws the same diagrams, and its weak points can be
  repaired after the layout.** Class: run in scratch, 2026-12-31, with
  the slide kit's own code in the pinned Chromium. 139 diagrams: ten of
  incidents, 19 awkward ones, among them the largest admitted, and 110
  random ones of which half have groups. 1,840 lines.

  | Counted | ELK | Plain dagre | Prototype |
  | --- | ---: | ---: | ---: |
  | Lines behind a box that is not an end | 0 | 182 | 0 |
  | Arrows with no visible line | 0 | 4 | 0 |
  | Diagrams refused | 0 | 0 | 0 |
  | Lines over a group's name | 20 | 24 | 27 |

  - The cause: dagre chooses sound bends, and the first and the last
    stretch then run straight between a bend and a box, across a neighbor
    in the same row.
  - The prototype moves no box. It leads such a stretch around the boxes
    by the shortest way, 10 drawing units clear of them. For the 110
    random diagrams that took 50 ms in all, and for the 19 awkward ones
    106 ms. Every diagram drew the same bytes twice.
  - The prototype is scratch code with no tests. Not tried: notes in
    state diagrams as obstacles, generated reports, a PDF.
- **F-144. Hand-placed diagrams have these faults today.** Class: run in
  scratch, 2026-12-31. 131 flowcharts with one to three boxes placed at
  random: 262 of 1,780 lines run behind a box, 11 arrows have no visible
  line and two diagrams are refused. With the prototype: none of 1,778,
  seven, and three. Most of the seven join boxes that were placed over
  each other.
  - The first placement changes the engine from ELK to dagre, so it
    moves other boxes: in each of 67 flowcharts, by up to 1,909 drawing
    units. With one layout it moved none.
- **F-145. The built layout has none of the faults of F-143 and F-144.**
  Class: run, 2026-12-31, with the slide kit's own code in the pinned
  Chromium: the 148 diagrams of F-143 and F-144 and 24 drafted event maps.

  | Counted on the painted drawings | Arranged | One to three boxes placed by hand |
  | --- | ---: | ---: |
  | Diagrams | 172 | 162 |
  | Lines | 2,427 | 2,349 |
  | Diagrams refused | 0 | 0 |
  | Lines behind a box that is not an end | 0 | 0 |
  | Arrows with no visible line | 0 | 0 |
  | Lines through a group's name | 0 | 0 |
  | Lines through another arrow's label | 0 | 81 |
  | Lines within 5 units of a box that is not an end | 0 | 2 |
  | Names or labels under a box, a group or a name | 0 | 16 |
  | Diagrams whose second drawing differs | 0 | 0 |

  - The sixteen stand where the placement itself put a box or group over a
    name or left a label no free room, which REQ-RC-115a allows. No rule
    asks that a line keep off another arrow's label; the 81 are left.
  - ELK drew 20 lines through a group's name in the arranged diagrams.
  - A state diagram's notes count as boxes, so lines run around them too.
    F-143 had not tried them.
  - A flowchart of 40 boxes and 60 arrows draws in 221 ms, where ELK took
    504 ms.
- **F-146. ELK came in with Mermaid in three ways, and nothing that ships
  holds it now.** Class: read and run, 2026-12-31. The built renderer has
  no file with the marker that every copy of ELK carries.
  - Mermaid names `elkjs` as a dependency. An override in
    `pnpm-workspace.yaml` leaves it out, and the lockfile lost that one
    package.
  - Two of Mermaid's chunks register the ELK layouts, which makes the
    bundler copy ELK into the application. The patch takes both out.
  - Mermaid's package holds ELK again in its single-file builds and in
    its ELK chunks, which the product does not load. The renderer's
    producer removes those files from the installation by the one marker
    that every copy carries, and fails when a file with it is left.
  - The notices of the web client and of the renderer follow Mermaid's
    own list of dependencies. Neither names `elkjs` now.
- **F-147. Mermaid draws on without a word when a layout is not
  registered.** Class: run, 2026-12-31. It falls back to its own dagre
  layout and only logs a warning. A host that forgot the registration
  would draw lines behind boxes and pass a test that looks for a drawing.
  The tests of the three hosts therefore draw a flowchart that Mermaid's
  own layout gets wrong (`sixBoxes` in the slide kit's test support).
- **F-148. A deck PDF and a generated report draw as the builder does.**
  Class: run and looked at, 2026-12-31, with the built renderer: a deck of
  five slides (`full-map`, three groups, one box placed by hand, a state
  diagram with notes, and the map of thirty events) and a generated report
  with one flowchart. Every drawing was whole on its slide, and no line ran
  behind a box. The line that passed the placed box hugged its side, which
  the line step then got a rule for.
- **F-149. A diagram of automatic height was cut at the slide's foot.**
  Class: run, 2026-12-31. Its height followed from its column's width
  alone, so a drawing taller than the slide ran off it. ELK's drafted map
  of thirty events was nearly too tall already. The first form of WS-22
  drew it taller, and the maintainer saw half of it off the slide. Every
  diagram type was open to it: a tall flowchart, a Sankey, a fishbone.
  - An image of automatic height is sized from its width alone too, so a
    tall screenshot can pass the foot the same way. Read, not run, and not
    repaired: WS-22 is about diagrams.
- **F-150. Why plain dagre runs lines behind boxes.** Class: read and run,
  2026-12-31, in the pinned `dagre-d3-es` and Mermaid. dagre puts boxes in
  ranks, each label in a rank of its own between them, and gives an arrow
  one bend in every rank it passes, beside the boxes there. Mermaid then
  starts each line at the centre of its box and heads for the first bend,
  which cuts through the neighbors in the same rank. dagre's own bends are
  clear.
  - Mermaid hands on only the direction, the two main distances and the
    margins. dagre also takes the distance between lines, and keeps room
    for an arrow from a box to itself, which Mermaid leads over two more
    boxes instead.
  - Of dagre's settings, closer boxes and lines gained most: the thirty
    event map fits its slide at 0.48 of its size, where ELK reached 0.38.
    The other rankings, its other way to break circles, a fixed alignment
    and wider ranks gained nothing clear over the 172 diagrams.
- **F-151. The PDF renderer never loads `lightningcss`.** Class: read and
  run in scratch, 2026-12-31 at `8e0f7ffad`, on copies of the built
  renderer.
  - Vite 8.3.4 loads it on demand in two cases: to minify the styles of a
    production build, and when its configuration names it as the style
    transformer. The renderer serves its pages from Vite's development
    server and names no transformer. `@unhead/bundler` takes it too, as
    an optional peer, for a minifier the renderer does not use.
  - Without the package, the renderer's deck and report tests passed, and
    a deck of six slides and a report exported to the same bytes as with
    it. With a package in its place that records being loaded, nothing in
    those tests loaded it; a production build of Vite did at once.
  - Of the npm packages in the built renderer, `lightningcss` and its
    binary were the only ones not under a permissive license. Two declare
    none, `khroma` and `zigpty`; their texts are MIT. `caniuse-lite` is
    CC-BY-4.0 and `argparse` Python's own license, which ask for notice
    only.
  - The web client is built by its own Vite, 8.0.8, whose `lightningcss`
    1.32.0 minifies the styles. That one is a build tool and does not
    ship.
  - Chromium's own license file holds LGPL and MPL texts, so a rule that
    reached what Chromium needs would rule out Chromium.
- **F-152. What a rule on system libraries reaches.** Class: read,
  2027-01-01 at `6f5b33af6`, in the built renderer, the package notices
  and the inventories of the release package made from `68cd86947`. Q-20
  as it was put to the maintainer named only what Chromium needs.
  - Of the renderer's 41 system packages, LGPL: the C library (two
    packages), GLib, ALSA, three of ATK, `libblkid`, `libmount`,
    `libsystemd`, `libudev` and `bubblewrap`, which is the renderer's
    sandbox and not a need of Chromium. MPL-2.0: NSS and NSPR. GCC's
    runtime libraries are GPL-3 with the exception for programs that use
    them. The rest are permissive or offer a permissive choice.
  - Node, which runs the renderer, is linked to the C library and GCC's
    libraries. The base of the application image holds the C library too,
    and the list of certificate authorities, MPL-2.0. The server, the
    migration and the operator programs are static and need neither.
  - The release package also ships two images it does not build.
    PostgreSQL's is Debian: 125 of its 145 packages name the GPL somewhere
    in their license files, among them Bash, the core utilities, `tar` and
    Readline. SeaweedFS's is Alpine: 15 of 29, among them BusyBox.
    PostgreSQL and SeaweedFS themselves are permissive.
- **F-153. No finished browser engine is permissive throughout.** Class:
  read, 2027-01-01, in package registries and project pages. Nothing was
  run.
  - Chromium holds LGPL parts and Servo is MPL-2.0. The Rust engines that
    print HTML without a browser, `fulgur` and `hyper-render`, are MIT or
    Apache-2.0 and build on Stylo, which is MPL-2.0. Ladybird is BSD; what
    it links to was not read.
  - NetPdf 1.0 is Apache-2.0, in .NET, and names only permissive parts. It
    does not run Mermaid, and its line breaks would have to match the
    browser's.
  - Libraries that write a PDF from given positions are permissive:
    `@cantoo/pdf-lib`, `pdfkit` and `jspdf` (MIT), `krilla` (MIT or
    Apache-2.0). They need something else to lay the slide out.
  - The builder already draws every slide in the analyst's own browser
    with the same slide kit, which is the one layout that ships no engine.
    It would change REQ-RC-124 and REQ-RC-130 to REQ-RC-135, which make the
    export a Job of the server, and generated reports, which no browser
    draws today.
- **F-154. PDFs and SVGs can be made without a browser.** Class: run,
  2027-01-01 at `6f5b33af6`, in scratch space, with the slide kit's own
  modules, the pinned Mermaid, a stand-in for a browser's page (`jsdom`
  31.3.0 and `fontkit` 3.1.1) and `@cantoo/pdf-lib` 2.11.1. Each figure
  compares with the installed Chromium.
  - Seven decks of eight slides: the same characters, and every line of
    text breaks at the same place. 0.1 to 1.4 seconds a deck. Six were
    exported twice and were byte-identical.
  - 50 sample diagrams of every type: all drawn, all with the same texts.
    With true letter widths in the browser, 49 agree within 0.2% in width
    and height. `timeline TD` is 20% taller, cause not found.
  - 14 standalone SVGs of generated reports: the same size, texts and
    number of parts in each.
  - A full sample report, drawn from its content without Slidev: 14
    pages, 67 KB, 2.6 seconds, nothing missing.
  - Places of characters: with true letter widths, 870 of 2,953 in the
    seven decks stand more than 1 pixel off, at most 4.5. Text that the
    browser draws at the trial's own places has the same line widths to
    0.1 pixels, and to 2.2 for a line of Greek, Cyrillic and accents.
  - Chromium rounds letter widths as the builder uses it now, which moves
    the end of a line by up to 26 pixels. `text-rendering:
    geometricPrecision` ends that. At twice the pixel density nothing
    changed. No other browser was tried.
  - Long web addresses and paths break elsewhere than in Chromium. Hebrew
    draws in the right order. Arabic and Chinese have no glyphs in the
    deck's fonts; Chromium prints boxes, and the trial took some Arabic
    letters from the mathematics font.
- **F-155. A generated report loses what does not fit on a page.** Class:
  run, 2027-01-01 at `6f5b33af6`, with the installed renderer, by the
  text of the PDF and by eye. Not repaired.
  - A timeline of 12 rows of two lines shows 7. Of 30 short notes on one
    slide, 16 show.
  - Flowcharts of 15, 20, 31 and 60 boxes show 10 of 14, 12 of 19, 11 of
    30 and 11 of 59 labels. Of a sequence of 12 or more messages the page
    is blank. 12 boxes and 10 messages fit, though 12 boxes ran off the
    right edge in the sample report.
  - No message says so, no adopted sentence covers it and no test looks
    for it. The limits of Reporting Table 25-A admit far more than a page
    holds. AL-18b is its rule.
- **F-156. The release package does not supply the source of its copyleft
  parts.** Class: read, 2027-01-01 at `6f5b33af6`. This is not legal
  advice.
  - The LGPL, GPL and MPL ask whoever passes a program on to supply its
    source or say where it is. The package holds no source, offer or
    directions, for Chromium's LGPL and MPL parts, the system libraries,
    `bubblewrap`, or the PostgreSQL and SeaweedFS images.
  - The application image holds the license texts. The release tool found
    no license file in the SeaweedFS image.
  - The renderer refuses to start when a file of its installation was
    changed. Whether that sits with the LGPL's right to replace a library
    is a question for a lawyer.
  - Nothing is published: the repository has no release and no tag. The
    duty starts when the package is given to someone.

## 5. Gap register

**G-1. Diagram colors (F-1). Needs no decision.**

- Remediation: set the deck profile's box fill, box border and box text for
  flowcharts and state diagrams to the neutral pair the profile already
  gives sequence participants (`#f4f4f5` on `#52525b`, slide text color).
  Read the timeline's and the Gantt chart's remaining default colors and set
  each one that is still Mermaid's.
- Area: `packages/slide-kit/src/mermaid-profile.ts`, slide kit tests, visual
  goldens, the analyst guide's pictures.
- Rationale: the palette carries the analyst's emphasis only when everything
  else is neutral.
- Long-term benefit: every color in a drawing is the deck's.
- Compatibility and migration: no stored data changes. An open deck redraws
  with grey boxes; stored PDFs keep their colors.
- Risk if left: every new chart and icon of G-5 and G-6 is designed against
  colors that will change.
- Passes when: no drawn fixture holds `#ECECFF` or `#9370DB`; box text meets
  4.5:1 and box borders 3:1 on the slide (Design §13.2); two drawings of one
  text stay byte-identical (REQ-RC-113); the refreshed goldens are reviewed.
- Result (WS-1, 2026-12-26, commit `0fba5600a` on its branch, not on
  `main`): the first three criteria hold and the fourth does not, because
  no golden could be refreshed.
  - What Mermaid still colored, by a census of one drawing per type with
    every part the type colors itself. Flowchart: box fill `#ececff`, box
    border `#9370db`, text `#333333`. State: the same, and transitions
    `#333333`, the divider fill `#f0f0f0`, and a lavender tint behind
    transition labels. Sequence: black and `#333333` text, `#333333`
    message lines, activations `#f4f4f4` on `#666666`, a `#9370db` border on
    a `box` region, and black stick arrow heads. Gantt: section bands
    `rgba(102, 102, 255, 0.49)`, black grid lines, a `#000080` marker line.
    Timeline: every color, from a scale of twelve hues, one per section or
    per period.
  - What the profile sets now: 34 named theme variables, three scales of
    twelve for the timeline, and three style rules.
    An uncolored box, state, participant, activation, Gantt band and
    timeline node is `#f4f4f5` with a `#52525b` line and slide text
    `#18181b`. Arrows, transitions, message lines, every arrow head and
    grid lines are `#52525b`. Label backgrounds are white, and the Gantt
    marker is the deck's navy. Notes and Gantt task statuses keep the hues
    they had. Mermaid fixes several variables before it reads a host's
    values, so setting its base colors alone left `#333333` and the
    twelve hues in place; those variables are set one by one. Three
    paints have no variable (grid lines and five of the seven message
    arrow heads) and are set by style rules.
  - Proof. The registered slide kit drawing test draws six samples over
    the five types and fails on any drawn color outside a closed list of
    the deck's. Removing any one of the 34 variables fails it (34 of 34),
    as do fourteen named mutations, the scales and the style rules among
    them. The same
    test draws each sample twice to the same bytes. Box text is 16.1:1 on
    its fill, and the box border 7.7:1 on the slide and 7.0:1 on the fill.
    The drawings' geometry is unchanged: with paint attributes removed,
    each of nine drawings is the same before and after, element for
    element, but for the Gantt's today line, which moves with the clock
    and which the slide kit removes.
  - Goldens. Eight of the builder's ten captures change (582 to 31,887
    pixels each): `report-builder-covered-table`, `-diagram-drawer`,
    `-drafted-map`, `-drawing`, `-image-marks`, `-incident-panel`,
    `-open-deck` and `-replaced-file`. All five visual rows still pass
    against the committed goldens, because the comparison ignores a faint
    fill change and reads a thin border's change as anti-aliasing. The
    update target replaces only failing comparisons and the golden guide
    forbids deleting an active golden, so the eight committed goldens
    still show lavender (K-18). Fresh captures were taken with a
    temporary probe and reviewed against them instead: every difference
    is a diagram's paint, and nothing moved.
  - Not changed, as outside this gap: lifelines (`#a1a1aa`, 2.6:1 on the
    slide) and group borders (`#c9c9d1`, 1.7:1) predate it. Design §13.2
    binds text and mark colors; whether a group border is a mark is the
    maintainer's reading.
  - For the maintainer's eye: an uncolored box (`#f4f4f5`, 1 px border)
    and a box the analyst colored Grey (`#e4e4e7`, 2 px border of the
    same grey) are close. Side by side they differ; alone they can be
    mistaken. White is the other fill, and it would sit close to Dashed.
  - The analyst guide has no picture and no sentence on an uncolored
    box's color, so it is unchanged.
  - Later, on the WS-2 branch: its ribbon change failed the comparisons
    of all eight captures, so its refresh replaced their goldens, and each
    was reviewed with the grey boxes in it (G-2). The fourth criterion
    holds on that branch.

**G-2. Ribbon icons (F-2). Needs no decision; D-1 settles the pairing.**

- Remediation: give each ribbon command and menu an icon from the icon
  module, drawn before its label. Add the meanings to the module's
  application glyphs, since Design §3.11 registers none of them. Undo, Redo
  and the text marks of G-10 are icon-only with an accessible name and a
  tooltip; every other control keeps its label, and Delete controls always
  do (Design §3.10).
- Area: `shared/controls/icons.tsx`, `editor/ToolButton.tsx`, the ribbon's
  tool files, builder styles, unit rows, visual goldens.
- Rationale: an analyst finds a tool by shape faster than by reading a row
  of words, and the family is already paid for.
- Long-term benefit: later tools (G-5, G-6, G-10) arrive with icons.
- Compatibility and migration: none. Accessible names and test IDs are
  unchanged.
- Risk if left: the ribbon grows by words alone and overflows sooner.
- Passes when: every ribbon control has an icon or is listed as text-only
  with a reason; the ribbon fits at the narrowest supported width, measured
  before and after; an icon-only control has an accessible name, a tooltip
  and a visible focus ring; no site outside the icon module imports the
  package.
- Result (WS-2, 2026-12-26, commit `eb6a79c08` on the branch
  `rb-authoring-ws2-ribbon-icons`, on `main` since 2026-12-27): all four criteria
  hold. The form is the maintainer's choice, made after its cost was
  measured.
  - What changed. The icon module gains 31 meanings under its application
    glyphs, each with a line that says what it means. `ToolButton` and
    `ToolToggle` require an icon, so a ribbon command cannot be written
    without one. `MenuButton` takes one; the changed marker on the slide
    and the Incident panel's `Insert` menu are not ribbon controls and
    have none. `New slide` and `Incident` draw theirs in the deck's own
    ribbon groups. Undo and Redo are icon buttons, named and tipped by
    their labels. Delete draws the registry's `delete` and keeps its
    label. No style rule changed, because the control layer already lays
    an icon out before a label. Accessible names and test IDs are
    unchanged.
  - What has no icon, and why. The height choice is a labelled field, and
    the step status is text. Back to decks, the title, Present and Export
    PDF are in the header, outside this gap.
  - The cost. The ribbon wraps, as it did before, and no control is
    clipped at any of the four supported sizes in any of four states. It
    takes one more row in seven of those sixteen cases and draws the
    slide smaller in six of them; with a block selected at 768 wide the
    slide is bound by width and keeps its size. (WS-S corrected this
    count from six rows; the commit message of `eb6a79c08` says six.) Its
    height in
    pixels, words only and then with icons, at 1440, 1280, 1024 and 768
    wide: a slide without steps 38 to 38, 38 to 70, 70 to 70 and 70 to
    70; a diagram block 38 to 70, 38 to 70, 70 to 70 and 70 to 102; a
    drawing being edited 34 to 66, 38 to 66, 66 to 98 and 98 to 98; an
    image 70 to 70, 70 to 70, 102 to 102 and 102 to 102. Where the slide
    is bound by height it is drawn smaller. With a block selected it goes
    from 1220 to 1163 pixels wide at 1440 x 900 and from 900 to 843 at
    1280 x 720, which is 4.7 and 6.3 percent. A slide without steps loses
    the same 6.3 percent at 1280 x 720, a drawing 4.6, 5.6 and 2.3 percent
    at the three wider sizes, and a slide with steps selected at
    1440 x 900 goes from 1219 to 1162. With an image selected nothing
    changes. The words-only figures were measured twice: at the WS-1
    commit, and on this branch with the icons hidden by a temporary style
    rule; the ribbon heights agree.
  - The maintainer's choice. On 2026-12-26 the maintainer was shown these
    figures and pictures of three forms: words only; an icon before every
    label; and commands as icons with labels kept on menus and on Delete.
    The third is never taller than words only and is a row shorter in
    four of the sixteen cases, but about a dozen commands would then be
    learned from their icons. The maintainer chose the icon before every
    label. D-1 stands, with its cost known.
  - Proof. The editor's unit test reads the exact icon of every command
    in three ribbon states. It fails when a command has no icon, when the
    icon is not the button's first node, and when two commands with
    different labels draw one glyph. Two more of its titles hold the step
    controls and the changed-records menu. The deck's header test holds
    the names, tooltips and icons of Undo and Redo and the icons of the
    four commands in the deck's own groups. Every check is inside a
    registered title, so the catalog is unchanged and nothing was
    generated. Sixteen one-line mutations each fail these tests (16 of
    16). The builder's accessibility row checks in a browser, with a
    block and with an image selected, that every ribbon control draws its
    icon whole and before its label. It checks that Undo and Redo have
    their name, tooltip and focus ring, and that at 768 x 640 no control
    of the header or the ribbon leaves its band and the workspace does
    not scroll sideways. Four style mutations each fail it (4 of 4): a
    ribbon that does not wrap, icons not drawn, icons after the labels,
    and no focus ring on an icon button.
  - Goldens: the record the golden guide requires. Trigger: the old
    goldens were stale relative to behavior that the functional rows
    above had validated, for this change and for WS-1's colors. Rows:
    `module.reportcomposition.visual.builder_covered_table`,
    `.builder_dimmed_copy`, `.builder_drafted_map`,
    `.builder_replaced_file` and
    `.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b`.
    Fixtures: `visual.fixture.report_builder_workspace_states`,
    `visual.fixture.report_builder_covered_table`,
    `visual.fixture.report_builder_dimmed_copy`,
    `visual.fixture.report_builder_drafted_map` and
    `visual.fixture.report_builder_replaced_file`. Files: nine of the
    builder's ten, `report-builder-covered-table-linux.png`,
    `-diagram-drawer`, `-dimmed-copy`, `-drafted-map`, `-drawing`,
    `-image-marks`, `-incident-panel`, `-open-deck` and `-replaced-file`,
    with their nine digests in the golden manifest; the deck list's is
    unchanged. Viewport, zoom, masks, scroll normalization and screenshot
    scope did not change. Runs: the ordinary baseline
    `rb-ws2-visual-baseline-20261226a` passed 51 of 56 rows, and the five
    builder rows failed on nine pixel comparisons and nothing else; the
    update `rb-ws2-visual-update-20261226a` passed and replaced those
    nine, found by hash against a copy taken before it; the ordinary
    passes `rb-ws2-visual-pass1-20261226a` and
    `rb-ws2-visual-pass2-20261226a` each passed 56 of 56. The five
    screenshot groups ran fresh in both; two units that take no
    screenshot, the support rows' group and a unit test, came from the
    cache. Review: each of the nine was read beside its
    old golden and a difference image. Every difference is an icon, the
    icon-only Undo and Redo, the second ribbon row, or WS-1's grey on an
    uncolored box. Under a second row the drawing and the diagram drawer
    sit 32 and 34 pixels lower at the same size, and the two slides with
    steps are drawn smaller, as measured above. Nothing is clipped,
    overlapped or missing.
  - Acceptance rows of the UI/UX digest. A004 passes: no style, token or
    literal was added, and the icons use the family's dense size. A019
    passes on the accessibility row: names, focus rings, and the labels
    that stay. A020 passes for wrapping at the four supported sizes; zoom
    and text spacing on an open deck were not newly tried. A022 passes:
    the five registered fixtures with unchanged settings, each image
    reviewed. A023 passes: the tests read test IDs and semantic icon IDs.
    A024 and A026 pass: no test reads prose, and no interface, data or
    compatibility behavior changed. A025 passes: the golden manifest
    changed only through the update target, and the generated-artifact
    and drift checks passed. A027 is this entry and section 12.
  - Correction (WS-5). WS-2 did not run the builder's webserver-backed
    browser rows, and its commit left one failing: the drafted-map row,
    whose exact comparison of two boxes' edges fails by a rounding at the
    smaller slide (F-23). WS-5's change set repairs the comparison. The
    slide is as WS-2 measured it; nothing is clipped.
  - Merge. The other thread's uncommitted work in the main checkout
    edits the same two elements of `DeckHeader.tsx`, where it puts
    `disabled` in place of `aria-disabled` on Undo and Redo, and lines
    next to these in `ToolButton.tsx` and `MenuButton.tsx`. The header
    test's lines on `aria-disabled` sit next to the new ones too. A merge
    keeps its attributes inside the icon buttons. If its work changes
    what a builder capture shows, the nine goldens are refreshed again
    after the merge.

**G-3. Symbols in the deck font (F-3). Q-3 answered 2026-12-27: four
fonts, where the text below names one.**

- Remediation: vendor Noto Sans Symbols 2 with its license and provenance
  file, add it to the font manifest in the `report-deck` role, and declare
  it as a face that follows Liberation in the deck's sans and mono families
  with a `unicode-range` of the blocks it serves. Serve it in all three
  hosts: the builder page, the diagram frame and the renderer's runtime.
  Move the manifest digest in the visual renderer profile and in the
  harness sentence (AL-1), and reword the font notice's sentence on Noto.
- Area: `apps/web/public/assets/fonts/`, `packages/slide-kit/src/fonts.ts`,
  `apps/web/vite.config.ts`, the renderer installation, the visual profile,
  Testing Harness NLSpec (AL-1), one new fixture deck, goldens.
- Rationale: analysts mark findings with ✓, ✗ and ⚠, and a PDF that prints
  boxes is wrong in front of the audience.
- Long-term benefit: the deck's glyph coverage is a stated list that both
  hosts hold, in place of whatever the analyst's machine falls back to.
- Compatibility and migration: no stored data changes. The frame document
  grows by the font's size in base64; WS-0 gives the baseline and WS-3
  records the growth. No existing golden may change.
- Risk if left: the builder shows a symbol that the export does not print.
- Passes when: the PDF of the symbols fixture embeds the new family and
  shows no missing-glyph box, read from the PDF's font list and its golden;
  the builder page and the frame report the family loaded for a symbol;
  every existing golden is unchanged; the renderer installation check
  passes with the new digest.
- Trap: the harness browser holds fallback fonts that the product runtime
  lacks. A test that only looks at pixels in the harness can pass while the
  product prints boxes. The check reads the font that drew the glyph.
- Baseline (WS-0, section 3.3, items 3 and 10): the font repairs 25 of the
  37 symbols found missing. Twelve stay boxes: four arrows, a flag, ℹ and
  six emoji, which three further fonts hold. The file is 672 KB and adds
  about 895 KB to the frame document as inline data. The deck font reaches
  the renderer by a second route, a pinned system package whose files are
  the same bytes as the vendored ones. WS-3 gives the symbols font one
  source: the vendored file, which the renderer's runtime build copies.
  Whether a pinned system package holds this version was not checked.
- Answer and probe (2026-12-27): Q-3 allows four fonts, so the
  remediation, the area and the criteria above read "four fonts" where
  they name one, and the growth of the frame document is to be
  measured again. Faces declared under the deck's own family name are
  checked last-declared first, measured with two of the four (F-56).
  The emoji face's range needs the keycap bases, and a symbol written
  with the emoji selector still differs between canvas and PDF (F-57,
  K-41).
- Closing face (Q-10, answered 2026-12-27): Adobe NotDef 1.001 joins as
  a fifth font, its OpenType file, with license and provenance file
  and a manifest entry like the others. It is declared first under the
  deck's sans and mono family names in all three hosts, so it is
  checked last. With it the kit draws text without variation selectors
  while the stored text keeps them; without that rule the face prints
  a box over the text after a selector (F-56). Passes when, besides
  the criteria above: a fixture character
  no deck font holds is drawn
  from the closing face on the builder page, in the frame and in the
  PDF, read from the font that drew it; `⚠️ next` draws one glyph for
  the symbol, from the same deck face in the builder and the PDF, and
  nothing over the n; the mono family and bold text, which the probe
  did not try, are tried.
- Generated reports (Q-11, answered 2026-12-27: one set, all five). The
  five files go into the directory the runtime's font configuration
  names, so a generated report draws with them too (F-59, K-42), and
  Reporting's `font_manifest_sha256` and font inventory change. Before
  it builds, WS-3 reads Reporting's NLSpec and fixtures for what a
  report draws for a character no font holds, and finds the tests that
  pin the font digest, the inventory or a report's bytes. Passes when,
  besides the criteria above: a report of Latin text draws from the
  fonts it draws from today, and Reporting's owner rows pass.
- Harness (AL-1b, adopted 2026-12-27; section 7.11). The runtime build
  takes the five files from the vendored tree, each checked against the
  manifest's size and SHA-256, and its input key holds the manifest and
  the files (TH-HARNESS-REQ-886, TH-HARNESS-REQ-060). WS-3 builds this
  and the case, result and failure TH-HARNESS-AC-228 gained. Until then
  the specification is ahead of the build, which copies no vendored
  face.
- **Result (WS-3, 2026-12-27).** Built and committed on
  `rb-authoring-ws3-symbols-font`, and on `main` since that day. The
  five files are
  vendored with their license texts and provenance files, listed for the
  report deck in the font manifest, and declared by the slide kit for
  the builder page, the diagram frame and the renderer (F-61). The kit
  draws text without variation selectors and keeps them in the stored
  text (F-60). The runtime build copies the five files from the vendored
  tree with the checks of AL-1b. The criteria, each with what proved it:
  - The symbols slide's PDF is set in nine fonts read by name from the
    file, the five among them, and no glyph of a symbol comes from the
    closing face: browser row `deck_fonts_draw_symbols_and_boxes_alike`
    through the product's export route, and the installed renderer row.
    The golden is a capture of the slide on the canvas,
    `report-builder-symbols`, and the browser row holds the PDF page to
    the slide within 1 px (D-48).
  - The builder page and the frame report the faces loaded, and each
    glyph is read from the font that drew it, on the canvas, in Present
    and in the kit's own Chromium test. No glyph came from a font of the
    machine.
  - Every existing golden is unchanged: the 56 visual rows pass on the
    committed goldens with the new manifest digest (a baseline run
    before the new golden was written, then two plain runs of all 57
    rows after it).
  - The renderer installation passes with the new digest: row
    `module.reporting.integration.renderer_slidev`, cache off.
  - A character no deck font holds is drawn from the closing face on the
    builder page, in a flowchart label drawn by the frame, and in the
    PDF.
  - `⚠️ next` and `⚠ next` draw the same glyphs at the same width, one
    from Noto Sans Symbols 2 and five from Liberation Sans, and a deck
    with selectors prints the page content of the same deck typed
    without them.
  - Bold, slanted and mono text were tried in every check above.
  - Reporting's owner rows pass (56 rows). A report of Latin text was
    measured for Q-11 (F-59) and not again.
- Departures from the entry above: the faces are made with the FontFace
  interface in every host, not CSS rules (D-42); the frame holds its
  files compressed and as hex digits, not as data addresses (F-66,
  D-43); Noto Sans Math is kept from the Arabic block, so an Arabic
  letter draws the crossed box in a deck (D-45); the golden is a canvas
  capture (D-48). The frame document is 10,550,345 bytes for 6,755,592
  before (F-66, K-43).
- **Follow-on (Q-12, WS-15). Built 2026-12-27, commit `f2e547249`; on
  `main` since the merge `5efa0f2a4` of 2026-12-28.** The builder page
  fetches each deck
  font file once, makes its own faces from the bytes and sends the frame
  the files of the sans family by message. The frame document then holds
  no font, and the build's own list of the frame's files goes (K-43,
  K-44). AL-13 is adopted. Passes when: the built frame document holds no
  font block and the frame still starts no request; no diagram is drawn
  before the frame's faces have loaded, and none with a font of the
  analyst's machine; a file the page cannot fetch fails the slide as
  today (D-42); a frame that replaces a discarded one is sent the files
  again; the PDF page of the symbols slide still matches the builder's
  drawing within 1 px; and the frame-ready and first-diagram times,
  measured as for F-66, are reported with the result. Trap: the frame's
  answer does not grow, and the page reads from it what it reads today.
  - Result, by criterion. The built frame document is 4,557,276 bytes
    and holds one script and no other block; the symbols browser row
    reads that from the open frame and sees no font request by any
    frame, and the row on the frame's network still passes. A diagram
    asked for early waits in the frame for its faces, and a frame whose
    files are no font refuses the diagram: the symbols row asks a second
    frame before it sends such files (F-72). A file the page cannot read
    rejects the slide's fonts with `deck_fonts_missing` and the frame is
    asked for nothing; this is held by unit rows, and no browser row
    withholds a file. A replacement frame is sent the same bytes again
    (unit row), and the row that discards a frame draws on in a new one.
    The symbols slide's PDF page matches its drawing within 1 px. The
    times are in F-70. The frame's answer and the page's reading of it
    are unchanged.
  - Verification on the final tree: `make test-slice
    OWNER=module.reportcomposition`, 110 rows; `make test-slice
    AFFECTED=check` over the 25 changed paths, 908 rows; `make lint`
    for `types`, `frontend`, `frontend-boundary` and `scripts` with the
    cache off; `make source-check` for `generated`, `catalog` and
    `schema`. `make browser-e2e SUITE=visual`, 57 rows on the committed
    goldens with none refreshed, ran before the last change, which was
    to a browser test. Eighteen small mutations of the changed sources
    each fail a test: fourteen fail a unit test, run with Vitest
    directly, and four fail the symbols row. Not run: `make check`,
    `make ci`, `make release-check`.
- **Follow-on (Q-13, WS-16). Built 2026-12-28; on `main` since the
  merge `6a1bcda09`.** The
  server answers every file of the web build with a validator taken
  from the file's `sha256` in the client asset-set manifest, and with a
  direction to check before a kept copy is used. A browser then asks at
  each use. An unchanged file is answered 304 without a body, and a
  changed frame document, font file or stylesheet arrives at the next
  page load, after an upgrade and after a rollback (F-71, F-77, D-62,
  K-49). Passes when: every file of the packaged build is answered with
  that validator and that direction, and none with a date; a request
  that carries the validator is answered 304 without a body, and one
  that carries another, or a date alone, is answered with the file
  (F-78); the root document is answered with the same direction
  (AL-14b); the frame document carries its two
  security headers on both answers; a browser that holds the earlier
  build's frame document and font files draws its next diagram with the
  new build's, shown in a browser row or, where no row can hold two
  builds, in a scratch run named as such; and the opening times of the
  application and of the builder, with their request counts, measured
  as for F-70 against today's, are reported with the result, and with
  them whether text shows in a fallback face while a font's answer is
  awaited (K-54).
  Trap: no file name, no entry of the font list and not the frame's
  address changes.
  - Result (2026-12-28). Every file: the build answers through one
    function (D-63), and a scratch comparison over the 101 files of the
    built archive found each answered with the digest of its row, which
    is the hash of the bytes sent, with the direction and without a
    date. The `304` rule, the root document and the frame's headers on
    both answers: asserted by the registered tests (D-64), and fifteen
    one-line faults in the handler and the loader each fail one of
    them. The kept copy: shown in a scratch run, because no browser row
    asks this server for a file (F-83). A browser that held one build's
    frame document, deck font and `fonts.css` was given the next
    build's at its next load and drew its diagrams, and the first
    build's again after the server moved back, in one browser and
    across a restart with a profile on disk. Under `main`'s answers the
    same browser asked for none of the three and kept the first
    build's. Opening times and the fallback face: F-81 and F-82. No
    file name, font list entry or address changed.
  - Found on the way and closed: two files answered `500` and every
    part request `416` (F-79); folder listings (F-80).

**G-4. Third-party notices (F-4). Built 2026-12-27 (WS-4): the reporting
runtime and the web client carry their texts (commit `a7926e039`), and
the image holds the Go binaries' texts under AL-11 (commit `b98cc5a7b`
on the branch `rb-authoring-ws4-go-license-texts`). `main` holds
neither.**

- Decision (Q-5, 2026-12-27): the notices cover everything that ships.
  That is the browser bundle, the three binaries, and what the renderer
  installation lacks: a license text for its Node binary, for its twelve
  font files and for 66 of its 706 packages. For `elkjs` the notices carry
  its EPL-2.0 text and the address of its source, which its package gives
  as `https://github.com/kieler/elkjs.git`. Whether that meets the license
  is a legal reading the maintainer arranges; WS-4 is not held for it
  (K-9).
- Remediation: produce the notice text where the product is built, from what
  each build holds. The browser build emits one notices file for the
  packages whose modules it bundled. The binary build emits one for the Go
  modules linked into `server`, `migrate` and `operator`. The image copies
  both beside the binaries. Since Q-5 the renderer installation also gains
  a license text for its Node binary, its twelve font files and the 66
  packages that ship without one. A package without a license file gives
  only a license name, so WS-4 first records where each of those texts
  comes from. WS-0 first measures what already ships: license
  banners the bundle keeps, and license files inside the renderer's package
  directory and its browser.
- Means: two tools are tried in WS-0 before a script is written (D-14).
  `rollup-plugin-license` collects the notices of the packages in a
  bundle; it expects Rollup, and the web build bundles with Rolldown.
  `go-licenses` collects the license files of the modules linked into a Go
  binary, and would be pinned beside the other Go tools.
- Area: `apps/web/vite.config.ts` or a build tool under `tools/`, the
  binary build, `deploy/mvp/Containerfile`, the deployment guide; the web
  client's development dependencies if the plugin is used, and
  `tools/toolchain_pins.json` if `go-licenses` is. Since Q-5, also the
  renderer installation's build; WS-4 first reads whether the installation
  manifest lists the files it would add.
- Rationale: MIT, ISC, BSD and OFL each require their notice to accompany
  the software. This is a reading of the licenses, not legal advice.
- Long-term benefit: each new library of this plan carries its notice
  without a manual step.
- Compatibility and migration: one new static file in the browser build and
  one directory in the image. The release inventory of TH-HARNESS-REQ-817 is
  unchanged: it stays "exactly those two" files.
- Risk if left: the product is distributed without notices its licenses
  require, and each library added here widens that.
- Passes when: every package with a module in the browser bundle, and every
  Go module in the three binaries, has an entry with its name, version,
  license ID and license text in the shipped notices; each entry's version
  and license ID match the release license report's record of that
  component; the file is byte-identical across two builds; the renderer
  installation holds a license text for its Node binary, for each of its
  font files and for each of its packages; the `elkjs` entry holds the
  EPL-2.0 text and the address of its source.
- Not planned here: a blocking check in the harness. A new gate needs a
  Testing Harness NLSpec revision first, and the comparison above runs as
  part of this workstream's own validation.
- Baseline (WS-0, section 3.3, items 7 and 13): `go-licenses` meets D-14's
  rule once it is pinned and fetched like the other Go tools. The plugin
  meets it for the application bundle, eight packages, and cannot for the
  diagram frame, where the module list holds only `mermaid` (F-17). The
  frame's entries are Mermaid's own dependencies, taken from the lockfile.
  The release report names no npm package (F-16), so until its producer is
  repaired the browser half is compared with the lockfile's version and
  each package's own license field. The renderer installation lacks a
  license file for its Node binary, its twelve font files and 66 of its
  packages.
- Result (WS-4, 2026-12-27), reporting runtime. The installation build
  keeps a license published as Markdown under its plain name, copies the
  Node release's `LICENSE` beside the executable, copies each pinned
  system package's `copyright` file to `usr/share/doc/<package>/`, and
  writes a `NOTICE` at the installation's root. The notice says where
  each text is and names each component published without one, with the
  license its own metadata declares. The installation went from 27,846
  files to 27,918: 33 package licenses, 37 copyright files, Node's
  license and the notice. No file was removed or changed. Of its 706
  packages 673 now hold a license file, where 640 did, and the other 33
  are published without one (F-31). The twelve font files come from the
  pinned `fonts-liberation` package, whose copyright file is among the
  37. Three system packages keep their copyright file in a package that
  was not pinned, and the notice named them (F-32); the pin of
  2026-12-27 gives them their text (Q-8, below). No schema,
  admission rule or key rule changed: the new files are ordinary
  manifest entries, none has a name admission refuses, and the build's
  key gained its one new module (D-21).
- Result (WS-4), web client. The build writes
  `assets/third-party-notices.txt`, one text of 128 packages and 276,866
  bytes, 32,708 of them in the server's embedded archive. It lists each
  package the bundler names in the application bundle and in the diagram
  frame, with the packages each depends on as installed, because Mermaid
  is published with its dependencies merged into its own files (F-17).
  Each entry gives the version, the license the package declares, the
  address of its source and the license text it is published with, and
  each of the 128 has a text. The preview server and the application
  server serve the same bytes. The `elkjs` entry holds EPL-2.0, the
  address its package gives for its source and the license's text. No
  package is added (D-22). The deployment README says where both halves
  are.
- Result (WS-4), Go binaries. Adopted harness text fixed what the image
  is made from (F-36), so this half was drafted as AL-11, which the
  maintainer adopted on 2026-12-27 (section 7.10), and built the same
  day at the maintainer's word ("Build it"). The image producer stages
  `build/licenses` in its temporary copy of the tree, and the image file
  copies it to `/usr/local/share/licenses/cartulary/`. `go/` holds the
  Go distribution's `LICENSE` and `PATENTS`. `modules/<path>@<version>/`
  holds each license, copying, notice and patents file at the root of a
  module that the server, migrate, operator or the sandbox launcher
  names in its build information (D-24). A module the cache does not
  hold, or one with no such file, fails the producer by name before
  anything is built or tagged. The staging is
  `tools/release-evidence/go-license-texts.mjs`, a module of the
  producer, and the image's key holds it (D-23). A real image built by
  `make package-release` holds 76 files of 540,930 bytes: the
  distribution's two and 74 of 64 modules. An independent reading of
  the four shipped binaries and the module cache gives the same 76
  files, byte for byte. The release archive's notice inventory collects
  69 of them under the packager's own name rule, which leaves out
  `COPYING` and `PATENTS` files (F-33). The deployment README says
  where the texts are.
- Result (WS-4), `gcc-16-base` (Q-8). Pinned at `16-20260322-1ubuntu1`,
  the build in the pin's snapshot and the one that `libatomic1`,
  `libgcc-s1` and `libstdc++6` depend on by exact version. Its archive
  is 38,296 bytes. The digest was taken from the snapshot's package
  index, whose release file carries a good signature of the Ubuntu
  archive key, and the downloaded archive has that digest. The package
  holds no file the runtime runs, so the build counts a package as used
  when its copyright file is installed for a package that links to it
  (D-25); a pinned package that gives nothing still fails the build.
  The installation holds 41 copyright files and went from 27,918 files
  to 27,922. Its notice names no system package, and still names the 33
  npm packages published without a text.
- Criteria after WS-4. The browser bundle's entries, the equal bytes of
  two builds, the renderer's Node and font texts and the `elkjs` entry
  pass. Three criteria change with what was found. "A license text for
  each of its packages" becomes a text for each package published with
  one and a named entry for each of the others (F-31). "Match the
  release license report" cannot be run for either half: the report
  names no npm package (F-16) and gives a Go module no license (F-35),
  so each entry takes its version and license from the package's own
  manifest, which the lockfile pins. "Every Go module in the three
  binaries" passes for four binaries (F-34): the staged files are
  compared with the modules the binaries name, in the producer's tests
  and on the real image.
- Verification (WS-4). Unit tests of the build's two modules catch 24 of
  24 one-line mutations. Six mutations of the installation build and
  seven of the web build's notices each fail their row on the new
  check. Two web builds through Make, one with the cache off, and one
  direct rendering give the same notices bytes. A rebuild of the
  installation after a refactor gave the same content identity. Section
  12 names the runs.
- Verification (WS-4, Go half and pin). The producer's tests stage the
  texts from a fixture distribution and module cache and compare what
  reaches the image build with a fixed list, in every scenario of the
  image producer. A module without a license file and one the cache
  does not hold each fail by name with nothing built. Thirty of 30
  one-line mutations of the staging and of the producer's call fail
  those tests, six of six of the copyright rule fail its unit test, and
  three of three of the installation build fail the renderer row, two
  of them only with the cache off (F-39). The registered row of the
  producer's tests, the renderer row, the 115 affected rows and the
  slices of `module.reporting`, `module.reportcomposition` and
  `module.extensions` pass, with the generated, schema and toolchain
  source checks and the script and type lints. `make package-release`
  and `make package-inspect` pass on the real image. Section 12 names
  the runs.

**G-5. Charts (F-5). AL-2 is adopted (Composition 2.7.0). Built by WS-5,
commit `5cb651729`.**

- Remediation: allow the bar and line chart type and the pie chart type.
  Add both to the slide kit's type list with their refused statements and a
  size bound each, to the frame's chunk list, and to the profile with chart
  colors taken from the deck's inks. Convert their drawings through the
  passive SVG step unchanged if WS-0 shows it admits them.
- Area: Composition NLSpec §9 and §16 (AL-2), `diagram-checks.ts`,
  `mermaid-profile.ts`, `apps/web/vite.config.ts`, the renderer's Mermaid
  stage, one test diagram per type, goldens, the analyst guide.
- Rationale: counts over time and shares of a total are the commonest
  figures in an incident briefing, and today they are pasted in as images.
- Long-term benefit: a chart is deck text: it is versioned, merged and
  printed like the rest.
- Compatibility and migration: additive. Text of these types that is saved
  today is kept and not drawn; after the change it is drawn.
- Risk if left: analysts keep charts outside the deck, where the builder
  cannot show what prints.
- Passes when: each new type has a fixture row and a test diagram
  (REQ-RC-110); each draws to the same bytes twice (REQ-RC-113); the
  conversion admits both without a new SVG allowance, or AL-2 names the
  allowance; a chart over its bound is refused with its own construct name;
  an export of the fixture deck matches the canvas within 1 px.
- Baseline (WS-0, section 3.3, item 4): both types draw and convert, and
  the pie chart is admitted. The bar and line chart needs one value,
  `text-before-edge`, added to the admission's `dominant-baseline`
  keywords; Reporting Table 24-E already allows it, so AL-2 names no
  allowance. Chart text is drawn at Mermaid's own sizes, which the profile
  must set.
- Draft (WS-S, 2026-12-26, section 7.2): AL-2 is drafted, and was adopted
  the same day.
  Neither type has a statement that links, calls or fetches, so Table 9-A
  gains bounds only: 400 plotted values for the bar and line chart and
  160 slices for the pie. A `<br>` in a chart label is drawn as typed.
- Result (WS-5, 2026-12-26, commit `5cb651729` on the branch
  `rb-authoring-ws5-charts` above WS-2's commit, on `main` since 2026-12-27): all five
  criteria hold. The first full pass did not show that; three browser rows
  failed once they were run, and the work below includes their repair.
  - What changed. 29 files. The slide kit lists seven types, `xychart` and
    `pie` among them, with the constructs `xychart_values` and `pie_slices`
    and their bounds of 400 and 160. The profile gives a chart its series
    colors, slide text for every word, grey axes and the profile's text
    sizes. The admission's `dominant-baseline` list gains
    `text-before-edge`, which Reporting Table 24-E already allows; no
    allowance is new. The builder's frame
    carries the two types' chunks and the pie's grammar, takes its type
    list from the kit, and has a sentence for each new construct. The Go
    export stage knows the two names. One browser row is new,
    `module.reportcomposition.browser.chart_pages`. The analyst guide has a
    Charts section.
  - Colors (D-15). Six series colors: the deck's blue and red, then
    `#a45b9f`, `#0f825e`, `#8f0272` and `#5e69e8`. The validator passes
    every pair of the six: the worst is 8.0 under red-green color vision
    deficiency against a target of 8, and 15.5 in normal vision against a
    floor of 15. Under the rarer blue-yellow deficiency the worst pair is
    5.9, which the validator reports and does not fail; the legend and the
    slice order carry those two. Each color is at least 4.5:1 on the
    slide, so a white percentage reads on every slice. A seventh series
    repeats the first color. A pie's
    seventh to twelfth slices take the colors after the first, so the last
    slice of twelve is never the color of the first slice it touches. Seven
    colors that dark do not all separate; eight separate only at 3:1, where
    white text fails.
  - Charts Mermaid cannot place (D-16, F-22). Mermaid writes `NaN` for a
    category its statement gives no value, and a negative length for a bar
    whose value lies before the start of its value axis. A browser reports
    each as an error and draws nothing for it, so the chart would show a
    bar missing with no word to the analyst. The kit's model check refuses
    both before Mermaid draws, as `diagram_layout_failed`, the reason
    REQ-RC-111 gives for text that parses and cannot be laid out. The
    builder and an export therefore answer alike. A first form of this
    refused after drawing; it is gone, because the browser had by then
    logged the error.
  - The pie's parser (D-17, F-21). The pie is read by Mermaid's Langium
    parser. The frame carries that parser and the pie's grammar and refuses
    the other eleven grammars; the build fails when a named chunk or
    grammar is missing. The parser holds a language server library with
    the method name `telemetry/event`, which the telemetry conformance
    check refuses anywhere in a built browser bundle. The maintainer chose
    to extend the Mermaid patch: it removes that one notification type,
    which nothing sends. The lockfile changed in its seven patch-hash lines
    and in nothing else.
  - The frame (K-5). The frame document grows from 5,939,704 to 6,665,096
    bytes, 12.2 percent, and from 2,157,060 to 2,305,177 gzipped, 6.9
    percent. The bar and line chart is 43,228 bytes of that and the pie
    the rest, nearly all of it the parser. In the pinned browser the frame
    is ready in a median of 381 ms without the two types and, in three
    sets of nine loads, 428, 444 and 467 ms with them. A first flowchart
    takes 110 to 117 ms in both, a first chart about 22 ms and a first pie
    about 30 ms. These were taken beside another session's run and are
    relative.
  - Proof. `make test-slice AFFECTED=check` over the 29 files passed, 1,719
    rows in 216 units, 66 of them fresh
    (`rb-ws5-affected-final-20261226b`); lint, types, the import boundary
    and telemetry conformance are among them. That selection holds no
    browser row (F-23), so `OWNER=module.reportcomposition` ran too: 99 of
    99, the 21 browser rows among them (`rb-ws5-owner-20261226b`). `make
    source-check` passed for `generated` and `schema` after the catalog
    change.
    The kit's drawing test draws each chart at its bound twice to the same
    bytes and refuses each one past it by name. It fails on any color
    outside the deck's list, on a series or slice color out of order, on a
    text size, on a slice that is not solid, and on any error the browser
    reports. Thirty-six one-line mutations of the kit each fail it or the
    checks test (36 of 36). The installed renderer exports the three charts
    at their bounds twice to the same PDF and refuses one past each bound,
    a short statement and a bar below its axis; with the kit's placement
    check removed that row fails (`rb-ws5-mutant-export-20261226b`). Two
    mutations of the Go list fail its test, five of the builder's fault
    text and frame protocol fail types or tests, and five of the alignment
    measure fail its unit test. A frame built without the pie's grammar
    answers a pie as unparsable, and a build that names the grammar without
    the pie's chunk fails; both were tried on the built frame in scratch,
    not on a row. The built frame was asked for 38 chart edge cases and
    logged no error for any.
  - The 1 px criterion. The new row draws a bar and line chart and a pie in
    the builder and in Present, exports the deck and compares each PDF page
    with its slide. The pie's page failed at first by the measure's count,
    and the pictures agree: the page as a whole sits at 0, 0. One tile held
    two part-covered pixels of the pie's edge, and the measure placed that
    tile two pixels along the edge (F-24). The measure now needs a whole
    pixel of ink before it places a tile beyond the tolerance; its unit
    test holds the real edge pixels and still finds a feature moved by two.
  - Unchanged. Of ten scratch drawings of the five earlier types, nine
    are the same bytes as before this step. The tenth is a Gantt chart
    that differs only in its today line, which the clock sets and the kit
    removes. They were compared before the placement check moved; that
    move touches charts only. No capture holds a chart, so no golden
    changed; the visual rows were not run.
  - Merge. `main` has changed two of the 29 files since the branch point
    `c113eaef6`: the Report Composition row catalog, which both sides
    edit by hand, and the generated render index, which `make generate`
    writes again after the merge. The patch and the lockfile change the
    keys of most cached units, so the first run on `main` after the merge
    is a cold one. The branch does not hold the adopted Composition 2.7.0
    text, which is uncommitted in the main checkout; the guide on the
    branch already names 2.7.0 for the two chart types.
  - Not done. `make check` was not run. The PDF
    pages were compared by the row's measure and two were looked at; no
    chart was read in a PDF viewer. A chart in a deck that is restored
    from a backup is left to WS-V with the Recovery row.

**G-6. Icons in diagrams (F-6). AL-3 is adopted (Composition 2.8.0, Core 04,
Design 0.19.0); D-2 settles the pack.**

- Remediation: define a deck icon list, a closed set of names drawn from
  the client's icon family, and register it as inline data in both hosts.
  A flowchart box may name an icon of the list; any other icon name stays
  refused. Teach the flowchart reader and writer the icon form, so a
  flowchart with icons is still edited as a drawing, and add the icons to
  the drawing editor's shape tool. Generate the pack from the family's data
  into the slide kit's generated folder.
- Area: Composition NLSpec Table 9-A and a new requirement (AL-3), Design
  §13.2's drawing tools, `diagram-checks.ts`, `flowchart-text.ts`,
  `flowchart-model.ts`, `flowchart-edit.ts`, the placed layout, the frame
  script, the renderer's Mermaid stage, `editor/drawingTools.tsx`, a
  generator and its policy entry, fixtures and goldens.
- Rationale: a server, a user and a mailbox are told apart at a glance by
  shape, and an attack map is read by people who did not write it.
- Long-term benefit: the refusal names its real ground, a closed list, in
  place of a behavior the pinned Mermaid does not have.
- Compatibility and migration: additive for stored text. Text that names an
  icon of the list is saved and not drawn today; after the change it is
  drawn.
- Risk if left: maps stay text-only, or analysts paste pictures of maps.
- Passes when: a box with a listed icon draws under ELK and under the
  placed layout, twice to the same bytes; a name outside the list is
  refused as `icon`; the frame makes no network request while drawing,
  which its policy already forbids; the drawing editor reads and writes an
  icon box without changing other lines; an exported PDF shows the icon,
  which the survey did not test.
- Baseline (WS-0, section 3.3, item 5): an inline pack built from the
  client's icon family draws under both layouts with no request, and the
  drawings are admitted without a new allowance and print as vector
  paths. A name with no registered pack draws a `?` in a font outside the
  deck's, so an unlisted name must be refused before drawing.
- Draft (WS-S, 2026-12-26, section 7.3): AL-3 is drafted, and was adopted
  the same day. It
  has a Core 04 part the plan did not list, since REQ-04-046d, AC-681 and
  AC-684 refuse an icon in their own words. The list is forty names. A
  sequence participant's `icon` stays refused: it draws an image element.
  The shape tool holds the icons, so the ribbon gains no control.
- Result (WS-6, 2026-12-27): built in the worktree and committed as
  `baf9fa7de` on `rb-authoring-ws6-diagram-icons`, above `b98cc5a7b`;
  35 files. `main` does not hold it.
  - Built. The slide kit holds the deck icon list: the forty names of
    Table 9-C, their glyphs as authored data with the family's license
    text (D-26), and the pack its drawer registers with Mermaid. The
    model check admits a listed icon and refuses any other as `icon`; an
    icon size no browser draws is a layout failure. The flowchart reader
    follows a box's one-line form, with the members `icon`, `label`,
    `form`, `pos`, `h` and `w`, where Mermaid applies it (F-41). The
    writer has a new edit that gives, changes and takes away an icon,
    and its label, shape, color, delete and group edits keep an icon box
    right (D-27). In the builder, **Shape** lists the forty icons by
    glyph and name, and `No icon` (D-29); a long menu scrolls (F-43).
    The reporting runtime's `NOTICE` names the glyph file (D-28). The
    analyst guide and the kit's README describe the icons.
  - Not changed: the frame script, the renderer's stage and the Go
    export stage, which already name the `icon` construct; no
    specification text. The pack is not generated, against this entry's
    remediation (D-26).
  - A listed icon draws under both layouts, twice to the same bytes. The
    kit's drawing test draws a map with five icon boxes, one in a group
    and one colored, under ELK and with every box placed by hand, and a
    flowchart with all forty icons. Each glyph's strokes are in the
    box's line color.
  - A name outside the list is refused as `icon`: thirteen values in the
    kit's checks, the builder's sentence in the frame's browser row, and
    three decks in the installed renderer's refusals, a participant's
    icon and an icon of another pack among them.
  - The frame makes no request. Its browser row records every request
    the frame makes while it draws three icon boxes and is asked for
    three refused texts: none.
  - The drawing editor reads and writes an icon box without changing
    other lines: exact texts in the kit's edit test; 300 generated
    charts with forms read as Mermaid reads them, and every edit kind
    checked in Mermaid's own model; and in a browser row an icon given
    and taken away through **Shape** leaves the saved text as it was.
  - An exported PDF shows the icon. In the chart pages browser row two
    icon flowcharts, one laid out by ELK and one placed by hand, draw
    five glyphs each on the canvas and in Present, and each PDF page
    matches Present's picture within 1 px. The installed renderer
    exports three icon flowcharts twice to the same PDF.
  - Existing drawings. 110 sample texts of the ten types give the same
    results with the previous commit's kit and with this one, and the 74
    that draw are the same bytes. The builder's five visual rows pass on
    the committed goldens (run `rb-ws6-visual-20261227a`). No golden
    holds an icon box; none was added.
  - Frame. The built frame is 6,754,294 bytes, 11,705 (0.17%) over
    WS-12's, and about 3.8 KB more gzipped. Over three rounds of seven
    fresh loads each, with another session's run loading the host, it
    was ready in 561, 563 and 548 ms against 564, 562 and 548 ms for
    WS-12's frame, and a first flowchart took 140 to 144 ms against 138
    to 147. A flowchart of three icon boxes took 40 to 47 ms.
  - Verification. `make test-slice OWNER=module.reportcomposition`: 99
    of 99 rows, the 21 browser rows among them (run
    `rb-ws6-owner-20261227a`). `make test-slice AFFECTED=check` over 34
    files: 225 of 225 rows (run `rb-ws6-affected-final-20261227a`). A
    first affected run, `rb-ws6-affected-20261227a`, failed two rows of
    225, both this step's own: the new builder file was not in the
    frontend source ownership list, and a new renderer test listed hand
    placements out of the order a deck holds them. `make generate`,
    `make format`, `make source-check` with `CHECK=generated` and
    `schema`, and `make lint-markdown` pass.
  - Mutations. 27 of 27 one-line changes fail a test: 17 in the kit, 9
    in the builder and 1 in the notice. Three more went through the
    registered rows (runs `rb-ws6-mut1-20261227a` to `mut3`), and the
    four rows failed at the intended assertion: `No icon` usable on a
    box without an icon, the old sentence for `icon`, the pack not
    registered (no glyph on the canvas), and the license line gone from
    the glyph file.
  - Not done: nothing is pushed or merged; `make check` and
    `make release-check` were not run; the long **Shape** menu was not
    tried under zoom or text spacing; AL-4a's icon names among the
    suggestions belong to WS-7.
  - Merge: `main` has since changed four of these files:
    `MenuButton.tsx`, the Report Composition row catalog, the frontend
    source ownership list and the generated render index.

**G-7. The diagram text editor (F-7). AL-4 is adopted (Design 0.19.0); D-3
and D-4 settle the grammar and undo. Built 2026-12-27 (WS-7): commit
`cd4625356` on the branch `rb-authoring-ws7-diagram-text-editor`, not on
`main`.**

- Remediation: replace the plain box with a CodeMirror 6 editor that shows
  line numbers and marks in place each fault whose line the builder knows:
  the failing line and the first unread line today, and a refused construct
  once its check reports the statement. It suggests the type keywords, the
  box names already in the text, and, after G-6, the icon names. The
  sentences under the box stay, since they are the accessible description.
- Area: `editor/DiagramEditor.tsx`, a new editor module, builder styles,
  the import boundary policy, unit and browser rows, Design §13.2 (AL-4).
- Rationale: the builder already knows where the text is wrong; the analyst
  should not have to count lines to find it.
- Long-term benefit: one text editor component for any later source text.
- Compatibility and migration: none for stored data. The box's test ID
  stays; tests that type into it change how they type.
- Risk if left: analysts write diagrams elsewhere and paste them in.
- Passes when: a parse error marks its line in the editor and names it in
  the description; Tab leaves the editor and Escape follows Design §8.5;
  the drawing still updates within 500 ms of a pause (Design §13.2); the
  report builder's accessibility rows pass; typing in the editor is covered
  by a browser row.
- Draft (WS-S, 2026-12-26, section 7.4): Design §12.1 needs no row. The
  field is an instance of the Text input/editor family, and a suggestion
  is a Menu item in a popup the field owns. AL-4 is still needed, in
  §13.2, for the line numbers, the mark at a line and the suggestion
  list's keys, where focus stays in the text. It is drafted, and was
  adopted the same day; the icon names among the suggestions followed as
  AL-4a (section 7.9), and WS-7 offers them in flowchart text only.
- Result (WS-7, 2026-12-27, commit `cd4625356` on the branch
  `rb-authoring-ws7-diagram-text-editor` above `baf9fa7de`, 37 files,
  on `main` since 2026-12-27): four of the five criteria hold by test. The fifth, the
  500 ms bound, was not timed. The field reports each change in the task
  that makes it, as the box did, and the 250 ms pause and the drawing
  path behind it are unchanged.
  - Built. The drawer's Mermaid text is a CodeMirror 6 view in a folder
    of its own, `editor/diagramText/`, the one place that may import the
    library (D-30). The field numbers its lines beside the text and
    outside it. It marks the line a message names with a dot beside the
    number and an underline: in the conflict color for a parse error or
    a refused statement, in muted ink for the first line the drawing
    editor cannot read. The message under the field is the field's
    description. The word that begins the diagram and the words that
    open a statement of its type are bold, and a comment is in muted ink
    (D-3). The list offers the ten words that begin a diagram for the
    text's first word, the boxes, participants and states that other
    lines name, and the forty icon names after `icon:` in a flowchart,
    with the keys of AL-4 and AL-4a (D-32). Tab is unbound. A press on a
    line's number or marker puts the caret at that line's start (D-35).
  - A refused statement has a line now. The slide kit's text check finds
    the line of a directive, of front matter and of a statement it
    refuses, a `click` among them. The frame sends the line with the
    fault, the field marks it, and the message ends "on line N." A
    fault that a model check gives, an icon outside the list among
    them, has no line and no mark (D-33).
  - The library (D-30). `apps/web/package.json` names four packages at
    exact versions: `@codemirror/autocomplete` 6.20.4,
    `@codemirror/commands` 6.11.2, `@codemirror/state` 6.7.6 and
    `@codemirror/view` 6.44.5. Nine arrive with them:
    `@codemirror/language` 6.13.1, `@codemirror/streamparser` 6.0.0,
    `@lezer/common` 1.5.7, `@lezer/highlight` 1.2.5, `@lezer/lr` 1.4.14,
    `@marijn/find-cluster-break` 1.0.4, `crelt` 1.0.7, `style-mod` 4.1.5
    and `w3c-keyname` 2.2.8. All thirteen are MIT, hold a license file
    and run no install script, and none holds a word the telemetry check
    refuses. The web build's notices text names all thirteen with their
    license texts, and the notices browser test asks for
    `@codemirror/view`. The import rule
    `frontend-diagram-text-editor-package-boundary` admits the four
    packages in `editor/diagramText/` alone. The lockfile changed
    through `make frontend-lockfile-update`.
  - Sizes (K-15, D-31), from the build the last run made, raw and
    gzipped. Before this step the builder was one chunk of 407,700 and
    127,167 bytes. Now the builder's chunk is 292,295 and
    87,016, and the slide kit, which the field also reads, is a
    shared chunk of 121,237 and 42,109 that the builder loads with
    its own: 413,532 and 129,125 together, 1,958 bytes more
    gzipped. The field and the library are a third chunk of 313,261
    and 99,967, against the 113,377 gzipped that WS-0 item 6
    measured for six packages. Its load starts with the builder's and
    the builder does not wait for it.
  - Proof. The unit rows hold the field (four titles), the words it
    offers (three) and the words it sets apart (one). The slide kit's
    drawing test checks each of the fifteen words that begin a diagram
    against the pinned Mermaid's own reading, so a Mermaid upgrade that
    renames one fails there. The new browser row types with the
    keyboard and holds the kept indentation, the mark and its message
    for a parse error and for a refused statement, the mark on its line
    at the default presentation, at 200% zoom and under wider text
    spacing, both lists and their keys with focus in the text, the list
    inside the window, Tab, Escape, the field's undo and a press on the
    blank frame and on a marker. Mutations: fifty-six one-line changes
    by direct tool runs and six more through the browser
    row each fail a test. One more, the field's handler for a press on the
    blank frame switched off, passes the browser row, because Chromium
    puts the caret there by itself (F-46); three unit mutations hold
    that handler. A first full run of the unit mutations missed four;
    with one seen while the list was written, the deck's change in the
    field's undo, that made five weak checks, and each is strengthened.
  - Goldens: the record the golden guide requires. Trigger: an adopted
    UI contract changed (AL-4). Row:
    `module.reportcomposition.visual.capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b`.
    Fixture: `visual.fixture.report_builder_workspace_states`. Files:
    two of the builder's ten, `report-builder-diagram-drawer-linux.png`
    and `report-builder-drawing-linux.png`, with their two digests in
    the golden manifest. Viewport, zoom, masks, scroll normalization and
    screenshot scope did not change; the capture of the drawer now
    waits for the text field. Runs: the ordinary baseline
    `rb-ws7-visual-base-20261227a` passed 55 of 56 rows, and the one row
    failed on these two comparisons and nothing else. The update
    `rb-ws7-visual-update-20261227a` replaced the two. The rule beside
    the numbers was then taken out (D-35); that change is fainter than
    the comparison sees, so the two files were put back at their
    committed bytes and the update `rb-ws7-visual-update-20261227b`
    replaced them from the field as it is. The ordinary passes
    `rb-ws7-visual-pass1-20261227a` and `rb-ws7-visual-pass2-20261227a`
    each passed 56 of 56, with every screenshot group run fresh. Review: each file was read beside its old golden.
    Inside the field every difference is the numbers, the bold first
    word, the arrows drawn as their three characters, and the old box's
    resize grip gone. In the drawer capture nine pixels outside the
    field differ by two to six levels, on the arrow of the block height
    choice and on a corner of the notes box, and nineteen more by one
    level; the drawing capture has none, and a first refresh had twenty
    others by one level, so they are the browser's drawing and not this
    change.
  - For the maintainer's eye, in the pictures sent:
    - Arrows are drawn as typed. The old box joined `-->` into one
      arrow sign (D-34, F-44).
    - No rule stands between the numbers and the text (D-35).
    - The field cannot be resized by hand, as the old box could. It
      grows with its text to 24 rem and then scrolls.
    - A click on the words "Mermaid text" no longer moves focus into
      the field. A label does that for a native control only, and the
      lint refuses a click handler on plain text. It is a few lines if
      wanted.
  - Not done: nothing is pushed or merged; `make check` and
    `make release-check` were not run; the 500 ms bound was not timed;
    no screen reader was run over the list; the field was tried in
    Chromium only, the one browser the harness runs.
  - Merge: `main` (at `d799e59d6`) has since changed four of these
    files: the Report Composition row catalog, the frontend source
    ownership list, the visual golden manifest and the generated render
    index. The lockfile is regenerated through its target after a
    merge.

**G-8. The stored form of slide text (F-8). Needs Q-1, Q-2 and AL-5.**

- Remediation, in the recommended form of Q-1: the text block holds its
  content as a small tree in place of Markdown: paragraphs, code blocks,
  lists and strips, with runs of text that carry bold, italic or code, and
  with badges and swatches as items. Characters are only characters. The
  slide kit draws the tree and no longer parses stored text. Text copied
  from the incident enters as plain runs. The deck document becomes
  `cartulary.report_composition.v3`.
- Area: Composition NLSpec §7, §8, §13 and §16 (AL-5), the document
  contract and its generated code, the Composition module's validation,
  `packages/slide-kit/src/text.ts` and `document.ts`, the builder's edits,
  record insertion, the event map and the starters, the six shared test
  decks, the e2e fixtures, the analyst guide.
- Rationale: incident text is full of `*`, backticks and backslashes. A
  format that reads them as marks will keep misdrawing it, and an escape
  rule moves the hazard to every writer.
- Long-term benefit: no writer of slide text, present or later, can turn
  typed characters into formatting. G-9 and G-10 then need no parser.
- Compatibility and migration: a breaking change to the deck document.
  Existing decks are converted or deleted under Q-2. Exports are PDFs and
  are unaffected.
- Risk if left: G-10 cannot be built safely, and F-8 stays a defect with no
  repair an analyst can make.
- Passes when: a record whose text holds `*`, backticks, `- ` and `1. ` at
  line starts is inserted and drawn as its characters; every tree the
  contract admits draws, and the server refuses every other; the six test
  decks draw as before within 1 px, apart from text that F-8 misdrew.
- Result, 2026-12-28: built by WS-8 and committed on the worktree
  branch `rb-authoring-ws8-text-form` (section 12). Against the
  three conditions. First: a note whose body holds `*`, backticks, `- `
  at a line start and `:badge[1]{.red}` is inserted in the browser row
  of the Incident panel, saved as plain characters and shown as typed
  on the slide; the unit test of record copies adds `1. ` at a line
  start, a fence and a `:seg` line. Second: the kit's and the server's
  rule tests refuse documents that break the tree's rules and its two
  bounds, and eighteen mutations of those rules and of the builder's
  reader each fail a test (section 12); the six shared decks hold
  every node kind and every inline kind between them, and each of
  their presentation steps matches its PDF page. Third: the visual
  suite passes against the committed goldens, eleven of them of the
  report builder, with none refreshed. No row compares all six decks
  with their drawings from before WS-8; the goldens are that
  comparison for the slides they show. AL-5 was adopted the same day
  (section 7.14), so the build and the adopted text agree, and both
  are on `main` since the merge `5efa0f2a4` of 2026-12-28 (K-51). The
  text field keeps one known limit (K-50).

**G-9. Colored code (F-9). Needs AL-6; D-5 settles the language list.
Follows G-8.**

- Remediation: a code block may name a language from a closed list. The
  slide kit tokenizes it with Shiki's synchronous highlighter and JavaScript
  regex engine, and draws each token as a text node inside an element whose
  class comes from a closed set. The slide's style sheet holds the colors.
  A block with no language, or with one outside the list, draws as today.
- Area: Composition NLSpec §8 (AL-6), `text.ts`, `slide.ts`, the slide
  kit's package file and import boundary, goldens.
- Rationale: a query or a command line is read faster when its strings,
  keywords and comments differ.
- Long-term benefit: the token classes are the deck's own, so a later
  highlighter change cannot change a deck's colors.
- Compatibility and migration: additive once G-8 is in.
- Risk if left: analysts paste screenshots of colored code, which cannot be
  edited or searched.
- Passes when: each listed language has a fixture block and a golden; every
  token color meets 4.5:1 on the code background (Design §13.2); the canvas
  and the PDF agree within 1 px; typing in a text block that holds a code
  block of the largest allowed size still meets AC-693's budget; the text
  is drawn only as text nodes (REQ-RC-101).
- Since 2026-12-28: AL-6 is drafted (section 7.17). Q-15 asked which
  tokenizer colors the code (F-106, F-107).
- Since 2026-12-29: Q-15 is answered with the slide kit's own readers
  (D-81), so the second sentence of the remediation above is replaced:
  the slide kit reads the text itself, in one pass, with a reader for
  each language, and Shiki is not added. The rest of this entry
  stands, and "Passes when" gains the cases of `RC-FIX-130` once
  AL-6a is adopted.
- Since 2026-12-29: AL-6a and AL-6b are adopted (D-82), so "Passes
  when" also holds the cases of Composition's `RC-FIX-130`: a block in
  each language and one with `null`, the hostile blocks at the text
  bound, the sixteen-fold comparison, and the two refused documents.
- Since 2026-12-29: built by WS-9, commit `5745ab600`, and on `main`
  since the merge `46999753b` (section 12). "Passes when", clause by
  clause:
  - A block in each language and one with `null`: the deck of the new
    browser row and of the two captures, and the kit's samples. The
    two goldens hold the eight blocks.
  - Each token color on the code background: 5.16:1 to 7.37:1, and
    the plain text color 16.03:1 (D-83). The drawing row computes
    them from the kit's own values.
  - Canvas and PDF within 1 px: the browser row, for both slides.
  - Typing: AC-693's row passes at 31.4 ms, and beside a code block
    of 4,900 characters a probe gives 22 to 30 ms at the 95th
    percentile (F-111, K-72).
  - Text nodes only: inside a colored block the drawing row finds
    text nodes and `span` elements, each with one class of the six
    and no other attribute.
  - `RC-FIX-130`: the hostile blocks and the sixteen-fold comparison
    are the reader's proportion tests and the drawing row (D-85); the
    two refused documents are cases of the server's document test and
    of the kit's.

**G-10. Visual text editing (F-10). Needs AL-7. Follows G-8.**

- Remediation: edit a text block in place with a ProseMirror editor whose
  document is the tree of G-8 and whose elements and classes are the slide
  kit's own, so the block looks the same while it is edited. The ribbon
  gains text tools: bold, italic, code, bulleted list, numbered list, code
  block with its language, badge and swatch with their color, and strip.
  Speaker notes and titles stay plain text boxes (REQ-RC-103).
- Area: `editor/SlideEditor.tsx`, a new editor module and a text tools
  file, `editor/typingAcknowledgement.ts`, builder styles, the slide kit's
  drawing vocabulary, Design §13.2 (AL-7), unit and browser rows, the
  typing measurement row, goldens, the analyst guide.
- Rationale: the analyst is making a presentation, not writing markup.
- Long-term benefit: the builder shows what prints while typing as well as
  after.
- Compatibility and migration: none for stored data beyond G-8. The canvas
  text editor's test ID stays; tests change how they type.
- Risk if left: the badge, swatch and strip forms stay unused because
  nobody remembers how to type them.
- Passes when: entering and leaving the editor moves no drawn text by more
  than 1 px; every text tool has a keyboard path and an accessible name;
  typing any character leaves that character in the text; AC-693's row
  passes within its budget; a deck change that arrives from the server
  while a block is edited leaves the caret where it was; Undo outside the
  field restores the deck as today.
- Baseline (WS-0, section 3.3, items 6 and 8): unit rows can drive the
  editor in jsdom with three layout stubs, kept in a test-support file,
  and set the caret through the editor before typing. The editor is 68 KB
  gzipped beside a builder chunk of 121 KB (K-15).
- Since 2026-12-29: AL-7 is adopted in three parts
  (section 7.18, D-89, D-90). The draft found that a list's numbers need a
  rule (F-112), that an editor shows an empty line the document
  cannot hold (F-113), and that the selector rule binds the editor
  (F-114). "Passes when" also holds the cases of `RC-FIX-131` and
  `RC-FIX-132`. The library is authorized (Q-16, D-92).
- Since the prototype of 2026-12-29 (K-73): the drawing holds (F-116);
  the kit's lines without characters are repaired first, as this
  workstream's first part (F-117, D-91); and the caret, composed text
  and side by side runs need handling of the builder's own (F-118).
- Built 2026-12-29 in the worktree (section 12; F-119 to F-125, D-93 to
  D-98). Sizes, raw and gzipped, from the build of the last measurement
  run: the builder's chunk is 298,766 and 89,753 bytes, against 315,401
  and 94,719 in a build of `main` of the same day, because the typed
  forms and the text box left it. The editor and its library are a
  chunk of their own of 231,533 and 71,698. With the repair of F-123
  and F-124 that chunk is 234,406 bytes.

**G-11. The renderer's PDF library (F-12). Declined 2026-12-27 (Q-6).**

- Decision (Q-6, 2026-12-27): not done. The maintainer chose to stay on
  `pdf-lib` 1.17.1. The entry below stays as the record of what a move
  would take, and WS-0's comparison (section 3.3, item 11) stays as its
  evidence. K-25 records the risk accepted.
- Remediation: replace `pdf-lib` 1.17.1 with `@cantoo/pdf-lib` at one exact
  version, in the renderer and in the web client's e2e support, imported
  under its own name. Rename the package in the pin registry, in the
  installation manifest contract and in the server's installation check.
  The renderer keeps the options it passes today and turns on none of the
  fork's additions. WS-0 first runs both libraries over the same exports
  (section 8.1, item 11).
- Area: `packages/report-renderer/package.json`, `src/pdf.ts` and four
  test files; `apps/web/package.json` and `e2e/support/reportBuilder/`;
  `tools/toolchain_pins.json`; the installation manifest contract and its
  generated code; `internal/platform/renderprocess/installation_linux.go`
  and its test; two fixtures under `tools/release-evidence/tests/`; the
  lockfile; the image's renderer layer.
- Rationale: the library that reads every exported PDF should have
  someone who fixes it.
- Long-term benefit: the renderer can follow Chromium's PDF output as it
  changes, and a fault found in the library has a place to be fixed.
- Compatibility and migration: no stored data changes, and stored exports
  keep their bytes. A new export of an old document may differ in bytes
  from the earlier one; REQ-RC-133 requires the same pages, text and
  drawing positions, not the same bytes. The installation manifest's
  package list changes by one name, so a server built after the change
  refuses an installation built before it; the image carries both. The
  toolchain snapshot's lockfile and package store digests change, as for
  any dependency change. The renderer's package store gains the fork,
  three of its dependencies and its peer, and loses `pdf-lib` and its two
  `@pdf-lib` packages.
- Risk if left: exports stop on a Chromium upgrade for a reason nobody
  upstream will fix. The risk of moving is K-11.
- Passes when: every assertion of the renderer's PDF tests holds
  unchanged, each forbidden name among them; the server's reader admits
  the export of every fixture deck; a normalized deck PDF holds no object
  stream; two normalizations of one input are byte-identical; the fixture
  decks' pages match the baseline within 1 px; Reporting's rows for a
  rendered PDF pass; the installation check passes with the new name and
  refuses a manifest that holds the old one; the lockfile holds no
  `pdf-lib@1.17.1`; the release license report lists the fork and its
  dependencies.
- Trap: the fork declares options that open an encrypted file with a
  password and that load a file for an incremental update. Either would
  weaken what the renderer checks. The renderer passes neither option,
  and a test holds that an encrypted file is still refused.
- Baseline (WS-0, section 3.3, item 11): the ten PDF tests pass against
  the fork. Over five prints its output equals today's except the
  header's version byte, `%PDF-1.4` for `%PDF-1.7`, and the server's
  reader admits it with the same page counts. No fixture pins a PDF's
  bytes or digest. The added options default to off.

**G-12. Further diagram types (F-13). AL-8 is adopted (Composition 2.9.0);
D-9 settles the list. Follows G-5.**

- Remediation: allow the quadrant chart, the Sankey diagram and the
  fishbone diagram, by the mechanism of G-5. Each is added to the slide
  kit's type list with a size bound and its refused statements, to the
  frame's chunk list, and to the profile with colors from the deck's inks.
  The profile sets the Sankey's link color so that its drawing holds no
  gradient.
- Area: Composition NLSpec §9 and §16 (AL-8), `diagram-checks.ts`,
  `mermaid-profile.ts`, `apps/web/vite.config.ts`, the renderer's Mermaid
  stage, one test diagram per type, goldens, the analyst guide.
- Rationale: a briefing ranks risks or actions on two axes, shows how much
  data moved between hosts, and sets out the causes of an effect. Each is
  a standard figure, and today each is drawn in another tool.
- Long-term benefit: as for G-5, the figure is deck text.
- Compatibility and migration: additive. Text of these types that is saved
  today is kept and not drawn; after the change it is drawn.
- Risk if left: these figures stay outside the deck, where the builder
  cannot show what prints.
- Passes when: G-5's criteria hold for each type; the Sankey's drawing
  holds no `linearGradient` and no `url()` value; the frame document grows
  by no more than WS-0 measured for the three chunks.
- Trap: the Sankey's default link color is a gradient, which Table 9-B
  refuses. A test diagram drawn without the deck profile would pass the
  type check and fail in the conversion.
- Baseline (WS-0, section 3.3, item 12): the quadrant chart and the
  fishbone are admitted as drawn. The Sankey is admitted with its link
  color set to `source`, `target` or a fixed color, which meets D-9's
  condition. The conversion drops the links' blend style, so links that
  cross print in their plain colors.
- Draft (WS-S, 2026-12-26, section 7.5): AL-8 is drafted beside AL-2,
  and was adopted the same day. Each type is bounded at 160 (points, links, causes) and
  none has a statement to refuse. REQ-RC-112 gains one sentence for the
  Sankey's plain link color. A `<br>` in a label breaks a line in a
  fishbone and in neither of the other two (corrected by WS-12, F-29; the
  draft note said in none).
- Result (WS-12, 2026-12-27, on the branch
  `rb-authoring-ws12-diagram-types` above WS-5's commit, since committed
  as `ecfbc60d2` and on `main` since 2026-12-27): every criterion holds but the last
  as it is worded. The
  three chunks add less than the baseline measured, and the kit's own
  code for the types adds 2,377 bytes more.
  - What changed. Twenty files. The slide kit lists ten types, with the
    constructs `quadrant_points`, `sankey_links` and `fishbone_causes`,
    each bounded at 160. A fishbone's bound counts every line after the
    first, at any depth. The profile colors and sizes the three types
    (D-18, D-20). One module is new, `sankey-layout.ts`, the Sankey plan.
    The frame carries the three chunks, the builder has a sentence for
    each construct, and the Go export stage knows the three names. No
    admission rule changed, and nothing was added to the deck's SVG list.
    The chart pages browser row now holds five slides, one for each chart
    and further type. The analyst guide has a section for the three. No
    golden holds one of the three types, as none holds a chart.
  - The Sankey (D-18, D-19, F-25 to F-27). Mermaid's own drawing failed
    D-9's condition in three ways that the baseline's one sample did not
    show: a gradient on every link, node colors from Mermaid's scale, and
    one fixed size. The profile sets the link color and the label style.
    The other two depend on the text, so the kit plans each Sankey from
    its parsed links: the columns d3-sankey will use, the fullest of
    them, and the node names in order. The drawer then sets Mermaid's
    size and node colors from the plan. The same plan refuses what
    Mermaid cannot lay out, before Mermaid draws. A first form colored
    nodes only and left the size alone; a Sankey of 160 links then made
    the browser log an error, which is how F-25 was found.
  - Criteria. Each type draws to the same bytes twice, at its bound and
    in smaller samples. The admission returns each unchanged. One past
    each bound is refused by its own construct in the kit, the builder,
    the built frame and a failed export. No Sankey drawing holds
    `Gradient` or `url(`. Each PDF page matches its slide within 1 px
    (the chart pages row of run `rb-ws12-owner-20261227a`).
  - Frame. The built frame is 6,742,589 bytes, 2,323,367 gzipped: 77,493
    bytes (1.16%) and 18,190 gzipped (0.79%) over WS-5's. Built once
    without the three chunks it is 6,667,473 bytes, so the chunks add
    75,116 bytes, under the 75,771 the baseline measured for them. Over
    three rounds of seven fresh loads each, with another session's run
    loading the host, the frame was ready in 595, 489 and 477 ms against
    WS-5's 489, 498 and 473 ms, and a first flowchart took the same time
    in the two quiet rounds. A first drawing of each new type took 11 to
    18 ms.
  - Earlier types. Nine drawings of the seven earlier types are the same
    bytes with this change and without it, so no golden moves.
  - Verification. `make test-slice OWNER=module.reportcomposition`: 99 of
    99 rows passed, the 21 browser rows among them (run
    `rb-ws12-owner-20261227a`). `make test-slice AFFECTED=check` over the
    20 files: 1,718 of 1,719 rows passed (run
    `rb-ws12-affected-20261227a`). The other row is a Timeline paint
    timing test this change does not reach. It ran past its time limit
    while another session's stress run loaded the host, and alone it
    passed in one second (run `rb-ws12-timeline-row-20261227a`).
    `make lint` passes for `CHECK=types`, `frontend` and `go`. Each of 67
    one-line mutations of the kit fails a kit test, and each of nine of
    the Go construct list and the builder's sentences fails its own
    test. The built frame gave the kit's answer for each of 86 texts and
    logged no error.
  - Not run: `make check`, the visual rows, and the Recovery and
    extensions rows that open a deck. No mutation was run against the
    renderer's test or the frame's chunk list.

**G-13. Tables in slide text (F-14). Needs AL-9; D-10 and D-11 settle the
shape and the keys. Follows G-8 and G-10.**

- Remediation: the text tree of G-8 gains a table: rows of cells, with a
  first row that may be a header. The slide kit draws it with the deck's
  own styles. The editor of G-10 edits it with `prosemirror-tables`, which
  gives the keys that move between cells, the selection of a range of
  cells, and the actions that add and remove rows and columns; the
  ribbon's text tools gain those actions. A range copied from a
  spreadsheet pastes as a table.
- Area: Composition NLSpec §7, §8 and §13 and Design §13.2 (AL-9), the
  document contract and its generated code, the Composition module's
  validation, `packages/slide-kit/src/text.ts`, `slide.ts` and
  `document.ts`, the editor module and text tools of G-10, builder styles,
  fixtures, goldens, the analyst guide.
- Rationale: affected hosts, indicators and sequences of times are tables
  wherever analysts keep them. A slide that cannot hold one gets a list
  that loses its columns, or a picture of a table.
- Long-term benefit: a table is deck data, edited, merged and printed
  like other text.
- Compatibility and migration: none beyond G-8 when AL-9 is adopted with
  AL-5. Adopted later, it changes the document contract a second time.
- Risk if left: tables stay pictures, and the tree's shape is settled
  without them.
- Passes when: every table the contract admits draws, and the server
  refuses every other; the canvas and the PDF agree within 1 px for a
  table at each bound; entering and leaving a cell moves no drawn text by
  more than 1 px; every table action has a keyboard path and an accessible
  name; a header row is drawn as header cells; a pasted spreadsheet range
  within the bounds becomes a table, and one beyond them is refused with
  its reason; AC-693's row passes for typing in a cell.
- Trap: column widths. A browser's own table layout differs between
  engines, so widths left to it could break the 1 px agreement between
  the canvas and the PDF. D-10 keeps them out of the browser's hands.
- Built and merged 2026-12-30 (section 12; F-130 to
  F-132, D-102 to D-104). The editor's chunk is 273,801 bytes, 85,611
  gzipped, against 231,533 and 71,698 when WS-10 was measured. The
  workbook's grid is not in it.

**G-14. Marked changes (F-15). AL-10 is adopted (Design 0.19.0); D-12 and
D-13 settle the version and the marks.**

- Remediation: mark what differs in the two places where the builder asks
  the analyst to pick between two versions. For a changed record that
  offers `Update`, the block's controls show the text now on the slide and
  the text `Update` would put, with the removed and added words marked.
  For a conflicted slide, the conflict view lists under its two drawings
  the blocks that differ, with the differing words of a text block and the
  differing lines of Mermaid text marked. `diff` makes the comparison.
- Area: `deck/ConflictView.tsx`, `editor/ChangedMenu.tsx` and the block
  drawer, `deck/recordChecks.ts`, a new comparison module in the builder,
  builder styles, the import boundary policy, Design §13.2 (AL-10), unit
  rows, the conflict view's goldens.
- Rationale: `Update` replaces the analyst's edits to copied text, and
  `Keep mine` or `Keep theirs` drops one side of a slide. The analyst
  should see what goes before choosing.
- Long-term benefit: one comparison module for any later choice between
  two versions.
- Compatibility and migration: none. No stored data changes, and the
  three actions do what they do today.
- Risk if left: a pick is made by comparing two pictures, and work is
  dropped with the analyst's consent but without their knowledge.
- Passes when: two versions of a slide that differ in one word of one
  text block mark that word on both sides and nothing else; a slide
  deleted on one side shows no marks; a changed record that offers
  `Update` shows each removed and added word before the choice; every mark
  has a cue other than color and is announced; marked text meets 4.5:1;
  the conflict view still shows both versions at the same scale with one
  action each; the comparison of two text blocks at the 5,000-value limit
  is timed and recorded.
- Note: the comparison reads a block's text as it is stored. If WS-14
  lands before WS-8, WS-8 changes the one function that gives it that
  text.
- Draft (WS-S, 2026-12-26, section 7.6): AL-10 is drafted, and was
  adopted the same day.
  The comparison sits in the block's controls, opened by a new `Compare`
  item of the changed-record menu. The conflict list also names the
  slide's title and its speaker notes, which the two drawings cannot
  show apart. The draft reads REQ-RC-142 as leaving such marks free, and
  the adoption confirms that reading.
- Result (WS-14, 2026-12-27, commit `bce2e1ee6` on the branch
  `rb-authoring-ws14-marked-changes` above `cd4625356`, 37 files, not
  on `main`): the seven criteria hold, six by test and the timing by
  measurement.
  - Built, changed records. The menu `Changed in the incident` offers
    `Compare` first when a record offers `Update`, with the description
    "Opens this block's controls in the drawer" (D-39). The block's
    controls then begin with `Changed in the incident`: for each such
    record its name, the whole text on the slide now with the words
    `Update` would remove struck through, the whole text after with the
    added words underlined, and `Update` and `Keep mine`. A box's or an
    arrow's label is compared as `Label now`. After a choice made there
    the drawer stays open and its heading takes focus. The record check
    now gives each text `Update` would change beside the text it would
    put, in place of a yes or no, so the menu's offer and the comparison
    read one list.
  - Built, conflicts. Under the two versions the canvas lists `What
    differs`: `Title`, `Speaker notes`, and each differing block by the
    name the canvas gives it, in this browser's slide order, then the
    blocks only the saved version holds. A title, notes or a text block
    shows both texts with the words one version alone holds underlined;
    a diagram shows both Mermaid texts with whole lines underlined. A
    block that differs in another way, or that one version alone holds,
    is named without marks. A version in which the slide was deleted
    has no list, and a change of layout alone gets one sentence saying
    so (D-40).
  - The comparison (D-37, D-38). A new folder, `compare/`, holds it and
    is the one place that may import `diff`. Words are what white space
    parts; Mermaid text is compared by line; white space is never marked
    alone; each side's runs join to its text exactly. It is bounded at
    1,000 edits (F-49).
  - Marks (D-41). A mark is a 2 px underline or strike in the text's own
    ink, and each marked run is a group named `Removed`, `Added`, `Only
    in your version` or `Only in the saved version`. Marked text
    measures 16.7:1 in the drawer and 18.7:1 in the conflict list.
  - Timing, the criterion's figure: with the builder's own module on
    this host, the worst of sixteen cases at the limits was 38.2 ms (two
    Mermaid texts of 64 KiB in one-byte lines, shuffled). Two text
    blocks of 5,000 values took 0.1 ms with one word changed and at most
    36.5 ms. The same cases without the bound are in F-49.
  - The library (D-12). `apps/web/package.json` names `diff` 9.0.0:
    BSD-3-Clause, no dependency, no install script, with its license
    file. The import rule `frontend-text-comparison-package-boundary`
    admits it in `compare/textDifference.ts` alone. The web build's
    notices text names it, and the notices browser test asks for it.
    The lockfile changed through `make frontend-lockfile-update`.
  - Size: the builder's chunk is 310,130 bytes and 92,728 gzipped,
    against 292,295 and 87,016 before: 17,835 and 5,712 more, for the
    library (8,278 and 3,041 alone at WS-0 item 14) and the step's own
    code and styles.
  - Proof. Three new unit rows hold the comparison (three titles), the
    slide's differences (two) and the conflict list (two). One new title
    holds the drawer's comparison. Registered titles of the slide
    editor, the open deck and the record check were extended for
    `Compare`, the drawer's choices and focus, and the texts `Update`
    would change. The two registered browser tests were extended: the
    conflict test holds the one differing word marked on both sides and
    nothing else, the underline, the ink, the contrast, the equal width
    of the two drawings and the list below them; the changed-record test
    opens `Compare` with the keyboard and holds its description, the
    struck and underlined words, their ink and contrast, that nothing
    changed, `Keep mine` and `Update` from the drawer and the focus
    after. Mutations: twenty-nine one-line changes by direct tool runs
    and three more through the browser rows each fail a test.
  - Goldens: none changed. No golden holds a conflicted slide or a
    changed record, and the builder's five visual rows pass on the
    committed goldens.
  - Not done or not verified. `make check` and `make release-check` were
    not run. The conflict list and the comparison were tried in Chromium
    only, at the default presentation: not under 200% zoom, wider text
    spacing or a narrow window, and not with a screen reader. No visual
    golden holds either. The 500-edit and 2,000-edit bounds were timed
    only with the library alone.

## 6. Decisions for the maintainer

- **Q-1. How is slide text stored?** Form A keeps the Markdown string and
  adds an escape character. Form B stores a tree (G-8). Recommendation:
  form B. Form A is the smaller change, but it must pick an escape
  character, and a backslash already has a meaning in the text analysts
  write: `C:\*` and `\\server\share` would draw differently from today.
  Every writer would then have to escape, and one that forgot would bring
  F-8 back. Form B costs a new deck document version, with the contract,
  server validation and fixtures that follow.
  **Answered 2026-12-28: form B.** The maintainer's words: "Form B,
  there are no existing slide decks outside of tests. Do not worry about
  creating a conversion mechanism, just implement the update". WS-8
  built it the same day (G-8, section 12).
- **Q-2. What happens to existing decks under form B?** Convert them once
  with the current parser, or delete them as the 00056 cutover did.
  Recommendation: delete if no deployment holds a deck anyone needs, since
  it needs no conversion code; otherwise convert. Either is a migration and
  needs explicit authorization.
  **Answered 2026-12-28: neither.** By the same words no deck exists
  outside tests, so none is converted and none is deleted. WS-8 holds no
  conversion code and no migration (D-54). A deck stored in the v2 form
  would not open (K-52).
- **Q-3. May the deck fonts gain Noto Sans Symbols 2?** The font notice
  records a choice to leave Noto packs out. Recommendation: yes, for this
  one symbols font, 672 KB as measured. It repairs 25 of the 37 symbols
  found missing, ✓, ✗ and ⚠ among them. The twelve it lacks stay boxes in
  the PDF; the fonts that hold them are 227 KB to 1,983 KB each and stay
  out, with the fonts for further scripts, until a profile declares them.
  WS-0 raises one further choice. A character no deck font holds is drawn
  from the analyst's machine on the canvas and as a box in the PDF. A
  closing face in the deck's font list that draws the box for every
  character would make the canvas show what prints. It is not planned;
  say if it should be.
  **Answered 2026-12-27: allow all four fonts.** Asked with three
  choices (this one font, all four, none), the maintainer chose "Allow
  all four fonts": Noto Sans Symbols 2 v2.008 (672 KB), Noto Sans Math
  v3.000 (991 KB) for ⇒ ⇐ ↳ ⟶, Noto Sans Symbols v2.003 (227 KB) for ⚑,
  and the monochrome Noto Emoji (1,983 KB) for ℹ and the six emoji. All
  37 symbols found missing then print. Together the files are about
  3.9 MB. What they add to the frame document is not measured: about
  5 MB if the ratio measured for the first font holds. On the closing
  face the maintainer chose "Examine it first": a candidate is looked
  at in scratch space only, and nothing is planned or built before the
  facts are back. They are in F-56 and F-57, and Q-10 puts the choice.
- **Q-4. In what order?** Recommendation: the order of section 8, which
  puts the work that needs no adoption first and the text form last. The
  survey ranked the libraries by benefit, ProseMirror first; that order
  would start with the largest change and its migration.
  **Answered 2026-12-28: colored code, then visual text editing, then
  tables.** Asked once the text form was on `main`, so the question
  was the order of WS-9, WS-10 and WS-13. Read first: a stored code
  block holds no language and the text tree has no table, so colored
  code and tables each add to the deck document, and the editor
  changes no stored data. Two other orders stood beside it: the
  editor first, and both document changes drafted as one (D-79).
- **Q-5. What must the notices cover, and who reviews `elkjs`?**
  Recommendation: cover the browser bundle and the three binaries now, and
  the renderer's packages and browser if WS-0 finds their own license files
  missing. The EPL-2.0 terms of `elkjs` need a reading by someone who can
  give legal advice; this plan cannot, and ELK cannot be dropped while
  REQ-RC-115 requires it. WS-0 found the renderer's browser with its
  license file, 640 of its 706 packages with one, and its Node binary and
  twelve font files with none. The recommendation therefore covers those
  two and the 66 packages as well.
  **Answered 2026-12-27.** Cover everything that ships: the browser
  bundle, the three binaries, and the renderer's Node binary, twelve font
  files and 66 packages. For `elkjs`, ship its EPL-2.0 text with the
  address of its source. The legal reading is still owed; the maintainer
  arranges it, and WS-4 is not held for it.
  **No longer owed since 2026-12-31:** `elkjs` is to go (D-112).
- **Q-6. Does the renderer move to `@cantoo/pdf-lib`?** The choices are to
  move to it, to move to `@pdfme/pdf-lib`, or to stay on 1.17.1.
  Recommendation: move to `@cantoo/pdf-lib` at the exact version WS-0
  tests, and only if WS-0 item 11 finds its output admitted by the
  server's reader and equal in pages to today's. Staying is defensible,
  for the reasons F-12 gives, and the fork brings more code and four more
  packages into the render sandbox. The second fork is published under
  another project's scope and its package was not read. WS-0 met the
  condition: the fork's output differs from today's in the header's
  version byte alone, and the server's reader admits it (section 3.3,
  item 11).
  **Answered 2026-12-27.** Stay on 1.17.1. G-11 is declined and WS-11 is
  not planned. `@pdfme/pdf-lib` was not read.
- **Q-7. Do the Go binaries' license texts ship as files in the
  image?** AL-11 (section 7.10) adds them to the inputs
  TH-HARNESS-REQ-884 names. Recommendation: adopt it. The other way is
  a generated text committed to the repository and embedded in each
  binary. That adds about 540 KB of other projects' license texts to
  the tree, a regeneration on every dependency change, and a command to
  print the text. Leaving it open leaves 64 modules' texts out of the
  product (K-26).
  **Answered 2026-12-27.** Adopt it. AL-11 is applied (section 7.10),
  and the Go half of WS-4 can be built.
- **Q-8. Is `gcc-16-base` pinned for three copyright files?**
  `libatomic1`, `libgcc-s1` and `libstdc++6`, the GCC runtime libraries,
  keep theirs in that package (F-32). Recommendation: pin it, so the
  installation holds a text for every pinned system package. It is a
  pin addition and needs the maintainer's word and network access.
  Under TH-HARNESS-REQ-886 a pinned package from which nothing is
  copied is an error, so its copyright file would count as what is
  copied from it.
  **Answered 2026-12-27.** "Pin the newest gcc-16-base." It is pinned
  at `16-20260322-1ubuntu1` (G-4's result). "Newest" was read as the
  newest build the pin's snapshot holds, which is also the only build
  the three pinned libraries accept. A newer build, `1ubuntu1.1`, has
  since been published for it and for those three libraries. Taking it
  means moving the snapshot date and replacing libraries that ship,
  which is Q-9.
- **Q-9. Does the system package pin move to a newer snapshot?**
  Eighteen of the 40 packages pinned before 2026-12-27 have a newer
  build, 11 of them security updates, `libc6` among them (F-38).
  Recommendation: move it, as a change of its own outside this plan's
  workstreams: one new snapshot date and every package at that date's
  build, then the renderer's rows and a release check, because the
  libraries under Chromium change. It needs the maintainer's word and
  network access. Staying leaves published security updates out of the
  image (K-29).
  **Answered 2026-12-27: move it now.** The maintainer chose it over
  moving after the merge and over leaving the pin, with one release
  check at the end (it failed under host load, F-55; section 12 says
  what stands in its place). Done the same day, commit `4e8261186` on
  the branch `rb-authoring-q9-system-package-snapshot`, above WS-14's:
  the snapshot is `20261227T000000Z`, and 19 of the 41 packages take a
  newer build, twelve of them from the security pocket (F-53). The other
  22 are the same bytes. No package gained or lost a dependency name,
  and none was added to the pin. Section 12 holds the proof.
- **Q-10. Does a closing face join the symbols font step?** Raised by
  Q-3 and examined in scratch on 2026-12-27 (F-56). Recommendation:
  yes, Adobe NotDef 1.001 as its OpenType file: 21 KB, and about 28 KB
  more in the frame document as inline data (computed, not measured).
  It is declared first under the deck's sans and mono family names in
  all three hosts, with its license and provenance file like the other
  fonts. A character no deck font holds then shows on the canvas as
  the box that prints, in place of a glyph from the analyst's machine
  that never reaches the PDF. Costs: a fifth font in the manifest and
  in the renderer's runtime; what prints for such a character changes
  from a hollow box to a wider crossed one; an analyst no longer sees
  on the canvas the text of a script the deck cannot print, though the
  drawer's text field, which draws with the application's fonts, still
  shows it.
  One condition goes with it. The kit must draw without variation
  selectors while the stored text keeps them, or the face prints a box
  over the text after one (F-56). The same step closes F-57 for ⚠️, ℹ️
  and ❤️, which drew alike in both places without the selector. WS-3
  would examine it and draft a unit if adopted text has to change. If
  selectors must be drawn as typed, the face as published does not
  fit; a copy with empty glyphs for them would, and the OFL allows
  one, but it is not examined.
  **Answered 2026-12-27: add it, and draw without selectors.** Asked
  with four choices (the face with selectors dropped, selectors
  dropped only, a modified face examined first, neither), the
  maintainer chose "Add it, drop selectors". The face joins WS-3 as a
  fifth font, and the kit draws text without variation selectors while
  the stored text keeps them. WS-3 examines that drawing rule before
  it builds it, and drafts a unit for adoption if adopted text has to
  change (AL-12).
- **Q-11. Do generated reports draw with the new fonts too?** Raised by
  AL-1's draft (section 7.11, F-58). Core 04 gives a deck export and a
  generated report one pinned font set. Recommendation: decks only.
  The five files then sit outside that set, the slide kit declares them
  for a deck export, and a generated report draws as it does today.
  That takes AL-1b and AL-1c. The other answer takes AL-1b alone and
  leaves Core 04 as it is: the five files join the one set, a report
  prints the symbols too, and the closing face's wider box and its box
  over the letter after a selector reach reports, which have no slide
  kit to draw without selectors. Neither form was measured on a report.
  **Answered 2026-12-27: one set, all five.** Asked after a measurement
  on report-style text (F-59). A third option stood beside the two
  forms, the four Noto fonts in the set and the closing face with
  decks only; the answer is the second form as drafted. The five files
  join the runtime's one font set, Core 04 stays as it is, and AL-1c
  is withdrawn. A generated report
  therefore draws with the new fonts: symbols print, a line holding
  one can be wider, and a character no font holds prints the closing
  face's box, twice after a variation selector (K-42).
- **Q-12. Does the diagram frame take its fonts by message from the
  builder page?** Raised by WS-3 (F-66, D-43). The builder page loads
  the same font files for its own canvas. If it handed their bytes to
  the frame, the frame document would hold no font: about 4.6 MB, less
  than before WS-3, with one list of files, no encoded file in the web
  build, and one fetch of each file whatever the server's headers
  (F-67). The cost: Core 04 REQ-04-046e says "The frame receives a
  diagram's text and returns its drawing by message", so that sentence
  gains the font files in a Core 04 unit; the frame's protocol gains a
  message and its failure path; and the frame can draw only once the
  page has fetched the files. Recommendation: yes, as a step of its own
  after WS-3 merges.
  **Answered 2026-12-27: send by message.** Asked after a measurement of
  the built files (F-68). Two other options stood beside it: keep the
  fonts in the frame document, and measure a prototype in scratch first.
  The Core 04 sentence is drafted as unit AL-13 for the maintainer's
  adoption before anything is built, and the build is WS-15 (G-3,
  section 8). The time to the first diagram this way is not measured;
  WS-15 measures it before its commit.
- **Q-13. How is a browser's kept copy of the frame document and of a
  font file replaced after an upgrade?** Raised by WS-15 (F-71). The
  server answers every file of the web build with one fixed
  `Last-Modified` and no `Cache-Control`, so Chromium keeps a file as
  current for years and asks again only when its cache drops the file.
  The frame document, the font files and `fonts.css` have fixed names.
  A browser that opened the builder before an upgrade keeps drawing
  diagrams in the earlier build's frame while the page and the PDF use
  the new build, and a release rolled back to one from before WS-15
  leaves such a browser without diagrams in the builder until its copy
  goes. Asking again with `If-Modified-Since` would not help as the
  server stands: the time is the same in every build, so the answer is
  304. Two forms would close it: a name that carries the file's digest,
  or an `ETag` taken from the digest the asset manifest holds, with
  `Cache-Control: no-cache`. Either changes the server's static file
  handling, and the first also the fixed path the frame's response
  headers are registered under. The adopted text was not read for this
  question. Recommendation: plan it as a step of its own; it matters
  from the second release that holds the builder. Not examined: any
  browser but the pinned Chromium, an ordinary profile's disk cache, and
  a proxy in front of the server.
  **Answered 2026-12-28: ask before each use.** Asked after the adopted
  text was read and the built client's files were counted (F-77). Three
  other options stood beside it: a digest in the file names, leaving it
  as it is, and measuring this form in scratch before deciding. The
  server labels every file of the web build with the SHA-256 its
  manifest holds and tells a browser to check before it uses a kept
  copy (D-62). The adopted text has no rule on this, so a short Core
  requirement is drafted as unit AL-14 for the maintainer's adoption
  before anything is built, and the build is WS-16 (G-3, section 8).
  What the checks cost in time is not measured; WS-16 measures it
  before its commit (K-54). The three things named above as not
  examined are still not examined. The unit is drafted in section
  7.15. A limit found while it was drafted: the rule does not reach a
  copy that a browser stored before it (F-78, K-55). AL-14 was adopted
  on 2026-12-28 in both parts.
- **Q-14. What does the WebSocket route answer to a request that
  arrives over HTTP/2?** Raised by WS-17 (F-95). Once the listener
  offers HTTP/2, such a request is answered `426` with an `Upgrade`
  field, which HTTP/2 forbids, so a strict client reports a protocol
  error. No browser sends such a request. Two forms. Leave it, as an
  accepted oddity of hand-made requests (K-62). Or have `ws.Accept`
  answer such a request itself, before the library, with a status the
  maintainer chooses; that is a public answer of the route, so one
  sentence beside Core 01 REQ-01-708 comes first, as a unit. Not
  examined: which status fits. RFC 9110's `426` requires the
  `Upgrade` field that HTTP/2 forbids, and Go gives a handler no way
  to refuse a request with HTTP/2's own `HTTP_1_1_REQUIRED`. Nor
  whether the answer should be the route's error envelope.
  Recommended: decide before WS-17 is merged, because the merge is
  what makes the answer reachable. Leaving it is defensible.
  **Answered 2026-12-28: a plain `400` from the transport.** Asked
  after the candidates were run and the adopted text was read again
  (F-97). Three other options stood beside it: a plain `426` without
  the field, an answer in the common error envelope by a unit of Core
  01, and leaving it. `ws.Accept` answers a request that did not
  arrive over HTTP/1.1 itself, before the library (D-72). No unit is
  needed: REQ-01-708 already gives the case to the transport, and the
  sentence of this question that asked for one was wrong (F-97). The
  build is WS-18 (section 8).

- **Q-15. Which tokenizer colors a code block?** Raised by the draft
  of AL-6 on 2026-12-28 (F-106, F-107). G-9 planned Shiki. Two forms.
  The library: Shiki's grammars under a line bound. It needs the
  maintainer's authorization as a dependency, 77 KB gzipped with seven
  languages (WS-0); a patch to one grammar, which holds a word the
  telemetry check refuses 19 times (K-33); and the line bound of
  AL-6c, so that a long line stays in one color. It leaves AL-6a's
  growth rule resting on a search, since a bound cannot be read out of
  several hundred backtracking patterns. It gives the finest kinds.
  The slide kit's own readers: one small reader for each language that
  passes over the text once. No dependency, no patch and no line
  bound; the growth rule holds by construction, and the kinds are the
  deck's own. Its costs: seven readers to write and keep, and coarser
  kinds, such as comment, string, number, keyword, variable and
  operator. None is written or sized.
  Recommended: the slide kit's own readers. The measurement changed
  this plan's view: they design the hazard out, and three costs of the
  library go with it. The library is defensible if finer coloring
  matters more than those.
  WS-9 waits on the answer. The adoption of AL-6a and AL-6b does not.
  **Answered 2026-12-29: the slide kit's own readers.** Asked after a
  prototype of them was written in scratch space and measured beside
  the library on the same inputs (F-109), with a picture of seven
  samples colored both ways. Two other options stood beside it: Shiki
  under the line bound, and leaving code uncolored. What follows is
  D-81.

- **Q-16. Is the editor library of WS-10 authorized?** Raised by the
  draft of AL-7 on 2026-12-29. G-10 builds the editor on ProseMirror:
  seven packages and their three dependencies, named with their
  versions in F-115, all MIT, each with its license file and none with
  an install script, 215,172 bytes minified and 65,972 gzipped beside a
  builder chunk of 121 KB (K-15). WS-0 had counted nine; two are not
  needed. D-79 left it unauthorized until it is asked for. The
  draft of AL-7 names no library, so adopting the unit does not answer
  this. Two forms. Authorized: WS-10 adds the packages to the web
  client. Not authorized: WS-10 is not built as planned; an editor of
  the builder's own on an editable element is not sized, and the plan
  does not recommend one.
  Recommended: authorize the seven. The prototype this answer was to
  wait for ran on 2026-12-29, and the editor drew text where the slide
  kit draws it (F-116, F-118). WS-10 waits on the answer.
  **Answered 2026-12-29: authorized.** "Authorize it (Recommended)",
  with the ten packages and their exact versions shown. What follows
  is D-92.
- **Q-17. Is the tables package of WS-13 authorized?** Raised by the
  draft of AL-9 on 2026-12-29. G-13 edits a table with
  `prosemirror-tables`: version 1.8.5, MIT, published 2025-12-24 and
  still the registry's newest on 2026-12-29, with its license file and
  without install scripts. WS-0 measured 27,449 bytes minified and
  8,310 gzipped beside the editor. It depends on five packages of
  ProseMirror, each already in the lockfile at a version its ranges
  take. The draft of AL-9 names no library, so adopting the unit does
  not answer this. Two forms. Authorized: WS-13 adds the one package to
  the web client. Not authorized: the builder needs cell selection, the
  keys between cells and the row and column commands of its own, which
  is not sized.
  Recommended: authorize it. It ran in the trial of F-126 with the
  versions the web client has. WS-13 waits on the answer.
  **Answered 2026-12-29: authorized.** "Authorize it (Recommended)",
  with the package and its exact version shown. What follows is D-101.
- **Q-18. What is done about a deck changed outside the server?** Raised
  by F-133 on 2026-12-31. Three forms.
  - The database refuses the change: one check on `report_compositions`
    (F-141). It needs a migration, which needs the maintainer's
    authorization, and no adopted text changes. No deck becomes one that
    does not open.
  - The server refuses to give such a deck out: AL-16, with or without
    AL-16b. It needs the unit's adoption and a build. The deck then does
    not open, and nothing in the product brings it back.
  - Neither. F-133 stays a recorded gap.
  Recommended: the check in the database, alone. It stops both known
  causes before an analyst meets them. The unit was drafted first, at the
  maintainer's word, and F-141 was found while drafting it.
  **Answered 2026-12-31: the database.** "Build the check", to a question
  that named it as a new migration. What follows is D-111 and WS-21.

- **Q-19. Is AL-17 adopted, and in which parts?** Raised on 2026-12-31
  (D-112). Section 7.21 holds the words. AL-17a replaces ELK with the
  slide kit's own layout in decks and in generated reports. AL-17b says
  that no line runs behind a box, that every arrow is visible and that
  names and labels stay readable. Recommended: both. AL-17a alone draws
  worse than today.
  **Answered 2026-12-31: both.** "Adopt both", to the question "Adopt
  both parts of AL-17?".
- **Q-20. Does D-112 reach what the PDF renderer needs to run?** Raised
  on 2026-12-31 (F-142). `lightningcss` (MPL-2.0) comes with Slidev's
  Vite, and about a dozen system libraries under Chromium are LGPL or
  MPL. Recommended: leave the unchanged system libraries outside the
  rule, and examine whether `lightningcss` can be left out. Neither holds
  AL-17.
  **Answered 2026-12-31 for `lightningcss`: it goes.** "Look into it", and
  then "Yes" to "Take lightningcss out of the PDF renderer, in the
  worktree?". What follows is D-116 and WS-23.
  **Answered 2027-01-01 for the system libraries: they are in.** "Include
  them", to "Leave Chromium's system libraries outside your license
  rule?". The question named a dozen libraries and the loss of Chromium,
  and not what F-152 found since. What follows is D-117 and Q-21.
- **Q-21. How far into the release package does D-117 reach?** Raised on
  2027-01-01 (F-152). Nothing is removed before it is answered.
  - The application image only, which is what this project builds. PDF
    export and generated reports get a new way to be made, and the image
    a base without the C library.
  - The whole package. The images of PostgreSQL and SeaweedFS are then
    also replaced, by ones built here without the GNU tools, or no longer
    shipped.
  Recommended: the application image only. The two others are separate
  programs, unchanged and published by others. Both start with the same
  step: a trial of a PDF made in the analyst's browser.
  Later the same day that step was not needed: the server can make the PDF
  without a browser (F-154). What is left of this question is Node's C
  library, `bubblewrap` and the two other images: replace each, or supply
  its source (F-156).
- **Q-22. Is AL-18 adopted, in which parts, and with which packages?**
  Raised on 2027-01-01 (section 7.22). Three things to answer:
  - AL-18a, no browser; AL-18b, nothing in a report is cut. Recommended:
    both.
  - The packages that stand in for the browser: `jsdom`, `fontkit`,
    `linebreak`, `bidi-js` and `svgpath`, all MIT. Recommended: yes, each
    at an exact version, when WS-24 starts.
  - The PDF writer: `pdf-lib` 1.17.1, which Q-6 kept, or
    `@cantoo/pdf-lib`, which the trial used. WS-24 tries the first one
    first, so nothing is asked now.
  **Answered 2027-01-01 for the unit: both parts.** "Yes adopt both parts
  of AL-18", to "Do you adopt both parts of AL-18, or only the browser
  part?". The packages are still to be authorized, when WS-24 starts.
- **Q-23. Do reports stop making `slides.md`, and is the output kind
  renamed?** Raised on 2027-01-01 (section 7.22). After AL-18a nothing in
  the product reads the file, and no Slidev is left to prove that it
  opens. It is useful only to someone who takes a bundle and edits the
  text in Slidev. Dropping it changes Core 01's list of output kinds, the
  API, the web client and a database check, so it needs a migration.
  Recommended: decide after WS-24. Nothing waits on it.

### 6.1 Settled by recommendation

These are details the plan settles. Each stands unless the maintainer
changes it.

- **D-1.** Ribbon controls draw an icon before the label. Icon-only is kept
  to Undo, Redo and the text marks. The maintainer confirmed this on
  2026-12-26 over two other forms, with the cost that G-2's result gives.
- **D-2.** The deck icon list is about 40 meanings chosen for attack maps,
  each drawn with a glyph of the client's icon family: server, workstation,
  laptop, user, group, mail, database, cloud, internet, firewall, router,
  key, lock, file, folder, malware, shield and the like. WS-S fixes the
  list in AL-3, and drops a meaning the family has no glyph for. Fixed on
  2026-12-26 at forty names (section 7.3, Table 9-C); a fingerprint was
  the one meaning dropped.
- **D-3.** The diagram editor's coloring is a small tokenizer written here
  for the allowed types. A third-party Mermaid grammar would have to follow
  the pinned Mermaid. The one found, `codemirror-lang-mermaid`, is MIT and
  had its last release on 2023-09-14. Design §13.2 forbids a builder-only
  color scale outside the slide, so the coloring uses the existing ink
  tokens and weight and no hues of its own (WS-S, section 7.4).
- **D-4.** Undo inside either new editor stays the editor's own while it
  has focus, as a text box's is today. The deck's undo is unchanged.
- **D-5.** The first language list is PowerShell, shell, Kusto, Splunk,
  log, JSON and SQL, the seven behind the survey's 80 KB figure. Adding one
  is a minor revision.
- **D-6.** Charts are the bar and line type and the pie type only.
- **D-7.** The text editor converts `- ` and `1. ` at a line start into a
  list, and three backticks into a code block. It converts no inline mark:
  bold and italic come from the ribbon or from Ctrl+B and Ctrl+I.
- **D-8.** The fork is imported under its own name. An alias that keeps
  the name `pdf-lib` would leave the manifest and the pin registry naming
  a package the installation does not hold. Not in use: Q-6 declined
  G-11.
- **D-9.** The further types are the quadrant chart, the Sankey diagram
  and the fishbone diagram. The Sankey is kept only if it draws without a
  gradient under the profile's link color; no SVG allowance is added for
  it. Mermaid's architecture type stays refused, since G-6 gives
  flowcharts icons and a flowchart is edited as a drawing. Its other types
  stay refused too: five of them accept only a `-beta` keyword.
- **D-10.** A table is part of a text block's tree, not a fourth block
  kind, so it sits between paragraphs and is edited in place like them.
  It has an optional header row and no merged cells, and a cell holds one
  line of the tree's runs, badges and swatches. AL-9 sets the bounds on
  rows and columns from what a slide can show, and sets how column widths
  are decided without the browser's table layout. AL-9 is drafted and
  offered beside AL-5, so the tree's shape is settled once. If Q-1 chooses
  form A, G-13 and this entry are redrafted for Markdown table text.
  Changed by the draft of AL-9: a cell holds lines (D-99).
- **D-11.** In a table, Tab and Shift+Tab move between cells, as in the
  other editors analysts use. Escape leaves the block as it does today,
  and Tab then moves on. WS-S checks this against Design §8.5 and the
  keyboard paragraph of §13.2 before AL-9 is offered.
  Checked 2026-12-29: neither names Tab in slide text. Since WS-10
  Shift+Tab goes from the text to the text tools (D-93), which a cell
  now needs for itself, so AL-9b gives that way out to Alt+F10.
- **D-12.** `diff` is pinned at 9.0.0. Versions 10.0.0 and 10.0.1 were
  published three days before this entry; WS-14 moves to version 10 only
  after reading what it changed.
- **D-13.** A marked difference is never color alone. Removed text is
  struck through and added text underlined, each with an accessible name,
  as Design §13.2 already requires a cue other than color of the
  changed-record marker.
- **D-14.** A notice tool is used only if it runs offline from pinned
  inputs, writes the same bytes in two builds, and names every package
  the build holds, checked against the release license report. Otherwise
  a script does that half: over the bundle's module list for the browser,
  and over the modules `go version -m` lists for a binary, with the
  license files of the module cache. Outcome of WS-0: `go-licenses` meets
  the rule once pinned. The plugin meets it for the application bundle
  only, so one script serves both browser outputs, and the plugin with
  its eight dependencies is not added for one of them. Corrected by
  WS-4: `go-licenses` names no Go standard library, so it does not meet
  the rule (F-35), and D-23 settles the Go half.
- **D-15.** A chart's series and slices take six colors in a fixed order:
  the deck's blue and red, then `#a45b9f`, `#0f825e`, `#8f0272` and
  `#5e69e8`. The set was chosen with a palette validator for separation
  under color vision deficiency and for 4.5:1 on the slide, so that a
  white percentage reads on any slice. Chart text and axes are the
  slide's own colors. G-5's result gives the figures.
- **D-16.** A chart that Mermaid cannot place is not drawn and is a layout
  failure (`diagram_layout_failed`): a statement with fewer values than
  the axis lists categories, and a bar whose value lies before the start
  of its value axis. The kit refuses it before Mermaid draws, so the
  builder and an export answer alike and the browser is handed nothing it
  cannot draw.
- **D-17.** The pie chart keeps Mermaid's parser, and the Mermaid patch
  removes the one notification type whose method name the telemetry
  conformance check refuses. The maintainer chose this on 2026-12-26 over
  holding the pie chart back and over narrowing the telemetry rule. A
  Mermaid upgrade carries the hunk to the new parser chunk (K-21).
- **D-18.** A Sankey is sized by its columns and colored by its names.
  The fullest column gets 40 px a node and each column 120 px of width,
  and no Sankey is smaller than Mermaid's 600 by 400. Nodes take the
  series colors of D-15 in the order the text first names them, and a
  link takes the color of the node it leaves, which meets D-9's
  condition. A name stands on a halo of the slide's paper with the node's
  total after it in brackets.
- **D-19.** A Sankey that Mermaid cannot lay out or color is not drawn and
  is a layout failure, on D-16's reasoning: a value that is no number, is
  below zero or lies outside 1e-290 to 1e290; no value above zero; links
  that run in a circle; and a node named `__proto__`. The kit refuses it
  before Mermaid draws.
- **D-20.** A quadrant chart's four fields are the neutral fill behind
  grey lines, its points the first series color, and its words slide text
  at a chart's sizes: 20 px for the title, 17 px for axis and field
  names, 15 px for a point's name. A point's own color is the analyst's.
  A fishbone takes the deck's base colors and 16 px text (F-28).
- **D-21.** The reporting runtime keeps each license text beside its
  component and adds no combined text. A package's text stays in the
  package's directory, the Node release's beside its executable, and a
  system package's where the distribution keeps it. A license published
  as Markdown is installed under its plain name, unless the package
  already holds that name. A component published without a text is
  named in the installation's `NOTICE` with what its metadata declares,
  and no text is written on its behalf (F-31, F-32).
- **D-22.** The web client's notices are written by the build that
  bundles it, in `apps/web/vite.config.ts`, and no package is added.
  One rule serves every package: each package the bundler names is
  listed with the packages it depends on, as installed. That covers
  Mermaid's merged dependencies (F-17) without naming Mermaid, and it
  lists some packages whose code is not in the client (F-37). The text
  is served with the other assets, as the font notices are.
- **D-23.** The Go half uses a small first-party tool on the standard
  library alone, not `go-licenses`. It reads each binary's own build
  information, takes each module's license files from the module cache,
  and adds the Go distribution's `LICENSE` and `PATENTS`. Nothing is
  pinned or fetched for it. It is built only if AL-11 is adopted (Q-7).
  **As built, 2026-12-27.** The tool is a module of the image producer,
  written in JavaScript like the producer, on Node's own modules alone.
  It asks the pinned Go command for each binary's build information
  (`go version -m -json`) and for the distribution's directory
  (`go env -json GOROOT`), as the cryptographic receipt's tool asks for
  the latter; neither command reads the network. A separate Go program
  would have needed a build operation and a key of its own to read the
  same things.
- **D-24.** A file is a module's license text when it is a regular file
  at the module's root named `LICENSE`, `LICENCE`, `COPYING`, `NOTICE`
  or `PATENTS`, in any letter case, alone or followed by `.`, `-` or
  `_` and more. A Go source file is left out, and so is a symbolic
  link. The staged path keeps the module's path and version, so two
  versions of one module cannot collide.
- **D-25.** A pinned system package is used when a file of it is
  installed for the runtime, or when its copyright file is installed
  for a package whose documentation directory links to it. A package's
  own copyright file alone does not make it used. That keeps
  TH-HARNESS-REQ-886's error for "a pinned package from which nothing
  is copied" and lets `gcc-16-base` be pinned for the three texts.

- **D-26.** The forty glyphs are authored slide kit source,
  `packages/slide-kit/src/deck-icon-glyphs.ts`: copied from Lucide
  1.18.0, each entry named with the glyph it is, and the family's
  license text in the file's comments. They are not generated (F-42).
  A deck's picture then does not move when the web client's own icon
  family moves to another release. This departs from G-6's remediation,
  which said to generate the pack.
- **D-27.** A box's label stays in its brackets, as for any box. A
  form's `label` is written only where Mermaid would otherwise drop the
  label: when it equals the box's ID. `No icon` moves a label that a
  form gave into brackets. A shape set on an icon box removes the icon,
  since an icon box has no outline.
- **D-28.** The reporting runtime's `NOTICE` names the glyph file as the
  place of the family's license text, and the renderer row reads the
  installed file for the license's lines. The web client's notices
  already hold the family's text, since the client bundles
  `lucide-react`.
- **D-29.** Shape lists the icons after the shapes, in Table 9-C's
  order, each by its glyph and a name that ends in "icon" (`Server
  icon`, `Service account icon`), and `No icon` last, which a box
  without an icon cannot use. The builder's sentence for the `icon`
  construct becomes "A box uses an icon outside the deck icon list, or
  a participant uses an icon."
- **D-30.** The field is built on four CodeMirror packages at exact
  versions: the state, the view, the commands and the autocomplete. The
  marks and the words set apart are the builder's own code on the
  view's parts, so the lint package and the language package are not
  direct dependencies. One folder, `editor/diagramText/`, may import
  them. The words it offers and the words it sets apart are plain
  modules with no editor library, tested without a browser.
- **D-31.** The field and the library are a chunk of their own whose
  load starts with the builder's and beside it. K-15 recommended a load
  on first need. That would put a request between a click on a diagram
  and its text, and the application has no answer for a chunk that
  fails to load (F-48). Started with the builder, the request goes out
  while the builder's own chunk is read, the builder does not wait for
  it, and its own chunk is no larger for the library. WS-9 and WS-10
  decide for their own libraries.
- **D-32.** Keys. The field binds the library's history and standard
  keys and its list keys, and nothing to Tab. Escape is the list's
  while the list is open and the drawer's otherwise. The list opens
  while a word that begins an entry is typed and on Ctrl+Space, not
  while text is deleted, and no entry is chosen when it opens. An entry
  replaces the whole word at the caret. The list keeps 8 px inside the
  window. Its name is "Suggestions".
- **D-33.** A refused statement's line comes from the slide kit's text
  check and is named in the message. A fault is given a line only when
  the text check finds the construct the drawer named, so a line is
  never guessed.
- **D-34.** The field shows each character as typed: the font's joined
  signs are off in it, as the application already has them for code
  text (F-44).
- **D-35.** The frame keeps the least height, 160 px, and the text
  keeps its own, so the library still sees its size change (F-45). A
  press in the frame's blank part puts the caret at the text's end, and
  a press on a number or marker at that line's start (F-46). No rule
  stands between the numbers and the text, since it would end at the
  last line of a short text.
- **D-36.** The field is named by the words above it through
  `aria-labelledby`, since a label names a native control only. The
  library's blur on removal is not reported as the analyst leaving
  (F-47). The words that begin a diagram are listed once, in the slide
  kit beside the type list, and the drawing test holds them to the
  pinned Mermaid.
- **D-37.** A word is what white space parts, so a host name, an
  address or a path is one word and is marked whole (F-50). Mermaid
  text is compared by line, with its indentation, since a fishbone
  nests by it; a blank line is no line. White space is never marked
  alone, and marked units that follow one another are one run.
- **D-38.** The comparison is bounded, so no text an analyst can store
  holds the tab (F-49). It drops what both texts start and end with,
  marks every unit the other text holds nowhere, and compares the rest
  in order within 1,000 edits. Past that it marks the whole stretch
  between on both sides, which is true of it and is said in the analyst
  guide. At 1,000 the worst measured case is under 50 ms; at 2,000 it
  was about 150 ms with the library alone.
- **D-39.** `Compare` is the menu's first item: the menu opens on its
  first item, and looking changes nothing. The comparison sits above
  the block's own controls, since it is why the drawer was opened, and
  it carries `Update` and `Keep mine` so the choice is made where the
  difference is read. The menu keeps both actions for an analyst who
  does not need to look. After a choice in the drawer the drawer's
  heading takes focus, because the control that made it is gone.
- **D-40.** The conflict list is one list under both drawings, not a
  mark on each drawing: the drawings are the slide as it prints, and
  AL-10 keeps builder marks out of slide content. Layout (rows,
  columns, sizes and a block's place) is not listed; the two drawings
  show it, and a list that holds nothing else says so. A block counts
  as differing when any stored value of it differs, a source entry
  among them.
- **D-41.** D-13 in the built form: a mark is a 2 px underline or strike
  in the text's own ink, never a color, and a marked run is a group
  with an accessible name, since the roles for inserted and deleted
  text take none (F-52).
- **D-42.** The kit makes its faces with the FontFace interface in every
  host. A face made from bytes has no CSS form, and one path now serves
  the three sources (F-61). Declaring and loading are one step, and a
  face that fails to load fails the slide with `deck_fonts_missing`, as
  before.
- **D-43.** The frame keeps its fonts in its own document, so Core 04
  REQ-04-046e stands as adopted: the frame receives a diagram's text and
  nothing else. Each file is compressed with gzip and written as hex
  digits (F-66). `font-src data:` leaves the frame's policy, since bytes
  handed to a face are no font request. Q-12 asks whether the builder
  page should send the fonts by message instead.
- **D-44.** The rule of Q-10 is written by the Unicode property, not as
  a list of the sixteen selectors emoji pickers use. The property holds
  240 more for Han variants and four Mongolian ones; no deck font holds
  a variant form of any character, so none of them changes what the
  deck's fonts draw (F-60, AL-12).
- **D-45.** Noto Sans Math is not used for the Arabic block (F-61). A
  crossed box says the deck has no shape for the letter; one unjoined
  letter from a mathematics font would look like a drawing fault.
- **D-46.** A vendored family's license text is installed at
  `runtime/font-licenses/<family>/` and the runtime's notice names that
  folder. Adobe NotDef's text is stored under the name `LICENSE`, as its
  repository names it. The runtime build writes each face from the bytes
  it checked against the manifest, so what is installed is what the
  manifest names (AL-1b).
- **D-47.** The build's configuration holds its own list of the frame's
  nine files (F-63). A file missing from it stops every diagram, and the
  browser row fails on one the frame never asks for.
- **D-48.** The golden G-3 asks for is one capture of the symbols slide
  on the canvas, `report-builder-symbols`. The visual suite compares
  builder captures and has no form for a PDF page; the browser row ties
  the PDF page to the slide within 1 px and reads its fonts by name,
  which is the check G-3's trap asks for.
- **D-49.** WS-15: the page reads each deck font file once, in
  `apps/web/src/services/deckFontFiles.ts`, because the web client's
  requests live in `services`. A reader keeps each file's bytes, or its
  failure, for its life. The kit no longer takes a source by address: a
  host gives it installed names (the renderer) or bytes (the builder
  page and the frame), and it asks a host for files only once it knows
  the page has font faces to declare, so a page without them reads
  nothing.
- **D-50.** WS-15: the fonts reach a frame in one message, sent once
  after the frame's ready message and before any diagram. The bytes are
  copied to the frame, not handed over, because the page's own faces and
  a replacement frame use them again. The frame sends no
  acknowledgement, so its answer does not grow (G-3's trap); a diagram
  asked for early waits in the frame for its faces. Both sides take the
  frame's files from the kit's list for the sans family, which closes
  K-44.
- **D-51.** WS-15: a page that cannot read a file asks its frame for
  nothing. The frame counts as not loaded, its diagrams are refused as
  for a frame that never became ready, no new frame is opened, and the
  slide reports `deck_fonts_missing` as before (D-42). A frame whose
  faces do not load refuses each diagram, as before WS-15.
- **D-52.** WS-15: the page's faces are made from the bytes, not from
  blob addresses. Faces by blob address would share one decoding of a
  file, and would need `blob:` in the application's `font-src`. The
  measured cost of bytes is 30 to 50 ms at the builder's opening and no
  added memory (F-70).
- **D-53.** WS-8: a text block's `content` is an array of four kinds of
  node, a paragraph, a code block, a list and a strip. A paragraph
  holds lines of inline items; an inline item is a run of one kind
  (`plain`, `bold`, `italic`, `code`) or a badge or a swatch. Nothing
  nests further. A list item holds its `marker`, so a numbered list
  keeps the numbers the analyst wrote, and a bulleted item's marker is
  exactly empty. A badge that is an item's first inline item hangs in
  the margin, as before. The shape holds what the Markdown subset drew
  and no more: the six test decks draw as before.
- **D-54.** WS-8: no conversion code, no migration and no reader of the
  v2 form, at the maintainer's word (Q-2). The document identifier is
  `cartulary.report_composition.v3`; the two route schema identifiers
  are unchanged. The slide kit and the server refuse a v2 document as
  any other unknown identifier.
- **D-55.** WS-8: two bounds on a text block. 5,000 scalar values over
  every `text` and `marker`, the old bound on the Markdown string. And
  2,000 parts, counting each node, line, list item, strip segment and
  inline item, so that a block of many empty or one-letter parts stays
  small to draw. Both fail with `composition_limit_exceeded` on the
  block's `text.content`, characters first. A broken rule of the tree
  fails with `composition_schema_invalid` on the member at fault.
- **D-56.** WS-8: the typed forms stay as the text field's way in, in
  the builder alone (`reportBuilder/model/slideText.ts`), until G-10
  replaces the field. The slide kit holds no parser: it draws stored
  content, and its parser's tests moved to the builder with the
  parser. Text that was not typed in that field, a record copy, an
  event map's key and a starter slide, is built as content directly.
- **D-57.** WS-8: typing that reads to the same content stores no
  change, so a line break typed at the end of a block, or a mark
  retyped, adds no undo step and no save.
- **D-58.** WS-8: Compare and the conflict view mark words in a text
  block's characters as the slide shows them. Two versions that differ
  only in how the same characters are set have no words to mark.
- **D-59.** WS-8: the shared test decks moved with the form. The
  fixture corpus is revision 4 under `fixtures/report-builder/v4`
  (manifest SHA-256 `d18ceb91cd93b1867f0b556fd11528ddcdd916729e4d59672c16ed341c75319d`),
  and each deck file is named `.v3.json` for its document. The corpus
  manifest schema's pattern for a shared deck's file name now admits
  any document version, which loosens it and needs no new schema
  identifier. The other thread's tracker
  `report-builder-e2e-fixtures-tracker.md` names revision 3 and its
  digest as its own record of that day, and is left as written.
- **D-60.** WS-8: the open OpenAPI release change set `2.0.0` takes the
  contract change: two entries replaced, for the document and the text
  body, and ten added, for the node and inline schemas. Their
  rationales name plan unit AL-5. Contract major `3` stays (F-73).
- **D-61.** WS-8: the browser tests build and compare stored content
  with small builders of their own (`e2e/support/reportBuilder/decks.ts`)
  and import nothing from the application, so a fault in the
  builder's reader cannot hide in a test's expectation.
- **D-62.** Q-13, for the draft of AL-14: one rule for every static
  file of the web build, with no test of a file's name. The validator
  is the file's `sha256` from the client asset-set manifest, which the
  server has already checked against the bytes, and the direction is
  to check before each reuse. A file whose name carries a digest is
  checked too; marking such a file as never changing would need the
  build to say which files those are, and nothing says so today
  (K-54). The root document is no row of the manifest and gets no
  validator (F-77). The draft offers one caching header for it as a
  part of its own, AL-14b (section 7.15), because an upgrade reaches a
  browser only through a current root document.
- **D-63.** WS-16: a static file is a row of the manifest, and the
  server holds nothing else it could answer under `/assets/`. The
  loaded build no longer offers a file system. It offers
  `StaticFile(logicalPath)`, which gives the row's path, length and
  digest with a way to open the bytes that `Load` compared with the
  row. One function answers a static file: it sets the entity tag from
  the row and the direction, and passes no date, so Go's `ServeContent`
  answers a matching `If-None-Match` with `304` and never reads
  `If-Modified-Since`. No guard strips a date or a listing; the handler
  has neither. The frame's two headers are set in the same handler, so
  they stand on `200` and on `304`. A small reader lets `ServeContent`
  seek in an archived file by opening it again, which is what closed
  F-79.
- **D-64.** WS-16: the test of AC-703 is
  `TestRegisterAssets_AnswersStaticFilesByManifestDigest`, in a row of
  its own,
  `platform.httpruntime.unit.static_files_are_answered_by_manifest_digest_and_2be63bab68`
  (the id from `make author-test-row-id`). Its fixture gives each file
  a digest that is not the hash of its bytes, so a server that computed
  a validator of its own fails. The root document's direction and the
  loaded build's entity tag are asserted in the registered
  `TestNewHandler_ServesEmbeddedRootAndAssets`, which goes through the
  product's handler and loader. The loader's test is renamed
  `TestStaticFileUsesArchiveWhenPresent` in its row.
- **D-65.** K-54, the opening time. The maintainer's answer of
  2026-12-28: "Examine HTTP/2". Recommended because it is the largest
  gain for the smallest change: all checks share one connection, so a
  return visit comes within one round trip of what it took before
  WS-16, and a first visit, which WS-16 did not change, gets about 45
  percent faster on a slow link (F-85). REQ-01-722 stays as adopted.
  It is a change to the server's listener for every route, the API
  included, so it is its own workstream, WS-17, outside the builder,
  and it is not built before a unit says what the server offers and
  how long it keeps a stalled HTTP/2 connection (AL-15, K-59). Not
  chosen: never-changing files, alone or with HTTP/2 (F-87, section
  11), and leaving the cost as it is.
- **D-66.** K-54, the fonts. The maintainer's answer of 2026-12-28:
  "Leave the fonts". Text in the two roles of F-88 shows in a fallback
  face for one round trip at each load on a slow link, and for a frame
  or two on a local network. Accepted. A preload of the two regular
  weights would add 155 KB to every first visit, also on screens that
  show neither face.
- **D-67.** AL-15's form (section 7.16). One requirement in Core 04
  §12.3.5, beside the paragraph that puts application listeners under
  the TLS policy, and one criterion in §9.1A. It holds the offer, the
  WebSocket's protocol and one idle limit of 120 seconds for HTTP/2,
  which closes every stalled case that K-59 names (F-89). The limits
  of HTTP/1.1 are a second part, AL-15b: the setting that limits
  HTTP/2 also ends an idle HTTP/1.1 connection, which the product
  keeps without limit today, and the five-second header limit stands
  in no adopted sentence. The value is fixed in the requirement, not a
  key of the deployment configuration, and the server tracks no
  connection itself; the section's notes give the reasons and what is
  left to Go's defaults.
- **D-68.** The repair of F-90 writes the fixture's deck with the
  module's document types (`reportcomposition.Deck` down to
  `Paragraph` and `Run`) in place of a `map[string]any`. The text
  block is one paragraph of one plain run with the same characters,
  and every other member keeps its value. A map with the member
  renamed would have passed the row as well and failed the same way
  at the next change of form: by request, in a row no check run
  holds. With the types, a member that is renamed or removed stops the
  fixture's build, which `lint_go_vet` in every check-affected run of
  such a change reports. A member whose JSON name alone changes is
  written under its new name without an edit here. The package
  already imported `reportcomposition` for the schema identifier, so
  no import boundary moves. Commit `af5eb6585`, one file, built on the
  branch `rb-authoring-k61-recovery-fixture` and on `main` by
  fast-forward the same day.
- **D-69.** AL-15 is adopted in both parts, in a corrected form. The
  maintainer's instruction of 2026-12-28 ("WS-S: adopt AL-15a (HTTP/2
  offer), with or without AL-15b (HTTP/1.1 limits)") adopts AL-15a.
  Asked whether AL-15b is adopted with it, and shown the three
  passages that F-91 and F-92 changed, the maintainer answered "Both
  parts, corrected (Recommended)". The limit stays 120 seconds: the
  question named it as the draft's choice, and no other value was
  given. The text is Core 04 REQ-04-177 in §12.3.5 and AC-704 at the
  end of §9.1A, and its record is in Appendix J. WS-17 builds it and
  waits on no unit.
- **D-70.** WS-17's design. The listener sets the offer on a copy of
  the admitted TLS identity and tells Go's server to serve both
  protocols. The TLS policy stays as it is: eleven other files call
  its server side, test servers among them, and which application
  protocols a listener speaks is the listener's matter. The two
  limits are constants beside the offer, 5 and 120 seconds, the
  requirement's own values, with no option:
  `Options.ReadHeaderTimeout` and its exported default are removed,
  and no caller outside the package set them. Section 7.16's note 9
  expected the reverse, the names in the TLS policy and a limit that
  tests shorten through an option. An option that only tests set is
  a second value the product could run with, and the test clock makes
  it unnecessary (F-93). `Serve` opens the socket and hands it to one
  function that applies the identity and serves; the idle cases call
  that function with an in-memory listener. The new row is placed
  `fast`, so `make check` runs it; the package's older `Serve` row
  runs in `ci` only.
- **D-71.** The threat model's entry B01-D2 is repaired in WS-17
  (F-96). Its control names both limits and REQ-04-177 and says what
  stays open, "No request body time limit and no connection cap"; its
  hook names the new row and the idle test; its status moves from
  `gap` to `partial`, and its severity stays `low`. `partial` is the
  model's word for an entry with a verified control and a stated
  rest, as its entry B01-S5 uses it. The model's review date is not
  touched, and no entry is added for HTTP/2 itself: which threats the
  model names is the maintainer's review, not a projection of this
  change (K-64).
- **D-72.** The WebSocket transport's answer over HTTP/2 (Q-14,
  answered 2026-12-28). `ws.Accept` answers a request whose protocol
  is not HTTP/1.x with `400` and a plain text line, before the
  library, and sets no `Connection` and no `Upgrade` field. It is the
  status the library gives a faulty handshake, the one Go's HTTP/2
  server gives a request that carries an `Upgrade` field, and the
  telemetry counts it as `rejected`. The check sits in the wrapper,
  not in the collaboration route: the wrapper is the transport that
  REQ-01-708 names, and every caller of it is covered. The route's
  admission order and its error envelope do not change, so no unit
  and no contract file changes. The test goes into the wrapper's
  registered test, because a new test title needs a catalog row of
  its own and one case does not warrant one. Built as WS-18 on
  WS-17's branch, so that the merge brings both to `main` together.
- **D-73.** WS-18's design. The check is the first statement of
  `ws.Accept`, before the origin configuration is parsed: it needs
  nothing but the request. It refuses a request whose major version
  is not 1, so HTTP/1.0 stays with the library. `Accept` returns an
  unexported error for it; no caller tells the errors of a failed
  accept apart. The body is one fixed line and repeats nothing of the
  request. The test sends a real request over HTTP/2 to an `httptest`
  server and reads the status, the protocol and the body from the
  response, and the two forbidden fields from the header `Accept`
  wrote (F-98). No row is added and the row's placement is not
  changed (K-65). The threat model's citation in entry B01-T2 is
  moved to `ws.go:72-78`, a projection of this change, as D-71 was;
  its review date is not touched.
- **D-74.** K-63 answered, 2026-12-28. Asked what should run on
  `main`'s tip, the maintainer chose the three release smoke rows
  alone, once, with no change to the tree. Offered and not chosen:
  naming HTTP/1.1 on the smoke's two WebSocket probes first; the whole
  release check; no run. It ran the same day and failed before the
  listener was reached (F-99). It was not rerun: the cause is known,
  and a rerun on the same tree meets it again. The repair is a step
  of its own at the maintainer's word (K-66); the three rows on the
  repaired tree then answer K-63.
- **D-75.** K-66's repair, at the maintainer's word ("K-66: repair
  the package tool's deck fixture path on its own branch, proved by
  the three smoke rows"). Three lines in two files.
  `tools/release-evidence/package-platform.mjs` copies
  `contracts/report-composition/fixtures/full-map.v3.json` and stages
  it as `deck.v3.json`; `tools/renderprobe/main.go` reads
  `/probe-fixtures/deck.v3.json`. The staged name changes with the
  source because it has carried the deck document's schema version,
  which is `cartulary.report_composition.v3` since WS-8, as the
  Reporting vector beside it is staged under its source's name; a
  `v2` name over a `v3` document would mislead the next reader. The
  path stays written out and is not found by a pattern, so that a
  search for the fixture's name finds its reader (section 9). No
  adopted sentence names the probe's deck. Nothing in the harness
  catalog is changed and no guard is added: what would let a run
  before release meet such a miss is K-67, the maintainer's call.
- **D-76.** K-67 is answered by the maintainer on 2026-12-28: "Test
  it in the ci row (Recommended)". To build, as WS-19, on its own
  branch:
  - the copy of the two fixtures becomes one exported function of the
    tool, which `prepare` calls, with a reads directive that names
    both files;
  - the staged names are written once, in the tool, which passes the
    two paths to the render probe as arguments; the probe reads the
    paths it is given;
  - the tool's own test stages into a scratch folder and checks both
    files, and its existing case checks the arguments.

  Proof: the readiness row; a planted stale path, which the row must
  fail on; the three smoke rows once, since `prepare` and the probe
  change. No catalog file and no specification unit: no adopted
  sentence names the probe's files or its arguments, and the reads
  directive is the adopted way for code to say what it reads.
  Why the test and not a directive alone: F-101.
  Not chosen: sizing a row in `make check` first; leaving it.
  `make check` therefore stays without a run of the copy.
  Corrected by D-77: the staged paths are not passed as arguments.
- **D-77.** WS-19 is built on 2026-12-28 as D-76 has it, but for one
  part. The staged paths are not passed to the render probe as
  arguments: the probe refuses every argument by design (F-102), and
  a probe that opens the paths it is handed is a wider interface than
  one that reads two fixed files. Each staged file has a fixed name
  that says what the file is for and carries no version,
  `reporting-vector.json` and `contract-deck.json`. A fixture's next
  version then changes one line, in the tool's table, and the new
  case runs that line. The names stay written on both sides, as the
  mount point is. Passing arguments stays open to the maintainer: it
  would write the names once, and would overturn the probe's rule.
- **D-78.** K-65 is answered by the maintainer on 2026-12-28: "Move
  it into check (Recommended)". To build, as WS-20, on its own branch
  once WS-19 is committed: the row's `aggregate_placement` becomes
  `fast` in `tools/test_families/platform.ws.json`, and `make
  generate` writes the render index. Proof: the three source checks
  of REQ-066's table and of the generated file, the owner's slice,
  and a `check` selection that holds the row. The answer was given
  on the plan's reading of TH-HARNESS-REQ-066, which the question did
  not quote; F-103 has the sentence and both readings, and the
  maintainer is told of it with this record. Not chosen: leaving the
  row in `ci`.
- **D-79.** Q-4 is answered by the maintainer on 2026-12-28: "Code,
  editor, tables (Recommended)". The order is WS-9, WS-10, WS-13.
  The deck document therefore gains twice, a code block's language
  with AL-6 and the table with AL-9. Next in that order: the draft of
  AL-6. Shiki, ProseMirror and its tables package stay unauthorized
  until each is asked for. Not chosen: the editor first; AL-6 and
  AL-9 drafted together so that the document changes once.

- **D-80.** The draft of AL-6 (section 7.17), 2026-12-28, makes these
  choices. Each is the maintainer's to change at adoption.
  - The stored names are `powershell`, `shell`, `kql`, `spl`, `log`,
    `json` and `sql`. F-106 forces `spl`. `kql` is the draft's own, so
    that the three query languages are named alike.
  - `language` is a required, nullable member of the code block in the
    v3 document, under a pre-release cutover, as Composition 2.3.0
    added its members. Not drafted: a new document identifier.
  - The unit says what coloring does and bounds its work by the
    text's length. It names no tokenizer, so it holds under either
    answer to Q-15. Only AL-6c depends on that answer.
  - The text field reads the seven names only, in lowercase.
  - A token color's contrast is Design's to state, as part AL-6b
    (F-108).

- **D-81.** Q-15 is answered by the maintainer on 2026-12-29: "Own
  readers (Recommended)". What follows:
  - Shiki is not added, and its authorization is not asked for. No
    grammar is patched. K-33 closes.
  - AL-6c is not offered. AL-6a and AL-6b stand as drafted and wait
    for adoption.
  - WS-9 builds the readers in the slide kit, with a fixture and a
    golden for each language (G-9) and the cases of `RC-FIX-130`. It
    keeps the rule of F-109: every step consumes at least one
    character, and no pattern scans without bound and then fails.
  - What a reader does not read (F-109 lists what the prototype left)
    is drawn as plain text or as one string, never marked. The
    analyst guide says so when WS-9 is built.
  - A further language is a reader to write, and a minor revision of
    Composition (D-5).
  Not chosen: Shiki under a line bound; leaving code uncolored.

- **D-82.** AL-6 is adopted by the maintainer on 2026-12-29, in parts
  AL-6a and AL-6b, on "Yes continue the plan" to the steps that named
  it and the answer "Both parts, corrected (Recommended)". Report
  Composition is 2.12.0 and Design is 0.25.1. Two sentences of AL-6a
  are the corrected ones of F-110. AL-6c is not adopted (D-81). The
  version class stands as drafted: a minor under a pre-release
  cutover, so a v3 document whose code block lacks `language` is
  refused and nothing converts one. WS-9 builds it.
- **D-83.** WS-9: a token is one of six kinds, `comment`, `string`,
  `constant`, `keyword`, `variable` and `command`, and each kind has
  one ink on the code background `#f0f4f8`: `#606773` (5.16:1),
  `#166534` (6.45:1), `#8a4b08` (6.15:1), the deck's blue `#1d4f91`
  (7.37:1), `#6d28d9` (6.43:1) and `#0e6070` (6.49:1). Text of no
  kind keeps the slide text color (16.03:1). A token differs from
  plain text in its color and in nothing else: no weight, no slant
  and no fill. So no character can move (REQ-RC-100a), and the
  drawing row still proves it by the box of every character. No ink
  is the deck's red, which marks emphasis elsewhere on a slide.
- **D-84.** WS-9: what a reader takes as which kind is the slide
  kit's to decide (REQ-RC-100a). The samples in
  `packages/slide-kit/test-support/code-samples.ts` are its record,
  written by hand and not taken from the reader's output. In short:
  a number, a time, an address, a flag such as `-h` and a literal
  such as `true` are constants. A word the language reserves, an
  operator written as a word and a log level are keywords. A `$name`,
  a JSON key and, in SPL and in log lines, the name before `=` are
  variables. The name of a program, a cmdlet or a function that is
  called is a command.
- **D-85.** WS-9: one reader serves the seven languages, driven by a
  table for each, and passes over the text once. Two rules keep its
  work in proportion to the text: a step that reads ahead takes what
  it read, and a step that takes nothing reads a bounded number of
  characters. The proportion tests time sixteen readings of a text at
  the text bound against one reading of that text sixteen times over,
  so that a busy host slows both sides alike. They ask that the one
  reading take less than four times the sixteen, which is
  `RC-FIX-130`'s sixty-four (F-110). The drawing row asks the same of
  drawing a block. The reader's test of one character repeated is in
  a row placed `standard`. Its test of a pair repeated takes 27 s
  alone and has a row of its own placed `full`.
- **D-86.** WS-9: in the builder's text field a line of three
  backticks opens a code block only when nothing follows the
  backticks, or one of the seven names in lower case with nothing
  after it (REQ-RC-109). With anything else there the lines stay a
  paragraph, backticks included. A block in a language outside the
  list cannot be stored, and a block with `null` would have to drop
  the typed word or move it into the code. Before WS-9 every word
  after the backticks had this effect. The analyst guide says so; its
  first wording, that such a block is drawn in one color, was wrong
  and was corrected before any commit.
- **D-87.** WS-9: the shared deck `text-only.v3.json` holds the one
  code block of any fixture and gains `"language": null`. So the
  fixture corpus is revision 5 under `fixtures/report-builder/v5`
  (manifest SHA-256
  `b10e8db378651df100052b4e9823e172f765e5bbd0f16f462966f370d945f3b2`),
  and D-59 names revision 4 as that day's record. The open OpenAPI
  release change set `2.0.0` takes the contract change: the entry for
  the code block is replaced, and one is added for the list of
  languages. Both are additive.
- **D-88.** WS-9: two new captures, `report-builder-code-commands`
  and `report-builder-code-records`, in one visual row placed
  `explicit_only`, with the two metadata rules of the symbols
  capture. They are new files, and no golden was replaced (section
  12).

- **D-89.** The draft of AL-7 (section 7.18), 2026-12-29, makes these
  choices. Each is the maintainer's to change at adoption.
  - No typed form is kept, and `- ` starts no list (G-10's criterion).
    Not chosen: a list from `- ` or from a number typed at a line
    start.
  - Forms come from commands, one for each form of Tables 7-F1 to
    7-F1h. A command keeps every character of the `text` it works on
    other than a line end, and joins no two lines, items or segments.
    The draft promises nothing more of line ends (F-113).
  - Editing leaves what the analyst did not change, and a block that
    is opened and left changes nothing.
  - Paste: characters from outside, forms from the builder's own copy.
    Not chosen: reading formatting that was made elsewhere.
  - The builder numbers a list when its items change and at no other
    time, and a list keeps its start. A start has at most 14 digits,
    the most that cannot number a list out of a `marker` (F-112).
    AL-7c, the analyst's own start, is a part of its own.
  - Design: nine text tools by name, their `selected` state under
    §12.1's toggle rule, a Language menu and the Color menu, focus
    that returns to the text, and one change for Undo each. The
    sentence on 1 CSS px is G-10's criterion, written as a
    requirement; D-90 redrafted it after the prototype.
  - Not drafted: a chord, what Tab and Ctrl/Cmd+Z do in the text, a
    row of §8.5, and a criterion row of Design.
  - The Core 04 clause goes with AL-7a and has no choice of its own.
  - The plan's unit table had AL-7 as Design §13.2 alone. The draft
    also changes Composition, where the typed forms are adopted, and
    Core 04, which restates them.
- **D-90.** AL-7b's sentence on 1 CSS px is redrafted, 2026-12-29,
  since the first form failed for "leaving the edit" with the caret in
  an empty paragraph (F-116). Starting the edit still moves nothing.
  Leaving it moves nothing while the content holds all that the editor
  shows, and the paragraph now names what it does not hold and says
  that the editor shows it only while the caret stands in it. Not
  chosen: a document that stores an empty paragraph, which changes
  Table 7-F1a and what a slide prints.
- **D-91.** F-117 is repaired in the slide kit as the first part of
  WS-10, with its own test and the goldens run against it. It needs no
  unit. The maintainer can have it sooner, as a change of its own.
- **D-92.** By the answer to Q-16, 2026-12-29: WS-10 adds to the web
  client, with exact versions, the seven packages of F-115, and the
  lockfile gains `orderedmap` and `rope-sequence` with them. The
  authorization names versions. A newer one found when WS-10 starts is
  put to the maintainer, not taken. `prosemirror-schema-list` and
  `prosemirror-inputrules` are not authorized, and `prosemirror-tables`
  stays a question of its own (section 8.3, step 7).
- **D-93.** Keys in slide text, 2026-12-29. AL-7 sets none (D-89), the
  maintainer was asked and named none, so WS-10 follows the keys the
  builder has. Enter starts a paragraph, an item, a segment or a line
  of code; Shift+Enter a line of the same paragraph; Ctrl/Cmd+Enter
  goes on below a code block. Tab inserts nothing and leaves the text,
  as in the diagram text field. Shift+Tab goes to the text tools and
  keeps the edit. Escape ends the edit, or returns from the tools to
  the text. Ctrl/Cmd+Z, Shift+Z and Y are the text's own undo while it
  is edited; after the edit they are the deck's. Ctrl/Cmd+B and I are
  bold and italic. No other form has a chord.
- **D-98.** Home, End, Up and Down beside a badge or a swatch,
  2026-12-29 (F-123). End goes behind a badge that ends the line, so
  what is typed next is plain text. Home goes to the first place in a
  badge that starts the row, as Ctrl+Home does. In a list item whose
  badge stands in the margin, Home goes to the text behind the badge
  first and into the badge when pressed again: the badge stands where a
  marker would. Cmd+Left and Cmd+Right act as Home and End. Not tried on
  a Mac.
- **D-94.** The ribbon while text is edited holds the nine text tools,
  the menus of the caret's place, the block's Step and Dim, the changed
  records' menu where there is one, and `Done`, which ends the edit as
  in the drawing editor. The Block, Column and Row menus and the
  insert tools come back when the edit ends; Escape leaves the block
  selected. Numbered list has an icon of its own, because Step has the
  one it first shared.
- **D-95.** The ribbon keeps the room it had when the edit started. A
  second row of tools, which the caret can bring and take away, lies
  over the top 28 px of the region below in a window 1440 px wide. At
  1440 by 900 that is the slide's top margin, and its title stays
  clear; at 1920 by 1080 one row holds the tools. The other choice was
  a slide that moves when an edit starts, which section 13.2 of Design
  forbids.
- **D-96.** Six of the seven authorized packages are used.
  `prosemirror-commands` is not needed: its commands do not know the
  forms of a slide, and the builder has its own. The lockfile gains
  `orderedmap` and `rope-sequence` with the six.
- **D-97.** The editor and its library are a chunk of their own whose
  load starts with the builder's and beside it, as D-31 settled for the
  diagram text field. Section 8.3, K-15 and the question of Q-16 said
  it would load when a text block is first edited. The reason against
  that is D-31's: the application has no answer for a chunk that fails
  to load (F-48), and a lost connection must not keep text from being
  edited. D-31 left the choice to this workstream. It is one line to
  change, and the maintainer is told of it.
- **D-99.** What the draft of AL-9 settles about a table, 2026-12-29; the
  maintainer decides at its adoption. A cell holds lines, as a paragraph
  does, and not the one line of D-10: a spreadsheet's cell often holds a
  line end, which one line would have to drop or replace. A column's
  width is a stored share, so no cell's text moves a column and the
  canvas and the PDF decide widths alike. The bounds are 40 rows and 12
  columns, just above what a slide shows (F-128). A copied range is told
  from text by its markup, not by the tabs in its characters, because
  log lines hold tabs too (F-127).
- **D-100.** AL-9 needs no cutover, 2026-12-29. A table is a new kind of
  node, and every deck document that is valid before it stays valid.
  Section 8.3 had expected a refused document and a new answer to Q-2;
  neither follows from the unit as drafted. A build from before WS-13
  refuses a deck that holds a table.
- **D-101.** The maintainer's answers on tables, 2026-12-29.
  `prosemirror-tables` is authorized at 1.8.5 for the web client, inside
  the editor's own chunk, and WS-13 adds it. AL-9 is adopted in all three
  parts with its two corrections. In a table Tab and Shift+Tab move
  between cells and Alt+F10 goes to the text tools; the form in which only
  the arrow keys move is not taken. The builder takes merged cells of a
  copied range apart, where the workbook's paste refuses them.
- **D-102.** The plain text of copied slide cells is made safe as the
  workbook's is, 2026-12-30. Two or more cells copied from a slide reach a
  spreadsheet as cells, so a value that it would take for a formula has an
  apostrophe before it (Core 04 REQ-04-053). The copy's forms, which only
  the builder reads, hold the value as it is. The text of one cell is
  copied as text and has none.
- **D-103.** The fixture corpus keeps its revision, 2026-12-30. Every deck
  stored before tables stays valid (D-100), so the corpus holds what it
  held, and the tables of `RC-FIX-129` and `RC-FIX-133` to `RC-FIX-135` are
  built by the tests that use them.
- **D-104.** A heading cell in the editor is the cell element with the role
  of a column heading, 2026-12-30. The slide draws a heading element. One
  element for both kinds lets `Header row` change without replacing the
  cells of the row, and assistive technology gets the same role from both.
- **D-105.** The kit moves a Sankey's names after its links, 2026-12-30,
  before the drawing is converted. Each name then stands on its halo
  whatever crosses there, 17.7:1, and the links keep their colors and
  their opacity (F-134). The alternatives were weaker: paler links would
  lower the contrast of the links themselves, and a name moved out of the
  links has no free place in a middle column.
- **D-106.** The kit places a Gantt marker's name and the end of its line,
  2026-12-30, before the drawing is converted (F-137). The line ends at
  the axis, so the date under it can be read, and the name stands under
  the dates with 4 px to the lower edge. The room was there: the chart
  keeps its size, and a chart without a marker is drawn as before. A name
  that could reach a side is anchored at that side and not moved by a
  distance. The browser rounds letter widths at each size a slide is
  shown in, and one name was 6.6% wider at 1.25 times its size than at
  its own, so a distance measured at one size does not hold at another.
  Not chosen: a larger view box, which would make every chart with a
  marker smaller on its slide, and a hunk of the Mermaid patch.
- **D-107.** The kit stacks a timeline drawn from top to bottom,
  2026-12-31, before the drawing is converted (F-136). It gives the
  arrowhead the name that the lines ask for. It moves each heading and
  each period down until it stands clear of what is above it, by the gaps
  Mermaid leaves elsewhere: 20 px under a heading and 30 px under a
  period. It starts the axis under the title, and makes the axis and the
  view box longer by the moves. A part that stands clear is not moved,
  and a timeline from left to right is not touched. Not chosen: the name
  alone, which would draw a timeline whose headings hide its events; and
  a hunk of the Mermaid patch, which changes the lockfile and every
  worktree's installation for a form that only typing gives.
- **D-108.** Names of Gantt markers that would meet stand on lines of
  their own, 2026-12-31 (F-138). A name takes the first line under the
  dates on which it stands clear of the names before it, by 8 px and at
  any size the slide is shown in (the 7% of D-106). The chart grows by
  one line of text, 17 px, for each line past the first. Under the dates
  there was room for one line only (D-106). A chart whose names stand
  apart is drawn as before, to the byte. Not chosen: moving two names
  apart sideways, which takes a name from its marker and does not serve
  three; and a line for every name, which makes a chart longer than it
  needs to be.
- **D-109.** The slide kit sets the labels of five typed shapes,
  2026-12-31 (F-135). In the drawing step it moves the label of a `cloud`
  and of a `bang` to the middle of the shape, and takes the empty strip
  that the label leaves from the drawing's side. White text of a comment
  shape takes the slide's text color, as the label of any other color has;
  inside a dark group it stays white, because it can be read there. The
  prompt of a `console` is white when its label is. An analyst's own text
  color other than white is left alone. Every other drawing is as before,
  to the byte. Not chosen: a fill behind a comment, which changes the shape
  in every color; the label in navy, which no other color of the palette
  does; and a hunk of the Mermaid patch, for D-105's reason.
- **D-110.** The packaging task's list stays as it is, 2026-12-31 (F-140,
  K-68). The maintainer's answer was "Close it". The missing deck can give
  no stale or wrong result, and `make ci` runs the copy of the deck since
  F-102. Not chosen: listing the deck, for an earlier notice of a rename.
- **D-111.** The database holds a deck's digest to its bytes, 2026-12-31
  (Q-18, F-133, F-141). The maintainer authorized one migration, number
  65, for the deck table. Its check refuses any write whose
  `document_sha256` is not the SHA-256 of `document_bytes`.
  - The server reads that refusal, on a create or a save, as REQ-RC-042's
    mismatch, so the answer stays `409` with
    `composition_digest_mismatch`. Its own comparison after the write
    stays: it still finds an alteration that sets both together.
  - A table that already holds an altered deck ends the migration. No
    deployment holds a deck.
  - Outside it: the export Job's frozen input and the stored exports,
    which hold the same pair. The Job compares its input before it draws.
    Not chosen: AL-16.

- **D-112.** Libraries carry permissive licenses, 2026-12-31. The
  maintainer's words: "I'm only interested in licenses that are
  compatible with MIT, Apache 2, or otherwise permissive. If Elkjs does
  not fit this, then it should not be adopted."
  - `elkjs` is EPL-2.0, a weak copyleft license, and is to go. The legal
    reading of Q-5 is no longer owed. AL-17 is the specification change
    and WS-22 the build.
  - A package with a choice of licenses counts by its permissive one.
  - It reaches `lightningcss` (D-116) and the renderer's system libraries
    (D-117).
  - The maintainer added that the change also improves how diagrams are
    drawn. That is AL-17b.
- **D-113.** One layout for every host, built on dagre's own ranks,
  2026-12-31 (AL-17, WS-22; F-150). The maintainer judged the first form,
  which repaired dagre's lines afterwards, and asked to "better integrate
  the new engine and use its native features", with clean structure over
  patches. That form was replaced.
  - dagre arranges one level at a time: first what stands in a group, then
    the group as one box among its neighbors, each level in the order of
    the text. Its own handling of groups put a group where its arrows
    pulled it and not where the text has it, which is what K-80 was about.
    Each group keeps its own direction, also where an arrow crosses its
    side.
  - A line crosses each rank straight, at dagre's bend there, and turns
    only in the free space between two ranks. So it meets no box and no
    label, and nothing has to be repaired.
  - The kit sets dagre's three distances in one place. The profile's two,
    which nothing reads now, are gone. Arrows from a box to itself are
    dagre's.
- **D-114.** Lines are searched for only where dagre cannot know,
  2026-12-31 (REQ-RC-115a, WS-22): around a box that the analyst placed,
  and inside a group that an arrow enters. Every line that is clear stays
  as dagre led it.
  - The code is apart, in `layout-lines.ts`, with the geometry in
    `arrow-routes.ts`. A label moves to the nearest free place.
  - Taken out again: a pass that led lines around labels after the fact,
    and a count of the lines beside each box. Neither changed the counts
    of F-145 enough to keep.
  - No box moves for a line, so REQ-RC-115's "no other" holds.
- **D-115.** A diagram of automatic height is never higher than the slide's
  body, 2026-12-31 (F-149). It is drawn whole and smaller, which
  REQ-RC-114 asks for ("drawn to fit its block"). The small-text warning
  measures what is drawn, so it takes this in. No unit is needed. Blocks
  that share a column can still pass the foot together, as before, and no
  notice says so (REQ-RC-142 names the only ones).
- **D-116.** `lightningcss` is left out of the renderer and nothing takes
  its place, 2026-12-31 (Q-20, F-151). Two overrides in
  `pnpm-workspace.yaml` keep it out of the lockfile.
  - The override on Vite names the version, 8.3.4, so it does not reach
    the web client's Vite, which needs the package to build.
  - A later Vite would bring the package back. The installed license test
    now reads the license of every npm package in the renderer and allows
    permissive ones only, which covers this, `elkjs` and whatever comes
    next. It replaces the test for `elkjs` by name.
  - The renderer's producer takes the overrides from the lockfile. It held
    a copy of them.
- **D-117.** The rule on licenses reaches the system libraries the PDF
  renderer needs, 2027-01-01 (Q-20). So Chromium goes, and with it the way
  a PDF is made. How far the rule goes beyond the renderer is Q-21. No
  workstream is opened, and nothing is removed, before that answer.
- **D-118.** PDFs and SVGs are to be drawn by the server without a web
  browser, 2027-01-01. The maintainer asked whether that can be done ("It
  seem excessive to require a browser for pdf exports") and, after the
  trial of F-154, had the change to the specification drafted. Kept over
  two others: a PDF made in the analyst's browser, which would end exports
  as a Job and generated reports, and keeping Chromium with its source
  supplied. Nothing is built before AL-18 is adopted.
- **D-119.** What completes AL-18 and was not in its draft is applied with
  it, 2027-01-01 (section 7.22, the list of six). Each follows from an
  adopted sentence of the unit and none asks for anything new. The
  maintainer adopted the parts and not these places one by one, so the
  Appendix J record says so and the closing message names them. The form
  of the sandbox record was a choice: one record for a stage with a list,
  kept over a further kind of observation that would mean "nothing
  happened".

## 7. Specification units

Five units are adopted and applied: AL-2, AL-3, AL-4, AL-8 and AL-10.
The maintainer adopted them on 2026-12-26, and section 7.1 says how they
were applied. The sections below keep each unit's words as they were
adopted: `Now` is the text before adoption and `Proposed` the text now in
the specification. Five wait on a decision: AL-1 on Q-3, AL-5 on Q-1 and
Q-2, and AL-6, AL-7 and AL-9 on AL-5. WS-S drafts each of those after its
decision. A sixth, AL-11, was drafted by WS-4 on 2026-12-27 and adopted
and applied the same day (section 7.10).

| Unit | Document | Change | Waits on | Serves | State |
| --- | --- | --- | --- | --- | --- |
| AL-1 | Testing Harness NLSpec | AL-1a: the font manifest digest in the visual renderer profile sentence. AL-1b: TH-HARNESS-REQ-886, the key sentence of TH-HARNESS-REQ-060 and TH-HARNESS-AC-228 admit the report deck's vendored faces as a font source. AL-1c, for Core 04, was withdrawn when Q-11 was answered. | AL-1a: the value, from WS-3 | G-3 | AL-1b and AL-1a adopted and applied 2026-12-27, AL-1c withdrawn; section 7.11 |
| AL-2 | Composition NLSpec | REQ-RC-110 gains two types; Table 9-A gains their bounds; Table 16-A gains a scenario. A minor version. | None | G-5 | Adopted 2026-12-26 as Composition 2.7.0; section 7.2 |
| AL-3 | Composition NLSpec, Core 04, Design §13.2 | Table 9-A's `icon` row becomes two rows with their real grounds; a new REQ-RC-119 holds the deck icon list and the rule that its glyphs ship with the hosts; Core 04 REQ-04-046d, AC-681 and AC-684 stop refusing a listed icon; the shape tool offers icons. A Composition minor and a Design minor. | None | G-6 | Adopted 2026-12-26 as Composition 2.8.0, Core 04, Design 0.19.0; section 7.3 |
| AL-4 | Design §13.2 | The diagram text field shows line numbers, marks a known line in place and may offer suggestions. §12.1 needs no row. A Design minor. | None | G-7 | Adopted 2026-12-26 as Design 0.19.0; section 7.4 |
| AL-5 | Composition NLSpec, Core 04, `docs/domain.md` | AL-5a: the deck document becomes `cartulary.report_composition.v3`; Table 7-F1 holds `content`, with eight new tables for its nodes and inline items; REQ-RC-100 and REQ-RC-102 state how stored content is drawn; a new REQ-RC-109 keeps the typed forms for the builder's text field; REQ-RC-037, REQ-RC-105, Table 4-C, Table 13-A and Table 16-A gain a sentence or a row. AL-5b: one sentence of Core 04 REQ-04-046d and one clause of AC-680. AL-5c: one glossary cell. A Composition minor under a pre-release cutover, not the major this row first named (F-73). | Q-1 and Q-2, answered 2026-12-28 | G-8 | Adopted 2026-12-28 as drafted (section 7.14); on `main` as Report Composition 2.11.0, commit `c21a987b4` |
| AL-6 | Composition NLSpec §§1, 4, 7, 8 and 16; Design §13.2 (part AL-6b) | A code block's language, the closed list, the rule that token colors carry no meaning, and the bound on the work of coloring. | AL-5 | G-9 | Adopted 2026-12-29 in parts AL-6a and AL-6b, two sentences corrected (D-82): Report Composition 2.12.0 and Design 0.25.1. Committed on `main` as `e6ffef900`. AL-6c is not adopted (D-81); section 7.17 |
| AL-7 | Composition NLSpec §§1, 8 and 16; Core 04 REQ-04-046d; Design §13.2 (parts AL-7b and AL-7c) | A typed character stays a character and the builder's commands give text its forms; the text tools in the ribbon and in-place editing that shows the text as it prints; the number a list starts from. | AL-5 | G-10 | Adopted 2026-12-29 in parts AL-7a, AL-7b and AL-7c, as Report Composition 2.13.0 and Design 0.26.0 (D-89, D-90). Committed on `main` the same day; section 7.18 |
| AL-8 | Composition NLSpec | REQ-RC-110 gains three types (the plan's fishbone is Mermaid's `ishikawa`); Table 9-A gains their bounds; REQ-RC-112 gains the Sankey's link color; Table 16-A gains a scenario. Offered beside AL-2. A minor version. | None | G-12 | Adopted 2026-12-26 as Composition 2.9.0; section 7.5 |
| AL-9 | Composition NLSpec, Design §13.2 | The text tree gains a table, with its bounds in Table 13-A; the ribbon gains the table actions and the keys that move between cells. | AL-7 adopted | G-13 | Drafted 2026-12-29 in parts AL-9a, AL-9b and AL-9c, adopted the same day in all three, as Report Composition 2.14.0 and Design 0.29.0 (D-99 to D-101); section 7.19. AL-9a and AL-9c also change one criterion of Core 04 and add a sentence to it. Committed on `main` the same day |
| AL-10 | Design §13.2 | The changed-record paragraph gains a comparison in the block's controls, and the conflict sentence a list of what differs, both with marked words. A Design minor. | None | G-14 | Adopted 2026-12-26 as Design 0.19.0; section 7.6 |
| AL-11 | Testing Harness NLSpec | TH-HARNESS-REQ-884's sentence on the image's inputs gains the license texts of the Go binaries, with a paragraph on how the producer stages them; TH-HARNESS-AC-226 gains their cases. | None | G-4 | Adopted 2026-12-27; section 7.10 |
| AL-12 | Composition NLSpec | A new REQ-RC-108: a character with the Unicode property `Variation_Selector` is stored and not drawn, in slide text and in the text handed to Mermaid; Table 16-A gains a scenario. A minor version. | None | G-3 | Adopted as drafted and applied 2026-12-27; section 7.12 |
| AL-13 | Core 04 | REQ-04-046e's sentence on what the frame receives names the deck font files the frame draws with (AL-13a) and, for each diagram, members of its block (AL-13b, second form; found on the way). AC-684 does not change. | None | G-3 (Q-12) | Adopted and applied 2026-12-27; section 7.13 |
| AL-14 | Core 01 §1; Core 04 §9.1A | AL-14a: a new Core 01 requirement, REQ-01-722: every `2xx` and `304` answer for a static file of the packaged browser build carries an entity tag made from the `sha256` of its row in the client asset-set manifest and `Cache-Control: no-cache`, and no `Last-Modified`; a matching `If-None-Match` is answered `304`, and no `304` is given on a date. A new Core 04 criterion for it, AC-703. AL-14b: the root document carries `Cache-Control: no-cache`. | None since Q-13 was answered on 2026-12-28 | G-3 (Q-13) | Adopted 2026-12-28 in both parts and committed on `main`; section 7.15 |
| AL-15 | Core 04 §12.3.5; Core 04 §9.1A | AL-15a: a new Core 04 requirement, REQ-04-177: an application listener offers `h2` and `http/1.1`, a WebSocket opens over HTTP/1.1 only, and an HTTP/2 connection that has had no open request for 120 seconds receives `GOAWAY` and is closed. A new Core 04 criterion for it, AC-704. AL-15b: the limits of HTTP/1.1, 5 seconds for a request header and 120 seconds between requests. | None since K-54 was answered on 2026-12-28 | K-54 | Adopted 2026-12-28 in both parts, three passages corrected (D-69): Core 04 REQ-04-177 and AC-704. Committed on `main`; section 7.16 |
| AL-16 | Composition NLSpec | AL-16a: a new REQ-RC-042a: a read, a retirement or a save without `document` compares the stored document with its stored digest, and a mismatch answers `409` with `composition_digest_mismatch` and no part of the deck; the builder says that the deck did not open. AL-16b: starting an export makes the same comparison. A minor version. | None | F-133 | Drafted 2026-12-31, not adopted: Q-18 was answered with WS-21; section 7.20 |
| AL-17 | Composition NLSpec §9.2, §9.3, §16; Reporting NLSpec §16.1 | AL-17a: flowcharts and state diagrams, in decks and in generated reports, use the slide kit's own layout on dagre in place of ELK, and placing a box moves no other. AL-17b: a new REQ-RC-115a: no line runs behind a box that is not one of its ends, every arrow is visible, and no box or group covers a name or a label. A Composition minor and a Reporting patch. | None | D-112, F-142 to F-144 | Drafted and adopted in both parts on 2026-12-31 (Q-19), as Report Composition 2.15.0 and Reporting 2.0.3; section 7.21. Committed on `main` the same day. WS-22 builds it |
| AL-18 | Composition NLSpec §§1, 9.2, 11 and 16; Core 04 REQ-04-046b and REQ-04-046c; Reporting NLSpec §§1, 6, 17 to 22, 24 to 27 and 29; Testing Harness NLSpec | AL-18a: decks, report PDFs and SVGs are drawn without a web browser or Slidev, a PDF page agrees with the builder's slide within 1 pixel, and the renderer has no network at all. AL-18b: nothing a report's slide holds is cut; a full slide goes on on further pages. A Composition minor and a Reporting minor. | None | D-117, D-118, F-154, F-155 | Drafted and adopted in both parts on 2027-01-01 (Q-22, D-119), as Report Composition 2.16.0 and Reporting 2.1.0; section 7.22. Committed on `main` the same day. WS-24 builds it |

### 7.1 How the drafts are written and checked

- Form. Each unit quotes the adopted words it replaces under `Now` and its
  own words under `Proposed`. Words outside those quotes are notes and are
  not offered.
- Place. Composition is an adopted subsystem NLSpec, so its proposed text
  stays in a handoff file. The Core 04 and Design parts stay here too,
  because another session is editing Design and Appendix J in the main
  checkout.
- Adoption. A unit is adopted by name. Applying it means: its replacements,
  made by matching the quoted words; the Composition `document_version` and
  one version sentence in its §1; a Design minor version with its version
  sentence where the unit touches Design; one §J.1 record and one §J.2 row;
  and the recheck of section 2 before a file is written.
- Applied. On 2026-12-26 the maintainer was asked "Which of the three
  drafted Composition units do you adopt?" and "Which of the two drafted
  Design §13.2 units do you adopt?", named all five, and chose the main
  checkout over waiting for the other session's commit. The record is
  "Report builder authoring libraries AL-2, AL-3, AL-4, AL-8 and AL-10" in
  Appendix J: paragraphs in §J.1, one row in §J.2, and later-records
  entries on the rows of SU-1 to SU-11, SU-23 and SU-24.
  - Composition is 2.9.0, with one version sentence each for 2.7.0
    (AL-2), 2.8.0 (AL-3) and 2.9.0 (AL-8).
  - Design is 0.19.0, one minor for AL-3, AL-4 and AL-10. The other
    session adopted its own unit as 0.18.0 between the question and the
    apply, so the number is one higher than the question said.
  - Core 04 REQ-04-046d, AC-681 and AC-684 hold AL-3's words. No trailer
    changes, and the trace tool's counts are the same before and after.
  - Not applied then: the clause on icon names among the suggestions,
    which section 7.3 states in a note. A note is not offered text, so it
    became AL-4a, which the maintainer adopted next (section 7.9).
  - Left as they are: statements elsewhere that name Report Composition
    2.0.0, as earlier minors left them, and the analyst guide, which
    describes the product as built and names five types and 2.6.1.
  - Proof. The apply script took the words from this section, staged the
    four files, and wrote them only after the staged copies were reviewed;
    the written files equal the staged ones. A word-for-word comparison
    with the files before shows only the replaced clauses removed. Each
    adopted passage stands once in the specification and each replaced
    passage is gone. The added words hold none of Design §2.1's patterns.
- Numbers. When the units were drafted, Composition was at 2.6.1 and
  Design at 0.17.0 in the main checkout's working tree. AL-2, AL-3 and
  AL-8 are Composition minors: each adds a
  capability, which Extensions Table 14-B makes a document minor. That
  class is this draft's reading. No schema under `contracts/` names a
  diagram type, a construct or an icon: the construct names are held by
  the slide kit, the builder's fault sentences and the export stage's
  list. Version numbers are given in adoption order from 2.7.0, and
  scenario labels from `RC-FIX-125`. REQ-RC-110 asks for a test diagram
  with each added type; the Table 16-A rows below are those.

Checks made for the five units, each run before its line was written:

- Read whole: Composition §1, §2, §9, §12 to §16, REQ-RC-105 to REQ-RC-107
  and Table 11-B; Reporting Table 24-E and Table 16-A; Core 04 REQ-04-046d
  and REQ-04-046e with AC-680 to AC-684; Design §2.1, §8.5, §12.1, §12.6,
  §13.2, the first sentences of §3.10 and §3.11, and the Report builder
  rows of §14.2.
- Every `Now` quote below was matched against its file by a script, with
  white space normalized: each of the ten occurred once, in the document
  its unit names, when the units were offered and again before they were
  applied.
- Restatements were searched with `git grep` over `docs/spec` (the Core
  and the appendices), Design, `docs/domain.md`, the guides and the
  Reporting, Testing Harness and Extensions NLSpecs, for the diagram
  types, Table 9-A, REQ-RC-110, a diagram's icon and the two choices of
  AL-10. Outside Composition and Design §13.2, Core 04 is the only
  document that restates them; Appendix J holds history rows, which do
  not change. `docs/domain.md` has no row for a diagram term, the deck
  SVG list included, so the deck icon list gets none.
- The proposed words of all five units, 22 blocks, were scanned for the
  patterns of Design §2.1, lowercase `may`, `should` and `can` among
  them (Composition REQ-RC-007 gives the same key words). The scan found
  none.
- The pinned Mermaid 12.2.0 was read in the sources its source maps hold:
  the parser tokens and the data module of each new type, the flowchart's
  box members, the icon registry, and how a sequence participant's icon is
  drawn. The pie chart's grammar file is not in the maps; its parser and
  data module were read.
- Two scratch runs drew every type in the pinned Chromium (153.0.8010.12)
  with the deck profile and the passive conversion, on the scratch page
  WS-0 built. Neither run made a request. Two other sessions' runs shared
  the host, so times compare within a run and are not a timing baseline.

### 7.2 AL-2, charts (G-5)

Adopted on 2026-12-26 and applied as Report Composition 2.7.0. Part 1
stands in AL-8's form, since both were adopted.

Part 1, REQ-RC-110, first sentence. Now:

> A diagram's `mermaid` member holds Mermaid text of one of these types:
> flowchart, sequence, Gantt, timeline and state.

Proposed:

> A diagram's `mermaid` member holds Mermaid text of one of these types:
> flowchart, sequence, Gantt, timeline, state, bar and line chart
> (Mermaid's `xychart`) and pie chart.

Part 2, Table 9-A gains two rows after the row for Gantt charts, timelines
and state diagrams. Proposed:

| Construct | `construct` | Reason |
| --- | --- | --- |
| A bar and line chart with more than 400 plotted values: for each `bar` and `line` statement, one per x-axis category when the axis lists categories, and otherwise one per value given | `xychart_values` | As above. |
| A pie chart with more than 160 slices | `pie_slices` | As above. |

Part 3, Table 16-A gains one row. Proposed:

| Scenario label | Scenario | Pass condition |
| --- | --- | --- |
| `RC-FIX-125` | A bar and line chart with categories, one with a numeric axis and a pie chart, each at its Table 9-A bound and one past it. | At its bound each saves, draws and exports, and two drawings are byte-identical. One past it each saves and is not drawn, and the builder and a failed export name its construct. |

Part 4, §1 gains one sentence. Proposed:

> Version 2.7.0 adds two diagram types, the bar and line chart and the pie
> chart, with their bounds in Table 9-A; it changes no member, route or
> error code.

What follows with no change of words:

- REQ-RC-111. Text of these types saved today is of another type: it is
  kept and not drawn. After adoption it is drawn.
- REQ-RC-112 to REQ-RC-114 and REQ-RC-118 apply as written. No SVG
  allowance is named. The chart's text carries
  `dominant-baseline="text-before-edge"`, which Reporting Table 24-E
  admits; the slide kit's own admission list lacks that keyword, and WS-5
  adds it.
- `positions`, `reveals` and `dimmed_boxes` are ignored for these types,
  as REQ-RC-107, REQ-RC-115 and REQ-RC-116 say of other diagram types.
- Core 04 AC-680, AC-681 and AC-682 speak of each diagram type §9 allows
  and of any count of Table 9-A. They cover the new types and counts with
  no change of words, and WS-5 owes their tests.
- Design §13.2 edits every diagram type but the flowchart as text only.

Grounds for the bounds, from the first scratch run. Each drawing was made
three times; the time is the middle one, and a KB is 1,000 bytes.

| Drawing | Time, ms | Passive SVG, KB | Elements |
| --- | ---: | ---: | ---: |
| State diagram, 160 states, the costliest drawing today's bounds admit | 598 | 653 | 1,615 |
| Flowchart, 80 boxes and 160 arrows | 390 | 446 | 997 |
| Bar chart, 400 categories | 224 | 516 | 1,241 |
| Bar chart, 800 categories | 474 | 1,016 | 2,441 |
| Two lines, 800 values over 400 categories | 206 | 356 | 844 |
| One line on a numeric axis, 1,600 values | 78 | 50 | 62 |
| Pie chart, 200 slices | 44 | 223 | 606 |

- 400 values keep the costliest chart, one of bars, under the state
  diagram in time, size and elements. At 800 its drawing is 1.6 times the
  state diagram's size. 400 values are hourly counts for sixteen days or
  daily counts for thirteen months.
- 160 slices is the count the table's other rows use, and far past what
  a slide shows. A pie of 200 slices is a third of the state diagram's
  size; 160 was not drawn.
- Neither type has a statement that links, calls or fetches. The chart's
  statements are `title`, `x-axis`, `y-axis`, `bar`, `line`, `accTitle` and
  `accDescr`; the pie's data module holds `showData`, a title, its slices
  and the two accessibility texts. Table 9-A therefore gains no refused
  statement for them.
- A label holding a script tag, an image tag and a Vue expression ran
  nothing, made no element and started no request in either type. A `<br>`
  in a label is drawn as typed, not as a line break (section 7.8).

Not covered: a chart's PDF was not made; G-5's criterion on the export is
WS-5's. The number 400 is this draft's recommendation; 800 is the figure
to weigh against it.

### 7.3 AL-3, icons in diagrams (G-6)

Adopted on 2026-12-26 and applied as Report Composition 2.8.0, in Core 04
and in Design 0.19.0. Composition NLSpec, a minor version; Core 04;
Design §13.2, a minor version. The plan listed Composition and Design
only. Core 04 is added because REQ-04-046d and two of its criteria refuse
an icon in their own words.

Part 1, Table 9-A, the `icon` row. Now:

> | A box's or participant's `icon` | `icon` | Mermaid fetches the icon while drawing. |

Proposed, two rows in its place:

| Construct | `construct` | Reason |
| --- | --- | --- |
| A box's `icon` that is not a name of the deck icon list (REQ-RC-119) | `icon` | The builder and the renderer hold glyphs for that list only. For any other name the pinned Mermaid draws a placeholder in a font outside the deck's. |
| A participant's `icon` | `icon` | It draws an image element from an address or a reference in the text. |

Part 2, a new section 9.5, `Icons`, after §9.4, with one requirement and
one table. Proposed:

> REQ-RC-119 (proposed)
> A flowchart box MAY name one icon of the deck icon list, Table 9-C, in
> its `icon` member, written as `deck:` followed by the name. Omitting it
> draws the box as its shape. The form's other members, `img` excepted
> (Table 9-A), are drawn as the pinned Mermaid draws them. The builder's
> diagram frame and the renderer MUST
> draw a listed icon from glyph data that ships with the slide kit, the
> same in both, and MUST NOT take a glyph from an address, a font or a
> file outside the installation. The glyphs are part of the slide kit's
> visual design and are pinned with the renderer toolchain (Reporting
> §20). Adding a name is a revision of this NLSpec.

Proposed Table 9-C, the deck icon list, forty names:

| Group | Names |
| --- | --- |
| Hosts and devices | `server`, `workstation`, `laptop`, `phone`, `printer`, `camera`, `container`, `controller` (an industrial controller), `storage`, `usb` (removable media) |
| Networks | `internet`, `cloud`, `firewall`, `router`, `switch`, `wifi`, `vpn` |
| People and accounts | `user`, `group`, `admin`, `service-account`, `attacker` |
| Data and services | `mail`, `database`, `file`, `folder`, `backup`, `web` (a web application), `api`, `chat` |
| Security | `key`, `lock`, `certificate`, `shield`, `alert` |
| Code and tools | `script`, `terminal`, `malware`, `command-and-control` |
| Places | `building` |

Part 3, Table 16-A gains one row. Proposed:

| Scenario label | Scenario | Pass condition |
| --- | --- | --- |
| `RC-FIX-126` | A flowchart whose boxes name icons of the deck icon list, laid out by ELK and with hand placement; a box that names an icon outside the list; a sequence participant with an `icon`. | The first two draw their glyphs with no request, export, and are byte-identical in two drawings. The others save and are not drawn, and the builder and a failed export name `icon`. |

Part 4, §1 gains one sentence. Proposed:

> Version 2.8.0 adds the deck icon list (REQ-RC-119, Table 9-C): a
> flowchart box draws a listed icon from glyphs that ship with the slide
> kit, and Table 9-A keeps refusing every other icon; it changes no
> member, route or error code.

Part 5, Core 04 REQ-04-046d, third paragraph. Now:

> or an image, an icon or another outside resource, whether named by
> `img`, `icon`, box metadata or `url(` in a style.

Proposed:

> or an image, an icon other than a flowchart box's icon of the deck icon
> list (Report Composition REQ-RC-119), or another outside resource,
> whether named by `img`, `icon`, box metadata or `url(` in a style. An
> icon of that list MUST be drawn from glyph data that ships with the
> builder and the render sandbox, and MUST NOT cause a request.

Part 6, Core 04 AC-681. Now:

> an `img` or `icon` member or other box metadata naming an image, an
> icon or an address,

Proposed:

> an `img` member, a box's `icon` naming an icon outside the deck icon
> list of Report Composition REQ-RC-119, a participant's `icon`, other
> box metadata naming an image or an address,

Part 7, Core 04 AC-684. Now:

> and a diagram that names
> an icon, start no network request from the diagram frame to any origin,

Proposed:

> a flowchart that names an icon of the deck icon list of Report
> Composition REQ-RC-119, and a diagram that names any other icon, start
> no network request from the diagram frame to any origin,

Part 8, Design §13.2, the drawing paragraph, after this sentence. Now:

> The line tool sets an arrow's line and which of its ends have
> arrowheads: the end, the start, both, or neither.

Proposed, added after it:

> The shape tool sets a box's shape or gives the box one icon of the
> owner's deck icon list (Report Composition REQ-RC-119); it lists each
> icon by its glyph and its name and offers `No icon`. The glyphs are
> deck content drawn by the owner's slide kit, not icons of §3.11.

If AL-4 is adopted too, its suggestion sentence gains the icon names:
after `the text already holds` it reads `, and after icon: the names of
the owner's deck icon list`. Both were adopted, and this clause was not
applied with them: it stands in a note, outside the quoted text. It was
adopted next as AL-4a (section 7.9).

Grounds, read in the pinned Mermaid and run by WS-0 (section 3.3, item 5):

- A flowchart box's icon is drawn from a pack the host registers as data
  or as a loader of its own. Mermaid itself fetches nothing for it. A name
  with no registered pack draws a blue square holding a `?`. The adopted
  ground, that Mermaid fetches the icon, does not describe this version.
- A sequence participant's `icon` is another thing: an `image` element
  with the address typed, or a `use` element with a reference. Reporting
  Table 24-E forbids both elements, so this refusal stays.
- An icon name is lowercase letters, digits and single hyphens after its
  prefix, which every name in Table 9-C meets. `deck` is the prefix WS-0
  drew with.
- The client's icon family, as installed, holds a glyph for each of the
  forty meanings. One candidate, a fingerprint, has none and is left out.
  The glyphs chosen are WS-6's to confirm by eye: `server`, `monitor`,
  `laptop`, `smartphone`, `printer`, `cctv`, `container`, `cpu`,
  `hard-drive`, `usb`; `globe`, `cloud`, `brick-wall-fire`, `router`,
  `network`, `wifi`, `globe-lock`; `user`, `users`, `user-cog`, `bot`,
  `skull`; `mail`, `database`, `file`, `folder`, `database-backup`,
  `app-window`, `webhook`, `message-square`; `key`, `lock`, `file-badge`,
  `shield`, `triangle-alert`; `file-code`, `square-terminal`, `bug`,
  `radio-tower`; `building-2`.
- An icon box is a box: it counts toward `flowchart_boxes`, and dimming,
  reveals and hand placement treat it as one. Beside `icon` the form reads
  `form`, `label`, `pos`, `h` and `w`.

Choices this draft makes, each the maintainer's to change:

- The list is in the NLSpec, as D-2 planned, so a refusal names a closed
  list the analyst can read. The other form leaves the names to the slide
  kit and keeps only the rule in the NLSpec; adding an icon then needs no
  revision.
- The shape tool holds the icons, so the ribbon gains no control (K-19).
- The Incident panel's boxes and drafted maps keep their shapes. Giving a
  host or an account an icon there would change REQ-RC-143's maps.

Not covered: no PDF of an icon was looked at (WS-0 read its operators).
The drawing editor does not read the box form `@{ ... }` today, so until
WS-6 teaches it, a flowchart with an icon is edited as text only.

### 7.4 AL-4, the diagram text field (G-7)

Adopted on 2026-12-26 and applied in Design 0.19.0. The reading the
plan asked for is done: §12.1 needs no row.

- Design §12.1 makes a multiline text field in a panel an instance of the
  Text input/editor family, and the field already takes that family's
  `invalid` state while a diagram is not drawn. An editor with line
  numbers stays that instance.
- A suggestion list is an owned child popup of the field. §8.5 dismisses
  such a popup before its parent, by its declared dismissal, and §12.1
  has the Menu item family for its entries. The declaration is what this
  unit adds.

One new paragraph pair, placed after the paragraph that begins `A diagram
block's Mermaid text MUST be editable in the drawer`. Proposed:

> Design contract. The drawer's Mermaid text field is a multiline
> instance of the Text input/editor family of §12.1. It MUST show each
> line's number beside the line; the numbers are not part of the field's
> text or of its accessible value. When a fault names a line, the field
> MUST mark that line where it stands, in `{colors.semantic-conflict}`,
> the color of the family's `invalid` variant, with a marker beside the
> line's number as the cue other than color. The first line the drawing
> editor cannot read is marked the same way in `{colors.ink-muted}`,
> since that diagram is still drawn. The messages below the field name
> the line and stay the field's accessible description. Tab and Shift+Tab
> move focus out of the field and insert nothing.
>
> Design contract. The field MAY offer suggestions for the word at the
> caret: the keywords that begin a diagram of each type the owner allows
> (Report Composition REQ-RC-110), and the names of the boxes,
> participants and states the text already holds. Omission behavior:
> without suggestions the field is the text field above and no key
> changes meaning. The suggestion list is the field's owned child popup
> under §8.5, and its entries are Menu items of §12.1, except that
> keyboard focus stays in the text and Space types a space. The list
> opens on Ctrl+Space, and by itself while a word that begins an entry is
> typed; typing narrows it, and it closes when no entry matches. No entry
> takes the `focused` variant when the list opens. Down Arrow and Up
> Arrow move that variant through the entries, and Enter then inserts the
> entry that has it; until an entry has it, Enter ends the line. Escape
> closes the list and nothing else.

What follows with no change of words:

- The paragraph above it keeps the 500 ms rule, the last good drawing and
  `the error shows its line next to the text`. Today only a parse fault
  names a line; a refused construct gains one when its check reports the
  statement, which G-7 plans.
- §14.2 keeps its row for diagram text that stops parsing. A suggestion is
  read through the field's active option, not a live region, so the
  matrix gains no row.
- §8.5 needs no row: with the list closed, Escape follows the Report
  builder rows as today.

Two departures the draft states in its own words, for the maintainer's
eye. §12.2 gives `menu_item.focused` the focusability `tabbable` inside a
menu, and §8.4's row for a menu or popover selects with Enter or Space.
Here focus stays in the text and Space types.

A consequence for D-3. Design §13.2 forbids a builder-only color scale
outside the slide. The field's coloring of keywords is therefore limited
to the existing ink tokens and to weight; it gets no hues of its own.

Not covered: undo inside the field (D-4) is not in this unit, and was not
compared with today's text box in this step.

### 7.5 AL-8, further diagram types (G-12)

Adopted on 2026-12-26 and applied as Report Composition 2.9.0. Offered
beside AL-2, whose words Part 1 assumes; adopted alone, the list keeps
today's five types and gains these three.

Part 1, REQ-RC-110, first sentence. Proposed, in place of AL-2's:

> A diagram's `mermaid` member holds Mermaid text of one of these types:
> flowchart, sequence, Gantt, timeline, state, bar and line chart
> (Mermaid's `xychart`), pie chart, quadrant chart, Sankey and fishbone
> (Mermaid's `ishikawa`).

Part 2, Table 9-A gains three rows after AL-2's. Proposed:

| Construct | `construct` | Reason |
| --- | --- | --- |
| A quadrant chart with more than 160 points | `quadrant_points` | As above. |
| A Sankey diagram with more than 160 links | `sankey_links` | As above. |
| A fishbone diagram with more than 160 causes (every line after the first) | `fishbone_causes` | As above. |

Part 3, REQ-RC-112. Now:

> State diagrams MUST use ELK.

Proposed:

> State diagrams MUST use ELK. A Sankey diagram's links MUST each be
> drawn in one plain color: the pinned Mermaid's default link color is a
> gradient, and the deck SVG list refuses the `url()` value a gradient
> needs.

Part 4, Table 16-A gains one row. Proposed:

| Scenario label | Scenario | Pass condition |
| --- | --- | --- |
| `RC-FIX-127` | A quadrant chart, a Sankey diagram and a fishbone diagram, each at its Table 9-A bound and one past it. | At its bound each saves, draws and exports, two drawings are byte-identical, and the Sankey's drawing holds no gradient. One past it each saves and is not drawn, and the builder and a failed export name its construct. |

Part 5, §1 gains one sentence. Proposed:

> Version 2.9.0 adds three diagram types, the quadrant chart, the Sankey
> and the fishbone, with their bounds in Table 9-A and the Sankey's link
> color in REQ-RC-112; it changes no member, route or error code.

Grounds, from the first scratch run, read as the table of section 7.2:

| Drawing | Time, ms | Passive SVG, KB | Elements |
| --- | ---: | ---: | ---: |
| Quadrant chart, 160 points | 89 | 196 | 515 |
| Sankey, 160 links | 142 | 208 | 541 |
| Fishbone, 160 causes | 108 | 345 | 699 |
| Fishbone, 320 causes | 233 | 686 | 1,387 |

- 160 is the count the table's other rows use, and each type at 160 is
  well under the state diagram of section 7.2. At 320 the fishbone passes
  it in size.
- No type has a statement that links, calls or fetches. The Sankey's text
  is rows of source, target and value; the fishbone's is indented lines.
  The quadrant chart has `classDef` and four point styles, which its data
  module holds to a whole number, a hex color or a pixel size, and its
  lexer has no parenthesis, so `url(` does not parse. Table 9-A's `url(`
  row already names `classDef` for any type.
- REQ-RC-113 holds on the converted drawing. Mermaid's own output of a
  Sankey differs between two drawings, and the converted bytes are the
  same (section 3.3, item 12).
- The conversion drops the Sankey links' blend style, so links that cross
  print in their plain colors.
- A label holding a script tag, an image tag and a Vue expression ran
  nothing, made no element and started no request in any of the three. A
  `<br>` is drawn as typed in the Sankey, and in the quadrant chart's
  title and quoted names; in the fishbone it breaks a line (section 7.8;
  corrected by WS-12, F-29, from "dropped in the fishbone").

The same consequences follow as for AL-2: REQ-RC-111, the ignored
members, Core 04 AC-680 to AC-682, and Design's text-only editing.

Not covered: no PDF of these types was made; that criterion is WS-12's.

### 7.6 AL-10, marked changes (G-14)

Adopted on 2026-12-26 and applied in Design 0.19.0, in three places. The
adoption confirms the reading of REQ-RC-142 given below.

Part 1, the paragraph on a diagram block's text, its last sentence. Now:

> Apart from that message, the reasons a diagram or image is not drawn or
> shown, and the changed-record markers described below, the builder MUST
> NOT warn about, refuse, or mark deck content.

Proposed:

> Apart from that message, the reasons a diagram or image is not drawn or
> shown, and the changed-record markers and marked differences described
> below, the builder MUST NOT warn about, refuse, or mark deck content.

Part 2, the changed-record paragraph, after this sentence. Now:

> activating the marker opens the same menu.

Proposed, added after it:

> When a record of the block offers `Update`, the menu also offers
> `Compare`, which opens the block's controls in the drawer and says so
> in its accessible description. There, for each such record, the builder
> shows the whole text now in the block or label and the whole text
> `Update` would put there, with each removed word struck through and
> each added word underlined, and it offers `Update` and `Keep mine`. A
> mark is drawn in the text's own ink, and each run of marked words has
> the accessible name `Removed` or `Added`.

Part 3, the save-state paragraph, after this sentence. Now:

> In a conflict, the canvas MUST show both versions of each such slide
> side by side at the same scale, with one action to keep each.

Proposed, added after it:

> Under the two versions the canvas MUST list what differs between them:
> the slide's title, its speaker notes, and each differing block in slide
> order. For the title, the notes and a text block it shows both texts and
> underlines in each the words the other lacks; for a diagram block it
> shows both Mermaid texts and underlines in each the lines the other
> lacks. Each underlined run has an accessible name that says which
> version holds it. A block that differs in another way, or that only one
> version holds, is named without marks, and a version in which the slide
> was deleted has no list. The comparison, the list and their marks are
> builder controls, not slide content, and are not drawn in thumbnails,
> in presenting, or in an export.

What follows with no change of words:

- Composition REQ-RC-106 defines what `Update` puts, so the panel shows
  that text and invents none. REQ-RC-141 already has the builder show both
  sides of a slide. REQ-RC-142 limits the notices the builder gives on
  what content says or cites; a difference mark is part of the two choices
  those requirements already put to the analyst, and says nothing about
  the content. That is this draft's reading. If the maintainer reads
  REQ-RC-142's list as closed over every mark, AL-10 needs one clause
  there and becomes a Composition patch as well.
- §8.5 row 14 closes the drawer and returns focus to the control that
  opened it. §12.6 is the source of the `says so` clause.
- §14.2 keeps its rows for changed records found and for a completed
  update or keep. The marks are read in place, so the matrix gains no
  row.
- The marks add no color, which the semantic-state paragraph requires of
  a builder state: a strike or an underline is the cue.

Two things the reading added to G-14:

- Where the comparison sits. G-14 said the block's controls. Those are
  in the drawer, which stays closed until asked for, and the menu's items
  show 60 characters of the new text. The draft adds one menu item that
  opens them.
- Speaker notes. The conflict view draws each version's slide, and notes
  are never drawn on a slide. Two versions that differ only in their
  notes are the same picture twice today, so the list names the notes.

Not covered: where the list sits when the canvas is short, and whether
the conflict view scrolls today, were not read.

### 7.7 Gaps that need no unit

- G-1, confirmed. REQ-RC-112 fixes the security settings, the IDs, the
  font, the filters and the layout engines, and leaves `the rest of the
  profile` to the slide kit's visual design. Colors are that rest. Design
  §13.2 lets the slide kit choose the colors and binds the choice to
  4.5:1 for text and 3:1 for marks; G-1's result gives the ratios it met
  and the two older line colors it left.
- G-2, confirmed, with two readings left to the maintainer. Design §3.10
  keeps a label on a destructive action, and Delete has one. An icon-only
  control needs an accessible name and a focus indicator, and Undo and
  Redo have both. §3.11 binds an icon drawn for a registered meaning to
  its registry ID: Delete uses `delete`, and the other 31 meanings are
  not registered, like the 21 application glyphs before them.
  - Size. §3.10 gives 16 px for dense inline affordances and 20 px for
    toolbar controls. The ribbon's icons are the icon module's default,
    16 px, and no site in the client passes 20. Whether a ribbon command
    is a toolbar control in that sense is a reading. At 20 px each
    control is 4 px wider.
  - Rows. §13.2 gives editors `one ribbon row of slide and canvas
    tools`. Before WS-2 the ribbon already ran to two lines at 1024 and
    768 px and with an image selected at every size, so the built product
    reads the phrase as the band and not as a line count. WS-2 adds a
    line in seven of the sixteen measured cases (K-19).
- G-4 and G-11 were not read in this step. G-4's reading, of the Testing
  Harness NLSpec's tool lists, is the first step of WS-4, which Q-5 no
  longer holds. G-11's, of Reporting §20 with the contract-change rule, is
  not needed: Q-6 declined it.

### 7.8 Found on the way

F-18 in section 4 records it: REQ-RC-112 and Core 04 AC-680 say a label is
drawn as the characters typed and that a `<br>` breaks a line, for every
allowed type. The pinned Mermaid is looser than those words for the types
allowed today. It is outside the five units and is reported, not changed.
### 7.9 Held from the adoption, then adopted

One clause was held from the adoption of the five units. The maintainer
adopted it on 2026-12-26 with the instruction "adopt AL-4a, the icon names
among the diagram editor's suggestions", and it is applied, and since
2026-12-27 committed on `main`, as
Design 0.19.1. The record is "Report builder authoring libraries AL-4a" in
Appendix J: one paragraph in §J.1, one row in §J.2, and a later-records
entry on the row of the five units.

| Unit | Document | Change | State |
| --- | --- | --- | --- |
| AL-4a | Design §13.2 | The suggestion sentence of AL-4 gains the icon names. A Design patch. | Adopted 2026-12-26 as Design 0.19.1 |

In the paragraph that begins `Design contract. The field MAY offer
suggestions`. Now:

> and the names of the boxes, participants and states the text already
> holds.

Proposed:

> and the names of the boxes, participants and states the text already
> holds, and after `icon:` the names of the owner's deck icon list
> (Report Composition REQ-RC-119).

Without it the field's suggestions were the type keywords and the names
in the text, and WS-7 would have offered no icon names.

- Applied as the five units were: the words were taken from this section
  by script, staged, reviewed and then written, and the written files
  equal the staged ones. The adopted clause stands once in Design and the
  earlier form of the sentence is gone. The added words hold none of
  Design §2.1's patterns.
- One reading goes with it, and the record states it. The clause does not
  say "in a flowchart". The list it names is REQ-RC-119's, which a
  flowchart box alone draws from, and a participant's `icon` stays refused
  (Composition Table 9-A). The suggestions are optional, so WS-7 offers
  the names in flowchart text only.

### 7.10 AL-11, the Go binaries' license texts in the image (G-4)

Drafted on 2026-12-27 by WS-4. The maintainer adopted it the same day
with the instruction "Yes, commit the two to the work tree branch and
adopt AL-11", and it is applied, and since 2026-12-27 committed on
`main`, to the Testing Harness
NLSpec. The record is "Report builder authoring libraries AL-11" in
Appendix J: one paragraph in §J.1 and one row in §J.2. Nothing of it is
built.

- Applied as the earlier units were. The words were taken from this
  section by script, staged, reviewed and then written, and the written
  files equal the staged ones. Each adopted passage stands once in the
  NLSpec and each replaced one is gone. The trace tool's counts are the
  same before and after.
- Two marks were added, as that NLSpec marks its changes: the
  requirement's opening mark gains "amended 2026-12-27, AL-11", and the
  new paragraph opens "(Added 2026-12-27, AL-11.)" where the draft said
  "on the day of adoption".
- The NLSpec carries no document version, so none moved. No ledger row
  of Appendix J covers TH-HARNESS-REQ-884, so no later-records cell
  changed.
- Read before applying: no other adopted sentence restates the image's
  inputs. Core 04 names the application image and says nothing of the
  files it holds beyond its three tools.
- The product follows this unit since the Go half of WS-4 was built on
  2026-12-27 (G-4's result), as commit `b98cc5a7b` on its branch in the
  worktree. `main` does not hold it.

The reporting runtime and the web client carry their texts without a
unit. One is the reporting-runtime installation and the other is inside
the server binary, and the adopted sentence names both as inputs. The Go
modules' texts are neither, and the producer would read two places it
does not read today: the Go module cache and the Go distribution. The
harness NLSpec owns the image's producer, so the change is offered
there.

In TH-HARNESS-REQ-884, the first paragraph. Now:

> The application image is a function of its
> inputs: the image file, the three binaries, the reporting-runtime
> installation and the build's fixed options.

Proposed:

> The application image is a function of its
> inputs: the image file, the three binaries, the license texts of the
> Go binaries it holds, the reporting-runtime installation and the
> build's fixed options.

One new paragraph, placed after the paragraph that ends `The build tag
is the one resource it reserves.` Proposed:

> (Added on the day of adoption, AL-11.) The license texts are a
> directory the image producer stages for the build from the Go binaries
> the image will hold: the three, and the sandbox launcher in the
> reporting-runtime installation. It reads each binary's own build
> information. For every module named there other than this
> repository's own, it takes each file at the root of that module in
> the Go module cache whose name marks a license, copying, notice or
> patents file. It adds the `LICENSE` and `PATENTS` of the pinned Go
> distribution. A named module that the cache does not hold, or that
> has no such file, fails the producer and names the module. The
> directory's bytes follow from the binaries, the module cache and the
> distribution, and the producer's key covers the code that stages it.
> The image file copies the directory after the binaries. The directory
> is temporary producer work under TH-HARNESS-REQ-817 and no release
> inventory.

In TH-HARNESS-AC-226, the cases. Now:

> the same inputs again, and a changed binary;

Proposed:

> the same inputs again, a changed binary, and a binary that names a
> module with no license file;

In TH-HARNESS-AC-226, the expected result. Now:

> the same inputs with the image present build nothing, and a changed
> binary builds again;

Proposed:

> the same inputs with the image present build nothing, a changed
> binary builds again, the staged texts are those of the modules the
> binaries name, and a module with no license file fails the producer
> by name;

Notes for the reader of the draft:

- Measured in scratch space on 2026-12-27 from the binaries' build
  information (F-34): 64 third-party modules, every one with a license
  file in the module cache, 538,174 bytes in all. The files are 46
  `LICENSE`, 17 `LICENSE.txt`, one `COPYING`, five `PATENTS`, and five
  notice files. The Go distribution adds a `LICENSE` of 1,453 bytes and
  a `PATENTS` of 1,303.
- The staging reads files only. It runs no Go command, so the planner's
  offline Go command is not involved.
- What adoption would build: a small Go tool on the standard library
  (D-23), the staging in the image producer with its key, one copy line
  in `deploy/mvp/Containerfile`, the cases of AC-226, and one sentence
  of the deployment README. The record goes in Appendix J.
- The release packager collects a file from the image when its name is
  a copyright, license or notice name. It would collect these `LICENSE`
  and notice files and not `COPYING` or `PATENTS`. That rule is the
  packager's and is not part of this unit (F-33).
- Not offered: a text embedded in each binary. Q-7 gives the reason.
- Corrected by the build, 2026-12-27. The staging runs the pinned Go
  command twice, for each binary's build information and for the
  distribution's directory; both read and fetch nothing. The tool is a
  module of the producer and not a Go program (D-23). The built image
  holds 76 files: the 74 counted above and the distribution's two.

### 7.11 AL-1, the deck's added fonts in the harness and Core 04 (G-3)

Drafted on 2026-12-27 by WS-S, after Q-3 and Q-10. The maintainer
adopted part AL-1b the same day with the answer "Adopt AL-1b
(Recommended)", and it is applied to the Testing Harness NLSpec and,
since 2026-12-27, committed on `main`. The record is "Report builder
authoring libraries AL-1b" in Appendix J: one paragraph in §J.1 and one
row in §J.2. AL-1a was adopted on 2026-12-27 with AL-12, record "Report
builder authoring libraries AL-1a and AL-12", and is applied and
committed on `main`. AL-1c is withdrawn. WS-3 holds the build. The plan
named one
sentence for this unit, the digest of the font manifest. Reading the
adopted text found two more rules that bound where the reporting runtime
takes a font from, so the unit has three parts.

What the adopted text says today:

- Testing Harness NLSpec TH-HARNESS-REQ-886: "The namespace tool, the
  fonts, the loader and the shared libraries of the isolated reporting
  runtime MUST come from distribution packages pinned in
  `tools/toolchain_pins.json`". The plan has the runtime build copy the
  vendored font files (G-3), which this sentence forbids.
- Core 04 REQ-04-046b: "Deck exports of Report Composition NLSpec 2.0.0
  §11 MUST resolve fonts under the same rule, only from this pinned local
  font set and font configuration". That set is the one a generated
  report draws with, bound by Reporting's `font_manifest_sha256`. Core 04
  AC-680 checks it: "Every font embedded in that PDF comes from the
  pinned local font set of REQ-04-046b".
- TH-HARNESS-REQ-255 pins the font manifest's SHA-256 in the visual
  renderer profile paragraph. The value is the SHA-256 of
  `apps/web/public/assets/fonts/FONT_MANIFEST.json`, computed and equal
  today.

The parts, and what each waits on:

- **AL-1a, the digest.** One value in TH-HARNESS-REQ-255. It exists only
  once WS-3 has vendored the fonts and written the manifest, so this part
  is offered at the end of WS-3 with its value, as SU-17 was, and is
  applied before WS-3 merges. Adopted and applied on 2026-12-27.
- **AL-1b, the vendored faces as a source.** TH-HARNESS-REQ-886, the key
  sentence of TH-HARNESS-REQ-060 and TH-HARNESS-AC-228. WS-3 cannot build
  the runtime's part without it, in either form below. Adopted and
  applied on 2026-12-27.
- **AL-1c, deck faces outside the runtime's font set.** Core 04
  REQ-04-046b and AC-680. Withdrawn on 2026-12-27: Q-11 was answered
  with the second form below, which leaves Core 04 as it is.

The choice the parts turned on (Q-11, answered on 2026-12-27 with the
second form): where the renderer gets the five fonts for a deck.

- **Decks only (recommended): AL-1b and AL-1c.** The five files sit in
  the installation outside the directory the font configuration names,
  and the slide kit declares them on the export page. A generated report
  draws with the fonts it draws with today, and Reporting's
  `font_manifest_sha256` does not change. The cost is one Core 04
  sentence and one criterion sentence.
- **One font set for reports and decks: AL-1b only.** The five files join
  the font configuration directory and Core 04 stays as it is. Every
  render of the runtime can then fall back to them, so a generated report
  changes too. A symbol the Noto fonts hold prints in a report where a
  box prints today. A character no font holds prints the closing face's
  wider crossed box, and after such a character a variation selector
  prints a second box over the next letter (F-56); a report has no slide
  kit to draw without selectors. Reporting's `font_manifest_sha256` and
  its toolchain font inventory change. Measured on report-style text
  after the draft was written (F-59).

#### AL-1a, the digest

In TH-HARNESS-REQ-255, the visual renderer profile paragraph. Now:

> vendored-font manifest SHA-256
> `c47e7d7ea3d012302dfd4890586f08cca0af1f6edfc521ff8ae44e7215589ec1`

Proposed:

> vendored-font manifest SHA-256
> `d06aa13f0f2b469a962ec57435b135d1fa990a03ccd0d6e8a64ddcf06c7a53e9`

The value is the SHA-256 of `FONT_MANIFEST.json` as WS-3 built it, and
`tools/frontend_visual_renderer_profile.json` on the WS-3 branch holds
the same value. WS-3's commit holds the manifest with that digest.
Adopted on 2026-12-27 and applied in the main checkout: the value alone
changes, and the paragraph carries no mark, as when SU-17 changed it.
SU-17's row in §J.2 names this record as a later one.

#### AL-1b, the vendored faces as a source

Adopted on 2026-12-27 and applied as written here. The `Now` quotes are
the words before adoption, so three of them no longer occur in the
NLSpec.

In TH-HARNESS-REQ-886, the first sentence. Now:

> The namespace tool, the fonts, the loader and
> the shared libraries of the isolated reporting runtime MUST come from
> distribution packages pinned in `tools/toolchain_pins.json`

Proposed:

> The namespace tool, the fonts other than the report deck's vendored
> faces, the loader and
> the shared libraries of the isolated reporting runtime MUST come from
> distribution packages pinned in `tools/toolchain_pins.json`

One new paragraph, placed after the list item `The build's input key
holds the pin.` and before the sentence that begins `A newer set of
builds`. Proposed:

> (Added on the day of adoption, AL-1.) The report deck's vendored faces
> are the font files that the vendored font manifest lists for the
> report deck and that the pinned packages do not provide. Each MUST
> come from the repository's vendored file. The build MUST copy one only
> when its size and SHA-256 are those the manifest gives for it; a
> listed file of another size or digest is an error that names the
> file. The build's input key holds the manifest and every such file.

In TH-HARNESS-REQ-060, the paragraph on the report renderer
installation, the sentence that lists the input key. Now:

> the pinned system
> packages (TH-HARNESS-REQ-886), and the Node executable and Chromium headless
> shell directory it copies

Proposed:

> the pinned system
> packages (TH-HARNESS-REQ-886), the vendored font manifest and the
> report deck's vendored faces, and the Node executable and Chromium
> headless shell directory it copies

In TH-HARNESS-AC-228, the cases. Now:

> the producer with an archive present, absent, altered and of a wrong
> digest at its source

Proposed:

> the producer with an archive present, absent, altered and of a wrong
> digest at its source; a vendored deck face with the manifest's size
> and digest, and one with a changed byte

In TH-HARNESS-AC-228, the expected result. Now:

> replaces the altered one and keeps nothing of the wrong digest

Proposed:

> replaces the altered one and keeps nothing of the wrong digest; the
> build copies the deck face that has the manifest's digest and stops
> at the changed one, naming it

In TH-HARNESS-AC-228, the failure. Now:

> A file taken from the build host, an archive extracted without its
> digest, or an installation holding a library the pin does not provide
> fails.

Proposed:

> A file taken from the build host, an archive extracted without its
> digest, a deck face copied without its manifest digest, or an
> installation holding a library the pin does not provide fails.

How AL-1b was applied and proved, on 2026-12-27:

- The words were taken from this section by script, staged in scratch,
  reviewed and then written. The written files equal the staged ones,
  before and after the lint.
- Each adopted passage stands once in the NLSpec. The replaced first
  sentence of TH-HARNESS-REQ-886, the replaced key clause and the
  replaced failure clause are gone; the criterion's case and result
  keep their words and gain a clause each. Undoing every change gives
  the text before, compared with white space normalized.
- Marks, which are the applier's words and were not offered text:
  TH-HARNESS-REQ-886 opens "(Added 2026-12-01, G158, D123; amended
  2026-12-27, AL-1.)", the new paragraph opens "(Added 2026-12-27,
  AL-1.)", and the mark in the TH-HARNESS-REQ-060 sentence gains
  "amended 2026-12-27, AL-1: the report deck's vendored faces come from
  the repository's vendored files and are in the key".
- Read before applying. TH-HARNESS-REQ-886's second list item says the
  build "resolves every file it copies inside the extracted tree"; it
  is read as the files copied from the packages, as it already is for
  the Node executable and the Chromium directory the build copies.
  Core 04 REQ-04-046c forbids repairing an installation "from host
  libraries, fonts, package caches, or network sources" at admission
  and says nothing of the build's sources. No ledger row holds the
  amended passages, so no earlier row gained a later-records entry.
- The trace tool's counts are the same before and after: 1643
  requirements, 710 criteria, 11672 pairs and no finding.
- Checked for the record's last sentence: the manifest lists six files
  for the report deck, all Liberation, and each has the name and the
  SHA-256 of a file in the installed runtime's fonts, which come from
  the pinned package.

#### AL-1c, deck faces outside the runtime's font set

Withdrawn on 2026-12-27 and not offered. It was drafted for the first
form of Q-11: one sentence of Core 04 REQ-04-046b and one of AC-680
would have let a deck export take the slide kit's faces from outside
the runtime's font set. Q-11 was answered with one font set, so Core 04
stays as it is, and both passages hold for the five files unchanged.

Notes for the reader of the draft:

- Liberation stays with its package. The pinned `fonts-liberation` is
  `1:2.1.5-3build1`, the build the manifest names for the vendored
  Liberation files, so AL-1b's "that the pinned packages do not provide"
  leaves those files where they come from today.
- Why the vendored tree and not a package. The three verified package
  indexes of the pinned snapshot's main component, the only component
  the pin uses, name no package for a monochrome emoji font or for Adobe
  NotDef; `fonts-noto-color-emoji` is a colour font. Whether
  `fonts-noto-core` holds the other three at the vendored versions was
  not read. One source for all five keeps the builder and the renderer
  on the same bytes.
- The chosen form. The five files go into the directory the font
  configuration names, so Reporting's `font_manifest_sha256` covers
  them and Core 04 REQ-04-046b and AC-680 hold as written. The slide
  kit still declares them for a deck, by local name in the renderer as
  it declares Liberation today, so the kit's order picks the font that
  draws a symbol in a deck. Not read: whether an adopted Reporting
  passage or a Reporting fixture says what a report draws for a
  character no font holds. WS-3 reads both before it builds.
- Precedent for files of the slide kit in the installation: Composition
  REQ-RC-119's icon glyphs "are pinned with the renderer toolchain".
- No typed contract changes shape. The installation manifest's
  `font_manifest_sha256` and Reporting's font inventory are taken over
  `runtime/fonts/`, so their values change with the five files.
- Applying. The harness NLSpec marks its changes: TH-HARNESS-REQ-886's
  opening mark and the mark in the TH-HARNESS-REQ-060 sentence each gain
  "amended, AL-1" with the day, and the new paragraph opens with the
  day. The harness NLSpec carries no document version. The record is one
  §J.1 paragraph and one §J.2 row. No trailer changes.

Checks made for this draft, each run before its line was written:

- Read whole: TH-HARNESS-REQ-886 with TH-HARNESS-AC-228; the
  TH-HARNESS-REQ-060 paragraph on the report renderer installation; the
  visual renderer profile paragraph of TH-HARNESS-REQ-255 and the lease
  paragraph on font verification; Core 04 REQ-04-046b with AC-680;
  Reporting's `font_manifest_sha256` row and its font inventory
  paragraph; SU-17's draft and record, the last change of this digest.
- Every `Now` quote above was matched against its file by a script, with
  white space normalized: each occurs once, in the document its part
  names. There were eight; the six of AL-1a and AL-1b were matched
  again after AL-1c was withdrawn.
- The proposed words, nine blocks and seven since AL-1c was withdrawn,
  were scanned for the patterns of Design §2.1, lowercase `may`,
  `should` and `can` among them. The scan found none.
- Restatements were searched with `git grep` over `docs`, outside the
  handoffs and the archive, for the pinned local font set, the font
  configuration, the pinned packages as the fonts' source, and the
  digest. Beyond the passages quoted here they are: Reporting's
  `font_manifest_sha256` row, which does not change; the history mark in
  the TH-HARNESS-REQ-060 sentence; and records in Appendix J.
- No adopted document names Liberation or a deck font family; Composition
  says "the deck font" and Core 04 "the deck fonts".

Found on the way, not changed: the TH-HARNESS-REQ-060 sentence lists the
build's key inputs without the slide kit, which the build's key holds
(`tools/report-renderer/build-runtime.mjs`).

### 7.12 AL-12, variation selectors are stored and not drawn (G-3)

Drafted on 2026-12-27 by WS-3, which built the rule Q-10 chose ("Add it,
drop selectors"). Adopted the same day as drafted, with AL-1a, and
applied as Report Composition 2.10.0, committed on `main` that day.
The record is "Report builder authoring libraries AL-1a and AL-12" in
Appendix J: one paragraph in §J.1 and one row in §J.2.

Why adopted text changes. Composition REQ-RC-100 ends "Anything else is
shown as the characters typed.", REQ-RC-102 and REQ-RC-112 use the same
words for a malformed item and for a tag in a label, and §9 hands a
diagram's text to Mermaid. A variation selector is a character an
analyst's emoji picker typed. The slide kit now leaves it out of what it
draws and of the text it hands to Mermaid, and keeps it in the stored
text (F-60). Design and Reporting say nothing of how a typed character
is drawn.

Corrected on 2026-12-27, by the recheck before applying: this paragraph
first said that Core 04 did not either. Core 04 REQ-04-046d and AC-680
use the same words, "the characters typed", for HTML, Vue expressions
and Slidev components in deck text and in diagram labels. Asked how the
unit is adopted, the maintainer answered "As drafted (Recommended)", so
Core 04 is unchanged: its sentences forbid interpreting markup, which
the rule does not do, and Core 00 §2 ranks an adopted NLSpec above the
core.

The unit is one requirement, one scenario row and one version sentence.
It is a Composition minor, 2.10.0, by the reading section 7.1 gives for
AL-2: it adds a drawing rule and changes no member, route, limit or
error code. Composition 2.2.0 and 2.6.0 added drawing rules the same
way. That class is this draft's reading.

In §1, the version paragraph. Now:

> Version 2.9.0 adds three diagram types, the quadrant chart, the Sankey and the
> fishbone, with their bounds in Table 9-A and the Sankey's link color in
> REQ-RC-112; it changes no member, route or error code.

Proposed:

> Version 2.9.0 adds three diagram types, the quadrant chart, the Sankey and the
> fishbone, with their bounds in Table 9-A and the Sankey's link color in
> REQ-RC-112; it changes no member, route or error code.
> Version 2.10.0 draws text without variation selectors (REQ-RC-108): a
> deck's fonts hold one form of each character, so a selector is stored
> and not drawn; it changes no member, route or error code.

The front matter's `document_version` becomes `2.10.0`.

One new requirement in §8, placed after REQ-RC-103's paragraph and
before `**REQ-RC-104**`. The number 108 is free. Proposed:

> **REQ-RC-108**
> A character with the Unicode property `Variation_Selector` is stored as
> typed and MUST NOT be drawn. The builder and the renderer MUST draw
> slide text, and MUST hand a diagram's text to Mermaid, as the stored
> text without those characters and otherwise unchanged. Where this
> NLSpec has text shown or drawn as the characters typed, it means those
> characters without variation selectors. Saving and the limits of §13
> read the stored text.

In Table 16-A, one new row after the row of `RC-FIX-127`. Proposed:

> | `RC-FIX-128` | A slide whose text and diagram labels hold symbols, an emoji written with a variation selector, and a character no deck font holds. | It saves with its selectors, draws without them and exports; the PDF page matches the builder's drawing within 1 px. |

Notes for the reader of the draft:

- The property is the rule's whole definition: 260 characters, the 16
  selectors emoji pickers use (U+FE00 to U+FE0F), the 240 supplementary
  ones for Han variants, and four Mongolian ones. No deck font holds a
  variant form of any character, so none of them changes what the deck's
  own fonts draw. Left in, each asks the browser for a form only a font
  of the machine has (F-57), and after a character drawn as a crossed
  box each prints a second box over the next letter (F-56).
- What the unit does not cover: a zero-width joiner is drawn as typed.
  After a character drawn as a crossed box it prints the same second
  box (F-62, measured). A non-joiner, a zero-width space, a word joiner
  and a soft hyphen there print nothing. A joiner belongs to the emoji
  sequences and scripts that need it, so this draft leaves it in.
- A flowchart box whose name, not its label, holds a selector is drawn,
  and is not offered for editing as a drawing: the name Mermaid reads
  and the name in the text differ. Names are identifiers an analyst
  types by hand, so this is not expected in practice.
- The scenario's 1 px pass condition holds on a machine with its own
  emoji fonts only because the deck's last font draws a box for every
  character (Q-10). The unit states the result, not the font.
- No Design sentence changes: Design §13.2 says nothing of how a typed
  character is drawn.

### 7.13 AL-13, what the diagram frame receives (G-3, Q-12)

Drafted on 2026-12-27, after Q-12 was answered "Send by message
(Recommended)". Adopted the same day: AL-13a, and AL-13b in its second
form. Applied in the main checkout and committed on `main` that day. The
record is "Report builder authoring libraries AL-13" in Appendix J: one
paragraph in §J.1, one row in §J.2, and a later-records entry on the row
of SU-1 to SU-11 and SU-13, which adopted REQ-04-046d to REQ-04-046h.
Core 04 only: one sentence of REQ-04-046e, in two parts. WS-15 waited on
AL-13a and on nothing else of this unit.

Why adopted text changes. Core 04 REQ-04-046e says of the frame: "The
frame receives a diagram's text and returns its drawing by message."
WS-3 read that as a closed list and kept the fonts inside the frame
document (D-43). Q-12 has the builder page hand the frame its font
files, so the sentence gains them.

Read whole before drafting: Core 04 REQ-04-046a to REQ-04-046h and
AC-680 to AC-684, as committed on `main` at `a8fd2b111`; Composition
REQ-RC-112, REQ-RC-119 and REQ-RC-141, Tables 7-E and 7-F2 and the row
of `RC-AC-BUILDER-001`; the frame's script, its font reader and its
protocol. Read in part: the passages of the Appendix J records of SU-12,
SU-16 and SU-20 that name REQ-04-046e, and the page's side of the
protocol where it makes the frame and posts a request.

The sweep, made before the words below were written. Every Markdown file
under `docs` on `main` but the handoff trackers and the archive, 55
files, was searched with white space normalized for: "receives a
diagram's text", "by message", "diagram frame", "sandboxed frame",
"frame document", "frame's document", "frame's own document", a frame
and a font in one sentence, and `postMessage`. It found:

- Core 04 REQ-04-046e holds the sentence, once. No other adopted
  sentence says what the frame receives.
- The first sentence of REQ-04-046e and AC-684 name the frame's requests
  and what its script reads, not its input. The sentence "The frame's
  own document MUST NOT navigate the frame" is the only one that names
  the frame's document.
- Composition names the frame twice: REQ-RC-119, a listed icon is drawn
  from glyph data that ships with the slide kit, and one item of
  REQ-RC-141, diagrams are drawn in a sandboxed frame whose page cannot
  make network requests. Neither says what the frame receives, and
  neither changes.
- Design, the Testing Harness NLSpec, Reporting, the domain document,
  the guides and the other appendices hold none of these phrases for the
  diagram frame.
- Appendix J holds five history passages, which do not change.

Part AL-13a, the font files. In Core 04 REQ-04-046e. Now:

> The frame receives a diagram's text and returns its drawing by
> message.

Proposed:

> The frame receives the deck font files it draws with and a diagram's
> text, and returns the diagram's drawing, by message.

Part AL-13b, the members the frame already receives. Found on the way
(F-69); no build waits on it. It is offered only with AL-13a, so its
`Now` is AL-13a's sentence. Now:

> The frame receives the deck font files it draws with and a diagram's
> text, and returns the diagram's drawing, by message.

Proposed:

> The frame receives the deck font files it draws with and, for each
> diagram, its block's `block_id`, `mermaid`, `positions`, `reveals` and
> `dimmed_boxes` (Report Composition NLSpec Tables 7-E and 7-F2), and
> returns the diagram's drawing, by message.

AL-13b, second form. Found by the recheck before applying, on
2026-12-27, and offered beside the first. It names the diagram's block
and not five of its members: the sentence then bounds what enters the
frame to the fonts and that diagram's own block, and a member sent to
the frame later changes no Core 04 text. Its `Now` is AL-13a's sentence
too. Proposed:

> The frame receives the deck font files it draws with and, for each
> diagram, members of its block (Report Composition NLSpec Tables 7-E
> and 7-F2), and returns the diagram's drawing, by message.

The maintainer's step of 2026-12-27 ("adopt AL-13a (the font files),
with or without AL-13b (the members already sent)") adopts AL-13a. Asked
whether AL-13b is adopted with it, with three options (both in the short
form, both as drafted, AL-13a only), the maintainer answered "Both,
short form (Recommended)". The second form is adopted and the first is
not.

Notes for the reader of the draft:

- What AL-13a lets happen: the application page hands the frame font
  files. What stays as adopted: the frame's page starts no request, so
  it fetches no font (the requirement's first sentence); what the frame
  returns and what the page reads from its answer; and a deck's content
  causes no request (REQ-04-046d).
- Which files. "The deck font" is Composition's name for the font the
  Mermaid profile draws with (REQ-RC-112). Today that is nine of the
  builder's eleven font files (F-68). They are files of the web build,
  served under `/assets/`, the same for every deck, incident and user,
  and they hold nothing of an incident. The page makes its own faces
  from the same bytes, so the frame is handed nothing that the page does
  not read itself.
- No MUST is added. The adopted sentence states what passes between the
  page and the frame, and the draft keeps that form. The page sends the
  bytes it made its own faces from, so the draft holds no rule on where
  the files come from.
- AC-684 does not change. Its diagrams draw text. A frame that asked for
  a font fails "start no network request from the diagram frame" as
  written, and a replacement frame that was sent no font fails "the next
  diagram is drawn in a new frame".
- AL-13b's cost and gain. It names five members of Composition's tables
  in Core 04, so a member that is sent to the frame later changes Core
  04 too. With it the sentence says what passes into the frame. Read as
  a closed list, the adopted sentence has been narrower than the product
  since the builder's first commit (F-69). `marks` are drawn by the page
  and are not sent. The request's own number is part of the message, not
  of the deck.
- Core 04 carries no version and no date marks, so adoption adds none.
  No trailer changes: the requirement keeps `Verified by: AC-684`.
- On adoption: the replacement of AL-13a, and that of AL-13b if it is
  adopted too; one §J.1 record and one §J.2 row. A later-records entry
  goes on the ledger row that adopted the sentence, found when the unit
  is applied. The rows of SU-12, SU-16 and SU-20 changed other sentences
  of the requirement.
- With the build and not the adoption: the README files of the builder's
  view folder and of the slide kit, which describe the frame's fonts as
  built.

Checks made, each run before its line was written:

- Quotes. A script reads this section's quoted blocks in order, four
  when the unit was drafted and five with AL-13b's second form, and
  normalizes white space. AL-13a's `Now` occurs once in Core 04 as
  committed on `main` and once in the main checkout's working copy,
  which holds another session's pending edits to Core 04; none of those
  edits is in REQ-04-046e or AC-684. AL-13b's `Now` equals AL-13a's
  `Proposed` word for word, and occurs in no file yet.
- Words. The three `Proposed` blocks, the second form among them, hold
  none of the patterns of Design §2.1: `can`, `could`, `should`, lowercase `may`, `equivalent`,
  `allowed`, "as needed", "as appropriate", "when available" and "when
  space permits".
- The request's members were read in `diagramFrame.ts` and
  `diagramFrameProtocol.ts`, and the block's and body's member names in
  Composition Tables 7-E and 7-F2.

Recheck before applying, 2026-12-27:

- The quote and word checks were rerun and pass. The other session's
  pending edits to Core 04 are still outside REQ-04-046e and AC-684.
- It found AL-13b's second form. The first form is exact today and names
  five members of another document's tables; the second states the same
  bound without the list.
- Core 04 cites Composition's tables with "2.0.0" elsewhere (Table 9-A,
  Table 6-A) and cites REQ-RC-119, which is later than 2.0.0, with no
  version. The unit's citation names no version, because `dimmed_boxes`
  came with 2.3.0.
- The request's `blockID` is checked as a `local_id` by the frame, which
  is the type of `block_id` in Table 7-E.
- Applied by a script that took the adopted sentence from this section,
  staged Core 04 and Appendix J, and wrote them only once the working
  files still equalled the staged originals. In Core 04 only the
  sentence's words differ; the lines after it keep their layout and the
  trailer is in place. The adopted sentence stands once, the earlier
  sentence and the two forms not adopted are absent, and undoing each
  change gives the text before.
- Another session started a harness run in the main checkout while the
  script wrote. The two files are Markdown under `docs`, which no test
  or unit key reads.

### 7.14 AL-5, the stored form of slide text (G-8)

Drafted on 2026-12-28 by WS-8, which built form B of Q-1 at the
maintainer's word. Adopted the same day as drafted, at the maintainer's
word "Yes, adopt AL-5", and applied on `main` (commit `c21a987b4`)
as Report Composition 2.11.0, one sentence of Core 04 REQ-04-046d, one
clause of AC-680 and the identifier in the Deck row of Domain §11. The
record is "Report builder authoring libraries AL-5" in Appendix J: four
paragraphs in §J.1, one row in §J.2, and a later-records entry on the
row of units SU-1 to SU-11 and SU-13 for the Core 04 and Domain
passages. Below, `Now` is the text before adoption and `Proposed` the
text now in the specification.

The recheck before applying read Composition §7 and §13 whole and
searched every adopted document, white space normalized, for the
replaced words. The unit's words stood. Three adopted passages the
draft had not cited were read beside it and agree: REQ-RC-019b requires
every member of "Tables 7-A to 7-H", a range that holds the eight new
tables; REQ-RC-150 gives a limit failure its `field` and `limit`, which
the new bound of 2,000 parts uses; and REQ-RC-108's sentence on text
"shown or drawn as the characters typed" keeps REQ-RC-109, REQ-RC-112
and `RC-FIX-107` to refer to. Applying added two things that are the
applier's and not the unit's: each new table's heading rows, copied
from Table 7-F1, and the line breaks of the reworded Core 04 sentence.
The deck document identifier now stands in eleven places of
Composition: the ten it stood in, and the new version sentence.

Why adopted text changes. Composition Table 7-F1 gives a text block one
member of text, `markdown`, "in the §8 format", and REQ-RC-100 and
REQ-RC-102 define that format: marks inside the stored string decide
what is bold, a list, a badge or a strip. A character copied from an
incident record is then read as a mark (F-8). WS-8 stores what the marks
meant and keeps every character a character.

Version class, decided by the maintainer on 2026-12-28 ("Yes, use a cut
over"): a Composition minor that keeps contract major `3`, under the
pre-release cutover that Composition 2.3.0 used (F-73). The plan had
named this unit a major version. A major, with contract major `4` and a
coordinated Extensions patch, is the form not taken, so this draft
writes no Extensions text.

The unit has three parts. AL-5a is Report Composition. AL-5b is two
passages of Core 04 that restate what AL-5a replaces. AL-5c is one
glossary cell of `docs/domain.md`. They are offered together: AL-5b and
AL-5c alone would name things the adopted Composition text does not
hold.

#### AL-5a, Report Composition

In §1, the version paragraph. Now:

> Version 2.10.0 draws text without variation selectors (REQ-RC-108): a deck's
> fonts hold one form of each character, so a selector is stored and not drawn; it
> changes no member, route or error code.

Proposed:

> Version 2.10.0 draws text without variation selectors (REQ-RC-108): a deck's
> fonts hold one form of each character, so a selector is stored and not drawn; it
> changes no member, route or error code.
> Version 2.11.0 stores a text block's content as paragraphs, code blocks,
> lists and strips whose text members hold characters only (Tables 7-F1 to
> 7-F1h, REQ-RC-100, REQ-RC-102 and REQ-RC-109), in the deck document
> `cartulary.report_composition.v3`. Contract major `3` had still not been
> released, so the new form replaces the `markdown` member under a
> pre-release cutover: a deck stored as v2 is not a supported input, and
> nothing converts or removes one, because no deployment holds a deck. It
> changes no route or error code.

The front matter's `document_version` becomes the next minor, `2.11.0`
as the file stands; the apply script reads the number from the file.

The document identifier. Each of the ten occurrences of
`cartulary.report_composition.v2` becomes
`cartulary.report_composition.v3`: in REQ-RC-001, REQ-RC-013, Table 4-A,
Table 4-B, Table 6-B (the type and the default), Table 6-C, Table 6-G,
REQ-RC-036 and Table 7-A. REQ-RC-036 stands for them. Now:

> The deck document schema identifier MUST be `cartulary.report_composition.v2`.

Proposed:

> The deck document schema identifier MUST be `cartulary.report_composition.v3`.

In Table 4-C, one new row after the row of `block_text`. Proposed:

> | `inline_text` | A `block_text` of at least 1 scalar value without LF: one line of characters. HT is valid. |

In §7, REQ-RC-037. Now:

> The deck document and each of its objects MUST contain exactly the members of
> Tables 7-A to 7-H. Unknown members are invalid. All members are required. A
> member is `null` only where its table says it is nullable.

Proposed:

> The deck document and each of its objects MUST contain exactly the members of
> Tables 7-A to 7-H. Unknown members are invalid. All members are required. A
> member is `null` only where its table says it is nullable. A text node and an
> inline item are read by `kind`: the object MUST contain exactly the members of
> the table of its `kind` (Tables 7-F1a to 7-F1h), and any other `kind` is
> invalid.

In Table 7-F1, the first row. Now:

> | `markdown` | `block_text` | No | 0 to 5,000 scalar values in the §8 format. |

Proposed:

> | `content` | array of text nodes | No | 0 or more nodes, drawn top to bottom. A node is a paragraph, a code block, a list or a strip, by its `kind` (Tables 7-F1a, 7-F1b, 7-F1c and 7-F1e). Table 13-A bounds the content, and a failure of either bound names `content`. |

Eight new tables, placed after Table 7-F1 and before Table 7-F2, each
with the heading row and the alignment row of Table 7-F1. Proposed:

> **Table 7-F1a. Paragraph**
>
> | `kind` | string | No | Exact `paragraph`. |
> | `lines` | array of lines | No | 1 or more lines, drawn with a line break between them. A line is an array of 1 or more inline items (Tables 7-F1g and 7-F1h). |
>
> **Table 7-F1b. Code Block**
>
> | `kind` | string | No | Exact `code`. |
> | `text` | `block_text` | No | 0 or more scalar values, drawn in the mono face with its line ends and spaces kept. |
>
> **Table 7-F1c. List**
>
> | `kind` | string | No | Exact `list`. |
> | `ordered` | boolean | No | True for a numbered list, false for a bulleted one. |
> | `items` | array of Table 7-F1d | No | 1 or more items, top to bottom. |
>
> **Table 7-F1d. List Item**
>
> | `marker` | string | No | In a numbered list, an `inline_text` of 1 to 16 scalar values that is drawn before the item, such as `3.`. In a bulleted list, exactly `""`. |
> | `content` | array of inline items | No | 0 or more inline items (Tables 7-F1g and 7-F1h). |
>
> **Table 7-F1e. Strip**
>
> | `kind` | string | No | Exact `strip`. |
> | `segments` | array of Table 7-F1f | No | 1 or more segments, left to right. |
>
> **Table 7-F1f. Strip Segment**
>
> | `text` | `inline_text` | No | 1 to 200 scalar values. |
> | `color` | `color` | No | The segment's color. |
>
> **Table 7-F1g. Run**
>
> | `kind` | string | No | `plain`, `bold`, `italic` or `code`. |
> | `text` | `inline_text` | No | The run's characters. |
>
> **Table 7-F1h. Badge Or Swatch**
>
> | `kind` | string | No | `badge` or `swatch`. |
> | `text` | `inline_text` | No | 1 to 200 scalar values. |
> | `color` | `color` | No | Its color. |

In §8, REQ-RC-100. Now:

> Text blocks use a small part of Markdown: paragraphs separated by an empty line,
> `**bold**`, `*italic*`, `` `inline code` ``, fenced code blocks between lines of
> three backticks, bulleted lists of lines that start with `- `, numbered lists of
> lines that start with a number, `.` and a space, and line breaks inside a
> paragraph. Anything else is shown as the characters typed.

Proposed:

> A text block's `content` is drawn top to bottom. A paragraph draws its lines
> with a line break between them. A code block draws its `text` in the mono
> face, with its line ends and spaces kept. A list draws each item after a
> bullet, or in a numbered list after the item's `marker`. A strip draws its
> segments as equal parts of one row, such as a row of dates. A run draws its
> `text` plain, bold, italic or as inline code, by its `kind`. Every `text` and
> `marker` holds characters only: no character in one is read as a mark, as a
> format or as the end of its member.

In §8, REQ-RC-102, whole: its opening sentence, its list and its closing
paragraph. Now:

> Three inline items are recognized, each with a `color` from Table 4-C:
>
> - `:badge[label]{.color}` draws a badge: round when the label has one or two
>   scalar values, a tag otherwise. A list item that starts with a badge hangs it
>   in the margin.
> - `:swatch[words]{.color}` draws a color sample followed by its words, for a key.
> - A line made only of `:seg[words]{.color}` items, separated by spaces, draws a
>   strip of equal segments, such as a row of dates.
>
> The bracketed text is 1 to 200 scalar values without `]` or LF. An item with an
> unknown color or a malformed form is shown as the characters typed.

Proposed:

> A badge, a swatch and a strip segment each hold a `text` and a `color` from
> Table 4-C. A badge is drawn round when its `text` has one or two scalar
> values, and as a tag otherwise. A badge that is the first inline item of a
> list item hangs in the margin, in place of the bullet or the marker. A swatch
> draws a color sample followed by its `text`, for a key.

One new requirement in §8, placed after REQ-RC-102's paragraph and
before `**REQ-RC-103**`. The number 109 is free. Proposed:

> **REQ-RC-109**
> The builder's text field shows a text block's content as text and reads what
> the analyst types there into content: paragraphs separated by an empty line,
> `**bold**`, `*italic*`, `` `inline code` ``, a code block between lines of
> three backticks, a bulleted list of lines that start with `- `, a numbered
> list of lines that start with a number of at most 15 digits, `.` and a space,
> and line breaks inside a paragraph. `:badge[label]{.color}` reads as a badge
> and `:swatch[words]{.color}` as a swatch, and a line made only of
> `:seg[words]{.color}` items, separated by spaces, reads as a strip; the
> bracketed text is 1 to 200 scalar values without `]` or LF. Anything else,
> an item with an unknown color or a malformed form among it, is read as the
> characters typed. An edit in the field stores the content read from the
> field's whole text. These forms belong to that field alone: the server and
> the slide kit read no form out of a stored character.

In §8, REQ-RC-105. Now:

> The builder MAY copy text from the incident into a deck. A copy is ordinary deck
> text: it MUST NOT change when the record changes.

Proposed:

> The builder MAY copy text from the incident into a deck. A copy is ordinary deck
> text: it MUST NOT change when the record changes. The builder MUST store the
> record's characters as characters: none is read as a form of REQ-RC-109.

In Table 13-A, one row. Now:

> | Text block | 5,000 scalar values |

Proposed:

> | Text block | 5,000 scalar values over every `text` and `marker`; 2,000 parts, counting each node, line, list item, strip segment and inline item |

In Table 16-A, one new row after the row of `RC-FIX-128`. Proposed:

> | `RC-FIX-129` | A record whose text holds `*`, backticks, `- ` at a line start and `:badge[x]{.red}`, copied into a text block; and documents whose text content breaks each rule of Tables 7-F1 to 7-F1h and each text bound of Table 13-A. | The copy is stored and drawn as its characters; each such document is refused, naming the member. |

#### AL-5b, Core 04

In REQ-04-046d, one sentence. Now:

> Report Composition NLSpec 2.0.0 §8 defines the small Markdown subset that is
> interpreted; a web address in deck text is shown as text, not as a link.

Proposed:

> Report Composition NLSpec 2.0.0 §8 defines the content a text block stores,
> whose text members hold characters only, and the forms the builder's text
> field reads from typing; a web address in deck text is shown as text, not as a
> link.

In AC-680, one clause. Now:

> the contents of `:badge`, `:swatch` and `:seg` items,

Proposed:

> the text of badges, swatches and strip segments,

#### AL-5c, the domain glossary

In `docs/domain.md` §11, the row of "Deck" names the identifier among
its technical names. Now:

> `composition_id`, `draft_version`, `cartulary.report_composition.v2`, `/report-compositions`

Proposed:

> `composition_id`, `draft_version`, `cartulary.report_composition.v3`, `/report-compositions`

Notes for the reader of the draft:

- REQ-RC-109 keeps the typed forms as the text field's way in, until
  visual text editing (G-10, AL-7) replaces that field. Its sentence "An
  edit in the field stores the content read from the field's whole text"
  states a known edge and does not hide it: text copied from a record is
  stored and drawn as its characters, but when an analyst then edits
  that block in the field, the field shows those characters and reads
  them with the rest, so a copied `*` pair becomes italic at that edit
  (K-50).
- What the unit leaves as adopted: REQ-RC-101, REQ-RC-103, REQ-RC-104,
  REQ-RC-106 and REQ-RC-108, whose words hold for stored characters, and
  `RC-FIX-107`, whose text is "Shown as typed";
  Table 16-B, where `RC-AC-TEXT-001` stands; the two route schema
  identifiers of Table 4-B, which the cutover does not move; the
  sentence of REQ-RC-143 that a key "lists each event on its own
  numbered line", which a numbered list item still is; and the 2.3.0
  sentence of §1, which is history.
- No Design sentence changes. Design §13.2 says of slide text only that
  "Text blocks, slide titles, and speaker notes MUST be edited in
  place, with no edit dialog", and names no form.
- Core 04 otherwise stands: REQ-04-046d's rule that HTML, Vue
  expressions and Slidev components are "shown as the characters typed
  and never interpreted" holds for stored characters, and the sentences
  on the typing measurement (`perf.report_builder_typing_ack.v1`) and
  on the 60-slide fixture name a text block and no form.
- Every other document cites this one as "Report Composition NLSpec
  2.0.0", and no version from 2.1.0 to 2.10.0 changed a citation. This
  unit leaves them too, AL-5b's sentence among them.
- The analyst guide describes the product as built and changed with
  WS-8, not with this unit.

### 7.15 AL-14, how a static file of the packaged browser build is answered (G-3, Q-13)

Drafted on 2026-12-28, after Q-13 was answered "Ask before each use
(Recommended)". Adopted the same day as drafted, in both parts. The
maintainer's step was "WS-S: adopt AL-14a (static file answers), with
or without AL-14b (the root document)", and the answer to whether
AL-14b goes with it was "Both parts (Recommended)". It was applied in
the main checkout and committed on `main` that day, as Core 01
REQ-01-722 in §1 and Core 04 AC-703 at the end of §9.1A. The record is
"Report builder authoring libraries AL-14" in Appendix J: six
paragraphs in §J.1 and one row in §J.2, with no later-records entry,
because the unit replaces no adopted sentence. AL-14a is one new
requirement in Core 01 §1 and its criterion in Core 04 §9.1A. AL-14b is
one paragraph more on the application's root document and one sentence
more in the criterion, found while the unit was drafted. WS-16 builds
both; the product does not meet REQ-01-722 until then. Below, `After`
is the adopted text that the new text follows, and `Proposed` is the
text now in the specification, in which the numbers stand as the draft
had them.

Why adopted text changes. No adopted sentence says how a browser keeps
or checks a file of the web build (F-77). The server sends each one
with one fixed date and no caching direction, so a browser treats a
file with a fixed name as current for years (F-71). Q-13 chose a check
before each use, with the file's digest as the validator.

Read whole before drafting: Core 01 §1 and REQ-01-707; Core 04
REQ-04-046e, REQ-04-056, REQ-04-078, REQ-04-112, AC-404, AC-658 and
AC-684, and the opening of §9.1A; Extensions EXT-REQ-220; in the server,
`registerAssets` and the root document's handler in
`internal/platform/httpapi/httpapi.go`, the admission gate's wrapper,
the server's test of the static file handler, and how
`internal/platform/httpapi/webassets/webassets.go` loads a build and
checks every file against its manifest row. Read in part: the embedding
tool, for the lines that set an archive entry's time, and the web
build's configuration, for the files it gives fixed names.

The sweep, made before the words below were written. A script searched
every tracked Markdown file under `docs` but the handoff trackers, the
archive, the research notes and the UI digest, 37 files, with white
space normalized, for `Cache-Control`, `no-cache`, a bare `no-store`,
`ETag`, `Last-Modified`, `If-None-Match`, `If-Modified-Since`, `304`,
a static file or asset, a browser asset, the packaged browser build,
the asset-set manifest, "pages and assets", a kept copy and a browser
or HTTP cache. It found:

- Caching headers and validators are adopted only for API routes and
  downloads. Core 01 REQ-01-144B and REQ-01-151.1 and Extensions
  EXT-REQ-212 require `no-store` and forbid an entity tag and `304` on
  their routes. Eleven further passages require `no-store` on a
  streamed attachment or download: six in Core 01, three in Core 04,
  one in Composition and one in Reporting. None of these routes serves
  a static file.
- Core 01 REQ-01-685 gives the bundle download "the quoted
  `sha256:<digest>` ETag". It is the one entity tag the adopted text
  defines, and this unit uses its form.
- `Last-Modified`, `If-Modified-Since` and `no-cache` as an HTTP
  direction occur in no adopted document. The Testing Harness NLSpec
  holds `--no-cache` five times, each time as a flag of its build
  producer.
- Core 01 §1 holds the rule that the application serves its own
  browser files, in a paragraph without an identifier, after
  REQ-01-003. Core 04 REQ-04-112 repeats it for a stand-up package.
  Neither says how a file is answered.
- Core 01 REQ-01-707 says "The web application's pages and assets and
  the health and readiness endpoints are outside it.", where "it" is
  the public HTTP surface, every path under `/api`. So the rule below
  adds no operation and uses no error envelope.
- Extensions EXT-REQ-220 defines the client asset-set manifest: a row
  with `logical_path`, `byte_length` and `sha256` for "every immutable
  regular file that the packaged application can serve through its
  static browser-asset mapping". It says a "browser-bootstrap response"
  is not a static asset. It says nothing of how a file is answered and
  does not change. Seven other Extensions requirements name the
  browser assets, the packaged build or the manifest, for packaging,
  startup order, limits and integrity: EXT-REQ-016, EXT-REQ-054,
  EXT-REQ-146, EXT-REQ-168, EXT-REQ-179, EXT-REQ-184 and EXT-REQ-211.
- Network Flow NF-REQ-199 and NF-REQ-212, and one passage before its
  first requirement, say that a release installs or publishes the
  server and the browser assets together. They are the adopted
  sentences nearest this unit, and none says how a browser comes to
  hold the new files. NF-REQ-006b lists the manifest's schema
  identifier.
- The Testing Harness NLSpec and one guide say "packaged browser" of
  the test browser, not of the web build.
- Composition RC-AC-SOURCE-001 and Core 04 AC-441 use "kept copy" and
  "browser cache" for a deck's copied record text and for
  administrative access. Neither is about a file of the web build.
- Design, the domain document, Appendix J and the other appendices
  hold none of these phrases.

#### AL-14a, the answer for a static file

One new requirement in Core 01 §1, placed after the paragraph quoted
here and before the sentence "Microservice decomposition is out of
scope for current conformance." The paragraph does not change. After:

> For packaged deployments, the browser-facing UI responsibility in
> REQ-01-002 MUST be satisfied by browser assets packaged with and
> served by the application deployable. A production or package runtime
> MUST NOT require a development frontend server, Vite runtime,
> frontend source-tree checkout, `apps/web` runtime path,
> `node_modules` runtime path, or a separate browser-UI deployable.

The number 722 is the next free one in Core 01 today; the number is
read from the file at adoption. Proposed:

> **REQ-01-722 — Answers for static files of the packaged browser build**
> A static file here is a file with a row in the packaged browser
> build's client asset-set manifest (Extensions EXT-REQ-220). Every
> `2xx` and `304` response for a static file MUST carry `ETag` with the
> quoted value `sha256:<digest>`, where `<digest>` is the `sha256` of
> the file's row, and `Cache-Control: no-cache`, and MUST NOT carry
> `Last-Modified`. A `GET` or `HEAD` request whose `If-None-Match`
> matches that entity tag (RFC 9110 §13.1.2) MUST receive `304` with no
> body in place of the file. A request without such a match MUST NOT
> receive `304`, and `If-Modified-Since` MUST NOT be evaluated: a date
> does not tell one build's file from another's. The purpose: a browser
> asks the server before it reuses a copy it stored under these
> headers, and receives the file when its copy is another build's.
> Profiles: base
> Verified by: AC-703

One new criterion in Core 04 §9.1A, placed at the end of that section,
after AC-658, whose last sentence is quoted here, and before the
heading of §9.1B. AC-658 does not change. After:

> SHA-1 runs only in the WebSocket opening handshake, and no
> reachable security operation uses MD5.

The number 703 is the next free one in Core 04 today; the number is
read from the file at adoption. Proposed:

> - **AC-703**: For a static file of the packaged browser build, `GET`
>   and `HEAD` answer `200` with `ETag` equal to the quoted `sha256:`
>   digest of the file's row in the client asset-set manifest,
>   `Cache-Control: no-cache` and no `Last-Modified`. The same request
>   with that entity tag in `If-None-Match` answers `304` with the same
>   two headers and no body. With another digest's entity tag in
>   `If-None-Match`, and with `If-Modified-Since` alone at any date,
>   `GET` answers `200` with the file.
>   - Claim: `base`

#### AL-14b, the root document

Found on the way; no build waits on it. It is offered only with
AL-14a, as one paragraph of the new requirement, placed after its
sentence quoted here and before its `Profiles` line. After:

> The purpose: a browser asks the server before it reuses a copy it
> stored under these headers, and receives the file when its copy is
> another build's.

Proposed:

> The browser-bootstrap response of Extensions EXT-REQ-220, which the
> application answers at `/`, is not a static file. Every `200`
> response that carries it MUST carry `Cache-Control: no-cache`, so
> that a browser asks at each load for the document that names the
> current build's files.

With it the criterion of AL-14a gains one sentence at its end, before
its `Claim` line. After:

> With another digest's entity tag in `If-None-Match`, and with
> `If-Modified-Since` alone at any date, `GET` answers `200` with the
> file.

Proposed:

> `GET /` answers `200` with `Cache-Control: no-cache`.

Notes for the reader of the draft:

- What a browser does under AL-14a. It stores a file with its entity
  tag and asks before each reuse. An unchanged file costs one request
  that is answered without a body; a changed one arrives whole.
  Opening the application asks about 16 files and the builder about 12
  more (F-77). The time is not measured (K-54).
- A limit this rule does not close (F-78). A copy that a browser
  stored before a build with this rule carries no entity tag and the
  fixed date, and the browser does not ask about it while it counts
  the copy as current. No server rule reaches it. When such a browser
  does ask, it sends the date alone, and the requirement's fourth
  sentence gives it the file; today that request is answered `304` by
  every build (F-71). So the rule belongs in the first released build that holds
  the builder. `fonts.css` and the application's own font files are
  older than the builder; whether a released build already serves them
  is the maintainer's to say (K-55).
- Why the date goes. The embedding tool gives every entry of the
  build's archive one fixed time, and the server passes it on as
  `Last-Modified`. No adopted sentence and no test reads a static
  file's date. The archive keeps its entry time; the server stops
  sending it.
- Which answers the rule covers. The `2xx` and `304` answers for a
  file with a manifest row; "in place of the file" keeps the `304`
  sentence to a request the server would answer with the file. It
  leaves as they are: the `503` of a closed admission gate, which the
  server gives for a static file's address too; the `404` for an
  address without a row; and the redirect of an address that is not in
  clean form. What the server
  answers for a directory's address under `/assets/` was not examined.
- One rule for every file. A file whose name carries a digest is
  checked too (D-62). Marking such a file as never changing needs the
  build to say which files those are.
- The diagram frame. Its document is a static file, so it gets the
  entity tag and the direction. The server adds the frame's two
  security headers before it answers, so a `304` carries them as a
  `200` does; this draft read that in the handler and did not run it.
  The requirement does not state it: Core 04 REQ-04-046e binds what the
  frame's page is able to do under any answer, and WS-16's pass
  criteria hold the two headers on both answers.
- AL-14b's reason, cost and effect on D-62. The root document names
  the build's scripts by digest, so an upgrade reaches a browser only
  through a current root document. Today it is answered with no
  validator and no caching direction; this draft read that in the
  handler and in the `net/http` source of the pinned Go and did not
  observe it.
  Browsers fetch such a document at every load by their own rule, and
  no adopted sentence or header says so. The paragraph makes it a
  stated direction. The cost is one header. D-62 said the root
  document stays as it is; with AL-14b it gains this one header and
  still no validator.
- Why Core 01 §1. It holds the rule that the application serves its
  own browser files, which Extensions EXT-REQ-220 calls "the current
  Core 01 packaged-browser boundary", and Core 01 holds the order in
  which a request is admitted (REQ-01-707). Two other homes were weighed.
  Core 04 REQ-04-046e is about the diagram frame alone. Extensions
  EXT-REQ-220 defines the manifest, and a sentence there is an
  Extensions version step with its pin in Network Flow.
- Why Core 04 §9.1A. AC-404, the criterion of REQ-01-001 to
  REQ-01-003, opens that section, whose criteria "provide direct
  runtime-family verification for substantive base-profile behavior".
- Trailer and Appendix F. The requirement is declared with its
  trailer, `Profiles: base` and `Verified by:` its criterion. The
  criterion carries a `Claim` line and no other, as every Core 04
  criterion does. `make lint-markdown` writes the Appendix F rows from
  the trailer; they are not written by hand.
- Core 01 and Core 04 carry no version and no date marks, so adoption
  adds none.
- On adoption: the requirement and the criterion of AL-14a, with their
  numbers read from the files, and AL-14b's paragraph and sentence if
  it is adopted too; one §J.1 record and one §J.2 row. No
  later-records entry: the unit replaces no adopted sentence.
- With the build and not the adoption: the server's handler and its
  tests.

Checks made, each run before its line was written:

- Quotes. A script reads this section's eight quoted blocks in order
  and normalizes white space. Each of AL-14a's two `After` quotes
  occurs once in its file, as committed on `main` at `3c813008d` and in
  the main checkout's working copy, which holds another session's
  pending edits to Core 01 and Core 04. Only the quoted paragraph
  stands between REQ-01-003's trailer and the sentence on microservice
  decomposition, and only AC-658's `Claim` line between its last
  sentence and the heading of §9.1B. Each of AL-14b's two `After`
  quotes is one sentence of AL-14a's proposed block. None of the four
  proposed blocks stands in a specification file.
- Numbers. In both copies the highest Core 01 requirement is
  REQ-01-721 and the highest Core 04 criterion is AC-702.
- Words. The four proposed blocks hold none of the patterns of Design
  §2.1: `can`, `could`, `should`, lowercase `may`, `equivalent`,
  `allowed`, "as needed", "as appropriate", "when available" and "when
  space permits".
- Citations. Each sentence this section quotes from Extensions
  EXT-REQ-220, Core 01 REQ-01-685 and REQ-01-707 and the opening of
  Core 04 §9.1A occurs once in its document.
- Counts. The same script counts the `no-store` passages of the sweep
  (eight in Core 01, two of them the route rules; three in Core 04;
  one each in Composition and Reporting), the five `--no-cache` flags
  of the Testing Harness NLSpec, and no `Last-Modified` or
  `If-Modified-Since` in an adopted document.
- Other threads. The handoff trackers in the main checkout were
  searched for an entity tag, a static file and the server's handler.
  Three others hold such words, for the bundle download, the object
  store and the frame's security headers; none plans how a static file
  is answered.
- Not run. No request was sent to a server for this draft. What the
  server answers today comes from F-71's runs and from reading the
  handler.

On adoption (2026-12-28):

- Recheck before the question. The checks above ran again, on `main` at
  `47703a6f0` and on the main checkout's working copy, and passed.
  Read beside the unit and not read for the draft: Core 04 REQ-04-145,
  REQ-04-146 and REQ-04-146a on the process gate, Core 01 REQ-01-702,
  and the opening of Core 04 §9.0, by which a criterion needs only its
  `Claim` line. None changed a word. RFC 9110 §13.1.2 was read at the
  RFC editor's page through a fetch: it is the section on
  `If-None-Match`, and its comparison of entity tags is the weak one.
  `AC-702` and `REQ-01-721`, the newest numbers before this unit, occur
  in no tracked file outside `docs`: the newest criteria have no entry
  in a typed contract, and this unit adds none.
- Found on that recheck and not said in the adoption question. The
  application's fonts are declared with `font-display: swap`
  (`apps/web/public/assets/fonts/fonts.css`). With a check before each
  use, text can show in a fallback face until the answer for a font
  arrives. It is not observed. K-54 names it and WS-16 looks for it.
  Design holds no rule on the loading of the application's fonts, and
  by their names none of the 49 timed scenarios of Core 04 measures the
  opening of the application; the one that names the builder starts
  with a slide's text already in edit.
- Applied by a script that takes the four proposed blocks from this
  section and the two numbers from the files. It staged the results
  over copies first. Each inserted block occurs once in its file, the
  requirement ends with its trailer, the criterion is followed by the
  heading of §9.1B, and undoing the insertions gives each file as it
  was, the other session's pending lines included. The three files in
  the main checkout equal the staged results.
- Lint. A trial in the worktree, reverted afterwards, gave one
  requirement, one criterion and one pair more than the committed text,
  with no finding. In the main checkout `make lint-markdown` counted
  1644 requirements, 710 criteria and 11673 pairs before the unit and
  1645, 711 and 11674 after it, with no finding. It wrote ten lines of
  Appendix F and changed no other file: the new row of REQ-01-722 in
  §F.4, the new row of AC-703 and the row of AC-231 in §F.5, and the
  seven claim rows of §F.6.
- Layout. AL-14b's sentence stands on a line of its own at the end of
  AC-703's text, before the `Claim` line.
- Not done at adoption. No server or browser was run. The server
  still sends the fixed date and no entity tag. The text was committed
  later the same day (section 12).

### 7.16 AL-15, the protocols and idle connections of application listeners (K-54)

Drafted on 2026-12-28, after K-54 was answered "Examine HTTP/2
(Recommended)" (D-65), and adopted the same day in both parts as Core
04 REQ-04-177 and AC-704, with the three passages under "The form
adopted on 2026-12-28" in place of the draft's (D-69). The rest of
this section is the draft as it was offered. AL-15a is one new
requirement in Core 04 §12.3.5 and its criterion in §9.1A: what an
application listener offers, and when it ends an HTTP/2 connection
that carries no request. AL-15b is one paragraph more, for HTTP/1.1,
and one sentence more in the criterion. It was found while the unit
was drafted and is offered only with AL-15a. WS-17 builds what is
adopted and is not started. Below, `After` is adopted text that the new
text follows and that does not change, and `Proposed` is the offered
text. Words outside those quotes are notes and are not offered.

Why adopted text changes. No adopted sentence names the HTTP version
an application listener speaks, or says how long it keeps a connection
that carries no request (the sweep below). The product speaks HTTP/1.1
only (F-84), which is why the check before each use costs a returning
browser six connections of three round trips each (F-85). An offer of
HTTP/2 alone would bring K-59: the listener's one time limit does not
apply to an HTTP/2 connection (F-86).

Read before drafting. Whole: Core 04 §12.3.5, REQ-04-146a and AC-604.
In part: Core 04 REQ-04-163, for its first four paragraphs and the
network transport row of its table, the denial-of-service row of §4.4,
the head of the resource-limit registry in §12.3.1, and the end of
AC-703; in the server, the options, the construction and the defaults
of `internal/platform/httpruntime/runtime.go`, `TLSClient` and
`TLSServer` in `internal/platform/cryptography/tls.go`, and `Accept`
in `internal/platform/ws/ws.go`; in the pinned Go 1.27.5, the
server's choice of protocols, its wait between two HTTP/1.1 requests
and its timeout helpers in `net/http/server.go`, and in
`net/http/internal/http2/server.go` the timers set when a connection
starts, the idle, settings and shutdown messages of its loop, and what
a stream's opening and closing do to the idle timer.

The sweep, made before the words below were written. A script searched
every tracked Markdown file under `docs` but the handoff trackers, the
archive, the research notes and the UI digest, 37 files, with white
space normalized. It found:

- For `HTTP/2`, `HTTP/1.1`, a quoted `h2`, `ALPN`, an application-layer
  protocol, protocol negotiation, an HTTP version, `HTTP/3` and `QUIC`:
  two passages, neither about a listener. Core 01 REQ-01-277A says of
  the collaboration WebSocket that "the protocol negotiates no
  subprotocol". Core 04 REQ-04-153 says of PostgreSQL connections that
  the contract "does not expose driver tuning or protocol negotiation
  as application configuration".
- For a header timeout, a slow client or request, an idle connection or
  timeout, keep-alive, a connection limit or timeout, concurrent
  connections or streams, and a request header near a time: one
  passage, in Appendix E, on the 30-minute idle limit of a session. No
  adopted sentence limits a connection.
- For `TLS 1.3`: five passages. Core 04 holds three: the transport row
  of REQ-04-163's table, AC-658 and REQ-04-153. The OpenTelemetry
  NLSpec applies "Core 04 §1.3's TLS 1.3 policy" to its exporter. The
  Testing Harness NLSpec says "application-facing listeners MUST
  require TLS 1.3". None names an application protocol.
- For a session ticket, session resumption, `0-RTT` and early data:
  nothing.
- For `network.protocol`: the OpenTelemetry NLSpec admits
  `network.protocol.name` and `network.protocol.version` among its HTTP
  attributes, the second as "Protocol version only". No file under
  `internal` emits either, so the offer changes no telemetry.
- Core 04 §12.3.5 holds the rule this unit extends, in a paragraph
  without an identifier after REQ-04-110: "Application network
  listeners, including inherited network listeners and the
  proxy-to-application hop, MUST use the TLS policy in REQ-04-163."
- Core 04 REQ-04-146a says that at a stop request "the process stops
  admitting new HTTP connections and WebSocket upgrades". It does not
  change; the fourth note below says what was run.
- Core 04 AC-658 says "SHA-1 runs only in the WebSocket opening
  handshake". That is the handshake of HTTP/1.1, and it keeps holding
  because the unit keeps the WebSocket there.

#### AL-15a, the offer and the idle limit of HTTP/2

One new requirement in Core 04 §12.3.5, placed after the paragraph
whose last sentence is quoted here and before the paragraph that
begins "The Ubuntu guest and application image use the system PEM
bundle". The paragraph does not change. After:

> Private-key PEM is secret material and follows ordinary secret
> redaction.

The number 177 is the next free one in Core 04 today; the number is
read from the file at adoption. Proposed:

> **REQ-04-177 — Protocols and idle connections of application listeners**
> An application network listener MUST offer `h2` and `http/1.1`, in
> that order, through TLS application-layer protocol negotiation
> (RFC 7301). It MUST serve HTTP/2 (RFC 9113) on a connection that
> selects `h2`, and HTTP/1.1 on a connection that selects `http/1.1`
> or negotiates no protocol. A WebSocket opens over HTTP/1.1 only: the
> listener's HTTP/2 settings MUST NOT announce the extended CONNECT
> protocol (RFC 8441). On an HTTP/2 connection a request is open from
> the end of its header block until its response ends. When an HTTP/2
> connection has had no open request for 120 seconds, counted from the
> client's connection preface or from the end of its last open
> request, the listener MUST send `GOAWAY` with `NO_ERROR` and close
> the connection. A connection that selects `h2` and sends no
> connection preface MUST be closed within 120 seconds of its
> acceptance. The limit MUST NOT end an open request or an open
> WebSocket.
> Profiles: base
> Verified by: AC-704

One new criterion in Core 04 §9.1A, placed at the end of that section,
after AC-703, whose last two sentences are quoted here, and before the
heading of §9.1B. AC-703 does not change. After:

> `GET` answers `200` with the file.
> `GET /` answers `200` with `Cache-Control: no-cache`.

The number 704 is the next free one in Core 04 today; the number is
read from the file at adoption. Proposed:

> - **AC-704**: An application listener's handshake selects `h2` for a
>   client that offers `h2` and `http/1.1`, and the listener answers
>   that client over HTTP/2. A client that offers `http/1.1` alone, or
>   no protocol, is answered over HTTP/1.1. The listener's HTTP/2
>   settings do not announce the extended CONNECT protocol, and a
>   WebSocket opens over HTTP/1.1 on the same listener. An HTTP/2
>   connection that sends its preface and settings and no request, one
>   that begins a header block and never ends it, and one whose only
>   request has been answered each receive `GOAWAY` with `NO_ERROR`
>   when the idle limit of 120 seconds has passed, and are closed. A
>   request that is answered later than the limit after it began
>   completes, and a WebSocket that is silent for longer than the
>   limit stays open.
>   - Claim: `base`

#### AL-15b, the limits of HTTP/1.1

Found on the way. The listener closes an HTTP/1.1 connection whose
request header is late after five seconds today, and no adopted
sentence says so. The setting that gives HTTP/2 its idle limit is one
setting for both protocols in Go, so WS-17 also ends an idle HTTP/1.1
connection, which the product keeps without limit today (F-89). AL-15b
writes both down. It is offered only with AL-15a, as one paragraph of
the new requirement, placed after its sentence quoted here and before
its `Profiles` line. After:

> The limit MUST NOT end an open request or an open WebSocket.

Proposed:

> Over HTTP/1.1 the listener MUST close a connection whose first
> request header is not complete 5 seconds after the TLS handshake,
> and one whose later request header is not complete 5 seconds after
> its first bytes. It MUST close a connection when 120 seconds pass
> after a response without the first bytes of a further request.

With it, the criterion gains one sentence, placed after its sentence
quoted here and before its `Claim` line. After:

> A request that is answered later than the limit after it began
> completes, and a WebSocket that is silent for longer than the limit
> stays open.

Proposed:

> Over HTTP/1.1, a connection that sends nothing and one that sends
> half a request header are closed 5 seconds after the handshake, and
> a connection whose request has been answered is closed when 120
> seconds pass without a further request.

#### The form adopted on 2026-12-28

The recheck made before the unit was applied changed three passages
(F-91, F-92). The maintainer was shown them in the question whether
AL-15b is adopted with AL-15a and answered "Both parts, corrected
(Recommended)" (D-69). Every other word of both parts is adopted as
drafted above, and the three passages above that these replace are not
adopted. The last sentence of the criterion:

> A request that is answered later than the limit after it began
> completes, and a WebSocket whose client answers each ping stays open
> for longer than the limit.

AL-15b's paragraph of the requirement:

> Over HTTP/1.1 the listener MUST close a connection whose first
> request header is not complete 5 seconds after the TLS handshake.
> After a response it MUST close a connection on which no WebSocket is
> open when 120 seconds pass without the first four bytes of a further
> request, and when the header of a further request is not complete 5
> seconds after those bytes.

AL-15b's sentences of the criterion:

> Over HTTP/1.1, a connection that sends nothing and one that sends
> half a request header are closed 5 seconds after the handshake. A
> connection whose request has been answered, and on which no
> WebSocket is open, is closed when 120 seconds pass without a further
> request, and 5 seconds after it sends half the header of a further
> request.

The notes and checks below are the draft's. The second note's "every
case" was true of the draft's words; of the adopted words, the case of
a WebSocket kept open by its heartbeat for longer than the limit is
not run (F-91). The checks made when the unit was applied are in the
entry of the adoption in section 12.

#### Notes for the reader of the draft

1. The value. 120 seconds is this draft's choice, and no measurement
   fixes it. A shorter limit frees a stalled connection sooner. A
   longer one spares a user who pauses that long the three round trips
   of a new connection at the next action (F-84). At adoption the
   maintainer names another value by saying so; the two parts use the
   same number because Go has one setting.
2. What the limit closes and leaves alone was run against the
   product's `Serve` with the limit added through an overlay (F-89).
   Every case of AC-704 and of AL-15b's sentence is among those runs
   and the first run of F-86.
3. What stays with the library and is not offered. Go closes an HTTP/2
   connection that sends no preface after 10 seconds and one that
   sends the preface without settings after 2 seconds; both are fixed
   in its source, and both are inside the requirement's 120 seconds.
   It closes one second after `GOAWAY` when the client has not. It
   allows 250 requests at once on a connection, and the listener's
   settings say so. The HTTP server sets no limit of its own by
   connection or by address: a search of `internal` and `cmd` outside
   tests found only the size of the database pool.
4. Ordinary shutdown needs no new word. Run in scratch with the offer:
   a stop request while an HTTP/2 request was in flight and a second
   HTTP/2 connection was idle. The request completed, the idle
   connection received `GOAWAY` at the stop and was closed one second
   later, `Serve` returned without an error, and a new connection was
   refused. The admission gate's `503` for new work was not run.
5. Two changes come with the offer and are not in the proposed text.
   A client that offers protocols and neither `h2` nor `http/1.1` now
   fails the handshake, as RFC 7301 §3.2 requires; today the listener
   ignores the offer and serves HTTP/1.1 (both run). And a client's
   request on an idle HTTP/1.1 connection can meet the listener's
   close of it. Browsers and Go's client send such a request again on
   a new connection; under HTTP/2 `GOAWAY` names the last request the
   listener took, so nothing is lost. Not run.
6. Not covered, on either protocol, and the same as today: a request
   body that stalls after its header, a header block left unfinished
   while another request is open on the same HTTP/2 connection, and
   the number of connections. Handlers own their bodies' limits.
7. Not offered, and why. A key in the resource-limit registry
   (REQ-04-079) for the idle limit: it would change the deployment
   configuration contract for a value no operator has asked to set,
   and the header limit is a constant today. A five-second limit for
   an HTTP/2 connection that has not yet opened a request: Go has no
   setting for it, so the server would track connections itself. An
   idle limit for HTTP/2 alone: Go has one setting for both.
8. With a proxy in front of the application, the browser's protocol is
   the proxy's choice, and this requirement covers the hop from the
   proxy to the application. The gain of F-85 is for a browser that
   reaches the listener directly.
9. What WS-17 would touch, as far as read: the server side of the TLS
   policy, which gains the two names (the clients share `tlsPolicy()`
   and stay as they are), and the listener's options, which gain the
   idle limit beside the header limit. A test of AC-704 shortens the
   limit through those options, as the existing tests shorten the
   header limit, and asserts the product's value once. The browser
   rows reach the server through the preview server's proxy; what
   that offers was not read.

Checks made, each run before its line was written:

- A script read this section's eight quoted blocks, with white space
  normalized. Each `After` of AL-15a occurs once in Core 04, as
  committed on `main` and in the main checkout's working copy, where
  another session's edits are pending. Each `After` of AL-15b is the
  last sentence of AL-15a's requirement or criterion before its
  trailer.
- The numbers 177 and 704 are free in both copies. Nothing stands
  between the first anchor's paragraph and the paragraph on the system
  PEM bundle, and only AC-703's `Claim` line stands between the second
  anchor and the heading of §9.1B.
- No proposed block stands in a specification file, and the four hold
  none of Design §2.1's patterns.
- The sentences that the sweep's list quotes occur once each in the
  documents named, and the script counted the sweep's patterns again
  over the same 37 files with the results the list gives.
- Three scratch runs against the product's `Serve`, one in F-86 and
  two in F-89. Together they hold every case of AC-704 and of
  AL-15b's sentence.

### 7.17 AL-6, a code block's language (G-9)

Drafted on 2026-12-28, at the maintainer's word ("Yes continue the
plan", to the steps that named this draft), after Q-4 put colored code
first (D-79), and adopted on 2026-12-29 in parts AL-6a and AL-6b as
Report Composition 2.12.0 and Design 0.25.1, with the two passages
under "The form adopted on 2026-12-29" in place of the draft's (D-82).
AL-6c is not adopted (D-81). The rest of this section is the draft as
it was offered. `After` quotes the unchanged text a new passage follows,
`Now` the text a passage replaces, and `Proposed` the unit's own words.

Why adopted text changes. Composition Table 7-F1b gives a code block
two members, `kind` and `text`, and REQ-RC-100 draws the text in the
mono face, in one color. The deck document has no place for a
language, and no adopted sentence says how colored code is drawn (F-9).

Version class, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, the next after 2.11.0, that keeps
contract major `3` and the document identifier
`cartulary.report_composition.v3`. REQ-RC-037 makes every member
required, so a v3 document stored without `language` stops being a
supported input. Composition 2.3.0 added required members to the v2
document the same way, under a pre-release cutover, and the
maintainer's word of 2026-12-28 stands: no deck exists outside tests,
and none is converted. Not drafted: a new identifier, which would also
change the eleven places of Composition that name it, the Deck row of
the domain glossary and the names of nine fixture files.

The unit has three parts. AL-6a is Report Composition and stands
alone. AL-6b is one sentence of Design §13.2; it can be adopted with
AL-6a, without it, or not at all. AL-6c is one sentence more in
AL-6a's requirement; it is offered only with AL-6a, and only if Q-15
is answered with the library.

#### The form adopted on 2026-12-29

REQ-RC-100a, whose fourth sentence is the corrected one (F-110):

> **REQ-RC-100a**
> A code block whose `language` is not `null` draws its `text` with each token in
> the color of its kind, such as a comment, a string, a number or a keyword of
> that language. The slide kit decides the kinds and their colors. Coloring MUST
> NOT move, resize, add or drop a character: the block draws the characters that
> the same block with a `null` `language` draws, each where that block draws it.
> A color tells a token's kind and nothing else: coloring MUST NOT mark text as
> wrong, unknown or unsafe, and text the slide kit reads as no kind is drawn as
> in a block with `null`. Every element, class and color that coloring adds MUST
> come from the slide kit's own fixed sets, and none from the text. The work to
> color a block MUST grow no faster than in proportion to the number of its
> scalar values, so that no text Table 13-A admits holds up the builder or an
> export.

The last sentence but one of the result cell of `RC-FIX-130`, in place
of the draft's comparison of 5,000 scalar values with 2,500:

> Coloring one of those texts repeated sixteen times takes less than
> sixty-four times as long as coloring it once.

The same cell says "with each character where the `null` block draws
it" where the draft said "every character". Every other passage is
adopted as the draft below has it.

#### AL-6a, Report Composition

In §1, one new sentence after the sentence of version 2.11.0. After:

> pre-release cutover: a deck stored as v2 is not a supported input, and
> nothing converts or removes one, because no deployment holds a deck. It
> changes no route or error code.

Proposed:

> Version 2.12.0 lets a code block name its language (Table 7-F1b,
> REQ-RC-100a): a block whose `language` is a name of Table 4-C's
> `code_language` draws its text colored by kind of token. Contract major `3`
> had still not been released, so `language` joins the deck document
> `cartulary.report_composition.v3` under a pre-release cutover: a document
> whose code block lacks the member is not a supported input, and nothing
> converts one, because no deployment holds a deck. It changes no route or
> error code.

The front matter's `document_version` becomes the next minor, `2.12.0`
as the file stands; the apply script reads the number from the file.
The new sentence names the document identifier, so the identifier then
stands in twelve places of Composition.

In Table 4-C, one new row after the row of `inline_text`. After:

> | `inline_text` | A `block_text` of at least 1 scalar value without LF: one line of characters. HT is valid. |

Proposed:

> | `code_language` | One of `powershell`, `shell`, `kql`, `spl`, `log`, `json`, `sql`: PowerShell, a Unix shell, the Kusto Query Language, the Search Processing Language, the lines of a log, JSON and SQL. |

In Table 7-F1b, one new row after the row of `text`. After:

> | `text` | `block_text` | No | 0 or more scalar values, drawn in the mono face with its line ends and spaces kept. |

Proposed:

> | `language` | `code_language` | Yes | The language the text is colored as (REQ-RC-100a), or `null` to draw it in one color. |

In §8, one new requirement after REQ-RC-100's paragraph and before `**REQ-RC-101**`. The number 100a is free. After:

> Every `text` and
> `marker` holds characters only: no character in one is read as a mark, as a
> format or as the end of its member.

Proposed:

> **REQ-RC-100a**
> A code block whose `language` is not `null` draws its `text` with each token
> in the color of its kind, such as a comment, a string, a number or a keyword
> of that language. The slide kit decides the kinds and their colors. Coloring
> MUST NOT move or resize a character: every character of the block is drawn,
> and stands where the same block with a `null` `language` draws it. A color
> tells a token's kind and nothing else: coloring MUST NOT mark text as wrong,
> unknown or unsafe, and text the slide kit reads as no kind is drawn as in a
> block with `null`. Every element, class and color that coloring adds MUST
> come from the slide kit's own fixed sets, and none from the text. The work to
> color a block MUST grow no faster than in proportion to the number of its
> scalar values, so that no text Table 13-A admits holds up the builder or an
> export.

In §8, REQ-RC-109, one clause. Now:

> a code block between lines of
> three backticks, a bulleted list of lines that start with `- `,

Proposed:

> a code block between lines of
> three backticks, whose opening line also holds the block's `language` when it
> has one, as a name of Table 4-C's `code_language` directly after the
> backticks, a bulleted list of lines that start with `- `,

In Table 16-A, one new row after the row of `RC-FIX-129`. After:

> | `RC-FIX-129` | A record whose text holds `*`, backticks, `- ` at a line start and `:badge[x]{.red}`, copied into a text block;

Proposed:

> | `RC-FIX-130` | A code block in each language of Table 4-C's `code_language` and one with `null`; code blocks at the text bound, in each language, whose `text` is one character or one pair repeated, as one line and as many; and documents whose code block lacks `language` or holds another value. | Each block saves, draws and exports. A block with a language shows its kinds of token in colors, with every character where the `null` block draws it, and its PDF page matches the builder's drawing within 1 px. Coloring 5,000 scalar values takes less than three times as long as coloring 2,500 of the same. Each such document is refused with `composition_schema_invalid`. |

#### AL-6b, Design §13.2

In §13.2, one sentence. Now:

> Every text color of the slide theme MUST have a contrast ratio of at least 4.5:1 against the slide background, and every mark color at least 3:1.

Proposed:

> Every text color of the slide theme MUST have a contrast ratio of at least 4.5:1 against the fill the text is drawn on, which is the slide background where the slide kit draws no fill under the text, and every mark color at least 3:1 against the slide background.

Design takes a patch version for a reworded sentence, on the version
it holds at adoption.

#### AL-6c, a long line under a library's bound

Not offered since 2026-12-29: Q-15 was answered with the slide kit's own
readers (D-81), which need no line bound. The words stay as the record
of what the library would have needed.

In REQ-RC-100a as AL-6a has it, one new sentence after this one. After:

> text the slide kit reads as no kind is drawn as in a
> block with `null`.

Proposed:

> A line of more than 160 scalar values is drawn as in a block with
> `null`, and the lines before and after it keep their colors.

#### What the maintainer should know before adopting

1. Two stored names are not D-5's words. The telemetry check refuses
   one language's usual name, in any letter case, in every source file
   and built file of the browser (F-106), so the document stores `spl`
   and no label of the builder can show the longer name. `kql` is the
   draft's own choice, so that the three query languages are named
   alike; `kusto` is free to use.
2. The cutover. Once WS-9 is built, a deck saved by an earlier build,
   and an unsaved change such a build kept in a browser, is refused
   with `composition_schema_invalid`. Only test data and developers'
   browsers hold either.
3. The last sentence of REQ-RC-100a is a rule for hostile input. The
   installed library takes 23.6 s to color one line a deck may hold
   (F-107). The sentence names no tokenizer. Q-15 asks which one WS-9
   uses, and WS-9 waits on that answer; AL-6a does not.
4. AL-6c is needed only under the library. Its 160 comes from one
   grammar's measured cost and from a search that is not a proof. The
   library counts UTF-16 units and leaves a line uncolored at its
   number or above, so the build would set the number to match the
   sentence. With the slide kit's own readers no line is left
   uncolored and AL-6c is not offered.
5. The text field reads the seven names only, in lowercase, as it
   reads a color's name today. A first line of three backticks and any
   other word stays what it is today, a line of typed characters
   (`readTyped` in `slideText.ts` takes only a line of exactly three
   backticks as a fence). Other names an analyst may type, `bash` or
   `ps1`, are not read. WS-10 replaces the typing with a menu.
6. AL-6b changes a sentence that binds all slide text. Read as
   written, the adopted sentence fails text the slide kit draws today:
   a badge's white label has no contrast with the paper, and the kit's
   tests measure such text against its fill (F-108). Checked against
   the new words: the theme's four inks on the code background (5.91
   to 13.92), white on the four badge fills (6.54 to 15.39), and the
   pairs the kit's two test files hold. Not checked: every text of
   every diagram type against the fill under it. Adopting AL-6b
   before that list exists may be followed by a finding.
7. "Coloring MUST NOT move or resize a character" leaves a kind's
   weight and slant to the slide kit, as long as every character stays
   where the uncolored block draws it.
8. The unit lists no kinds and counts no colors: "The slide kit
   decides the kinds and their colors." No theme of token colors
   exists yet.

#### Notes for the reader of the draft

- What the unit leaves as adopted. REQ-RC-100: its sentence that a
  code block draws "in the mono face, with its line ends and spaces
  kept" holds for a colored block. REQ-RC-101: a token is still a text
  node. REQ-RC-108: the characters drawn are the stored ones without
  variation selectors, with a language as without. REQ-RC-142:
  coloring is drawing, not a notice on content, and REQ-RC-100a keeps
  a color from marking text as wrong. REQ-RC-037: a code block and a
  `code` run share the `kind` value and differ by place, a node or an
  inline item; only the node gains the member. Table 13-A: the text
  bound counts every `text` and `marker`, and `language` is neither.
  Table 15-A: a missing member and a name outside the list are
  `composition_schema_invalid` already. Table 16-B: `RC-AC-TEXT-001`
  and `RC-AC-BUILDER-001` stand.
- Core 04 stands. REQ-04-046d and AC-680 speak of text blocks, whose
  hostile content is shown as the characters typed; a colored block is
  that. The sentence that the server refuses "a member that Report
  Composition NLSpec 2.0.0 §7 does not define" follows §7 by itself.
  AC-693 names a fixture; whether that fixture holds a code block with
  a language was not read. G-9's own criterion measures typing beside
  a code block of the largest size.
- Design §13.2 otherwise stands. Its rule that the builder "MUST NOT
  warn about, refuse, or mark deck content" is about the builder's
  own marks; colored code is the slide kit's drawing, the same in the
  builder, in presenting and in the PDF.
- The domain glossary has no row for a text node. AL-5 added none for
  the paragraph, the list or the strip, and this draft adds none.
- Every other document cites this one as "Report Composition NLSpec
  2.0.0", and no minor changed a citation. This unit leaves them.
- The analyst guide describes the product as built and changes with
  WS-9, not with this unit. So do the module's API contract, whose
  code block holds `kind` and `text` only, and the fixtures: one of the
  eleven JSON files that name the v3 document holds a code block, and
  nine tracked files write a `code` kind, one a fixture and one
  generated.

#### Checks made, each run before its line was written

- Read whole: Composition §1, §7, §8, §13, §14 and §15, Table 4-C,
  REQ-RC-007, REQ-RC-019b, REQ-RC-141 and REQ-RC-142; Core 04
  REQ-04-046d, AC-680 and AC-693; Design §2.1's table. Read in part:
  Composition Tables 16-A and 16-B with their long rows cut, and of
  Design §13.2 the paragraphs that name a color, a contrast, text or
  the slide kit.
- A script matched each of the seven quotes of AL-6a and AL-6b, white
  space normalized: each occurs once in the text committed on `main`
  and once in the main checkout's working copy. AL-6c's quote occurs
  once in AL-6a's words. No proposed block stands in a specification
  file.
- `REQ-RC-100a`, `RC-FIX-130` and `code_language` are unused in both
  copies of Composition, and in every tracked file outside this
  tracker.
- The eight proposed blocks hold none of Design §2.1's patterns, and no
  lowercase `may`, `should` or `can`.
- Restatements: 47 documents under `docs` were searched, white space
  normalized, for seven patterns; the handoffs, the archive and the
  refactor digest were left out. Outside Composition the patterns
  occur in Appendix J's history of AL-5, in a guide's sentence on the
  application's own mono faces, and in a research report. No adopted
  sentence outside Composition restates a code block.
- Composition holds the word "contrast" nowhere and never cites
  Design, so AL-6a states no contrast.
- When drafted: Composition is 2.11.0 in both copies, with nothing
  pending in the main checkout. Design is 0.19.1 as committed and
  0.25.0 in the main checkout's working copy, where other sessions'
  adoptions are pending.
- Scratch runs: F-107's timings and the line bound, and F-108's
  contrast figures by the WCAG formula. Nothing in the project
  changed, and no dependency was added.

### 7.18 AL-7, text typed as characters and formed by commands (G-10)

Drafted on 2026-12-29, at the maintainer's word ("Continue the plan",
to steps that ended with this draft), after WS-9 reached `main`.
Adopted the same day in all three parts, on the answer "All three
parts (Recommended)", with AL-7b's sentence on 1 CSS px as D-90
rewrote it. It is applied as Report Composition 2.13.0, Design 0.26.0
and one clause of Core 04, with an Appendix J record, and was
committed on `main` the same day, in one commit with this section. The
draft below stays as the record of what was offered. `After`
quotes the unchanged text a new passage follows, `Now` the text a
passage replaces, and `Proposed` the unit's own words.

Why adopted text changes. Composition REQ-RC-109 has a text field that
"shows a text block's content as text" and reads forms out of what is
typed there: `**bold**`, a line that starts with `- `, a badge written
as `:badge[label]{.color}`. G-10 edits a text block as it is drawn,
with no field of source text, and its criterion is that a typed
character stays that character. The two cannot both hold. Core 04
REQ-04-046d restates the typed forms in one clause. Design §13.2 has
the text edited in place and says nothing of the tools that would give
it its forms (F-10).

Version class, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, the next after the version the file
holds at adoption, `2.13.0` as it stands. It changes no member, route
or error code, and the deck document is the one WS-8 and WS-9 store,
so no cutover follows and every stored deck stays valid. Design takes
a minor version for a new contract paragraph, on the version it holds
at adoption. Core 04 carries no version and no date marks.

The unit has three parts. AL-7a is Report Composition with one clause
of Core 04, and stands alone. AL-7b is one new paragraph of Design
§13.2; it is offered only with AL-7a. AL-7c lets the analyst set the
number a list starts from; it is offered only with AL-7a, and its
Design sentence only if AL-7b is adopted too.

#### AL-7a, Report Composition and one clause of Core 04

In §1, one new sentence after the sentence of version 2.12.0. After:

> whose code block lacks the member is not a supported input, and nothing
> converts one, because no deployment holds a deck. It changes no route or
> error code.

Proposed:

> Version 2.13.0 ends the forms that the builder's text field read from
> typing (REQ-RC-109): a character typed or pasted into a text block is stored
> as that character, and the builder's commands give text its forms. It changes
> no member, route or error code.

The front matter's `document_version` becomes the next minor, `2.13.0`
as the file stands; the apply script reads the number from the file.

In §8, REQ-RC-109, the whole requirement. Now:

> **REQ-RC-109**
> The builder's text field shows a text block's content as text and reads what
> the analyst types there into content: paragraphs separated by an empty line,
> `**bold**`, `*italic*`, `` `inline code` ``, a code block between lines of
> three backticks, whose opening line also holds the block's `language` when it
> has one, as a name of Table 4-C's `code_language` directly after the
> backticks, a bulleted list of lines that start with `- `, a numbered
> list of lines that start with a number of at most 15 digits, `.` and a space,
> and line breaks inside a paragraph. `:badge[label]{.color}` reads as a badge
> and `:swatch[words]{.color}` as a swatch, and a line made only of
> `:seg[words]{.color}` items, separated by spaces, reads as a strip; the
> bracketed text is 1 to 200 scalar values without `]` or LF. Anything else,
> an item with an unknown color or a malformed form among it, is read as the
> characters typed. An edit in the field stores the content read from the
> field's whole text. These forms belong to that field alone: the server and
> the slide kit read no form out of a stored character.

Proposed:

> **REQ-RC-109**
> The builder MUST NOT read a character that the analyst types or pastes into a
> text block, other than a line end, or a run of such characters, as a form of
> Tables 7-F1 to 7-F1h. What it stores of them it stores as those characters,
> in the member they were typed or pasted into: `**`, a backtick, `- ` at the
> start of a line and `:badge[x]{.red}` stay the characters typed. A line end
> is stored as LF in a code block; anywhere else it is not stored as a
> character and ends the line, the paragraph, the list item or the strip
> segment it stands in. Text copied from a text block of the builder is pasted
> into a text block with its forms, as far as the place it is pasted into takes
> them; text copied from anywhere else is pasted as its characters, without the
> formatting it had there.
>
> Forms come from the builder's commands. The builder MUST offer the analyst a
> command for each: a paragraph, a code block and its `language`, a bulleted
> list, a numbered list, a strip, the `kind` of a run, a badge, a swatch, and
> the `color` of a badge, a swatch and a strip segment. A command that gives
> text a form, changes its form or takes it away MUST keep every character of
> the `text` members it works on, other than a line end, in order, and MUST NOT
> join the text of two lines, list items or strip segments. Apart from a list's
> numbers, below, editing a text block MUST leave every character and every
> form that the analyst did not change as it was, and a text block that is
> opened for editing and left without a change MUST NOT change the deck.
>
> The builder numbers a numbered list. When the analyst makes one, or adds,
> removes or moves an item of one, the builder gives each of its items, in
> order, a `marker` of a number followed by `.`, counting up by one from the
> list's start. A list made from text that was not in a numbered list starts at
> 1. Any other list starts at the number that the `marker` of its first item
> held before the change, when that marker was 1 to 14 digits followed by `.`,
> and at 1 otherwise. The builder MUST NOT renumber a list in a case this
> paragraph does not name, so a list that continues another, such as the key of
> an event map (REQ-RC-143), keeps its numbers while its text is edited.
>
> The server and the slide kit read no form out of a stored character.

In §8, REQ-RC-105, one sentence. Now:

> The builder MUST store the
> record's characters as characters: none is read as a form of REQ-RC-109.

Proposed:

> The builder MUST store the
> record's characters as characters: none is read as a form of Tables 7-F1 to
> 7-F1h.

In Table 16-A, one new row after the row of `RC-FIX-130`. After:

> | `RC-FIX-130` | A code block in each language of Table 4-C's `code_language` and one with `null`;

Proposed:

> | `RC-FIX-131` | A text block into which the analyst types and pastes `**a**`, a backtick, `- ` at a line start and `:badge[x]{.red}`; pastes bold text copied outside the builder and bold text copied from a text block; uses each command of REQ-RC-109 on selected text and takes each form away again; adds, removes and moves an item of a numbered list whose first `marker` is `31.`, then edits the text of one item; and opens a text block for editing and leaves it unchanged. | The typed and pasted characters are stored and drawn as those characters. The outside text is stored plain and the builder's copy bold. Each command stores the form it names with every character of the selected text in order, and taking the form away leaves those characters. After each change of its items the list is numbered from 31 in order, and the edit of one item's text changes no `marker`. The unchanged block changes nothing in the deck. |

In Core 04 REQ-04-046d, one clause. Now:

> Report Composition NLSpec 2.0.0 §8
> defines the content a text block stores, whose text members hold characters
> only, and the forms the builder's text field reads from typing; a web address in
> deck text is shown as text, not as a link.

Proposed:

> Report Composition NLSpec 2.0.0 §8
> defines the content a text block stores, whose text members hold characters
> only, and has the builder store what is typed or pasted into one as
> characters and read no form from them; a web address in deck text is shown as
> text, not as a link.

#### AL-7b, Design §13.2

In §13.2, one new paragraph after the paragraph on the slide theme's contrast and before the paragraph on a diagram block's Mermaid text. After:

> Content the analyst dims (Report Composition REQ-RC-107) is exempt from these ratios; content left undimmed keeps them.

Proposed:

> Design contract. A text block in in-place edit MUST stay drawn as the owner's slide kit draws its content: starting the edit moves no character that the block draws by more than 1 CSS px, and neither does leaving it while the content holds all that the editor shows. The editor shows a paragraph, a line of a paragraph, a badge, a swatch, or a strip segment without characters, which the content does not hold, only while the caret stands in it. While a text block is in edit, the ribbon shows the text tools: Bold, Italic, Code, Bulleted list, Numbered list, Code block, Strip, Badge, and Swatch. Each is the owner's command for the form it names (Report Composition REQ-RC-109): it gives that form to the selected text, or to the whole of each line the selection touches for a list, a code block, and a strip, and takes the form away from a selection that has it. With nothing selected, Bold, Italic, and Code set the form of the text typed next. A text tool is `selected` under §12.1 while the selection has its form. With the caret in a code block the ribbon also shows the Language menu, which lists the owner's code languages (Report Composition REQ-RC-100a) and offers `No language`; with the caret in a badge, a swatch, or a strip segment, the Color menu sets its color. Moving focus to a text tool or to one of these menus, by pointer or by keyboard, does not end the edit or change its selection. Using a text tool, or choosing from one of these menus, acts on that selection and returns focus to the text. Each use is one change for Undo.

Design takes a minor version for a new contract paragraph, on the
version it holds at adoption.

#### AL-7c, the number a list starts from

Offered only with AL-7a. In REQ-RC-109 as AL-7a has it, one new sentence after this one. After:

> held before the change, when that marker was 1 to 14 digits followed by `.`,
> and at 1 otherwise.

Proposed:

> The builder MUST also offer a command that sets a list's start to a
> whole number of at most 14 digits; it then numbers the list's items from that
> number.

In Table 16-A as AL-7a has it, one new row after the row of `RC-FIX-131`. After:

> | `RC-FIX-131` | A text block into which the analyst types and pastes `**a**`,

Proposed:

> | `RC-FIX-132` | A numbered list whose start the analyst sets to 7, and to which the analyst then adds an item. | Its items are numbered from 7 in order, before and after the item is added. |

Only if AL-7b is adopted too. In the paragraph as AL-7b has it, one new sentence after this one. After:

> with the caret in a badge, a swatch, or a strip segment, the Color menu sets its color.

Proposed:

> With the caret in a numbered list the ribbon also shows `Start at`, an instance of the Text input/editor family of §12.1 that holds the number the list starts from; Enter in it sets that number (Report Composition REQ-RC-109) and returns focus to the text, and focus in it keeps the edit as focus on a text tool does.

#### What the maintainer should know before adopting

1. No typed form is left. `- ` at a line start no longer starts a
   list, and `**a**` stays five characters. That is G-10's own
   criterion, and the reason for it stands: text copied from a log or
   a record often begins with `- ` or holds `*`. WS-0's trial in jsdom
   had made a list from a typed `- `; under this draft that is not
   built. The form not drafted keeps a list from `- ` or a number
   typed at a line start, as two exceptions named in the first
   sentence of REQ-RC-109.
2. The numbers of a list stop being typed. Today the analyst types
   each number, so a list starts anywhere and its numbers need not
   follow one another (F-112). Under AL-7a the builder numbers a list
   in order, and only when its items change. A list keeps the start
   it has, so the key of an event map that continues in a second
   block keeps its numbers. Without AL-7c an analyst has no way to
   make a list that starts above 1, such as one continued from the
   slide before. With or without it, a list no longer skips or
   repeats a number.
3. A `marker` that is not a number is kept until the list's items
   change, and is then replaced: `a)`, `b)` become `1.`, `2.`. The
   builder has never made such a marker. One reaches a deck only in a
   document saved without the builder.
4. Bold and italic do not combine. A run has one `kind` (Table
   7-F1g), so Bold on italic text replaces the italic. The unit does
   not change that. A run with two kinds is a change to the stored
   document and a unit of its own.
5. Paste. Text copied outside the builder arrives as characters, and
   the bold, the lists and the colors it had in a document or on a web
   page are dropped. Text copied in a text block keeps its forms, so
   cutting and pasting a formatted paragraph inside a deck works. The
   builder knows its own copy by the form in which it wrote the
   clipboard. A page that writes the same form is taken as the
   builder's, and nothing but forms of §7 can come of it. Not drafted:
   reading bold, italic and lists out of formatting made elsewhere.
6. The library is not named and not authorized. WS-10 as planned
   builds the editor on ProseMirror: seven packages and their three
   dependencies, 215,172 bytes minified and 65,972 gzipped, all MIT
   (F-115). Q-16 asks for the authorization. Adopting this unit does
   not give it.
7. AL-7b's sentence on 1 CSS px rests on a prototype, not on the
   product. In scratch space the editor moved no character on opening
   in 138 cases, once the slide kit gives an empty list item and a
   code block's last line their room (F-116, F-117). The sentence was
   redrafted for what a document cannot hold (F-113, D-90): press
   Enter for a new paragraph and what follows moves down by a line;
   leave without typing and it moves back. Tried in Chromium alone,
   and composed text without a real input method (K-75).
8. Focus. "returns focus to the text" is a rule for the text tools
   and their two menus alone. Escape keeps its adopted results: in
   the text it leaves the edit (§8.5, row 12), in an open menu it
   closes the menu and returns focus to the menu's button (§13.2),
   and on a text tool with no menu open it does nothing (§8.5, row
   15).
9. Keys the draft does not set. It names no chord: Ctrl/Cmd+B and
   Ctrl/Cmd+I inside the text are WS-10's to bind under Core 03's
   sentence that an editor keeps "its ordinary keyboard ownership",
   and Design names none. It does not say what Tab does in the text;
   today Tab leaves the text box. It does not say what Ctrl/Cmd+Z does
   inside the text; today that key is the text box's own, and the
   header's Undo is the deck's. "Each use is one change for Undo"
   speaks of the header's Undo.
10. What changes for people and for tests when WS-10 is built: nobody
    types a form any more, the builder's tests that type one change
    how they give text its form, and the analyst guide's section on
    typed forms is rewritten (K-74). Nothing changes when the unit is
    adopted: until WS-10 the product keeps the text field, and
    `main`'s product is then behind Composition by this unit.
11. The Core 04 clause goes with AL-7a and has no choice of its own.
    Left alone it would keep naming forms that Composition, which
    ranks above it, no longer has.

#### Notes for the reader of the draft

- What the unit leaves as adopted. REQ-RC-100 to REQ-RC-102: how each
  form is drawn. REQ-RC-103: titles, notes, captions and labels stay
  plain text, edited as today. REQ-RC-105, but for its last clause,
  and REQ-RC-106. REQ-RC-108: a variation selector is stored as typed,
  which the first paragraph of the new REQ-RC-109 also gives. REQ-RC-142:
  a command marks nothing, and a tool that does not apply is no notice
  on content. REQ-RC-143: the key's numbered lines; the unit cites it.
  Tables 7-F1 to 7-F1h and Table 13-A are unchanged. `RC-FIX-107`,
  `RC-FIX-128`, `RC-FIX-129` and `RC-FIX-130` stand; none of them
  types a form. The sentence of version 2.11.0 in §1 names REQ-RC-109
  as history and stays.
- An edit that would pass a bound. The builder refuses it today with
  a message that names the bound (`deckEdits.ts`), which no adopted
  sentence asks for. The first sentence of the new REQ-RC-109 forbids
  reading a character as a form and says how a stored character is
  stored; it does not oblige the builder to store a character that a
  bound has no room for.
- Why 14 digits. A `marker` holds at most 16 scalar values (Table
  7-F1d), so a number in one has at most 15 digits. A text block
  holds at most 2,000 parts and a list item is one (Table 13-A), so a
  list has fewer than 2,000 items. A start of at most 14 digits plus
  1,999 still has at most 15 digits. A list that starts there never
  numbers itself out of the document's bounds.
- Why the unit says nothing of line ends beyond "MUST NOT join". A
  paragraph holds no empty line and a strip no empty segment, while a
  code block's text holds empty lines and a list holds empty items
  (F-113). A rule that every line end is kept would fail on the first
  code block with an empty line that is made a paragraph.
- Core 04 otherwise stands. AC-680 does not name the text field.
  AC-693 and its predicate row speak of a text block "in in-place
  edit", an editor that "is focused" and a caret "at the rendered
  text end", and fit either editor; its measurement helper reads a
  text box element and changes with WS-10.
- Design otherwise stands. The canvas paragraph's sentence that text
  blocks "MUST be edited in place, with no edit dialog" is what AL-7b
  builds on. §12.1 already says that an editor on the slide canvas is
  not an instance of its families, and that a control which switches
  a property of the selection is a toggle button with `aria-pressed`
  (D-AC-091). §3.10 gives an icon-only control its accessible name.
  §8.5 is unchanged. The unit adds no criterion row and no row of
  §14.2; AL-4 and AL-10 added none. The icons of the text tools need
  no row of §3.11 under the reading of section 7.7, which is the
  maintainer's.
- Composition never cites Design, so AL-7a names no tool, no ribbon
  and no key. Design cites Composition by requirement, as its other
  paragraphs do.
- The domain glossary has no row for the text field or for a text
  tool, and the unit adds none.
- The analyst guide describes the product as built and changes with
  WS-10, not with this unit.

#### Checks made, each run before its line was written

- Read whole: the saved drafting rules; Composition §8, REQ-RC-007,
  REQ-RC-010, REQ-RC-019b, REQ-RC-142, REQ-RC-143, REQ-RC-150 with
  Table 13-A, and Tables 7-F1 to 7-F1h; Core 04 REQ-04-046d and
  AC-680; Design §13.2, §12.6 and the table of §8.5. Read in part:
  Composition §1's version sentences and Tables 16-A and 16-B; Core
  04's AC-693 and its predicate row; Design §12.1 and §12.2, for the
  toggle rule and the rows of the `selected` and `disabled` variants;
  Core 03, for the sentence on an editor's keys and the chords it
  names.
- A script parsed this section: 6 `After`, 3 `Now` and 9 `Proposed`
  blocks. Each of the six quotes of adopted text occurs once, white
  space normalized, in the text committed on `main` and once in the
  main checkout's working copy of the same file: four in Composition,
  one in Core 04 and one in Design. Each of AL-7c's three `After`
  quotes occurs once in the unit's own proposed words. No proposed
  block stands in a specification file.
- `RC-FIX-131` and `RC-FIX-132` are unused in every tracked file
  outside this tracker, and in the main checkout's working copies of
  the three documents.
- The nine proposed blocks hold none of Design §2.1's patterns, no
  lowercase `may`, `should` or `can`, and no `MAY`.
- Restatements: 46 documents under `docs` were searched, white space
  normalized, for eleven patterns; the handoffs, the archive, the
  refactor digest and Appendix J were left out. Outside Composition,
  the builder's text field and its typed forms stand in the one clause
  of Core 04 that AL-7a changes, and the analyst guide describes them.
  "edited in place" stands twice in Design §13.2, for text and for a
  label's words, and once in the Reference Pack NLSpec, of a source
  profile.
- Composition holds the word "caret" nowhere and "selection" only of
  Timeline events, so AL-7a speaks of the member a character is typed
  into and of selected text.
- Read in the code on `main`: the builder writes a numbered item's
  `marker` in two places, the typed form and the event map's key, and
  each writes digits followed by `.`; the text box has no handler for
  Tab; the deck's key handler leaves Ctrl/Cmd+Z to a text field; and
  `deckEdits.ts` refuses a text edit past either bound of Table 13-A.
- The arithmetic of the 14 digits: 99,999,999,999,999 plus 1,999 is
  100,000,000,001,998, which has 15 digits.
- When drafted: Composition is 2.12.0 and Design 0.25.1, each in both
  copies. Design, Core 04 and Appendix J have other sessions' lines
  pending in the main checkout; Composition has none.
- No editor was run for this draft. Nothing in the project changed
  but this tracker, and no dependency was added or downloaded.
- After the prototype, the same day: AL-7b's paragraph was redrafted
  (D-90), and points 6 and 7 above were rewritten. The quote and word
  checks were run again on the whole section, with `main` at
  `23ccf6a5c`, and pass.

### 7.19 AL-9, a table in slide text (G-13)

Drafted on 2026-12-29, at the maintainer's word ("Do step 6, then
stop"), after WS-10 reached `main`. Adopted the same day in all three
parts, on the answer "All three, corrected (Recommended)", with Tab and
Shift+Tab between cells (D-101). It is applied as Report Composition
2.14.0, Design 0.29.0 and two passages of Core 04, with an Appendix J
record, and was committed on `main` the same day, in one commit with this
section. The draft below stays as the record of what was offered, with
the corrections made before the question. `After` quotes the unchanged text a new passage
follows, `Now` the text a passage replaces, and `Proposed` the unit's
own words.

Why adopted text changes. Composition Table 7-F1 closes the kinds of
text node: a paragraph, a code block, a list or a strip. A table is
none of them (F-14). REQ-RC-109 names each form's command and says that
text copied outside the builder arrives "as its characters", so a
spreadsheet range arrives as lines of text. Core 04 REQ-04-046d has the
builder "read no form from them". Design §13.2 lists the text tools and
has no key that moves between cells.

Version class, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, the next after the version the file
holds at adoption, `2.14.0` as it stands. A table is one more kind of
node. No stored deck is refused, because every document that is valid
today stays valid. The unit therefore needs no cutover, no conversion
and no new answer to Q-2 (D-100). The other direction does not hold: a
build made before WS-13 refuses a deck that holds a table. Extensions
Table 14-B has no row for a new kind inside a closed document, so the
unit takes the way of versions 2.11.0 and 2.12.0: contract major `3`
has not been released, and the kind joins it. Design takes a minor
version. Core 04 carries no version and no date marks.

The unit has three parts. AL-9a is the table: its stored form, its
drawing, its bounds and its commands. It stands alone. AL-9b is
Design's text tools and keys, and is offered only with AL-9a. AL-9c
pastes cells copied outside the builder as a table, and is offered only
with AL-9a.

#### AL-9a, the table in Report Composition and one criterion of Core 04

In §1, one new sentence group after the sentence of version 2.13.0.
After:

> as that character, and the builder's commands give text its forms. It changes
> no member, route or error code.

Proposed:

> Version 2.14.0 adds the table to a text block's content (Tables 7-F1, 7-F1i
> and 7-F1j, REQ-RC-100b), beside the paragraph, the code block, the list and
> the strip. Contract major `3` had still not been released, so the new kind of
> node joins the deck document `cartulary.report_composition.v3`. Every document
> that was valid stays valid. It changes no route or error code.

The front matter's `document_version` becomes the next minor, `2.14.0`
as the file stands; the apply script reads the number from the file.

In §7, REQ-RC-037. Now:

> the table of its `kind` (Tables 7-F1a to 7-F1h), and any other `kind` is
> invalid.

Proposed:

> the table of its `kind` (Tables 7-F1a to 7-F1i), and any other `kind` is
> invalid.

In §7, Table 7-F1, the row of `content`. Now:

> A node is a paragraph, a code block, a list or a strip, by its `kind` (Tables 7-F1a, 7-F1b, 7-F1c and 7-F1e).

Proposed:

> A node is a paragraph, a code block, a list, a strip or a table, by its `kind` (Tables 7-F1a, 7-F1b, 7-F1c, 7-F1e and 7-F1i).

In §7, two new tables after Table 7-F1h and before Table 7-F2. After:

> | `kind` | string | No | `badge` or `swatch`. |
> | `text` | `inline_text` | No | 1 to 200 scalar values. |
> | `color` | `color` | No | Its color. |

Proposed:

> **Table 7-F1i. Table**
>
> | Member | Type | Nullable | Rule |
> | --- | --- | ---: | --- |
> | `kind` | string | No | Exact `table`. |
> | `header` | boolean | No | True when the first row holds the headings of the columns. |
> | `widths` | array of `finite_integer` | No | 1 to 12 entries, each from 1 to 100: one for each column, left to right (REQ-RC-100b). |
> | `rows` | array of rows | No | 1 to 40 rows, top to bottom. A row is an array of cells (Table 7-F1j), left to right, as many as `widths` has entries. |
>
> **Table 7-F1j. Table Cell**
>
> | Member | Type | Nullable | Rule |
> | --- | --- | ---: | --- |
> | `lines` | array of lines | No | 0 or more lines, each as in a paragraph (Table 7-F1a). An empty cell has none. |

In §8, REQ-RC-100, one new sentence. After:

> A strip draws its
> segments as equal parts of one row, such as a row of dates.

Proposed:

> A table draws its cells in rows and columns (REQ-RC-100b).

In §8, a new requirement after REQ-RC-100a and before REQ-RC-101.
After:

> scalar values, so that no text Table 13-A admits holds up the builder or an
> export.

Proposed:

> **REQ-RC-100b**
> A table takes the whole width of its text block. A column takes the part of
> that width that its entry in `widths` is of the sum of all entries, and
> nothing that a cell holds changes it. A row is as high as its highest cell
> needs. A cell draws its `lines` from its top left, with a line break between
> them, and a line longer than the cell is wide goes on below in the same cell.
> An empty cell keeps its place. Nothing that a cell holds is drawn outside it:
> a badge wider than its cell is cut at the cell's edge. When `header` is true,
> the cells of the first row are the headings of their columns, and the slide
> kit draws them apart from the other cells by more than a color. The slide kit
> MUST expose the table, its rows, its heading cells and its other cells to
> assistive technology as what they are.

In §8, REQ-RC-109, first paragraph. Now:

> text block, other than a line end, or a run of such characters, as a form of
> Tables 7-F1 to 7-F1h.

Proposed:

> text block, other than a line end, or a run of such characters, as a form of
> Tables 7-F1 to 7-F1j.

In §8, REQ-RC-109, second paragraph, two passages. Now:

> list, a numbered list, a strip, the `kind` of a run, a badge, a swatch, and
> the `color` of a badge, a swatch and a strip segment.

Proposed:

> list, a numbered list, a strip, a table, the `kind` of a run, a badge, a
> swatch, and the `color` of a badge, a swatch and a strip segment.

Now:

> join the text of two lines, list items or strip segments.

Proposed:

> join the text of two lines, list items, strip segments or table cells.

In §8, REQ-RC-109, a new paragraph after the one on a list's numbers
and before the last sentence. After:

> (REQ-RC-143), keeps its numbers while its text is edited.

Proposed:

> The builder MUST also offer commands that work on a table by its cells. They
> add a row above or below a cell, add a column left or right of it, remove the
> rows or the columns of the selected cells with all they hold, set `header`,
> and set the part of the table's width that a column takes. Adding or removing
> rows or columns MUST leave `header`, every other cell and every other
> column's entry in `widths` as they were. Removing every row or every column
> removes the table. The command that makes a table makes one row of
> each line it works on, with the line in the row's first cell, and gives the
> table at least two rows, at least two columns and a `header` of false. The
> command that takes a table away makes one paragraph of each cell that has
> lines, row by row. Two or more cells copied from a table of the builder and
> pasted into a paragraph make a table. Copied cells pasted into a cell replace
> what that cell and the cells to its right and below it hold, and the table
> gains the rows and columns it lacks for them.

In §8, REQ-RC-105. Now:

> record's characters as characters: none is read as a form of Tables 7-F1 to
> 7-F1h.

Proposed:

> record's characters as characters: none is read as a form of Tables 7-F1 to
> 7-F1j.

In §13, Table 13-A, one row changed and one row added after it. Now:

> | Text block | 5,000 scalar values over every `text` and `marker`; 2,000 parts, counting each node, line, list item, strip segment and inline item |

Proposed:

> | Text block | 5,000 scalar values over every `text` and `marker`; 2,000 parts, counting each node, line, list item, strip segment, table row, table cell and inline item |
> | Rows of a table in text; columns of one | 40; 12 |

In §16, Table 16-A, `RC-FIX-129`. Now:

> and documents whose text content breaks each rule of Tables 7-F1 to 7-F1h and each text bound of Table 13-A.

Proposed:

> and documents whose text content breaks each rule of Tables 7-F1 to 7-F1j and each text bound of Table 13-A.

In §16, Table 16-A, two new rows after `RC-FIX-132`. After:

> | `RC-FIX-132` | A numbered list whose start the analyst sets to 7, and to which the analyst then adds an item. | Its items are numbered from 7 in order, before and after the item is added. |

Proposed:

> | `RC-FIX-133` | A table of 40 rows and 12 columns with a short text in each cell; and, in a text block of each `size`, a table whose `widths` are 1, 30 and 100, whose `header` is true, and whose cells hold nothing, two lines, each `kind` of run, a badge, a swatch and 64 letters without a space. | Each saves, draws and exports, and its PDF page matches the builder's drawing within 1 px. Each column has its part of the table's width, and nothing of a cell is drawn outside it. |
> | `RC-FIX-134` | A text block in which the analyst makes a table of three lines, adds a row and a column, removes a row and a column, sets `header` and the width of a column, copies a range of two rows and two columns into the last cell, and takes the table away. | The table starts with a row for each line and two columns. Adding and removing change no other cell, no other entry in `widths` and not `header`. The copied cells stand in the last cell and in the rows and columns the table gained for them. Taking the table away leaves a paragraph for each cell that had lines, row by row, with its characters and forms. |

In Core 04, AC-680. Now:

> text of badges, swatches and strip segments, and the labels of marks on

Proposed:

> text of badges, swatches, strip segments and table cells, and the labels of marks on

#### AL-9b, Design §13.2

In the paragraph on a text block in in-place edit, three passages. Now:

> The editor shows a paragraph, a line of a paragraph, a badge, a swatch, or a strip segment without characters,

Proposed:

> The editor shows a paragraph, a line of a paragraph or of a table cell, a badge, a swatch, or a strip segment without characters,

Now:

> Bulleted list, Numbered list, Code block, Strip, Badge, and Swatch.

Proposed:

> Bulleted list, Numbered list, Code block, Strip, Table, Badge, and Swatch.

Now:

> the whole of each line the selection touches for a list, a code block, and a strip,

Proposed:

> the whole of each line the selection touches for a list, a code block, a strip, and a table,

Two new paragraphs after that paragraph. After:

> Using a text tool, or choosing from one of these menus, acts on that selection and returns focus to the text. Each use is one change for Undo.

Proposed:

> Design contract. With the caret or selected cells in a table, the ribbon also shows the `Rows and columns` menu and the `Column width` field. The menu lists `Row above`, `Row below`, `Column left`, `Column right`, `Remove rows`, `Remove columns`, and `Header row`, each the owner's command for what it names (Report Composition REQ-RC-109). `Header row` is `selected` under §12.1 while the first row holds headings. `Column width` is an instance of the Text input/editor family of §12.1 that holds, in whole percent, the part of the table's width that the caret's column takes; Enter in it sets that part and returns focus to the text. Dragging the edge between two columns moves width from one to the other, and `Column width` is its keyboard path. The menu and the field keep the edit and its selection as the text tools do, and each use is one change for Undo. In a table, the Table tool takes the form from the whole table, and Bulleted list, Numbered list, Code block, and Strip are unavailable.
>
> Design contract. In a table, Tab moves the caret to the next cell, row by row, and Shift+Tab moves it to the cell before. Tab in the last cell adds a row below and moves the caret to that row's first cell. Shift+Tab in the first cell moves focus to the text tools. Alt+F10 in a text block in in-place edit, in a table or outside one, moves focus to the text tools and keeps the edit and its selection. Enter in a cell ends the line and starts another in the same cell. An arrow key at the edge of a cell's text moves the caret to the next cell in its direction, or out of the table where there is none. Shift with an arrow key at that edge, and dragging from one cell to another, select whole cells: Bold, Italic, and Code act on the text of every selected cell, and Delete and Backspace empty the selected cells and keep them. Selected cells carry an outline, which is a builder control and is not drawn in thumbnails, in presenting, or in an export. Escape follows §8.5.

Design's front matter takes the next minor, `0.29.0` as the file
stands, with a sentence in its version history that names the Appendix
J record.

#### AL-9c, cells copied outside the builder

In Composition §1, one sentence at the end of AL-9a's new passage.
Proposed:

> Cells copied from the workbook or from a spreadsheet paste as a table
> (REQ-RC-109).

In §8, REQ-RC-109, first paragraph. Now:

> text copied from anywhere else is pasted as its characters, without the
> formatting it had there.

Proposed:

> text copied from anywhere else is pasted as its characters, without the
> formatting it had there, except the copied cells named below.

In §8, REQ-RC-109, a new paragraph after AL-9a's paragraph on tables.
Proposed:

> Cells copied outside the builder, from the workbook, from a spreadsheet or
> from a table in a document or on a web page, are read as cells when the copy
> carries markup that holds one table of at least two cells and no other text,
> and the copy is pasted into a paragraph or into a cell. They are then pasted
> as cells copied from a table of the builder are, and a table they make has a
> `header` of false. The builder takes from the markup the place of each cell
> and its characters, and nothing else: a line end inside a cell ends the line,
> and a cell that spans several places holds its characters in the first of them
> and leaves the others empty. Cells that would take the text block past a limit
> of Table 13-A are refused whole, the limit is named, and nothing changes. A
> copy pasted without its markup is pasted as its characters. The apostrophe
> that the workbook's copy adds before some values (Core 03 §11.1) is not one of
> a value's characters and MUST NOT be pasted from a copy that carries the
> workbook's markup, whether one cell is copied or several.

In §16, Table 16-A, one new row after AL-9a's `RC-FIX-134`. Proposed:

> | `RC-FIX-135` | Cells copied outside the builder: three rows of four, one cell with a line end and one that spans two columns; one cell alone; 41 rows; two cells of the workbook and one cell of it, each with a value that starts with `-`; and a table whose markup holds a script, an image address with an error handler and a style that names an address. Each pasted into a paragraph; the first also into a table's last cell, into a code block, and without its markup. | The first makes a table of three rows and four columns, without headings, whose cells hold their characters and no form; in the last cell the table grows for it; in the code block and without its markup it is stored as its characters. The single cell is pasted as characters. The 41 rows are refused with the limit named and change nothing. The workbook's values are pasted without an added apostrophe, the two as a table and the one as characters. The last pastes its cells' characters; no script runs and no request is made. |

In Core 04, REQ-04-046d. Now:

> only, and has the builder store what is typed or pasted into one as
> characters and read no form from them; a web address in deck text is
> shown as text, not as a link.

Proposed:

> only, and has the builder store what is typed or pasted into one as
> characters and read no form from them. From the markup of cells copied
> outside the builder it takes each cell's place and characters and nothing
> else, and it MUST read that markup without running a script, making a request
> or putting an element of it on a page. A web address in deck text is
> shown as text, not as a link.

#### What the maintainer should know before adopting

1. What an analyst gets. A table in any text block, made from the
   selected lines or empty; a heading row; bold, italic, code, badges
   and swatches in its cells; columns as wide as the analyst sets
   them; and, with AL-9c, a spreadsheet range pasted as a table.
2. What a table does not get. No merged cells, no cell color, no
   alignment of numbers to the right, no heading column, no table in a
   cell and no list in a cell. Each would be a unit of its own.
   Alignment and cell color would add members to the stored form, and
   a deck stored before them would then need a cutover or a conversion.
3. Existing decks. None is refused, so the question asked at AL-5 and
   AL-6, whether any deck exists outside tests, does not come up
   again. After a rollback to a build from before WS-13, a deck that
   holds a table does not open.
4. Column widths. The deck stores them as shares, and nothing a cell
   holds changes them. That is what keeps the canvas and the PDF alike
   and keeps columns still while someone types. The cost: a new column
   does not fit itself to its text, and the analyst sets it. The unit
   does not say which widths the builder starts with.
5. Lines in a cell. D-10 planned one line for each cell. The draft
   gives a cell lines, as a paragraph has, because a spreadsheet cell
   often holds a line end and one line would have to drop or replace
   it (D-99). Enter in a cell is then a new line, not a step down.
6. The bounds, 40 rows and 12 columns. In a trial drawing a slide with
   a title showed 33 rows at small text, which the kit then shrank to
   10 px, 17 at normal and 13 at large; without a title 36, 18 and 14.
   Nine columns, eight and six held a bold word of twelve characters
   on one line. A table past what fits is cut at the slide's edge, as
   long text is today. A full table of 480 cells leaves about ten
   characters for each cell under the bound of 5,000, and has room for
   two inline items in each cell but not three under the bound of
   2,000 parts.
7. Keys. In a table Tab moves between cells, as in other slide
   programs, so Shift+Tab no longer reaches the text tools from there.
   Alt+F10 takes its place, everywhere in the text. It is a common key
   for this in web editors and new in this application; it was not
   checked against the shortcuts of any desktop. Escape always leaves,
   so the keyboard is never held in a table. The other form drops both
   keys: Tab leaves the text as it does today, Shift+Tab goes to the
   text tools, and only the arrow keys move between cells. It teaches
   nothing new and surprises whoever expects Tab.
8. AL-9c reads a copy's markup, which the builder does not do today.
   It takes places and characters only, and Core 04 gains the rule that
   the reading runs and requests nothing. The markup is what tells a
   spreadsheet range from text that happens to hold tabs, such as log
   lines: those stay text. Paste without formatting
   (Ctrl/Cmd+Shift+V) gives the characters, so there is always a way
   to have them. No real spreadsheet was at hand: the trial used a
   table copied from a web page and a hand-written copy in the form a
   spreadsheet is described to write (K-76). It takes merged cells
   apart, where the workbook's own paste refuses them (Core 03 §11.1):
   the workbook writes records, and a slide holds text (F-129).
9. Without AL-9c a pasted spreadsheet range stays lines of text with
   tabs between the cells, and G-13's criterion on pasting is not met.
10. The library is not authorized by this unit. WS-13 as planned uses
    `prosemirror-tables` 1.8.5, MIT, 27,449 bytes minified and 8,310
    gzipped beside the editor. The registry still gave 1.8.5 as the
    newest on 2026-12-29, without install scripts. Step 7 asks for it
    (Q-17).
11. Until WS-13 is built and merged, `main`'s product is behind this
    text. It was merged on 2026-12-30.

#### Notes for the reader of the draft

- What the unit leaves as adopted. REQ-RC-101, REQ-RC-102, REQ-RC-108
  and REQ-RC-142 hold for a cell as for a paragraph's line. A badge
  that starts a cell stands in the text: only a list item hangs one in
  the margin. REQ-RC-106 and REQ-RC-143 insert no table. The sentence
  of version 2.11.0 in §1 names Tables 7-F1 to 7-F1h as history and
  stays, as do the two rules that name Tables 7-F1g and 7-F1h for the
  inline items.
- A line end typed in a cell needs no new sentence. REQ-RC-109 has it
  end "the line" it stands in, and a cell has lines.
- Which failure a table gives. More rows or columns than Table 13-A
  has fails as `composition_limit_exceeded`, like the rows of a slide.
  A row with more or fewer cells than `widths` has entries breaks a
  cross-member rule and fails as `composition_schema_invalid`. Both
  codes exist.
- Shares and not percent that add up to 100. Three equal columns have
  no equal whole percent, and a rule on the sum would make adding a
  column change the others' entries, which the unit forbids.
- "Set the part of the table's width that a column takes" is the one
  command that may change other columns' entries, because a share of
  40 percent beside two entries of 1 has no whole number. The unit
  leaves the rounding to the build.
- Composition says what a table gives assistive technology and not by
  which elements. In the trial the browser's own table elements kept
  their roles while laid out as a grid, in the drawing and in the
  editor. Chromium alone was tried.
- Design otherwise stands. Row 11 of §8.5 already covers a resize
  gesture, so Escape cancels a drag of a column's edge, and row 12
  leaves the text. The paragraph on keyboard paths speaks of the
  slide's columns; the new paragraph names its own path. The unit adds
  no row of §14.2: focus returns to a cell after each command, and
  the cell is what is announced. It adds no criterion row, as AL-7
  added none.
- Core 04. "Text blocks" in AC-680 already covers a cell. The criterion
  lists badges, swatches and strip segments beside them, and the unit
  adds the cell to that list. AC-693 measures a text block's end and is
  unchanged. If AL-9c is not adopted, REQ-04-046d stays as it is.
- Tab in the last cell of a table of 40 rows. The bound refuses the
  row, the builder names the bound as it does for any edit past one,
  and the caret stays.
- The domain glossary has no row for a text form, and the unit adds
  none. The analyst guide changes with WS-13.
- For the build. The tables package looks for a cell's edges in a text
  block inside the cell: with the text directly in the cell, Up and
  Shift with an arrow key did not work, and with a text block in it
  they did (F-126). The copy's plain text does not quote a line end in
  a cell of a web page's table, so its rows cannot be told from the
  plain text alone, and a spreadsheet's markup may break a cell's text
  over source lines (F-127).
- The workbook's paste already has an inert reader for one table of a
  copy, `packages/grid-adapter/src/clipboardCodec.ts`. WS-13 reads it
  before it writes one (F-129).

#### Corrected on 2026-12-29, before the adoption question

The recheck read the adopted passages with the unit's words in place and
found two faults and one rule the draft had missed.

- AL-9a said "Removing the last row or the last column removes the
  table", which can be read as the bottom row. It now says every row or
  every column.
- AL-9c did not know the workbook's own copies (F-129). Its version
  sentence, its paragraph and `RC-FIX-135` now name them, and a value's
  added apostrophe is not pasted.
- Core 04 REQ-04-053 bounds each clipboard representation a page reads
  to 8 MiB, checked before the markup is parsed. It binds AL-9c as it
  stands, so the unit repeats nothing.

#### Checks made, each run before its line was written

- Read whole: Composition §7, §8, §13, §15 and §16, and §12 from
  REQ-RC-140; Design §8.5 and §13.2; Core 04 REQ-04-046d's paragraph on
  deck text and AC-680; Extensions Table 14-B. Read in part: the saved
  drafting rules, Composition §1 and §4, Design §2.1, and the Menu item
  row of Design's variant table.
- A script parsed this section: 7 `After`, 14 `Now` and 24 `Proposed`
  blocks. Each of the 21 quotes of adopted text occurs once, white space
  normalized, in the worktree's commit, in `main` at `b61ad84ec` and
  in the main checkout's working copy: 15 in Composition, two in Core
  04 and four in Design. No proposed block stands in one of the three
  files. The three `Proposed` blocks of AL-9c without a quote are
  placed by AL-9a's own words.
- The same script applied the blocks to copies in memory. Tables 7-F1
  to 7-F1h are then named as a range in one place of Composition, the
  history sentence of version 2.11.0.
- No proposed block of the unit holds a pattern of Design §2.1 that
  the script looked for, among them `can`, `should`, `allowed`,
  `equivalent` and either case of `may`.
- `REQ-RC-100b`, Tables 7-F1i and 7-F1j, and `RC-FIX-133` to
  `RC-FIX-135` stood in no tracked file before this draft. No file of
  the web client, Design or the Core documents names Alt+F10.
- Restatements: 46 documents under `docs`, without the handoffs, the
  archive and Appendix J, were searched for eleven phrases of the
  passages the unit changes. Outside Composition they stand in the one
  clause and the one criterion of Core 04 and the one paragraph of
  Design that the unit changes; the analyst guide describes them.
- The arithmetic of the bounds: 1 table, 40 rows, 480 cells and 480
  lines are 1,001 parts; with one inline item in each cell 1,481, with
  two 1,961 and with three 2,441. 5,000 characters over 480 cells are
  10.4 for each.
- When drafted: Composition is 2.13.0 and Design 0.28.0, in all three
  copies. No file was pending in the main checkout.
- F-126 to F-128 hold what was tried, all in scratch space in the
  pinned Chromium. Not tried: another browser, the export's own page
  and sandbox, a real spreadsheet, Alt+F10 on a desktop, dragging a
  column's edge, and a table inside the builder's real editor.
- Nothing in the project changed but this tracker. The tables package
  was downloaded to scratch space alone, its digest checked against the
  registry's, and none of it is in the tree.

### 7.20 AL-16, a deck is given out only with its own digest (F-133)

Drafted on 2026-12-31, at the maintainer's word ("Draft it"). Not
adopted, not applied and not built: Q-18 was answered with the check in
the database (D-111), and the draft stays as a record. `After` quotes the unchanged text a
new passage follows, `Now` the text a passage replaces, and `Proposed`
the unit's own words.

Why adopted text changes. Composition Table 6-G already says that a
resource view's `document_sha256` is the "REQ-RC-041 digest of
`document`". An altered deck breaks that today, and no adopted sentence
says what the server does then: REQ-RC-042 checks a document only in the
transaction that stores it. Table 15-A gives the code for that case
alone.

Version class, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, the next after the version the file holds
at adoption, `2.15.0` as it stands. An existing code answers a new
condition on routes that did not give it. A deck whose bytes and digest
agree is answered as before. Contract major `3` has not been released
and stays.

The unit has two parts. AL-16a is the check before a deck leaves the
server, with what the builder does on it. It stands alone. AL-16b is the
same check when an export starts, and is offered only with AL-16a.

#### AL-16a, reading, retiring and renaming

In §1, one new sentence group after the last one of version 2.14.0.
After:

> was valid stays valid. It changes no route or error code. Cells copied from the
> workbook or from a spreadsheet paste as a table (REQ-RC-109).

Proposed:

> Version 2.15.0 compares a stored deck with its digest before the deck leaves
> the server (REQ-RC-042a). An existing validation code answers a mismatch, and a
> deck whose digest matches is answered as before. It changes no member, route or
> error code.

The front matter's `document_version` becomes the next minor, `2.15.0`
as the file stands; the apply script reads the number from the file.

In §7, a new requirement after REQ-RC-042. After:

> MUST fail the request with `409`, `error.code='conflict'` and validation code
> `composition_digest_mismatch`, and nothing persists.

Proposed:

> **REQ-RC-042a**
> Before the server answers a read, a retirement or a save without `document`
> with a deck's resource view, it MUST compute the SHA-256 of the stored
> canonical bytes and compare it with the stored `document_sha256`. A mismatch
> MUST fail the request with `409`, `error.code='conflict'` and validation code
> `composition_digest_mismatch`. The response then holds no part of the deck, and
> nothing persists. For a retirement and a save, the check follows those of
> `retired_at` and `base_draft_version`. It applies to a retired deck as to an
> active one, so REQ-RC-027 does not keep a deck readable whose digest does not
> match. The deck list returns the stored `document_sha256` without this check. A
> save with `document` replaces the stored bytes and is bound by REQ-RC-042
> alone.

In §6, Table 6-A2, one new row. After:

> | The deck is retired and the request saves or exports | `409` / `conflict` | `composition_resource_retired` | No change. |

Proposed:

> | The stored document fails the check of REQ-RC-042a | `409` / `conflict` | `composition_digest_mismatch` | No change. |

In §12, REQ-RC-141, one new item. After:

> - repeat a save whose answer was lost with the same `client_txn_id`;

Proposed:

> - on `composition_digest_mismatch` for a read, say that the deck did not open,
>   and read it again only when the analyst asks; a deck that is already open
>   stays open with its unsaved changes;

In §15, Table 15-A. Now:

> | `composition_digest_mismatch` | `409` | Stored bytes did not read back identically. |

Proposed:

> | `composition_digest_mismatch` | `409` | Stored bytes did not read back identically (REQ-RC-042), or a stored document does not match its stored digest (REQ-RC-042a). |

In §16, Table 16-A, one new row after `RC-FIX-135`. Proposed:

> | `RC-FIX-136` | An active and a retired deck, each once with its stored bytes and once with its stored digest changed outside the server. | Reading either deck, and renaming or retiring the active one, fails with `composition_digest_mismatch`, returns no part of the deck and changes nothing. The deck list still shows both. The builder says that the deck did not open and does not repeat the read by itself. A save of a whole document into the active deck succeeds, and the deck then opens. |

#### AL-16b, starting an export

In §11.1, REQ-RC-130. Now:

> is active and that `base_draft_version` matches; refuse a deck with no slides
> with `409` and `composition_export_empty`;

Proposed:

> is active and that `base_draft_version` matches; refuse a deck whose stored
> document fails the comparison of REQ-RC-042a with `409` and
> `composition_digest_mismatch`; refuse a deck with no slides with `409` and
> `composition_export_empty`;

In §16, Table 16-A, the row `RC-FIX-136` of AL-16a gains a sentence.
After:

> The deck list still shows both.

Proposed:

> Starting an export of the active deck fails with the same code and admits no
> Job.

#### What the maintainer should know before adopting

1. What changes for an analyst. An altered deck no longer opens as if
   nothing had happened, and no save makes the alteration look sound.
   Today the builder saves an altered deck with a new, matching digest
   once the analyst edits it.
2. What it costs an analyst. The deck does not open at all, and no
   action in the product brings it back. When the unit was offered, the
   maintainer was told that the deck "would need restoring from a
   backup". That is only half true: a backup restores a whole
   deployment (AC-399), and incident bundles hold no decks
   (REQ-RC-076a), so no restore brings back one deck. What does: a tab
   that still has the deck open saves it whole, or whoever changed the
   database undoes the change there.
3. There is another way, found while drafting, that needs none of these
   words: the database refuses the alteration itself. One check on the
   table recomputes the digest from the bytes on every write, as
   `rp_portable_catalogs_bytes_ck` does for Reference Pack. In a trial
   (F-141) it refused a change of the bytes alone and of the digest
   alone, also for the database's superuser. It covers the two causes known, a
   change by hand and a faulty migration, before an analyst meets them,
   and no deck becomes one that does not open. Neither way notices a
   change that sets both together.
4. The check in the database is a migration, which needs the
   maintainer's authorization of its own.
5. The draft's recommendation is the check in the database, without this
   unit. With it, AL-16 guards only a table whose check someone removed.
   Q-18 asks for the choice.
6. Until AL-16 is built, if it is adopted, the product is behind it.

#### Notes for the reader of the draft

- Why `409` and not `500`. REQ-01-706 gives a failure that no typed
  condition names `internal_error`, whose details are empty. The builder
  repeats a read after any `500`, so an altered deck would show "Loading
  the deck" without end. The code already names this condition for a
  save.
- Retiring is refused although it writes no document, because its answer
  is the resource view, and that holds the document and its digest. Such
  a deck then stays in the list. Letting it retire would need an answer
  without a document, which Table 6-A does not have.
- A save without `document` fails today with this code. The unit writes
  that down.
- An exact replay returns its receipt before any check of the deck's
  state, as Table 6-A2 has it. The unit changes nothing there.
- The deck list would have to read every document of the incident to
  check each digest, up to 4 MiB for each deck.
- Without AL-16b, an export of an altered deck starts and fails later.
  By reading, the Job runs three attempts with waits of 5 and 30 seconds
  and ends in the panel's general failure message.
- For the build, if adopted. The read route's `409` declares no
  `conflict` code today and gains it, with the generated client and a
  line in the release change set. `savePolicy.ts` reads the code as a
  lost answer and repeats the request, for a read as for a save; both
  change. In an open deck a rename that meets this code repeats without
  end today, and later edits wait behind it: `dispatch` sends the kept
  request before any new one. Sending the whole document next would end
  that and replace the altered bytes. This was read, not run.
- The check of a document of 4 MiB took 1.27 ms (F-133).
- The unit adds no row of Table 16-B, no term of the domain glossary and
  no word of Design or the Core.

#### Checks made, each run before its line was written

- Read: Composition's front matter and §1, REQ-RC-020 to REQ-RC-034a
  with Tables 6-A to 6-G, REQ-RC-036 to REQ-RC-042, REQ-RC-130,
  REQ-RC-131, REQ-RC-140 to REQ-RC-142, §15, and §16's tables; Core 01
  REQ-01-229, REQ-01-702's declarations and REQ-01-706; Extensions Table
  14-B; the server's reads, saves, retirement and export start; the
  builder's `savePolicy.ts`, `DeckController.ts` and `OpenDeck.tsx`.
- A script parsed this section: 5 `After`, 2 `Now` and 8 `Proposed`
  blocks. Each of the six quotes of adopted text occurs once in
  Composition at `96be2f1c3`, white space normalized; the seventh stands
  in AL-16a's own words. No proposed block stands there already, and none
  holds a pattern of Design §2.1 that the script looked for.
- `REQ-RC-042a` and `RC-FIX-136` stood in no tracked file. The code is
  named in Composition twice and, outside the handoffs, the archive and
  Appendix J, in no other document for a deck.
- The trials are F-133's and F-141's. Not tried: the unit's own check,
  because nothing is built.

### 7.21 AL-17, one permissive layout for flowcharts and state diagrams, and how its lines run (D-112)

Drafted on 2026-12-31, at the maintainer's word ("Draft it", then "add
as part of the adoption, working on improving the diagram rendering").
Adopted the same day in both parts, on the answer "Adopt both". It is
applied as Report Composition 2.15.0 and Reporting 2.0.3, with an
Appendix J record, and was committed on `main` the same day, in one
commit with this section. WS-22 built it the same day (F-145 to F-150,
D-113 to D-115). The draft below stays as the record of what was offered.
`After` quotes the unchanged text a new passage follows, `Now` the text a
passage replaces, and `Proposed` the unit's own words.

Two sentences were changed with it that the draft had missed, neither in
what it requires. The `positions` row of Table 7-F2 said that an empty
list means Mermaid arranges everything, and now says that no box was
moved by hand. REQ-RC-115 ignored `positions` for "other diagram types";
since it now opens with state diagrams too, it says "a diagram that is
not a flowchart".

Why adopted text changes. `elkjs` is EPL-2.0, which D-112 does not
admit, and three adopted sentences require ELK: REQ-RC-112, REQ-RC-115
and REQ-RPT-081. Plain dagre draws the same diagrams less well (F-143),
so the unit also says what a drawing must hold.

Version classes, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, `2.15.0` as the file stands, and a
Reporting patch, `2.0.3`, as `2.0.1` was for the sentence that chose
ELK. The apply script reads both numbers from the files.

The unit has two parts. AL-17a replaces the engine. AL-17b says how
lines run. AL-17b needs AL-17a. AL-17a alone is possible and not
recommended: lines would run behind boxes that ELK leads them around.

#### AL-17a, the slide kit's layout in place of ELK

Composition §1, a new sentence group. After:

> Version 2.14.1 is an editorial patch: the sentence on version 2.3.0 no longer
> names a migration, because Core 01 §2.1A refuses every database that could hold
> an older deck.

Proposed:

> Version 2.15.0 lays out flowcharts and state diagrams with the slide kit's own
> layout in place of ELK (REQ-RC-115). Their boxes stand in other places than
> before unless a box was placed by hand. It changes no member, route or error
> code.

Composition REQ-RC-112, two places. Now:

> toolchain (Reporting §20). State diagrams MUST use ELK. A Sankey diagram's links

Proposed:

> toolchain (Reporting §20). The profile MUST name the layout of REQ-RC-115 for
> flowcharts and state diagrams. A Sankey diagram's links

Now:

> Flowcharts MUST
> use the explicit layouts of REQ-RC-115. Neither host may retry a failure
> using a different engine.

Proposed:

> Neither host may retry a failure using a different engine.

Composition REQ-RC-115. Now:

> A flowchart without hand placement MUST use ELK. A flowchart with hand
> placement MUST use `cartulary-placed`, the slide kit's dagre layout.
> Adding the first placement or removing the last can move other boxes.
> The selected layout arranges every box first. Each box named in `positions`
> is then moved so that its centre is at the given point; a group is redrawn

Proposed:

> Flowcharts and state diagrams MUST use the slide kit's own layout, which is
> built on dagre. It arranges every box first, the same way whatever `positions`
> holds, so placing a box by hand moves no other box. Each box named in
> `positions` is then moved so that its centre is at the given point; a group is
> redrawn

Composition §16, Table 16-A, the row `RC-FIX-126`. Now:

> laid out by ELK and with hand placement;

Proposed:

> laid out automatically and with hand placement;

Composition §16, Table 16-A, one new row after `RC-FIX-135`. Proposed:

> | `RC-FIX-136` | A flowchart drawn without hand placement, then with one box placed by hand, then without it again. | No other box moves in the second drawing. The third is byte-identical to the first. |

Reporting §1. After:

> # 1. Status, scope, and authority

Proposed:

> Version `2.0.3` lays out generated flowcharts with the layout of Report
> Composition REQ-RC-115 in place of ELK (REQ-RPT-081).

Reporting REQ-RPT-081. Now:

> The release profile MUST explicitly use
> ELK for generated flowcharts in standalone SVG and Slidev output.

Proposed:

> The release profile MUST name the layout
> of Report Composition REQ-RC-115 for generated flowcharts in standalone SVG and
> Slidev output. A generated flowchart has no hand placement.

#### AL-17b, how lines run

Composition §1, in the sentence group of AL-17a. After:

> Their boxes stand in other places than
> before unless a box was placed by hand.

Proposed:

> It says how their arrows are drawn (REQ-RC-115a).

Composition REQ-RC-115. Now:

> an arrow that touches a moved box is
> drawn straight between its ends, and two such arrows between the same boxes are
> bent apart so both stay visible.

Proposed:

> an arrow that touches a moved box is
> drawn straight between its ends, or around the boxes that stand between them
> (REQ-RC-115a), and two such arrows between the same boxes are bent apart so both
> stay visible.

Composition §9.3, a new requirement after REQ-RC-115. After:

> Mermaid's. A position whose box is not in the drawing is kept and ignored. For
> other diagram types `positions` is ignored.

Proposed:

> **REQ-RC-115a**
> In a flowchart and in a state diagram, with and without hand placement:
>
> - the line of an arrow MUST NOT run behind a box that is not one of its ends.
>   The layout leads the line around the box and moves no box for it;
> - every arrow MUST have a visible line between its ends, except one that the
>   text itself makes invisible. An arrow between a box or a group and a group
>   around it runs between the inner one and the outer one's edge;
> - a box or a group MUST NOT cover the name of another, or an arrow's label.
>
> Where the analyst places boxes over each other, over a name or over a label,
> the placement stands: the second and third rules then do not apply to what it
> covers, and the diagram is still drawn.

Composition §16, Table 16-A, one new row after `RC-FIX-136`. Proposed:

> | `RC-FIX-137` | Flowcharts and state diagrams whose arrows pass several rows of boxes and cross groups, up to the bounds of Table 9-A; arrows between a box and a group around it, in both directions; the flowcharts again with boxes placed by hand. | No line runs behind a box that is not one of its ends. Every arrow has a visible line. Without hand placement no name or label is covered. Two drawings are byte-identical. |

Reporting REQ-RPT-081, one sentence after AL-17a's. After:

> A generated flowchart has no hand placement.

Proposed:

> REQ-RC-115a applies to it.

#### What the maintainer should know before adopting

1. What an analyst gains. Placing one box by hand no longer rearranges
   the rest: today it does in each of 67 flowcharts tried, by up to
   1,909 drawing units. Lines in hand-placed diagrams no longer run
   behind boxes: 262 did in 131 diagrams, and none with the prototype.
2. What changes. Every flowchart and state diagram without hand
   placement is drawn differently. The grouped example comes out wider,
   with the "Internet" group below the other two and not beside them. In
   the prototype lines go at any angle with rounded corners, where ELK's
   run at right angles.
3. What is lost. ELK places groups better in some diagrams. The unit
   repairs how lines run and not where groups stand.
4. Nothing new is refused. The rules bind the drawing and not the
   analyst.
5. Generated reports change too. Their reference outputs are made
   again. A stored report keeps its bytes.
6. No new dependency. `dagre-d3-es` (MIT) already ships with Mermaid,
   and hand placement uses it today.
7. Until WS-22 was on `main`, later the same day, the product there was
   behind the text and shipped `elkjs`.

#### Notes for the reader of the draft

- The draft names no line form and no library version: both are the slide
  kit's design, as REQ-RC-112 has it. The prototype's rounded corners
  matter for the first rule: with the curved lines of today's hand
  placement, 13 of 728 lines in grouped diagrams still touched a box,
  because a curve cuts its corners.
- Arrows over a group's name are not in the rules. ELK draws 20 such
  lines in the 139 diagrams and the prototype 27. A line that enters a
  group from above its middle meets the name.
- A mark on a diagram is placed in drawing units (REQ-RC-117), so a mark
  on an automatic flowchart keeps its spot while the boxes move. No deck
  exists outside tests.
- The unit states no rule on licenses. D-112 binds this plan. A rule for
  the whole project would belong in `AGENTS.md`, and was not asked for.
- Appendix J's records of 2026-12-18 name ELK as history and stay.
- Design, the Core and the domain glossary do not name the engine.
- For the build, WS-22:
  - The layout becomes the only one in the deck profile and the release
    profile. Both release hosts load Mermaid's module themselves and can
    register it (`mermaid.ts`, `slidev.ts`).
  - Mermaid names `elkjs` as a dependency and loads ELK as a chunk.
    Leaving it out touches the Mermaid patch and the lockfile, which
    builds most cached units again once. Mermaid's package also holds
    bundled copies in files the product does not load
    (`mermaid.js`, `mermaid.min.js`, `mermaid.esm.min`). How they stay
    out of the renderer's installation is not designed.
  - With rounded corners the conversion to passive SVG refuses a drawing
    that holds a line without length. Three hand-placed diagrams of 131
    were still refused with the prototype, and two are today.
  - The analyst guide's sentence that the first placement switches the
    engine goes.
### 7.22 AL-18, PDFs and SVGs drawn without a web browser (D-117, D-118)

Drafted on 2027-01-01, at the maintainer's word ("Yes, draft the
specification change for making PDFs without Chromium"). Adopted the same
day in both parts, on the answer "Yes adopt both parts of AL-18". It is
applied as Report Composition 2.16.0, Reporting 2.1.0, Core 04 and the
Testing Harness NLSpec, with an Appendix J record, and was committed on
`main` the same day, in one commit with this section. Nothing is built:
WS-24 does that. The draft below stays as the record of what was offered. `After` quotes the unchanged text
a new passage follows, `Now` the text a passage replaces, and `Proposed`
the unit's own words.

Five places changed with it that the draft had missed, and one that it
named did not (D-119).

1. Table 24-D had no form for the closing observation record that
   REQ-RPT-119b asks for. In version 2 one record stands for a stage and
   lists its blocked attempts in `observations[]`, empty when there were
   none.
2. The Table 29-A row on sandbox observations named the loopback
   allow-list and version 1. The note below that this table holds as it
   is was wrong.
3. The rule on a deck's first slide named the pinned Slidev parser. None
   is pinned now, so it names Slidev's document model.
4. The harness paragraph on the `renderer-node` project said that its
   integration rows reserve browser capacity and need the browser. They
   reserve `report_renderer` capacity, and only a row that compares with a
   browser needs one.
5. The harness sentence on preparation gave the same rows as its example
   and now names the comparing row.
6. Not changed: REQ-RPT-039b lists version 2 of the toolchain snapshot
   among what the 2.0.0 step left alone. That stays true, so it stays.

The 1 pixel of REQ-RC-132a is also asked of their own slides by
RC-FIX-101 and RC-FIX-133, and not by RC-FIX-128 alone, as note 3 below
has it.

Why adopted text changes. Chromium ships in the application image for two
things: the PDF of a deck, and the PDF and SVGs of a generated report. The
trial drew all of them without it (F-154). Six kinds of adopted sentence
require a browser or assume one: Core 04 REQ-04-046b and REQ-04-046c,
Reporting §§18, 20, 21, 22 and 24, and the harness's sentences on the
renderer installation. The trial also found that generated reports lose
content today (F-155), which no adopted sentence forbids.

Version classes, the draft's reading and the maintainer's to confirm at
adoption: a Composition minor, `2.16.0` as the file stands, and a Reporting
minor, `2.1.0`. Core 04 and the harness carry no version.

The unit has two parts.

- **AL-18a** takes the browser out of decks, reports and the installation.
- **AL-18b** says that nothing a report's slide holds is cut. It needs
  AL-18a. AL-18a alone is possible and not recommended: the new drawing
  would then be built with no rule for a slide that is too full, which is
  how today's fault came about.

#### AL-18a, no web browser

**Report Composition.** §1, a new sentence group.

After:

> Version 2.15.0 lays out flowcharts and state diagrams with the slide kit's own
> layout in place of ELK (REQ-RC-115). Their boxes stand in other places than
> before unless a box was placed by hand. It says how their arrows are drawn
> (REQ-RC-115a). It changes no member, route or error code.

Proposed:

> Version 2.16.0 says how closely an exported page agrees with the builder's
> slide (REQ-RC-132a), now that the renderer draws without a web browser
> (Reporting REQ-RPT-119). It changes no member, route or error code.

REQ-RC-113, whole.

Now:

> Two drawings of the same diagram text, positions and block size MUST produce the
> same SVG bytes.

Proposed:

> Two drawings of the same diagram text, positions and block size in the same
> host MUST produce the same SVG bytes. A drawing in the builder and one in the
> renderer agree under REQ-RC-132a.

A new requirement after REQ-RC-132.

After:

> REQ-RC-123 and REQ-RC-124 and pass the pixels to the renderer. Speaker notes MUST
> NOT appear in the PDF.

Proposed:

> **REQ-RC-132a**
> A page of the PDF MUST agree with the builder's drawing of the same slide on
> the same step:
>
> - both hold the same lines of text, each with the same characters in the same
>   order, and the same blocks, marks and diagram parts;
> - each line of text starts, ends and stands within 1 CSS pixel of its place in
>   the builder's drawing, and so does each edge of a block, an image, a mark, a
>   box and an arrow, measured on the slide of 1280 by 720 CSS pixels.
>
> This holds for every text that Table 13-A admits and for every script, and
> does not depend on the browser or the screen the analyst uses. A character
> that no deck font holds is drawn as the same empty box in both.

Table 16-A, a new row.

After:

> | `RC-FIX-137` | Flowcharts and state diagrams whose arrows pass several rows of boxes and cross groups, up to the bounds of Table 9-A; arrows between a box and a group around it, in both directions; the flowcharts again with boxes placed by hand. | No line runs behind a box that is not one of its ends. Every arrow has a visible line. Without hand placement no name or label is covered. Two drawings are byte-identical. |

Proposed:

> | `RC-FIX-138` | The six shared test decks of RC-FIX-101; a slide whose text holds a web address and a file path that each need several lines, Greek, Cyrillic, Hebrew and accented text, symbols and an emoji; a slide with a table and a code block; and a slide for each diagram type of REQ-RC-110, each in the builder and in its exported PDF. | REQ-RC-132a holds for every page. |

**Core 04.** REQ-04-046b, four places. The first sentence.

Now:

> The repository-controlled browser render profile MUST resolve fonts exclusively
> from its pinned local font set and font configuration.

Proposed:

> The repository-controlled render profile MUST resolve fonts exclusively from
> its pinned local font set and font configuration.

Now:

> The profile uses a 1280 by 720 CSS-pixel
> browser viewport and page canvas with device scale factor 1; increasing the
> number of pages MUST NOT increase the viewport dimensions.

Proposed:

> The page canvas is 1280 by 720 CSS pixels with device scale factor 1, and the
> number of pages MUST NOT change it.

Now:

> These environment
> controls MUST be applied before constructing the renderer's derived HTML and
> browser configuration, and the resulting configuration MUST be represented in
> the toolchain snapshot.

Proposed:

> These environment controls MUST be applied before the renderer draws, and the
> resulting configuration MUST be represented in the toolchain snapshot.

Now:

> The process locale is `C.UTF-8`; the browser's corresponding fixed Unicode
> English locale is `en-US`, with UTC timezone and light color scheme. Browser
> arguments come from the installed `cartulary.reporting_browser_profile.v1` file
> with driver defaults disabled. The browser profile directory is exactly
> `/work/browser-profile` inside each private attempt. Arguments MUST NOT contain
> host working paths or driver-generated random profile paths. The ordered array,
> including the pipe transport and profile directory, is recorded without
> normalization or omitted arguments in the toolchain snapshot.

Proposed:

> The process locale is `C.UTF-8` and its language `en-US`, with UTC timezone and
> light color scheme.

REQ-04-046c, five places.

Now:

> The browser
> profile uses the Chromium headless-shell binary distributed by the pinned
> Playwright package; full Chromium is not an interchangeable installation.

Proposed:

> The installed runtime MUST NOT contain a web browser, and rendering MUST NOT
> start one: the renderer's own code and its pinned libraries draw every PDF and
> SVG.

Now:

> this boundary does not prohibit the installed renderer's
> declared Node, browser or rendering-library dependencies.

Proposed:

> this boundary does not prohibit the installed renderer's declared Node or
> rendering-library dependencies.

Now:

> Chromium's shared-memory
> files use the private attempt directory through the fixed browser profile.
> A deployment whose outer LSM policy

Proposed:

> A deployment whose outer LSM policy

Now:

> The native supervisor owns the exact launcher, stage command, environment,
> private working directory, and per-attempt loopback endpoint.

Proposed:

> The native supervisor owns the exact launcher, stage command, environment and
> private working directory. The renderer has no network endpoint, a loopback one
> included.

Now:

> These controls, installed file identities, browser arguments, and environment
> value digests MUST be bound by the render toolchain evidence.

Proposed:

> These controls, installed file identities and environment value digests MUST be
> bound by the render toolchain evidence.

**Reporting.** §1, a new sentence before the one on version 2.0.3.

Before:

> Version `2.0.3` lays out generated flowcharts with the layout of Report
> Composition REQ-RC-115 in place of ELK (REQ-RPT-081).

Proposed:

> Version `2.1.0` draws PDFs and SVGs without a web browser (REQ-RPT-092a,
> REQ-RPT-119) and takes the members that named Slidev and a browser out of the
> toolchain snapshot (Table 20-A).

REQ-RPT-001, one bullet.

Now:

> - Slidev source generation, validation, rendering, and export;

Proposed:

> - Slidev source generation and validation, and the drawing of a report's PDF
>   from its deck model;

REQ-RPT-091a, the sentence on the dialect.

Now:

> The escape set is closed in Table 18-B and is defined against the pinned
> Slidev markdown-it dialect (CommonMark plus GFM) recorded in the toolchain
> snapshot.

Proposed:

> The escape set is closed in Table 18-B and is defined against CommonMark with
> the tables, strikethrough and autolinks of GitHub Flavored Markdown.

REQ-RPT-091a, from Vue compilation to the end of the render profile.

Now:

> After Markdown tokenization and before Vue compilation, every text token MUST
> be emitted as inert HTML text. Escape ampersand and HTML delimiters, and encode
> both braces as numeric character references at this final text-rendering boundary.
> A Markdown backslash or source-level character reference alone does not satisfy
> this boundary because Markdown can decode it before Vue compilation. Text such
> as `{{ expression }}` MUST render literally and MUST NOT evaluate. Automatic
> linkification and typographic substitution are disabled; plain URLs remain text.
> Serializer-owned components such as `v-click` retain their declared behavior.

Proposed:

> The renderer MUST draw every text of the deck model as its characters. It MUST
> NOT read one as Markdown, HTML, a component, an expression or a link: text such
> as `{{ expression }}` is drawn literally, and plain URLs remain text. The PDF
> MUST hold no script, no embedded file and no link or action that opens an
> address.

Now:

> Both standalone SVG and Slidev-embedded Mermaid MUST use the same installed
> render profile:

Proposed:

> A standalone SVG and a diagram in the PDF MUST use the same installed render
> profile:

Now:

> Each isolated render uses `cartulary-diagram` as its renderer
> root identity; embedded diagrams are isolated in separate shadow roots. Slidev
> or theme defaults MUST NOT override this profile.

Proposed:

> Each diagram is drawn on its own, with `cartulary-diagram` as its renderer root
> identity. Theme defaults MUST NOT override this profile.

Now:

> Together with the declared-asset resolution and failure rules below, this changes
> the renderer contract to version 15; earlier rendered-byte evidence does not
> qualify the new profile.

Proposed:

> Drawing without a browser is a new version of the renderer contract; rendered-byte
> evidence of an earlier version does not qualify it.

Now:

> The renderer MUST resolve only declared paths through the same attempt's
> allocated endpoint, without treating them as package imports, filesystem-relative
> module imports or inline `data:` URLs. Missing or failed local resources and
> failed slide imports MUST reject the export before PDF capture. A renderer error
> layout is never a successful slide. Only closed diagnostic classes may leave the
> native stage; resource URLs, vendor messages and input content remain excluded.

Proposed:

> The renderer MUST read only declared paths, from the attempt's private working
> directory. A missing or unreadable local resource MUST reject the export before
> any page is kept. Only closed diagnostic classes may leave the native stage;
> resource paths, vendor messages and input content remain excluded.

Now:

> PDF capture MUST reconcile the Mermaid-fence inventory of each parsed source
> slide with every corresponding print page, including expanded click states.
> Absent, extra or not-yet-mounted components cannot establish readiness. Every
> expected component MUST contain its completed SVG with a non-empty view box and
> graphical content before capture, including after font and paint
> preparation. Slide/component loading completion alone is insufficient:
> Mermaid fills
> its shadow root asynchronously. Font readiness, local-image decoding and the
> two-frame paint barrier follow diagram completion. A missing or failed diagram
> MUST fail within the stage deadline; it MUST NOT produce a partially painted PDF
> or trigger a render-action retry.

Proposed:

> The renderer MUST account for every block, diagram and image of the deck model
> on the pages of its slide, in each page state that shows it. Every diagram MUST
> have been drawn with a non-empty view box and graphical content, and every image
> decoded, before the PDF is kept. A missing or failed one MUST fail within the
> stage deadline; it MUST NOT produce a PDF that lacks it or trigger a
> render-action retry.

A new requirement after REQ-RPT-092.

After:

> Generated `slides.md` MUST be byte-identical for the same deck model,
> template manifest, and render environment profile. Admitted materialized
> output-option values MUST NOT alter `slides.md` bytes; supported PDF and
> internal source-only choices alter only render execution and bundle
> membership. Unsupported PPTX/PNG requests fail under §7.5 rather than
> selecting another source form. Valid Markdown variants that differ in bytes
> are non-conformant.

Proposed:

> **REQ-RPT-092a**
> The renderer MUST draw the PDF of a `slidev` release from the deck model of
> §17, and MUST NOT read `slides.md` for it. A page shows its slide's title and
> blocks in `block_ordinal` order, each in the form that Table 18-D gives its
> `block_kind`: a paragraph, a bulleted list with its nested lists, a table with a
> header row, a label with its value, a drawn diagram, an image or the overflow
> sentence. Speaker notes MUST NOT appear in the PDF. The slide's layout says how
> its title stands: a cover, a section page or a page of content. Sizes, spacing
> and colors are the slide kit's visual design, except where a template's local
> theme sets a property of REQ-RPT-103e.

REQ-RPT-097, the schema's name. §6.2 and §8 name the same identifier, and both follow.

Now:

> `cartulary.reporting_toolchain_snapshot.v2` MUST bind every toolchain and
> environment value that affects generated or rendered bytes.

Proposed:

> `cartulary.reporting_toolchain_snapshot.v3` MUST bind every toolchain and
> environment value that affects generated or rendered bytes. Version 3 removes
> the members of version 2 that named Slidev and a browser. A bundle that holds
> version 2 is not a supported input, and nothing converts one.

Table 20-A. In the `schema_id` row `v2` becomes `v3`, and five rows go.

Now:

> | `slidev_version` | string | Yes | Yes | None | Required when `output_kind='slidev'`; otherwise null. |
> | `chromium_version` | string | Yes | Yes | None | Required when browser rendering occurs; otherwise null. |
> | `chromium_executable_path` | `bundle_path` | Yes | Yes | None | Required render-sandbox path when browser rendering occurs; otherwise null. |
> | `chromium_executable_sha256` | `sha256_hex` | Yes | Yes | None | Required when browser rendering occurs; otherwise null. |
> | `browser_launch_args[]` | array | Yes | No | `[]` | Exact ordered array emitted by the Core 04 render sandbox profile; templates and release requests MUST NOT set or extend it. |

Proposed: the five rows are removed.

Table 20-B, one row, which goes.

Now:

> | `browser_launch_args[]` | `[]` | Exact Core 04 sandbox profile array | Core 04 render sandbox profile only | Materialize `[]`. |

Proposed: the row is removed.

REQ-RPT-098b and REQ-RPT-099.

Now:

> Renderer
> and browser presence must agree with the bundle's source and rendered roles;

Proposed:

> Renderer presence must agree with the bundle's source and rendered roles;

Now:

> across undeclared host machines, font sets, locales, timezones, Chromium
> executables, or viewport settings.

Proposed:

> across undeclared host machines, font sets, locales, timezones, renderer
> installations, or viewport settings.

REQ-RPT-103e, two places.

Now:

> Local theme assets use `reporting_theme_css_v1`, a closed presentation profile
> over the installed `default` theme. They do not install a Slidev package, expose
> internal component selectors, or supply executable setup.

Proposed:

> Local theme assets use `reporting_theme_css_v1`, a closed presentation profile
> over the slide kit's default look of a report. They do not install a package,
> expose internal selectors, or supply executable setup.

Now:

> the
> confined browser MUST successfully decode and load every declared font before
> PDF production.

Proposed:

> the confined renderer MUST successfully decode and load every declared font before
> PDF production.

§22, local images.

Now:

> These checks precede sandbox launch;
> browser decoding and successful image load remain required before PDF capture.

Proposed:

> These checks precede sandbox launch; the renderer MUST still decode every image
> before the PDF is kept.

Table 24-C, three rows.

Now:

> | Network | Only loopback connections required to drive the local renderer are allowed; non-loopback DNS, TCP, UDP, and HTTP(S) attempts fail. |

Proposed:

> | Network | None. Every connection, lookup and listening socket of the renderer fails, loopback included. |

Now:

> | Filesystem read | Only render working directory, declared template pack directory, pinned package store, declared local assets, and the complete installed runtime admitted under Core 04 REQ-04-046c (Node, headless shell, launcher, shared libraries, local fonts and their configuration). Private namespace kernel interfaces required by these executables grant no host-file or host-process visibility. |

Proposed:

> | Filesystem read | Only render working directory, declared template pack directory, pinned package store, declared local assets, and the complete installed runtime admitted under Core 04 REQ-04-046c (Node, launcher, shared libraries, local fonts and their configuration). Private namespace kernel interfaces required by these executables grant no host-file or host-process visibility. |

Now:

> | Browser content | No iframes, remote embeds, scripts, arbitrary Vue, Monaco, Twoslash, code runners, or external fetch behavior. |

Proposed:

> | Drawn content | Text and passive drawings only: no script, frame, embed, component or code runner of the input runs, and nothing is fetched. |

REQ-RPT-119a, whole.

Now:

> The render sandbox loopback allow-list is closed. Allowed network activity
> is limited to TCP connections from renderer child processes to a loopback
> address (`127.0.0.1`, `::1`, or `localhost` resolving only to those
> addresses) on a port allocated by the render supervisor for the same render
> attempt. DNS resolution is allowed only for `localhost`; any other DNS query
> is a non-loopback outbound attempt. UDP is forbidden except operating-system
> loopback name-resolution mechanics required to resolve `localhost` to
> loopback. A connection to a loopback port not allocated for the same render
> attempt MUST fail with `failure_code='security_sandbox_violation'` and
> `reason_code='loopback_not_declared'`. A non-loopback DNS, TCP, UDP, HTTP,
> or HTTPS attempt MUST fail with `failure_code='remote_asset_reference'` and
> `reason_code='outbound_request_observed'`.

Proposed:

> The render sandbox admits no network destination. An attempt to connect to or
> listen on a loopback address MUST fail with
> `failure_code='security_sandbox_violation'` and
> `reason_code='loopback_not_declared'`. A DNS query and a non-loopback TCP, UDP,
> HTTP, or HTTPS attempt MUST fail with `failure_code='remote_asset_reference'` and
> `reason_code='outbound_request_observed'`.

REQ-RPT-119b and Table 24-D. The schema becomes `render_sandbox_observation.v2` wherever this NLSpec names it: `observation_kind` loses `loopback_allowed`, and the members `allowed` and `loopback_port_ref` go, since nothing is allowed. The sentence after the table.

Now:

> If a render attempt performs browser rendering and emits no sandbox
> observation evidence, validation MUST fail with

Proposed:

> A render attempt that starts the renderer ends with the supervisor's closing
> observation record, which says that the sandbox was in force and lists the
> observations, or none. If that record is missing, validation MUST fail with

REQ-RPT-121, one step.

Now:

> serialize `slides.md` under §18; render the admitted PDF output according to
> §7.5 and §22;

Proposed:

> serialize `slides.md` under §18; draw the admitted PDF output from the deck model
> under REQ-RPT-092a, according to §7.5 and §22;

Tables of §§26 and 27, three rows.

Now:

> | `RPT-FIX-058` | Browser render with loopback access, undeclared loopback access, non-loopback DNS, and missing sandbox evidence. | Declared loopback is allowed; undeclared loopback fails with `loopback_not_declared`; non-loopback fails with `outbound_request_observed`; missing evidence fails with `sandbox_observation_missing`. |

Proposed:

> | `RPT-FIX-058` | A render whose renderer tries a loopback connection, a loopback listener, a DNS query and a non-loopback connection, and one whose closing observation record is missing. | Each loopback attempt fails with `loopback_not_declared`; each other attempt fails with `outbound_request_observed`; the missing record fails with `sandbox_observation_missing`. |

Now:

> | `RPT-AC-TOOLCHAIN-001` | Missing or changed font manifest, locale, timezone, Chromium digest, viewport, or render command changes validation result or bundle hash as specified. |

Proposed:

> | `RPT-AC-TOOLCHAIN-001` | Missing or changed font manifest, locale, timezone, renderer installation, viewport, or render command changes validation result or bundle hash as specified. |

Now:

> | `RPT-AC-SANDBOX-003` | Sandbox observations use `render_sandbox_observation.v1`; declared loopback is allowed, undeclared loopback and non-loopback attempts fail with exact reason codes, and raw URLs are not retained. |

Proposed:

> | `RPT-AC-SANDBOX-003` | Sandbox observations use `render_sandbox_observation.v2`; loopback and non-loopback attempts fail with exact reason codes, and raw URLs are not retained. |

**Testing harness.** Five places.

Now:

> A Go row invoking the checkout's Reporting stage MUST declare both frontend producers,
> reserve `renderer_browser` capacity, and use exclusive process isolation.

Proposed:

> A Go row invoking the checkout's Reporting stage MUST declare the frontend
> dependency producer, reserve `report_renderer` capacity, and use exclusive
> process isolation.

Now:

> the report-renderer-build operation, use exclusive process isolation, and reserve
> `renderer_browser` capacity. The build producer depends on the frontend and
> browser preparation producers and supplies the content-bound installation.

Proposed:

> the report-renderer-build operation, use exclusive process isolation, and reserve
> `report_renderer` capacity. The build producer depends on the frontend
> preparation producer and supplies the content-bound installation.

Now:

> A Vitest `renderer-node` integration row that inspects the installed adapter's
> browser content MAY declare the same producer with exclusive process isolation
> and `renderer_browser` capacity.

Proposed:

> A Vitest `renderer-node` integration row that inspects what the installed adapter
> draws MAY declare the same producer with exclusive process isolation and
> `report_renderer` capacity.

Now:

> and the Node executable and Chromium headless shell
> directory it copies (amended 2026-12-01, G158:

Proposed:

> and the Node executable it copies (amended at adoption, AL-18: no browser is
> copied; amended 2026-12-01, G158:

Now:

> the pinned renderer packages, Node, Chromium, local fonts, and their declared
> native libraries.

Proposed:

> the pinned renderer packages, Node, local fonts, and their declared native
> libraries.

#### AL-18b, nothing in a report is cut

All in Reporting. Table 17-A, one row.

Now:

> | `expected_export_page_count` | `finite_integer` | Yes | No | None | Sum over slides of `1 + click_steps.length`. |

Proposed:

> | `expected_export_page_count` | `finite_integer` | Yes | No | None | Sum over slides of `1 + click_steps.length`: the number of page states (REQ-RPT-096) and the least number of pages in the PDF. |

A new requirement after REQ-RPT-096.

After:

> A slide with `N` click steps MUST export `N+1` page states: base state plus
> one state after each ordinal. A rendered PDF whose page-state count differs
> from this rule MUST fail with `failure_code='slidev_export_failed'` and
> `reason_code='click_export_page_count_mismatch'`.

Proposed:

> **REQ-RPT-096a**
> Everything a slide holds MUST be visible in the PDF, in each page state that
> shows it. Nothing is cut at a page's edge, drawn over other content or left out.
>
> - Content that does not fit on a page goes on, in its order, on as many further
>   pages of the same slide as it needs. Each repeats the slide's title, and a page
>   that goes on with a table repeats its header row.
> - A page ends between two lines of text. A table row that fits on a page of its
>   own is not divided.
> - A diagram or an image is drawn whole and in proportion, never larger than its
>   own size, and smaller where a page does not hold it. Where the room left on a
>   page would make it smaller than a page of its own, it starts a further page.
> - A word, address or path that is wider than its column goes on in the next line.
>
> A page state has every page its slide has, so the PDF holds the pages of one state
> together, in slide order and then in step order. REQ-RPT-096 counts states and not
> pages. The bounds of Table 25-A hold for the whole PDF.

§26, a new row after the last fixture, and §27, a new row after `RPT-AC-DECK-003`.

Proposed:

> | `RPT-FIX-085` | A deck with a timeline of 12 rows of two lines, 30 notes on one slide, a table of 12 columns with long addresses, a list nested three deep, a flowchart of 80 boxes, a sequence of 60 messages, a PNG larger than a page, and a slide with three steps that needs two pages. | Every text of the deck model is in the PDF's text, and in each of its page states where the slide shows it. No text or drawing lies outside a page or over another. Each further page repeats the title and, for a table, its header row. |

Proposed:

> | `RPT-AC-DECK-004` | Everything a slide holds is visible in the PDF under REQ-RPT-096a, with further pages where one does not hold it. |

#### What the maintainer should know before adopting

1. **Generated reports lose content today (F-155).** A timeline of 12 rows
   of two lines prints 7. Of 30 notes, 16 print. A flowchart of 15 boxes
   shows 10 of its 14 labels, and a sequence of 12 messages prints as a
   blank page. Nothing says so to the analyst. This is a fault of what is
   on `main`, whatever happens to Chromium, and AL-18b is its repair.
2. What was tried (F-154). Seven decks, a full sample report, 50 sample
   diagrams of every type and 14 of the sizes a report holds were drawn
   without a browser. The report's SVGs had the size, the texts and the
   number of parts of Chromium's in 14 of 14.
3. What is not met yet. REQ-RC-132a asks for 1 pixel, which RC-FIX-128
   already asks of one slide. In the trial about 70% of the characters in
   seven decks stood within that, the rest up to 4.5 pixels off, and long
   web addresses and file paths broke at other places than in the browser. The build has to
   close this. If it cannot, the number comes back to you.
4. Today's builder does not quite show what prints either. In the test
   browser it rounds the width of letters, so the end of a long line stood
   up to 26 pixels from where true widths put it. Other browsers may
   round differently; none was tried. REQ-RC-132a ends that.
5. What it costs. The slide kit gets a layout of its own, which has to
   stay in step with what the builder shows. Mermaid runs on a stand-in
   for a browser's page, so each Mermaid upgrade has to be checked
   against it. `timeline TD` came out 20% taller, and the cause is
   not found.
6. New libraries, each needing your word before the build (Q-22). The
   trial used `jsdom`, `fontkit`, `linebreak`, `bidi-js` and `svgpath`,
   all MIT. What they bring along is permissive too. Three small ones
   carry no license file in their package (`saxes`, `dfa`, `brotli`), so
   their texts have to come from their projects.
7. What it gains. No browser ships or has to be kept patched: about
   261 MB of a 1,007 MB renderer. Slidev and Vite leave with it, which
   are much of another 596 MB. How much was not measured.
8. What it does not settle. Node needs the C library and the sandbox is
   `bubblewrap`, both LGPL (F-152), and the PostgreSQL and SeaweedFS
   images hold GPL tools. Each needs its source supplied or a
   replacement, with or without this unit (F-156, Q-21).
9. Reports will look different: the slide kit's look in place of
   Slidev's default theme. Their reference outputs are made again. A
   stored report keeps its bytes, but one rendered before the change
   fails the new check of its toolchain record. No release outside tests
   is known.
10. The sandbox gets stricter. The renderer needs no connection at all,
    so the one it has today, to itself, is closed. Case text still runs
    through Mermaid's code, so the sandbox stays.
11. A large diagram prints whole and small. The trial's flowchart of 60
    boxes is complete and hard to read on one page. The unit does not
    divide a diagram, and the analyst is not warned.
12. Not tried: a template's own fonts, colors and logo; images in a
    report; a slide with covered screenshots; Arabic and Japanese, which
    no deck font holds today either.

#### Notes for the reader of the draft

- The output kind stays named `slidev`, and `slides.md` stays in the
  bundle. Nothing in the product reads it after AL-18a. Dropping both is
  Q-23: it changes Core 01's vocabulary, the API and a database check, so
  it needs a migration and your separate word.
- `viewport_css_px` and `device_scale_factor` keep their names though no
  viewport is left. Templates hold the first one too (Table 21-F), and a
  new name would change their manifest for no gain.
- Stage names and failure codes with `slidev` in them stay, for the same
  reason as the output kind.
- REQ-RC-132 itself needs no change. It names the slide kit, the installed
  renderer and no browser.
- REQ-04-046a stays: it forbids egress beyond loopback, and REQ-RPT-119a
  is stricter.
- REQ-04-046d and AC-680 name Vue and Slidev as text that is shown as
  typed. They stay as tests of hostile text.
- The harness's `renderer_browser` becomes `report_renderer`. The
  name is in the execution topology and the work estimates, so the build
  changes both and generates again.
- Core 05 and the harness sentences on the test browser are about tests
  and stay. Table 29-A's rows hold as they are. (Corrected at adoption:
  one row changed, see the list at the head of this section.)
- §28's research rows on Slidev's export command are history and stay.
- For the build, WS-24:
  - One layout for both hosts is the clean form: the kit computes where
    every line stands, the PDF writes it, and the builder draws the same
    lines at the same places. Text drawn by the browser at the kit's
    places had the same line width to 0.1 pixels for Latin text, and
    2.2 pixels for one line of Greek, Cyrillic and accents.
  - The in-place text editor then needs the kit's line breaks too, or
    Design §13.2's 1 pixel fails when editing starts. This is the
    hardest part and is not tried.
  - `text-rendering: geometricPrecision` gives the browser true letter
    widths.
  - A diagram's stand-in has to answer `ex` units and `CSS.supports` for
    colors rightly. Both were faults of the trial.

## 8. Workstreams

| Workstream | Gap | Depends on | Status |
| --- | --- | --- | --- |
| WS-0 Baseline and pins | All | None | DONE 2026-12-26 at `c113eaef6`; two rows left to WS-10 and WS-V (section 3.3, item 1) |
| WS-S Specification units | G-3, G-5 to G-10, G-12 to G-14 | The decision each unit waits on | DONE 2026-12-29: AL-2, AL-3, AL-4, AL-8 and AL-10 adopted and applied 2026-12-26 (section 7.1), AL-4a after them (section 7.9), and AL-11 on 2026-12-27 (section 7.10); AL-1, AL-5, AL-6 and AL-12 to AL-15 were adopted later, each in the parts its section names (sections 7.11 to 7.17); AL-7 was adopted and committed 2026-12-29 (section 7.18); AL-9 was adopted and committed the same day (section 7.19). No unit is left to draft |
| WS-1 Diagram colors | G-1 | WS-0 | DONE 2026-12-26, commit `0fba5600a` on `rb-authoring-ws1-diagram-colors`, on `main` since the merge `0ce536b91`; its goldens were refreshed by WS-2 (K-18) |
| WS-2 Ribbon icons | G-2 | WS-0 | DONE 2026-12-26, commit `eb6a79c08` on `rb-authoring-ws2-ribbon-icons` above WS-1's commit, on `main` since the merge `0ce536b91`; nine goldens refreshed |
| WS-3 Symbols font | G-3 | WS-0, Q-3, Q-10, Q-11 and AL-1b, all met on 2026-12-27; AL-1a and AL-12, adopted 2026-12-27 | DONE 2026-12-27, on `main` since the fast-forward of that day: commit `6f2cee4e3` on `rb-authoring-ws3-symbols-font`, above `a95e59b84` (G-3, section 12) |
| WS-4 Third-party notices | G-4 | WS-0; AL-11 for the Go half | DONE 2026-12-27, on `main` since the merge `0ce536b91`: the reporting runtime and the web client carry their texts (commit `a7926e039` on `rb-authoring-ws12-diagram-types`, above WS-12's commit); the image holds the Go binaries' texts and `gcc-16-base` is pinned (commit `b98cc5a7b` on `rb-authoring-ws4-go-license-texts`, above it) |
| WS-5 Charts | G-5 | WS-1, AL-2 | DONE 2026-12-26, commit `5cb651729` on `rb-authoring-ws5-charts` above WS-2's commit, on `main` since the merge `0ce536b91`; it also repairs a browser row WS-2 left failing (F-23) |
| WS-6 Diagram icons | G-6 | WS-1, WS-4, AL-3 | DONE 2026-12-27, on `main` since the merge `0ce536b91`: commit `baf9fa7de` on `rb-authoring-ws6-diagram-icons`, above `b98cc5a7b` |
| WS-7 Diagram text editor | G-7 | WS-4, AL-4 | DONE 2026-12-27, on `main` since the merge `0ce536b91`: commit `cd4625356` on `rb-authoring-ws7-diagram-text-editor`, above `baf9fa7de` |
| WS-8 Text form | G-8 | Q-1 and Q-2, answered 2026-12-28; AL-5, adopted 2026-12-28 | DONE 2026-12-28, on `main` since the merge `5efa0f2a4`: commit `8a5920047` on `rb-authoring-ws8-text-form`, above `f2e547249` (G-8, section 12) |
| WS-9 Colored code | G-9 | WS-4, WS-8, AL-6; Q-15 answered 2026-12-29 (D-81) | DONE 2026-12-29, on `main` since the merge `46999753b`: commit `5745ab600` on `rb-authoring-ws9-colored-code`, above `5225a880f` (section 12). The slide kit's own reader for seven languages and six inks, the `language` member through the kit, the server and the builder's text field, corpus revision 5 and two captures; no dependency (F-111, D-83 to D-88, K-72) |
| WS-10 Visual text editing | G-10 | WS-2, WS-4, WS-8; AL-7, adopted 2026-12-29 (section 7.18); Q-16, answered the same day (D-92) | DONE 2026-12-29 at `47a87c077` and `10a3f2e65`, on `main` since the merge of the same day (section 12) |
| WS-11 Renderer PDF library | G-11 | WS-0, Q-6 | NOT PLANNED: Q-6 answered 2026-12-27, the renderer stays on `pdf-lib` 1.17.1 |
| WS-12 Further diagram types | G-12 | WS-1, WS-5, AL-8 | DONE 2026-12-27, commit `ecfbc60d2` on `rb-authoring-ws12-diagram-types` above WS-5's commit, on `main` since the merge `0ce536b91` |
| WS-13 Tables in slide text | G-13 | WS-8, WS-10; AL-9, adopted 2026-12-29 (section 7.19); the tables package, authorized the same day (Q-17) | DONE 2026-12-30, merged into `main` (section 12) |
| WS-14 Marked changes | G-14 | WS-0, WS-4, AL-10 | DONE 2026-12-27, on `main` since the merge `0ce536b91`: commit `bce2e1ee6` on `rb-authoring-ws14-marked-changes`, above `cd4625356` |
| WS-15 Frame fonts by message | G-3 (Q-12) | WS-3 and AL-13, both met on 2026-12-27 | DONE 2026-12-27, on `main` since the merge `5efa0f2a4` of 2026-12-28: commit `f2e547249` on `rb-authoring-ws15-frame-fonts`, above `7ba097344` (G-3, section 12) |
| WS-16 Static file validators | G-3 (Q-13) | AL-14, adopted 2026-12-28 in both parts (Core 01 REQ-01-722, Core 04 AC-703) | DONE 2026-12-28, on `main` since the merge `6a1bcda09`: commit `4cd3a1874` on `rb-authoring-ws16-static-file-answers`, above `6fbf2418a` (G-3, F-79 to F-83, D-63, D-64, section 12) |
| WS-17 HTTP/2 offer | K-54 | None since AL-15 was adopted on 2026-12-28 (D-69) | DONE 2026-12-28, on `main` since the merge `c8e96db84`: commit `7e0f6cb07` on `rb-authoring-ws17-http2-offer`, above `8f0d08aa6`; the listener meets Core 04 REQ-04-177, and a row placed `fast` tests AC-704. Owner `platform.httpruntime`, outside the builder (F-93 to F-96, D-70, D-71, K-62 to K-64, Q-14, section 12) |
| WS-18 WebSocket answer over HTTP/2 | K-62 | None: Q-14 was answered on 2026-12-28, and no unit is needed (F-97, D-72) | DONE 2026-12-28, on `main` since the merge `c8e96db84`: commit `85050982b` on `rb-authoring-ws17-http2-offer`, above `7e0f6cb07`; `ws.Accept` answers a request that did not arrive over HTTP/1.x with a plain `400`, before the library; a case in the wrapper's registered test proves it over HTTP/2, and the cases beside it open a WebSocket over HTTP/1.1 as before. Owner `platform.ws`, outside the builder (F-98, D-73, K-65, section 12) |
| WS-19 Package tool staging test | K-67 | None: K-67 was answered on 2026-12-28, and no unit is needed (F-101, D-76) | DONE 2026-12-28, on `main` since the fast-forward of that day: commit `c309dd686` on `rb-authoring-ws19-package-staging-test`. The fixture copy as one exported function with a reads directive, fixed staged names in place of arguments (D-77), and a case in the tool's own test that performs the copy. Proved by the row `package_readiness_contract`, three planted defects and the three smoke rows (F-102). Owner `harness.release`, outside the builder |
| WS-20 WebSocket wrapper row in `make check` | K-65 | WS-19 committed, met 2026-12-28; no unit by the plan's reading of TH-HARNESS-REQ-066 (F-103) | DONE: built 2026-12-28 in the worktree, committed on 2026-12-29 as `a09138b64` and on `main` since that day: one word in the row's family file and the regenerated render index (D-78, F-105). Owner `platform.ws`, outside the builder |
| WS-21 A deck's digest held by the database | F-133 | Q-18, answered 2026-12-31; no unit | DONE 2026-12-31: `830799245`, merged into `main` the same day (section 12) |
| WS-22 One permissive layout | D-112, F-142 to F-144 | AL-17 adopted (Q-19), met 2026-12-31 | DONE 2026-12-31: `9e45b686f`, merged into `main` the same day. `elkjs` is in nothing that ships, the slide kit's layout draws every flowchart and state diagram in decks and generated reports, and its lines meet REQ-RC-115a (F-145 to F-150, D-113 to D-115, section 12) |
| WS-23 No `lightningcss` in the renderer | D-116, F-151 | Q-20 answered for it, met 2026-12-31 | DONE 2026-12-31: `4b96324cc`, merged into `main` the same day. Every npm package in the built renderer is under a permissive license, and the installed license test fails when one is not (section 12) |
| WS-24 No web browser in the renderer | D-117, D-118, F-154, F-155 | AL-18 adopted, met 2027-01-01; its packages authorized (Q-22), open | NOT STARTED. Decks, report PDFs and SVGs drawn by the slide kit's own layout; Slidev, Vite and Chromium out of the installation; further pages for a full slide; a test that compares the builder's slide with the exported page (section 7.22) |
| WS-V Closing validation | All | Every workstream above | DONE 2026-12-30 on `ebf8431dc` (section 12); `make release-check` passed later that day on `8bfda7936` |

WS-4 comes before the first workstream that bundles a new package, so each
library arrives with its notice. Since 2026-12-27 that holds for an npm
package: the web client's text and the installation's files follow from
what is bundled and installed. WS-6, WS-7 and WS-14 add npm packages and
no Go module, so the Go half does not hold them.

WS-11 is not planned: Q-6 kept the renderer on `pdf-lib` 1.17.1.

WS-12 reuses WS-5's way of adding a type. WS-13 is the last of the text
workstreams. WS-14 waits on WS-4 because it bundles a library, and on no
other builder workstream.

WS-15 follows from Q-12 and serves G-3's follow-on. It adds no package
and no font.

WS-16 follows from Q-13 and serves G-3's second follow-on. It changes
the server's static file handler and adds no package.

### 8.1 WS-0, baseline and pins

All scratch work is outside the tree. Exit: each item below is recorded
with its figure. Section 3.3 holds the figures and section 12 the entry.

1. The owner IDs and rows that cover the builder, the slide kit, the deck
   export and their visual rows, and a passing baseline of each, with the
   explicit-only visual rows.
2. Sizes today, raw and compressed: the entry chunk, the chunk that holds
   the builder, and the diagram frame document.
3. A scratch deck with ✓, ✗, ⚠ and the other symbols analysts use, exported
   through the product's renderer runtime: which print as boxes. The
   symbols font's coverage of that list, and the font that holds any it
   lacks.
4. One bar and line chart and one pie chart drawn with the deck profile and
   converted: the keywords the pinned Mermaid accepts, anything the
   conversion refuses, and byte identity across two drawings.
5. One flowchart box with an icon from an inline pack, under ELK and under
   the placed layout: the conversion's result, and the icon in a scratch
   PDF.
6. For each candidate package: exact version, license field, license file,
   and size in the bundle. For each language of D-5: that its grammar loads
   under the JavaScript regex engine.
7. What already ships: license banners kept in the built bundle, license
   files in the renderer's package directory and browser, and the Go
   modules linked into each binary.
8. Whether a jsdom row can type into a ProseMirror view and a CodeMirror
   view, tried in a scratch project.
9. Where the server, the contracts and the fixtures name `markdown`, to
   size WS-8.
10. The tool that writes the font manifest and the font notice.
11. Both PDF libraries over the same inputs, in a scratch project: the
    renderer's PDF tests run against the fork; one deck export and one
    generated-report export normalized by each library, compared by bytes
    and by pages; the server's reader run over the fork's output; the
    defaults of the fork's added options; and the fixtures that pin a
    PDF's bytes or digest.
12. One quadrant chart, one Sankey diagram and one fishbone diagram, as
    item 4: drawn with the deck profile and converted, twice to the same
    bytes. For the Sankey, the link colors that draw without a gradient,
    and what the conversion does with the links' blend style.
13. Both notice tools, in a scratch copy: whether `rollup-plugin-license`
    runs under the web build's bundler and names the packages whose
    modules the bundle holds; whether `go-licenses` runs offline over the
    three binaries; whether each writes the same bytes twice; and each
    list beside the release license report.
14. `prosemirror-tables` and `diff` by the measures of item 6, and a table
    cell typed into from a jsdom row, with item 8.

### 8.2 Exit criteria of the other workstreams

Each of WS-1 to WS-15 exits when its gap's "Passes when" holds, its targeted
rows pass, each new test fails under a mutation, and this tracker records
the result. WS-S exits when every unit is adopted, dropped, or recorded as
waiting on a named decision. WS-V runs the affected rows over the whole
diff, the rows outside `make check` that the diff touches, and one
`make check`. `make release-check` follows only if the maintainer asks, and
only after every issue has passed in isolation; WS-3 and WS-4 change the
image's contents, which is the reason to ask.

### 8.3 Remaining work, for a thread that takes this plan over

Written on 2026-12-29 at the maintainer's word, so that another thread
can finish the plan. It says what is left, in what order, what each step
waits on, and where its facts are. It repeats no finding: the sections
it names hold them. If this section and a later entry of section 12
disagree, the entry is right and this section is corrected.

#### Where the plan stands

- Done and on `main`: WS-0 to WS-10 and WS-12 to WS-20. WS-11 is not
  planned (Q-6).
- Left in the order: nothing. WS-V passed on 2026-12-30 (step 9).
- When this section was written `main` stood at `3c93b9580`. Each of
  the 26 branches named `rb-authoring-*` is an ancestor of it, so no
  work has to be taken from a branch. `origin/main`, as last fetched,
  stood at `3b75c0d26`, 18 commits behind. This plan's thread pushed
  nothing.
- Adopted text on `main`, with AL-9: Report Composition 2.14.0 and
  Design 0.29.0. Core 04 carries no version.
- Libraries the plan added: CodeMirror 6 for the diagram text field
  (WS-7), `diff` 9.0.0 (WS-14), six packages of ProseMirror for slide
  text (WS-10, D-92, D-96) and `prosemirror-tables` 1.8.5 for tables in
  it (WS-13, D-101).
  Decided against: Shiki (Q-15) and `@cantoo/pdf-lib` (Q-6).
- The thread that wrote this worked in the worktree
  `.claude/worktrees/rb-authoring-ws0`. A thread that takes over makes
  a worktree of its own at `main`'s tip and leaves that one alone. It
  holds nothing that `main` lacks: this tracker was its one
  uncommitted file, and is committed with this section (step 1).
  K-40's leftover folders are in that worktree.
- The main checkout often holds other sessions' uncommitted work, with
  Core 04, Appendix J and the generated render index among it. Read its
  status before a step there. This plan edits no source there and runs
  no Make there but `make lint-markdown`.

#### The order

| Step | Work | Waits on | The maintainer's word |
| --- | --- | --- | --- |
| 1 | Done 2026-12-29: this tracker's entries from the draft of AL-7 on are in the commit that holds this section, built on `main`'s tip for a fast-forward of `main`. | Nothing | Given on 2026-12-29 |
| 2 | Done 2026-12-29: K-73, a prototype of the in-place editor beside the slide kit's drawing, in scratch space (F-115 to F-118). | Nothing | Given on 2026-12-29 |
| 3 | Done 2026-12-29: Q-16, ProseMirror is authorized as a dependency of the web client (D-92). | Nothing | Given on 2026-12-29 |
| 4 | Done 2026-12-29: WS-S: AL-7 is adopted in all three parts, and its text is committed on `main` with this tracker (section 7.18). | Nothing | Given on 2026-12-29 |
| 5 | Done 2026-12-29: WS-10, visual text editing (G-10), is built and merged into `main`. | Nothing | Given on 2026-12-29 |
| 6 | Done 2026-12-29: WS-S: AL-9, the table (G-13), is drafted in section 7.19. | Nothing | Given on 2026-12-29 |
| 7 | Done 2026-12-29: `prosemirror-tables` is authorized (Q-17) and AL-9 is adopted in all three parts. Its text is committed on `main` with this tracker (section 7.19). | Nothing | Given on 2026-12-29 |
| 8 | Done 2026-12-30: WS-13, tables in slide text (G-13), is built and merged into `main`. | Nothing | Given on 2026-12-30 |
| 9 | Done 2026-12-30: WS-V, closing validation, passed on `ebf8431dc`. | Nothing | Given on 2026-12-30 for `make check`, and later that day for `make release-check` |

Step 8 is the last in the order the maintainer
chose (Q-4, D-79), and the plan can end before them.

#### Step 1, this tracker

Done on 2026-12-29, at the maintainer's word. The entries of section 12
from the commit of WS-9 on, section 7.18, this section, and the rows and
lines they changed are one commit of this file, built in the worktree
on `main`'s tip for a fast-forward of `main`. A thread that reads this
on `main` has all of it.

#### Step 2, the prototype (K-73)

Done on 2026-12-29, in scratch space, with no project file changed.
F-116 has what was drawn and measured, F-115 the packages, F-117 a
defect of the slide kit that it found, and F-118 what the builder has
to handle itself. AL-7b's sentence was redrafted (D-90). The
prototype's files are scratch and are not kept with the project; these
entries hold what WS-10 needs from them. Not tried: another browser
than the pinned Chromium, a real input method (K-75), the mouse, paste,
and the builder around the editor.

#### Step 3, Q-16

Done on 2026-12-29: authorized, for the seven packages of F-115 at
their versions there (D-92). `prosemirror-tables` is a later question
of its own (step 7).

#### Step 4, AL-7

Done on 2026-12-29. Adopted in all three parts: Report Composition
2.13.0, one clause of Core 04, Design 0.26.0, and an Appendix J
paragraph and row. Section 7.18 holds the unit, D-89 and D-90 its
choices. The four files are committed on `main` in one commit with
this tracker. No other session had a pending line in them by then.

Since WS-10 merged, `main`'s product meets AL-7a (K-74). The unit sets
no chord and does not say what Tab and Ctrl/Cmd+Z do in the text (D-89);
WS-10 chose them (D-93).

#### Step 5, WS-10

Done on 2026-12-29: built on the branch
`rb-authoring-ws10-visual-text-editing` in the worktree and merged into
`main`. The entries of section 12 on WS-10 have what was built, the
proofs and what is not verified;
F-119 to F-125 and D-93 to D-98 its findings and choices. What follows
is the brief it was built from.

Read first: G-10; F-10, F-11 and F-112 to F-118; D-90 and D-91; K-1,
K-2, K-15, K-60, K-72, K-74 and K-75; section 9; the adopted text of AL-7; and the other
threads' trackers under `docs/handoffs` for work on the builder since
2026-12-29 (K-60).

Baseline, before a file changes: the owner's rows; the visual rows,
with the explicit-only ones; and the typing measurement row
`module.reportcomposition.measurement.report_builder_typing_ack` on a
quiet host, which WS-0 left to this workstream (section 3.3, item 1).

What changes:

- First, the slide kit's lines without characters (F-117, D-91), with a
  test in the kit and the goldens run against it.
- `editor/SlideEditor.tsx`, which holds the text box of today; a new
  editor module and a text tools file; `editor/typingAcknowledgement.ts`;
  the builder's styles; and the slide kit's drawing vocabulary.
- The typed forms go. `readTyped` and `writeTyped` in
  `model/slideText.ts` and `setTypedText` in `model/deckEdits.ts` are
  used by eleven files of the builder: `model/starters.ts`, six test
  files and a test-support file among them.
- The tests that type a form, and the analyst guide, which describes
  the typed forms in its sections 3 and 5 (K-74). A test that typed into the text
  box keeps asserting the same behavior, through a command or a
  browser row (section 9).
- The unit and browser rows, the typing measurement row and its
  helper, which cannot time a text box taller than the slide (K-72),
  and the goldens.

What it must hold, beside G-10's "Passes when":

- The cases of `RC-FIX-131` and `RC-FIX-132`.
- The numbering rule: a list keeps its start, and the key of an event
  map keeps its numbers while its text is edited (F-112).
- The selector rule in the editor (F-114), and the empty paragraph as
  the editor's own state, not stored (F-113).
- The caret and composed text at the edges of a badge and a swatch,
  beside a hidden selector and in an empty item (F-118). The kit
  redraws a whole slide at each change, so the editor needs either a
  layer over the hidden block or a drawing that leaves its block alone.
  The prototype drew the same in both.
- An edit past a bound of Table 13-A is refused, as today.
- The editor's chunk loads when a text block is first edited, and its
  size is recorded against WS-0 item 2 (K-15).
- The library enters with exact versions, the lockfile written by
  `make frontend-lockfile-update`, its import boundary entry and its
  notice (sections 2 and 9). The web client's notice follows from what
  is bundled (WS-4); its browser row holds packages by name (K-28).
- Test support in `*TestSupport` files, with the three jsdom stubs
  (K-2), and every new test ID both rendered and read.

It exits as section 8.2 says. "How a workstream was run", below, lists
its checks.

#### Step 6, AL-9

Drafted on 2026-12-29 in section 7.19, in three parts: the table, its
tools and keys in Design, and cells copied outside the builder. What
this step was to settle, and where it is settled:

- The table's shape, its bounds and its column widths: AL-9a, D-99 and
  F-128.
- The keys and the ribbon: AL-9b. D-11's check is noted there.
- Paste: AL-9c changes AL-7a's rule for copied cells alone, and one
  clause of Core 04 with it.
- The deck document: no stored deck is refused, so no cutover follows
  and Q-2 is not asked again (D-100). The fixture corpus still gets a
  deck with a table, under section 9's rules for a stored form.

#### Steps 7 and 8, the tables package and WS-13

`prosemirror-tables` 1.8.5, MIT, added 27,449 bytes raw and 8,310
gzipped to the editor in WS-0 (item 14). Its authorization is a new
question, Q-17, which was answered on 2026-12-29: authorized at 1.8.5,
the registry's newest version that day (D-101).
G-13 holds WS-13's remediation, areas and "Passes when". It follows
WS-10 in every order, since the editor edits the table. F-126 and F-127
hold what the build needs to know about the package and the clipboard.
F-129 names the workbook's inert reader, which WS-13 reads before it
writes one, and the apostrophe it takes off a copied value. Before its
merge someone copies a range out of a real spreadsheet (K-76), and tries
Alt+F10 on a desktop (K-77).

Done on 2026-12-30: built on `rb-authoring-ws13-tables`, cut at
`9236d3f03`, and merged into `main` after the maintainer made both
tries. Section 12 has what was built and proved.

#### Step 9, WS-V

Section 8.2 defines it: the affected rows over the diff, the rows
outside `make check` that the diff reaches, and one `make check`.

- Each workstream so far ran its own affected rows and the rows
  outside the check set, on its own tree and again on its merge
  (section 12). The plan ran `make check` as a whole once, on the
  merged stack of 2026-12-27 (2,098 rows), and not since.
- WS-V therefore runs one `make check` on `main`'s tip in a worktree
  once the last workstream is merged, with the rows outside it that
  WS-10 and WS-13 reach.
- WS-0 left Recovery's browser row that reopens a deck to WS-V. A
  Recovery browser row that seeds a deck has run since (K-61, and
  among WS-9's rows). WS-V confirms it is the same row, or runs both.
  Confirmed 2026-12-30: one row does both, and it passed.
- `make release-check` ran on 2026-12-30 at the maintainer's word and
  passed. What this list said before: it runs only at that word. The
  reasons to ask: WS-3, WS-4 and the pin move of Q-9 changed what the image
  holds; WS-16 and WS-17 changed how the server answers; and K-57
  waits on it. The plan's one whole release check ran on 2026-12-27
  beside two other sessions' runs: one smoke passed, and two reached
  their time limit and passed alone afterwards. The three smoke rows
  passed on 2026-12-28 on K-66's tree.

Done on 2026-12-30, the release check included. Section 12 has the
runs and what did not run.

#### Beside the order

Small pieces that no workstream holds. Each is a step of its own, at
the maintainer's word:

- K-69 is closed: another session repaired both waits, as G-74 of the
  other-surfaces tracker. Commit `0794a4596`, on `main` since 2026-12-31.
- F-133, a deck changed outside the server opened as if it were sound:
  repaired by WS-21, which has the database refuse the change. Commit
  `830799245`, on `main` since 2026-12-31.
- K-68 is closed without a change: the list that leaves the deck out
  decides no run and no cache (F-140, D-110).
- K-71 is closed: the drawing row reads the ground of every
  text of each diagram type, and the one shortfall of ordinary use, a
  Sankey's names, is repaired (section 12).
- K-79 is closed: four faults of diagrams, all repaired.
  F-135 is repaired: commit `c0881686b`, on `main` since 2026-12-31.
  F-137 is repaired: commit `6eceeef7a`, on `main` since 2026-12-31.
  F-136 is repaired: commit `18442aa0e`, on `main` since 2026-12-31.
  F-138 is repaired: commit `11ca0b75a`, on `main` since 2026-12-31
  (section 12).
- K-78 is closed: commit `7300d7950`, on `main` since 2026-12-30
  (section 12).
- K-72 went with WS-10. K-57 stays open after the release check, which
  asks for two static files without a browser.

WS-22, which builds AL-17, is on `main` since 2026-12-31. WS-23, which
leaves `lightningcss` out of the PDF renderer, is there since the same
day, and no workstream is open. Since 2027-01-01 the rule on licenses
reaches the renderer's system libraries (D-117), so Chromium is to go.
Waiting on an answer: how far into the release package that reaches
(Q-21). AL-18 (section 7.22) takes Chromium out. It is adopted and on
`main` since 2027-01-01. WS-24 builds it and waits on a word for its
packages (Q-22). Q-23 can wait. Until WS-24 is
done the product ships Chromium, behind its specification, and generated
reports lose content with no sign of it (F-155, K-83).

Waiting on the maintainer, outside the steps: the review of the threat
model for HTTP/2 (K-64);
the release license report (K-16), the renderer row's cache key (K-30)
and the image's base (K-39), each harness or release work outside
this plan; the leftover folders of K-40; and K-55, which matters only
if a released build already serves the builder.

#### How a workstream was run

- One step at a time, each at the maintainer's word. A choice is put
  to the maintainer as a question with its options, the facts each
  rests on and a recommendation, and the answer is recorded with its
  words.
- A branch `rb-authoring-ws<n>-<name>` in the worktree, cut at
  `main`'s tip. No source edit while a run is in flight there.
- Checks, as the entry on WS-9 in section 12 has them: `make generate`
  and `make format`; `make lint` for the kinds the change touches;
  `make source-check` for schema, generated and catalog;
  `make frontend-fallow-static`; `make test-slice AFFECTED=check` over
  the changed paths; `make test-slice OWNER=module.reportcomposition`;
  the rows outside the check set that `make test-affected TARGET=ci`
  names, run by owner; and for a change of drawing,
  `make browser-e2e SUITE=visual` before and after, with a golden
  refreshed under the maintenance guide and its refresh recorded.
- Each new test is proved by a mutant that is planted, seen to fail
  it, and removed, with the file then compared with its copy.
- The tracker's entry is written before the commit and says what was
  not done and not run. The commit, the merge and each move of `main`
  wait for the maintainer's word. Nothing is pushed.

#### Landing on `main`

A commit reaches `main` by fast-forward from the worktree, never by a
build or an edit in the main checkout. A branch that is behind `main`
is merged at `main`'s tip in the worktree first. When the generated
render index conflicts, `make generate` on the merged tree writes it,
and the checks run again there.

The fast-forward runs under the harness's workspace lock, and only
when all of these hold:

- The worktree is at the commit and holds no other pending file.
- The main checkout is on `main`, at the commit the new one was built
  on, with nothing staged and no Make, Go, git or harness process at
  work in it.
- No path of the commit is pending in the main checkout. The one
  exception is the generated render index: its pending copy is kept as
  the commit's copy with the pending input hashes carried over and the
  digest computed again, and only when the pending copy differs from
  the committed one in input hashes and the digest alone.
- No path the commit adds exists there already.

Read back and recorded afterwards: the tree of `main`'s tip is the
tested tree; the status listing is the same before and after; the
patch id of the other pending changes is the same; the other modified
files are byte for byte as they were; and each landed file is the
commit's. The other sessions that work in the main checkout are then
told of the move.

#### Numbers

Last used: F-141, D-111, K-79, Q-18, AL-16 for a unit and WS-21.
`RC-FIX-135` is the last scenario number taken, by AL-9. The draft of
AL-16 names `RC-FIX-136`.

## 9. Execution rules

- A library enters the tree only inside the workstream that uses it, with
  its import boundary entry and its notice.
- The slide kit stays the one drawing path. No editor library draws slide
  content that the renderer does not draw with the same code.
- An SVG allowance beyond Reporting Table 24-E and Table 9-B is a security
  change. If WS-0 shows that charts or icons need one, AL-2 or AL-3 names
  it and states why it is passive.
- A test that typed into a text box keeps asserting the same behavior. If
  jsdom cannot drive the new editor, the assertion moves to a browser row
  and the catalog lists it; it is not dropped.
- New test support lives in `*TestSupport` files, and every new test ID is
  both rendered and read, as the selector contract lint requires.
- Documentation-only steps run `make lint-markdown` and nothing else.
- A workstream that changes a builder, slide kit or renderer file runs
  `make test-slice OWNER=module.reportcomposition` as well as the affected
  selection, because that selection holds no browser row (F-23).
- A workstream that changes a form other code sends or stores (the deck
  document, a route's request or response) also reads
  `make test-affected TARGET=ci` for its paths and runs the rows of other
  owners placed outside the check set that name `module.reportcomposition`
  as a collaborator, and searches Go and TypeScript fixtures outside the
  module for the form's member names. The affected check selection and the
  owner's slice hold none of those rows (F-90).
- A workstream that changes what the server does on every route (the
  listener, a response header, a limit) searches `contracts/` and
  `tools/release-evidence/` for sentences and clients that state or rely
  on the earlier behavior, by the names it removes and by the
  requirement's words. No test reads those sentences against the code
  (F-96).
- A change that adds or removes lines in a Go file searches
  `contracts/security/threat-model.v1.json` for the file's name: the
  model cites code by line, and nothing checks a citation (F-98).
- A change that renames or removes a file under `contracts/` or
  `fixtures/` searches every tracked file for the old path,
  `tools/release-evidence/` and `tools/renderprobe` among them, and
  runs the release smoke rows by name when a release tool reads the
  file: no check or ci selection holds those rows (F-99).

## 10. Risks

| Risk | Effect | Answer |
| --- | --- | --- |
| K-1. The editing view differs from the drawn slide. | The builder stops showing what prints while a block is edited. | The editor uses the slide kit's elements and classes; G-10's 1 px criterion. |
| K-2. jsdom cannot drive the editors. | Unit rows fail or prove nothing. | WS-0 item 8 found that jsdom drives both once three layout calls are stubbed. An assertion that needs real layout still moves to a browser row. |
| K-3. The harness has fonts the product lacks. | A symbols test passes while the product prints boxes. | G-3 reads the font that drew the glyph, and the PDF's font list. |
| K-4. A grammar does not load under the JavaScript regex engine. | A language of D-5 cannot be offered. | WS-0 item 6 found that all seven compile; the list of D-5 stands. |
| K-5. The diagram frame grows. | Slower first drawing. | WS-0 item 2 gives the baseline; WS-3, WS-5 and WS-6 record the frame's size and first-drawing time. WS-5: 12.2 percent larger, ready 50 to 90 ms later, a first flowchart no slower (G-5's result). The pie's parser is nearly all of it. WS-6: 0.17 percent larger, ready and a first flowchart no slower (G-6's result). |
| K-6. The passive conversion refuses chart or icon output. | G-5 or G-6 needs a new allowance. | WS-0 items 4 and 5 found none needed: icons and pie charts are admitted, and the bar and line chart needs one keyword the adopted table already allows. |
| K-7. The deck document change is wide. | WS-8 touches the server, contracts, fixtures and guides at once. | WS-0 item 9 counts 238 lines in 60 files; WS-8 is last so nothing else waits on it. |
| K-8. Other sessions edit the same documents. | A unit applied by line number lands in the wrong place. | Units are applied by matching quoted text, and files are written last. |
| K-9. The `elkjs` license needs more than a notice. | A step this plan cannot define. | Since Q-5 (2026-12-27) the notices carry its EPL-2.0 text and the address of its source. Since 2026-12-31 no legal reading is owed: `elkjs` is to go (D-112, AL-17). WS-22 took it out of everything that ships (F-146). Closed 2026-12-31, when that reached `main`. |
| K-10. A Mermaid upgrade renames a chart chunk. | The frame build fails. | The build already fails closed on a missing chunk name, and since WS-5 on a missing grammar name. |
| K-11. The fork reads or writes a PDF differently. | The server's reader refuses an export, a pinned digest moves, or an added option weakens a check. | Closed 2026-12-27: Q-6 declined the move. WS-0 item 11 found one byte of difference, the server's reader admitting the fork's output, and no pinned digest. G-11's criteria hold the options and the server's admission. |
| K-12. The Sankey draws only with gradients. | It needs an SVG allowance or is left out. | WS-0 item 12 found three link colors that draw without one; the profile sets one. |
| K-13. The table is adopted after the tree. | The document contract changes twice. | Happened. AL-5 was adopted on 2026-12-28 without AL-9, and the maintainer chose the order code, editor, tables (Q-4, D-79). The deck document changed with the tree (AL-5) and with a code block's language (AL-6), and changes again with the table. Those two were cutovers without a conversion, because no deck exists outside tests (Q-2). The table as drafted is none: it refuses no stored deck (D-100). AL-9 was adopted on 2026-12-29. Closed. |
| K-14. A notice tool does not fit the build. | The plugin fails under Rolldown, a tool needs the network, or the plugin's eight dependencies are more than the build should take for one file. | WS-0 item 13: `go-licenses` meets D-14's rule once pinned. The plugin cannot for the diagram frame (F-17), so a script serves the browser half. |
| K-15. The builder's chunk triples. | The three libraries are 258 KB gzipped beside a 121 KB chunk, so the builder opens more slowly for every deck. | Settled for WS-7 (D-31): the diagram text field and its library are a chunk of their own that loads beside the builder's, and the builder's own load grew by 1,958 bytes gzipped (G-7's sizes). Still recommended for the other two: the visual editor loads when a text block is first edited and the highlighter when a deck first draws a code block with a language. WS-9 needed no library (D-81). WS-10 loads its editor beside the builder instead (D-97), and section 12 has the sizes. |
| K-16. The release license report names no npm package (F-16). | G-4 has nothing to compare the browser half with, and a release reviewer reads an inventory without any npm package. | WS-4 compares with the lockfile and each package's own license field. The producer's repair is harness work outside this plan and waits on the maintainer. |
| K-17. Characters outside the deck fonts still differ. | After G-3 the canvas can show a symbol that the PDF prints as a box: twelve of the symbols tried, and any other character no deck font holds. | Planned in WS-3 since Q-10 was answered on 2026-12-27: a closing face draws the box on the canvas too (F-56, G-3). Closed 2026-12-27 by WS-3: a character no deck font holds is drawn from the closing face on the builder page, in a flowchart label drawn by the frame, and in the PDF (G-3's result). |
| K-18. The visual rows cannot see a diagram's colors change. | WS-1 changed eight builder captures and every visual row still passed, so the committed goldens show the old colors, and a later color regression would pass too. | The slide kit drawing test holds the exact colors. The next change that fails those captures' comparison refreshes them, and its reviewer should expect the grey boxes. WS-2 was that change: on 2026-12-26 its refresh replaced all eight on its branch, and `main` keeps the old ones until that branch is merged. The rule stays for later color changes. |
| K-19. The ribbon has no spare width at the base size. | Before WS-2 a selected block left 23 pixels of the ribbon's row free at 1280 x 720. With icons, every editing state but the image's takes one more row at that size, and a row draws a height-bound slide about 6 percent smaller (G-2). G-5, G-6 and G-10 add ribbon tools. | A workstream that adds a ribbon control measures the ribbon's height and the slide's drawn size at the four supported sizes, before and after, as G-2's result does, and puts any further row to the maintainer before it refreshes a golden. |
| K-20. A drafted unit goes stale before it is adopted. | Another session is editing Design and Appendix J in the main checkout, and Composition is open to the same. A replacement made from a stale quote fails to apply or lands in the wrong words. | Each unit quotes the adopted words it replaces. The script that matched the quotes is rerun against the files as they stand before a unit is applied, and a unit whose quote no longer occurs once is redrafted (section 7.1). |
| K-21. The Mermaid patch is not carried across an upgrade. | The parser chunk's name changes with every Mermaid build, so the hunk no longer applies, and the telemetry conformance check fails on the built frame. | The frame's README names the hunk and the check. The failure is loud: `pnpm` refuses a patch that does not apply, and the check names the frame document. |
| K-23. The Sankey plan and Mermaid's layout drift apart. | The plan repeats d3-sankey's column rule, and the height it leads to allows for the profile's node padding. A Mermaid upgrade that changed either would leave a tall column without room again, or size a drawing for columns it does not have. | The profile names the alignment and the padding, so a changed default does not reach a deck. The drawing test holds the plan's columns and every node's height against what Mermaid draws, for seven shapes (G-12's result). |
| K-24. Mermaid misdraws text of the three further types that the kit does not check. | A drawing shows something other than its text, or the browser logs an error that fails a browser row. | As for K-22. One hundred and thirty-six texts were drawn with the kit and 86 of them with the built frame (G-12's result); the behaviors of F-30 that draw without an error are in the guide. |
| K-22. Mermaid misdraws chart text the kit does not check. | A chart shows something other than its numbers, or the browser logs an error that fails a browser row. | The kit's drawing test and every browser row fail on an error the browser reports. Thirty-eight edge cases were tried on the built frame (G-5's result); the four behaviors of F-22 that draw without an error are in the guide. |
| K-25. The renderer stays on a PDF library nobody maintains (Q-6). | A later Chromium prints a PDF that `pdf-lib` 1.17.1 refuses or misreads: exports fail, or the renderer's check passes over an object it did not see (F-12). | Accepted by the maintainer on 2026-12-27. The renderer's integration tests print with the pinned Chromium, so a pin move whose output the library refuses fails them. A misreading would not show there; the server reads every deck PDF again with its own reader. WS-0 item 11 shows the fork one header byte away if the question reopens. |
| K-26. The Go binaries' license texts are not in the product. | Sixty-four modules and the Go distribution are distributed without the notices their licenses ask for. | Closed in the worktree on 2026-12-27: the image holds the texts (G-4's result). It stays open on `main` until the branch is merged. A module with no license file fails the image build by name, so a new dependency cannot ship without its text. |
| K-27. Some components have no text in what ships. | Thirty-three npm packages of the reporting runtime are published without one. Chromium's license is in the image and too large for the release archive's notices, which also leave out the Go modules' `COPYING` and `PATENTS` files (F-33). | The installation's `NOTICE` names the 33 with what their metadata declares. The three GCC runtime packages have their text since `gcc-16-base` was pinned on 2026-12-27 (Q-8). The packager's rules are release tooling outside this plan and wait on the maintainer. |
| K-28. The web notices are not what a reader expects. | The text lists dependencies whose code may not be in the client, and no screen links to it (F-37). | The text's opening lines say what it lists. The browser row holds seven packages by name, the `elkjs` entry and the order. A link is a Design matter outside this plan. |
| K-29. The reporting runtime's system libraries are behind their security updates (F-38). | Chromium in the render sandbox runs on `libc6`, `libstdc++6`, `libexpat1` and eight more packages for which a security update is published and not taken. What the updates fix was not read. | Closed by Q-9 on 2026-12-27: the pin is at the snapshot of 2026-12-27, where no pinned package has a newer build. It ages again from that day; the comparison of F-38 is the check to repeat. |
| K-30. A change to the installation's build tool alone is not retested (F-39). | The renderer row reports a cached pass over an installation it did not read. | After such a change, run `module.reporting.integration.renderer_slidev` with `CARTULARY_HARNESS_CACHE_MODE=off`. The key is harness work outside this plan and waits on the maintainer. |
| K-31. The deck icon glyphs are a copy of one release of the family (D-26). | A glyph corrected upstream does not arrive, and the copy must keep its license text. | The renderer row checks the license lines in the installed file, and the kit's test holds the glyph table to a digest, so no glyph changes unnoticed. A refresh copies from a chosen release and is reviewed as deck content, since it changes what decks print. |
| K-32. The Shape menu is long (F-43). | 55 items scroll, and an icon is found by the arrow keys or by scrolling. | The icons keep Table 9-C's group order. AL-4a's suggestions offer the names in the text field since WS-7. A grouped or searchable picker would be a Design change. |
| K-33. A Shiki grammar or theme holds a word the telemetry check refuses (F-48). | D-5 lists Splunk, and `splunk` is one of the refused words, so WS-9's build would fail the conformance check on a grammar's name. | WS-9 reads its grammars for the listed words before it adds them. A grammar that holds one is renamed in a patch as Mermaid's parser was (WS-5), or the rule is narrowed by a specification unit; the maintainer chooses. Since F-106 (2026-12-28): the same check binds the stored name and every label, and one grammar holds the word 19 times. The draft of AL-6 stores `spl`, and Q-15 asks whether the library is used at all. Closed 2026-12-29: the library is not used (D-81). The word list still binds the stored name and every label (F-106). |
| K-34. A chunk that fails to load is not answered (F-48). | If the text field's chunk cannot be fetched, the drawer of a diagram block throws when it opens, as the builder does when its own chunk cannot. | D-31 starts the load with the builder's, so the two fail or arrive together. An answer for a failed chunk is application work outside this plan. |
| K-35. The field leans on the library's unbound keys, class names and focus habits (D-32, D-36, F-45 to F-47). | An upgrade that binds Tab, renames a class the styles name or changes when it measures would change the field without a type error. | The four packages are exact pins. The unit rows and the browser row hold Tab, Escape, the marks on their lines under zoom and text spacing, and the presses; an upgrade reruns them. |
| K-36. The bound rests on the library's `maxEditLength` (D-38, F-49). | An upgrade of `diff` that changes what the bound counts, or drops it, would bring back the long comparison without a type error. | `diff` is an exact pin. A unit title holds the bound from both sides, one edit within it and one past it; an upgrade reruns it and the timing script. |
| K-37. WS-8 changes the text the comparison reads (G-14's note). | The comparison marks Markdown as stored. Once slide text is a tree, a marked word could be a piece of markup, or the comparison would not compile. | WS-8 changes the two functions that give the comparison its texts, `updateTexts` and `slideDifferences`, and the tests of both hold their output. |
| K-38. The list is below the fold at 1280 × 720 (F-51). | An analyst may pick a version from the two drawings without scrolling to the list. | The heading `What differs` shows at the foot of the view there, and the drawings and actions keep their place. If the maintainer prefers the list first or beside the drawings, it is one component to move; AL-10 says "under". |
| K-39. The image's base has libraries no plan step has compared with their updates (F-54). | The Go binaries run on the base image's C library, pinned by the image's digest. It may be behind as the system packages were. | Outside this plan. The maintainer decides whether to compare the base's digest with the current one; a move is a pin change like Q-9's. |
| K-40. A failed run's runtime folder cannot be removed (F-55). | Every later run in the worktree prints `[RECOVERY-FAIL]` for `rb-q9-release-check-20261227a`. It holds no host admission and no Docker resource; six folders owned by user 65532 remain. | Waits on the maintainer: removing them needs that user's rights, through a container or `sudo`. `make test-run-recover` runs as the same user as the failed removal. |
| K-41. The emoji selector sends a symbol to the analyst's machine (F-57). | After WS-3 the canvas shows ⚠️ in colour from the machine's emoji font while the PDF prints the deck's own glyph at another width. Emoji pickers write the selector for ⚠, ℹ, ❤ and keycaps. | Planned in WS-3 since Q-10 was answered on 2026-12-27: the kit draws without variation selectors while the stored text keeps them (G-3, AL-12). Nothing is built and no unit is drafted. A keycap written with the selector is examined there too. |
| K-42. Generated reports draw with the five fonts (Q-11, F-59). | A report holding a character Liberation lacks changes: a symbol prints where a box prints today, and its line can be wider and wrap differently. A character no font holds prints the closing face's wider crossed box, and after it a variation selector prints a second box over the next letter; a report has no slide kit to draw without selectors. An Arabic letter draws as one unjoined glyph from Noto Sans Math. Reporting's `font_manifest_sha256` and font inventory change. | Accepted by the answer to Q-11 on 2026-12-27. Latin text measured unchanged under eight family lists. WS-3 reads Reporting's NLSpec, fixtures and pinned values before it builds (G-3). A copy of the closing face with empty glyphs for selectors would remove the second box; it is not planned. |
| K-43. The frame document is larger (F-66). | The document is 10.6 MB for 6.8 MB before. From a loopback server the first diagram of a builder session comes about 110 ms later; every later one is unchanged. Over a slow link the download is the larger cost. | Held compressed, as hex digits, which is smaller than base64 of the files. Planned since 2026-12-27: Q-12 was answered "send by message", and WS-15 takes the fonts out of the document. Closed by WS-15, built 2026-12-27 and on `main` since the merge `5efa0f2a4` of 2026-12-28: the document holds no font and is 4.56 MB, and the frame is ready about 110 ms sooner than with its fonts inside (F-70). |
| K-44. The frame's nine files are named twice (F-63, D-47). | A file added to the kit's list and not to the build's stops every diagram in the builder; the PDF is not affected. | The builder's browser rows draw diagrams and fail; the symbols row also fails on a file the frame never asks for. Planned since 2026-12-27: WS-15 leaves one list (Q-12). Closed by WS-15, built 2026-12-27 and on `main` since the merge `5efa0f2a4` of 2026-12-28: the build names no font file, and both sides take the frame's files from the kit's list (D-50). |
| K-45. A zero-width joiner after a character no font holds prints a second box (F-62). | In text of a script the deck cannot print, a joiner adds a crossed box of no width over the next character, on the slide and in the PDF alike. | Not planned. The text is boxes either way, and a joiner belongs to the emoji sequences and scripts that need it. |
| K-46. The builder loads eleven font files when it opens. | 6.2 MB of fonts for 2.3 MB before, fetched once per builder page. From a loopback server the faces load in 70 ms for 39 ms. Each file is fetched once only while the server's answer can be cached (F-67). | Accepted with Q-3. The files are static and the same for every deck. Since WS-15 the page reads each file once whatever the server's headers, and its faces, made from the bytes, load in 140 ms for 89 ms (F-70, D-52). |
| K-47. The WS-3 branch is ahead of two adopted sentences. | Until AL-1a is adopted the Testing Harness NLSpec names the old font manifest digest, and until AL-12 Composition says text is shown as typed. | Closed 2026-12-27: both units are adopted and applied in the main checkout. WS-3 merged the same day. |
| K-48. A Core 04 security sentence changes for a gain in size (Q-12). | The frame's input grows from a diagram's text to font files, which the browser parses inside the frame. | The files are the application's own, the frame's sandbox and policy do not change, and the page reads the same answer as before. AL-13 was adopted on 2026-12-27, before WS-15 builds. This reading is not a security assessment. |
| K-49. A browser keeps the earlier build's frame document and fonts after an upgrade (F-71). | Diagrams in the builder are drawn by the earlier build's Mermaid, kit and fonts while the page and the PDF use the new build. A release rolled back to one from before WS-15 leaves a browser that kept the new frame document without diagrams in the builder, each refused after 30 s. | Closed 2026-12-28: WS-16 is on `main` since the merge `6a1bcda09`, and a scratch run shows both effects gone for a browser whose copy came from a build with AL-14a (G-3, section 12). K-55 keeps the copy from a build without it. Older than this plan for the first effect; the second comes with WS-15 and arises only on a rollback. The new page with the earlier frame document was run and draws. |
| K-50. Copied record text is read for marks when its block is next edited in the text field (F-76). | A `*` pair, backticks or a leading `- ` that came from a record becomes formatting at the analyst's first edit of that block. Unedited, the copy stays as its characters, on the slide and in the PDF. | Accepted until G-10, whose editing has no such field. The analyst guide says so, and AL-5's REQ-RC-109 states that an edit stores the content read from the field's whole text. |
| K-51. The adopted text and `main`'s product differ until WS-8 merges. | When WS-8 was built its branch was ahead of Report Composition 2.10.0. Since AL-5's adoption on 2026-12-28 the text is Report Composition 2.11.0, and it is `main`'s product that is behind: it stores the `markdown` member under the earlier identifier. | Ended on 2026-12-28 with the merge `5efa0f2a4`: `main` stores the tree of text nodes. The adoption record in Appendix J describes the state at adoption. |
| K-52. A deck stored in the v2 form does not open, and its export fails (F-75). | The deck's list entry stays; opening it shows the builder's refusal of the document; an export fails as a server fault. Nothing converts or removes the deck. | Accepted at the maintainer's word: no deck exists outside tests (Q-2). Read from the code, not run. A deployment that did hold one would need a migration, which needs its own authorization. |
| K-53. `main` moved from `7ba097344` to `c21a987b4`, eight commits, while WS-15 and WS-8 were on their branches. | Other sessions' commits there add four packages to the lockfile and change Network Flow, workbook and reference pack client files; the last of the eight is this plan's adopted AL-5 text. Four files changed on both sides: `apps/web/e2e/report-builder.spec.ts`, `apps/web/vite.config.ts`, `tools/frontend_source_ownership.json` and the generated `tools/execution_topology_render_index.json`. | Done on 2026-12-28, merge `5efa0f2a4` (section 12). The render index was the one conflict and was regenerated. The other three files merged without conflict; both sides of each were read. The new packages were installed before the rows ran. |
| K-54. The check before each use costs a request per file (Q-13, D-62). | Opening the application asks the server about 16 files and the builder about 12 more, each answered without a body when unchanged. Measured by WS-16 on 2026-12-28 (F-81, F-82). On loopback nothing changes. With 50 ms an answer a return visit opens the application in 253 ms where it took 131, and with 150 ms in 644 where it took 222, which is what a first visit takes; a builder session's first diagram comes 86 and 300 ms later. A line in a face the root document does not preload stands in the fallback face for one round trip at each load, where it stood for one or two frames. Measured again on 2026-12-28 in the product's transport, TLS 1.3 and HTTP/1.1 (F-84, F-85): at a round trip of 150 ms a return visit opens in 1,558 ms where it took 684, and at 50 ms in 557 where it took 286. A browser other than the pinned Chromium, a real link, a proxy in front of the server and the screens behind the session check are not examined. | Answered 2026-12-28 (D-65, D-66): the maintainer chose to examine an offer of HTTP/2 and to leave the fonts. Examined the same day (F-86). Closed 2026-12-28 for the opening time: WS-17 is on `main` since the merge `c8e96db84`, and from the built listener a return visit opens in 846 ms at a round trip of 150 ms and in 342 ms at 50 ms (F-94). Never-changing files and font preloads are not planned (section 11). |
| K-55. A browser that kept files from a build without AL-14a is not reached by it (F-78). | Such a browser keeps the earlier frame document, font files and `fonts.css` until its cache drops them, as today. The maintainer's answers of 2026-12-28 (no deck outside tests; the text form as a cutover before release) treat the builder as not released, and this plan knows of no released build. | WS-16 is built before the first release that holds the builder. If a released build already serves the files with fixed names, the maintainer decides whether their addresses change once; that is not planned. |
| K-56. `main` moved after WS-16's branch point. | `main` is at `76f7a3ceb`, two commits above the branch point: `357f795a2` (other-surfaces WS-29 part B: 332 files, no Go file, two test family files and the render index among them) and a tracker of that thread. WS-16's branch is cut at `6fbf2418a`. The generated render index differs on both sides and is regenerated at the merge. | Closed 2026-12-28: merged as `6a1bcda09` at `76f7a3ceb`, with the render index regenerated. No file of WS-16 is in `main`'s two commits. |
| K-57. The product's static file handler is proved without a browser row (F-83). | A fault that only a browser shows against the Go server would pass every row. The scratch runs of F-81 and F-82 and of the kept copy use the real handler and the built archive, and are not kept in the tree. | Open, and smaller since 2026-12-30: in the release check that passed on `8bfda7936`, the packaged image answers the root page and one script or style file to `curl`, and `make ci` runs the handler's own rows. Neither puts a browser in front of the Go server. |
| K-58. `make frontend-fallow-static` reports an unused export on `main`. | `textLimit` in `apps/web/src/reportBuilder/model/deckEdits.ts` is exported and called only in its own file, since WS-8's commit `8a5920047`. Fallow runs in `ci` only, so `check` passes. Another session reported it on 2026-12-28; a search confirms it. | Closed 2026-12-28: commit `cfe4d69c0`, on `main` by fast-forward the same day. The `export` keyword is removed, and `make frontend-fallow-static` passes (F-104). |
| K-59. Under HTTP/2 the server's one time limit does not apply (F-86). | A client could hold an HTTP/2 connection open without ever finishing a request, for as long as it likes; today's HTTP/1.1 connection that has sent no complete request header is closed after five seconds. One whose request has been answered is kept without limit today (F-89). | Closed 2026-12-28, on `main` since the merge `c8e96db84`: every case of AC-704 passes at 120 and 5 seconds on the test clock (F-93) and on the real clock (F-94). What the limit does not cover is in section 7.16, note 6. |
| K-60. The other-surfaces thread's part C changes the builder's fields. | From that thread on 2026-12-28, on `main` since `d8ecb0f3f` of that day: the classes `rb-input`, `rb-select` and `rb-textarea` go, fields become the control layer's `TextField`, `TextArea` and `Select`, the frontend lint rejects a native `input`, `select` or `textarea`, and the Mermaid field's frame moves to the layer (its G-72), which changes the golden `report-builder-diagram-drawer-linux.png`. | Part C is on `main` since `d8ecb0f3f` (2026-12-28). What stays: WS-9 and WS-10 are reread against `main` before they start. |
| K-61. A browser row of Recovery failed on `main` from WS-8's merge until 2026-12-28 (F-90). | The fixture's deck was refused, so the row that captures a retained restore failed before its own assertions. The functional browser suite reported it; this plan's runs did not include the row. | Closed 2026-12-28: commit `af5eb6585` (D-68), on `main` by fast-forward the same day (section 12). The row fails on the tree before the commit and passes on the commit's tree, as do the package's own two rows and the 28 check rows the file reaches; the runs were in the worktree, not in the main checkout, which holds other sessions' pending work. The rule that keeps a later change of form from the same miss is in section 9. |
| K-62. A WebSocket request over HTTP/2 gets an answer that HTTP/2 forbids (F-95). | A signed-in member's hand-made request to the WebSocket route over HTTP/2 is answered `426` with an `Upgrade` field, and a strict client such as `curl` reports a protocol error for it. No browser sends one. Reachable once WS-17 is merged. | Closed 2026-12-28, on `main` since the merge `c8e96db84`: the transport answers a plain `400` (Q-14, D-72, F-98). |
| K-63. The release smokes and the readiness probes now speak HTTP/2, and no run of WS-17 holds the smokes. | They call `curl` without naming a version, and `curl` selects HTTP/2 from the built listener (F-94). By reading, each request is answered as before, the package smoke's two WebSocket probes among them (F-95). Those two no longer travel as a browser's WebSocket request does; `--http1.1` on them would keep them on that path. Only `make release-check` runs the smokes. | Answered 2026-12-28 (D-74): the three smoke rows. On `3b75c0d26` they failed before any server started, on a defect of WS-8 (F-99, K-66). On the repaired tree they pass, with the packaged image behind the HTTP/2 listener (F-100); the run records no protocol for a request. The whole release check passed on 2026-12-30. Closed 2026-12-28 for the smokes: K-66's commit `a5c1cbc95` is on `main` (section 12). |
| K-64. The threat model has no entry for abuse of HTTP/2 itself. | One connection now carries up to 250 requests at once, as the listener's settings announce (F-89), and HTTP/2 has floods of its own: resets, settings, unfinished header blocks. What bounds them is Go's server at its defaults, neither read nor run here beyond that number. The idle limit closes only a connection with no open request (section 7.16, note 6). | Open: the maintainer's review of the model (D-71). |
| K-65. The case that proves the WebSocket answer over HTTP/2 runs outside `make check`. | The wrapper's one row is placed `full`, so `make ci` and an owner's slice run it and `make check` does not (F-98). A change to the wrapper or to the WebSocket library that brings the forbidden field back passes `make check`. | Answered 2026-12-28 (D-78): the row moves into `make check`, as WS-20. Closed 2026-12-29: built 2026-12-28, committed as `a09138b64` and on `main` (F-105). One sentence of TH-HARNESS-REQ-066 can be read to ask for a specification unit first (F-103); the plan reads it as binding a test that moves. |
| K-66. The release smokes fail on `main` since WS-8's merge (F-99). | `make release-check` and the three smoke rows stop in the package tool's prepare step, in every session and whatever the change under test. No check or ci run meets it. | Repaired 2026-12-28 by commit `a5c1cbc95` on the branch `rb-authoring-k66-package-tool-deck`, above `3b75c0d26` (D-75): three lines in the tool and the render probe, and the three smoke rows pass on its tree (F-100). Closed 2026-12-28: on `main` by fast-forward the same day (section 12). |
| K-67. The package tool's prepare step runs only in the release smokes (F-99, F-100). | A path, a file name or a copy that `prepare` gets wrong passes `make check` and `make ci` and stops every release smoke, as K-66 did. Section 9's rule is a search a person runs. | Answered 2026-12-28 (D-76): the tool's own test performs the copy, in the row every `make ci` runs; no catalog edit is needed (F-101). WS-19 built it the same day: commit `c309dd686`, on `main` by fast-forward (F-102, D-77). Closed for the copy. What stays: the two paths the render probe reads, in Go, meet no test before the smokes; `make check` has no such run, by the maintainer's choice. |
| K-68. A task surface target names the package tool's inputs without the contract deck (F-102). | `credential-capacity-assessment` in `tools/task_surface_owner.json` lists the tool, the render probe and the Reporting vector as backing scripts. Examined on 2026-12-31: the missing deck costs an earlier notice of a rename, and nothing else (F-140). | Closed on 2026-12-31 without a change, at the maintainer's word (D-110). |
| K-69. A report builder unit test waits one timer tick for a digest (F-104). | The Incident panel's insertion case in `deck/OpenDeck.test.tsx`: when the digest ends after the timer, the row fails with one block where two are expected. It failed once in 150 rows on 2026-12-28, beside two other sessions' runs, and passes alone. A failure of this row in `make check` or `make ci` may be this and not the change under test. | Closed on 2026-12-31: commit `0794a4596` of another session, on `main`. Both waits now wait for the number of blocks. That session forced the race by holding the digest 10 ms: the case failed before the repair and passes after it (G-74 of the other-surfaces tracker). |
| K-70. A hostile line of code holds the builder or an export (F-107). | Under the library's shell grammar one line of 5,000 `<` takes 23.6 s to color, and the 4 MiB document bound leaves room for about 800 such lines in one deck. It can arise only once WS-9 is built, and only with a tokenizer whose work is not bounded by the text's length. | AL-6a's last sentence forbids it. Q-15 decided on 2026-12-29 how that is met: the slide kit's own readers (D-81). A reader can still be written badly, as the prototype's first form of one pattern was (F-109), so WS-9 proves each with the cases of `RC-FIX-130`. Closed 2026-12-29 for the seven languages: the proportion tests hold at the text bound for one character and for one pair repeated, in every language (D-85), and a planted reader that searches the whole text at each token fails them. A language added later needs the same tests. |
| K-71. A text the slide kit draws on a fill fails the contrast sentence of AL-6b. | A finding against a diagram's text, after the fact. Design §13.2 now measures a slide text color against the fill under the text. Checked before adoption: the theme's four inks on the code background, white on the four badge fills, and the pairs the kit's two test files hold. Not checked: every text of every diagram type against the fill under it (F-108). | WS-9 measured the six inks and the plain text color on the code background (D-83), and its drawing row keeps each at 4.5:1 or more. The diagram texts need a list of their own, which no workstream held. Measured 2026-12-30: 62 drawings of the ten types, every text against the pixels behind it. A Sankey's names fell short where links cross (F-134) and are repaired (D-105), and so did navy on four shapes that only typed text can name (F-135). The closest pass is the white percentage on the sixth series color, 4.505:1. The kit's drawing row now reads the same from the picture for every type. Closed the same day: commit `15f56da24`, merged into `main` (section 12). |
| K-72. Typing beside a long code block slows, and no row shows it. | A later change to the drawing or to the reader slows typing in a long block, and no run says so. AC-693's row types into a short block, and its helper cannot time a text box taller than the slide. The figures of F-111 come from a probe that was removed. | The proportion tests bound the reader and the drawing (D-85). A measurement for a long block needs a helper that times a text box of any height. It belongs with WS-10, which changes how text is edited. Since WS-10 a probe on the real builder gives at most 29.8 ms for the longest texts a block can hold, against 100 ms (F-121). There is still no row for it. Open, and small. |
| K-73. AL-7b's sentence on 1 CSS px is adopted before an editor has been drawn. | A Design requirement that WS-10 cannot meet for one form, and a second unit to change it. | Closed 2026-12-29: a prototype in scratch space drew the cases, and the sentence was redrafted for the one kind that fails (F-116, D-90). |
| K-74. The typed forms end for everyone when WS-10 is built. | An analyst who types `- ` or `**` gets those characters. The builder's tests that type a form, and the analyst guide's section on typed forms, describe a product that is gone. | WS-10 changes the tests and the guide in its own commit, and the guide says how each form is made. From the adoption of AL-7a until WS-10, `main`'s product keeps the text field and is behind Composition by that unit. WS-10 is built with both. Closed 2026-12-29, when WS-10 merged (section 12). |
| K-75. The editor was tried in one browser and without a real input method. | An analyst who writes with an input method or a dead key gets characters in the wrong place beside a badge, or loses some, and no row shows it. The prototype sent composed text through Chromium's debugging interface (F-118). | WS-10 keeps the ten places of F-118 as cases of a browser row, and someone types into them once with a real input method before it is merged. WS-10's browser row holds the ten places and more, driven through the debugging interface (F-120). Making a page for the try found three more places and repaired them (F-124). The maintainer typed with an input method into the repaired editor on that page on 2026-12-29 and said it worked; which method, which browser and which of the page's places were not said. Closed 2026-12-29 for the merge of WS-10. Another browser than Chromium has not been tried by this plan's thread. |
| K-76. No real spreadsheet's copy was read for AL-9c (F-127). | A range from Excel, Google Sheets or LibreOffice arrives in a form the rule does not take, and pastes as lines of text, or its text gains spaces from the markup's source lines. | AL-9c was adopted without one. In WS-13, before its merge, someone copies a range out of each spreadsheet the analysts use, and the copies' markup and plain text become cases of the builder's test. Tried 2026-12-30: the maintainer pasted a spreadsheet range into the editor on a scratch page and reported that it worked. Which program it came from was not said and its markup was not kept, so no case was added, and a second program's copy may still differ. Reduced. |
| K-77. Alt+F10 was not tried on a desktop. | A window manager or another program takes the key, and an analyst in a table has no key to the text tools but Escape or the way out through the first cell. | WS-13 tries it on the analysts' desktops with its real-input try, and the ribbon's tools stay in reach of the pointer. Tried 2026-12-30: the maintainer pressed it on their own desktop and reported that it worked. Closed for that desktop; no other was tried. |
| K-78. No test restores a deck with the plan's new content from a backup. | Recovery's browser row restores a deck of one paragraph and one marked screenshot, and its export and a new export are the same PDF. A chart, a table or a colored code block that did not come back from a backup would pass every row. | Found by WS-V, 2026-12-30, from the note that G-5 left to it. All three are parts of the one stored deck document, but none was tried. Built 2026-12-30 on the branch `rb-authoring-k78-restored-content`: the fixture's deck has a second slide with a chart, a table and colored code, and the row checks each after the restore (section 12). Closed the same day: commit `7300d7950`, on `main` by fast-forward. |
| K-79. Four faults of diagrams that were found beside K-71 (F-135 to F-138). | An analyst who types a navy comment shape saw no label. | The first (F-135), which needs text that only typing gives, was repaired on 2026-12-31 (D-109): commit `c0881686b`, on `main` since that day. Another, the cut name of a Gantt marker (F-137), was repaired on 2026-12-30 (D-106): commit `6eceeef7a`, on `main` since 2026-12-31. The third, `timeline TD` (F-136), was repaired on 2026-12-31 (D-107): commit `18442aa0e`, on `main` since that day. The last, the names of near Gantt markers (F-138), was repaired on 2026-12-31 (D-108): commit `11ca0b75a`, on `main` since that day. |
| K-80. ELK leaves and its better placing of groups with it (F-143). | Some grouped diagrams come out wider, and a group can stand where the analyst did not expect it. | AL-17b holds the lines. Hand placement moves a group's boxes, and after AL-17 it moves no others. Repaired in part by WS-22 (D-113): each group is arranged on its own and stands among its neighbors in the order of the text, so the group that the text names first comes first. Some grouped diagrams are still wider or taller than ELK's. |
| K-81. The PDF and the builder no longer share the browser's layout (AL-18). | A slide prints with a line broken elsewhere than the analyst saw. | REQ-RC-132a asks for 1 pixel, and RC-FIX-138 compares the two on every kind of slide. One layout for both hosts is the plan's form, with the text editor as its hard part. |
| K-82. Mermaid draws on a stand-in for a browser's page (AL-18). | An upgrade of Mermaid measures something the stand-in answers wrongly, and a diagram prints wrong. | The comparison of F-154 over every diagram type becomes a test that runs with each upgrade. |
| K-83. Reports lose content until WS-24 is done (F-155). | An analyst hands over a report whose timeline or diagram is cut, with no sign of it. | None today. A smaller repair inside Slidev is possible and was not looked into, because WS-24 replaces that code. |

## 11. Considered and not planned

From the survey, with its reasons:

- tldraw needs a paid license for commercial production use. Highcharts and
  Polotno are not open source. BlockNote's PDF exporter is GPL-3.0 or paid.
- Excalidraw, React Flow, Konva and Fabric are MIT, but each draws on its
  own canvas, so the builder would no longer show what prints.
- Tiptap and Lexical have MIT cores at about twice ProseMirror's size.
  Base UI would add a second set of controls beside the client's own.

From this plan:

- Fonts for Japanese, Arabic and emoji. They are larger, and no profile
  declares those scripts.
- Charts that read their numbers from the incident. The analyst types the
  numbers; a bound chart is a feature of its own.
- Slidev's own code coloring. Deck text is not Slidev syntax (REQ-RC-101),
  so the slide kit colors code itself.
- A rich editor for speaker notes and titles. REQ-RC-103 keeps them plain.
- A blocking license gate in the harness. It needs a Testing Harness NLSpec
  revision first (G-4).
- A content security policy for the application shell. The search found
  none. CodeMirror adds its styles to the page at run time: its
  `style-mod` package puts a `style` element in the document's head. A
  later policy would allow that element by a nonce, which the view takes
  through its `EditorView.cspNonce` setting; WS-7 sets none, since no
  policy exists. Whether the shell needs a policy is a separate question.
- A PDF writer of the project's own in the renderer. The server has its
  own reader, but writing a PDF is a larger surface than a maintained
  library.
- PDF/A output. The fork declares a conversion to it; no requirement asks
  for it.
- A move of the renderer to `@cantoo/pdf-lib` (G-11). The maintainer
  declined it on 2026-12-27 (Q-6); the renderer stays on `pdf-lib` 1.17.1
  (K-25). `@pdfme/pdf-lib`, the other maintained fork, was not read.

From the second search, with licenses as the npm registry gives them:

- Libraries for what REQ-RC-006 names as future-only: PptxGenJS (MIT) for
  PowerPoint output, Yjs with `y-prosemirror` (MIT) for several people
  typing in one slide, and `docx` (MIT) for written documents.
  `y-prosemirror` syncs a ProseMirror document, so G-10 keeps that open.
- Other chart libraries. Vega-Lite (BSD-3-Clause) and ECharts (Apache-2.0)
  are larger than these charts need, and Chart.js and uPlot draw on a
  canvas. Observable Plot (ISC) draws SVG on d3, which Mermaid already
  brings; it is the candidate if charts ever read numbers from the
  incident.
- Tabler (MIT) and Material Design Icons (Apache-2.0) as diagram icon
  data. Either is a second icon family beside the client's, to reconsider
  only if D-2's list has gaps.
- `tesseract.js` (Apache-2.0) to find text to cover in a screenshot. A
  password it missed would look checked.
- Floating UI and dnd-kit (MIT). The builder's menus and drags already
  have keyboard paths.
- `fast-diff` (Apache-2.0) in place of `diff`. It compares characters
  only, and its last release was in 2023.
- Mermaid's remaining diagram types (D-9).
- Answers that mark a file whose name carries a digest as never
  changing (K-54, 2026-12-28). It changes REQ-01-722 and needs the
  build's manifest to say which files those are (F-87), and it helps
  neither a first visit nor the builder's fonts and frame (F-85).
- A preload of further faces in the root document (D-66).

Found while planning and left alone: `lucide-react` is the one runtime
dependency of the web client declared with a range (`^1.18.0`); the
lockfile holds 1.18.0.

## 12. Execution record

- **2026-12-26.** Plan written. Baseline read as section 3.1 describes; no
  build, test or export was run, and the tree holds no change beyond this
  file. The survey's sizes, its license readings for the four libraries and
  its report of missing symbols are not confirmed here; WS-0 items 3 and 6
  own them. Two points go beyond the survey: the pinned Mermaid draws icons
  only from host-registered packs (F-6), and record text is copied into
  slide text unprotected (F-8). One point corrects its emphasis: the notice
  gap sits beside an existing release license inventory, and that inventory
  shows `elkjs` under EPL-2.0 (F-4). Checked with `make lint-markdown`.
- **2026-12-26, G-11 added.** At the maintainer's request, after a second
  search for libraries, with `main` at `e36ebde4d`. Read in the tree: where
  `pdf-lib` is imported, pinned and named. Read from the npm registry and
  the GitHub advisory database: both libraries' licenses, release dates
  and advisories. The fork's published package was unpacked in a scratch
  folder, its archive's digest matched the registry's, and its
  declarations were read for each member the renderer uses. Nothing of it
  was installed or run. The same search found four other candidates:
  further Mermaid diagram types, `prosemirror-tables`, `diff`, and notice
  tooling. The maintainer has not asked for them and they are not in this
  plan. Checked with `make lint-markdown`.
- **2026-12-26, G-12 to G-14 and the tools of G-4 added.** At the
  maintainer's request: the four candidates the entry above names. Read in
  the tree: the frame's chunk list, the three types' chunks in the
  installed Mermaid with the SVG elements each drawer appends, the passive
  conversion's element list, the changed-record menu, the conflict view,
  the Design paragraphs on both, and the Go tool pins. Read from the
  registries: the versions, licenses and dates of `prosemirror-tables`,
  `diff`, `rollup-plugin-license` and `go-licenses`, and the plugin's hooks
  from its published file. Nothing was installed, built or run, so no type
  was drawn and no tool was tried. Checked with `make lint-markdown`.
- **2026-12-26, WS-0 run.** At the maintainer's word, with `main` at
  `c113eaef6` and another session at work in the main checkout. All
  fourteen items of section 8.1 are measured, and section 3.3 holds each
  figure. Rows ran through `make test-slice` in the worktree
  `.claude/worktrees/rb-authoring-ws0`: 117 rows in five runs
  (`rb-ws0-owner`, `-visual`, `-reporting`, `-ui` and `-harnessbrowser`,
  each ending `-20261226a`), all passing and none from a cache. Everything
  else ran in a scratch folder by direct tool runs, which are not
  canonical verification. The candidate packages came from the npm
  registry with install scripts off, `go-licenses` from the Go module
  proxy into a scratch module cache, and the fonts from their upstream
  repositories. No tracked file changed but this one, nothing is
  committed, and the worktree with its run results is kept.
  What the run changed here: F-3 is confirmed with its count. F-4 is
  corrected: the first entry's statement that the release inventory shows
  `elkjs` under EPL-2.0 was wrong. That license was read from the
  package's own file, and the inventory names no npm package (F-16).
  Charts need one keyword and no SVG allowance; icons and the three
  further types need none, and D-9's condition on the Sankey is met. The
  fork writes today's PDF but for one byte. `go-licenses` fits; the
  notice plugin does not fit the diagram frame (F-17). New entries: F-16,
  F-17, K-15 to K-17, and a choice added to Q-3.
  Not done: the typing measurement row and the Recovery browser row
  (section 3.3, item 1). The icons' PDF was read by its operators and not
  looked at. No system package was checked for the symbols font. Each
  library's size is its bundle alone, not its growth of the builder's
  chunk. Checked with `make lint-markdown`.
- **2026-12-26, WS-1 run.** At the maintainer's word ("do step 1, then
  stop"), in the worktree `.claude/worktrees/rb-authoring-ws0` on a new
  branch `rb-authoring-ws1-diagram-colors` cut at `c113eaef6`, which was
  still `main`'s commit. Changed there and nowhere else:
  `packages/slide-kit/src/mermaid-profile.ts` (the deck profile only;
  Reporting's release profile is untouched) and
  `packages/slide-kit/src/drawing.test.ts` (new checks inside the
  registered title on the five allowed types, so no catalog change and
  no generation). Nothing is committed and nothing is on `main`.
  G-1's result holds the findings. Two things differ from the plan. The
  gap named boxes, the timeline and the Gantt chart; the census found
  Mermaid's colors in sequence diagrams and state transitions as well,
  and all are set. I first set 57 variables; 23 of them changed no byte
  of any drawing and were removed, so each remaining line is one the
  test proves.
  Verification, all in the worktree: `make format` (no change);
  `make test-slice AFFECTED=check` over the two files, run
  `rb-ws1-affected-20261226a`, 219 rows passed, none from a cache, lint
  and type checks among them; the five explicit-only visual rows, run
  `rb-ws1-visual-before-refresh-20261226a`, passed against the committed
  goldens. A third run, `rb-ws1-visual-probe-20261226a`, carried a
  temporary probe in the capture helper to keep each fresh capture; the
  helper was restored from `HEAD` afterwards. The mutation passes and the
  census ran by direct tool runs in a scratch folder, which are not
  canonical verification.
  Not done: no golden is refreshed, for the reason G-1 gives, so its
  fourth criterion is open (K-18). `make browser-e2e-visual-update` was
  not run: every comparison passes, and the target replaces only failing
  ones. The change is not merged; `main` moves under another session,
  and a merge waits on the maintainer's word. WS-S and WS-2 were not
  started. Checked with `make lint-markdown`.
- **2026-12-26, WS-1 committed.** At the maintainer's word, as `0fba5600a`
  on `rb-authoring-ws1-diagram-colors`, one commit above `c113eaef6`: the
  two slide kit files and nothing else. This tracker is not in the
  commit and stays untracked in the main checkout. The branch is not
  pushed and not merged. Checked with `make lint-markdown`.
- **2026-12-26, WS-2 run.** At the maintainer's word, in the worktree on
  the new branch `rb-authoring-ws2-ribbon-icons`, which starts at WS-1's
  commit `0fba5600a`. Nothing is committed and nothing is on `main`.
  The change is 26 files: the icon module, nine builder source files, two
  builder unit tests, the builder's accessibility spec, three folder
  READMEs, nine goldens and the golden manifest. G-2's result holds the
  findings, the measurements, the proof and the golden refresh record.
  One thing differs from the plan. The plan expected the ribbon to fit
  and asked for a measurement; the measurement showed one more ribbon row
  in seven of sixteen cases and a slide up to 6.3 percent smaller in six
  of them (the row count was first written as six; WS-S corrected it). I
  stopped and put three forms to the maintainer with figures and
  pictures, and the maintainer chose the plan's form.
  Verification, all in the worktree: `make test-slice AFFECTED=check`
  over the 13 source and test files, run `rb-ws2-affected-20261226a`,
  274 rows passed; the accessibility row alone, run
  `rb-ws2-a11y-20261226a`, passed; the four visual runs G-2 names; then
  `make test-slice AFFECTED=check` over all 26 files, run
  `rb-ws2-affected-final-20261226a`, 302 rows passed with 9 of 59 units
  from the cache, the import-boundary, type, lint, JSON-shape, catalog,
  generated-artifact and visual-registry checks among them; and
  `make lint-markdown`, which passed. Eight more runs of the
  accessibility row carried a temporary probe or one style mutation each
  (`rb-ws2-ribbon-probe-*` and `rb-ws2-mutation-*`); all eight ended in
  a failure on purpose, and each file was restored afterwards. The
  sixteen unit mutations ran by direct tool runs, which are not canonical
  verification.
  Not done: no commit, no merge and no push, which wait on the
  maintainer's word. `make check` was not run; the affected rows cover
  the change. Zoom and text spacing on an open deck were not newly tried
  with the icons. Rollback is to drop the branch; `main` is untouched.
  Next: the maintainer's answers in section 6, or WS-S for the four
  units that wait on no decision. Checked with `make lint-markdown`.
- **2026-12-26, WS-2 committed.** At the maintainer's word, as `eb6a79c08`
  on `rb-authoring-ws2-ribbon-icons`, one commit above WS-1's
  `0fba5600a`: the 26 files and nothing else, with the golden refresh
  record in the commit message. This tracker is not in the commit and
  stays untracked in the main checkout. The branch is not pushed and not
  merged; merging it brings WS-1's commit with it. Checked with
  `make lint-markdown`.
- **2026-12-26, WS-S drafts.** At the maintainer's word, for the units
  that wait on no decision. Section 7 now holds AL-2, AL-3, AL-4, AL-8
  and AL-10 as proposed text. They are five; the earlier entries said
  four, counting AL-4 as conditional. No specification file was changed,
  nothing was adopted, and nothing was committed.
  What the reading changed: AL-3 gained a Core 04 part; Design §12.1
  needs no row for the diagram text field, and AL-4 is still needed in
  §13.2; D-3's coloring is limited to ink tokens; the plan's fishbone is
  named with Mermaid's `ishikawa`; G-14's comparison opens from a menu
  item. F-18 and K-20 are new. G-1 and G-2 are confirmed as needing no
  unit, with two readings of Design §3.10 and §13.2 left to the
  maintainer (section 7.7). G-2's row count was corrected from six to
  seven of sixteen cases, from the saved measurement.
  Checks: the adopted text named in section 7.1 was read whole; ten
  quoted passages each occur once in their file; 22 proposed blocks hold
  none of Design §2.1's patterns; the figures come from two scratch runs
  in the pinned Chromium, made while two other sessions' runs shared the
  host. Scratch files are under the session scratchpad's `ws0/wss` and
  `ws0/scripts` (`wss_check_section7.py` is the script K-20 names).
  Not done: no PDF of a new type or an icon was made; undo in the
  diagram field and the conflict view's layout when short were not read;
  G-4's and G-11's readings wait with their workstreams.
  Next: the maintainer adopts, changes or drops each drafted unit, and
  answers Q-1 to Q-6. Checked with `make lint-markdown`.
- **2026-12-26, five units adopted and applied.** The maintainer named
  AL-2, AL-3, AL-4, AL-8 and AL-10 and chose the main checkout. Applied,
  uncommitted: Report Composition 2.7.0, 2.8.0 and 2.9.0 (`document_version`
  2.9.0), Core 04 REQ-04-046d, AC-681 and AC-684, Design 0.19.0 §13.2, and
  the Appendix J record with its ledger row and three later-records
  entries. Section 7.1 holds how it was applied and proved.
  The pre-apply recheck re-read the saved rules for adoption, the cited
  text and the forms of earlier records. It held one thing: the icon-name
  clause of the suggestions, which was a note and not offered text
  (AL-4a, section 7.9). Design's number is 0.19.0, not the 0.18.0 the
  question gave, because the other session adopted a unit meanwhile; the
  script reads the number from the file and matches every anchor by its
  text. The Design and Appendix J changes sit in the same files as that
  session's uncommitted work, so its next commit of those files carries
  them, as the maintainer was told when choosing.
  At adoption the product is not built for any of the five: WS-5, WS-6,
  WS-7, WS-12 and WS-14 build them. Tests read no specification text, so
  nothing fails meanwhile. The analyst guide is unchanged.
  Not done: nothing is committed; no product file changed; `make check`
  was not run, since the change is documentation.
  Next: AL-4a, then WS-5 (charts), which AL-2 now opens; WS-4 and WS-11
  wait on Q-5 and Q-6. Checked with `make lint-markdown`: 164 files, no
  finding, and the trace counts unchanged at 1643 requirements, 710
  criteria and 11672 pairs.
- **2026-12-26, AL-4a adopted and applied.** At the maintainer's
  instruction "adopt AL-4a, the icon names among the diagram editor's
  suggestions". Applied, uncommitted: Design 0.19.1, one clause of the
  suggestion paragraph of §13.2 and one version sentence; Appendix J, one
  §J.1 paragraph, one §J.2 row and a later-records entry on the five
  units' row. No other file changed. The other session had adopted
  nothing more since Design 0.19.0. Section 7.9 holds the proof and the
  one reading that goes with the clause. Every drafted unit that waits on
  no decision is now adopted.
  Not done: nothing is committed, and no product file changed.
  Next: WS-5 (charts), which AL-2 opens; WS-4 and WS-11 wait on Q-5 and
  Q-6. Checked with `make lint-markdown`.
- **2026-12-26, WS-5 run.** At the maintainer's word ("do step 1, then
  stop: WS-5: build bar, line and pie charts in the separate worktree"),
  on the branch `rb-authoring-ws5-charts` above WS-2's commit. Bar and
  line charts and pie charts draw in the builder and print in an export.
  G-5 holds the result, D-15 to D-17 what was settled, and F-19 to F-24
  what was found.
  One decision was the maintainer's. The pie's parser put a refused word
  into the built frame, and the telemetry conformance check failed. Asked
  whether to patch Mermaid, hold the pie chart or narrow the rule, the
  maintainer chose the patch; `make frontend-lockfile-update` then changed
  the lockfile's seven patch-hash lines.
  Three things went wrong on the way and are repaired in the same change
  set. The affected selection passed twice while three browser rows it
  does not hold would have failed; they were found by running the owner's
  rows. A chart with too few values made the browser log errors, so its
  refusal moved to before the drawing, and a bar below its axis joined it.
  The pie's PDF page failed a measure that was wrong (F-24), and a row
  from WS-2's commit failed by a rounding (F-23).
  Runs, all in the worktree: `rb-ws5-affected-final-20261226b` (1,719
  rows), `rb-ws5-owner-20261226b` (99 rows, 21 in a browser),
  `rb-ws5-mutant-export-20261226b` (the renderer row failing under a
  mutation, as intended), and two earlier passes and one earlier owner run
  that the repairs superseded. Section 9 gains a rule.
  Not done: nothing is committed or merged; `make check` was not run; the
  visual rows and the Recovery and extensions rows that open a deck were
  not run.
  Next: the maintainer decides whether to commit WS-5 on its branch. WS-4
  and WS-11 wait on Q-5 and Q-6; WS-6 follows WS-4, and WS-12 can follow
  this step. Checked with `make lint-markdown`.
- **2026-12-26, WS-5 committed.** At the maintainer's word, as `5cb651729`
  on `rb-authoring-ws5-charts`, one commit above WS-2's `eb6a79c08`: the
  29 files and nothing else. The message records the Mermaid patch as the
  maintainer's choice, the three repaired browser rows, and the count the
  WS-2 message has wrong (seven of sixteen cases, not six). This tracker
  is not in the commit and stays untracked in the main checkout. The
  branch is not pushed and not merged; merging it brings WS-1's and
  WS-2's commits with it. Checked with `make lint-markdown`.
- **2026-12-27, WS-12 run.** At the maintainer's word ("Start WS-12"), on
  the branch `rb-authoring-ws12-diagram-types` above WS-5's commit. The
  quadrant chart, the Sankey and the fishbone draw in the builder and
  print in an export. G-12 holds the result, D-18 to D-20 what was
  settled, F-25 to F-30 what was found, and K-23 and K-24 the new risks.
  No decision was put to the maintainer. Three things were settled on
  the way and are recorded as decisions: the Sankey's size and colors go
  by a plan made from its text (D-18), a Sankey Mermaid cannot lay out is
  refused before it is drawn (D-19), and the three types' colors and text
  sizes (D-20).
  Two of this tracker's own notes were wrong and are corrected (F-29).
  A first mutation run caught 61 of 65 one-line changes. One of the four
  was a setting equal to Mermaid's default, now removed. Three were the
  setting that makes a drawing state its own size, which no test held
  for any type; the drawing test now holds it for every type. The final
  run caught 67 of 67, and nine more of the Go list and the builder's
  sentences were each caught.
  Runs, all in the worktree: `rb-ws12-owner-20261227a` (99 rows, 21 in a
  browser, all passed), `rb-ws12-affected-20261227a` (1,719 rows, one
  failing on time under another session's load) and
  `rb-ws12-timeline-row-20261227a` (that row alone, passed). A first
  start of the owner's rows failed at once on a run name given as a Make
  argument; the name is an environment variable.
  Not done: nothing is committed or merged; `make check` was not run; the
  visual rows and the Recovery and extensions rows that open a deck were
  not run.
  Next: the maintainer decides whether to commit WS-12 on its branch.
  WS-4 and WS-11 wait on Q-5 and Q-6; WS-6 follows WS-4. Checked with
  `make lint-markdown`.
- **2026-12-27, Q-5 and Q-6 answered.** The maintainer answered both in
  this session. Q-5: the notices cover everything that ships, which adds
  the renderer's Node binary, twelve font files and 66 packages to G-4.
  For `elkjs` the notices carry its EPL-2.0 text and the address of its
  source; the legal reading stays owed, the maintainer arranges it, and
  WS-4 is not held for it (K-9). Q-6: the renderer stays on `pdf-lib`
  1.17.1, so G-11 is declined, WS-11 is not planned, K-11 is closed and
  K-25 records the risk accepted. Nothing was built or installed.
  Next: the maintainer decides whether to commit WS-12 on its branch.
  WS-4 is open; WS-6, WS-7 and WS-14 follow it. Checked with
  `make lint-markdown`.
- **2026-12-27, WS-4 run.** At the maintainer's word ("Start WS-4"), in
  the worktree on `rb-authoring-ws12-diagram-types`, uncommitted beside
  WS-12's changes; no branch was made for it. Two of its three halves
  are built: the reporting runtime's installation and the web client
  carry their license texts (G-4's results, D-21, D-22). The Go
  binaries' texts are not built. Adopted harness text fixes the image's
  inputs (F-36), so that half is drafted as AL-11 (section 7.10) and
  put to the maintainer as Q-7, with Q-8 on one pin. F-31 to F-37 hold
  what was found and K-26 to K-28 the new risks. D-14's outcome is
  corrected (F-35, D-23).
  Twelve files changed for WS-4. Three of them WS-12 also changed:
  `apps/web/vite.config.ts`, `apps/web/e2e/report-builder.spec.ts` and
  the Report Composition row catalog. A patch of WS-12's changes alone
  was saved before the first WS-4 edit, so the two can be committed
  apart.
  Mutations: 24 of 24 on the build's two modules, after two tests were
  extended for two that passed at first; 6 of 6 on the installation
  build; 7 of 7 on the web build's notices. Each failed on the new
  check.
  Runs, all in the worktree and all passed: `rb-ws4-affected-20261227a`
  (898 rows), `rb-ws4-owner-20261227a` (99 Report Composition rows, 21
  in a browser), `rb-ws4-owner-reporting-20261227a` (56 Reporting
  rows), `rb-ws4-harness-contract-20261227a` (the contract suite, which
  holds the build's unit tests) and the telemetry conformance
  operation. Lint for types, scripts and frontend, `make format`,
  `make generate`, the generated and schema source checks and
  `make lint-markdown` pass there.
  Not done: nothing is committed or merged; the Go half; `make check`
  and `make release-check` were not run, so no image was built from the
  new installation and no release archive's notices were made from it;
  the visual rows were not run, since no capture shows a notice.
  After those runs the text's opening lines were reworded to say that a
  listed dependency may add no code to the client (F-37). No test reads
  those lines. The type and frontend lints, the generated source check
  and the served-notices row passed again
  (`rb-ws4-notices-row-20261227b`); the larger runs were not repeated.
  Next: the maintainer answers Q-7 and Q-8 and decides whether to
  commit WS-12 and WS-4. WS-6, WS-7 and WS-14 are no longer held by
  WS-4. Checked with `make lint-markdown`.
- **2026-12-27, WS-12 and WS-4 committed, AL-11 adopted.** At the
  maintainer's word ("Yes, commit the two to the work tree branch and
  adopt AL-11"). On `rb-authoring-ws12-diagram-types` in the worktree,
  WS-12 is commit `ecfbc60d2` (20 files) and WS-4 is commit `a7926e039`
  above it (12 files). WS-12's commit was staged from the patch saved
  before the first WS-4 edit, so it holds the tree WS-12's runs passed
  on; the working tree was not touched, and it is clean after the two.
  Nothing is pushed or merged.
  AL-11 is applied, uncommitted, to the Testing Harness NLSpec in the
  main checkout, with its Appendix J record (section 7.10). Q-7 is
  answered by it. Q-8, the `gcc-16-base` pin, was put in the same
  question and not answered, so it stays open and nothing is pinned.
  Not done: the Go half of WS-4 is not built; the tracker stays
  untracked in the main checkout.
  Next: the Go half of WS-4, which AL-11 opens; WS-6, WS-7 and WS-14
  are open too. Checked with `make lint-markdown`.
- **2026-12-27, WS-4 Go half built, `gcc-16-base` pinned.** At the
  maintainer's word ("Build it, pin the newest gcc-16-base"). In the
  worktree on the new branch `rb-authoring-ws4-go-license-texts`, above
  `a7926e039`: 12 files changed and one added, not committed.
  Built: the staging module, its call and key in the image producer,
  one copy line in `deploy/mvp/Containerfile`, a sentence of the
  deployment README, the producer's fixture and tests, the pin with the
  copyright rule that lets it stand (D-25), and the renderer test's
  check of the four GCC texts. `make generate` moved two generated
  files: the pin file's digest in the extensions artifact, and the
  render index.
  Pin: `gcc-16-base` `16-20260322-1ubuntu1`, 38,296 bytes, its digest
  read from the snapshot's index under a release file that `gpgv`
  accepts with the Ubuntu archive keyring. "Newest" was read as the
  newest build in the pin's snapshot; `1ubuntu1.1` exists since (Q-9).
  Runs, all passing: `rb-ws4b-slidev-20261227a` and
  `rb-ws4b-final-rows-20261227a` (the renderer row; the second with
  the cache off, after the mutations), `rb-ws4b-readiness-20261227a`
  and `rb-ws4b-final-readiness-20261227a` (the producer's tests' row,
  which is in no affected set), `rb-ws4b-affected-20261227a` (115 rows
  in 70 units, over every changed file but the regenerated Go file),
  `rb-ws4b-owner-extensions-20261227a` (43 rows),
  `rb-ws4b-owner-reporting-20261227a` (56),
  `rb-ws4b-owner-reportcomposition-20261227a` (99),
  `rb-ws4b-package-20261227a` (`make package-release`) and
  `rb-ws4b-inspect-20261227a` (`make package-inspect`). The
  regenerated Go file alone re-keys 185 units and 964 rows for one
  changed digest, which the extensions module reads, so that owner's
  slice ran in their place. `make source-check` with `CHECK=generated`,
  `schema` and `toolchain`, `make lint` with `CHECK=scripts` and
  `types`, and `make format` pass.
  Image of the package run, `sha256:e88eab34…`: 76 files under
  `/usr/local/share/licenses/cartulary/`, equal to an independent
  reading of its four binaries and the module cache.
  Mutations: 30 of 30 on the staging and its call, two of them after a
  check was tightened; six of six on the copyright rule, one after a
  case was added; three of three on the installation build, two only
  with the cache off (F-39); and one repeated through the registered
  row.
  Not done: nothing is committed or merged; `make check` and
  `make release-check` were not run; the image was built and inspected
  and not started. New here: F-38 to F-40, D-24, D-25, Q-9, K-29 and
  K-30. Q-8 is answered and K-26 is closed in the worktree.
  Next: the maintainer decides on a commit of this step and answers
  Q-9. WS-6, WS-7 and WS-14 are open. Checked with `make
  lint-markdown`.
- **2026-12-27, WS-4 Go half committed.** At the maintainer's word
  ("commit the Go license texts and the gcc-16-base pin on their branch
  in the worktree"). Commit `b98cc5a7b` on
  `rb-authoring-ws4-go-license-texts`, above `a7926e039`: 13 files, the
  tree the runs of the entry above passed on. The worktree is clean.
  The message carries the verification, what was not run, and the two
  things known and left (F-38, F-40).
  Not done: nothing is pushed or merged, so `main` holds none of the
  six commits of the stack; the tracker stays untracked in the main
  checkout; Q-9 is open.
  Next: WS-6, WS-7 and WS-14 are open. Checked with `make
  lint-markdown`.
- **2026-12-27, WS-6 built.** At the maintainer's word ("WS-6: build the
  forty diagram icons in the separate worktree"). In the worktree on the
  new branch `rb-authoring-ws6-diagram-icons`, above `b98cc5a7b`: 32
  files changed and three added, not committed.
  Built: G-6's result lists it. The glyphs are authored kit source and
  not generated, which departs from G-6's remediation (D-26, F-42).
  Runs, all passing: `rb-ws6-owner-20261227a` (99 rows),
  `rb-ws6-affected-final-20261227a` (225 rows over 34 files; the kit's
  README changed after it) and `rb-ws6-visual-20261227a` (five visual
  rows). `rb-ws6-affected-20261227a` failed two rows on this step's own
  omissions, both repaired before the runs above. `make generate` moved
  one generated file, the render index, for seven catalog titles.
  Mutations: 27 of 27 in direct runs and four rows of three mutated
  trees through the registered rows.
  Not done: nothing is committed or merged; `make check` and
  `make release-check` were not run. New here: F-41 to F-43, D-26 to
  D-29, K-31 and K-32.
  Next: the maintainer decides on a commit of this step. WS-7 and WS-14
  are open; Q-9 is open. Checked with `make lint-markdown` in both
  checkouts.
- **2026-12-27, WS-6 committed.** At the maintainer's word ("commit the
  forty diagram icons on their branch in the worktree"). Commit
  `baf9fa7de` on `rb-authoring-ws6-diagram-icons`, above `b98cc5a7b`:
  35 files, 32 changed and three added. 34 of them are the tree the
  runs of the entry above passed on; the 35th, the slide kit's README,
  was written after them and is checked by `make lint-markdown` alone.
  The worktree is clean. The message carries the verification and what
  was not done.
  Not done: nothing is pushed or merged, so `main` holds none of the
  seven commits of the stack; the tracker stays untracked in the main
  checkout; Q-9 is open.
  Next: WS-7 and WS-14 are open. Checked with `make lint-markdown`.
- **2026-12-27, WS-7 built.** At the maintainer's word ("build the
  diagram text editor (CodeMirror 6) in the separate worktree"). In
  `.claude/worktrees/rb-authoring-ws0` on the new branch
  `rb-authoring-ws7-diagram-text-editor`, above `baf9fa7de`: 29 files
  changed and eight added, not committed.
  Built: G-7's result lists it. Three things differ from the plan. The
  field's chunk loads beside the builder's and not on first need (D-31).
  The field has no lint package and no language package (D-30). A
  refused statement has a line, which the plan asked for "once its
  check reports the statement" (D-33).
  Runs on the final tree, all passing: `rb-ws7-generated-20261227a` and
  `rb-ws7-schema-20261227a` (the generated-artifact and JSON-shape
  checks), `rb-ws7-affected-final-20261227a` (`make test-slice AFFECTED=check` over the 37 files, 899 rows, 12 of 81 units from the cache),
  `rb-ws7-owner-final-20261227a` (103 rows) and the two ordinary visual
  passes G-7 names. Earlier runs: `rb-ws7-owner-20261227a` passed 103
  rows before the last changes; `rb-ws7-browser-20261227a` to `f` are
  the new browser row alone, of which `a` and `d` failed on the test's
  own expectations and `e` on the least height that F-45 describes;
  six `rb-ws7-probe-*` runs ended in a failure on purpose, four to
  keep pictures and two to look for an element under two stray pixels
  (F-48); seven `rb-ws7-mutation-*` runs each carried one mutation,
  six failing as meant and one passing (F-46). Every probe and mutation
  was taken out again. `make frontend-lockfile-update`,
  `make bootstrap PART=frontend`, `make generate` and `make format`
  passed. The unit mutations ran by direct tool runs, which are not
  canonical verification.
  Corrected on the way: I told the maintainer that a click in the
  field's blank part did not reach the text. That was wrong for
  Chromium (F-46), and I said so in the next note.
  Not done: nothing is committed, pushed or merged; `make check` and
  `make release-check` were not run. New here: F-44 to F-48, D-30 to
  D-36, K-33 to K-35.
  Next: the maintainer decides on a commit of this step. WS-14 is open;
  Q-9 is open. Checked with `make lint-markdown` in both checkouts.
- **2026-12-27, WS-7 committed.** At the maintainer's word ("commit the
  diagram text editor on its branch in the worktree"). Commit
  `cd4625356` on `rb-authoring-ws7-diagram-text-editor`, above
  `baf9fa7de`: 37 files, 29 changed and eight added. They are the tree
  the final runs of the entry above passed on; a digest of the
  worktree's changes taken after those runs matched before staging. The
  worktree is clean. The message carries the golden refresh record, the
  verification and what was not done.
  Not done: nothing is pushed or merged, so `main` holds none of the
  eight commits of the stack; the tracker stays untracked in the main
  checkout; Q-9 is open.
  Next: WS-14 is open. Checked with `make lint-markdown`.
- **2026-12-27, WS-14 built.** At the maintainer's word ("build marked
  changes (diff 9.0.0) in the separate worktree"). Branch
  `rb-authoring-ws14-marked-changes` in the worktree, above `cd4625356`:
  37 files, 28 changed and nine added, not committed.
  Built: G-14's result lists it. Two things go beyond the plan's words.
  The comparison is bounded, because the library's own search can hold
  the tab for minutes on texts the deck can store (F-49, D-38). The
  record check gives the texts `Update` would change in place of a yes
  or no, so the menu and the comparison cannot disagree.
  Runs on the final tree, all passing: `rb-ws14-owner-20261227a` (`make
  test-slice OWNER=module.reportcomposition`, 106 rows, the browser rows
  among them; only Markdown changed after it),
  `rb-ws14-affected-20261227a` (`make test-slice AFFECTED=check` over
  the 37 files, 902 rows), `rb-ws14-visual-20261227a` (the builder's
  five visual rows on the committed goldens), `make source-check
  CHECK=generated` and `CHECK=schema`, and `make lint-markdown` in both
  checkouts. Other runs: the first `make generate` failed on three row
  names over 63 characters and passed once they were shortened;
  `rb-ws14-probe-20261227a` ended in a failure on purpose, to keep
  pictures and contrast figures; `rb-ws14-mutation-20261227a` to `c`
  each carried mutations and failed as meant. The probe and every
  mutation were taken out again, and a digest of the tree matched
  before and after each. `make frontend-lockfile-update`, `make
  bootstrap PART=frontend` and `make format` passed. The unit
  mutations and the timings ran by direct tool runs, which are not
  canonical verification.
  Not done: nothing is committed, pushed or merged; `make check` and
  `make release-check` were not run; G-14's result lists what was not
  tried. New here: F-49 to F-52, D-37 to D-41, K-36 to K-38.
  Next: the maintainer decides on a commit of this step. Every build
  the adopted units open is now done; the rest wait on Q-1 to Q-4 and
  Q-9. Checked with `make lint-markdown` in both checkouts.
- **2026-12-27, WS-14 committed.** At the maintainer's word ("commit
  marked changes on its branch in the worktree"). Commit `bce2e1ee6` on
  `rb-authoring-ws14-marked-changes`, above `cd4625356`: 37 files, 28
  changed and nine added. They are the tree the final runs of the entry
  above passed on; a digest of the worktree's changes taken after those
  runs matched before staging. The worktree is clean. The message
  carries the verification and what was not done.
  Not done: nothing is pushed or merged, so `main` holds none of the
  nine commits of the stack; the tracker stays untracked in the main
  checkout; Q-9 is open.
  Next: no build is open. The rest wait on Q-1 to Q-4 and Q-9, and on
  the maintainer's word for a merge into `main`. Checked with
  `make lint-markdown`.
- **2026-12-27, Q-9 answered and the pin moved.** The maintainer chose
  "Move it now" when asked. Commit `4e8261186` on
  `rb-authoring-q9-system-package-snapshot`, above `bce2e1ee6`: three
  files. Changed: `tools/toolchain_pins.json` (the snapshot date and 19
  packages' version, path, size and digest), and two generated files
  that hold its digest,
  `internal/gen/contractextensions/artifacts_gen.go` and
  `tools/execution_topology_render_index.json`, through `make generate`.
  Source of the builds: the three package indexes of the snapshot
  `20261227T000000Z` (release, updates and security pockets), each
  matched to its release file, and each release file checked with `gpgv`
  against the distribution's archive keyring. For every package the pin
  takes the highest version the three hold. A script compared the old
  and new builds' dependency names: none changed. Proof, all passing:
  `make source-check CHECK=toolchain`, `CHECK=generated` and
  `CHECK=schema`; `rb-q9-renderer-20261227a` (the renderer row with the
  cache off, which downloaded the 19 archives and built the
  installation); `rb-q9-affected-20261227a` (the pin file's affected
  rows, 45); `rb-q9-reporting-20261227a` (56 rows),
  `rb-q9-composition-20261227a` (106 rows, the browser rows that export
  a PDF among them) and `rb-q9-extensions-20261227a` (43 rows);
  `rb-q9-package-20261227a` (`make package-release`) and
  `rb-q9-inspect-20261227a` (`make package-inspect`). All 41 pinned
  archives are present with the pinned size and digest. In the
  installation and in the built image, `libc.so.6`, `libexpat.so.1`,
  `libstdc++.so.6` and `libgbm.so.1` are byte for byte the files of the
  new packages, and in the image `libdbus-1.so.3` too. Release check:
  `rb-q9-release-check-20261227a` (`make release-check`, once) failed.
  Five of its seven rows passed, the package smoke among them; the
  reference-pack and operational-recovery smokes timed out under host
  load (F-55). On a quiet host the two rows passed alone on the same
  tree and image, `rb-q9-smokes-20261227a` (385 s and 426 s, 14 of 14
  reference-pack scenarios). In all three smokes the renderer container
  of the new image qualified with exit code 0. Not done: nothing is
  pushed or merged; the release check was not rerun, so no single run of
  it passed on this tree; `make check` was not run. The other libraries
  of the installation were not compared file by file; the build takes
  them from the same verified archives. New here: F-53 to F-55, K-39,
  K-40; K-29 is closed. Asked afterwards whether to rerun the release
  check on the quiet host, the maintainer answered "Leave it": the
  stack's full check after its merge stands for it. Next: Q-1 to Q-4
  are open, and a merge into `main` waits on the maintainer's word.
  Checked with `make lint-markdown`.
- **2026-12-27, the stack merged into `main`.** At the maintainer's
  word, "Merge the ten-commit stack into main, with no run active in
  that checkout". `main` had gained five commits since the stack's base
  and stood at `0f365248c`, so the merge is a commit of its own,
  `0ce536b91`, built on the branch `rb-authoring-merge` in the worktree
  and then taken by `main` as a fast-forward. No run was active in the
  main checkout, and its five pending specification files and two
  untracked trackers are as they were (same status, same patch id).
  Conflicts, three files of nine changed on both sides: `c0eec4e16` had
  moved the builder's unavailable commands and menu items to the native
  disabled state. The merge keeps that convention: Undo and Redo are
  the stack's icon buttons with it, and a menu item has it beside the
  stack's description. The render index was regenerated. Four of the
  stack's assertions followed: three on the unavailable `No icon` item
  read the native state, and the focus ring of Undo and Redo is checked
  at the end of the accessibility test, where each can hold focus; on
  a fresh deck neither can take it now.
  Proof on the merged tree, before `main` moved:
  `make source-check CHECK=generated`, `CHECK=schema` and
  `CHECK=toolchain`; `make lint CHECK=types` and
  `CHECK=frontend-boundary`; `rb-merge-composition-20261227a` (the
  owner's rows, 105 of 106, the accessibility row failing on the check
  above) and `rb-merge-a11y-20261227a` (that row passing after the
  change); `rb-merge-visual-20261227a` (`make browser-e2e SUITE=visual`,
  56 rows, on both sides' committed goldens);
  `rb-merge-check-20261227a` (`make check`, 2,098 rows).
  Not done: `make ci` and `make release-check` were not run on the
  merged tree; nothing is pushed; the moved focus ring check was not
  proved again by a mutation; no Make ran in the main checkout, whose
  installed packages are those of before the merge until its next run
  installs them. The eleven branches stay in the worktree.
  Next: Q-1 to Q-4 are open; the five specification files wait on the
  maintainer's word to commit. Checked with `make lint-markdown`.
- **2026-12-27, the adopted specification text and this tracker
  committed on `main`.** At the maintainer's word, "Commit the adopted
  specification text: five files pending in the main checkout". Each of
  the five files was first rebuilt as the committed text plus the edits
  recorded when AL-2, AL-3, AL-4, AL-8 and AL-10, then AL-4a, then AL-11
  were applied; all five equal the pending files, so the commit holds
  the adopted units and nothing of another session. Appendix J's three
  new records link to this tracker, which was untracked; asked, the
  maintainer answered "Commit it too", so the commit holds six files.
  One commit on `main`, above the merge `0ce536b91`, with no run active
  in the checkout. It cannot name itself here: it is the commit that
  adds this file.
  Not done: nothing is pushed. `make lint-markdown` is the only check a
  documentation change takes, and it passes.
  Next: Q-1 to Q-4 are open. Checked with `make lint-markdown`.
- **2026-12-27, Q-3 answered and a closing face examined.** Asked with
  three choices, the maintainer chose "Allow all four fonts"; on the
  closing face, "Examine it first". Recorded under Q-3; G-3 notes the
  four fonts, and AL-1 is to draft.
  The examination ran in scratch with the installed renderer's
  browser, its launch arguments and its fonts: twenty-three runs over
  two candidate fonts, with only the product's fonts in reach and with
  this machine's. Results are F-56 and F-57, with K-41; Q-10 puts the
  choice and names its one condition. The renderer's deck PDF check and the server's reader (run
  through a test overlay, with no file in the tree) admit the PDFs
  printed with the closing face.
  Not done: nothing is planned or built for the closing face, and no
  font entered the tree. The frame document's growth with four fonts
  is not measured. Bold text, the mono family, other browsers and the
  builder itself were not tried.
  Next: Q-10, then AL-1's draft. Q-1, Q-2 and Q-4 stay open. Checked
  with `make lint-markdown`.
- **2026-12-27, Q-10 answered.** Asked with four choices, the
  maintainer chose "Add it, drop selectors": the closing face joins
  WS-3 as a fifth font, and the kit draws without variation selectors
  while the stored text keeps them. Recorded under Q-10 and G-3, with
  AL-12 for the unit WS-3 drafts if adopted text has to change; K-17
  and K-41 are planned, not closed.
  Not done: nothing is built, no font entered the tree, and no unit is
  drafted. Whether adopted text speaks of drawing typed characters as
  they are stored was not read for slide text; WS-3 reads it.
  Next: AL-1's draft, then WS-3 once it is adopted. Q-1, Q-2 and Q-4
  stay open. Checked with `make lint-markdown`.
- **2026-12-27, AL-1 drafted.** At the maintainer's word ("WS-S: draft
  AL-1, the font manifest digest sentence, in the tracker"). The draft
  is section 7.11 and nothing of it is adopted. Reading the adopted
  text before drafting found that the digest is one of three passages
  the five fonts touch (F-58), so the unit has three parts: AL-1a the
  digest, whose value WS-3 owes; AL-1b the vendored faces as a font
  source in the harness NLSpec; AL-1c Core 04's deck sentence and
  AC-680, needed only if reports are to draw as today. Q-11 puts that
  choice, with decks only recommended.
  Checked by script: the eight `Now` quotes each occur once in the
  document their part names, and the nine `Proposed` blocks hold none
  of Design §2.1's patterns.
  Not done: no specification file changed. No report was drawn with the
  new fonts in either form. How the export page is handed font files
  was not read.
  Next: Q-11 and the adoption of AL-1b, with AL-1c under the
  recommended answer; then WS-3. Q-1, Q-2 and Q-4 stay open. Checked
  with `make lint-markdown`.
- **2026-12-27, Q-11 answered.** At the maintainer's word ("Q-11: decide
  whether generated reports draw with the new fonts too"). Before the
  question was put, its unmeasured part was measured in scratch: twelve
  samples of report-style text and eight font family lists, drawn by
  the installed renderer's Chromium with the runtime's font
  configuration as it is, with the five files added, and with the four
  Noto fonts added (F-59). Three options were put, and the answer is
  "One set, all five". Core 04 stays as it is and AL-1c is withdrawn.
  The draft's checks were rerun on what remains: six `Now` quotes each
  occur once, and seven `Proposed` blocks hold none of Design §2.1's
  patterns. K-42 records what reaches generated reports.
  Not done: no report was generated with the new fonts; the samples
  were a page of text. Nothing is adopted or built.
  Next: the adoption of AL-1b, then WS-3. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, AL-1b adopted and applied.** At the maintainer's word
  ("WS-S: apply AL-1b to the harness spec, once you adopt it"), and on
  the answer "Adopt AL-1b (Recommended)" to a question that showed the
  unit's words. Before the question the draft was rechecked against the
  files as they stood: the six `Now` quotes matched, no other session
  had pending edits in the two files, and a search of every
  specification document with white space normalized found no further
  restatement. Applied in the main checkout, uncommitted: the Testing
  Harness NLSpec (TH-HARNESS-REQ-886, the key sentence of
  TH-HARNESS-REQ-060, TH-HARNESS-AC-228) and Appendix J (one §J.1
  paragraph, one §J.2 row). Section 7.11 holds how it was applied and
  proved, and the marks added.
  Not done: nothing is built, so the specification is ahead of the
  runtime build until WS-3. AL-1a is not adopted. Nothing is committed.
  Next: WS-3 at the maintainer's word. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, AL-1b and the font decisions committed.** At the
  maintainer's word ("Commit the adopted AL-1b text and the tracker on
  main (three files)"). One commit on `main` holds the Testing Harness
  NLSpec, Appendix J and this tracker with its records of Q-3, Q-10,
  AL-1's draft, Q-11 and AL-1b. Before committing, the two
  specification files were compared with the staged copies and with
  the commit before, and this tracker with the commit before and with
  a replay of its last edit: nothing of another session is in them. No
  run was active in the main checkout. This entry does not name the
  commit, which is the one that holds it.
  Not done: nothing is pushed, and nothing is built.
  Next: WS-3 at the maintainer's word. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, WS-3 built.** At the maintainer's word ("WS-3: build the
  five fonts and the selector rule in the separate worktree"). The host
  reset once during the step, and it went on at the maintainer's word.
  Built in the worktree on `rb-authoring-ws3-symbols-font`, above
  `a95e59b84`: 63 paths, 37 changed and 26 added, 15 of the added ones
  the five font folders. G-3 holds the result against each criterion;
  F-60 to F-67, D-42 to D-48 and K-43 to K-47 hold what was found and
  chosen; Q-12 is new. This tracker was edited in the worktree for this
  step, so `main`'s copy does not hold this entry until WS-3 merges.
  - Verification on the final tree, through Make in the worktree: `make
    test-slice AFFECTED=check` over the 63 paths, 909 rows and 83 units;
    `make test-slice OWNER=module.reportcomposition`, 110 rows; `make
    test-slice OWNER=module.reporting`, 56 rows; the renderer row with
    the cache off; `make browser-e2e SUITE=visual` twice, 57 rows each;
    `make source-check` for generated files and schemas; `make lint` for
    types, scripts and the frontend boundary; `make format`.
  - Golden refresh record. Trigger: a vendored-font pin changed and its
    rendered effect was reviewed. A baseline visual run passed all 56
    existing rows on the committed goldens and failed only the new
    capture, which had no golden. `make browser-e2e-visual-update` then
    wrote one file, `report-builder-symbols-linux.png`, for row
    `module.reportcomposition.visual.capture_a_slide_of_symbols_emoji_and_characters_c681862390`
    (capture `visual.capture.0aab358130c988fbd4f8`, no registered
    fixture); a comparison by digest of the 273 goldens before and after
    found none changed. The picture was read: every symbol in the four
    text styles, two crossed boxes, two identical warning lines and the
    flowchart's labels. No viewport, zoom, mask, scroll rule or capture
    scope changed. Validation runs: `20261228T015421Z-p600054` and
    `20261228T015808Z-p627065`.
  - Mutations, each restored by digest, 47 in all: 30 one-line changes
    to the selector rule, the font order and the frame's reader each
    fail a unit test, once the kit's drawing test was widened to all ten
    places that write text (seven had passed); one more showed a check
    that could never fire, which was taken out; twelve changes to the
    runtime build's face module fail its tests; a changed byte in a
    vendored font stops the runtime build, which names the file, and a
    build that skips the copy or the license fails the renderer row; a
    file missing from the build's list and one too many each fail the
    symbols browser row at the intended check.
  - Failed on the way and repaired: the renderer row on the read
    boundary (F-63); the installed-renderer row on the host's fonts
    (F-64); the first affected run on formatting and on the built-bundle
    scan (F-66).
  - Not done: `make check`, `make ci` and `make release-check`. Nothing
    is committed. No browser but Chromium was tried. A report was not
    generated with the new fonts (F-59 stands as measured). The times of
    F-66 and F-67 are from a loopback server.
  - Next, each at the maintainer's word: adopt AL-1a and AL-12; commit
    WS-3 on its branch; Q-12; Q-1, Q-2 and Q-4 stay open.
  - Checked with `make lint-markdown`.
- **2026-12-27, WS-3 committed on its branch.** At the maintainer's word
  ("WS-3: commit the five fonts and the selector rule on their branch in
  the worktree"). One commit on `rb-authoring-ws3-symbols-font`, above
  `a95e59b84`, holds the 63 paths of the step, this tracker among them.
  Before committing, the paths were compared with the list the affected
  run used, and that run was made again on the tree as it stood: 909
  rows and 83 units pass with no cache miss, so the commit holds the
  tree the runs passed on. The font manifest has the digest AL-1a names.
  No run was active in the worktree. This entry does not name the
  commit, which is the one that holds it.
  Not done: nothing is pushed or merged, and `main` has none of it.
  `make check` was not run.
  Next, each at the maintainer's word: adopt AL-1a and AL-12; Q-12; the
  merge; Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, AL-1a and AL-12 adopted and applied.** At the
  maintainer's word ("WS-S: adopt AL-1a (font manifest digest) and AL-12
  (text drawn without variation selectors)"). A recheck first matched
  every `Now` quote once in its file, found REQ-RC-108 and `RC-FIX-128`
  free, and swept the adopted documents with white space normalized. It
  found one thing the draft of AL-12 had not said: Core 04 REQ-04-046d
  and AC-680 use the words "the characters typed" for markup in deck
  text. Asked, the maintainer adopted AL-12 "As drafted (Recommended)"
  and chose "Main checkout now (Recommended)" for where the text goes.
  Applied in the main checkout, uncommitted, by a script that took the
  words from this tracker, staged them over copies and wrote only when
  the files still equalled the staged originals: the Testing Harness
  NLSpec, one digest in TH-HARNESS-REQ-255; Report Composition 2.10.0,
  its front matter, one version sentence, REQ-RC-108 after REQ-RC-103
  and the `RC-FIX-128` row; Appendix J, one record paragraph and one
  ledger row, placed after another session's pending records, and a
  later-record cell on SU-17's row. Each adopted passage stands once,
  the earlier digest is gone from the NLSpec, and undoing every change
  gives the text before. In the worktree, this tracker and one line of
  the analyst guide's sources, which names Composition 2.10.0.
  Not done: nothing is committed in either checkout. The adopted text is
  ahead of `main`'s product until WS-3 merges. Section 8 of Composition
  no longer runs in number order: REQ-RC-108 sits beside the sentences
  it qualifies. No Core 04 sentence was drafted.
  Next, each at the maintainer's word: the merge of WS-3; the commit of
  the adopted text on `main`; Q-12; Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown` in both checkouts; the trace tool's counts are unchanged.
- **2026-12-27, the adoption note committed and WS-3 merged into
  `main`.** At the maintainer's word ("WS-3: commit the adoption note
  (tracker, guide) on its branch, then merge it into main"). One commit
  on `rb-authoring-ws3-symbols-font`, above `6f2cee4e3`, holds this
  tracker and the analyst guide's sources line. `main` was still at
  `a95e59b84`, the branch's base, so it takes the two commits by
  fast-forward: no merge commit and nothing to resolve. Checked first:
  no harness, Make, Vitest or Playwright process on the host; none of
  the 63 paths the merge changes is among the main checkout's 35 pending
  paths; none of the 26 files it adds exists there. The tree is the one
  WS-3's runs passed on, with Markdown changes only above it. This entry
  was written before the fast-forward and does not name its own commit.
  Not done: no Make ran in the main checkout, so nothing was run on its
  working tree, which also holds another session's pending Go and
  Timeline test edits. `make check`, `make ci` and `make release-check`
  were not run for WS-3. The adopted text of AL-1a and AL-12 stays
  uncommitted in the main checkout. Nothing is pushed.
  Next, each at the maintainer's word: the commit of the adopted text on
  `main`; Q-12; Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, the adopted text of AL-1a and AL-12 committed on
  `main`.** At the maintainer's word ("Commit the adopted AL-1a and
  AL-12 text on main (three files, my lines only)"). One commit on
  `main`, above the fast-forward of WS-3, holds the Testing Harness
  NLSpec, Report Composition 2.10.0, Appendix J and this tracker.
  Appendix J also held another session's pending records, 235 added
  lines and two changed ones, so its committed form was built from the
  committed text plus this plan's lines alone and placed in the index
  without touching the working file. Shown by script before committing:
  that form adds 37 lines and changes one, the lines left pending equal
  the other session's exactly, and none of them is in the commit. The
  other two specification files held this plan's lines only. No run was
  active in the main checkout. This entry does not name the commit,
  which is the one that holds it.
  Not done: nothing is pushed. In the committed Appendix J this plan's
  record follows AL-1b's; the other session's pending records sit before
  it in the working file and will be committed there.
  Next, each at the maintainer's word: Q-12; Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, Q-12 answered.** At the maintainer's word ("Q-12: decide
  whether the diagram frame takes its fonts by message"). Read first:
  Q-12 with F-63, F-66, F-67, D-43, K-43 and K-44; Core 04 REQ-04-046e
  and AC-684 as committed; the frame's script, its font reader and its
  protocol. Measured first, on the built files: the frame document with
  and without its font blocks, and whether the server compresses (F-68).
  Asked with three options, the maintainer chose "Send by message
  (Recommended)". Recorded: the answer under Q-12, F-68, G-3's follow-on
  with its pass criteria, unit AL-13 as to draft, workstream WS-15, K-43
  and K-44 as planned, and the new risk K-48.
  Not done: AL-13 is not drafted and nothing is built. No project file
  but this tracker changed, and it is uncommitted in the main checkout.
  Next, each at the maintainer's word: draft AL-13; Q-1, Q-2 and Q-4
  stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, AL-13 drafted.** At the maintainer's word ("WS-S: draft
  AL-13, the Core 04 sentence on what the diagram frame receives, in the
  tracker"). Section 7.13 holds the draft with its reading, its sweep
  and its checks. The unit has two parts. AL-13a adds the deck font
  files to the sentence, and WS-15 waits on it. AL-13b was found on the
  way: the frame already receives a diagram block's identifier,
  positions, reveals and dimmed boxes, which the adopted sentence does
  not name (F-69). AC-684 and every other document stay as they are.
  Not done: nothing is adopted and no specification file changed. This
  tracker is uncommitted in the main checkout, with the record of Q-12.
  Next, each at the maintainer's word: adopt AL-13a, with or without
  AL-13b; then WS-15. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, AL-13 adopted and applied.** At the maintainer's word
  ("WS-S: adopt AL-13a (the font files), with or without AL-13b (the
  members already sent)"). The recheck before applying passed and found
  a shorter form of AL-13b. Asked whether AL-13b is adopted too, with
  both forms and AL-13a alone as options, the maintainer answered "Both,
  short form (Recommended)". Applied in the main checkout, uncommitted:
  one sentence of Core 04 REQ-04-046e, and in Appendix J one record
  paragraph, one ledger row and a later-records entry on the row of SU-1
  to SU-11 and SU-13. This plan's lines in Appendix J follow its
  committed record of AL-1a and AL-12; the other session's pending
  records are untouched. Section 7.13 holds the adopted words, the
  recheck and the proofs.
  Not done: nothing is committed. `main`'s product holds the fonts
  inside the frame document, so it does not meet the sentence's first
  clause until WS-15 is built. Another session's harness run was active
  in the main checkout while the two Markdown files were written.
  Next, each at the maintainer's word: WS-15; the commit of the adopted
  text and this tracker on `main`. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`; the trace tool's counts are unchanged.
- **2026-12-27, the adopted text of AL-13 committed on `main`.** At the
  maintainer's word ("Commit the spec text"). One commit on `main` holds
  Core 04, Appendix J and this tracker, with the records of Q-12, the
  draft of AL-13 and its adoption. Core 04 and Appendix J also held
  another session's pending lines, two changed lines and 235 added ones,
  so the committed form of each was built from the committed text plus
  this plan's lines alone and placed in the index without touching the
  working file. Shown by script before committing: Core 04 gains three
  lines for two, Appendix J gains 29 lines and changes one row, the
  lines left pending in each equal the other session's exactly, and none
  of them is in the commit. The commit waited until no run was active in
  the main checkout. This entry does not name the commit, which is the
  one that holds it.
  Not done: nothing is pushed. `main`'s product does not send the frame
  its fonts by message until WS-15 is built.
  Next, each at the maintainer's word: WS-15. Q-1, Q-2 and Q-4 stay
  open.
  Checked with `make lint-markdown`.
- **2026-12-27, WS-15 built.** At the maintainer's word ("WS-15: build
  frame fonts by message in the separate worktree"). Built on the new
  branch `rb-authoring-ws15-frame-fonts`, cut at `main`'s tip
  `7ba097344` in the worktree. Nothing is committed.
  Changed: the slide kit's font sources (installed names or bytes; the
  source by address is gone); a reader of the deck font files in
  `apps/web/src/services`; the frame's protocol, script and page side;
  the builder's shared context; the web build, which no longer writes
  fonts into the frame document or names its files; and the two files
  that read fonts out of that document, which are removed. Tests: the
  kit's font test and three kit test pages, four web test files, one new
  one for the reader, and the symbols browser row. The catalog loses one
  row, gains one, and two rows gain a title; the source ownership list
  and three READMEs follow. 25 paths beside this tracker, one of them
  regenerated.
  Results, findings and decisions: G-3's follow-on, F-70 to F-72, D-49
  to D-52, K-43, K-44, K-46 and K-49, Q-13.
  Verification on the final tree: the owner slice, 110 rows; the
  affected rows over the 25 paths, 908 rows; four lints with the cache
  off and three source checks. The visual suite, 57 rows with no golden
  refreshed, ran before the last change, which was to a browser test.
  Eighteen mutations each fail a test. One further mutation changed
  nothing a test could see and was dropped. A first form of one browser
  mutation passed, which is F-72.
  Not done: `make check`, `make ci` and `make release-check`; a commit;
  anything on `main`. Not measured: the builder itself, an ordinary
  browser profile, a slow link.
  Next, each at the maintainer's word: the commit of WS-15 on its
  branch; its merge into `main`; Q-13. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-27, WS-15 committed on its branch.** At the maintainer's
  word ("commit ws15"). One commit on `rb-authoring-ws15-frame-fonts` in
  the worktree holds the 25 paths of the step and this tracker. Before
  committing, the affected rows (908) and the owner slice (110 rows) ran
  again on the tree as it stood and passed with no cache miss, so the
  tree is the one the earlier runs passed on. This entry does not name
  the commit, which is the one that holds it.
  Not done: nothing is pushed, and the branch is not merged. `make
  check`, `make ci` and `make release-check` were not run for WS-15.
  Next, each at the maintainer's word: the merge of WS-15 into `main`;
  Q-13. Q-1, Q-2 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-8 built.** At the maintainer's word ("Form B, there
  are no existing slide decks outside of tests. Do not worry about
  creating a conversion mechanism, just implement the update"), which
  answers Q-1 and Q-2. On the worktree branch
  `rb-authoring-ws8-text-form`, cut at `f2e547249` (WS-15);
  135 paths changed, none committed.
  What changed. The contract: the OpenAPI source of the Composition
  owner defines the text body's `content` and its ten node and inline
  schemas, with the release change set's entries (D-60) and the
  generated contract code. The server: the document's types, its
  decoder's rules and its two text bounds (D-53, D-55). The slide kit:
  it reads and checks the same tree and draws it, and holds no parser.
  The builder: its edits, the text field's reader and writer of typed
  forms, record copies, the event map's key, the starter slides, the
  record check and the comparison (D-56 to D-58). The fixtures: corpus
  revision 4 and its deck files (D-59). The tests of each, with the
  catalog's rows for them: the Composition family holds 117 rows,
  one removed for the kit's parser and one added for the builder's
  reader. The guides beside the code, and the analyst guide's sentence
  on copied text and its limits table.
  Checks, all on the final tree. `make generate` and `make format`
  pass. `make source-check` passes for `CHECK=schema`, `generated` and
  `catalog`. The TypeScript compiler is clean over the web client and
  over its browser tests. `make test-slice OWNER=module.reportcomposition`:
  110 rows, all passed, the browser rows and the PDF comparisons
  among them. `make test-slice AFFECTED=check` over the changed paths:
  1797 rows, all passed. `make browser-e2e SUITE=visual`: 57
  rows, all passed against the committed goldens; no golden changed.
  `make lint` passes for `CHECK=go`, `types`, `frontend`,
  `frontend-boundary`, `scripts` and `backend-boundary`.
  Mutations, each restored from a copy afterwards. Eighteen in the
  kit, the server and the builder, each failing a test: an empty run,
  a line break in a run, an empty line, a marker on a bulleted item, an
  unbounded badge, each of the two bounds in each place, an uncounted
  marker, an empty marker left out of the stored bytes, typed `**` not
  read, bold written back with one asterisk, copied text read for
  marks, same-meaning typing stored, and an event map marker without
  its period. One more in the browser: with copied text read for
  marks, the Incident panel row fails on the note's first line. A
  first form of one mutation, the order of a list item's members in
  its Go type, survived because it cannot change anything: the stored
  bytes are made from the decoded value with its members sorted.
  Not done: nothing is committed, pushed or merged. `make check`,
  `make ci` and `make release-check` were not run. A deck stored in the
  v2 form was not tested, since none exists (K-52). AL-5 is drafted in
  section 7.14 with its version class decided (F-73) and is not
  adopted, so the branch is ahead of the adopted text (K-51).
  Next, each at the maintainer's word: the adoption of AL-5; the
  commit of WS-8 on its branch; the merge of WS-15 and WS-8 into
  `main`, which joins files by hand (K-53); Q-13. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-5 adopted and applied.** At the maintainer's word
  ("Yes, adopt AL-5"), after the answer "Yes, use a cut over" on its
  version class. Applied in the main checkout, uncommitted, with
  `main` at `d2a394a3c`: Report Composition 2.11.0 (30 lines replaced
  by 114), Core 04 (3 lines by 4), the Deck row of `docs/domain.md`,
  and Appendix J (four paragraphs, one row and one later-records
  entry, placed after another session's pending records). The words
  came from section 7.14 by script. Proofs before writing: each
  `Proposed` text occurs once in its file and no replaced `Now` text
  remains; undoing every change gives the files as they were, the
  other session's pending lines in Core 04 and Appendix J among them;
  Core 04 equals its earlier text with the two passages replaced,
  white space aside. After writing, each file equals its staged copy,
  `make lint-markdown` passes there with no finding and changes no
  file, and no adopted document holds the earlier identifier. The
  recheck before applying changed no word (section 7.14).
  Not done: nothing is committed. Core 04 and Appendix J in the main
  checkout hold another session's pending lines too, so a commit of
  the adopted text takes this unit's lines only. WS-8 is still
  uncommitted on its branch and `main`'s product does not meet the
  adopted text (K-51). AL-6, AL-7 and AL-9 no longer wait on AL-5 and
  are not drafted.
  Next, each at the maintainer's word: the commit of WS-8 on its
  branch; the commit of the adopted text on `main`; the merge of WS-15
  and WS-8 into `main` (K-53); Q-13. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-8 committed on its branch.** At the maintainer's
  word ("Yes, commit WS-8"). One commit, `8a5920047`, on
  `rb-authoring-ws8-text-form`, above `f2e547249`: 129 files as git
  counts them, with 37 renames paired, this tracker and the analyst
  guide among them. An earlier form of this entry said 135 paths,
  which was the length of the list given to the affected run. Before
  the commit the
  affected rows (1,797) and the owner's rows (110) were run again on
  the tree as it stood: all passed with no cache miss, so no source had
  changed since the runs recorded above. The adopted text of AL-5 is
  not in this commit: it is applied in the main checkout, uncommitted,
  and this branch's copy of Report Composition is still 2.10.0 until
  the branch meets `main`.
  Not done: nothing is pushed, and the branch is not merged. `make
  check`, `make ci` and `make release-check` were not run for WS-8.
  Next, each at the maintainer's word: the commit of the adopted AL-5
  text on `main`; the merge of WS-15 and WS-8 into `main` (K-53); Q-13.
  Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, adopted AL-5 text committed on `main`.** At the
  maintainer's word ("Yes, commit al-5 on main"). Commit `c21a987b4`,
  above `63934c67e`: four files, Report Composition (30 lines replaced
  by 114), Core 04 (3 by 4), the Deck row of `docs/domain.md`, and
  Appendix J (the SU row's entry and 60 added lines).
  Since the adoption another session had moved `main` one commit and
  had added records to Appendix J's working file, some after this
  unit's. So the commit was built, not taken from the working files:
  each file is `main`'s committed text plus this unit's lines, placed
  in the index only. Proofs before the commit: the change from the
  committed text is line for line the change the adoption made; what
  stays pending against the new commit (8 lines of Core 04, 655 of
  Appendix J) holds no line of this unit; and `make lint-markdown`
  passed on that exact tree, checked out in the worktree, with no
  finding and the trace counts unchanged. After the commit: its tree is
  the linted tree, the four working files are byte for byte as they
  were, and Report Composition and `docs/domain.md` are clean there.
  In the committed Appendix J this unit's record follows the last
  committed record; the other session's pending records come before
  and after it in the working file.
  Not done: nothing is pushed. `main`'s product still stores the
  earlier form (K-51). Section 7.14, which the Appendix J record names,
  reaches `main` with the merge of this branch. This note is a commit
  of its own on the branch, above `8a5920047`, made at the maintainer's
  word the same day; it changes this tracker alone.
  Next, each at the maintainer's word: the merge of WS-15 and WS-8
  into `main` (K-53); Q-13. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-15 and WS-8 merged into `main`.** At the
  maintainer's word ("Merge WS-15 and WS-8 into main, joining three
  files by hand, with no run active there"). Merge commit `5efa0f2a4`,
  with parents `c21a987b4`, `main`'s tip, and `79473fed0`, the tip of
  `rb-authoring-ws8-text-form`. It was built in the worktree on the
  branch `rb-authoring-merge-ws15-ws8`, and `main` was then
  fast-forwarded to it. It brings 147 paths to `main`.
  The join: the generated render index was the one conflict, and `make
  generate` wrote it on the merged tree. The three files K-53 expected
  to be joined by hand merged without conflict. Both sides of each
  were read, and their changes sit in different places: `main`'s
  notices plugin for worker builds and its five package names in the
  notices test, against this plan's removal of the fonts from the
  frame document and its text content. No file of `main`'s eight
  commits reads a deck's text or the diagram frame. `main`'s lockfile
  change needed `make bootstrap PART=node` and `PART=frontend` in the
  worktree.
  Checks on the merged tree, before the commit: the type checks of the
  web app and of the browser tests; `make format`, which changed
  nothing; `make source-check` with `CHECK=generated`, `catalog` and
  `schema`; `make lint` with `CHECK=types`, `frontend`,
  `frontend-boundary` and `scripts`; `make test-slice AFFECTED=check`
  over the 147 paths, 1,941 rows passed, 183 of its 296 units run
  fresh; `make test-slice OWNER=module.reportcomposition`, 110 rows
  passed; `make browser-e2e SUITE=visual`, 57 rows passed with no
  golden changed. Other sessions' runs were active on the host when
  the first of these started.
  The landing: the guards held, with `main` still at `c21a987b4`,
  nothing staged, no run with the main checkout as its folder, and no
  path the merge adds already present there. One of the 147 paths was
  pending in the main checkout: the render index, with another
  session's hashes for three inputs, the Hosts and Identities view
  schemas and the Assessments row catalog. Its working copy there is
  now the merge commit's copy with those three hashes carried over and
  the digest recomputed by the generator's formula, which first
  reproduced the stored digest of all three copies. Proofs after:
  `main`'s tree is the merge commit's tree; the 146 other landed files
  equal the commit; the main checkout's status listing is identical
  before and after, 125 entries; its 111 other modified files are byte
  for byte as before; and the render index's pending difference is
  those three hashes and the digest.
  Not done: `make check`, `make ci` and `make release-check` were not
  run on the merged tree; the check rows outside the 1,941 read no
  path the merge changes. No Make ran in the main checkout. Nothing is
  pushed.
  Afterwards the three sessions busy at that time were sent a notice,
  for information only: that `main` had moved, what the merge brings,
  and that the render index's working copy in the main checkout was
  rewritten with its pending hashes kept.
  This record is a commit of its own on the merge branch, above
  `5efa0f2a4`. The maintainer asked the same day for it to be committed
  and for `main` to be fast-forwarded to it; it changes this tracker
  alone.
  Next, at the maintainer's word: Q-13. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, Q-13 answered.** At the maintainer's word ("Q-13:
  decide how a browser's kept frame document and fonts are replaced
  after an upgrade"). Before asking, the adopted text was read for the
  question, which the entry of Q-13 named as not done, with the
  server's handler and the built client's files (F-77). Four options
  were put: a check before each use, a digest in the file names,
  leaving it as it is, and measuring the first form in scratch before
  deciding. The maintainer chose the check before each use.
  Recorded: the answer in Q-13 and in the opening status, F-77, D-62,
  the second follow-on of G-3 with its pass criteria, unit AL-14 as to
  draft, workstream WS-16, K-49's answer and the new K-54.
  Not done: nothing is built and no project file but this tracker
  changed. AL-14 is not drafted, and which Core document holds it is
  for the draft to settle. No browser was run for this question. This
  record reaches `main` with a commit of its own.
  Next, each at the maintainer's word: the draft of AL-14 in this
  tracker; its adoption; WS-16. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-14 drafted.** At the maintainer's word ("WS-S:
  draft AL-14, the Core requirement on how static files are answered,
  in the tracker"). Section 7.15 holds it in two parts. AL-14a is a
  new requirement in Core 01 §1 and its criterion in Core 04 §9.1A.
  AL-14b is one paragraph on the root document, found on the way and
  offered only with AL-14a.
  Found while drafting. The home is Core 01, which holds the rule that
  the application serves its own browser files; the plan had left the
  document open. A `304` given on a date would confirm a copy of
  another build, so the draft forbids it and drops the date. And the
  rule does not reach a copy stored before it (F-78, K-55), which the
  question put for Q-13 did not say.
  Checks: the section's quote, number, citation, word and count
  checks, listed at its end, all pass. No request was sent to a server.
  `main` had moved from `20abdd5b2` to `3c813008d`, two commits of
  another session on saving a deck when its view closes. Neither
  touches this tracker or a file this draft read, and the branch
  `rb-authoring-merge-ws15-ws8` was fast-forwarded to it before this
  record was committed.
  Not done: nothing is adopted or built. The unit row, the opening
  status, Q-13, D-62, the second follow-on of G-3 and the row of WS-16
  name the draft.
  Next, each at the maintainer's word: the adoption of AL-14a, with or
  without AL-14b; then WS-16. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-14 adopted.** At the maintainer's word ("WS-S: adopt
  AL-14a (static file answers), with or without AL-14b (the root
  document)"), and the answer "Both parts (Recommended)" to the one
  question the step left open. Applied in the main checkout, not
  committed: Core 01 REQ-01-722 in §1, Core 04 AC-703 at the end of
  §9.1A, and the record "Report builder authoring libraries AL-14" in
  Appendix J, placed after another session's pending records. The
  documentation lint wrote the ten Appendix F lines that follow.
  The words are the draft's. The recheck before the question, the
  proofs and the lint's counts are listed under "On adoption" in
  section 7.15.
  One finding of the recheck was not in the question: the
  application's fonts are declared with `font-display: swap`, so a
  check before each use can show text in a fallback face for a moment
  at a load. It is not observed, and K-54 and the follow-on of G-3 now
  name it for WS-16.
  The state around it: `main` was at `47703a6f0`, one commit of another
  session above this tracker's last ("Ask before the tab closes with
  unsaved deck edits"), and the branch `rb-authoring-merge-ws15-ws8`
  was fast-forwarded to it first. Another session was editing Go files
  in the main checkout while the unit was applied; the commands of this
  step wrote the three specification files, and the lint wrote Appendix
  F. A first try of the apply script waited ten minutes and wrote
  nothing, because its guard against a run in the target checkout
  matched the shell that had started it; the guard now reads program
  names and skips its own ancestors.
  Not done: nothing is committed; the server does not meet REQ-01-722,
  and WS-16 is not started. This note is in the worktree, uncommitted.
  Next, each at the maintainer's word: commit the adopted text on
  `main` with this unit's lines only, and this note; then WS-16. Q-4
  stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, adopted AL-14 text committed on `main`.** At the
  maintainer's word ("Commit the adopted AL-14 text on main (this
  unit's lines only) and the tracker's note of it"). One commit on
  `main`, above `47703a6f0`, holds five files: Core 01, Core 04,
  Appendix J and Appendix F, each as the committed text plus this
  unit's lines, and this tracker with the note of the adoption and this
  entry.
  The tree of the commit was built in the worktree: the apply script
  ran over the committed text with the same words, and
  `make lint-markdown` wrote Appendix F there. On that tree the lint
  counts 1644 requirements, 711 criteria and 11673 pairs, with no
  finding. The main checkout counts one requirement and one pair more,
  from another session's pending text.
  Proved by a script before the commit: each of Core 01, Core 04 and
  Appendix J in the commit is the committed text plus exactly the lines
  that the apply added to the main checkout's working file; the lint
  changed the same eighteen lines of Appendix F in both checkouts; and
  against the commit, the main checkout's four working files differ by
  the same lines as they differed from `main` before the unit was
  applied. Those are the other session's lines, and they stay pending.
  The commit is made from the index, so no working file of the four
  changes.
  Not done: nothing is pushed. The server does not meet REQ-01-722, and
  WS-16 is not started.
  Next, at the maintainer's word: WS-16. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-16 built.** At the maintainer's word ("WS-16: build
  the static file answers and the test of AC-703 in the separate
  worktree"). In the worktree, on the new branch
  `rb-authoring-ws16-static-file-answers`, cut at `6fbf2418a`, which is
  the commit of the adopted AL-14 text; uncommitted.
  Changed, eight files: `internal/platform/httpapi/httpapi.go`,
  `webassets/webassets.go` beside it, their three test files, the two
  test family files `platform.httpruntime.json` and
  `harness.command_surface.json`, and the generated render index. The
  design is D-63 and the tests are D-64. No dependency, no contract and
  no web file changes.
  Checks, all from the worktree's root: `make generate`;
  `make source-check CHECK=generated` and `CHECK=schema`;
  `make test-slice AFFECTED=check CHANGES=<the eight paths>`, 1,051 rows
  (1,043 Go, 8 shell) in 244 units, passed twice, the second time on the
  final tree with 24 units run again; `make test-slice
  OWNER=platform.httpruntime`, 16 rows passed on the final tree. The
  244 units hold the Go format, vet, staticcheck, gosec and module
  boundary checks and the catalog check.
  Fifteen one-line faults in the handler and the loader, run with
  `go test` directly over the six registered tests: each fails at least
  one. The first run caught fourteen. The fifteenth, a part read from
  the wrong place, passed because the fixture's text repeated every 16
  bytes; the fixture now differs at every place, and all fifteen fail.
  Scratch runs, none kept in the tree: the comparison of F-79 and F-80
  over the 101 files of the built archive; the timings of F-81; the
  fallback face of F-82; and the kept copy of G-3's result, in which a
  second build differs in the frame document, `fonts.css` and one deck
  font.
  Not run: `make check`, `make ci`, `make release-check`; no browser
  row (F-83). Not done: nothing is committed, pushed or merged, so
  `main`'s product still answers as before.
  Open: the cost on a slow link (K-54), `main`'s move (K-56) and the
  Fallow finding from WS-8 (K-58).
  Next, at the maintainer's word: commit WS-16 on its branch; then merge
  it into `main`. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-16 committed on its branch.** At the maintainer's
  word ("WS-16: commit the static file answers on their branch in the
  worktree"). One commit on `rb-authoring-ws16-static-file-answers`,
  above `6fbf2418a`, holds nine files: the eight of the entry above and
  this tracker. Before the commit the affected rows (1,051) and the
  owner's rows (16) were run again on the tree as it stood: all passed
  with no cache miss, so no source had changed since the runs recorded
  above. `main` moved twice meanwhile, to `76f7a3ceb` (K-56); neither
  commit touches a file of this one.
  Not done: nothing is pushed or merged, so `main`'s product still
  answers as before.
  Next, at the maintainer's word: merge WS-16 into `main`; the
  decisions that K-54 and K-58 name. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-16 merged into `main`.** At the maintainer's word
  ("WS-16: merge its branch into main, regenerating the render index,
  with no run active there"). Merge commit `6a1bcda09`, with parents
  `76f7a3ceb`, `main`'s tip, and `4cd3a1874`, the commit of the entry
  above. It was built in the worktree on the branch
  `rb-authoring-ws16-merge`, and `main` was then fast-forwarded to it.
  It brings nine paths to `main`.
  One file changed on both sides, the generated render index, and it
  was the one conflict. `make generate` on the merged tree wrote it:
  `main`'s two changed input hashes, the branch's two and a new digest.
  Every other file is one side's copy, compared file by file: the
  branch's eight, and the 331 of `main`'s two commits, none of them a
  Go file.
  Checks on the merged tree, before the commit: `make generate`;
  `make source-check CHECK=generated` and `CHECK=schema`;
  `make test-slice AFFECTED=check` over the nine paths, 1,051 rows in
  244 units passed, 28 of the units run fresh; `make test-slice
  OWNER=platform.httpruntime`, 16 rows passed. The commit's tree is the
  tree those runs read.
  Not run: `make check`, `make ci`, `make release-check`, and no
  browser suite (F-83).
  The main checkout held 307 pending entries of other sessions. One of
  them is the render index, with three input hashes of that work (two
  view schemas and a test family file). The landing kept them: the
  index on disk there is the merge's copy with those three hashes and a
  recomputed digest. One pending Go file there names the build loader,
  `internal/app/server/runtime_assembly.go`; it uses `Build` and
  `LoadEmbedded`, which WS-16 leaves as they were.
  The landing script was first run on a throwaway repository built from
  the three real copies of the index: one landing that kept pending
  work, and two refusals that wrote nothing. On `main` it held the
  harness's workspace lock for the moment of the fast-forward and
  landed at the first try. Read back afterwards: the tree of `main`'s
  tip is the tested tree; the status listing there is the same before
  and after (307 entries); the patch id of the other pending changes is
  the same; the 291 other modified files are byte for byte as they
  were; each landed file is the commit's. No Make ran in the main
  checkout.
  Two busy sessions were sent a notice of the move. Earlier in the
  same turn the other-surfaces thread asked whether its step G-72,
  which moves the Mermaid text field's frame onto the control layer in
  `diagramTextView.ts` and `blockDrawerStyles.ts`, collides with this
  plan. The answer sent: no pending or planned work in either file's
  frame rules; one golden shows the frame
  (`report-builder-diagram-drawer-linux.png`). That was an answer on
  facts, not the maintainer's approval of the step.
  Closed by the merge: K-49 and K-56. Open: K-54, K-55, K-57, K-58.
  Not done: nothing is pushed.
  This record is a commit of its own above the merge, at the
  maintainer's word ("Commit the tracker's record of the WS-16 merge
  and fast-forward main to it"): this one file, Markdown only.
  Next, at the maintainer's word: the decisions that K-54 and K-58
  name. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-54 answered; an offer of HTTP/2 examined.** At the
  maintainer's word ("K-54: decide whether to lower the slow-link cost
  (never-changing hashed files, font preloads)"). Before the question
  the cost was measured in the product's own transport, which F-81
  lacked (F-84, F-85). The maintainer's answers: "Examine HTTP/2" for
  the opening time and "Leave the fonts" (D-65, D-66). The examination
  followed in the same turn (F-86): reading of the server's listener,
  its TLS policy and the pinned Go's HTTP/2 server, and three scratch
  runs. The first is a test of the product's `Serve` with and without
  the offer. The second is the timing of F-85. The third opens the
  product's WebSocket accept from a page served over HTTP/2.
  Everything ran through `go test -overlay` and the pinned headless
  shell from files outside the tree; the scratch servers are stopped
  and no file of the tree changed but this tracker.
  Recorded: F-84 to F-88, D-65, D-66, K-54's row, K-59, the unit row
  AL-15, the workstream row WS-17 and two entries in section 11. K-60
  records what the other-surfaces thread told this one the same day
  about its part C.
  Not done: AL-15 is not drafted and nothing is built; `main`'s server
  answers as after WS-16. This record is a commit of its own, and
  `main` is fast-forwarded to it at the maintainer's word of the same
  day.
  Next, at the maintainer's word: draft AL-15; the decision that K-58
  names. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-15 drafted.** At the maintainer's word ("WS-S:
  draft AL-15, the HTTP/2 offer and the limit for a stalled
  connection, in the tracker"). Section 7.16 holds the draft: AL-15a,
  a new Core 04 requirement and its criterion, and AL-15b, the limits
  of HTTP/1.1, offered only with it. Before the words were written,
  the adopted documents were swept for the HTTP version and for any
  limit on a connection, the pinned Go's timers were read, and two
  scratch runs against the product's `Serve` showed what one idle
  limit closes (F-89, D-67). The runs went through `go test -overlay`
  from files outside the tree; no file of the tree changed but this
  tracker.
  Also recorded: F-90 and K-61. The other-surfaces thread reported
  that Recovery's browser row fails on `main` in a fixture that WS-8
  left in the old text form; the fixture was read here and is as
  reported. It is not repaired.
  Not done: nothing is adopted and nothing is built. This record is
  committed with the next entry's, and `main` is fast-forwarded to that
  commit, at the maintainer's word of the same day.
  Next, at the maintainer's word: the repair of F-90 (the next entry);
  adopt AL-15a, with or without AL-15b; the decision that K-58 names.
  Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, F-90 repaired on its branch (K-61).** At the
  maintainer's word ("K-61: repair the Recovery browser fixture's deck
  text (WS-8's miss) on its own branch, proved by its row"). Branch
  `rb-authoring-k61-recovery-fixture`, cut at `075f6b9e3` in the
  worktree. One file changed,
  `internal/testutil/recoverybrowsertest/deck_seed.go`: the deck is
  written with the module's document types (D-68).
  Runs, all in the worktree, with no other run on the host:
  - Before the change,
    `make test-slice OWNER=module.recovery ROWS=module.recovery.browser.a_harness_owned_browser_fixture_captures_a_retai_d8973973b0`
    failed (run `k61-baseline-20261228-142736`): the fixture's deck was
    answered `400` at `text.markdown`, as F-90 says.
  - After it, the same command passed (run
    `k61-row-20261228-142854`; 13 units).
  - `make test-slice AFFECTED=check CHANGES=<the one path>`: 28 rows in
    44 units, all passed (run `k61-affected-20261228-142854`), the Go
    format, vet, staticcheck, gosec and backend module boundary
    operations among them.
  - The package's own rows, which sit outside the check set,
    `harness.browser.unit.recovery_fixture_server_lifecycle` and
    `harness.browser.integration.recovery_drop_observation`: both
    passed (run `k61-package-20261228-143131`).
  - `harness.browser.boundary_support.report_builder_fixture_admission`,
    the one other row of another owner outside the check set that
    names the module: passed (run `k61-admission-20261228-143207`).
  Not run: the functional browser suite, `make check` and `make ci`.
  Of the 29 rows that `make test-affected TARGET=ci` lists for the path
  beyond the check set, three ran (this row and the package's two) and
  26 did not: the two `ir_` rows of `restore.spec.ts`, which do not
  seed the deck (F-90), and 24 harness rows of scripts and of other
  packages. Only `restore.spec.ts` starts the fixture program
  (`tools/recoverybrowserrestore`), so none of the 24 runs the changed
  code. The admission row above is not among the 29; it was taken from
  the catalog's collaborator lists.
  Also recorded: why WS-8's runs did not hold the row (F-90), D-68, the
  rule added to section 9 and K-61's row.
  Committed the same day at the maintainer's word ("K-61: commit the
  fixture repair on its branch in the worktree") as `af5eb6585`, the
  one fixture file. Before the commit the row and the 28 check rows
  were run again on the tree as it stood: all passed, the 28 from the
  cache.
  Merged the same day at the maintainer's word ("K-61: merge its
  branch into main, with no run active there"). `main` was still at
  `075f6b9e3`, so the merge is a fast-forward to `af5eb6585`: no merge
  commit, nothing replayed and nothing rerun. The landing held the
  harness's workspace lock, so no Make run was active in the main
  checkout, and it went through on the first try. Proofs: the tree of
  `main`'s HEAD is the tested commit's; the status listing of the main
  checkout is the same before and after (318 entries of other
  sessions); the patch id of their pending changes is the same; their
  302 modified files are unchanged on disk; the landed file equals the
  commit's. The commit's one path was not pending there.
  No Make ran in the main checkout, so the row was not run there; it
  was run in the worktree on the commit's tree.
  This record and the record of AL-15's draft are one commit, apart
  from `af5eb6585`, and `main` is fast-forwarded to it at the
  maintainer's word of the same day ("Commit the tracker's AL-15 draft
  and K-61 record, and fast-forward main to it").
  Next, at the maintainer's word: adopt AL-15a, with or without
  AL-15b; the decision that K-58 names. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-15 adopted in both parts, corrected.** At the
  maintainer's word ("WS-S: adopt AL-15a (HTTP/2 offer), with or
  without AL-15b (HTTP/1.1 limits)") and the answer "Both parts,
  corrected (Recommended)" (D-69).
  The recheck. The saved rules for applying a unit were read whole.
  `main` moved twice during the step, to `c6d2a6e34` (Network Flow
  graph drawing) and to `9ef245566` (the cross-owner residual gaps and
  their twelve units). The worktree was fast-forwarded each time, and
  after the second the draft's script passed again: 53 checks, each
  anchor once in Core 04, the numbers 177 and 704 free. Neither commit
  changes a line on listeners, protocols or idle connections in the
  specification, or the listener's code. Read: every passage on
  listeners in Core 00, 01, 03 and 04 and in the Extensions, Network
  Flow, Reference Pack and Testing Harness NLSpecs (34 in Core 04, 24
  in the harness text); REQ-04-163 through its table and its
  paragraphs on sign-in and S3; REQ-04-146a and AC-604 whole; Core
  01's collaboration contract from REQ-01-253 to REQ-01-276. A search
  of the 37 adopted files of the draft's sweep found no sentence that
  rests on a feature HTTP/2 lacks. The recheck found F-91 and F-92,
  and one scratch run of five cases settled F-92's second point.
  Applied by a script that reads the unit's words from section 7.16
  and the numbers from the file. Trial in the worktree against the
  committed text: Core 04 written alone, the lint run, its counts and
  the Appendix F lines read, both files reverted. In the main
  checkout: a baseline lint that changed no file (1645 requirements,
  711 criteria, 11710 pairs, no finding); the text staged over the
  working copies and written with no Make or harness program running
  there; the lint again, exit 0, with 1646, 712 and 11711 and no
  finding. Core 04 gains 44 lines: REQ-04-177 in §12.3.5 after the
  paragraph on the certificate and key files, and AC-704 at the end
  of §9.1A. Appendix J gains 117: the record at the end of §J.1 and
  one ledger row, after two other sessions' pending records. The lint
  wrote Appendix F: two new rows and eight rewritten (the rows of
  REQ-04-177 and AC-704, AC-231's row and the seven claim rows).
  Proved after the lint: Core 04 and Appendix J equal the staged
  results, Appendix F equals the trial's, and of the Markdown files
  under `docs` in the main checkout only these three changed.
  State. Uncommitted in the main checkout: Core 04, Appendix F and
  this unit's lines of Appendix J, beside other sessions' pending
  edits to Design, the Extensions and Network Flow NLSpecs, Core 00
  and Appendix J. This tracker's changes are uncommitted in the
  worktree, on the branch `rb-authoring-k61-recovery-fixture` at
  `9ef245566`. Until both are committed, Appendix J's record names a
  section 7.16 that `main`'s tracker holds without the adopted form.
  Not done: nothing is built, so the product does not meet
  REQ-04-177 (WS-17, not started); AC-704's case of a WebSocket kept
  open by its heartbeat for longer than the limit is not run; the
  three RFCs the requirement cites by number were not read again;
  nothing is committed or pushed.
  Next, at the maintainer's word: commit the adopted text on `main`,
  this unit's lines only, with this tracker's note; WS-17; the
  decision that K-58 names. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, adopted AL-15 text committed on `main`.** At the
  maintainer's word ("Commit the adopted AL-15 text on main (this
  unit's lines only) and the tracker's note of it"). One commit on
  `main`, above `9ef245566`, holds four files: Core 04, Appendix J and
  Appendix F, each as the committed text plus this unit's lines, and
  this tracker with the note of the adoption and this entry.
  The tree of the commit was built in the worktree: the apply script
  ran over the committed text with the same words, and
  `make lint-markdown` wrote Appendix F there. On that tree the lint
  counts 1646 requirements, 712 criteria and 11711 pairs, with no
  finding, as it does in the main checkout: the other sessions'
  pending text there adds no requirement.
  Proved by a script before the commit: Core 04 and Appendix J in the
  commit are the committed text plus exactly the lines that the apply
  added to the main checkout's working files; the lint changed the
  same eighteen lines of Appendix F in both checkouts; Core 04 and
  Appendix F in the commit equal the main checkout's working files,
  which hold no other pending line; and against the commit, the main
  checkout's Appendix J differs by the same 355 added and 2 removed
  lines as it differed from `main` before the unit was applied. Those
  are two other sessions' records, the Network Flow session's GD units
  and the other-surfaces session's OS-33 to OS-36, and they stay
  pending. The commit is made from the index, so no working file of
  the three changes.
  Not done: nothing is pushed. The listener does not meet REQ-04-177,
  and WS-17 is not started.
  Next, at the maintainer's word: WS-17; the decision that K-58 names.
  Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-17 built.** At the maintainer's word ("WS-17: build
  the HTTP/2 offer, the idle limit and the test of AC-704 in the
  separate worktree"). In the worktree, on the new branch
  `rb-authoring-ws17-http2-offer`, cut at `8f0d08aa6`, which is the
  commit of the adopted AL-15 text; uncommitted.
  Changed, five files: `internal/platform/httpruntime/runtime.go`;
  the new `protocols_test.go` beside it, two tests of sixteen cases;
  the test family file `platform.httpruntime.json`, one row added; the
  threat model, one entry (D-71); and the generated render index. The
  design is D-70. No dependency, no route, no web file and no
  deployment key changes.
  Checks, all from the worktree's root: `make generate`;
  `make source-check CHECK=generated` and `CHECK=schema`, the second
  again after the threat model changed;
  `make test-slice OWNER=platform.httpruntime`, 17 rows passed;
  `make test-slice AFFECTED=check CHANGES=<the five paths>`, 850 rows
  in 174 units passed on the final tree. Before the threat model
  entry the four paths selected 832 rows, which passed in 29 minutes
  beside two other sessions' runs.
  Outside the check set the five paths reach 687 rows. The 54 Go rows
  among them ran by owner, over sixteen owners, and passed: they hold
  the four rows that start the server process and the rows that open
  the collaboration socket. Of the 614 browser rows, the 14 of
  `module.collaboration` and `app.server` ran and passed, chosen
  because they hold a WebSocket open through the listener, one of
  them for about 100 seconds; the other 600 reach the listener the
  same way, through the preview server's HTTP/1.1 proxy (F-94), and
  were not run. The 19 operation rows are selected whatever the
  change, none by a path of this step, and were not run.
  Mutations and scratch runs are F-93 and F-94; none is kept in the
  tree.
  Not run: `make check`, `make ci`, `make release-check` (K-63), and
  the race detector over the new tests.
  `main` moved during the step, from `8f0d08aa6` to `d8ecb0f3f`, the
  other-surfaces session's web change: no Go file, no contract and no
  specification file. Of this step's five files it changes only the
  generated render index, which the merge regenerates.
  Not done: nothing is committed, pushed or merged, so `main`'s
  listener still offers HTTP/1.1 alone and keeps an answered
  connection without limit.
  Open: Q-14 with K-62; K-63; K-64.
  Next, at the maintainer's word: commit WS-17 on its branch; Q-14;
  the merge into `main`. K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-17 committed on its branch.** At the maintainer's
  word ("WS-17: commit the HTTP/2 offer on its branch in the
  worktree"). One commit on `rb-authoring-ws17-http2-offer`, above
  `8f0d08aa6`, holds six files: the five of the entry above and this
  tracker. Before the commit the affected rows (850) and the owner's
  rows (17) were run again on the tree as it stood: all passed with no
  cache miss, so no source had changed since the runs recorded above.
  `main` stands at `d8ecb0f3f`, one commit above the branch's base.
  That commit and this one both change the generated render index and
  no other file, so the merge regenerates it.
  Not done: nothing is pushed or merged, so `main`'s listener still
  offers HTTP/1.1 alone and keeps an answered connection without
  limit.
  Open: Q-14 with K-62; K-63; K-64.
  Next, at the maintainer's word: Q-14; the merge of WS-17 into
  `main`. K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, Q-14 answered.** At the maintainer's word ("Q-14:
  decide what the WebSocket route answers to a request over HTTP/2").
  The answer: a plain `400` from the transport, the recommended form
  of four. Before asking, the adopted text was read again and the
  candidates were run in scratch against WS-17's built listener
  (F-97): today's answer is the only one of four that `curl` refuses.
  The reading corrected F-95 and the question's first form, which
  had said a unit must come first; REQ-01-708 already gives the case
  to the transport. Recorded: F-97, D-72, the answer under Q-14, the
  row of WS-18, K-62's status.
  Nothing is built, and no source file changed: the scratch handler
  ran through `go test -overlay` and has ended. This record is
  uncommitted in the worktree, on WS-17's branch.
  Not examined: the lifecycle result the collaboration route records
  for a failed accept (F-97).
  Next, at the maintainer's word: WS-18; the merge of WS-17 into
  `main`. K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-18 built.** At the maintainer's word ("WS-18:
  build the WebSocket transport's plain 400 over HTTP/2 on WS-17's
  branch in the worktree"). Uncommitted in the worktree on
  `rb-authoring-ws17-http2-offer`, above `7e0f6cb07`.
  Changed, three files beside this tracker:
  `internal/platform/ws/ws.go` (the check and its error),
  `internal/platform/ws/ws_test.go` (one case in the registered test)
  and `contracts/security/threat-model.v1.json` (one line citation).
  No row, no generated file, no contract shape, no specification file.
  Checks, from the worktree's root:
  - `make test-slice OWNER=platform.ws`: the wrapper's row passed. It
    failed with the check removed from the tree's file and passed
    again on the file put back (F-98).
  - `make test-slice AFFECTED=check` over the two Go files: 830 rows
    in 166 units passed, 139 of them run fresh, in 540 s. Again with
    the threat model as a third path: 850 rows in 174 units passed.
  - `make source-check CHECK=schema` after the threat model's edit:
    pass.
  - Outside the check set, of the 688 rows `make test-affected
    TARGET=ci` names for the three paths: the 49 Go rows passed, run
    by owner over 16 owners, the five that start a server process
    among them; and four browser rows of the collaboration owner
    passed, each of which holds a WebSocket open through the built
    server. Ten of the Go rows were first given to the wrong owner
    and refused by the harness as a usage error; that was the run
    script's grouping, by a unit's owner and not the row's, and they
    passed under their own owners.
  - Direct, as iteration: `gofmt`, `go vet`, the registered test three
    times, and eight planted faults (F-98).
  - Scratch, not in the tree: the answer through WS-17's built
    listener with `curl` (F-98). The scratch server has ended.
  Not run: `make check`, `make ci`, `make release-check`; the other
  616 browser rows, which reach the wrapper through the same HTTP/1.1
  proxy; the 19 operations that every run holds.
  `main` moved twice meanwhile, to `394d40aa2` (Network Flow graph
  drawing WS-4) and `d90c4b65c` (the other-surfaces tracker). Neither
  touches a file of this step. The branch's one commit and `main`
  both change the generated render index, which the merge
  regenerates.
  Open: K-65, the row's placement; K-63; K-64.
  Next, at the maintainer's word: commit WS-18 with the record of
  Q-14 on the branch; the merge into `main`. K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-18 committed on WS-17's branch.** At the
  maintainer's word ("Commit WS-18 and the tracker's Q-14 record on
  WS-17's branch in the worktree"). One commit on
  `rb-authoring-ws17-http2-offer`, above `7e0f6cb07`, holds four
  files: the three of the entry above and this tracker, with the
  record of Q-14. Before the commit the affected rows (850), the
  wrapper's row and the schema source check were run again on the
  tree as it stood: all passed with no cache miss, so no source had
  changed since the runs recorded above.
  The branch now holds two commits above `8f0d08aa6`. `main` stands
  at `d90c4b65c`, three commits above that base; of the branch's
  files they change the generated render index alone, which the
  merge regenerates.
  Not done: nothing is pushed or merged, so `main`'s listener still
  offers HTTP/1.1 alone.
  Open: K-65, the row's placement; K-63; K-64.
  Next, at the maintainer's word: the merge of the branch into
  `main`. K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-17 and WS-18 merged into `main`.** At the
  maintainer's word ("Merge WS-17's branch into main, regenerating the
  render index, with no run active there"). Merge commit `c8e96db84`,
  with parents `d90c4b65c`, `main`'s tip, and `85050982b`, the commit
  of the entry above. It was built in the worktree on the branch
  `rb-authoring-ws17-merge`, and `main` was then fast-forwarded to it.
  It brings eight paths to `main`.
  One file changed on both sides, the generated render index, and it
  was the one conflict. `make generate` on the merged tree wrote it:
  `main`'s copy with one input hash changed, that of the listener
  owner's test family file, and a new digest. Every other file is one
  side's copy: the branch's seven, and the 362 of `main`'s three
  commits, none of them a Go file or a contract. Neither side changes
  a lockfile or a pin.
  Checks on the merged tree, before the commit:
  - `make generate`; `make source-check CHECK=generated` and
    `CHECK=schema`.
  - `make test-slice AFFECTED=check` over the eight paths: 850 rows in
    174 units passed, 27 of the units run fresh.
  - `make test-slice OWNER=platform.httpruntime`, 17 rows passed, and
    `OWNER=platform.ws`, its row passed.
  - Outside the check set, of the 689 rows `make test-affected
    TARGET=ci` names: the 55 Go rows passed, run by owner over 17
    owners; and the 14 browser rows that WS-17 had picked, 13 of the
    collaboration owner and one of the server's, passed on `main`'s
    web client.
  The commit's tree is the tree those runs read, taken with `git
  write-tree` before them and compared after the commit. `main` did
  not move during the checks.
  Not run: `make check`, `make ci`, `make release-check`; the other
  601 browser rows; the 19 operations that every run holds.
  The main checkout held 17 pending entries of other sessions. One of
  them is the render index, with one input hash of that work, a test
  family file of the Workbook owner. The landing kept it: the index on
  disk there is the merge's copy with that hash and a recomputed
  digest, and the hash equals the pending file's own. The join was
  first run on scratch copies of the three versions.
  The landing script held the harness's workspace lock for the moment
  of the fast-forward and landed at the first try. Read back
  afterwards: the tree of `main`'s tip is the tested tree; the status
  listing there is the same before and after (17 entries); the patch
  id of the other pending changes is the same; the 15 other modified
  files are byte for byte as they were; each landed file is the
  commit's. No Make ran in the main checkout.
  Three sessions were sent a notice of the move, as information
  only.
  Closed by the merge: K-54 for the opening time, K-59, K-62. Part C
  of the other-surfaces thread reached `main` meanwhile (K-60).
  Open: K-63, no release check has run on a tree with the HTTP/2
  offer; K-64; K-65; K-55, K-57, K-58.
  Not done: nothing is pushed.
  `main` moved once after the landing, to `06ecfb6c6`, through the
  Network Flow drawing thread's measurement rows: seven paths, tests
  and their catalog, none of this plan's. That thread's notice says
  its rows and the affected part of check passed on `c8e96db84`; not
  rerun here.
  This record is a commit of its own above `06ecfb6c6`, at the
  maintainer's word ("Commit the tracker's record of the merge on
  main's tip and fast-forward main to it"): this one file, Markdown
  only.
  Next, at the maintainer's word: the decisions that K-63 and K-65
  name; K-58. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-63 answered and run; the smokes fail on an older
  defect.** At the maintainer's word ("K-63: decide whether to run
  make release-check on a tree with the HTTP/2 offer"). Read first:
  every client that the release smokes point at the packaged
  listener, the host's load, and that the three smokes are rows of
  their own. The maintainer chose the three smoke rows alone, once,
  on `main`'s tip `3b75c0d26` (D-74).
  The run, `rb-k63-release-smokes-20261228a`, in the worktree on a
  quiet host: `make test-slice OWNER=harness.release` with the three
  rows by name. It failed after 184 s. The application image and the
  package were built; each smoke stopped in the package tool's
  prepare step, before any server started (F-99).
  The cause is a second file that WS-8 left behind, after K-61's:
  `tools/release-evidence/package-platform.mjs` copies the contract
  deck `full-map.v2.json`, which WS-8 renamed. `main` holds the defect
  since the merge `5efa0f2a4`, so `make release-check` fails there
  for every session (K-66). The 41 paths that WS-8 deleted or renamed
  were searched over every tracked file: no other is left.
  K-63 stays open: no request reached the HTTP/2 listener.
  Not done: no source file was changed; the run was not repeated;
  `make release-check`, `make check` and `make ci` were not run.
  The run cleaned up after itself. Three sessions were sent a notice
  of the defect, as information only.
  New here: F-99, D-74, K-66, and one rule in section 9.
  Committed with the two records below.
  Next, at the maintainer's word: K-66, the repair, whose proof also
  answers K-63; then this record's commit. K-65, K-58 and Q-4 stay
  open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-66 repaired on its branch; the smokes pass, which
  answers K-63 by a run.** At the maintainer's word ("K-66: repair the
  package tool's deck fixture path on its own branch, proved by the
  three smoke rows (also answers K-63)"). Branch
  `rb-authoring-k66-package-tool-deck` at `main`'s tip `3b75c0d26`, in
  the worktree; three lines in two files (D-75).
  Read first: the tooling instructions, the tool, the render probe,
  the tool's own test and how the smoke operations are defined. No
  adopted sentence and no contract names the probe's deck.
  Runs, all on the repaired tree and all passed (F-100):
  `make lint CHECK=scripts`; `make test-slice AFFECTED=check` over
  the two files, 29 rows in 48 units; the release owner's three rows
  outside the check set, by name; and the three smoke rows, 485 s on a
  quiet host. The two changed files were the same before and after
  the runs.
  K-63: the smokes pass with the packaged image behind the HTTP/2
  listener. The run records no protocol for a request (F-100).
  Committed the same day, at the maintainer's word ("K-66: commit the
  repair (two files) on its branch in the worktree"): commit
  `a5c1cbc95`, the two files alone, above `3b75c0d26`. The two files
  were byte for byte those the runs read, so nothing was run again.
  Not done: no merge; `main` still holds the defect, so the smokes
  and `make release-check` still fail there. Nothing is pushed. Not
  run: `make release-check` as a whole, `make check`, `make ci`.
  New here: F-100, D-75, K-67.
  Committed with the record above and the one below.
  Next, at the maintainer's word: merge the branch into `main`;
  commit the tracker's records. K-67, K-65, K-58 and Q-4 stay open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-66's repair merged into `main`.** At the
  maintainer's word ("K-66: merge its branch into main, with no run
  active there"). `main` was fast-forwarded from `3b75c0d26` to
  `a5c1cbc95`, the repair's one commit: two paths, three lines. `main`
  had not moved since the branch was cut, so there was nothing to
  join and no generated file to write.
  The main checkout held 40 pending entries of other sessions,
  specification files and Go files of another module among them;
  neither of the commit's paths was one. No harness run was active on
  the host. The landing script held the harness's workspace lock for
  the moment of the fast-forward and landed at the first try. Read
  back afterwards: the tree of `main`'s tip is the commit's; the
  status listing there is the same before and after (40 entries); the
  patch id of the pending changes is the same; the 37 modified files
  are byte for byte as they were; both landed files are the commit's.
  No Make ran in the main checkout.
  Nothing was run again: the commit's tree is the tree F-100's runs
  read, but for this tracker, which no test reads.
  Three sessions were sent a notice of the move, as information
  only; they had been told of the defect.
  Closed by the merge: K-66, and K-63 for the smokes. Open: K-67;
  K-64; K-65; K-55, K-57, K-58.
  Not done: nothing is pushed. Not run on `main`'s tip:
  `make release-check` as a whole, `make check`, `make ci`.
  This record and the two above are one commit above `a5c1cbc95`, at
  the maintainer's word ("Commit the tracker's K-63 and K-66 records
  and fast-forward main to it"): this one file, Markdown only.
  Next, at the maintainer's word: the decisions that K-67 and K-65
  name; K-58. Q-4 stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-67 answered: the tool's own test is to perform the
  copy.** At the maintainer's word ("K-67: decide whether a run before
  release should exercise the package tool's prepare step").
  Read first: the tooling instructions, the tool and its test, the
  work graph's entries for the readiness operation and a smoke, the
  planner's handling of reads directives, and the harness
  specification's clauses on reads directives and on what
  `release-check` selects.
  Probed in the worktree by planning and two runs, each on a tree with
  one probe line that was restored (F-101). The first form of K-67,
  an operation that holds the fixtures as inputs, is not needed: the
  readiness unit is never cached, so it has no inputs to hold.
  Three choices were put: the test in the row every `make ci` runs;
  sizing a row in `make check` first; leaving it. The maintainer
  chose the first (D-76).
  Nothing is built: WS-19 is new and not started.
  New here: F-101, D-76, WS-19.
  This record is one commit above `2f2b6a4ac`, at the maintainer's
  word ("Yes continue the plan", to the steps that named it): this one
  file, Markdown only.
  Next: WS-19; then, at the maintainer's word, K-65 and K-58. Q-4
  stays open.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-19 built: the package tool's test performs the
  fixture copy.** At the maintainer's word ("Yes continue the plan",
  to the steps that named WS-19, this tracker's K-67 record, K-65,
  K-58 and Q-4).
  First the K-67 record, commit `b9cc20ddd`, was fast-forwarded onto
  `main` from `2f2b6a4ac`: this one file, Markdown only. It waited on
  another session's run in the main checkout and landed at the
  seventh try. The 45 pending entries there are as they were: the
  same status listing, the same patch id, the 42 modified files byte
  for byte. No Make ran there. Three sessions were sent a notice, as
  information only.
  Then WS-19, on the branch `rb-authoring-ws19-package-staging-test`
  cut at `b9cc20ddd`: three files (F-102). One part of D-76 was not
  built. The render probe takes no argument by design,
  so the staged files have fixed names in place of paths passed as
  arguments (D-77).
  Proved in the worktree, through Make: the scripts lint; the release
  owner's three `ci` rows; three planted defects, each of which fails
  the readiness row in the new case; the 29 check rows the three
  files reach; the three smoke rows once, which pass in 519 s.
  Not done in that step: WS-19's commit and its merge. The record of
  the merge below has both.
  Not run: `make check`, `make ci` and `make release-check` as wholes.
  New here: F-102, D-77, K-68.
  Checked with `make lint-markdown`.
- **2026-12-28, K-65 and Q-4 answered.** At the maintainer's word
  (the same message). Both were asked while WS-19's checks ran.
  K-65. Read first: the row, the placements in the family files, and
  three requirements of the harness specification (F-103). Two
  choices were put: move the row into `make check`; leave it in `ci`.
  The maintainer chose the first (D-78). The question said that the
  specification's list of suites that must stay out of `make check`
  does not name the row, and promised a reading clause by clause
  before the build. That reading found one sentence of
  TH-HARNESS-REQ-066 that the question did not quote and that can be
  read to ask for a unit first. The maintainer is told of it with
  this record.
  Q-4. Read first: the stored text tree in the module's API contract,
  and the entries of G-9, G-10 and G-13. Three orders were put. The
  maintainer chose the plan's: colored code, then visual text
  editing, then tables (D-79).
  Nothing is built for either. New here: F-103, D-78, D-79, WS-20.
  No question of section 6 is open.
  Checked with `make lint-markdown`.
- **2026-12-28, K-58: the unused export is removed.** At the
  maintainer's word (the same message, whose steps named K-58 on its
  own branch).
  One word in `apps/web/src/reportBuilder/model/deckEdits.ts`, in the
  worktree beside WS-19's three files (F-104). It had no branch of
  its own in that step: a branch is cut at a commit, and WS-19's
  commit was not among the steps. Committed above WS-19, its tree is
  the tree the checks read.
  Proved in the worktree, through Make: the types lint; the dead-code
  analysis, which reported the export before; the 150 check rows the
  file reaches, of which 149 pass.
  The one failure was looked into before anything ran again. It is a
  case of `OpenDeck.test.tsx` that waits one timer tick for a digest;
  the row passes alone on the same tree (F-104, K-69). The case was
  not changed.
  Not run: the `ci`-only units the file reaches; `make check`,
  `make ci` and `make release-check` as wholes.
  New here: F-104, K-69.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-19 and K-58 committed and merged into `main`.** At
  the maintainer's word ("Yes continue the plan", to the steps that
  named the two commits, their merge, this tracker's records, WS-20
  and the draft of AL-6).
  Before the commits, each build's files were compared with what its
  runs read: the same, by the digest of the difference that each
  check script kept. `make source-check CHECK=generated` passed on
  that tree: no generated file follows the four.
  WS-19 is commit `c309dd686` on
  `rb-authoring-ws19-package-staging-test`, three files. K-58 is
  commit `cfe4d69c0` on `rb-authoring-k58-text-limit-export`, cut at
  WS-19's commit, one file.
  `main` was fast-forwarded from `b9cc20ddd` to `cfe4d69c0`. It had
  not moved since the branch was cut, so there was nothing to join.
  The main checkout held 45 pending entries of other sessions; none
  of the four paths was one. The landing script held the harness's
  workspace lock for the moment of the fast-forward and landed at the
  first try. Read back afterwards: the tree of `main`'s tip is the
  commit's; the status listing there is the same before and after;
  the patch id of the pending changes is the same; the 42 modified
  files are byte for byte as they were; the four landed files are the
  commit's. No Make ran in the main checkout.
  Nothing was run again: the tree of `cfe4d69c0` is the tree F-104's
  runs read, but for this tracker, which no test reads.
  Three sessions were sent a notice of the move, as information only,
  with the test case of K-69.
  Closed by the merge: K-58, and K-67 for the copy. Open: K-65 until
  WS-20; K-68; K-69; K-64; K-55, K-57.
  Not done: nothing is pushed. Not run on `main`'s tip: `make check`,
  `make ci`, `make release-check` as wholes.
  This record and the three above are one commit above `cfe4d69c0`,
  at the maintainer's word (the same message): this one file,
  Markdown only.
  Next, in the order the maintainer agreed: WS-20; the draft of AL-6.
  Checked with `make lint-markdown`.
- **2026-12-28, WS-20 built.** At the maintainer's word ("Yes continue
  the plan", to the steps that named WS-20 and the draft of AL-6). In
  the worktree, on branch `rb-authoring-ws20-ws-row-in-check` cut at
  `main`'s tip `3d0de61d1`: the WebSocket wrapper's row is placed
  `fast`, and `make generate` rewrote two lines of the render index.
  Two files, not committed.
  Read first: `tools/AGENTS.md`, and TH-HARNESS-REQ-800, REQ-054 and
  REQ-066 as F-103 records them.
  Runs and results are in F-105: the three source checks, the owner's
  slice from the cache and once with the cache off, and the `ci`
  selection for the two files, 56 rows in 86 units. All pass.
  Not run: `make check` and `make ci` as wholes.
  Open: K-65 until the two files are on `main`. The commit and the
  merge are steps of their own.
  New here: F-105.
  Checked with `make lint-markdown`.
- **2026-12-28, AL-6 drafted.** At the maintainer's word ("Yes continue
  the plan", to the steps that named WS-20 and this draft). Section
  7.17 holds the unit in three parts: AL-6a, Report Composition; AL-6b,
  one sentence of Design §13.2; AL-6c, one sentence that is offered
  only under one answer to Q-15. Nothing is adopted, and no
  specification file changed.
  Read first: the whole of the saved drafting rules; the last units of
  section 7 for their form; and the adopted text the checks of
  section 7.17 list.
  Found on the way, each before a word was offered: the telemetry
  check keeps one language's usual name out of every browser file, so
  the draft stores `spl` (F-106); the installed tokenizer takes 23.6 s
  on one hostile line of shell, so the draft bounds the work of
  coloring and Q-15 asks which tokenizer WS-9 uses (F-107, K-70);
  Design measures slide text against the paper, where a code block has
  its own background (F-108, part AL-6b).
  Scratch only: two timing scripts and one script for the library's
  line bound, run with the pinned Node on the lockfile's install. No
  dependency was added and no project file changed.
  Not done: AL-6 is not adopted or applied; Shiki is not authorized;
  no reader of the slide kit's own is written or sized; the list of
  every diagram text against its fill does not exist (AL-6b).
  New here: F-106 to F-108, D-80, Q-15, K-70, section 7.17.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-20 committed.** At the maintainer's word ("Do step 1,
  then stop: Commit WS-20 (two files) on its branch in the worktree").
  `a09138b64` on branch `rb-authoring-ws20-ws-row-in-check`, above
  `main`'s tip `3d0de61d1`: the row's family file and the render
  index, and nothing else. Before the commit the digest of the two
  files' difference was the one the checks of F-105 recorded, and no
  run was active in the worktree.
  Not done: the merge into `main`, and the commit of this tracker's
  records of WS-20 and of the AL-6 draft; each is a step of its own.
  Open: K-65 until the commit is on `main`.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-20 on `main`.** At the maintainer's word ("Do step 1,
  then stop: Merge WS-20 into main, with no run active there"). `main`
  had not moved since the checks of F-105, so nothing was replayed and
  nothing was run again: a fast-forward from `3d0de61d1` to
  `a09138b64`, under an exclusive hold of the workspace lock, on the
  first try.
  One file of the commit was pending in the main checkout: the
  generated render index, with one input hash of another session, for
  its change to `tools/test_families/module.workbook.json`. That line
  is kept. The file on disk there is the commit's copy with that hash
  carried over and the digest recomputed by the generator's formula,
  as in the merges of WS-16 and WS-17; a dry pass built the same file
  before anything was written. No Make ran in the main checkout.
  Proofs, each taken by the landing script: the tree of `main`'s tip
  is the commit's; the status listing there is the same before and
  after, 61 entries; the patch id of the other pending changes is
  equal before and after; the 56 other modified files have the same
  SHA-256; the family file there equals the commit's; the index's
  pending difference is the other session's hash line and the digest,
  four lines, and that hash is the SHA-256 of its pending file.
  The three other sessions were sent a notice, for information only.
  Closed: K-65. Nothing is pushed. Not run on `main`'s tip: `make
  check` and `make ci` as wholes.
  This record, the three above it and the draft of AL-6 (section 7.17)
  are one commit above `a09138b64`, at the maintainer's word ("Do step
  1, then stop: Commit the tracker's WS-20 record and AL-6 draft, and
  fast-forward main to it"): this one file, Markdown only.
  Next, in the order the maintainer agreed: Q-15, which tokenizer
  colors a code block; then the adoption of AL-6.
  Checked with `make lint-markdown`.
- **2026-12-29, Q-15 answered.** At the maintainer's word ("Do step 1,
  then stop: Q-15: decide which tokenizer colors a code block (Shiki
  or the slide kit's own readers)"). The question's entry said that
  the kit's own readers were neither written nor sized, so that came
  first, in scratch space: a prototype for the seven languages, timed
  on the hostile lines of F-107 and on ordinary text beside the
  library, compared with it kind for kind, and drawn beside it in one
  picture that the maintainer was shown (F-109).
  Asked with three options. Answered: "Own readers (Recommended)".
  What follows is D-81: Shiki is not added, AL-6c is not offered, K-33
  closes, and WS-9 waits on the adoption of AL-6a alone.
  Nothing in the project changed but this tracker. No dependency was
  added.
  Not done: AL-6 is not adopted; no reader is written in the slide
  kit; the prototype had no tests and does not outlive the session.
  New here: F-109, D-81.
  This record is one commit above `ff8219245`, at the maintainer's
  word ("Yes continue the plan", to the steps that named this commit,
  the adoption of AL-6 and WS-9): this one file, Markdown only.
  Checked with `make lint-markdown`.
- **2026-12-29, AL-6 adopted in parts AL-6a and AL-6b, corrected.**
  At the maintainer's word ("Yes continue the plan", to steps that
  named the commit of the Q-15 record, the adoption of AL-6a with or
  without AL-6b, and WS-9) and the answer "Both parts, corrected
  (Recommended)" (D-82).
  First, the Q-15 record was committed as `b24ff314d` and `main`
  fast-forwarded to it, on the first try: the status listing of the
  main checkout was the same before and after (71 entries), and so was
  the patch id of its pending changes.
  The recheck. The saved rules for applying a unit were read again,
  and Composition §8 beside the unit. The draft's script matched each
  of the seven quotes once, in the committed text and in the main
  checkout's working copies, where Design had moved from 0.19.1 to
  0.25.0 under other sessions' pending adoptions. A search of the
  adopted documents found the slide contrast rule in the one sentence
  AL-6b replaces and nowhere else. The recheck found F-110: two
  sentences of AL-6a that did not hold. Both corrected sentences were
  shown in the question, and the answer adopts them.
  Applied by a script that takes the unit's words from the scratch
  file the draft was written from, with the two corrections, and the
  version numbers from the files. It stages the three new texts,
  proves each by undoing its changes and comparing with the original,
  and writes only if the three files still equal the staged originals.
  In the main checkout: a baseline lint that changed no file (1647
  requirements, 713 criteria, 11713 pairs, no finding); the write; the
  lint again, exit 0, with the same counts, which do not count
  Composition's requirements. Report Composition gains 27 lines:
  front matter 2.12.0, the version sentence, the rows of Tables 4-C
  and 7-F1b, REQ-RC-100a, the clause of REQ-RC-109 and `RC-FIX-130`.
  Design gains 3 and changes 2: front matter 0.25.1, its version
  sentence and the contrast sentence of §13.2. Appendix J gains the
  record at the end of §J.1, one ledger row, and a later-records entry
  on the row of SU-23, which adopted the contrast paragraph. Appendix
  F did not change. Of the main checkout's other pending files none
  changed, by one digest over their differences before and after.
  State when this entry was written. Uncommitted in the main
  checkout: Report Composition, and this unit's lines of Design and
  Appendix J, beside other sessions' pending lines in both. Since
  then the text is committed on `main` as `e6ffef900`, and WS-9 and
  this tracker's note reached `main` with the merge `46999753b`; the
  entries on the commits and on the merge, below, have both.
  Not done: the diagram texts are not checked against their fills
  (K-71), and nothing is pushed.
  New here: F-110, D-82, K-71.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-9 built in the worktree: colored code.**
  At the maintainer's word ("Yes continue the plan", to steps that
  ended with WS-9), after the adoption above (D-82). Built on the
  branch `rb-authoring-ws9-colored-code`, cut at `5225a880f`, and
  committed there in the commit that holds this record, at the
  maintainer's word of the same day ("Continue the plan", to steps
  that began with this commit).
  What was built.
  The slide kit: `code-readers.ts`, one reader for the seven
  languages that passes over the text once and hands on tokens of six
  kinds (D-84, D-85); the `language` member in the kit's document
  check; the six inks beside the code fill; a code block drawn as
  text nodes and one `span` for each token, with one rule for each
  kind in the slide's style sheet (D-83).
  The server: a code block holds its language. The decoder admits the
  seven names and `null`, and refuses a missing member and any other
  value with `composition_schema_invalid`. Nothing converts a document
  without the member (D-82).
  The builder: the text field reads and writes the language after the
  opening backticks (D-86). Nothing else changed there, because the
  canvas, the strip and Present draw through the kit.
  The contract: the list of languages and the required member in the
  OpenAPI source; the contract, the validators and the Go artifacts
  through `make generate`; two entries of the change set (D-87).
  Fixtures and rows: corpus revision 5 (D-87). Two unit rows for the
  reader, one more title in the kit's Chromium drawing row, one
  browser row and one visual row with two captures (D-88), and cases
  in the server's document tests, the kit's and the builder's.
  Documents: the analyst guide gains "Code in a text block", and the
  slide kit's README and the builder model's name the reader and the
  language.
  Proofs, on the tree as it stands.
  The owner's rows, `make test-slice OWNER=module.reportcomposition`
  (run `ws9-code-owner1`): 116 rows, all passed, which is every row
  placed `fast`, `standard` or `full`. The new browser row seeds a
  deck of eight blocks on two slides. It reads each block's tokens
  and their computed colors on the canvas and in Present against
  tokens written by hand, finds each ink and the code fill among the
  fill colors of the exported PDF, compares both pages with their
  slides within 1 px, and types a language after the backticks and
  reads the saved block.
  The planner's selection for the change,
  `make test-slice AFFECTED=check` over the 113 changed paths (run
  `ws9-affected-check1`): 1,760 rows of `check`, all passed. The
  contract change regenerates the OpenAPI file, the Go artifacts and
  the validators, which reach 250 of the 409 units of `check`.
  Rows that only `ci` runs, chosen by what their unit reads: the 16
  harness rows that read the corpus and the fixture admission row,
  Recovery's browser row that seeds a deck (K-61's), one Reporting
  browser row, the OpenAPI assembly row, and four unit rows of
  Collaboration and the workbook that import the kit. 24 rows of six
  owners, all passed (runs `ws9-ci-only-1` to `ws9-ci-only-6`).
  AC-693's measurement row, alone on a quiet host (run
  `ws9-typing-ack1`): passed, 30.8 ms at the median and 31.4 ms at
  the 95th percentile over 100 keys. The probe for a long block is
  F-111.
  Static: `make generate` and `make format`; `make lint` for types,
  frontend, frontend-boundary, go, scripts and backend-boundary;
  `make source-check` for schema, generated and catalog; and
  `make frontend-fallow-static`. All pass.
  Mutants, each planted, run against its test and removed, with the
  file then compared byte for byte with its copy. Nine fail their
  test: a reader that searches the whole text at each token; a token
  that ends before the marks drawn with its last character; a kit
  check that admits another language; a builder field that takes a
  name in capitals; a server decoder that admits another language; a
  server decoder that supplies `null` for a missing member; a drawing
  that drops the text after the last token; every kind in one ink;
  and a colored block that draws variation selectors. The tenth, a
  kit reader that takes a missing member as `null`, changes nothing:
  the kit's object reader refuses a missing member before it.
  The captures. Baseline `make browser-e2e SUITE=visual` (run
  `ws9-visual-base1`): 57 rows passed and the new row failed on its
  two missing files, with no other error. `make
  browser-e2e-visual-update` (run `ws9-visual-update1`) wrote the two
  files and their two entries of the golden manifest. The 275 earlier
  goldens were compared byte for byte with a copy taken before, and
  none changed. Two ordinary passes followed (runs `ws9-visual-pass1`
  and `ws9-visual-pass2`): 58 rows passed in each.
  Refresh record. Trigger: an adopted UI contract changed
  (REQ-RC-100a), and these are its first captures. Row:
  `module.reportcomposition.visual.capture_a_code_block_in_each_language_on_the_can_dc30fbac24`.
  Scenario: `scenario_report_builder_colored_code_capture`. Files:
  `report-builder-code-commands-linux.png` and
  `report-builder-code-records-linux.png`. Viewport, zoom, masks,
  scroll normalization and screenshot scope are those of the symbols
  capture and did not change. Review: both pictures were read word by
  word against the tokens the browser row expects, and sent to the
  maintainer.
  The sweep for the changed form. One code block is in any fixture,
  in `text-only.v3.json`. No Go test and no script of another owner
  builds a code block by hand. The release package tool stages
  `full-map.v3.json`, which did not change, so the release smokes are
  not reached and were not run. No file names the old corpus folder
  but D-59's record.
  When this entry was committed the commit was not on `main`, which
  stood at `90e312b81`, two commits above the branch's base: one of
  documents, and Network Flow WS-7 with 33 paths. Three files of WS-9
  met that commit's at the merge: the browser batch manifest, the
  render index and the golden manifest. The merge is the entry after
  the next. Not run: `make check`, `make ci` and `make release-check`
  as wholes; about 590 browser rows of other owners that only `ci`
  runs, which the change reaches through the web build alone; and 124
  Go, unit and shell rows that only `ci` runs, which it reaches
  through generated files or the web client's source alone. The
  diagram texts are not checked against their fills (K-71).
  New here: F-111, D-83 to D-88, K-72.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-9 committed on its branch, and the adopted AL-6
  text committed on `main`.** At the maintainer's word ("Continue the
  plan", to steps that named both commits, the merge and the draft of
  AL-7).
  WS-9 is commit `5745ab600` on `rb-authoring-ws9-colored-code`, above
  `5225a880f`: 79 paths, with the entry above in it.
  The adopted text of AL-6 is commit `e6ffef900`, built in the
  worktree above `90e312b81` and brought to `main` by fast-forward:
  Report Composition, Design and Appendix J, each as the committed
  text plus this unit's lines only. The main checkout's working files
  were not written, and other sessions' adopted lines stay pending in
  its Design and Appendix J.
  Two things the commit's message says, kept here. Design's version
  line: the commit set `0.25.1` over a committed `0.19.1`, while the
  sentences of 0.20.0 to 0.25.0 were other sessions' pending text.
  The lint's counts: Appendix J's record gives those of the main
  checkout at adoption, 1647 requirements, 713 criteria and 11713
  pairs; on the committed tree `make lint-markdown` passes and counts
  1646, 712 and 11711, as on its parent.
  Not done then: the merge of WS-9, which is the next entry.
- **2026-12-29, WS-9 merged into `main`.** At the same word. Merge
  commit `46999753b`, with parents `4c2218370`, `main`'s tip, and
  `5745ab600`. It was built in the worktree on the branch
  `rb-authoring-ws9-merge`, and `main` was then fast-forwarded to it.
  It brings 79 paths to `main`.
  Three files changed on both sides. The generated render index was
  the one conflict; `make generate` on the merged tree wrote it, as
  `main`'s copy with three input hashes changed and a new digest. Git
  joined the browser batch manifest and the golden manifest: each is
  `main`'s copy with the branch's lines, four and eight. Every other
  file is one side's copy: the branch's 76, and the 40 of `main`'s
  four commits since the branch point, none of them a Go file, a
  contract, a lockfile or a pin.
  The merge was built twice. Its checks ran on a merge above
  `e6ffef900`. While they ran, the Network Flow drawing thread's
  commit of six documents reached `main` (`4c2218370`), so the merge
  was built again on that tip. The two trees differ in those six
  documents alone, and `make test-affected TARGET=ci` over the six
  finds no unit that reads one.
  Checks on the first tree, all passed:
  - `make generate`; `make lint` for types, frontend,
    frontend-boundary, go and scripts; `make source-check` for
    generated, schema and catalog; `make frontend-fallow-static`;
    `make lint-markdown`.
  - `make test-slice AFFECTED=check` over the 79 paths: 1,760 rows.
  - `make test-slice OWNER=module.reportcomposition`: 116 rows.
  - Outside the check set, the 24 rows of six owners that only `ci`
    runs and that the paths reach, run by owner.
  - `make browser-e2e SUITE=visual`: 58 rows.
  On the second tree: `make generate`, `make source-check
  CHECK=generated` and `make lint-markdown`. The commit's tree is that
  tree, taken with `git write-tree` before those runs and compared
  after the commit.
  Not run: `make check`, `make ci`, `make release-check`; and the row
  suites on the second tree, which differs from the first in
  documents no unit reads.
  The main checkout held 67 pending entries of other sessions. One of
  them is the render index, with one input hash of that work, a test
  family file of the Workbook owner. The landing kept it: the index
  on disk there is the merge's copy with that hash and a recomputed
  digest, and the hash equals the pending file's own. A dry run of
  the guards and of the join came first.
  The landing script held the harness's workspace lock for the moment
  of the fast-forward and landed at the first try. Read back
  afterwards: the tree of `main`'s tip is the tested tree; the status
  listing there is the same before and after (67 entries); the patch
  id of the other pending changes is the same; the 63 other modified
  files are byte for byte as they were; each landed file is the
  commit's. No Make ran in the main checkout.
  Three sessions were sent a notice of the move, as information only.
  With the merge, `main`'s product meets Report Composition 2.12.0 and
  the contrast sentence of Design §13.2 as AL-6 has them.
  Open: K-71, K-72; K-68, K-69, K-64, K-55, K-57.
  Not done: nothing is pushed.
- **2026-12-29, AL-7 drafted.** At the same word, whose last step was
  this draft. Section 7.18 holds the unit in three parts: AL-7a,
  Report Composition's REQ-RC-109 with one clause of Core 04; AL-7b,
  one new paragraph of Design §13.2; AL-7c, the number a list starts
  from. Nothing is adopted, and no specification file changed.
  Read first: the whole of the saved drafting rules; section 7.17 for
  its form; and the adopted text the checks of section 7.18 list.
  Found on the way, each before a word was offered: a list's numbers
  are typed today and adopted text makes lists that start above 1, so
  the unit says how the builder numbers a list (F-112); a paragraph
  stores no empty line, so the unit promises less of line ends than
  first meant, and the sentence on 1 CSS px has a first case to fail
  on (F-113); and the selector rule binds the editor (F-114).
  The plan's unit table had AL-7 as Design §13.2 alone. The draft
  also changes Composition, because REQ-RC-109 is where the typed
  forms are adopted, and Core 04, which restates them (D-89).
  Also repaired here: the rows of K-71 and K-72 held four cells in a
  table of three columns, so a renderer dropped the last cell of
  each. Each has three cells now, with its sentences in another order
  and no word changed.
  Scratch only: the section's text and its check script. No editor
  was run, and no dependency was added or downloaded.
  Not done: AL-7 is not adopted or applied; ProseMirror is not
  authorized (Q-16); the cases of K-73 are not tried.
  New here: F-112 to F-114, D-89, Q-16, K-73, K-74, section 7.18.
  This entry, the two above it and the draft were uncommitted in the
  worktree when written. They are committed with the entry on the
  remaining work, below.
  Next, at the maintainer's word: a prototype in scratch space for
  K-73; the answer to Q-16; the adoption of AL-7 (section 8.3).
  Checked with `make lint-markdown`.
- **2026-12-29, the remaining work written down for another thread.**
  At the maintainer's word ("Update the tracker with all of the
  remaining work streams left in the plan for another thread to finish
  the work"). Section 8.3 is new. It holds where the plan stands, the
  nine steps left in order with what each waits on and which need the
  maintainer's word, a part for each step, the small pieces no
  workstream holds, how a workstream was run, how a commit reaches
  `main`, and the last numbers used. A line at the top of this file
  points to it.
  Read for it: G-10 and G-13; sections 6, 8, 9, 10 and 11; the unit
  table; WS-0's items 1, 6, 8 and 14; the entry on WS-9 for the
  checks; and the code for the files the section names.
  Found, and corrected in their rows:
  - K-17 still read as open. WS-3 closed it on 2026-12-27.
  - K-13's risk happened: the table is adopted after the tree, and
    after the code block's language.
  - AL-9's row said it is offered beside AL-5. It is not drafted.
  - The rows of WS-10, WS-13 and WS-V name their steps of section 8.3.
  Found, and recorded in the section:
  - Each of the 26 branches named `rb-authoring-*` is an ancestor of
    `main`.
  - AL-7a's paste rule and G-13's spreadsheet paste disagree, which
    AL-9 settles.
  - The names of the editor's nine packages are in no entry of this
    tracker; the prototype of K-73 records them.
  - Eleven files of the builder use the three functions of the typed
    forms.
  `main` moved while this was written, from `46999753b` to
  `3c93b9580`: another thread's commit of three documents, Design,
  Appendix J and its own tracker. The main checkout's Design has no
  pending line since. The quotes of AL-7's draft were checked again
  on that tip and in the main checkout's working copies, and each
  still occurs once.
  Kept outside the tree: the text of the scripts that land a commit
  on `main`, in the thread's saved notes, since scratch space does not
  outlive a thread. Section 8.3 says in words what they guard and
  prove.
  Committed the same day at the maintainer's word ("Yes, commit the
  tracker and fast forward main"): this entry, the three above it,
  section 7.18 and section 8.3 are one commit of this file alone,
  built in the worktree on `main`'s tip for a fast-forward of `main`.
  That is step 1 of section 8.3. A first commit was refused by the
  landing's guard, with nothing written: while a run held the main
  checkout's lock, `main` had moved again, to `98b1e4708`, another
  thread's commit of its own tracker. The commit was built again on
  `main`'s tip.
  Not done: no source file changed, no Make ran but
  `make lint-markdown`, no later step of section 8.3 was started, and
  nothing is pushed.
  Checked with `make lint-markdown`.
- **2026-12-29, the editor prototype (K-73).** At the maintainer's word
  ("Start the next phase of the plan on a work tree"): step 2 of
  section 8.3, on the branch `rb-authoring-ws10-visual-text-editing`
  in the worktree, cut at `main`'s tip and moved with it to
  `23ccf6a5c`. No project file changed but this tracker.
  Fetched to scratch from the npm registry, without running a script:
  ProseMirror's packages, whose names, versions and licenses F-115
  holds.
  Built in scratch: the slide kit's tree as an editor's document, on
  the kit's elements and classes, and a page that draws the same text
  with the kit and measures the two against each other.
  Result: opening the editor moves no character and changes no pixel
  in 138 openings, and typing leaves the two drawings the same after
  230 of 241 keys; the other 11 left the caret where the document
  holds nothing (F-116). That needs a repair of the slide kit, which
  draws an empty list item over the next one (F-117). AL-7b's sentence
  was redrafted (D-90) and K-73 is closed.
  Failed on the way, and handled in the prototype: typing at a badge's
  edges, composed text beside a badge or a selector and in an empty
  item, and a line or a strip segment left empty (F-118). A Home key
  that did nothing was the library's own rule in the first 200 ms after
  focus, shown by a trace and by controls without the library.
  Not tried: another browser, a real input method (K-75), the mouse,
  paste, undo beyond one step, and the builder around the editor. The
  goldens were not run against F-117's repair.
  Not done: ProseMirror is not authorized or added (Q-16), AL-7 is not
  adopted, and no part of WS-10 is built.
  New here: F-115 to F-118, D-90, D-91, K-75. Rewritten: Q-16, F-114's
  last sentence, points 6 and 7 of section 7.18, steps 2 to 5 of
  section 8.3.
  Next, at the maintainer's word: the answer to Q-16 and the adoption
  of AL-7, part by part.
  Checked with `make lint-markdown`.
- **2026-12-29, Q-16 answered and AL-7 adopted.** Asked together after
  the prototype. "Authorize it (Recommended)" authorizes the seven
  packages of ProseMirror (D-92). "All three parts (Recommended)"
  adopts AL-7a, AL-7b with D-90's sentence, and AL-7c. Not chosen: the
  unit without the list's own start, AL-7a alone, and holding it.
  Rechecked before applying: the quotes against `main` at `23ccf6a5c`
  and against the main checkout's working copies, each found once; the
  requirements beside the unit; and who adopted the lines it changes,
  which are AL-5's, with one clause of AL-6's.
  Applied in the main checkout by exact quote, and proved by undoing
  each change on the result: Report Composition 2.13.0 (REQ-RC-109
  whole, REQ-RC-105's last sentence, `RC-FIX-131` and `RC-FIX-132`),
  one clause of Core 04 REQ-04-046d, Design 0.26.0 (one paragraph of
  §13.2), and Appendix J's record and row, with a later-records entry
  on the rows of AL-5 and AL-6.
  Checked: `make lint-markdown` in the main checkout before and after,
  with the same counts, no finding and no file written. The other
  sessions' pending files there did not change.
  Not done: no package is added; WS-10 is not started. The unit's text
  and this tracker's entries on the prototype and on these answers were
  uncommitted when this was written. They are committed with the entry
  below.
  Next, at the maintainer's word: commit the unit's text and this
  tracker on `main`, then WS-10 (section 8.3, steps 4 and 5).
  Checked with `make lint-markdown`.
- **2026-12-29, AL-7's text and this tracker committed on `main`.** At
  the maintainer's word ("Commit the adopted AL-7 text and the tracker
  on main"): step 4 of section 8.3. One commit of five files: the four
  that hold the unit, and this one.
  `main` had moved since the unit was applied, by two commits of other
  threads. Neither changes a line the unit changes: the committed text
  of the four files is byte for byte the text the unit was applied to,
  and their working copies in the main checkout are byte for byte what
  the application wrote. They were the only pending files there, so
  each is committed whole.
  Built in the worktree on `main`'s tip for a fast-forward of `main`:
  the four files copied from the main checkout, this file edited, and
  the tree linted as it is committed. The main checkout's working
  copies of the four files are not written again.
  `main`'s product is behind Report Composition by this unit until
  WS-10 is merged (K-74).
  Not done: no source file changed; no package is added; WS-10 is not
  started; nothing is pushed.
  Next, at the maintainer's word: WS-10 (section 8.3, step 5).
  Checked with `make lint-markdown`.
- **2026-12-29, WS-10 built in the worktree: visual text editing.** At
  the maintainer's word ("Do step 5, then stop"). Built on the branch
  `rb-authoring-ws10-visual-text-editing`, cut at `4d1be5ae1`, and
  committed there in the commit that holds this record, at the
  maintainer's word of the same day ("Do step 1, then stop: WS-10:
  commit visual text editing on its branch in the worktree").
  What was built.
  The slide kit: a line, an item or a code line without drawn
  characters takes a line's room (F-117, D-91).
  The editor: a click or Enter on a text block opens it where it
  stands. It is a ProseMirror view with the kit's elements, classes and
  style sheet, laid over the block while the kit goes on drawing the
  slide around it. A typed character stays that character. The caret at
  the edges of a badge and a swatch, hidden selectors, composed text,
  lists and their numbers are handled by the builder's own code (F-118
  to F-120). Its keys are D-93.
  The ribbon: nine text tools, the Language and Color menus, `Start
  at`, and the block's Step and Dim beside them (D-94, D-95).
  What went: `readTyped`, `writeTyped` and `setTypedText`, with the
  text box and its style. The builder's edits set a block's content.
  Packages: six, at the versions of F-115 (D-96), in a chunk that loads
  beside the builder's (D-97).
  Rows: three browser rows, three unit rows and one visual row are new;
  one unit row, for the typed forms, is gone; six rows changed their
  titles or their files.
  Documents: the analyst guide's "Text on a slide" is new and its
  passages on typed forms are gone (K-74); the READMEs of the editor,
  the model and the kit.
  Proofs, on the tree as it stands: no source file changed after them.
  The owner's rows, `make test-slice OWNER=module.reportcomposition`
  (run `ws10-owner2`): 121 rows, all passed. The three new browser rows
  are among them. One opens and leaves each content and finds every
  character within 1 CSS px, one types marks and forms text by each
  tool, and one composes text at the places of F-118 and F-120.
  The planner's selection for the 72 changed paths, `make test-slice
  AFFECTED=check` (run `ws10-affected-check2`): 919 rows, all passed.
  Rows that only `ci` runs, chosen by what they read of the change: 71
  rows of 15 owners, all passed (the runs `ws10-ci-a-*`).
  AC-693's row, alone on a quiet host (run `ws10-typing-ack2`): passed,
  25.7 ms at the median and 26.6 ms at the 95th percentile over 100
  keys. The same row on the tree before the change gave 30.5 and 31.2
  (run `ws10-typing-base1`). F-121 has the long blocks.
  Static: `make generate` and `make format`; `make lint` for types,
  frontend, scripts and frontend-boundary; `make source-check` for
  schema, generated and catalog; `make frontend-fallow-static`. All
  pass.
  Mutants, each planted, run against its test, removed, and the file
  compared byte for byte: six in the kit, 53 in the editor by unit
  rows, and three by the composed texts in Chromium. All fail their
  test but two of the 53, whose code did nothing and was taken out.
  The captures. `make browser-e2e-visual-update` (run
  `ws10-visual-update1`) wrote one file and its entry in the golden
  manifest. The 277 earlier files of the folder were compared byte for
  byte with a copy taken before, and none changed. Two ordinary passes
  followed (runs `ws10-visual-pass1` and `ws10-visual-pass2`): 59 rows
  passed in each.
  Refresh record. Trigger: an adopted UI contract changed (section 13.2
  of Design), and this is its first capture. Row:
  `module.reportcomposition.visual.capture_text_with_its_tools_while_it_is_edited_o_c662a8c59b`.
  Scenario: `scenario_report_builder_text_edit_capture`. File:
  `report-builder-text-edit-linux.png`. Viewport, zoom, masks, scroll
  normalization and screenshot scope are those of the other builder
  captures. Review: the picture was read against the block's content,
  and sent to the maintainer.
  A host restart cut one run off (`ws10-affected-check1`). It was run
  again under a new name. By their dates no source file changed after
  the runs that had passed before the restart, and by their digests none
  changed in the runs after it.
  Not verified. No one has typed with a real input method; the composed
  texts came through Chromium's debugging interface (K-75). No other
  browser was tried. Not run: `make check`, `make ci` and `make
  release-check` as wholes, and about 600 rows of other owners that only
  `ci` runs, nearly all browser rows, which the change reaches through
  the web build and the lockfile alone.
  At the merge: when this was committed `main` stood at `7bb3e1dc8`,
  three commits above the branch's base. Two files of this change are in
  them, the browser batch manifest and the render index, and both are
  generated.
  New here: F-119 to F-122, D-93 to D-97.
  Next, at the maintainer's word: merge the branch into `main`. K-75
  asks that someone types with a real input method first.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-10: faults beside badges found and repaired.** The
  maintainer's word was "Do step 5, then stop: WS-10: merge its branch
  into main, once someone has typed with a real input method".
  For the try a page was made in scratch space that holds the editor on
  a deck in memory and shows what the deck stores. Composing into it
  through the debugging interface showed F-123 and F-124, both in the
  commit `47a87c077`. `main` was not moved then. The faults are
  repaired in the commit that holds this entry, on the same branch: one
  file added (`slideTextRows.ts`) and six changed, with nine cases more
  in the browser row of composed text and one unit check more.
  The try. The maintainer typed into the repaired editor on that page
  and said: "my input method typing worked; commit the repair and merge
  into main" (K-75).
  Proofs, on this repair merged with `main` at `7bb3e1dc8`: the affected
  rows of `make check` (run `ws10m2-affected`, 919 rows), the owner's
  rows (`ws10m2-owner`, 121), the 71 rows of 15 owners that only `ci`
  runs (`ws10m2-ci-m-*`) and the visual rows (`ws10m2-visual`, 59, no
  capture changed). All passed. After them two cases of the browser row
  were made stronger, and the three browser rows of the text editor ran
  again (`ws10m4-text`) with the static checks (`ws10m4-*`): `make lint`
  for types, frontend, scripts and frontend-boundary, `make
  source-check` for catalog and generated, and `make
  frontend-fallow-static`. All passed.
  Mutants. Nine parts of the repair were taken out one at a time in
  scratch copies, and the twenty cases of the browser row were run
  against each in Chromium. Two were not caught at first, the arrows and
  the end of a wrapped row, and the two stronger cases are for them. Each
  of the nine now fails at least one case.
  Not verified: another browser than Chromium, and the keys of a Mac.
  New here: F-123 to F-125, D-98.
  Checked with `make lint-markdown`.
- **2026-12-29, WS-10 merged.** At the maintainer's word of the entry
  above. This entry is in the merge commit, whose parents are `main` at
  `7bb3e1dc8` and the branch's `10a3f2e65`; `main` is moved to it by a
  fast-forward.
  One file conflicted, the generated render index. It and the browser
  batch manifest were generated again on the merged tree, and every
  other file of the change is the branch's copy. Apart from this
  tracker, the merged tree is byte for byte the one on which the checks
  of the entry above ended, so none was run again.
  The other session's pending files in the main checkout share no path
  with the merge.
  To do in the main checkout, by whoever works there: the merge changes
  the lockfile, so `make bootstrap PART=frontend` comes before the next
  web row. This plan runs no Make there but `make lint-markdown`.
  Not run: `make check`, `make ci` and `make release-check` as wholes
  (WS-V).
  Next: step 6 of section 8.3, the draft of AL-9.
  Checked with `make lint-markdown`.
- **2026-12-29, AL-9 drafted (step 6).** At the maintainer's word ("Do
  step 6, then stop: WS-S: draft AL-9, the table in slide text, in the
  tracker"). Section 7.19 holds the draft in three parts: AL-9a, the
  table in Report Composition and one criterion of Core 04; AL-9b, its
  tools and keys in Design; AL-9c, cells copied outside the builder,
  with one clause of Core 04. Nothing is adopted, applied or built.
  Three things differ from what the plan expected. No stored deck is
  refused, so there is no cutover and Q-2 is not asked again (D-100). A
  cell holds lines, not one line (D-99). Pasting a range changes Core 04
  as well as Composition, because Core 04 says that no form is read from
  what is pasted.
  New here: F-126 to F-128, D-99, D-100, K-76 and Q-17. D-10, D-11,
  K-13, section 8.3 and the rows of AL-9, WS-S and WS-13 are brought up
  to date.
  Not verified: the points at the end of section 7.19's checks.
  Committed the same day, at the maintainer's word ("Do step 6, then
  stop: Commit the tracker's AL-9 draft and fast-forward main to it"),
  in the commit that holds this entry: this one file, built on `main` at
  `b61ad84ec` for a fast-forward. Two commits of other sessions reached
  `main` while the draft was written. Neither touches this file, and the
  draft's quotes were checked again on the second. That commit makes the
  status strip 32 px high in the report builder, so slides draw about a
  pixel larger there, and it refreshed the builder's visual goldens;
  WS-13 takes its baseline from them.
  Next: step 7 of section 8.3, the answers on AL-9 and Q-17.
  Checked with `make lint-markdown`.
- **2026-12-29, Q-17 answered and AL-9 adopted (step 7).** At the
  maintainer's word ("Do step 7, then stop: Authorize prosemirror-tables
  (Q-17) and adopt AL-9 in the parts you name"), asked together after the
  recheck. The answers: "Authorize it (Recommended)", "All three,
  corrected (Recommended)" and "Tab between cells (Recommended)" (D-101).
  The recheck read the adopted passages with the unit's words in place. It
  corrected one sentence of AL-9a that could be read two ways, and it found
  that AL-9c did not know the workbook's own copies: they carry an
  apostrophe before a value that starts with a formula character, and a
  slide keeps it today, from one copied cell too (F-129). Section 7.19
  names both corrections, and the question showed them.
  Applied in the main checkout, on `main` at `59725ca7f`, uncommitted:
  Report Composition 2.14.0, Design 0.29.0, one clause and one sentence of
  Core 04, and the Appendix J record with its ledger row and two entries on
  the rows of AL-5 and AL-7. A script took the words from section 7.19 and
  a word-by-word comparison shows no other change.
  Another session had written its unit SC-1 into three of the same files
  and into Core 01 minutes before. AL-9 was built over those copies, so
  both stand there uncommitted. SC-1 orders the steps of the Core's string
  contracts and does not reach deck text.
  `make lint-markdown` there: 1649 requirements, 717 criteria and 11718
  pairs before and after the unit, no finding, no file written.
  Not done: nothing is built, `prosemirror-tables` is not in the lockfile,
  and the product does not meet the adopted text until WS-13.
  Not verified: a copy from a real spreadsheet (K-76) and Alt+F10 on a
  desktop (K-77).
  New here: F-129, D-101, K-77. K-13 is closed.
  Next: the commit of AL-9's text on `main`, this unit's lines only, with
  this tracker; then WS-13.
  Checked with `make lint-markdown`.
- **2026-12-29, AL-9 committed on `main`.** At the maintainer's word ("Do
  step 7, then stop: Commit the adopted AL-9 text on main (this unit's
  lines only) with the tracker"). Five files in one commit on `357127ae1`,
  another session's commit that touches none of them: Report Composition,
  Design, Core 04, Appendix J and this tracker.
  The four specification files were built again from the committed text
  and the same words. What stays pending in Core 04 and Appendix J in the
  main checkout is SC-1's lines, the same as before AL-9 was applied
  there. No working file of that session was written.
  The committed tree was linted in the worktree with `make lint-markdown`:
  1649 requirements, 716 criteria and 11716 pairs, no finding. The counts
  in the Appendix J record are one criterion and two pairs higher, because
  they were read beside SC-1's text, as the record says.
  Next: step 8, WS-13, at the maintainer's word.
- **2026-12-30, WS-13 built in the worktree: tables in slide text.** At
  the maintainer's word ("Do step 8, then stop: WS-13: build tables in
  slide text in the worktree"). Built on the branch
  `rb-authoring-ws13-tables`, cut at `9236d3f03`.
  What was built.
  The stored form: Tables 7-F1i and 7-F1j in the contract, its generated
  code, the server's check and the slide kit's, with the bounds of Table
  13-A. Decks stored before stay valid (D-103).
  The slide kit draws a table as a grid of its columns' shares, with
  heading cells, a role on every part, and nothing drawn outside a cell.
  The editor: `prosemirror-tables` 1.8.5 for the selection of cells, and
  the builder's own code for the keys, rows, columns, headings, widths,
  the edge between two columns, and what a selection takes of a table.
  The ribbon: Table, the Rows and columns menu and Column width.
  Alt+F10 goes to the text tools from anywhere in slide text.
  Pasting: `copiedCells.ts` reads the cells of a copy's markup in a
  document that runs and requests nothing. The workbook's added
  apostrophe is taken off, for one cell too (F-130). The workbook's copy
  rules stay in one module, which the builder reaches through a narrow
  entry of the grid package.
  Rows: three browser rows, three unit rows and one visual row are new;
  the titles of three others changed. The threat model names the second
  reader of copied markup.
  Documents: the analyst guide's "Tables in a text block", its limits and
  keys, and the READMEs of the editor, the kit and the grid package.
  Found while proving it. The picture of the new capture showed that
  selected cells had no outline: the rule named the ring's width and
  style twice, so the browser dropped it, and the test counted marked
  cells only. The outline is repaired, with a dark line beside it that
  shows on white paper, and the browser row now asks for it.
  Proofs, on the tree as it stands: by their digests no source file
  changed after them.
  The planner's selection for the 76 changed paths, `make test-slice
  AFFECTED=check` (run `ws13-affected1`): 1,910 rows, all passed. It is
  larger than WS-10's because the contract and the server's check changed.
  Rows that only `ci` runs, 205 of 24 owners, all passed (the runs
  `ws13-ci-*`): every row outside the browser that the change reaches, the
  report builder's own browser rows, three of the harness, and the
  workbook's rows on copying and pasting. The owner's one row outside
  both sets, on the pages of exported PDFs, passed too (`ws13-pdfrow1`).
  With the captures below, each of the owner's 137 rows has passed.
  AC-693's row (run `ws13-typing1`): 25.2 ms at the median and 26.0 ms at
  the 95th percentile. The same row, changed for one run so that it types
  in the last cell of a table (run `ws13-typing-cell1`): 24.7 and 25.5.
  Another session's run was active on the host during the first, with the
  processor under little pressure. In a table of 40 rows and 12 columns a
  key took 27.8 and 35.1 ms to its frame, in scratch space.
  Static: `make generate` and `make format`; `make lint` for types,
  frontend, frontend-boundary, scripts, go and backend-boundary; `make
  source-check` for schema, generated and catalog; `make
  frontend-fallow-static`. All pass.
  Mutants. In scratch copies of the web client and the kit, 48 faults
  were planted one at a time: 47 fail their tests. Three of the 47 were
  not caught at first, and three checks were added for them. The other
  one changes nothing that can be drawn, because a cell's own layout
  keeps its column from growing as well. Nine faults in the server's
  check, planted through build overlays, all fail their tests.
  Five more faults were planted in the web client, one for each browser
  row on tables, and each row failed at its own fault (run
  `ws13-browsermut1`). The files were compared byte for byte afterwards.
  The captures. `make browser-e2e-visual-update` (run `ws13-golden2`)
  wrote two files and their entries in the golden manifest.
  Two ordinary passes followed (runs `ws13-visualpass1` and
  `ws13-visualpass2`): 60 rows passed in each.
  Refresh record. Trigger: an adopted UI contract changed (section 13.2
  of Design). Rows:
  `module.reportcomposition.visual.report_builder_table_editing_visual_89dc437404`
  (new, `report-builder-table-edit-linux.png`) and
  `module.reportcomposition.visual.capture_text_with_its_tools_while_it_is_edited_o_c662a8c59b`
  (`report-builder-text-edit-linux.png`, where the Table tool is new and
  Badge and Swatch stand further right, and nothing else changed).
  Fixtures: the second capture's is unchanged and the first's is its own
  deck. Viewport, zoom, masks, scroll normalization and screenshot scope
  are those of the other builder captures. Review: both pictures and the
  difference of the second were read before they were accepted.
  Not verified. No range from a real spreadsheet was pasted (K-76), and
  Alt+F10 was not tried on a desktop (K-77). No other browser than
  Chromium was tried.
  Not run: `make check`, `make ci` and `make release-check` as wholes,
  and 583 rows that only `ci` runs. 564 of them are browser rows of other
  owners, which the change reaches through the web build and the lockfile
  alone, and 19 are operations that run on every change.
  New here: F-130 to F-132, D-102 to D-104.
  Committed on the branch the same day, at the maintainer's word ("Yes,
  continue the plan"), in the commit that holds this entry.
  Next: the merge into `main`, once K-76 and K-77 are tried.
  Checked with `make lint-markdown`.
- **2026-12-30, WS-13 merged.** The maintainer made the two tries that
  the merge waited on, on a scratch page that holds the branch's own
  editor and slide kit, and answered "both worked": a range copied from a
  spreadsheet (K-76), and Alt+F10 on their desktop (K-77).
  This entry is in the merge commit, whose parents are `main` at
  `1dc561689` and the branch's `c7a74d229`; `main` is moved to it by a
  fast-forward.
  Four files conflicted, all of them generated: the API's Go artifacts
  and operation catalog, the web client's validators and the render
  index. They were generated again on the merged tree. No authored file
  conflicted.
  Checked on the merged tree, this tracker apart: the 1,912 rows of
  `make check` that the change reaches (run `ws13q-affected1`), the 60
  visual rows (`ws13q-visual1`), the 205 rows of 24 owners that only
  `ci` runs (`ws13q-ci-*`), `make lint` for types, frontend,
  frontend-boundary, go, scripts and backend-boundary, `make
  source-check` for schema, generated and catalog, and `make
  frontend-fallow-static`. All pass.
  The merge was made four times, because `main` moved on while each of
  the first three was checked or waited on the two tries. These runs are
  of the last one. `main`'s newest commit widened the interface-text rule
  to the whole web client, and the lint that holds it passes with the
  tables' labels and messages unchanged.
  To do in the main checkout, by whoever works there: the merge changes
  the lockfile, so `make bootstrap PART=frontend` comes before the next
  web row. This plan runs no Make there but `make lint-markdown`.
  Not run: `make check`, `make ci` and `make release-check` as wholes
  (WS-V), and the 583 rows that the entry above names.
  Next: step 9 of section 8.3, WS-V.
  Checked with `make lint-markdown`.
- **2026-12-30, WS-V, the closing validation, passed (step 9).** At the
  maintainer's word ("Yes, continue the plan", on the steps commit, merge
  and closing validation). `main` was fast-forwarded to the merge commit
  of the entry above, `ebf8431dc`, and everything here ran on it in the
  worktree, or on the same tree but for this tracker.
  - `make check` as a whole: 2,122 rows, all passed (run `wsv-check1`).
  - The visual suite: 60 rows (run `ws13q-visual1`).
  - Rows outside `make check` that the change of WS-13 reaches: 205 of
    24 owners (runs `ws13q-ci-*`). Rows outside it that earlier steps of
    the plan ran in this worktree and that no run above holds: 45 of 14
    owners (runs `wsv-ci-*`). All passed.
  - Among those 45, Recovery's row that restores a backup and reopens a
    deck, which WS-0 left to this step. It is the row of K-61. Its deck
    holds no chart, so the note of G-5 on a restored chart stays open
    (K-78).
  - AC-693, a typed key to its drawing: 25.3 ms at the median and
    26.4 ms at the 95th percentile, and the row passed (run
    `wsv-typing1`).
  Together 2,432 of the catalog's 3,121 rows passed on this code. Cached
  results count where the harness found nothing in a row's key changed.
  Not run: 606 rows that only `make ci` runs, 547 of them browser rows,
  and 83 rows that run only by name, the three release smokes among
  them. `make ci` and `make release-check` were not run as wholes.
  New here: K-78.
  Left beside the order: the small pieces and the maintainer's points of
  section 8.3.
  Committed the same day, at the maintainer's word ("Do step 1, then
  stop: Commit the tracker's closing record and fast-forward main to
  it"), in the commit that holds this entry: this one file, built on
  `main`'s tip for a fast-forward. One commit of another session reached
  `main` after `ebf8431dc`, so the runs above do not hold it.
  Checked with `make lint-markdown`.
- **2026-12-30, the release check, passed (after step 9).** At the
  maintainer's word ("Do step 1, then stop: Run make release-check on
  main's newest commit, once the computer is quiet"). It ran once, in the
  worktree with a clean tree, on `8bfda7936`, `main`'s newest commit. No
  other session's run was active when it began, and the host had been up
  for 19 hours.
  - `make release-check`: exit 0 in 523 s (run
    `rb-release-check-20261230a`). 27 units and 7 rows, all passed, and
    none came from the cache. All 40 cleanup steps completed.
  - The three smokes start the packaged image, against a limit of 600 s
    each: the package in 271 s, operational recovery in 317 s, the
    reference packs in 373 s.
  - It also passed the software inventory and the license report, the
    cryptographic policy, and the SeaweedFS gate and compatibility
    profile.
  This is the first whole release check since the image gained the five
  deck fonts, and since the server answers static files by digest and
  offers HTTP/2. It is also the first whole one to pass with the notices
  and the newer system packages: the one of 2026-12-27 had them, and two
  of its smokes reached their limit beside other sessions' runs.
  Another session ran `make ci` as a whole on `8a767cbd1` the same day
  (run `main-ci-1` in the main checkout): 547 units and 2,979 rows, all
  passed, by its record and the run's own summary. That commit holds all
  of this plan's code, and `8bfda7936` adds one document to it. So the
  606 rows that WS-V left to `make ci` have passed too.
  Not run on this commit: the rows that run only by name and that the
  release check does not select, the visual suite and the typing
  measurement among them; both last passed in WS-V. No browser but
  Chromium was tried.
  K-57 stays open, smaller. Nothing else is new here.
  The run still prints `[RECOVERY-FAIL]` for `ws10-affected-check1`, an
  earlier run of this worktree that a restart cut off. It stopped
  nothing; its folder waits with those of K-40.
  Committed the same day, at the maintainer's word ("Do step 1, then
  stop: Commit the tracker's release check record and fast-forward main
  to it"), in the commit that holds this entry: this one file, on
  `8bfda7936`.
  Checked with `make lint-markdown`.
- **2026-12-30, the restore row's deck gains the new content (K-78).** At
  the maintainer's word ("Add them"). Branch
  `rb-authoring-k78-restored-content`, cut at `709aea7c5` in the
  worktree. Two files changed:
  - `internal/testutil/recoverybrowsertest/deck_seed.go`: the deck has a
    second slide with a chart of bars and a line, a table of two columns
    and three rows, and a PowerShell code block. The first slide, with
    the marked screenshot, is as it was.
  - `apps/web/e2e/restore.spec.ts`: after the restore the row compares
    the whole document with the one that was sent, and checks that the
    builder draws the chart with its labels, the table's cells, and the
    code with its characters and colors. The row's PDF comparison was
    there and now covers both slides. Its title and its catalog entry
    did not change.
  The document is compared, not its digest, because of F-133.
  Planted faults. The restored database was changed after the restore,
  the row ran, and the files were put back:
  - The chart lost its line and its names, one table cell its text and
    the code its language, under an unchanged digest: the document, the
    chart, the table and the color checks each failed, and the new
    export failed (run `k78-fault-all`).
  - The code lost its language alone: the document and the color checks
    failed, and the new export (run `k78-fault-language`).
  - The same with a digest to match: the document, the color and the PDF
    checks failed (run `k78-fault-language-digest`).
  What this shows: the row notices such a loss. It shows no fault in a
  restore, and the unchanged row found none.
  Runs on the finished files, all passed:
  - The three browser rows of `restore.spec.ts`, this one among them
    (run `k78-z-recovery`). This row took 16 s beside four other lanes.
  - The fixture package's two rows and the admission row that K-61 names
    (run `k78-z-browser`).
  - `make test-slice AFFECTED=check` over the two files: 30 rows (run
    `k78-z-affected`).
  - `make lint` for `types`, `frontend`, `frontend-boundary`, `go` and
    `backend-boundary`.
  Not run: the other rows outside `make check` that
  `make test-affected TARGET=ci` lists for the two files, which are
  harness and architecture rows that do not run the changed code; and
  `make check` and `make ci`.
  New here: F-133.
  Committed the same day, at the maintainer's word ("K-78: commit the
  restore test change and its record on its branch in the worktree"), in
  one commit of the two files and this tracker: `7300d7950`.
  `main` was fast-forwarded to it the same day, at the maintainer's word
  ("K-78: fast-forward main to it, with no run active there"). `main`
  was still at `709aea7c5`, so there was no merge commit and nothing was
  rerun. Nothing was pending in the main checkout, and the landed files
  equal the commit's.
  These lines, and the two others on K-78 that said it was not on
  `main`, were corrected the same day in a commit of this file alone.
  Checked with `make lint-markdown`.
- **2026-12-30, diagram text is measured against what is behind it, and a
  Sankey's names are repaired (K-71).** At the maintainer's word ("Measure
  it", then "Repair it"). Branch `rb-authoring-k71-sankey-names`, cut at
  `a1ef8c6ae` in the worktree. The measurement ran in scratch and changed
  no file: 62 drawings of the ten types, among them each box shape of the
  pinned Mermaid without a color and in the five deck colors, every Gantt
  status, each kind of participant, and both state headers. For each
  text it compared the pixels of the letters with the pixels behind them.
  A thin line that crosses a letter was not counted, since the rule is on
  fills. Results: F-134 to F-137.
  Three files changed:
  - `packages/slide-kit/src/diagram.ts`: a Sankey's names go after its
    links before the conversion (D-105).
  - `packages/slide-kit/src/drawing.test.ts`: in the registered case that
    draws each allowed type, a check reads the ground of every text from
    pictures of the drawings. It holds each type's sample, a box of each
    shape the builder offers and an icon box of each deck color, and a
    Sankey whose links cross where names stand. No title and no catalog
    entry changed. The case takes 5 s where it took 2.
  - `packages/slide-kit/README.md`: both, in a few lines.
  Planted faults, each caught by the new check and by nothing before it in
  the case: the repair taken out; a Sankey without halos; navy boxes with
  dark text; a grey fill under dark text; and dark numbers on a sequence's
  grey circles.
  No reference image shows a Sankey, so none changed.
  Runs on the finished files, all passed:
  - `make test-slice AFFECTED=check` over the three files: 228 rows and
    the operations they need (run `k71-affected2`). The run before it
    failed in the type check alone: the test called `toSpliced`, which
    the compiler's target does not hold (run `k71-affected1`).
  - The two browser rows that draw a Sankey: the frame that draws each
    type, and the chart pages, whose PDF pages are compared with their
    slides (run `k71-browser1`). They ran before that one line of the
    test file changed; the product file is the same.
  - `make lint` for `types`, `frontend` and `frontend-boundary`.
  - The kit's drawing test alone, 17 of 17, with the repair; and again
    red without it.
  Not run: the other rows that `make test-affected TARGET=ci` lists for
  the three files outside `make check`; `make check` and `make ci`.
  New here: F-134 to F-137, D-105 and K-79.
  Committed the same day, at the maintainer's word ("K-71: commit the
  Sankey repair, its check and the record on its branch in the
  worktree"), in one commit of the three files and this tracker:
  `15f56da24`.
  Merged the same day, at the maintainer's word ("K-71: merge it with
  main's new commit in the worktree, rerun its tests, then move main").
  `main` had gained five commits of other sessions, on a graph's rows, a
  workbook image, three trackers and the deployment guide. The merge was
  made in the worktree at `d6671c23f`, had no conflict and shares no file
  with them. This tracker's three lines on the state of K-71 are its only
  other change.
  Runs on the merge as it was first made, at `f24598b55`, all passed:
  - `make test-slice AFFECTED=check` over the three files: 228 rows (run
    `k71-merge-affected`).
  - The two browser rows that draw a Sankey (run `k71-merge-browser`).
  `main` then gained two of the five commits, which change documents
  alone, and the merge was made again on them. The three files are the
  same, and nothing was rerun.
  Not run: `make check` and `make ci`, and what the other commits reach
  without the slide kit.
  Checked with `make lint-markdown`.
- **2026-12-30, the name of a Gantt marker is whole (F-137, of K-79).**
  At the maintainer's word ("Repair it"). Branch
  `rb-authoring-k79-gantt-marker`, cut at `ce4faefff` in the worktree.
  Three files changed:
  - `packages/slide-kit/src/diagram.ts`: the kit places the marker's name
    and the end of its line (D-106).
  - `packages/slide-kit/src/drawing.test.ts`: in the registered case that
    draws each allowed type, no text of any type may pass an edge of its
    drawing, and a marker's line crosses no text. The case gains a chart
    with markers on its first day, between two, and on its last. No title
    and no catalog entry changed.
  - `packages/slide-kit/README.md`: both, in a few lines.
  The check failed before the repair, on the sample's plain marker.
  Planted faults, each caught: the line too long; the name at its old
  depth; no anchor at the sides; none at the left side; and a middle
  anchor at the sides.
  No reference image shows a marker, so none changed.
  Runs on the finished files, all passed:
  - `make test-slice AFFECTED=check` over the three files: 228 rows (run
    `k79-affected1`).
  - The two browser rows that draw every type of diagram and the chart
    pages (run `k79-browser1`).
  - `make lint` for `types`, `frontend` and `frontend-boundary`.
  - The kit's drawing test alone, 17 of 17.
  Not run: the other rows that `make test-affected TARGET=ci` lists for
  the three files outside `make check`; `make check` and `make ci`.
  New here: F-138 and D-106.
  Committed on 2026-12-31 on that branch, the three files and this
  tracker together, at the maintainer's word: `6eceeef7a`.
- **2026-12-31, the Gantt marker repair is on `main` (K-79).** At the
  maintainer's word ("Yes, fast-forward main and correct the tracker's
  lines"). `main` had gained `74206ef3a`, which changes another plan's
  tracker only, so the repair was merged on top of it on the branch
  `rb-authoring-k79-merge` in the worktree, and `main` was fast-forwarded
  to that merge. The merge had no conflict. It also corrects this
  tracker's lines in 8.3, in K-79's row and in the entry above.
  No test was run again: the merge's files outside `docs/` are those of
  `6eceeef7a`, on which the runs above passed.
  Checked with `make lint-markdown`.
- **2026-12-31, `timeline TD` is drawn (F-136, of K-79).** At the
  maintainer's word ("Repair it"). Branch
  `rb-authoring-k79-timeline-td`, cut at `97801d69c` in the worktree.
  Three files changed:
  - `packages/slide-kit/src/diagram.ts`: the kit names the arrowhead and
    stacks the parts clear of each other (D-107).
  - `packages/slide-kit/src/drawing.test.ts`: the registered case that
    draws each allowed type gains a timeline from top to bottom, so its
    colors, its contrast, its edges and a second drawing are held as the
    others' are. New for it: no box covers another, a heading stands at
    least 30 px under what is above it, each event has its arrow, the
    axis starts under the title and ends inside the drawing, and the
    stated height is the view box's. No title and no catalog entry
    changed.
  - `packages/slide-kit/README.md`: the repair, in a few lines.
  The check failed before the repair, with `diagram_conversion_refused`.
  Ten planted faults, each caught: the arrowhead's name; no moves; no
  moves of periods; the smaller gap for headings; the axis inside the
  title; the axis at its old end; the old view box; the old height; both;
  and arrows left behind. The old view box passed an earlier form of the
  check, and no period in its sample had to move. The sample's first
  period then took a longer name, which shows both.
  Eleven timelines drawn in scratch space, with and without sections,
  had no box on another and no text cut off.
  Runs on the finished files:
  - `make test-slice AFFECTED=check` over the three files: 238 of 239
    rows passed in run `k79td-affected1`. The one that failed is
    Reporting's (F-139). It passed alone (`k79td-release-row1`), and the
    whole selection passed on the repeat (`k79td-affected2`), which
    reused the rows that had passed on the same files.
  - The two browser rows that draw every type of diagram and the chart
    pages (run `k79td-browser1`). Neither draws `timeline TD`.
  - `make lint` for `types`, `frontend` and `frontend-boundary`.
  - The kit's drawing test alone, 17 of 17.
  Not run: the other rows that `make test-affected TARGET=ci` lists for
  the three files outside `make check`; `make check` and `make ci`. No
  PDF of a `timeline TD` was exported.
  New here: F-139 and D-107.
  Committed the same day on that branch, the three files and this tracker
  together, at the maintainer's word: `18442aa0e`.
  Merged the same day, at the maintainer's word ("K-79: merge it with
  main's new commits in the worktree, correct the tracker, then move
  main"). `main` had gained `6548e02e3` and `4c8916738`, which change
  another plan's tracker only. The merge was made at `4c8916738` on the
  branch `rb-authoring-k79-timeline-merge` in the worktree and had no
  conflict. This tracker's three lines on the state of F-136 are its only
  other change. No test was run again: the files outside `docs/` are
  those of `18442aa0e`, on which the runs above passed.
  Checked with `make lint-markdown`.
- **2026-12-31, names of near Gantt markers stand apart (F-138, of
  K-79).** At the maintainer's word ("Repair it"). Branch
  `rb-authoring-k79-near-markers`, cut at `7bf39ad5e` in the worktree.
  Three files changed:
  - `packages/slide-kit/src/diagram.ts`: a name that would meet another
    goes one line lower, and the chart grows (D-108).
  - `packages/slide-kit/src/drawing.test.ts`: the registered case that
    draws each allowed type gains a chart of seven markers whose names
    meet: beside a long name on the first day and on the last, on
    neighboring days, and on one day. At five sizes of the slide no text
    of it meets another, and each name is on the first line with room. The
    chart of three markers that stand apart keeps them on one line. No
    title and no catalog entry changed.
  - `packages/slide-kit/README.md`: the repair, in a few words.
  The check failed before the repair and named six pairs of names.
  Eight planted faults, each caught: one line for all; a line for each;
  no growth of the chart; the wrong start of a name held at the last day;
  the wrong end of one held at the first; no room between names; half a
  line's height; and a stated height that stays.
  No reference image shows a marker, so none changed.
  Runs on the finished files, all passed:
  - `make test-slice AFFECTED=check` over the three files: 239 rows (run
    `k79nm-affected2`).
  - The two browser rows that draw every type of diagram and the chart
    pages (run `k79nm-browser2`). Neither draws two near markers.
  - `make lint` for `types`, `frontend` and `frontend-boundary`.
  - The kit's drawing test alone, 17 of 17.
  An earlier round (`k79nm-affected1`, `k79nm-browser1`) passed the same
  rows and failed the format check of `make lint CHECK=frontend` on two
  files. Only their layout changed after it.
  Not run: the other rows that `make test-affected TARGET=ci` lists for
  the three files outside `make check`; `make check` and `make ci`. No
  PDF of near markers was exported.
  New here: D-108.
  Committed the same day on that branch, the three files and this tracker
  together, at the maintainer's word: `11ca0b75a`. Merged into `main` the
  same day, at the maintainer's word. `main` had gained one commit,
  `0936b0e8f`, that changes only documents of another plan, so no test ran
  again. The three files are the tested ones. This merge also corrects the
  tracker's lines.
- **2026-12-31, labels of typed shapes can be read (F-135, of K-79), and
  K-69 is closed.** At the maintainer's word ("Yes, Repair the white labels
  that disappear on some hand-typed shapes"). Branch
  `rb-authoring-k79-navy-labels`, cut at `038b265b2` in the worktree.
  Three files changed:
  - `packages/slide-kit/src/diagram.ts`: the drawing step sets the labels
    of `cloud`, `bang` and the comment shapes, and the prompt of a
    `console` (D-109).
  - `packages/slide-kit/src/drawing.test.ts`: the registered case that
    draws each allowed type gains a flowchart of these shapes in navy, one
    comment in a navy group, one in a light group, a console without a
    color, and a comment with a text color of its own. It holds 4.5:1 for
    each text, each label inside its cloud or bang, the drawing's margins
    of 8 px, and the color of every text. No title and no catalog entry
    changed.
  - `packages/slide-kit/README.md`: the repair, in a few words.
  Measured in scratch over all 53 shapes, without a color and in the five
  of the palette: 12 of 834 words fell short of 4.5:1 before, all in navy,
  and none after. Of 80 sample drawings of every type, the 13 that hold a
  cloud, a bang or a navy comment changed, and 67 are the same to the byte.
  The check failed before the repair. Ten planted faults, each caught: no
  label moved; only the bang's; the prompt left grey; every group taken as
  dark; no group taken as dark; an analyst's own color replaced; one part
  of a label colored; and the drawing's side, its width, or its stated
  width left as they were. The last three passed the first form of the
  check, whose bang had a label too short to leave the drawing's side. A
  longer label was added.
  No reference image shows these shapes, so none changed.
  Runs on the finished files, all passed:
  - `make test-slice AFFECTED=check` over the three files: 239 rows (run
    `k79nl-affected1`).
  - The two browser rows that draw every type of diagram and the chart
    pages (run `k79nl-browser1`). Neither draws these shapes.
  - `make lint` for `types`, `frontend` and `frontend-boundary`.
  - The kit's drawing test alone, 17 of 17.
  Not run: the other rows that `make test-affected TARGET=ci` lists for
  the three files outside `make check`; `make check` and `make ci`. No
  PDF of these shapes was exported.
  K-69: read on `main`, both waits of `deck/OpenDeck.test.tsx` now wait for
  the number of blocks (`0794a4596`, another session's).
  New here: D-109.
  Committed the same day on that branch, the three files and this tracker
  together, at the maintainer's word: `c0881686b`. On `main` since the same
  day, at the maintainer's word, by a fast-forward. No test ran again: the
  three files are the tested ones. The commit after it corrects the
  tracker's lines. K-79 is closed.
- **2026-12-31, K-68 is examined and closed.** At the maintainer's word
  ("Look into it", then "Close it"). The packaging task's list of files
  leaves the contract deck out, and nothing goes wrong by it: the list
  decides no run and no cache. No code changed. F-140 has what was read,
  planned and tried; the tries were in memory, and no test ran.
  New here: F-140, D-110.
  Committed the same day on `rb-authoring-k68-record`, cut at `753c37df9`,
  this tracker alone, and on `main` by a fast-forward, at the maintainer's
  word.
- **2026-12-31, F-133 is examined and AL-16 drafted.** At the
  maintainer's word ("Look into it", then "Draft it"). The draft has the
  server refuse to give out a deck whose stored document does not match
  its stored digest (section 7.20). While drafting it, a second way was
  found: a check in the database that refuses the change itself (F-141).
  Q-18 puts both to the maintainer. No specification file, code or
  schema changed, and no row ran but the throwaway test of F-133.
  New here: F-141, Q-18, AL-16.
  Committed together with WS-21, below.
- **2026-12-31, WS-21, the database holds a deck's digest.** At the
  maintainer's word ("Build the check"). Built in the worktree on
  `rb-authoring-ws21-deck-digest`, cut at `0e750373c`.
  - Migration 65, `00065_report_composition_document_digest.sql`: the
    check `report_compositions_document_digest_ck`. Its way back drops
    it. Allocated to `reportcomposition`; two generated manifests follow.
  - `store_mutations.go`: a create or a save that this check refuses
    answers as REQ-RC-042's mismatch, as before.
  - `TestCompositionSaveVerifiesPersistedDocument_Integration`: changing
    the stored bytes alone and the digest alone by SQL is refused, and an
    alteration that sets both together still fails a create, a save and a
    rename. It failed on the old schema: the bytes were changed without an
    error.
  - Four planted faults, each caught: the server's reading of the refusal
    removed; its comparison after the write removed; a check that compares
    lengths only; a way back that leaves the check.
  Run on the final files, all passed: the 17 server rows of this owner;
  four builder browser rows (export, merge, lost connection, retained
  exports); the 50 server rows of `module.recovery` and its browser row
  that restores a deck; `app.migrate`; `make lint` for `go` and
  `backend-boundary`; `make source-check CHECK=schema`; `make
  migration-drift`; `make harness-contract SUITE=contract`. Run before the
  last edit of `store_mutations.go`, which these do not read:
  `module.database_migrations` and `platform.postgres` whole, `make lint
  CHECK=scripts` and `make source-check CHECK=generated`.
  Not run: the rest of the 1,062 rows that a new migration selects in
  `make check`, because no other table or code changed; `make check` and
  `make ci`.
  New here: D-111, WS-21.
  Committed the same day on that branch, the six files and this tracker
  together, at the maintainer's word: `830799245`. On `main` since the
  same day, at the maintainer's word, by a merge at `760560742`, which
  had raised the memory claim of the shared test database. Run again on
  the merged tree with the cache off, all passed: the 17 server rows of
  this owner and `module.database_migrations` whole; and `make
  source-check` for `schema` and `generated`.
- **2026-12-31, `make check` as a whole passed on `main`.** At the
  maintainer's word ("Run make check", then "Record it"). Run once in the
  worktree at `79cee451b`, `main`'s newest commit then: 2,138 rows, all
  passed, in 512 seconds (run `ws21-check1`). Of its 409 units 292 ran
  and 117 were answered from the cache. Another session ran one stress
  run on the host. It covers the four repairs of K-79, the repair of
  K-71 and WS-21, for which the entries above say that this plan had not
  run it.
  Not run: `make ci`, which holds most of the builder's browser rows.
  Committed the same day, this tracker alone, and merged into `main`, at
  the maintainer's word. `main` had gained one commit by then
  (`2331ac506`, Network Flow's), which this run does not cover.
- **2026-12-31, AL-17 drafted: one permissive layout.** At the
  maintainer's word ("Draft it"), with better drawing added to it while
  it was written. Section 7.21 holds the unit in two parts, and Q-19 asks
  for its adoption. New here: F-142 to F-144, D-112, Q-19, Q-20, AL-17,
  WS-22 and K-80.
  The comparison ran in scratch. No specification file, code or test
  changed, and nothing was adopted or built.
  Drafted in the worktree on `rb-authoring-al17-dagre`, cut at
  `dea6cb00f`, this tracker alone.
  Checked: the 11 quotes in section 7.21 each occur once, in the two
  specifications or in AL-17a's own text; the new names are free in the
  adopted text; and `make lint-markdown` passes with no finding.
- **2026-12-31, AL-17 adopted in both parts.** At the maintainer's word
  ("Adopt both"). Applied in the worktree and not in the main checkout,
  so that no uncommitted specification file stands in another session's
  way there. Changed: Report Composition (2.15.0), Reporting (2.0.3) and
  Appendix J, with a record, a ledger row and the amendment noted in the
  row of FU-3. A script replayed the draft's own blocks on the old
  paragraphs and found the applied words equal, but for the two
  sentences that section 7.21 names. `make lint-markdown` passes and
  counts 1649 requirements, 720 criteria and 11724 pairs with no finding,
  as before.
  No code, test, contract or generated file changed. Until WS-22 is
  built the product is behind the text: it draws with ELK and ships
  `elkjs`. Q-20 is open and holds nothing.
  Committed on `main` the same day, at the maintainer's word ("Commit the
  adopted AL-17 text with its record and the tracker"), the four files in
  one commit with this entry. Next: WS-22.
- **2026-12-31, WS-22 built: one permissive layout, and lines that run
  around boxes.** At the maintainer's word ("WS-22: build the dagre
  layout, its line rules and the removal of elkjs in the worktree").
  Built in the worktree on `rb-authoring-ws22-dagre`, cut at `5be26fcff`,
  and committed there the same day, at the maintainer's word, in one
  commit with this entry (`9e45b686f`). New here: F-145 to F-150 and D-113
  to D-115. It closes K-9 and repairs part of K-80.
  - Built twice. The maintainer looked at the first form's drafted map,
    saw half of it off the slide, and asked for dagre's own features and
    for structure over patches. The second form replaced it (D-113,
    D-115).
  - The slide kit: `layout.ts` arranges with dagre and places,
    `layout-lines.ts` leads the lines dagre cannot, `layout-data.ts` and
    `arrow-routes.ts` hold what both work on. Both profiles name the
    layout.
  - The hosts: the builder's diagram frame, the deck export, and both
    forms of generated flowcharts register it. The three in the renderer
    share the new `mermaid-build.ts`.
  - ELK: the override, the patch of two chunks and of Mermaid's own list,
    the lockfile, and the producer's new `elk.mjs` with its test.
  - Tests: RC-FIX-137 and RC-FIX-136 in the kit's drawing tests, six
    layout tests, the six-box flowchart in the tests of each renderer
    host, a tall drawing on a slide, the drafted map's foot in its browser
    row, and the notices test, which now asserts that the web client names
    and holds no `elkjs`.
  - Nineteen faults planted in the final code, each caught by a test.
  - Passed on the final code: the 82 units of `make check` that the change
    reaches (run `20270101T022741Z-p1693286`, the renderer built anew in
    it); the builder's 32 browser and accessibility rows, which only `make
    ci` holds (`20270101T023210Z-p1750188` and `20270101T023210Z-p1750187`);
    `make source-check CHECK=generated`; the types and frontend lints; the
    scripts lint before the last edits, which touched no script; and `make
    frontend-fallow-static`.
  - The captures. Trigger: the adopted AL-17. An ordinary run first
    (`20270101T023821Z-p1809505`) failed on nine goldens, all of the
    report builder. Each was looked at beside the old one: only diagrams
    and their thumbnails changed, by the closer boxes and the new map.
    `make browser-e2e-visual-update` (run `20270101T024203Z-p1847511`)
    replaced those nine, pixel for pixel as looked at, and their entries
    in the golden manifest. Two ordinary passes followed
    (`20270101T024457Z-p1872619` and `20270101T024748Z-p1894123`), all 279
    captures in each. Viewport, zoom, masks, scrolling and the area of
    each capture did not change.
    - Files, all `report-builder-…-linux.png`: `open-deck`,
      `diagram-drawer`, `drawing`, `incident-panel`, `image-marks`,
      `symbols`, `drafted-map`, `covered-table`, `replaced-file`.
    - Rows, all `module.reportcomposition.visual.…`:
      `capture_report_builder_deck_list_open_deck_and_d_64c3e50c5b` (the
      first five files),
      `capture_a_slide_of_symbols_emoji_and_characters_c681862390`,
      `builder_drafted_map`, `builder_covered_table` and
      `builder_replaced_file`.
    - Fixtures, all `visual.fixture.…`:
      `report_builder_workspace_states`, `report_builder_drafted_map`,
      `report_builder_covered_table` and `report_builder_replaced_file`.
      The symbols capture is in no registered fixture.
  - Not run: `make check`, `make ci` and `make release-check` as a whole.
- **2026-12-31, WS-22 merged into `main`.** At the maintainer's word
  ("WS-22: fast-forward main to it, with no run active there, and correct
  the tracker's lines"). `main` had gained three commits of another
  session since WS-22 was cut (`f13ece8aa`, the second single-baseline
  iteration), so it could not fast-forward to `9e45b686f`. The merge was
  made in the worktree at `main`'s tip, and `main` fast-forwards to it.
  - One file conflicted, the generated render index. It was taken from
    `main` and regenerated with `make generate`; it differs from `main`'s
    by one input hash and its digest. No file under `apps/`, `packages/`
    or `fixtures/` was changed by `main`'s three commits.
  - On the merged tree these passed: lint of types and frontend, the
    generated-file check, the 82 affected units of `make check` (run
    `20270101T030113Z-p1968821`) and the builder's 32 browser and
    accessibility rows (runs `20270101T030113Z-p1968825` and
    `20270101T030113Z-p1968826`).
  - Not run on the merged tree: the visual suite, whose inputs in the web
    client and the slide kit are those of the two clean passes above, and
    `make check`, `make ci` and `make release-check` as a whole.
- **2026-12-31, WS-23 built: no `lightningcss` in the renderer.** At the
  maintainer's word ("Yes", to "Take lightningcss out of the PDF renderer,
  in the worktree?"). Built in the worktree on
  `rb-authoring-ws23-renderer-licenses`, cut at `341a252b0`, and committed
  there at the maintainer's word, in one commit with this entry
  (`4b96324cc`). New here: F-151, D-116 and WS-23; Q-20 is answered in part.
  - Changed: `pnpm-workspace.yaml` (two overrides), `pnpm-lock.yaml`
    through `make frontend-lockfile-update` (the 12 packages of
    `lightningcss` 1.33.0 leave, none comes), the renderer's producer,
    which takes the overrides from the lockfile, and the installed license
    test in `slidev.test.ts`.
  - The license test was written first. On the renderer as it was it named
    `lightningcss` and its binary and nothing else; on the rebuilt one it
    passes.
  - Passed: the six renderer rows of `module.reporting`, with the export
    in the installed sandbox (run `20270101T040628Z-p2511573`); the five
    of `module.reportcomposition` (run `20270101T040826Z-p2532086`); the
    82 affected units of `make check` (run `20270101T040826Z-p2532085`);
    nine browser rows that export PDFs from the builder (run
    `20270101T041311Z-p2607302`); lint of types, frontend and scripts, and
    the generated-file check.
  - Not run: the release image and its smokes, the other browser rows the
    lockfile reaches, and `make check`, `make ci` and `make release-check`
    as a whole.
- **2026-12-31, WS-23 merged into `main`.** At the maintainer's word
  ("Merge the lightningcss removal into main"). `main` had gained four
  commits of another session since WS-23 was cut (`cba88008b`, the split
  of an accessibility test), so the merge was made in the worktree at
  `main`'s tip, and `main` fast-forwards to it. Nothing conflicted and no
  file was changed on both sides.
  - On the merged tree these passed: the 82 affected units of `make
    check` (run `20270101T042127Z-p2731526`), the generated-file check,
    and the renderer rows of `module.reporting` and
    `module.reportcomposition` (runs `20270101T042127Z-p2731525` and
    `20270101T042132Z-p2732820`). The merge changed no input of the
    renderer rows, so they were answered from the cache.
  - Not run: the release image and its smokes, and `make check`, `make
    ci` and `make release-check` as a whole.
- **2027-01-01, `main` pushed and Q-20 answered.** `main` went to the
  origin at `6f5b33af6` at the maintainer's word ("Push main"). Another
  session's `release-check` had passed on `68cd86947`, WS-23's merge (run
  `20270101T051552Z-p3180385`, in that session's tracker), which covers
  the release image WS-23 had not run. Then "Include them" answered Q-20.
  New here: F-152, F-153, D-117 and Q-21. Read only: no source, no
  specification and no package changed, and no engine was tried.
- **2027-01-01, AL-18 drafted.** At the maintainer's word ("Yes, draft the
  specification change for making PDFs without Chromium"). Section 7.22
  is new, with F-154 to F-156, D-118, Q-22, Q-23, WS-24 and K-81 to K-83.
  - The trial ran in scratch space. No source, specification or package
    of the project changed, and nothing was built.
  - Every `Now` and `After` quote of the section was taken from the
    specification files by a script that stops unless the words stand
    there exactly once.
  - Not tried: a template's own fonts, colors and logo, images in a
    report, a slide with covered screenshots, Node without the C library,
    and a sandbox without `bubblewrap`.
- **2027-01-01, AL-18 adopted in both parts.** At the maintainer's word
  ("Yes adopt both parts of AL-18"). Applied in the main checkout, which
  was clean: Report Composition (2.16.0), Reporting (2.1.0), Core 04, the Testing Harness NLSpec and
  Appendix J, with a record, a ledger row, and the amendment noted in the
  rows of SU-1 to SU-11 and SU-13 and of AL-1b.
  - A script took the words from section 7.22, found every quote in the
    files exactly once, and proved each change by undoing it: with all of
    them undone, the four files hold their old words again.
  - The recheck found five places the draft had missed and one it should
    not have named (D-119, section 7.22).
  - `make lint-markdown` passes in the main checkout and counts 1659
    requirements, 727 criteria and 11742 pairs with no finding, as before.
    Appendix F did not change.
  - No code, test, contract or generated file changed, and no package was
    added.
  - Committed on `main` the same day, at the maintainer's word ("Yes commit
    the adopted AL-18 text and the tracker, and fast-forward main to that
    commit"), the five files in one commit with this tracker. Next: the
    packages of Q-22, then WS-24.
