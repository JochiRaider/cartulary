# Network Flow graph drawing tracker

Plan written 2026-12-27 on `main` at `c3e983a8f`, before anything in it
was built, adopted or measured. The paragraphs below say what has been
done since.

The maintainer asked for it on 2026-12-27 ("Draft the plan"). It follows two
pieces of work of the same day: a read-only investigation, which found that
Network Analysis computes a graph and shows it only as two tables, and a
library survey, which recommended Sigma.js with Graphology.

This tracker plans a node-and-edge drawing of a Network Flow graph result in
the Network Analysis workspace. Three terms are used throughout:

- The **drawing** is the picture of one graph result on one canvas: a shape
  for each vertex and a line for each connection.
- The **lists** are the Vertices and Edges tables that the Graph view shows
  today.
- A **mark** is anything drawn on the canvas: a vertex's shape, a line, an
  arrowhead or a label.

The drawing is a second presentation of the result the lists already show.
It asks the server for nothing new, stores nothing and adds no route, so the
first version is browser work only. It is designed for a result at the
default caps of 5,000 vertices and 10,000 edges.

Decided on 2026-12-27: Q-1 to Q-8 of section 6. The maintainer answered
Q-2 (analysts' browsers have graphics acceleration, so the plan stays on
Sigma) and then took the recommendations for Q-1 and Q-3 to Q-7. Q-8,
which the proofs raised the same day, was answered the same day: form B.

The proofs of WS-0 ran on 2026-12-27 on the maintainer's word (section
8.2). The harness's browser draws, the packages build and behave as
planned, and section 8.3 lists what the results change.

Adopted on 2026-12-27: units GD-1 and GD-2 of section 7, as Network Flow
11.4.0 and Design 0.20.0, on the maintainer's "Adopt both". The adopted
documents now govern; section 7 keeps the units as the record of what was
offered.

Built on 2026-12-27 and landed on 2026-12-28 on the maintainer's word:
WS-1, the drawing of an exploration result (section 8.4), as commit
`b3cce9846` on the main line.

Built and landed on 2026-12-28 on the maintainer's word: the remainder of
WS-3, WS-6, and the repair of a WS-1 browser row that failed in some runs
(section 8.5), as commit `d2a394a3c` on the main line.

Built and landed on 2026-12-28 on the maintainer's word: WS-2, what the
marks say (section 8.6), as commit `c6d2a6e34` on the main line. Its
labels follow the rule of unit GD-4 (section 7.4).

Adopted on 2026-12-28: unit GD-4, as Design 0.23.0, on the maintainer's
instruction, which answers Q-11 with form A.

Built and landed on 2026-12-28 on the maintainer's word: WS-4, the
drawing of a saved graph result (section 8.7), as commit `394d40aa2` on
the main line.

Built, run and landed on 2026-12-28 on the maintainer's word: WS-5, the
proof at the caps (section 8.8), as commit `06ecfb6c6` on the main line.
It is two measurement rows and no product source. On this host the
server answers a graph at the caps over 400,000 rows in 5.6 s, and the
Graph view shows the finished drawing of such a result 5.9 s after the
press, drawn in software.

Adopted on 2026-12-28: unit GD-5, as Design 0.25.0 with `D-AC-117`, on
the maintainer's answers to Q-10 and Q-13 and their "Adopt GD-5
(Recommended)" (section 7.5).

Built and landed on 2026-12-29: WS-7, room for the Graph view and the
saved result viewer, as `90e312b81` (section 8.9). The maintainer asked
during the build for fewer rows above the drawing, and the build merges
them. At 1280 by 720 a drawing's region is 468 px tall in the Graph view
and 420 in the viewer, where 120 and 123 px were in view.

Closed on 2026-12-29: WS-V, the closing validation (section 8.10), on
the main line's `90e312b81`. Every row of `ci` that the plan's six
commits reach has run there and passes, one `make check` passes, and the
ten Network Analysis goldens are pixel for pixel what the product draws.
Every workstream of section 8 is done.

Committed on 2026-12-29 on the maintainer's word ("Commit the plans
adopt text and tracker"): the adopted text of GD-1, GD-2, GD-4 and GD-5,
its Appendix J records and this tracker, in the commit that adds this
file. Another plan's units, adopted into Design between this plan's
as 0.21.0, 0.22.0 and 0.24.0, were committed later the same day as
`3c93b9580`.

Remaining work, set out on 2026-12-29 at the maintainer's request for
another thread to take up: section 8.11. It makes a workstream of every
open item below (WS-8 to WS-16, and a closing WS-V2), names the decision
each waits on and says how to start. Gaps G-14 to G-19 of section 5 are
new with it. Taken up the same day by the session that built the plan,
in the worktree `nf-graph-ws1`: the maintainer answered Q-12, Q-14, Q-15
and Q-16 (section 6), WS-13 is built and landed (section 8.12), and the
Design units that WS-8 to WS-10 build are adopted.

Adopted on 2026-12-29: units GD-6, GD-7 and GD-8, as Design 0.28.0 with
`D-AC-118` to `D-AC-120`, on the maintainer's "Adopt GD-6, GD-7 and GD-8
into Design" (sections 7.6 to 7.8). GD-6 was corrected first, by their
answer. GD-6 is built by WS-8 and landed (section 8.13). GD-7 is built by
WS-9 and landed (section 8.14). GD-8 is built by WS-10 and landed
(section 8.15).

Closed on 2026-12-31: WS-V2, the closing validation of WS-8 to WS-16
(section 8.21), on the main line's `97801d69c`. Every row of `ci` that
the work reaches has run there and passes, and so does one `make check`.

Decided on 2026-12-31: WS-15 is not built. WS-16's first item has run in
the maintainer's own browser (section 8.20). A drawing at the caps moves
and zooms there at 57 to 60 pictures a second, and a selection is drawn
within 73 to 130 ms, so fewer pictures would save at most about 50 ms.
With that no workstream of section 8 was left to do.

Planned on 2026-12-31, at the maintainer's request: the remediation of the
faults that the work above found and left, G-20 to G-24, and of two more
that the planning found, G-25 and G-26. Section 8.22 has the plan, WS-17
to WS-24 and a closing WS-V3. WS-17, its baseline and probes, ran the same
day (section 8.23): every cause is confirmed, Q-20 has its figures, and one
more gap was found, G-27. WS-18 followed: the maintainer answered Q-20 to
Q-22 and adopted GD-9 to GD-12, as Network Flow 11.6.0 and Design 0.30.0
(sections 7.9 to 7.12). WS-24 is built and landed (section 8.24): it
repairs G-21 and G-27, and found G-28. WS-19 and WS-20 are built and landed
together (sections 8.25 and 8.26): they repair G-20 and G-25, and found
G-29. WS-21 is built and landed (section 8.27): it repairs G-24. WS-22 is
built and landed (section 8.28): it repairs G-23 and G-26. WS-23 is built
and landed (section 8.29): it repairs G-22, and found G-30, which is
repaired and landed too (section 8.30). WS-V3 closed the plan on 2027-01-01 (section
8.31): all of it passed. With that no workstream of section 8 was left.

Planned on 2027-01-01, at the maintainer's request: what the work above
found and left, G-28, G-29 and two tests that can fail by their own timing,
which are now G-31 and G-32. Section 8.32 has the plan, WS-25 to WS-29 and a
closing WS-V4. WS-25 is built and landed (section 8.33): it repairs G-31 and
G-32, and found G-33, a product fault of the Timeline, which it repairs too.
WS-26 is built and landed (section 8.34): it repairs G-28. WS-27 followed
(section 8.35): the maintainer answered Q-23 with form A and adopted GD-13
into the Core. WS-28, WS-29 and WS-V4 are not built.

Open:

- WS-28 and WS-29, which build the repair of G-29, and the closing WS-V4
  (section 8.32). No decision is left before them but the reading of the error
  texts, which WS-28 puts to the maintainer before it uses them.
- WS-7's readings and choices (section 8.9), any of which the maintainer
  may overturn. The first of them changes the rows view and the rejected
  view as well as the Graph view.
- The readings and choices of the merge of rows that Q-19 decided
  (section 8.18), which the maintainer may overturn.
- WS-22's three choices (section 8.28), which the maintainer may overturn.
- WS-23's two readings (section 8.29), which the maintainer may overturn.
- WS-21's choices (section 8.27), which the maintainer may overturn.
- WS-20's two choices (section 8.26), which the maintainer may overturn.
- WS-24's choices of where a loop lies (section 8.24), which the
  maintainer may overturn.
- WS-9's three readings of GD-7, which the maintainer may overturn
  (section 8.14).
- WS-10's five readings of GD-8, which the maintainer may overturn
  (section 8.15).
- WS-4's six readings of the adopted text (section 8.7), any of which
  the maintainer may overturn.

Section 3 records what was read and how. Section 4 holds the findings and
section 5 one entry per gap, each with its remediation, the areas it
changes, the rationale, the long-term benefit, the compatibility and
migration impact, the risk of leaving it, and the criteria that prove it
done. Section 6 holds the decisions, section 7 the specification units,
section 8 the workstreams, and sections 9 and 10 the risks and the items
considered and not planned. Section 11 is the ledger.

## 1. Scope

In scope, in the order of work:

1. **G-1. The drawing.** The Graph view has no picture of the graph.
2. **G-2. Layout.** Nothing computes where a vertex goes.
3. **G-3. Selection in step with the lists.** A press on a mark has to reach
   the contributor drawer the way a list's Select button does.
4. **G-4. What the marks say.** Size, width, arrowheads and labels, inside
   the colors Design allows.
5. **G-5. Where no drawing is shown.** A browser without WebGL 2, a lost
   graphics context and a result too large to draw.
6. **G-6. Keyboard, assistive technology and motion.** The library supplies
   none of the three.
7. **G-7. Time buckets.** A vertex has to stay in place from bucket to
   bucket.
8. **G-8. Saved graph results.** The saved result viewer shows lists only.
9. **G-9. Notices for a worker bundle.** A package bundled only into a
   worker is outside the notices text today.
10. **G-10. Proof.** Tests, a measurement at the caps and, if the picture is
    stable, a visual capture.
11. **G-11. Example row references.** The Graph view asks for them and
    shows none, and they are about half of a large response.

Three packages are added, all MIT: `sigma` 4.1.4, `graphology` 0.26.0 and
`graphology-layout-forceatlas2` 0.10.1. One types package is named with
them, and two more packages arrive with them (section 3.2).

Out of scope:

- **A graph over the result caps.** A query whose result exceeds 5,000
  vertices or 10,000 edges fails with no partial graph (NLSpec §14.4), so
  there is nothing to draw. Reducing such a graph (the busiest endpoints,
  grouping by subnet, a least edge count) is server behavior with new
  request members, which Table 1-A makes a new contract major. It needs its
  own plan.
- **The server's cost per query.** Each graph query reads every column of
  every row of the selected tables and filters in Go. That bounds how soon a
  result arrives, not how it is drawn. WS-5 measured it (section 8.8).
  G-13 holds a remedy, and Q-16 asks whether it comes into scope.
- **A measured 400,000-row graph query against PostgreSQL.** Out of scope
  when the plan was written, and on hold from 2026-12-27. The
  maintainer's instruction for WS-5 on 2026-12-28 asked for it, and
  section 8.8 has it.
- **A drawing in a report or a deck.** Design §16.3 lists saved graph
  insertion as future work.
- Every item of section 10.

## 2. Authority and working rules

- Adopted NLSpecs govern ([Core 00 precedence](../spec/00_document_set_status_and_precedence.md)).
  Adopted text changes only when the maintainer adopts a unit by name. An
  adoption is recorded in Appendix J (§J.1 paragraph, §J.2 row) and in
  section 11.
- Units are named GD-n. Network Flow is an adopted subsystem NLSpec, so its
  proposed text stays in this tracker until adopted. The Design part stays
  here too while other sessions edit Design.
- Before a unit is offered, every requirement it cites is read whole with
  its criteria. A Design draft is checked against Design §2.1's excluded
  words, §12.1's variant matrix, §14.2 and §14.3.
- No migration and no schema change is planned. If a workstream finds it
  needs one, it stops and asks.
- A dependency is added with an exact version in `apps/web/package.json`,
  and the lockfile is regenerated with `make frontend-lockfile-update`.
  `pnpm-lock.yaml` is never edited by hand.
- Never hand-edit generated outputs. Update the authored inputs and run
  `make generate`.
- Tests never read `docs/`.
- Each workstream runs the smallest rows that cover it, found with
  `make task-guide OWNER=module.networkflow`, and proves each new test with
  a mutation run. One `make check` closes the effort (WS-V).
- A new Vitest title runs only once the catalog lists it. A change to
  `tools/frontend_import_boundaries.json` is followed by
  `make source-check CHECK=schema`.
- A workstream that changes how the Graph view is drawn takes the visual
  baseline first, including the explicit-only rows, and refreshes goldens
  under the [maintenance guide](../guides/cartulary_visual_golden_maintenance.md).
- A change to how the harness launches its browser is harness work: the
  owning clause of the Testing Harness NLSpec is quoted before it is
  proposed (GD-3).
- No source edits while a harness run is in flight. Other sessions share the
  host, so check for their runs before timing anything, and never stop a run
  this work did not start.
- Nothing is committed or pushed unless the maintainer asks.
- **Update this tracker after completing each workstream and before starting
  the next.** Record the status (TODO, DOING, BLOCKED, DONE, DROPPED), the
  checks run and their results, and any decision taken.
- If the code contradicts this file, trust the code and correct this file.

Identifiers: findings F-n, gaps G-n, decisions Q-n, decisions settled by
recommendation D-n, specification units GD-n, workstreams WS-n, risks K-n.

## 3. Baseline and method

### 3.1 Method

The baseline was read on 2026-12-27 from the working tree, most of it at
`afffefe8c`. One commit followed, `c3e983a8f`, and it touches none of the
files named below. Nothing was built, run or installed. Five kinds of
statement are kept apart:

- **Read** means the code or the adopted text was read at the place named.
- **Registry** means it was read on 2026-12-27 from the npm registry's
  record of the package, or from the package's published files, downloaded
  to a scratch folder, unpacked and not run. Each downloaded file's SHA-1
  matched the registry's record.
- **Web** means a public page said it and this session did not test it.
- **Estimate** means arithmetic on figures that were read. It is not a
  measurement.
- **Not measured** marks a figure that WS-0 has to take.

### 3.2 Facts

| Subject | Fact | Kind | Where |
| --- | --- | --- | --- |
| Specifications | Network Flow NLSpec 11.3.0, contract major 11. Design 0.19.1. | Read | Front matter of each |
| Graph view | It renders a Vertices table and an Edges table, each paged, a time-bucket navigation and a contributors region. It holds no canvas and no SVG. | Read | `apps/web/src/networkFlow/NetworkFlowExplorationPanel.tsx:344`, `:397`, `:475` |
| History | No commit ever added drawing code under `apps/web/src/networkFlow`. | Read | `git log -G` for canvas, SVG and layout library names |
| Exploration model | One index per accepted result holds its vertices and edges, a map of each by identifier, the time buckets and one object set per bucket. | Read | `networkFlowExplorationNavigation.ts:28-38` |
| Mounted bound | The lists mount at most 500 vertices and 1,000 edges at once. | Read | `networkFlowExplorationNavigation.ts:10-11`, NF-REQ-170e, NF-REQ-199, NF-AC-120 |
| Selection | Selection is a graph selector held in the navigation state. A list's Select button dispatches a `select` action with it. `Reveal selected object` moves the lists to it. | Read | `networkFlowExplorationNavigation.ts:87`, `NetworkFlowExplorationPanel.tsx:512` |
| Counts | A vertex and an edge each carry `flow_row_count`. | Read | `NetworkFlowExplorationPanel.tsx:374`, `:449` |
| Edge identity | An edge is one combination of direction kind, counter semantics, the two endpoint addresses, the second endpoint's port and the protocol. Two endpoints are therefore joined by one edge per port and protocol. | Read | `internal/modules/networkflow/edge_semantics.go` |
| Result caps | 5,000 vertices and 10,000 edges by default; a deployment may raise them to 100,000 and 250,000. At most 256 time buckets. A result over a cap is an error with no partial graph. | Read | NLSpec Table 20-A and §14.4, `contracts/network-flow/resource-limits.v2.json` |
| Request | The Graph view always sends `include_example_row_refs: true`. No file under `apps/web/src` reads `example_row_refs` outside tests, generated code and one measurement fixture. | Read | `useNetworkFlowGraphController.ts:332`, `git grep` |
| Digest | The aggregation object, `include_example_row_refs` included, is part of the graph query digest. | Read | NF-REQ-047 |
| Response size | From one fixture transcript: about 1,300 bytes for a vertex with its selector, about 2,300 for an edge with its annotation, about 270 for an example reference. At the default caps that is roughly 55 MB, of which roughly 27 MB is example references. | Estimate | `fixtures/network-flow/NF-FIX-006-cross-table-graph/transcripts/` |
| Read bound | The browser gives an unsaved graph read 30 seconds. | Read | `apps/web/src/services/asyncObservation.ts`, `boundedRead` |
| Layout state | Graph layout positions are not identity, are not stored with a table and are not part of the source snapshot digest. | Read | NF-REQ-052, NF-REQ-068, NF-REQ-047b, NF-REQ-168 |
| Grid adapter | Graph visualization stays Network Flow's own and is not compiled through the grid adapter. | Read | NF-REQ-054d |
| Design direction | §13.1 names a "graph canvas" among the workspace's parts. It forbids a color scale of Network Flow's own and requires a cue other than color for each state. | Read | Design §13.1 |
| Third-party color | A color from a third-party component's default theme must not reach a rendered surface. | Read | Design §6.1 |
| Direction | A connection of unknown direction is shown with neutral endpoint labels and no arrow. | Read | Design, "Orientation-aware Network Analysis" |
| Accessibility | Every pointer action needs a keyboard path. State needs a cue other than color. Text needs 4.5:1 and non-text state 3:1. Reduced motion follows §6.3. | Read | Design §14.1, §6.3 |
| Token values | The generated token module holds each token's resolved value by variable name. A lint rule refuses a raw color literal in runtime UI code. | Read | `packages/ui-contracts/src/designTokens.ts`, rule `frontend-runtime-raw-design-color-literals` |
| Import rules | A package is confined to one folder by a rule in the import boundary policy. The CodeMirror rule is the model. | Read | `tools/frontend_import_boundaries.json`, rule `frontend-diagram-text-editor-package-boundary` |
| Workers | No module under `apps/web/src` or `packages/*/src` starts a worker. | Read | `git grep` for `new Worker(` |
| Chunks | Network Analysis loads as a chunk of its own. The report builder's diagram text field loads as a further chunk beside its parent. | Read | `WorkbookActiveSurfacePresentation.tsx:73`, `reportBuilder/editor/DiagramEditor.tsx:34` |
| Notices | The web build writes one notices text from the modules of the main bundle and of the diagram frame build, with each package's license file. It accepts a file named `LICENSE` or `LICENSE.txt`. | Read | `apps/web/vite.config.ts:243-386` |
| Browser lane | The Playwright configuration passes no launch switch. The visual profile is Playwright 1.63.0 with Chromium 153.0.8010.12 at device scale 1. | Read | `apps/web/playwright.shared.config.ts`, `tools/frontend_visual_renderer_profile.json` |
| Test rows | Network Flow has 167 rows: 22 browser, 7 stateful browser, 3 accessibility, 2 visual and 5 measurement among them. The browser measurement of the Graph view uses 501 vertices and 2,002 edges. | Read | `tools/test_families/module.networkflow.json`, `apps/web/e2e/network-flow-navigation.spec.ts` |
| Lockfile | No package named below is in `pnpm-lock.yaml`. Cytoscape 3.34.3 and `d3-force` 3.0.0 are, through Mermaid. | Read | `pnpm-lock.yaml` |
| `sigma` | 4.1.4, MIT, published 2026-12-22. Version 4.0.0 was published 2026-10-08; the last 3.x is 3.0.3 of 2026-04-30. It depends on `events` and `graphology-utils` and declares no peer. Its module files are 884 KB before minifying. | Registry | npm registry, published files |
| `graphology` | 0.26.0, MIT, published 2025-01-26. It depends on `events` and names `graphology-types` as a peer. Its module file is 178 KB before minifying. | Registry | The same |
| `graphology-layout-forceatlas2` | 0.10.1, MIT, published 2022-10-17. It depends on `graphology-utils`, names `graphology-types` as a peer and is published as CommonJS only. | Registry | The same |
| Arriving with them | `events` 3.3.0 (2021-02-27), `graphology-utils` 2.5.2 (2022-04-07) and the types-only `graphology-types` 0.24.8 (2024-11-22). All MIT. | Registry | The same |
| License files and scripts | Each of the six holds its license file. None declares an install script; `graphology` declares `prepare`, which an install from the registry does not run. | Registry | Each `package.json` |
| WebGL 2 | Sigma asks for a `webgl2` context and throws when it gets none. It has no other renderer. It listens for a lost and a restored context. | Registry | `sigma` `dist/sigma.esm.js`, `createWebGLContext` |
| Input | Sigma handles mouse and touch. Its files hold no key handler, no ARIA attribute and no tab index. | Registry | `sigma` `dist/*.esm.js` |
| What Sigma draws | Vertex shapes: circle, square, rectangle, diamond, triangle. Line paths: straight, curved, loop, step. Line ends: arrow, bar, circle, diamond, square. A label takes a font name. | Registry | `sigma` `dist/declarations/src/rendering/` |
| Sigma settings | Settings exist to hide edges while the view moves, to thin labels, to switch edge events, vertex dragging and rotation on or off, and to bound the zoom. | Registry | `sigma` `dist/declarations/src/settings.d.ts` |
| Sigma's own page content | Sigma adds a `style` element for a gesture hint it draws over the canvas. One file fetches an address for images drawn on marks. | Registry | `sigma` `dist/sigma.esm.js:2385-2425`, `dist/edge-data-texture-*.esm.js` |
| Telemetry word | The word the telemetry check refuses appears in Sigma only inside the type name `AtlasEntry`, in declaration files. | Registry | `sigma` `dist/declarations/` |
| Layout function | The package's main entry is a function that takes a graph and a number of iterations and returns positions. It offers settings inferred from the graph's size and a Barnes-Hut option. It calls no random function. | Registry | `graphology-layout-forceatlas2` `index.js`, `index.d.ts`, `iterate.js` |
| Layout worker | The package's worker entry turns a function into text, makes a Blob address from it and starts a worker there. | Registry | `graphology-layout-forceatlas2` `helpers.js:251-257` |
| Graphology randomness | Graphology calls a random function once, to start the counter for the key of an edge added without one. | Registry | `graphology` `dist/graphology.esm.js:151-156` |
| Software WebGL | From Chromium 139 a browser on Linux or macOS with no usable graphics processor no longer falls back to software WebGL unless started with `--enable-unsafe-swiftshader`. On Windows a software renderer of the system takes its place. What Chromium 153 does was not confirmed. | Web | Chromium's intent-to-remove thread and the notes of projects that drive it |
| Layout time, frame time, memory, bundle size | None. | Not measured | WS-0 |

## 4. Findings

Each finding is classed as a usability gap, a limit set by adopted text, or
a constraint the build has to meet.

- **F-1. No drawing exists.** Usability gap. The Graph view shows a real,
  server-computed graph as two tables. An analyst can read one edge and
  cannot see the shape of the traffic.
- **F-2. The browser already holds what a drawing needs.** The exploration
  model has every vertex, every edge with its two endpoints, a count on
  each, the buckets and the selection. The first version needs no server
  change.
- **F-3. The layout package's worker cannot be used as shipped.**
  Constraint. It builds its worker from a Blob address made of a function's
  text. That depends on the function surviving the bundler unchanged, and a
  content security policy on the application would have to allow Blob
  workers. The package's main function runs anywhere, calls no random
  function, and so gives the same positions for the same start.
- **F-4. Selection is already independent of presentation.** The lists
  select by a stable selector, and the contributor drawer reads by it. A
  mark can dispatch the same action, so NF-REQ-168 and NF-REQ-169 hold
  without change.
- **F-5. Design narrows what a mark may say.** Limit. No color scale of
  Network Flow's own, no color from the library's defaults, a cue other
  than color for each state, and no arrow for an unknown direction. Color
  by protocol or by table is therefore out; size, width, arrowheads and
  labels carry the meaning.
- **F-6. Sigma draws only with WebGL 2.** Constraint. Without a WebGL 2
  context it throws, and it has no other renderer. Chromium on Linux and
  macOS no longer supplies a software context by itself (Web). Two places
  are at risk: the harness's browser, which runs with no launch switch, and
  an analyst's browser on a remote desktop or a machine without graphics
  acceleration. Neither was tested. The maintainer has since said that
  analysts' browsers have acceleration (Q-2); the harness's browser is
  still to be proven (K-1).
- **F-7. The mounted bound can be read two ways.** Limit. NF-REQ-170e says
  the viewer "mounts at most 500 vertex elements and 1,000 edge elements at
  once", and NF-REQ-199 that the workspace "mounts at most 500 vertices and
  1,000 edges". Read as a bound on elements in the page, a canvas is one
  element and the bound does not touch it. Read as a bound on what is shown,
  a drawing may hold 500 vertices and no more (Q-1).
- **F-8. Sigma has no keyboard or assistive technology support.**
  Constraint. Every key, the region's name and description, and the
  reduced-motion behavior are the project's to build.
- **F-9. A temporal result has one object set per bucket.** Constraint. A
  layout per bucket would move every vertex at each step through time.
- **F-10. A worker bundle is outside the notices text.** Constraint, read
  and not run. The notices plugin lists the modules of the main bundle and
  of the diagram frame build. Vite bundles a worker apart from the main
  bundle, so the layout package, which only the worker imports, would ship
  without its license text.
- **F-11. Unit tests cannot hold the drawing.** Constraint. The browser
  unit lane is jsdom, which has neither WebGL nor workers. The drawing
  model and the layout function are plain functions and test there; the
  canvas is proven in browser rows.
- **F-12. Half of a large response is never shown.** Usability gap. The
  Graph view asks for example row references and no code shows them. They
  are roughly 27 MB of a 55 MB response at the caps (Estimate).
- **F-13. Many edges join one pair of endpoints.** Constraint. Two
  endpoints that talk on forty ports are forty edges. Drawn one line each,
  they lie on top of each other (Q-3).
- **F-14. Nothing says how long an analyst waits.** The response is read
  whole under a 30-second bound, then parsed, laid out and sent to the
  graphics processor. No part of that is measured at the caps.

## 5. Gap register

**G-1. The drawing (F-1, F-2). Q-1 and Q-4 are answered. Waits on GD-1 and
GD-2.**

- Remediation: the Graph view gains the drawing as a second presentation of
  the accepted result. One folder, `apps/web/src/networkFlow/graphDrawing/`,
  holds three parts. A pure function turns an object set of the exploration
  model into a drawing model. A component owns one Sigma instance on one
  container element and ends it when it unmounts. The third part is the
  layout of G-2. The component draws what it is given and holds no result
  state of its own.
- Area: the new folder, `NetworkFlowExplorationPanel.tsx`,
  `apps/web/package.json`, the lockfile, the import boundary policy (a rule
  that admits the packages in the new folder alone),
  `packages/ui-contracts/src/networkFlowSelectors.ts`, unit and browser
  rows.
- Rationale: the lists answer "what is this edge"; a picture answers "where
  is the traffic".
- Long-term benefit: one drawing component serves exploration, saved
  results (G-8) and any later reduced graph.
- Compatibility and migration: none for stored data or the wire. The lists
  stay as they are.
- Risk if left: analysts take flow data to another tool to see its shape.
- Passes when: for one result and bucket the drawing holds exactly the
  objects the lists hold; the drawing's code loads only when the drawing is
  first shown; the lint finds no import of the packages outside the folder;
  the notices name each package (G-9).

**G-2. Layout (F-3). Needs no decision.**

- Remediation: positions are computed in a module worker of the project's
  own. The worker receives the vertex identifiers with their counts and the
  connected pairs. It starts each vertex at a position derived from its
  identifier, runs the ForceAtlas2 function in slices up to a budget of
  iterations and of time, and posts positions after each slice. A new
  result, a closed view or a superseded request ends the worker. Positions
  are held in memory for the accepted result and nowhere else.
- Area: `graphDrawing/` (the worker module and its client).
- Rationale: a layout on the main thread blocks typing and selection for
  its whole run, and the package's own worker is unfit (F-3).
- Long-term benefit: the worker's interface is identifiers in and positions
  out, so another layout replaces this one without touching the drawing.
- Compatibility and migration: none. Positions are never identity
  (NF-REQ-052, NF-REQ-168), never stored (NF-REQ-068) and never in a digest
  (NF-REQ-047b).
- Risk if left: the drawing has no positions.
- Passes when: two layouts of one result give the same positions on one
  machine; a browser row types in a query control while a layout runs; no
  worker is left after the view closes; at the caps the budget ends the
  layout within the time WS-0 fixes.

**G-3. Selection in step with the lists (F-4). Needs no decision.**

- Remediation: a press on a vertex's shape or on a line dispatches the
  `select` action with the selector a list's Select button dispatches. The
  drawing shows the current selection whichever presentation made it.
  `Reveal selected object` keeps its meaning in the lists and gains a
  counterpart that centers the selected mark in the drawing.
- Area: `graphDrawing/`, `NetworkFlowExplorationPanel.tsx`, browser rows.
- Rationale: the contributor drawer and the indicator-link actions are
  already reached by selector. A second path to them would be a second
  place for NF-REQ-168 to fail.
- Long-term benefit: any later presentation joins the same selection.
- Compatibility and migration: none.
- Risk if left: a drawing that cannot be asked "what is this" is a picture
  only.
- Passes when: a selection made in either presentation shows in the other;
  the contributors request carries the stable selector and no value taken
  from the drawing (NF-AC-036); the drawing of a superseded result accepts
  no selection (NF-REQ-054a); Close and Escape return focus along Design
  §13.1's chain, where the drawing's region is the graph region.

**G-4. What the marks say (F-5, F-13). Q-3 is answered (form A). Waits on
GD-2.**

- Remediation: a vertex's size follows its `flow_row_count` between a least
  and a greatest size. A line's width follows the row count of what it
  stands for (Q-3). A line has an arrowhead only where the direction display
  has one: client to server, or source to destination. A label is drawn for
  the selected vertex, the vertex under the pointer and the largest vertices
  that fit without overlap. With a selection, the selected mark and its
  neighbors keep full ink and the others go muted. Every color is a design
  token, read from the generated token values. Nothing is colored by
  protocol, port or table.
- Area: `graphDrawing/`, Design §13.1 and §14.3 (GD-2).
- Rationale: Design allows size, width, shape and the existing semantic
  tokens, and these four carry volume, direction and focus.
- Long-term benefit: a later theme changes the drawing through the tokens
  alone.
- Compatibility and migration: none.
- Risk if left: a drawing of equal dots and equal lines shows that a graph
  exists and little else.
- Passes when: a unit test finds every color given to the library among the
  token values, and every color-bearing default of the library overridden;
  each state has a cue other than color; marks meet 3:1 and label text 4.5:1
  on the canvas surface; a connection of unknown direction has no arrowhead.

**G-5. Where no drawing is shown (F-6, F-7). Q-2 (form A) and Q-5 are
answered. WS-0 confirms the bound's figure.**

- Remediation: three cases put an inline message in the drawing's place and
  leave the lists working. The browser gives no WebGL 2 context. The context
  is lost and not restored. The result is larger than the drawing bound
  (Q-5). While a layout runs, the region shows a static pending marker with
  text. A stale result's drawing is marked stale together with the lists.
- Area: `graphDrawing/`, browser rows.
- Rationale: the lists are complete without the drawing, so the drawing
  failing must cost the analyst nothing but the picture.
- Long-term benefit: a later renderer or a later bound changes one
  condition, not the view.
- Compatibility and migration: none.
- Risk if left: on a machine without WebGL 2 the Graph view throws.
- Passes when: with WebGL 2 switched off, a browser row finds the message,
  working lists and no page error; a result over the bound shows its size
  and the bound; `graph_stale` shows on both presentations.

**G-6. Keyboard, assistive technology and motion (F-8). Waits on GD-2.**

- Remediation: the drawing's region is one tab stop. Its accessible name
  and description give the counts, the selected object and the fact that
  the lists hold the same objects. Inside the region the arrow keys move
  the view, two keys zoom and one fits the whole graph; Tab leaves.
  Selecting by keyboard stays in the lists, which is the keyboard path
  Design §14.1 requires for the pointer's selection. Under reduced motion
  the view moves without animation and the layout shows only its final
  positions.
- Area: `graphDrawing/`, Design §13.1 (GD-2), accessibility rows.
- Rationale: the library gives pointer and touch only.
- Long-term benefit: the rules are written once in Design and bind any
  later canvas in the workspace.
- Compatibility and migration: none.
- Risk if left: the drawing fails Design §14.1 and cannot ship.
- Passes when: the accessibility rows pass with the drawing shown; each
  pointer action on the drawing has the keyboard path GD-2 names; under
  reduced motion no movement outlasts `{motion.duration-reduced-max}`.

**G-7. Time buckets (F-9). Needs no decision.**

- Remediation: one layout serves the whole query. It takes every vertex of
  the result and every pair of endpoints connected in any bucket. A bucket
  draws its own objects at those positions.
- Area: the drawing model and the layout's input.
- Rationale: an analyst stepping through time follows a vertex by where it
  is.
- Long-term benefit: a later animation through buckets needs no new layout.
- Compatibility and migration: none.
- Risk if left: every step through time redraws an unrelated picture.
- Passes when: a vertex present in two buckets has one position in both;
  changing the bucket starts no layout; a bucket's drawing holds exactly
  that bucket's objects; changing the bucket clears the object interaction
  as Design §13.1 requires.

**G-8. Saved graph results (F-1). Waits on WS-2 and WS-3.**

- Remediation: the saved result viewer shows the same drawing component
  for a saved result. Its panel pages its own lists and is read before the
  work is sized.
- Area: `NetworkFlowSavedGraphPanel.tsx`, browser rows.
- Rationale: a saved graph is the one an incident's team returns to.
- Long-term benefit: one component, two hosts.
- Compatibility and migration: none. The saved states of NF-REQ-170e (last
  safe result, failure, job progress) are unchanged.
- Risk if left: the drawing exists only for unsaved work.
- Passes when: a saved result draws with the selection behavior of G-3,
  and every saved state still shows.

**G-9. Notices for a worker bundle (F-10). Needs no decision.**

- Remediation: the notices plugin takes the worker bundle's modules the way
  it takes the diagram frame's.
- Area: `apps/web/vite.config.ts`, the notices browser test.
- Rationale: MIT requires its notice with every copy, and the layout
  package is in the worker only.
- Long-term benefit: any later worker is covered.
- Compatibility and migration: none.
- Risk if left: one package ships without its license text.
- Passes when: `/assets/third-party-notices.txt` names `sigma`,
  `graphology`, `graphology-layout-forceatlas2`, `graphology-utils` and
  `events` with their license texts, and a browser test asks for the layout
  package by name.

**G-10. Proof (F-11, F-14). Q-7 is answered: no timed criterion.**

- Remediation: unit rows hold the drawing model and the layout's repeated
  result. Browser rows hold selection both ways, the three cases of G-5 and
  the keys of G-6. An informative measurement row at the default caps
  stands beside `exploration_graph_dom_ceiling` and records the time to a
  settled drawing, the frame time while the view moves and the memory held.
  One visual capture of a small fixed graph is added if WS-0 finds the
  picture the same from run to run. If it is not, no golden holds the
  canvas, and the drawing's state is asserted through what its region
  reports to assistive technology.
- Area: `tools/test_families/module.networkflow.json`, `apps/web/e2e/`,
  `apps/web/src/measurement/`.
- Rationale: a WebGL picture can differ by a pixel between graphics stacks,
  and a golden that fails some runs is worse than none.
- Long-term benefit: the caps can be raised or the library replaced against
  a recorded figure.
- Compatibility and migration: none.
- Risk if left: the drawing's behavior at 5,000 vertices is a guess.
- Passes when: each new test fails under a mutation of the behavior it
  names; the measurement row records its three figures at 5,000 vertices
  and 10,000 edges.

**G-11. Example row references (F-12). Q-6 is answered: yes. Needs no
adoption.**

- Remediation: the Graph view asks for results without example row
  references. Before the change, the saved result viewer and Reporting's
  graph source are read for any use of them; if either reads them, the
  change is limited to unsaved exploration. A search on 2026-12-27 found
  no reader in Reporting's module or in the saved graph code, and no
  sentence of the NLSpec or of Design that has the workspace show them.
- Area: `useNetworkFlowGraphController.ts`, `networkFlowQueryModel.ts`,
  `NetworkFlowQueryControls.tsx`, fixtures and transcripts.
- Rationale: the response at the caps falls from roughly 55 MB to roughly
  29 MB (Estimate), with less to send, parse and hold.
- Long-term benefit: the 30-second read bound is spent on what is shown.
- Compatibility and migration: no stored data changes. The aggregation
  object is part of the graph query digest (NF-REQ-047), so a query made
  after the change has a different digest from the same query made before.
  A saved graph keeps the declaration it was created with.
- Risk if left: every large exploration carries tens of megabytes that no
  one sees.
- Passes when: no production request of the Graph view asks for example
  references; the rows that pin a digest pass with their expectations
  derived again.

**G-12. Room for the Graph view at ordinary sizes (found by WS-1, section
8.4). Built by WS-7 under GD-5 and landed 2026-12-29 as `90e312b81`
(section 8.9).**

- Decided 2026-12-28 by Q-10 and Q-13, and stated by GD-5: the Graph
  view's query controls are closed at every size, the Graph view and the
  saved result viewer fill the work area, and no least size is stated.
  The bullets below are the entry as first written. Its remediation and
  its pass condition named a least "at or above the panel's floor of
  24rem", which the smaller supported sizes could not give (section
  8.9). `D-AC-117` is the condition now.
- Remediation, as first written: the Graph view gets the rule the Rows
  view has. When the controls above the panel leave it less block size
  than a stated least, the query controls collapse to the one row that
  names the applied query, and opened they overlay the panel. The least
  is stated in the Design unit, at or above the panel's floor of 24rem.
- Area: the condition of the collapse in `NetworkFlowControls.tsx`, which
  today is one media query for both views; `NetworkAnalysisWorkspace.tsx`;
  Design §13.1 and a criterion beside D-AC-090.
- Rationale: at 1280 by 720 the Graph view's work area is 257 px tall and
  its panel is 384 px, so 127 px of a drawing and 168 px of the lists are
  in view until the analyst scrolls. The collapse exists and returns
  focus to its command; only its condition is new.
- Long-term benefit: the drawing is in view when the Graph view opens, at
  the sizes the Rows view already serves.
- Compatibility and migration: nothing stored. The Graph view's controls
  would be collapsed at sizes where they are open today, so browser rows
  that use them at such a size open them first, and the Network Flow
  goldens taken there change.
- Risk if left: at the harness's own ordinary size, and on a laptop
  screen, the first an analyst sees of a drawing is its top edge.
- Passes when: at every supported size the Graph view shows its panel at
  no less than the stated least without scrolling the work area, and the
  Rows view's rule still holds (D-AC-090).

**G-13. The graph read takes and sorts whole rows (found by WS-5, section
8.8). Server work, which section 1 puts out of scope and the maintainer
took in on 2026-12-29 (Q-16, form A).**

- Remediation: the statement that reads a graph's rows names the columns
  a graph is composed from and filtered by, and no others. Before the
  sort is touched, what in a result depends on the order of arrival is
  read: an edge's sums, its first and last times and its example rows do
  not, and which failure a result over several limits reports may. The
  closure follow-on tracker's W-13 found, for the rows route, that a join
  to the selected tables alone can lose the table bound of the index
  condition. The graph read joins that way and is read against that
  finding first.
- Area: `graph_source_read_store.go`, the column list in `query_sql.go`
  and the row scan in `store.go`, all in `internal/modules/networkflow`,
  and the contributor read beside them if it shares the list.
- Rationale: one graph query over 400,000 rows of export width has
  PostgreSQL send 1.10 GB and write 0.88 GB of temporary files.
  `unmapped_values` is 70% of what is sent, and a search found no graph
  code that reads it. Without it PostgreSQL's part of the read falls
  from 3.4 s to 0.9 s.
- Long-term benefit: a graph query costs what its graph needs, and the
  accepted-row limit can be raised against a recorded figure.
- Compatibility and migration: nothing stored and nothing sent changes.
  The answer is the same bytes.
- Risk if left: the cost stands for every graph query at the limit, and
  analysts querying at once multiply the temporary files.
- Built and landed 2026-12-29 (section 8.12).
- Passes when: the read's statement names no column the composition does
  not use; the graph rows of the module pass with no expectation
  changed; the measurement row of section 8.8 records the smaller
  output. No duration is asserted (Q-7).

**G-14. Which mark answers a press (found by WS-2 and WS-5, sections 8.6
and 8.8). Q-15 is answered (form D). Design states it since GD-6
(section 7.6). DONE by WS-8 (section 8.13).**

- Remediation: by Q-15's answer. The vertex whose drawn shape holds the
  point answers, the topmost first; then the vertex whose drawn edge is
  nearest within the margin; and a line only where no vertex does.
  Design gives each mark a hit area 4 CSS px beyond its drawn edge and
  speaks of "the mark under the pointer" as if there were one, so the
  order is stated in Design first. The mark under the pointer and the
  mark a press selects are decided by the same rule.
- Area: under `apps/web/src/networkFlow/graphDrawing/`.
  `GraphDrawingSurface.tsx` sets the library's picking
  (`nodePickingPadding`, `edgePickingPadding`). The browser rows are
  `graph_drawing_selection` and `graph_drawing_marks`.
- Rationale: on the large test result, in four of ten runs the vertex
  that answered was not the one whose drawn shape held the pointer, and
  in one run its center was 7.3 CSS px away. At the fitted view of a
  result at the caps a point lies in ten or more hit areas.
- Long-term benefit: the picture and the press agree at every density.
- Compatibility and migration: nothing stored or sent changes. A press
  where hit areas overlap may select another mark than it does today.
- Risk if left: in a dense drawing a press selects a neighbor, and the
  analyst reads its contributors as the pointed-at vertex's.
- Passes when: a press on a vertex's drawn shape selects it where a
  neighbor's margin covers that shape, in ten of ten repeats; in the
  margins of two vertices the nearer edge's is selected; where a
  vertex's hit area and a line's hold the point, the vertex is; the
  mutation that restores the library's order fails the row. The picking
  image's cell size is settled with
  it: one software run at the caps found full resolution
  (`pickingDownSizingRatio` 1) to cost nothing measurable.

**G-15. A label at the region's edge and at the selected ring (found by
WS-2, section 8.6). Q-12 is answered (form A). Design states it since
GD-7 (section 7.7). Built by WS-9 and landed (section 8.14).**

- Remediation: by Q-12's answer. A label lies to the left of its vertex
  where the region has no room for it on the right, stated in Design.
  The same unit settles the one case in which the build and Design
  differ: Design says "A label covers no part of its own vertex or of
  the selected vertex's ring" of every label, and the build draws the
  label of the vertex under the pointer, and of a pointed-at line's
  endpoints, where it covers that ring.
- Area: `graphDrawingLabels.ts` and the label drawing of
  `GraphDrawingSurface.tsx`. The rows are `graph_drawing_marks`, the
  browser one and the unit one.
- Rationale: with the contributor drawer open, `10.0.0.4` read
  `10.0.0.`. An IPv6 address is several times as wide.
- Long-term benefit: a label that is drawn can be read whole.
- Compatibility and migration: none.
- Risk if left: the rightmost vertices of every fitted drawing are named
  in part, and the analyst opens `Lists` to read them.
- Passes when: at the fitted view of the test results no label's box
  ends past the region or under the open drawer; no drawn label covers
  the selected vertex's ring, with the pointer on a neighbor of the
  selected vertex; and the labels of a pointed-at line's two endpoints
  are proven on a drawing in which an endpoint has no label at rest and
  its line can be pointed at alone (section 8.6, "Not proven"). Each is
  proven by mutation.

**G-16. Selection in the saved result viewer (found by WS-4, section
8.7). Q-14 is answered (form A). Design states it since GD-8 (section
7.8). Built by WS-10 and landed (section 8.15).**

- Remediation: by Q-14's answer. Design states for the viewer the three
  rules it states for unsaved exploration: a bucket change clears the
  object interaction, the selected object's identity is shown with its
  temporal context, and a selection on a list page not shown is said to
  be off-page and has `Reveal selected object`. The viewer is then built
  to them, sharing
  the exploration panel's parts where it can. One sentence may bind the
  viewer today: Design's "A temporal vertex's contributor context MUST
  identify the full query range; a temporal edge's context MUST identify
  its exact bucket" names no host, and the viewer's drawer states
  neither. Read it at the recheck before the unit is drafted.
- Area: `NetworkFlowSavedGraphPanel.tsx`;
  `NetworkFlowExplorationPanel.tsx`, which holds the three rules for
  exploration; and `graphDrawing/GraphPresentations.tsx`. The rows are
  `graph_drawing_saved`, the browser one and the unit one, and the
  `saved_graph_` rows.
- Rationale: since the drawing, a selection in the viewer can be of an
  object on a list page not shown. `Lists` then marks nothing and offers
  no way to it. A bucket change keeps the selection and its drawer, and
  the drawer names the saved graph and not the selected object.
- Long-term benefit: one drawing in two hosts with one set of rules.
- Compatibility and migration: nothing stored or sent changes.
- Risk if left: a drawer stays open over a bucket that does not hold its
  object, and an analyst cannot find in `Lists` what the drawing shows
  selected.
- Passes when: each of the three rules has a row for the viewer; a saved
  temporal result is opened in a real browser, which no row does today;
  each new assertion is proven by mutation.

**G-17. Rows that come and go above a saved result (found by WS-7,
section 8.9). Q-18 is answered. Built by WS-11 and landed (section
8.16), which corrects two statements below: a failed load never stands
above a drawing, and form A as built did not meet `D-AC-117`.**

- Remediation: by Q-18's answer. The recommended form A keeps the
  build: a paused observation and a failed load each add a row with its
  recovery command above the presentations' region. What is then
  missing is proof, since no browser row reaches either state with a
  drawing shown.
- Area: `NetworkFlowSavedGraphPanel.tsx`. The nearest rows are
  `saved_graph_read_recovery`, `saved_graph_observation` and
  `graph_view_room`.
- Rationale: each such row makes the region smaller, the drawing is
  fitted again and every mark moves. `D-AC-117` has the work area not
  scroll and the region and the drawer end inside it, and it was proven
  without these rows.
- Long-term benefit: `D-AC-117` is proven in the states that change the
  rows above a drawing.
- Compatibility and migration: none.
- Risk if left: a state that pushes the region or the drawer below the
  work area goes unseen until an analyst meets it.
- Passes when: a browser row reaches a paused observation and a failed
  load with a drawing shown, and finds the work area not scrolling, the
  region and the drawer inside it and the recovery command whole; the
  row is proven by mutation.

**G-18. Room in the states the room check has not measured (found by
WS-7, section 8.9). Measured by WS-12, whose browser row has landed
(section 8.17). The merge that Q-19 decided is built and landed (section 8.18).**

- Remediation: measure first. The room check's result has one table, no
  buckets and no notice. Its probe is extended to a temporal result,
  whose bucket row lies between the query band and the presentations'
  bar and was not merged; to a result with a notice; to several
  selected tables; and to a long applied scope; each at the eight
  window sizes of section 8.9. A merge is proposed only where a figure
  shows a loss, and built on the maintainer's word. Whether Design
  states a least size is the maintainer's: GD-5 states none, by the
  form the maintainer chose.
- Area: the room check in `apps/web/e2e/network-flow-drawing.spec.ts`,
  `apps/web/e2e/support/workbook/presentationGeometry.ts`,
  `NetworkFlowExplorationPanel.tsx` and `NetworkAnalysisWorkspace.tsx`.
- Rationale: at 768 px wide the rows above the drawing wrap to 251 px,
  for 131 at 1280. At 768 by 640 with the drawer open the viewer's
  region is 135 px tall, and 124 in the lifecycle row.
- Long-term benefit: the room is known for every state an analyst
  meets, and not for one.
- Compatibility and migration: none.
- Risk if left: a temporal result, which every bucketed query gives, has
  less room than was measured, by an amount nobody has read.
- Passes when: the regions' heights for the four states at the eight
  sizes stand beside the table of section 8.9; the row asserts
  `D-AC-117` in each; and any merge has its goldens refreshed under the
  maintenance guide.

**G-19. A selection draws five pictures (found by WS-5, section 8.8).
Closed on 2026-12-31 and not built: an accelerated browser draws a
selection within 73 to 130 ms (section 8.20).**

- Remediation: read which of the five pictures a selection needs, and
  draw those. An accelerated browser's figure comes first if WS-16 has
  one, since it may show the cost to be nothing an analyst sees.
- Area: `GraphDrawingSurface.tsx` and `graphDrawingEmphasis.ts`,
  measured by `module.networkflow.measurement.graph_drawing_caps`.
- Rationale: at the caps, in software, a selection takes 1.2 s for its
  five pictures. WS-7's build drew five or six, and WS-8's draws three or
  four in 1.0 to 1.1 s (section 8.13).
- Long-term benefit: a selection answers sooner at every size.
- Compatibility and migration: none.
- Risk if left: a browser without graphics acceleration takes about a
  second for a selection at the caps. In an accelerated one the pictures
  after the first cost 26 to 52 ms together.
- Passes when: the measurement row records fewer pictures for a
  selection; the selection and marks rows pass with no expectation
  changed; and a mutation that drops a picture the selection needs
  fails a row.

**G-20. A refused graph can name the wrong limit, and a wrong figure
(found by WS-13, section 8.12; widened 2026-12-31). Built by WS-19, under
GD-9, and landed (section 8.25).**

- Remediation: one judge. The two row composers become one with an
  optional time bucket. A row only adds to what is counted, each count
  held to its limit plus one, and reports no limit but its own, that of
  the contributing rows. `validateGraphLimits`, which already judges in
  the order of NF-REQ-138, is then the only place that refuses. GD-9 gives
  the contributing-row limit the place in that order which the text leaves
  open.
- Area: specification (NF-REQ-138, NF-REQ-172, NF-REQ-192), implementation
  (`graph.go`, `graph_temporal.go` and `graph_source_composer.go` in
  `internal/modules/networkflow`), tests and two frozen fixtures.
- Rationale: the limits are checked row by row, so the first one passed is
  reported and the ordered judge at the end of the read is never reached
  by a graph over a limit. The reason then follows the order of the rows,
  where the requirement fixes it. The figure does too: for one edge whose
  byte sum has 6 digits, over a limit of 1, the answer said 2 in one order
  of its rows and 6 in the other. NF-REQ-138 asks for the digits of the
  whole sum.
- Long-term benefit: the refusal depends on what was selected and not on
  how it was read, so a change of the read's order, index or source cannot
  change an answer. One composer is left to extend with the next way of
  aggregating, where two that are about four fifths alike are kept in step
  by hand.
- Compatibility and migration: no accepted graph, route, status, code,
  reason token or member changes, and nothing stored. A graph over two
  limits may name another one than before. `NF-FIX-008` and `028` are
  frozen again, since they pin how many rows a refused graph read. (The
  plan named `018` too. Its sources hold one row each, so nothing changes
  there.) A graph over its vertices or edges is refused after its rows are
  read, not at the first excess. Over 400,000 rows that takes 0.9 s for
  vertices and 1.4 s for edges, where the first excess was reported after
  0.6 s and an accepted graph takes 3.9 to 4.1 s (section 8.25).
- Risk if left: small for an analyst, since every reason named is true. It
  is larger for the module: the specified order exists in code that never
  decides, and a reader of `validateGraphLimits` believes it does.
- Passes when: for each two limits a selection passes at once, every order
  of its rows gives the same reason and the same `actual`, in both ways of
  aggregating; `actual` for digits is that of the whole sum; no check of a
  result's limit is left in the row composer; and a mutation that judges
  edges before vertices, or a partial sum, fails.

**G-21. A line's arrowhead answers too far out (found by WS-8, section
8.13; cause found 2026-12-31). Closed: built by WS-24 and landed (section
8.24).**

- Remediation: give the library an arrowhead of the drawing's own. The
  library takes a head as a value with its shape's distance function, so
  the drawing supplies one whose picked area is measured from the drawn
  triangle, and leaves the painted one as it is.
- Area: implementation, one module under
  `apps/web/src/networkFlow/graphDrawing/`, and tests. No specification
  text: Design §13.1 already says 4 CSS px beyond the drawn edge.
- Rationale: the first record of this gap called the area a rectangle. It
  is a larger triangle. For picking, the library widens the strip a head
  is drawn on, and then still reads the head's own coordinates from the
  strip's edge, so the triangle grows with it. On a line 6 CSS px wide
  that is a factor of 16.5 to 12, which gives 10.3, 13.8 and 16.5 px where
  WS-8 saw answers at 10, 13 and 16. WS-17 ran the repair in scratch: a
  6 px line then answers 4.2 to 5.1 px out, where it answered 7.1 to
  7.6 px out, and no channel of the picture changes (section 8.23). Sigma
  4.1.4, the pinned build, was the newest release on 2026-12-31.
- Long-term benefit: every mark keeps one rule for its hit area, stated in
  one folder, and empty ground beside an arrowhead selects nothing.
- Compatibility and migration: none stored or sent. The module leans on
  two names of the library's shader, the distance to the line's axis and
  the line's thickness, which its declared types do not promise, so a new
  release may need it changed. The exact pin and the
  browser row hold that, and the module goes when a release measures its
  own heads.
- Risk if left: small. It reaches 3 px, only beside a head, and never over
  a vertex, which answers first. It is a known breach of an adopted rule.
- Passes when: a press 5 CSS px or more outside a thick line's arrowhead
  selects nothing, on both sides and at three places along the head; a
  press 3 CSS px outside it selects the line; no pixel of the drawing's
  goldens changes; and the library's own head fails the first of these.

**G-22. The active table's tab can be out of view (found by WS-12, section
8.17). Built by WS-23, under GD-12 (section 8.29).**

- Remediation: the strip of tables becomes a use of `ViewTabs`, the
  tablist that the views and presentations already share, and that part
  keeps its chosen tab in view when the choice, the tabs or the strip's
  size changes. It scrolls the strip alone and moves no focus.
- Area: specification (one paragraph of Design §13.1 and a criterion),
  implementation (`NetworkFlowViewTabs.tsx` and
  `NetworkAnalysisWorkspace.tsx`), and tests.
- Rationale: with seven tables the strip is longer than its line and
  scrolls. An import makes its new table the active one, whose tab is
  last, and the strip stays at its start. No tab shown is then marked as
  the active one, in any of the three views. The strip is written out by
  hand beside a part that does the same for two other tablists, and it is
  the one that scrolls.
- Long-term benefit: an analyst with many tables sees which one the rows
  and the import facts belong to. One part owns a tablist's keys, its tab
  stop and its room, in a workspace component that is 1,644 lines long.
- Compatibility and migration: none. The tabs keep their names, order,
  keys and test identifiers.
- Risk if left: the wrong table is taken for the active one.
- Passes when: after an import of a table whose tab does not fit, that tab
  lies whole inside the strip and is marked, at every supported size; the
  same after a choice by command and after the window narrows; an
  analyst's own scroll of the strip stands until one of these; nothing but
  the strip scrolls; and a browser row holds it.

**G-23. Opened applied filters push the drawing down (found by WS-12,
section 8.17). Built by WS-22, under GD-11, and landed (section 8.28).**

- Remediation: one part for a list or an editor that a Network Analysis
  control opens over the view: anchored to its control, placed on the side
  with room, scrolling inside, closed by Escape and returning focus. The
  applied filters become its use, and with them the applied diagnostic
  filters, the advanced field filters and the column choices, which are
  four `details` elements with three ways of being placed today.
- Area: specification (one paragraph of Design §13.1 and a criterion),
  implementation (`NetworkFlowQueryControls.tsx`,
  `NetworkFlowControls.tsx`, `NetworkFlowSemanticGrid.tsx` under
  `apps/web/src/networkFlow/`), and tests.
- Rationale: opened with one filter and a time window the list takes 83 px
  from the drawing, whose marks all move, and the row's applied scope is
  cut to a few letters. GD-5 has the closed controls be one row, and says
  nothing of this list in that row. Placing only this list would add a
  fourth way beside the three.
- Long-term benefit: reading what is applied does not move the picture it
  applies to, and the next such list has a part to use.
- Compatibility and migration: none stored or sent. In the rows view and
  the rejected view the list also stops moving the grid.
- Risk if left: 92 px of a drawing are left at 768 by 640 with buckets.
- Passes when: opening any of the four changes no box below its row, at
  every supported size and in every view that has it; its content is
  reachable whole; and a mutation that lays it out in the flow fails.

**G-24. A refused request names a code, not what to do (found by WS-16,
section 8.20; widened 2026-12-31). Built by WS-21, under GD-10, and landed
(section 8.27).**

- Remediation: one module of the browser puts every Network Flow failure
  into words, from its typed code and reason. It is a record over the
  generated list of route codes, so a code without words does not
  compile. For a refusal at a limit it says what passed the limit, the
  limit's value and a way under it. The request error carries the limit's
  key, value and phase, which the server sends and the browser drops
  today. The commands follow the error's declared `retry_action`: no
  `Retry graph` where the same request is refused again, and `Query
  controls` in its place. The band says that an earlier query remains
  applied only where one does.
- Area: specification (a family in Design §10.8, one paragraph of §13.1
  and a criterion) with its projection
  `contracts/design/presentation.v2.json`; implementation
  (`networkFlowErrors.ts` and every place that shows one, listed in
  section 8.22); tests.
- Rationale: the first graph an analyst asks of a large table can be over
  the limit. The band then reads "Query failed. The last successful query
  remains applied.", though none has succeeded, and
  `network_flow_graph_limit_exceeded (vertex limit exceeded).` The status
  strip repeats the code, and `Retry graph`, the one command offered,
  fails again. It is not the graph's fault alone. The browser shows the
  server's text for any code it has no words for, and for Network Flow
  that text is the code (G-25). Design's rule on interface text forbids a
  raw identifier, and its table of error families, "exhaustive for the
  current design contract", has none for a request that is too large and is
  refused again when it is repeated.
- Long-term benefit: the analyst knows how to get a graph, and no failure
  of any of the 31 route codes shows an identifier, those added later
  included.
- Compatibility and migration: text and commands only. Error codes and
  answers are unchanged. The family is an addition to the design
  projection, as `terminal_replay_failure` was on 2026-12-24, in the same
  schema version.
- Risk if left: an analyst with a large capture meets a dead end whose way
  out, a filter, is not named.
- Passes when: a refused first graph names the limit and a way under it,
  shows no code, claims no earlier query and offers no `Retry graph`; a
  refused later graph says that the earlier one still applies; a unit test
  over the whole registry finds words for each code with no code, reason
  token or limit key in them; and a failed build of a saved graph is
  worded by the same module.

**G-25. The server's error text is the error code (found 2026-12-31 while
planning G-24). Closed: built by WS-20, which Q-22 decided, and landed
(section 8.26).**

- Remediation: one table of texts in the module, by error code, read where
  every Network Flow error is completed before it is written. A text that a
  caller hands in is not used. (The plan had the constructor read the
  table, and the fallback to the code go. There are two constructors, and
  the fallback still serves errors that the platform builds: section 8.26.)
- Area: implementation (`semantic_http_errors.go`,
  `semantic_http_adapter.go` and `route_error_details.go` in
  `internal/modules/networkflow`, and the platform's owner-ordered binding
  in `internal/platform/httpapi`, which the plan had not seen), a
  conformance test, and eleven frozen fixtures, where the plan had ten. Specification: Core already says it, and GD-9 adds the version
  class under which a frozen fixture may change for it.
- Rationale: Core REQ-01-229 makes `error.message` "a human-readable
  summary" beside `error.code`, "a stable machine-readable error code".
  All 31 route codes of Network Flow send the code twice. The requirement
  fixes that form for `internal_error` alone.
- Long-term benefit: the envelope means what Core says for every caller,
  and a script or a log that prints it is readable. The browser does not
  depend on it: Design has the words chosen from the typed code (G-24).
- Compatibility and migration: a caller that matched on the text breaks,
  and Core gives it the code for that. `NF-FIX-008`, `009`, `010`, `014`, `017`,
  `018`, `024`, `025`, `026`, `027` and `028` pin the text and are frozen
  again. Two of them change for G-20 too, so both go in one landing.
- Risk if left: a breach of Core that the fixtures hold in place, which
  every new code repeats.
- Passes when: for every route code of the registry the answer's text is
  not empty, is not the code and holds no underscore; the fixtures differ
  from today's in the text alone, but for what G-20 changes and for the
  details of three cases of `NF-FIX-010` (section 8.26); and
  `internal_error` is unchanged.

**G-26. Opened lists do not close with Escape (found 2026-12-31 while
planning G-23, by reading). Built by WS-22, under GD-11, and landed
(section 8.28).**

- Remediation: the part of G-23 closes its own list on Escape, before the
  controls it stands in, and returns focus to the control.
- Area: as G-23. Design §8.5 and §12.6 already ask for it: "Dismiss only
  the innermost layer", and popovers "close through §8.5, and restore
  focus through §8.5". GD-11 names the four lists as popovers.
- Rationale: the four are `details` elements, which no browser closes on
  Escape, and none has a handler. Where `Advanced field filters` is open
  inside open query controls, the band's own handler takes the key and
  closes the controls about it and leaves the list open inside them. WS-17
  ran both in a browser, at four sizes (section 8.23).
- Long-term benefit: one rule for leaving anything that lies over the
  view.
- Compatibility and migration: none.
- Risk if left: a keyboard user leaves the list by finding its control
  again, or loses the controls about it.
- Passes when: with each of the four open, Escape closes it alone and
  focus is on its control; a second Escape closes the query controls; and
  a mutation that drops the handler fails.

**G-27. A line from a vertex to itself is not drawn when it has an
arrowhead (found by WS-17, section 8.23). Closed: built by WS-24 and
landed (section 8.24), with a path of the drawing's own in place of the
remediation below.**

- Remediation: the drawing gives each such line its own reach, from the
  line's width and the vertex's size, so that the arrowhead has room. The
  library takes that reach as a value of the line's style. A reach that
  puts the loop's far point 12.5 line widths beyond the vertex's edge drew
  all seven loops tried.
- Area: implementation, `graphDrawingStyles.ts` and the model that gives a
  line its width, and tests. No specification text: Design §13.1 already
  says that "a line whose two endpoints are one vertex is a loop at that
  vertex", and that a directed line ends in an arrowhead.
- Rationale: the library's own loop reaches twice the vertex's radius from
  its center, whatever the line's width, and an arrowhead is five widths
  long. Where the head spans too much of the bend, the library blends the
  line toward a straight one between its two endpoints. For a loop that is
  a point, under the vertex. The library's arithmetic, worked out by hand,
  tells for each of eight loops measured whether it is drawn. Without an
  arrowhead all are drawn, so only a loop of unknown direction shows today.
- Long-term benefit: the drawing holds every line its count names, and
  loops stay readable at every width and vertex size.
- Compatibility and migration: none stored or sent. A golden with a loop
  would change; none has one.
- Risk if left: larger than its size. A host that is recorded as talking to
  itself is rare, and is what some attacks and some faulty exporters leave
  in a capture. The view counts the line and the lists have it, and the
  drawing leaves it out without a word.
- Passes when: a directed loop is drawn and answers a press at the least
  and the greatest line width, on the smallest and the largest vertex, in
  both rows of Design's table of sizes; two loops at one vertex do not
  cover each other; a loop at the edge of a fitted drawing lies inside the
  region; and the library's own reach fails the first of these.

**G-28. A line's hit area can lie 1 px beside its picture (found by WS-24,
section 8.24). REPAIRED by WS-26 (section 8.34) and landed.**

- Finding, proven on the scratch page with the product's component: the
  library looks up a pixel beside the one under the pointer, for two
  reasons. The browser paints the canvas on whole pixels of the screen,
  while the library measures the pointer from the box's own edge, which may
  lie between two. And the library counts rows from the bottom and rounds
  that count down, so a region that begins on a whole pixel is one row off
  as well. At scale 1, for 5 of 7 places of the region tried, 9 to 15% of the
  pixels that answer then give another answer than their own mark's.
- **Corrected by that:** this entry said that a region on a whole pixel
  would be enough. It would not. The case (22, 102) is one row off.
- Remediation: lay the library's own pointer layer over the picture's
  pixels, half a pixel of the screen before the picture begins. The layer
  is the transparent element that the library measures from, it paints
  nothing, and `getMouseLayer()` is public. The point that the library
  reports is then the middle of the pixel under the pointer, for lines and
  vertices alike, so the drawing's own correction
  (`graphDrawingCanvasOffset`) goes and one rule is left.
- Area: implementation (`GraphDrawingSurface.tsx` and
  `graphDrawingPointer.ts`) and tests. No text changes: Design §13.1
  already gives 4 CSS px.
- Rationale: the fault is in where the library measures from, and this is
  the one place that decides it. Every other form leaves a second rule
  beside the library's (section 10).
- Long-term benefit: one measure of the pointer for every mark. What is
  drawn and what answers agree at any window width, row height and screen
  scale, so no later change of the layout can bring the fault back.
- Compatibility and migration: none. No stored state, link or test
  identifier changes, and no golden, since nothing is painted otherwise.
- Risk if left: small. A press misses or finds a line by 1 px of the
  screen more than it should, on one side.
- Passes when: with real mouse input on whole pixels of the screen, at
  scales 1, 1.25, 1.5 and 2 and with the region at whole and at fractional
  places, the pixel the library looks up is the one under the pointer; a
  line answers 4 CSS px from its drawn edge on both sides, to within one
  pixel of the screen; the vertex presses of `D-AC-118` still hold; drag and
  wheel zoom keep the point under the pointer; and a browser row holds it.

**G-29. Other owners' answers send their code as the text (found by WS-20,
section 8.26). The text is adopted (WS-27); WS-28 and WS-29 are planned.**

- Finding: Core REQ-01-229 makes `error.message` a summary to read, for
  every route. `httpapi.APIError` has a text that may be left out, and the
  writer then sends the code. That writer exists 17 times: once in the
  platform and copied into 16 packages. A scan of today's tree finds 136
  errors built without a text and 60 calls of `httpapi.NotFound`, 45 of them
  for `incident_not_found`. The platform sends the code itself for a
  malformed identifier, an unknown route and a wrong method, and
  `evidence/request_decoding.go` hands it in.
- Analysts see it in the workbook. Its own error policy, run on such
  answers, gives "row_version_conflict", "incident_closed" or
  "authorization_denied" as the message, and its forms and panels show that
  message. For `invalid_mutation_payload` it picks the code over the text by
  itself (`workbookOperationErrorPolicy.ts`), because one decision compares
  the message with that code (`WorkbookMutationRuntime.ts`, line 1500). The
  sign-in, account and deployment users screens drop the server's text and
  show words of their own.
- Jobs: `incidentbundles/job_outcome.go` and `reference_data/job_ports.go`
  send the code as a failed job's message. Core §3.3.9.1 asks only for a
  message there, so no rule is broken. No screen was found that shows these
  two.
- Remediation: one text for each code, in the registry that already lists
  every code, `contracts/errors/index.json`, as a new member `message` of
  its 130 entries. The generator checks each text and writes a Go package
  whose code values carry their text, as `mutationreason` does for reasons.
  `APIError` takes such a value and loses its text member, so an error
  without a text cannot be written down, and the 16 copies of the writer
  go. Section 8.32 has the steps.
- Area: specification (GD-13, for jobs and for what a text may not be),
  implementation (the platform, 20 other packages' errors, the generator,
  two places of the browser), tests, and two frozen fixtures, `NF-FIX-013` and
  `NF-FIX-025`.
- Rationale: the optional member with a fallback is the fault. As long as
  it stands, each new route can repeat the breach unseen. A text at every
  call would word one code many ways: `client_txn_conflict` has two today.
  The registry's `summary` is not that text: it tells a developer when a
  code applies, and 30 of the 130 name members or requirements.
- Long-term benefit: a new code cannot be added without its text, and a new
  route needs no writer. A malformed identifier and a missing resource,
  which REQ-01-707 wants alike, have one text by construction.
- Compatibility and migration: no status, code, detail, retry hint or
  schema changes. Callers that compare the text break; the text was never a
  promise, and GD-13 says so. No stored data changes, but a job that ended
  before keeps its message.
- Risk if left: an analyst reads a code where a sentence belongs, and the
  copies drift further: some pass a conflict or a retry hint on, and some
  drop it.
- Passes when: no error answer and no failed job has its code, or any text
  with an underscore, as its message, but for the `internal_error` of
  REQ-01-229; a code without a text fails generation; one writer is left;
  only `message` differs in the frozen fixtures; the workbook shows a
  sentence; and nothing in the browser decides by an error's text.

**G-30. The strip of tables cuts the focus ring of its tabs (found by WS-23,
section 8.29). CLOSED on 2027-01-01: built and landed (section 8.30).**

- Finding: the strip scrolls, so it clips what lies outside its box, and a
  tab's focus ring lies 2 px outside the tab. Seen in the browser at 1280 by
  720 with a tab focused by key: with one table nothing of the ring shows,
  with two the first tab shows one side of it. The strip's style is older
  than WS-23 and was not changed by it.
- Design: §12.2 gives a tab the shared focus ring, and §14.1 asks that focus
  be visible.
- Area: implementation (the strip's style and the amount `ViewTabs` scrolls)
  and a browser check. No text changes.
- Remediation, tried by restyling the page: 4 px of padding with a margin of
  -4 px. The whole ring then shows, and no row of the header changes its
  height. `ViewTabs` must then leave those 4 px beside the tab it scrolls to.
- Risk if left: an analyst who works by keyboard does not see that focus is
  on a table's tab.

**G-31. A browser test's wait ends when the page drops an answer (found at
WS-21's landing, section 8.27). REPAIRED by WS-25 (section 8.33) and
landed.**

- Finding, proven in scratch: a wait whose condition reads an answer's body
  fails by itself when the page drops that answer for a newer one
  ("No data found for resource with given identifier"). The Cisco Flow
  Search test has two such waits (`network-flow.spec.ts`, lines 2279 and
  2292). Of 191 waits and listeners in the browser tests, one more reads a
  body, in `keyboard.spec.ts`, and is guarded.
- Remediation: a helper beside `settledRequest.ts` that looks at matching
  answers by address and status, reads each body once, passes over one
  that the page dropped, and returns the body it accepted. The three waits
  use it. A body that arrives and is not what its contract says still
  fails the test.
- Area: tests.
- Rationale: a guard at each wait would repair two lines and leave the next
  author to know why. These tests also read the accepted answer a second
  time, which can fail in the same way; a helper that returns the body ends
  both.
- Long-term benefit: one right way to wait for a state that the server
  reports.
- Compatibility and migration: none.
- Risk if left: a run fails now and then on a busy computer, and someone
  looks for a fault in the product.
- Passes when: a scratch case that drops the first answer passes with the
  helper and fails without it; no condition in the browser tests reads a
  body; and the Cisco row passes ten repeats.

**G-32. Nine unit tests read a screen before React has finished with it
(one found at WS-21's landing, six by planning, two by WS-25). REPAIRED by
WS-25 (section 8.33) and landed.**

- Finding, proven by delaying React's scheduler from a scratch
  configuration: a test that has found an element goes on at once, while an
  effect of the same render may still be due. At 15 ms, 6 of the 2,011 unit
  tests fail; at 60 ms, in the four files concerned, 7 do. With no delay
  those files pass.

| Test file | Lines that read too early |
| --- | --- |
| `reportBuilder/drawer/ScreenshotPicker.test.tsx` | 237, 263 |
| `reportBuilder/editor/SlideEditor.test.tsx` | 2183, 2277, 2810 |
| `networkFlow/NetworkAnalysisWorkspace.test.tsx` | 2101 |
| `workbook/inspector/presentation/WorkbookInspectorPresentation.test.tsx` | 915 |
| `workbook/navigation/useWorkbookWorkbench.test.tsx` (found by WS-25) | 232, 1115 |

- Remediation: each test waits for the thing it reads. In the picker's
  test support, `reveal()` waits until an element it matches is observed
  and fails with a message where none is. Today it does nothing then, and
  the test fails later for a reason that is not the cause.
- Area: tests and one test support file. No product fault was found: the
  picker shows its preview however late the effect runs.
- Rationale: a longer timeout or a retry would hide the next one.
- Long-term benefit: these tests stop depending on how busy the computer
  is, and the delayed run finds the next such test on demand.
- Compatibility and migration: none.
- Risk if left: as for G-31.
- Passes when: the whole unit suite passes with the scheduler delayed by 15
  and by 60 ms, and a planted fault in each repaired behavior still fails
  its test.

**G-33. A tag can go to other Timeline records than the ticked ones (found
by WS-25). REPAIRED by WS-25 (section 8.33) and landed.**

- Finding, proven by a unit test with no delay: the bulk tag controller
  (`useTimelineBulkTagController.ts`) kept the selection twice, as React's
  state, which the screen shows, and as a record that an assignment reads.
  The function that prunes departed rows wrote that record while React
  applied it, which can be after a newer choice. In the moment between new
  rows and the next render, a row that the analyst unticks still got the
  tag, and rows that they tick were refused with "Select records to assign
  this tag." It lasted until the rows or the selection changed again.
- Rule broken: REQ-03-297 of Core 03, by which an assignment acts on "the
  complete intended set". No text changes.
- Remediation: one record. An assignment and its blocking reason read the
  selection that the last render showed.
- Area: implementation (browser) and tests.
- Rationale: two records of one thing need an order between their writers,
  and React promises none. A guard at the button would compare the two and
  leave both.
- Long-term benefit: what is ticked is what is tagged, by construction.
- Compatibility and migration: none. No route, request or stored row
  changes, and a tag already given stays.
- Risk if left: rare and silent; a wrong tag on a record of an incident.
- Passes when: the new unit test passes in both directions and fails on the
  old controller, and the Timeline's bulk tag rows pass.

## 6. Decisions for the maintainer

Q-1 to Q-11 and Q-13 are answered; WS-0 raised Q-8, WS-1 Q-9 and Q-10, WS-2
Q-11 and WS-4 Q-13. Q-12 and Q-14 to Q-19 are answered too, each in its entry,
and so are Q-20 to Q-22, raised on 2026-12-31 by the plan of section 8.22.
Q-23, raised on 2027-01-01 by the plan of section 8.32, is answered too. The
maintainer answered Q-2 on 2026-12-27. Asked the same day "Take my
recommendations for the other six decisions?", the maintainer answered "Take
them all", which settles Q-1 and Q-3 to Q-7 as recommended. No answer adopts
specification text: each unit of section 7 is still adopted by name.

- **Q-1. Does the 500 and 1,000 bound apply to marks in a drawing?**
  Recommendation: no. The bound was written for elements mounted in the
  page, where each costs layout and memory, and a canvas is one element.
  GD-1 then says so in words: the bound binds the lists, and the drawing has
  a bound of its own (Q-5). If the answer is yes, the drawing holds at most
  500 vertices and 1,000 edges of a result, the plan loses most of its
  purpose, and a smaller library would do.
  **Answered 2026-12-27: no.** The bound binds the lists. GD-1 says so in
  words, and the drawing has the bound of Q-5.
- **Q-2. What is shown where the browser has no WebGL 2?** Form A: the lists
  alone, with a sentence that says why. Form B: a second renderer on the
  2D canvas. Form C: a library that draws on the 2D canvas everywhere, which
  is Cytoscape.js, in Sigma's place. Recommendation: form A, on one
  condition that only the maintainer can state, which is that analysts'
  browsers have graphics acceleration. Form B doubles the drawing code.
  Form C works on every machine and is slower: Cytoscape's own figures are
  3 frames a second at 3,200 vertices and 68,000 edges on the 2D canvas. If
  analysts commonly work through a remote desktop without acceleration,
  form C is the better plan and this one is redrawn around it.
  **Answered 2026-12-27: form A.** Asked "Do analysts' browsers reliably
  have graphics acceleration (WebGL 2)?", the maintainer answered "Yes,
  they do". The recommendation's condition holds. Where a browser gives
  no WebGL 2 context, the Graph view shows the lists alone with a sentence
  that says why (G-5). Forms B and C are not planned. The answer is about
  analysts' browsers; whether the harness's browser gives a context is
  still WS-0 item 2 (K-1).
- **Q-3. What does one line stand for?** Form A: one line for each pair of
  endpoints and direction display, as wide as the pair's summed row count;
  selecting it lists its edges, one per port and protocol, and each of
  those selects as today. Form B: one line for each edge, with no bundling.
  Recommendation: form A. Under form B forty edges between two endpoints
  are forty lines on one path. Form A adds a sum made in the browser, and
  NF-REQ-054d forbids "client aggregation behavior" in a sentence about
  grid rows; GD-1 has to say in words that the sum is presentation over one
  accepted result and is never sent or stored. If that is unwelcome, form A
  keeps one width for every line and states the number of edges in the
  line's label.
  **Answered 2026-12-27: form A,** with the summed row count as the width.
  GD-1 states that the sum is presentation over one accepted result.
- **Q-4. Where does the drawing sit?** Recommendation: the Graph view shows
  one presentation at a time, `Drawing` or `Lists`, chosen by a two-way
  switch built from the Button family's `selected` variant; the contributor
  drawer stays beside either. The alternative, both side by side, leaves
  each too little room at 1280 by 720 with the drawer open. The switch
  starts on `Drawing` when one can be shown and is not remembered across a
  reload, as Table 7-C remembers no selection.
  **Answered 2026-12-27: the two-way switch.**
  **Corrected the same day, while GD-2 was drafted:** the control is two
  tabs, not two `selected` buttons. Design §12.2 keeps a toggle button for
  a tool or a property of the selection and gives the tab family to a
  control that "selects a surface or a section", which this one does. The
  recommendation was written before that rule was read. What was decided
  stands: one presentation at a time, `Drawing` first when one is shown,
  nothing remembered across a reload.
- **Q-5. How large a result is drawn?** Recommendation: up to the default
  caps, 5,000 vertices and 10,000 edges, if WS-0 measures that as usable;
  otherwise the largest size that is. A larger result, which only a
  deployment with raised caps can produce, shows the lists with a sentence
  that gives its size and the bound.
  **Answered 2026-12-27: the default caps,** unless WS-0 measures them as
  unusable, in which case the largest usable size.
  **After WS-0, 2026-12-27:** the caps draw, and nothing measured them as
  unusable, so the bound stays. Two things are not settled by that. The
  harness's browser draws in software and moves a drawing at the caps at
  4 to 6 frames a second; no accelerated browser was reached, so the
  speed an analyst would see is unmeasured. And what the fitted view
  shows at that size is Q-8.
- **Q-6. May the Graph view stop asking for example row references?**
  Recommendation: yes, if the reading G-11 names finds no reader. It needs
  no adoption: the request member and its default are unchanged, and the
  client states `false` where it states `true` today.
  **Answered 2026-12-27: yes,** once the reading G-11 names is done.
- **Q-7. Is a timed criterion wanted?** Recommendation: no. The measurement
  row is informative, like the five Network Flow has. A timed criterion
  needs a Core 04 predicate and an entry in Core 05's timed list, and the
  figure to bind is not yet known.
  **Answered 2026-12-27: no timed criterion.**
- **Q-8. What does a drawing of thousands of lines show at the fitted
  view?** Raised by WS-0 on 2026-12-27. With GD-2's sizes the
  fitted view is one mass from about 2,000 vertices (section 8.2, items 11
  and 12). Form A: GD-2 as drafted, so a large drawing reads only after
  the analyst zooms in or selects. Form B: above a stated number of
  lines, the least vertex diameter is 3 CSS px, line widths run from 1 to
  3 CSS px, and a line that is neither pointed at, selected nor joined to
  the selection is drawn at a stated opacity under 1. Form C: the
  drawing's bound falls to 500 vertices and 1,000 lines, where the
  drafted sizes read. Recommendation: form B. It is the one variant that
  showed busy vertices, their spokes and the clusters of leaves at the
  caps, and it keeps the bound of Q-5. Its cost is a rule Design does not
  have: one faint line is about 1.6:1 against the surface, so the 3:1
  pair for a line would bind a line at full strength only, and GD-2 would
  say that a faint line carries meaning as part of a mass and never
  alone. Form C leaves out the results that most need a picture. The
  figures of form B come from one synthetic graph and want a look at a
  real result before they are fixed.
  **Answered 2026-12-27: form B.** Asked "Take form B for Q-8, fainter
  and thinner lines in a large drawing?", the maintainer answered "Take
  form B". The figures, chosen the same day from further captures
  (section 8.2, "After Q-8"): a drawing of more than 1,000 lines has
  vertex diameters from 3 to 22 CSS px, line widths from 1 to 3 CSS px
  and lines at an opacity of 0.25, with selected, pointed-at and joined
  lines at full opacity. The row follows the result, not the zoom. They
  are still first values from the synthetic graph.
- **Q-9. Are the line widths of Design §13.1 the stated ones or the ones
  that were looked at?** Raised by WS-1 on 2026-12-27. Every picture of
  section 8.2 drew a line at half its stated width, because Sigma draws a
  line at half its `size` (section 8.4). The table adopted from those
  pictures says 1 to 5 CSS px, and 1 to 3 CSS px at opacity 0.25 above
  1,000 lines. Form A: keep the table, look at true widths on a real
  result before WS-2 builds the sizes, and change a figure then if it
  reads worse. Form B: halve the table's widths now, to what the pictures
  showed (0.5 to 2.5, and 0.5 to 1.5). Recommendation: form A. A line
  under one pixel wide is drawn as a fainter line a full pixel wide, so
  it reads as a weaker color and not as a thinner line, and it looks
  different from one screen to the next. WS-1 is not affected: it draws
  every line at a true 1 CSS px, the resting width Design states. Either
  way a figure changes only by an adopted Design amendment.
  **Answered 2026-12-28: form A.** Asked "Want me to start WS-2 with
  Design's stated line widths kept?", the maintainer answered "Yes, start
  ws-2". WS-2 builds the table as stated. The widths were seen at their
  true size in the product on two test results, and no figure changed
  (section 8.6). No analyst's data was drawn.
- **Q-10. Does the Graph view collapse its query controls when its panel
  has too little room?** Raised by WS-1 on 2026-12-27 (G-12). Form A:
  yes, by the Rows view's rule, with the least stated in Design. Form B:
  the panel's floor falls so that it fits the work area; nothing scrolls,
  and at 1280 by 720 the drawing's region is about 130 px tall. Form C:
  leave it, and the analyst scrolls the work area. Recommendation: form
  A.
  **Answered 2026-12-28: the controls are collapsed at every size.** A
  probe first measured the Graph view at eight window sizes (section
  8.9). It showed that form A as written above cannot hold. With the
  controls collapsed the panel still has less than 24rem at 1024 by 640,
  768 by 720 and 768 by 640, and its floor makes the work area scroll at
  all three. The question was put again with the figures and four
  choices: collapsed always; collapsed where the open controls leave the
  region less than 24rem; form B; form C. Asked "When should the Graph
  view's query controls be collapsed?", the maintainer answered "Always
  (Recommended)". The panel's floor goes with it. GD-5 (section 7.5)
  states it and was adopted the same day as Design 0.25.0.
- **Q-11. Does a label stay off a vertex as busy as its own?** Raised by
  WS-2 on 2026-12-28 (section 8.6, "Labels in a dense drawing"). By the
  rule as Design states it, a result with many vertices of one small
  count is covered in labels, and the labels of the least busy vertices
  lie on the busiest. Form A: adopt GD-4 (section 7.4). A label offered
  in descending flow count is also not drawn where it covers part of a
  vertex whose flow count is at least its own vertex's. Form B: keep
  Design's sentence. The build's one condition and its test cases go,
  and the row for a large drawing finds its two busiest vertices another
  way. Form C: form A, and a stated clear distance between two labels as
  well. Recommendation: form A. It is one condition with no figure in it,
  and on the test result of 1,002 vertices it left a label on each of the
  two busiest vertices, along the right rim of each cluster and in the
  clear band round each hub. Form C needs a figure, and no picture has
  been looked at for one. WS-2 is built with form A's rule and does not
  land before this is answered, since the product would carry a rule
  Design does not state.
  **Answered 2026-12-28: form A.** The maintainer's instruction was "Do
  step 1, then stop: Adopt GD-4 into Design: a label stays off a vertex
  as busy as its own (Q-11, form A)". GD-4 is adopted as Design 0.23.0
  (section 7.4).
- **Q-12. Where does a label go that the region's edge cuts?** Raised by
  WS-2 on 2026-12-28. A label lies to the right of its vertex, the
  library's default, and Design names no side. The rightmost vertex of a
  fitted drawing has its label past the region's edge or under the
  contributor drawer. Form A: a label lies to the left of its vertex
  where the region has no room for it on the right, stated in Design.
  Form B: the fitted view keeps room on the right for the widest label.
  Form C: leave it, since every address is in `Lists`. Recommendation:
  form A. Form B gives up drawing width for every result to serve one
  label, and an IPv6 address is several times as wide as the addresses
  looked at. Not built. It needs a Design sentence first, as a unit of
  section 7.
  **Answered 2026-12-29: form A.** Asked "Where should such a label
  go?", the maintainer answered "Left of its vertex (Recommended)", only
  where the right side has no room for the whole label.
- **Q-13. How much room does the saved result viewer give its two
  presentations, and where does its drawer open?** Raised by WS-4 on
  2026-12-28 (section 8.7). Design gives the Graph view one region for
  both presentations beside the contributor drawer and says of the
  viewer only that it "has the same two tabs". Form A: as built. The two
  presentations share a box at least 24rem tall inside the result card,
  and the drawer opens below the card. At 1440 by 900 the card runs past
  the window, and a press on a mark opens the drawer out of sight. Form
  B: the viewer takes the exploration panel's arrangement, one region for
  both presentations with the drawer beside it, stated in Design with
  WS-7's unit. Form C: the lists take their own height and only the
  drawing takes the box, so choosing a tab moves what lies below.
  Recommendation: form B, decided with Q-10 and built with WS-7. Both are
  the same question of room, and a drawing is of little use where a
  press shows nothing. The build is form A until then.
  **Answered 2026-12-28: form B.** Asked "How should the viewer arrange a
  saved result?" with the probe's figures (section 8.9), the maintainer
  answered "Like exploration (Recommended)". GD-5 (section 7.5) states
  it and was adopted the same day as Design 0.25.0. WS-7 builds it.
- **Q-14. Does the saved result viewer follow Design's selection rules
  for exploration?** Raised by WS-4 on 2026-12-28 (section 8.7, "Found
  and not built"). Design states three for unsaved exploration: a bucket
  change clears the object interaction, the selected object's identity
  is shown with its temporal context, and a selection on a list page not
  shown is said to be off-page and has `Reveal selected object`. The
  viewer has none of the three, as before the drawing. Form A: the
  viewer follows them, by a Design unit that states them for both, built
  as a step of its own. Form B: the viewer stays as it is.
  Recommendation: form A. One drawing with two hosts is easier to learn
  with one set of rules, and since the drawing a selection can be of an
  object that `Lists` does not show.
  **Answered 2026-12-29: form A.** Asked whether a saved graph should
  follow the three rules, the maintainer answered "Yes, same rules
  (Recommended)", by a Design unit adopted by name before it is built.
- **Q-15. Which mark answers a press where several hit areas hold the
  point?** Raised by WS-5 on 2026-12-28 (section 8.8); WS-2 and WS-4 left
  it for the proof at the caps. Design gives each mark a hit area 4 CSS
  px beyond its drawn edge and speaks of "the mark under the pointer".
  At the fitted view of a result at the caps the hit areas of 5,000
  vertices come to about thirteen times the area they lie in, so nearly
  every point is in several. Form A: as built. The library's picking
  image decides; which of two overlapping vertices that is was not read.
  Form B: a vertex before a line, and of two vertices the busier, which
  is also drawn over the other, so that the mark seen on top is the mark
  that answers. Form C: the mark whose center, or whose line, is nearest
  the pointer. Recommendation: form B. It is GD-4's order for labels,
  it makes the picture and the press agree, and it is a draw order and
  no new computation. It needs a Design unit.
  **Answered 2026-12-29: a form D, the mark that is seen.** The library
  was read before the question was put, and form B does not do what it
  says. The picking image is painted in the order the marks are drawn,
  each vertex with its margin of 4 CSS px and with nothing blended. So
  the margin of a vertex drawn later covers the edge of the vertex
  drawn before it, and a press on that edge selects the later one. That
  is the cause of the misses WS-2 found. A draw order by flows changes
  which of two vertices is covered and not that one is. The drawn order
  itself is the result's own order today and not one by flows. Form D:
  the vertex whose drawn shape holds the point answers, the topmost of
  them where several do; where none does, the vertex whose drawn edge is
  nearest within the margin; and a line only where no vertex answers.
  The draw order stays. Asked "Which mark should answer?", with form D
  as "The mark you see (Recommended)" beside forms B and A, the
  maintainer answered with it.
- **Q-16. Does the remedy of G-13 come into this plan?** Raised by WS-5
  on 2026-12-28 (section 8.8). Section 1 puts the server's cost per
  query out of scope. Form A: it comes in as a workstream of this plan,
  server work in the Network Flow module, started on the maintainer's
  word. Form B: it goes to a plan of the module's own. No other tracker
  plans it today: the trackers in the main checkout, untracked ones
  too, were searched for the read's function and file, and the one that
  names them, the closure follow-on tracker, cites the read as a
  pattern for the rows route. Form C: it is left. Recommendation:
  form A. The row that measures it is here, and the change is small and
  changes nothing sent.
  **Answered 2026-12-29: form A.** Asked "Should this plan fix it now,
  as server work (WS-13)?", the maintainer answered "Yes, start it now
  (Recommended)".
- **Q-17. Is a large answer compressed on the wire?** Raised by WS-5 on
  2026-12-28 (section 8.8). A graph answer at the caps is 28.5 MB and is
  sent as it is; the server's row measured it at 4.6 MB under gzip. A
  search of the Core and of the Network Flow NLSpec found one sentence
  on compression that is not about archives or stored rows, the
  WebSocket's "Compression remains disabled", and none on an HTTP
  answer. The decision belongs to the platform's owner and not to this
  plan: an answer that holds a secret beside text a third party chose
  can leak through its compressed length. Form A: this plan hands the
  figure to the platform's owner and builds nothing. Form B: it is
  left. Recommendation: form A. On one host the transfer is 0.7 s of the
  opening; at 20 megabits a second it would be about 11 s, by
  arithmetic.
  **Answered on 2026-12-30: form A**, by the maintainer's "Do step 1, then
  stop: WS-14: write up the graph answer's size for the platform's owner;
  builds nothing (Q-17)". Handed over by section 8.19.
- **Q-18. Where do a saved result's paused observation and failed load
  stand?** Raised by WS-7 on 2026-12-29 (section 8.9). Each is a
  sentence with a recovery command: `Resume updates`, `Retry result` or
  `Reload saved graph`. Each comes on its own while a result may be
  shown, takes a row above the presentations' region, and so makes the
  region smaller and moves every drawn mark. GD-5 has the region take
  "the block size that the result's rows above it leave" and says
  nothing of rows that come and go. Design says "Editing controls,
  errors and required recovery content MUST NOT be truncated", so they
  cannot join the result's one line of state. Form A: as built, a row
  above the region. Form B: under the list of saved graphs with what
  the operations report, which a long list puts out of view. Form C:
  the sentence over the region's top edge, which covers marks.
  Recommendation: form A until an analyst has met one of them. No
  browser row reaches either state with a drawing shown.
  **Answered on 2026-12-30: above the drawing, but compact.** Put again
  with measured figures, which withdrew the recommendation of form A as
  built and corrected two statements above (section 8.16). The answers
  offered were the top of the list's column, which was recommended; a
  compact row above the region; the sentence over the region's top edge;
  and the row as built, with an exception to `D-AC-117`.
- **Q-19. Which rows above a drawing are merged, so that a saved temporal
  result keeps its drawing?** Raised by WS-12 on 2026-12-30 (section
  8.17). At 768 by 640 with the drawer open the drawing of a saved
  temporal result has no block size, which `D-AC-117` forbids. Four
  changes were measured. (1) `Fit` stands beside the tabs. (2) The bucket
  row is compact: `Previous`, the bucket's number and `Next` on one line,
  its range and counts below in the metadata size. (3) The active table's
  import facts are not shown in the Graph view; the rows and the rejected
  view keep them. (4) The sentence "Saved graphs use their saved queries"
  leaves the query band. Form A: all four, the only form that holds the
  rule in every state measured. Form B: (1) and (2), which hold it but
  where the updates are paused as well. Form C: as built, with an
  exception to `D-AC-117` drafted for adoption. Recommendation: form A.
  Its third change rests on a reading: Table 7-A of the Network Flow
  NLSpec has the workspace contain the diagnostics summary and names no
  view. Any form but C moves the marks of the drawings it touches, and
  their goldens.
  **Answered on 2026-12-30: form A**, by the maintainer's "All four
  changes". They were told that the choice also approves the reading of
  Table 7-A. Built by section 8.18.
- **Q-20. Where does the limit on contributing rows stand among a graph's
  limits?** Raised on 2026-12-31 by the plan of section 8.22. NF-REQ-138
  orders four limits, vertices, edges, the digits of the byte sums and
  those of the packet sums, "after filter/time selection", and names no
  place for the rows that contribute. Today a graph past the rows and the
  vertices names whichever its rows reach first. Form A: rows first. They
  are the size of the selection itself, which the order comes after, so
  the reason never depends on how the rows are read. A graph over its
  vertices is then refused once its rows are read or their limit is
  passed. Form B: rows end the read. A vertex excess met before that is
  reported at once, which is quicker, and for a selection past both limits
  the reason still follows the order of reading. Form C: the text changes
  to what is built, the first limit passed in the order of reading. That
  changes an order the text fixes, which Table 1-A makes a contract major,
  and leaves the digits' figure without a meaning. Recommendation: form A.
  In every form that keeps the text, a graph past its edges is read on
  until its vertices are known. WS-17 measured the cost over 400,000 rows
  (section 8.23): a refusal for vertices takes 0.8 s in form A and 0.6 s
  in form B, and one for edges 1.6 to 1.8 s in both. Form B's gain is a
  fifth of a second, because the database sorts every row before it gives
  the first.
  **Answered on 2026-12-31: form A**, by the maintainer's "Rows first
  (Recommended)". GD-9 states it (section 7.9).
- **Q-21. How is the arrowhead's hit area brought to Design's 4 px?**
  Raised on 2026-12-31 by the plan of section 8.22 (G-21). Form A: the
  drawing gives the library a head of its own, about 20 lines, which goes
  when a release of the library measures its own. Form B: the fault is
  reported to the library's authors and nothing is built until they
  release a repair. Form C: it is left. Recommendation: form A, because
  the rule is adopted and the repair stays in the one folder that knows
  the library. The report of form B is worth making beside it, and is made
  only on the maintainer's word, since it publishes text outside the
  project.
  **Answered on 2026-12-31: form A**, by the maintainer's "Our own
  arrowhead (Recommended)". The answer is not a word to report the fault
  to the library's authors, which the question said.
- **Q-22. Does this plan also repair the server's error texts (G-25)?**
  Raised on 2026-12-31 by the plan of section 8.22. It is a breach of Core
  REQ-01-229 that no analyst sees once G-24 is built. Form A: yes, in the
  same freeze of fixtures as G-20. Form B: it is recorded and left.
  Recommendation: form A. Ten fixtures hold the breach in place, three of
  them are frozen again for G-20 in any case, and the repair is one table.
  **Answered on 2026-12-31: form A**, by the maintainer's "Yes, fix it
  here (Recommended)".

- **Q-23. How far does the repair of error texts go (G-29)?** Raised on
  2027-01-01 by the plan of section 8.32. Form A: every error answer of the
  server and the two jobs, and the workbook shows the server's sentence for
  a refused change. Three screens (account, deployment users, incident
  landing) go on printing the code on a line of its own, as they do today,
  and the workbook goes on naming a reason token after its sentence.
  Form B: form A, and no code or reason token on any screen. That needs a
  Design unit, and work and goldens in areas of other owners. Form C: it is
  recorded and left. Recommendation: form A. It mends the breach of Core at
  its cause. Whether a screen should name a code or a reason at all is a
  question of its own, and nothing in form A stands in its way. **Answered on
  2027-01-01 with form A ("Server and workbook"), and adopted text by name
  apart from it: GD-13, section 7.13.**

### 6.1 Settled by recommendation

The maintainer overturns any of these by saying so.

- **D-1. Sigma 4.1.4, not 3.0.3.** Version 4 is the line that receives
  releases; the last 3.x is of April 2026. Version 4.0.0 is eleven weeks
  old, so the pin is exact and WS-0 runs it before anything is built
  (K-3).
- **D-2. The project's own React component, not `@react-sigma/core`.** The
  component creates one instance, feeds it and ends it. A binding package
  would add a dependency and a second owner of that lifecycle.
- **D-3. A module worker of the project's own, with the layout package's
  main function.** F-3 gives the reasons.
  **Corrected 2026-12-27 by WS-0 item 4:** the worker keeps the layout's
  matrices and calls the package's `iterate` function, and the page
  builds the matrices with the package's `helpers.graphToByteArrays`.
  With the main function called once a slice, the positions depended on
  the slice length. The worker stays the project's own module.
- **D-4. No vertex dragging and no rotation.** A drag is a pointer action
  that needs a keyboard path, and a moved vertex is state that Network Flow
  may not store. The view moves and zooms; vertices stay where the layout
  put them.
- **D-5. Start positions come from vertex identifiers.** No random function
  is called, and each edge is added with its own identifier as its key, so
  Graphology's one random call is never reached.
- **D-6. No color by protocol, port or table.** Design §13.1 forbids a
  scale of Network Flow's own.
- **D-7. One folder may import the three packages.** A lint rule holds it,
  as one holds CodeMirror.
- **D-8. Sigma's gesture hint is not shown.** It brings style rules and a
  color of its own.
- **D-9. No image is drawn on a mark.** The code path that fetches an
  address is then never called, and WS-0 checks whether it stays out of the
  built chunk.

## 7. Specification units

GD-1 and GD-2 were drafted on 2026-12-27, and WS-0 ran the same day
(section 8.2). After the answer to Q-8, GD-2 was redrafted: a table of
sizes by the number of lines, the faint-line rule, a sentence on a
label and the ring, and one more criterion. One sentence of GD-1 was
narrowed with it, because it forbade what GD-2's sizes need. GD-3 is not
needed, since the browser lane gives a WebGL 2 context.

**Both units were adopted on 2026-12-27** on the maintainer's "Adopt
both": Network Flow 11.4.0 and Design 0.20.0, under the Appendix J
record "Network Flow graph drawing GD-1 and GD-2". The `Now` quotes of
sections 7.2 and 7.3 give the text before adoption, and the `Proposed`
blocks are in the adopted documents word for word. Read the adopted
documents, not this section, for what governs.

GD-4 was drafted on 2026-12-28 from what WS-2 saw (section 7.4). The
maintainer adopted it the same day as Design 0.23.0, under the Appendix J
record "Network Flow graph drawing GD-4".

GD-5 was drafted on 2026-12-28 from the answers to Q-10 and Q-13
(section 7.5). The maintainer adopted it the same day as Design 0.25.0,
under the Appendix J record "Network Flow graph drawing GD-5".

GD-6, GD-7 and GD-8 were drafted on 2026-12-29 from the answers to Q-15,
Q-12 and Q-14 (sections 7.6 to 7.8). The maintainer adopted them the same
day as Design 0.28.0, under the Appendix J record "Network Flow graph
drawing GD-6, GD-7 and GD-8".

GD-9 to GD-12 were drafted on 2026-12-31 for the plan of section 8.22
(sections 7.9 to 7.12). The maintainer adopted them the same day, GD-9 as
Network Flow 11.6.0 and the other three as Design 0.30.0, under the
Appendix J record "Network Flow graph drawing GD-9, GD-10, GD-11 and
GD-12".

| Unit | Document | Change | Waits on | Serves | State |
| --- | --- | --- | --- | --- | --- |
| GD-1 | Network Flow NLSpec | A new §7.5 with NF-REQ-054h, the graph drawing; a Table 1-A class that makes it a minor version; a Table 4-A scope row; the Table 7-A Graph panel row; a pointer in NF-REQ-054d; the mounted bound of NF-REQ-199 and NF-AC-120 named as the object lists'; a new NF-AC-131. | Nothing | G-1, G-3, G-5, G-7, G-8 | **Adopted 2026-12-27** as Network Flow 11.4.0 |
| GD-2 | Design §13.1, §14.3, §18 | Eleven paragraphs and one table of §13.1 on the drawing's tabs, marks, sizes by number of lines, labels, selection, faint lines, keys, motion, states and colors; five contrast rows; five criteria rows. A Design minor. | Nothing | G-4, G-5, G-6 | **Adopted 2026-12-27** as Design 0.20.0 |
| GD-3 | Testing Harness NLSpec | Only if WS-0 finds that the browser lane gives no WebGL 2 context: the clause that fixes how the lane's browser is launched. | Nothing | G-10 | Not needed: the lane gives a context (WS-0 item 2) |
| GD-4 | Design §13.1, §18 | One sentence of §13.1 on what a label may cover, and the pass and failure cells of `D-AC-113`. A Design minor. | Nothing | G-4 | **Adopted 2026-12-28** as Design 0.23.0 |
| GD-5 | Design §13.1, §18 | Two paragraphs of §13.1 on the Graph view's closed query controls and the room of the Graph view and of the saved result viewer, and the criterion `D-AC-117`. A Design minor. | Q-10, Q-13 | G-12 | **Adopted 2026-12-28** as Design 0.25.0 |
| GD-6 | Design §13.1, §18 | Three sentences of §13.1 on which mark answers a press where hit areas overlap, and the criterion `D-AC-118`. A Design minor with the other two. | Q-15 | G-14 | **Adopted 2026-12-29** as Design 0.28.0 |
| GD-7 | Design §13.1, §18 | Two sentences of §13.1 on the side of its vertex a label lies on, and the criterion `D-AC-119`. A Design minor with the other two. | Q-12 | G-15 | **Adopted 2026-12-29** as Design 0.28.0 |
| GD-8 | Design §13.1, §18 | One paragraph of §13.1 on a selection in the saved result viewer, and the criterion `D-AC-120`. A Design minor with the other two. | Q-14 | G-16 | **Adopted 2026-12-29** as Design 0.28.0 |
| GD-9 | Network Flow NLSpec | NF-REQ-138, NF-REQ-172 and NF-REQ-192: the whole order of a graph's limits, and an answer that does not follow the order of reading; a Table 1-A class for an error answer brought to adopted text; a new NF-AC-132. An NLSpec minor. | Q-20 | G-20, G-25 | **Adopted 2026-12-31** as Network Flow 11.6.0 |
| GD-10 | Design §10.8, §13.1, §18 | A family of errors for a request refused for a limit, one paragraph of §13.1 on the words of a failure, and the criterion `D-AC-121`. A Design minor. | Nothing | G-24 | **Adopted 2026-12-31** as Design 0.30.0 |
| GD-11 | Design §13.1, §18 | One paragraph of §13.1 that makes four opened lists popovers of §12.6, and the criterion `D-AC-122`. A Design minor. | Nothing | G-23, G-26 | **Adopted 2026-12-31** as Design 0.30.0 |
| GD-12 | Design §13.1, §18 | One paragraph of §13.1 on the active table's tab, and the criterion `D-AC-123`. A Design minor. | Nothing | G-22 | **Adopted 2026-12-31** as Design 0.30.0 |

### 7.1 How the drafts are written and checked

- Form. Each part quotes the adopted words under `Now` and the unit's own
  under `Proposed`. Where a part only adds text, `Now` quotes the adopted
  line it is placed beside, which stays as it is. Words outside the quotes
  are notes and are not offered.
- Place. Network Flow is an adopted subsystem NLSpec, so its proposed text
  stays in this tracker. The Design part stays here too while other
  sessions edit Design.
- Source of the quotes. A script took every `Now` quote from the adopted
  file itself, so no quote was retyped.
- Check. A second script reads this section and the two adopted files. It
  finds each `Now` quote exactly once in its file with white space
  normalized; scans every `Proposed` block of GD-2 for the excluded words
  of Design §2.1; requires a statement class on each of GD-2's paragraphs
  and omission behavior beside its one **MAY**; finds every token GD-2
  names in Design's front matter; finds every requirement, table,
  property, section and variant the units cite; finds the new identifiers
  free; and computes each proposed contrast pair from the token values.
  Run on 2026-12-27 after the redraft for Q-8, over 11 `Now` quotes,
  11 `Proposed` blocks, 15 token references, 44 citations and 5 pairs:
  every check passed. Given a copy with one word of a `Now` quote
  changed, an excluded word, a paragraph without a statement class, a
  token that does not exist and a section that does not exist, it failed
  on all five. It proves the quotes and the citations, not that the
  proposed text is right.
- Where the script is. `gd_check_units.py` is in the session's scratch
  folder, which is not kept. The first copy was lost when the host reset
  on 2026-12-27, and the check was rewritten from this description for
  the redraft. It is run again before a unit is applied, since another
  session may have moved a quoted line.
- Identifiers. NF-REQ-054h, NF-AC-131 and D-AC-109 to D-AC-113 were free on
  2026-12-27. NF-AC-130 is in use, as a criterion written under
  NF-REQ-225 and not as a row of Table 23-A. The apply step checks again
  and takes the next free ones.
- Versions. Neither unit names a version number. The apply step reads the
  current one from each file and writes the next minor.
- Adoption. A unit is adopted by name. Applying it means its replacements,
  made by matching the quoted words; the version steps its section lists;
  one Appendix J §J.1 record and one §J.2 row; and the recheck of section 2
  before a file is written.

### 7.2 GD-1, the graph drawing in the Network Flow NLSpec

Part 1, Network Flow NLSpec Table 1-A. Now:

> | New workspace entry behavior that adds no route, request member, response member, error code, closed wire token, persisted resource, or state, and changes no existing default | Increment minor version. |

Proposed, added after it:

> | New presentation of an existing result in the workspace, including which presentation is shown first, that adds no route, request member, response member, error code, closed wire token, persisted resource, or state, and changes no default of a request, response, limit, or stored resource | Increment minor version. |

Part 2, Network Flow NLSpec Table 4-A. Now:

> | Workspace entry seed | Current. NF-REQ-054g admits one entry target, `network_flow.endpoint_ip`, handed over by a Core record-context entry. | Any other target, an invalid value, or a workspace with no active table gives an unseeded load. No deep link, URL parameter, stored state, or server resource carries a seed. |

Proposed, added after it:

> | Graph drawing | Current. NF-REQ-054h defines a drawing of an accepted graph result as a second presentation beside the object lists. | Where NF-REQ-054h shows no drawing, the object lists are the complete presentation. Positions are never stored or sent, and no image export exists. |

Part 3, Network Flow NLSpec Table 7-A. Now:

> | Graph panel | Displays the derived graph for the current `network_flow_graph_query`. It is unavailable until at least one active table exists. |

Proposed:

> | Graph panel | Displays the derived graph for the current `network_flow_graph_query` in the two presentations of NF-REQ-054h: the object lists and the graph drawing. It is unavailable until at least one active table exists. |

Part 4, Network Flow NLSpec §7, a new subsection before this heading. Now:

> ## 8. Table-tab lifecycle and table registry

Proposed, added before it:

> ### 7.5 Graph drawing
>
> **NF-REQ-054h**
> The Graph panel presents one accepted graph result in two presentations.
> The object lists are the paged lists of its vertices and edges. The graph
> drawing shows, on one canvas, a shape for each vertex and a line for each
> group of edges defined below. Both presentations follow the same result
> under NF-REQ-054a, NF-REQ-170, NF-REQ-199 and NF-REQ-208, and the saved
> result viewer of NF-REQ-170e offers both. The panel shows one presentation
> at a time: the drawing first when this requirement shows one, otherwise
> the object lists. The chosen presentation is session memory. It MUST NOT
> be stored in table metadata, a saved graph view, browser storage, or a
> server resource, and it does not survive a browser reload.
>
> The object lists are complete without the drawing. Every vertex, every
> edge and every action on them MUST remain reachable through the object
> lists whether or not a drawing is shown, and every action the drawing
> offers by pointer MUST have a keyboard path. Selecting an object by
> keyboard is through the object lists.
>
> The drawing MUST hold exactly the vertices and edges that the object lists
> present, over all their pages, for the same result and, in temporal mode,
> the same selected bucket. It MUST NOT omit an object, add one, or present
> a part of a result.
>
> A line stands for the edges in the drawing that share `direction_kind`,
> `src_endpoint_id` and `dst_endpoint_id` (Table 14-F); for `unknown` edges
> the two endpoints match in either order. Each edge belongs to exactly one
> line. A line of `client_to_server` or `source_to_destination` edges is
> directed from the first endpoint to the second. A line of `unknown` edges
> is undirected and MUST NOT be drawn as bidirectional (NF-REQ-135). The
> browser derives one figure for a line, its row count: the sum of
> `flow_row_count` over the edges the line stands for. The row count is
> presentation of the one accepted result. It MUST NOT be sent in a request,
> stored, or used as identity, filter, or sort input, and the browser MUST
> NOT derive any other figure for a vertex, an edge or a line. The drawing
> sizes and paints its marks from the counts of the result, the greatest of
> them and the number of its lines; none of these is sent or stored.
>
> A press on a vertex's shape is the vertex selection of NF-REQ-168. A press
> on a line that stands for one edge is the edge selection of NF-REQ-169. A
> press on a line that stands for several edges MUST list those edges, each
> with its semantic label and its own `flow_row_count`, and choosing one of
> them is the edge selection of NF-REQ-169. A line is not a graph selector
> and MUST NOT appear in a request. A selection made in either presentation
> is the selection of both.
>
> Layout positions are computed in the browser for an accepted result and
> are presentation state only. They MUST NOT be used as identity
> (NF-REQ-052), MUST NOT be stored in table metadata, a saved graph view,
> browser storage, or a server resource (NF-REQ-068), and MUST NOT appear in
> a request or a digest (NF-REQ-047b). The layout MUST NOT use a random
> source, so that one result arranges the same way each time in one browser.
> In temporal mode one layout MUST serve every bucket of the result, so that
> a vertex keeps its position from bucket to bucket. Positions are kept
> while the accepted result they were computed for remains the panel's
> result, including across the Saved/Explore switch of NF-REQ-199 and the
> refresh and polling of NF-REQ-208, and are discarded when that result is
> replaced or cleared. Computing positions is local presentation work and
> MUST NOT change the Table 7-B token.
>
> A shape or a line on the canvas is not a mounted element. The bounds of
> NF-REQ-170e and NF-REQ-199 govern the elements of the object lists. For an
> object set with no vertex the panel shows that set's empty state and no
> canvas. Otherwise the drawing is withheld in exactly the three cases
> below. In each the panel MUST state the reason in the drawing's place,
> MUST NOT draw a part of the result, and MUST keep the object lists
> working.
>
> | Case | Statement |
> | --- | --- |
> | The browser supplies no graphics context the drawing can use. | That this browser cannot draw the graph. |
> | The graphics context is lost and is not restored. | That the drawing stopped, with a command that draws it again. |
> | The accepted result holds more than 5,000 vertices or more than 10,000 edges. | The result's vertex and edge counts and the two bounds. |
>
> The drawing adds no route, request or response member, error code, or
> Table 7-B token, and issues no request of its own.

Part 5, Network Flow NLSpec NF-REQ-054d. Now:

> Graph
> visualization remains Network Flow-owned and MUST NOT be compiled through the
> grid adapter; only contributor rows and seeded flow results use grid grouping.

Proposed:

> Graph visualization remains Network Flow-owned and MUST NOT be compiled
> through the grid adapter; only contributor rows and seeded flow results
> use grid grouping. NF-REQ-054h governs the graph drawing and the one
> figure it derives for a line, which is not client aggregation of grid
> rows.

Part 6, Network Flow NLSpec NF-REQ-199. Now:

> It mounts at most 500 vertices and 1,000 edges and shows a selected bucket or
> bounded summary when the exact result is larger.

Proposed:

> Its object lists mount at most 500 vertex elements and 1,000 edge elements
> and show a selected bucket or bounded summary when the exact result is
> larger. NF-REQ-054h bounds the graph drawing.

Part 7, Network Flow NLSpec NF-AC-120, one clause of its row. Now:

> and mounts no more than 500 vertices and 1,000 edges at once.

Proposed:

> and mounts no more than 500 vertex elements and 1,000 edge elements in its
> object lists at once.

Part 8, Network Flow NLSpec Table 23-A. Now:

> | `NF-AC-129` | A row query sorted by `network_flow_table_order` returns each table's rows contiguously, with tables in workspace order, on a fixture whose table identifier order differs from its creation order. A continuation that crosses a table boundary returns no duplicate and no gap, and a seeded result groups its matches in that order. |

Proposed, added after it:

> | `NF-AC-131` | For one accepted result the graph drawing holds exactly the objects of the object lists for the same result and bucket, with each edge in exactly one line and each `unknown` line undirected. A press on a vertex or on a one-edge line issues the contributor query of NF-REQ-168 or NF-REQ-169 with the stable selector and no position, label, or line value; a press on a several-edge line lists its edges and issues no request. A selection made in either presentation shows in the other. A vertex present in two buckets has one position in both, two layouts of one result give the same positions, and no request, stored resource, or browser storage holds a position. With no usable graphics context, after an unrestored context loss, and for a result over 5,000 vertices or 10,000 edges, the panel states the reason, draws no part of the result, and keeps the object lists working. Computing positions does not change the status-strip token. |

Version steps on adoption: the front matter's `document_version`; a new
first paragraph of §1 for the new version, with the present one kept as
history; NF-REQ-181; the Extensions NLSpec's pin of this document, with
that document's own patch version; the `network_flow_activity` row of the
Core 00 profile table. Table 1-B gains no row, because the unit relies on
no new dependency: the NLSpec does not cite Design. Corrected at adoption:
the Extensions NLSpec keeps its own version. The Appendix J records of
Network Flow 11.1.0, 11.2.0 and 11.3.0 each left it unchanged while
EXT-REQ-170 named the new Network Flow version, and the adoption followed
them. Domain was read and gains no glossary row. `docs/domain.md` is
read for whether "graph drawing" and "object lists" need glossary rows.

Read beside it, each whole, on 2026-12-27:

- **NF-REQ-138 and NF-AC-038.** An over-limit graph fails before any
  partial output, and the implementation "MUST NOT render a partial
  unlabeled graph, drop vertices silently". The unit agrees: the drawing
  holds every object or none, and its third case withholds the whole
  drawing. Labels are another matter. GD-2 draws a label only where it
  fits, so most vertices of a large drawing carry none. NF-REQ-138 speaks
  of over-limit results, and every address stays in the object lists; if
  the maintainer reads "unlabeled" more widely, GD-2's label rule is the
  sentence to change.
- **NF-REQ-054d.** It forbids "client aggregation behavior" in a paragraph
  on grid rows whose subject is "the workspace". The line's row count is a
  sum made in the browser. Part 5 states at that sentence that the sum is
  the drawing's and is not aggregation of grid rows, and NF-REQ-054h
  forbids any other derived figure of a vertex, an edge or a line. That
  sentence was narrowed on 2026-12-27: as first drafted it forbade any
  other figure "from a result for the drawing", which GD-2's own sizes
  broke, since they use the greatest count of a result and, after Q-8,
  the number of its lines. NF-REQ-135 gives an observation one
  key and deduplicates none, and NF-REQ-189 puts a row in one bucket only,
  so the sum is the number of rows between the two endpoints in that
  direction kind. That follows from the text and was not tested.
- **What the lists present.** For a bucket the lists show its edges and
  the vertices those edges join (`networkFlowExplorationNavigation.ts`).
  The NLSpec does not put that in words, so NF-REQ-054h ties the drawing
  to what the lists present and defines no set of its own.
- **Table 14-F.** An edge's `src_endpoint_id` and `dst_endpoint_id` are
  the identifiers of its two vertices, which are addresses without ports.
  An `unknown` edge orders its pair by complete endpoint, port included,
  so two such edges between the same addresses need not agree on which is
  first; the unit matches them in either order.
- **NF-REQ-135.** Three direction kinds, and "unknown edges MUST be
  undirected, never bidirectional". A line groups by direction kind, so a
  pair of endpoints has at most five lines: two kinds in two directions,
  and one undirected. Q-3 said "direction display"; the three displays are
  the three kinds, and Design's orientation paragraph requires an
  accessible name to keep the kind, so two directed kinds are never merged.
- **NF-REQ-170e, NF-REQ-199 and NF-AC-120.** NF-REQ-170e already says
  "vertex elements" and "edge elements" and is left as it is. The other
  two say "vertices" and "edges", which a reader could apply to marks;
  parts 6 and 7 name the object lists (Q-1).
- **NF-REQ-199's focus return.** "Close and Escape return focus to the
  selected control when mounted, otherwise its page navigation fallback,
  otherwise the graph region." With the drawing shown, neither the
  selected control nor page navigation is mounted, so focus lands on the
  graph region, which is the drawing's region. GD-2 says the same for
  Design's longer chain.
- **NF-REQ-208.** Refresh and polling "preserve the successful result,
  focus, object selection, page/bucket and contributor context". The unit
  adds positions to what is preserved with a result.
- **Table 7-B.** `graph_pending` is "a graph request for the current
  semantic query is pending". Computing positions is not a request, so
  the token stays `graph_available`; the unit says so.
- **NF-AC-125.** "Unknown observations render without arrows in browser
  and Reporting flowcharts", and labels keep the direction. The drawing
  is a third place this holds, and NF-AC-131 tests it there.
- **NF-REQ-047, NF-REQ-047b, NF-REQ-052, NF-REQ-054a, NF-REQ-068,
  NF-REQ-168 to NF-REQ-170 and NF-AC-036.** The unit cites each for what
  it already says and changes none.
- **Table 1-A.** The existing class for "new workspace entry behavior"
  does not cover a presentation, and "any other changed default" would
  make a major. Part 1 adds a class, as versions 11.1.0 to 11.3.0 each
  added one. Whether to amend the table or to raise the major is the
  maintainer's choice at adoption, as it was for those versions.

Not covered by GD-1, on purpose: what a mark looks like, which is GD-2's;
and the name of the graphics interface, which the NLSpec leaves to the
build ("no graphics context the drawing can use").

### 7.3 GD-2, the drawing's direction in Design

Part 1, Design §13.1, after this paragraph. Now:

> Design contract. Graph drawer focus return MUST resolve the selected semantic control in the current presentation. If it is absent, focus returns to visible object-page navigation, then temporal navigation, then the graph region, then the existing workspace fallback. Explicit Reveal navigates to and focuses the selected semantic control. Newer interaction, result replacement, subview departure, and authority loss invalidate obsolete focus intentions. Bucket/page changes and selection clearing use concise polite announcements; inactive exploration emits no active announcement.

Proposed, added after it:

> External dependency. Network Flow Activity NF-REQ-054h owns which objects
> a graph drawing holds, what a line stands for, selection from a mark, the
> cases in which no drawing is shown, and the rule that positions are never
> stored. The paragraphs below give the drawing's appearance and
> interaction.
>
> Design contract. The Graph view MUST show one presentation of an accepted
> result at a time, chosen by a tablist of two tabs of the §12.1 Tab family,
> `Drawing` and `Lists`, in that order. `Lists` holds the Vertices and Edges
> lists. Both tabs stay enabled while a result is shown. The two
> presentations fill the same region beside the contributor drawer, so that
> choosing a tab moves no surrounding control, and the saved result viewer
> has the same two tabs.
>
> Design contract. The drawing's surface is `{colors.surface-1}`. A vertex is
> a filled circle in `{colors.ink-muted}`. Its diameter is a least diameter
> plus a span times the square root of its flow count over the greatest flow
> count in the result, so that its area follows the count. In a temporal
> result that count is the query-wide count, and a vertex keeps its size
> from bucket to bucket. A line is drawn in `{colors.ink-subtle}`. Its width
> is a least width plus a span times the square root of its row count over
> the greatest row count among the lines of every bucket of the result. The
> table gives the least values, the spans and a line's opacity by the number
> of lines in the drawing. A result takes the second row when its drawing,
> or the drawing of any one of its buckets, holds more than 1,000 lines, and
> then takes it in every bucket. Zooming changes no row and no figure. A
> line of `client → server` or `source → destination` edges ends in an
> arrowhead at its second endpoint. A line of unknown direction has no
> arrowhead at either end. Lines between the same two vertices follow
> separate curved paths, so that none covers another, and a line whose two
> endpoints are one vertex is a loop at that vertex.
>
> | Lines in the drawing | Vertex diameter, least and span | Line width, least and span | Line opacity |
> | --- | --- | --- | --- |
> | At most 1,000 | 6 CSS px and 22 CSS px | 1 CSS px and 5 CSS px | 1 |
> | More than 1,000 | 3 CSS px and 19 CSS px | 1 CSS px and 2 CSS px | 0.25 |
>
> Design contract. A vertex's label is its endpoint address in
> `{typography.metadata}` and `{colors.ink}` on a backdrop of
> `{colors.surface-1}`. Labels are drawn for the selected vertex, for the
> two endpoints of the selected line, for the vertex under the pointer, and
> then for other vertices in descending flow count, each only where it
> covers no label already drawn. A label covers no part of its own vertex
> or of the selected vertex's ring. Every vertex's address is in `Lists`.
>
> Design contract. A press on a vertex or on a line that stands for one edge
> selects it as its Select control in `Lists` does, and the selection shows
> in both presentations. The selected vertex is drawn in `{colors.ink}` with
> a ring of `{colors.ink}` 2 CSS px wide at a 2 CSS px gap. The selected
> line is drawn in `{colors.ink}`, 2 CSS px wider. The marks joined to the
> selection keep their color and size: for a vertex, its lines and the
> vertices at their other ends; for a line, its two endpoints. Every other
> mark is drawn in `{colors.ink-tertiary}` at the least diameter or width,
> beneath the others. The mark under the pointer is drawn in `{colors.ink}`, and for a
> line the labels of its two endpoints are drawn. A mark's hit area extends
> 4 CSS px beyond its drawn edge. A mark is not a control: the Select
> control in `Lists` provides the same function and meets the target size of
> §8.3A.
>
> Design contract. A line painted at the table's opacity of 0.25 is a faint
> line, and its arrowhead has the same opacity. Faint lines that cross add
> up, so that the drawing shows where lines gather. Every other mark is
> opaque. Under the table's second row a line is painted at full opacity
> while it is selected, while it is under the pointer, and while it is
> joined to the selection; every other line stays faint. A faint line is not a state marker and
> has no pair in §14.3: one faint line is not required to be told from the
> surface. What it stands for MUST stay reachable at full strength: pointing
> at the line or selecting either of its endpoints paints it at full
> opacity, and `Lists` holds its edges.
>
> Design contract. A press on a line that stands for several edges opens the
> adjacent drawer on a list of those edges. The drawer's heading names the
> line's two endpoints and its direction, and each row gives an edge's
> semantic label and flow count with a Select control. While that list is
> open no object is selected and the line is drawn as selected. Selecting a
> row shows that edge's contributors in the same drawer.
>
> Design contract. The drawing's region is one tab stop with the accessible
> name `Graph drawing`. Its description states the number of vertices and of
> edges drawn, the selected object by its semantic label when one is
> selected, and that `Lists` holds the same objects. Inside the region the
> arrow keys move the view by one eighth of the region's size in that
> direction, `+` and `-` zoom about the region's center by a factor of 1.5,
> and `0` fits every mark in the region; the region handles no other key.
> Dragging the surface moves the view, and the wheel zooms about the
> pointer. A `Fit` button precedes the region in focus order. When the
> selected mark lies outside the shown part of the drawing, the drawer
> states that the selected object is outside the view and exposes `Center
> selected object`. Vertices are not moved by dragging, and the view does
> not rotate. While `Drawing` is shown, the drawing's region is the selected
> semantic control of this subsection's drawer focus return.
>
> Design contract. While positions are computed, the `Drawing` panel shows a
> static pending marker with the text `Arranging N vertices`, where `N` is
> their number. Outside reduced-motion mode the drawing MAY show positions
> as they are computed. Omission behavior: the drawing appears when
> arranging ends. A view change started by a key or a command completes
> within `{motion.duration-normal}`. In reduced-motion mode the drawing MUST
> appear once, with its final positions, and a view change MUST complete
> within `{motion.duration-reduced-max}`.
>
> Design contract. The drawing takes the Graph view's loading, stale, failed
> and empty states and shows none of its own for them; an empty object set
> shows the Graph view's empty state and no canvas. In each case in which
> the owner shows no drawing, the `Drawing` panel shows one
> `banner_inline.info` message in the drawing's place, `Lists` is the
> presentation shown first, and the `Drawing` tab stays enabled. The
> messages are `This browser cannot draw the graph. Lists shows the same
> result.`; `The drawing stopped. Lists shows the same result.` with the
> command `Draw again`; and `This result has N vertices and M edges. A
> drawing holds at most 5,000 vertices and 10,000 edges. Lists shows the
> whole result.`
>
> Design contract. Every color the drawing paints is one of
> `{colors.surface-1}`, `{colors.ink}`, `{colors.ink-muted}`,
> `{colors.ink-subtle}` and `{colors.ink-tertiary}`, with
> `{components.focus-ring.border}` for the region's focus. Each is painted
> at full opacity, but for a faint line. The drawing MUST NOT color a mark
> by protocol, port, table, direction or count.

Part 2, Design §14.3. Now:

> | `cp.destructive.pressed` | `{colors.on-accent}` | `{colors.semantic-destructive}` | Pressed | 4.5:1 | Normal | None | Destructive action label when pressed | None; computed from tokens under `D-AC-087` |

Proposed, added after it:

> | `cp.graph-vertex.surface1` | `{colors.ink-muted}` | `{colors.surface-1}` | Mark | 3:1 | Non-text | None | Graph drawing vertex | None; computed from tokens under `D-AC-109` |
> | `cp.graph-line.surface1` | `{colors.ink-subtle}` | `{colors.surface-1}` | Mark | 3:1 | Non-text | None | Graph drawing line and arrowhead at full opacity | None; computed from tokens under `D-AC-109` |
> | `cp.graph-muted.surface1` | `{colors.ink-tertiary}` | `{colors.surface-1}` | Mark outside the selection | 3:1 | Non-text | None | Graph drawing vertex, and line at full opacity, not joined to the selection | None; computed from tokens under `D-AC-109` |
> | `cp.graph-selected.surface1` | `{colors.ink}` | `{colors.surface-1}` | Selected or pointed-at mark | 3:1 | Non-text | None | Graph drawing selected vertex, its ring, the selected line and the mark under the pointer | None; computed from tokens under `D-AC-109` |
> | `cp.graph-label.surface1` | `{colors.ink}` | `{colors.surface-1}` | Text | 4.5:1 | Normal | None | Graph drawing label on its backdrop | None; computed from tokens under `D-AC-109` |

Part 3, Design §18. Now:

> | `D-AC-090` | §13.1 | Responsive geometry test | At every supported size the Network Analysis rows view shows its header row and at least three data rows at `{density.default-mode}` when the table has them; with less block size the query controls collapse to one row that names the applied query. | Fewer than three data rows shown while the table has them, or query controls that take the grid's block size when opened. |

Proposed, added after it:

> | `D-AC-109` | §13.1 and §14.3 | Token and contrast test | Every color the graph drawing paints is one of the tokens §13.1 names, at full opacity but for a faint line at 0.25; no default color of the drawing library is painted; and each `cp.graph-*` pair meets its ratio. | A painted color outside the named tokens, a third opacity, a mark colored by protocol, port, table, direction or count, or a pair below its ratio. |
> | `D-AC-110` | §13.1 | Interaction test | With `Drawing` shown, the region is one tab stop; moving the view, zooming, fitting and centering the selected object each have the keyboard path §13.1 names; a selection made in `Lists` is drawn selected, and a mark selected by pointer is the pressed Select control in `Lists`. | A pointer action with no keyboard path, a second tab stop inside the region, or a selection shown in one presentation only. |
> | `D-AC-111` | §13.1 | State test | A selected mark differs from the resting mark by a cue other than color; a mark not joined to the selection is drawn at the least diameter or width; a line of unknown direction has no arrowhead; a several-edge line opens its list of edges; each case with no drawing shows its message and leaves `Lists` working. | A state told by color alone, an arrowhead on a line of unknown direction, or a missing drawing with no message. |
> | `D-AC-112` | §13.1 and §6.3 | Reduced-motion test | In reduced-motion mode the drawing appears once with its final positions and no view change outlasts `{motion.duration-reduced-max}`; in every mode the pending state is a static marker with text. | Marks that move while arranging in reduced-motion mode, or a spinner as the only pending cue. |
> | `D-AC-113` | §13.1 | Large-drawing test | A result whose drawing holds 1,000 lines takes the first row of the §13.1 table, and one whose drawing holds 1,001 takes the second, in every bucket and at every zoom. Under the second row a line that is selected, under the pointer or joined to the selection is at full opacity and every other line is faint. A label covers no part of the selected vertex's ring. | Sizes or an opacity that change between buckets or with zoom, a faint line that is selected, pointed at or joined to the selection, or a label over the ring. |

Version steps on adoption: the next Design minor in the front matter, and
one sentence in the version paragraph that names this unit, says it adds
no token and no fixture, and says whether
`contracts/design/presentation.v2.json` follows.

Read beside it, each whole, on 2026-12-27:

- **§12.2, tabs and toggle buttons.** "A control that arms a tool, or that
  switches a property of the selection on and off, is a toggle button
  [...] It MUST NOT use the tab family, which selects a surface or a
  section." Choosing between the drawing and the lists selects a section.
  Q-4 was put, and answered, as a switch of `selected` buttons; that
  contradicts this rule, so the draft uses two tabs, as the workspace's
  two existing tablists do. The rest of Q-4 stands: one presentation at a
  time, `Drawing` first, nothing remembered across a reload.
- **§12.1.** The matrix is exhaustive for component families. The draft
  uses the Tab, Button and Banner/inline message families in existing
  variants and adds none. A mark is not a component, as an editor on the
  slide canvas is not; the draft says "a mark is not a control".
- **§6.1.** `{colors.accent}` is for "focus, selected shell control,
  primary affirmative action, active grid affordance, brand emphasis". A
  selected mark is none of these, so selection is drawn in
  `{colors.ink}` with a ring, and the color usage table is unchanged.
  The same section's sentence on third-party default colors is the reason
  for the closing paragraph and for D-AC-109.
- **§14.3.** "Unlisted foreground/background pairings are invalid in
  required fixtures", so each mark color on the surface gets a row. The
  ratios, computed from the token values: `{colors.ink-muted}` 12.52,
  `{colors.ink-subtle}` 7.25, `{colors.ink-tertiary}` 3.90 and
  `{colors.ink}` 17.76, each on `{colors.surface-1}`. The muted pair
  is the closest to its 3:1.
- **§14.1 and §14.3, for a faint line (Q-8).** A faint line is
  `{colors.ink-subtle}` at 0.25 over the surface: `#323740`, 1.55:1.
  Not joined to a selection it is `{colors.ink-tertiary}` at 0.25:
  `#262b35`, 1.31:1. Three faint `{colors.ink-subtle}` lines that cross
  reach 3:1. Both are under every ratio of the matrix, so no row could
  hold them, and the two line rows now say "at full opacity". §14.1
  binds "required state-bearing text, controls, focus indicators, and
  non-text state markers", and a resting line is none of those; the unit
  says so in §13.1 and makes the rule that goes with it: what a faint
  line stands for stays reachable at full strength. That rule is new to
  Design, and it is the cost the maintainer was told of before choosing
  form B. WCAG 2.2 criterion 1.4.11 asks 3:1 of the parts of a graphic
  that are required to understand its content. Whether one line of a
  drawing of more than 1,000 is such a part is a reading the unit takes
  and does not prove; this is not a conformance opinion.
- **§3.6.** "A scalar literal that controls design output and appears in
  normative prose or a normative table MUST either be a token reference
  or appear in the design literal registry". The paragraph before it
  admits a literal that "declares a non-token design constant". The
  registry holds ten rows and none of §13's figures, and adopted
  paragraphs state such constants where they apply, as §7.3's
  "128 CSS px" and §13.2's "500 ms" do. The unit follows that practice
  for its sizes, its opacity, its 1,000 lines and its key steps, and
  adds no registry row. The first draft of this unit did not weigh
  §3.6; it was read on 2026-12-27 for the redraft. Registry rows are
  the maintainer's choice at adoption.
- **§14.1.** "Every action reachable by pointer is reachable by keyboard."
  Moving, zooming and fitting have keys; centering has a command;
  selection has the Select controls of `Lists`. "Selected" is among the
  states that need a cue other than color: the ring and the label for a
  selected vertex, the added width for a selected line. Neither a mark
  under the pointer nor a mark not joined to the selection is one of
  §14.1's states. A mark under the pointer gains its label, or for a
  line the labels of its endpoints, and a vertex whose label is already
  drawn changes by color alone. A mark not joined to the selection is
  set back by color and by the least size, and under the table's second
  row a line also by staying faint; a mark already at the least size is
  told from a joined one by its paint alone. D-AC-111 as first drafted
  claimed a cue other than color for both, which does not hold for
  those marks, and was corrected on 2026-12-27.
- **§8.3A.** "Ordinary dense targets MUST be at least 24×24 CSS pixels
  subject to adopted WCAG exceptions." A 6 CSS px vertex is below it. The
  draft rests on the exception for a function that another control on the
  page provides, and names that control.
- **§6.3.** Reduced motion caps animation at
  `{motion.duration-reduced-max}` and replaces spinners with "static
  pending markers plus text". The draft uses a static marker in every
  mode.
- **§14.2.** No announcement is added. The region's description is read
  on focus, and the existing announcements for bucket changes and cleared
  selections cover both presentations.
- **§13.1, every paragraph.** "Graph/table transitions MUST avoid layout
  jumps": the two presentations fill one region. The focus-return
  paragraph names "the selected semantic control in the current
  presentation", then page navigation, then temporal navigation; without
  the draft's last sentence of the keys paragraph, focus would land on
  the bucket navigation while the drawing shows the selection. The
  count-label paragraph separates query-wide counts from bucket counts,
  and the draft sizes a vertex by the first and a line by the second. The
  subsection already lists a "graph canvas" among the workspace's parts,
  and forbids "a Network Flow-only color scale", which the closing
  paragraph keeps to: one opacity of one token is not a scale, and no
  mark's color follows a value. Its non-goal leaves "graph algorithms" to the
  owner, and the draft names no layout method.
- **The orientation paragraph.** "Unknown connections use neutral endpoint
  labels without arrows", and accessible names keep the direction
  interpretation. The draft's arrowheads and the drawer's heading follow.
- **§2.1.** The check script found none of the excluded words in the
  proposed blocks. One message text holds "cannot", which is not among
  them and which adopted paragraphs use.
- **§15.1.** The fixture registry is closed at fourteen fixtures. The
  draft adds none: whether a capture of the canvas is the same from run
  to run is WS-0 item 8, and a fixture row would be a later unit.

Open in GD-2, for the maintainer to weigh before adopting it:

- **The figures of the sizes table are first values.** The 1,000 lines,
  the two rows of sizes and the opacity were chosen on 2026-12-27 from
  captures of one synthetic graph at six sizes, drawn in software at
  1,280 by 720 (section 8.2, "After Q-8"). A real result or an
  accelerated browser may move them; a change would touch the table and
  D-AC-113.
- **The faint-line rule is new to Design.** One faint line is under
  every ratio of §14.3, on the reading given above under §14.1.
- **No registry row** is added for the unit's figures (§3.6, above).
- **Zoom does not lift faintness.** At four times the fitted view a
  drawing at the caps still read with faint lines and was still a mass
  with lines at full strength, so the row follows the result and not
  the view. A view that holds few lines then shows them faint until one
  is pointed at or selected.
- **The message texts** are first wordings and pass through the interface
  text checks when built.
- **A label only where it fits** leaves most vertices of a large drawing
  without one. The note under NF-REQ-138 in section 7.2 gives the other
  reading.
- **No fixture holds the picture,** so D-AC-109 to D-AC-113 rest on unit
  rows over the drawing's model and on browser rows that read what the
  region reports, not on pixels (G-10).

### 7.4 GD-4, a label over a vertex in Design

Drafted on 2026-12-28 from what WS-2 saw (section 8.6, "Labels in a dense
drawing"). **Adopted 2026-12-28** on the maintainer's instruction "Do
step 1, then stop: Adopt GD-4 into Design: a label stays off a vertex as
busy as its own (Q-11, form A)", as Design 0.23.0 under the Appendix J
record "Network Flow graph drawing GD-4". The `Now` quotes give Design
0.22.0, the text before adoption, and the `Proposed` blocks are in Design
word for word. Read Design, not this section, for what governs.

Why. Design offers a label to each vertex in descending flow count and
draws it where it covers no label already drawn. In a result where many
vertices have the same small count, that draws a label over most of them:
the text of one vertex's address lies on its neighbors' shapes, and the
labels of the least busy vertices cover the busiest. The rule below keeps
a label off every vertex that is at least as busy as its own. A label
still covers a vertex less busy than its own, so the busiest vertices
keep their labels.

What the rule leaves as it is. The labels of the selected vertex, of the
two endpoints of the selected line, of the vertex under the pointer and
of the two endpoints of the line under the pointer are not bound by the
rule, nor by the rule on labels already drawn. That is this plan's
reading of the adopted sentence: its "each" is taken to bind the vertices
offered in descending flow count. The adoption record states the reading.
It does not reach the sentence on the selected vertex's ring, which is
stated of every label (section 8.6, "Readings of Design that are this
plan's own").

Part 1, Design §13.1, in the paragraph on a vertex's label. Now:

> Labels are drawn for the selected vertex, for the two endpoints of the selected line, for the vertex under the pointer, and then for other vertices in descending flow count, each only where it covers no label already drawn.

Proposed, in its place:

> Labels are drawn for the selected vertex, for the
> two endpoints of the selected line, for the vertex under the pointer, and
> then for other vertices in descending flow count, each only where it
> covers no label already drawn and no part of a vertex whose flow count is
> at least its own vertex's.

Part 2, Design §18, the pass cell of `D-AC-113`. Now:

> A label covers no part of the selected vertex's ring.

Proposed, in its place:

> A label covers no part of the selected vertex's ring. A label drawn in descending flow count covers no part of a vertex whose flow count is at least its own vertex's.

Part 3, Design §18, the failure cell of `D-AC-113`. Now:

> or a label over the ring.

Proposed, in its place:

> a label over the ring, or a label drawn in descending flow count over a vertex whose flow count is at least its own vertex's.

Version and record. Design 0.23.0, a minor, since a rule of §13.1
changes. Appendix J holds one §J.1 record, one §J.2 row and a
later-records entry on the row of GD-1 and GD-2, which adopted the
sentence. Network Flow does not change: its §7.5 says nothing of a label
drawn for a vertex. The recheck before applying read the drawing's
paragraphs of §13.1 whole and the rows `D-AC-109` to `D-AC-113`, and
found no sentence against the unit and no other statement of the rule in
the documents, the contracts or the documentation tools.

What the worktree holds. `graphDrawingLabels.ts` holds the rule as one
condition, with a unit test of that title.

### 7.5 GD-5, room for the Graph view and the saved result viewer in Design

Drafted on 2026-12-28 from the maintainer's answers to Q-10 and Q-13
(section 6) and the baseline of section 8.9. **Adopted 2026-12-28** as
Design 0.25.0, with `D-AC-117`, under the Appendix J record "Network Flow
graph drawing GD-5". Asked "Adopt unit GD-5 into Design?" with both
paragraphs and both cells of the criterion shown, the maintainer answered
"Adopt GD-5 (Recommended)". The `Now` quotes give Design 0.24.0, the text
before adoption, and the `Proposed` blocks are in Design word for word.
Read Design, not this section, for what governs.

Why. With its query controls open, the Graph view shows 120 px of a
drawing at 1280 by 720 and scrolls its work area at six of the eight
sizes measured. The saved result viewer opens its contributor drawer
below the window at every size under 1920 by 1080. Design gives the rows
view a rule for room and the Graph view and the viewer none.

What the unit says. In the Graph view the query controls are always the
one row the rows view collapses them to. The Graph view and the viewer
fill the work area, which no longer scrolls. The viewer places its list
of saved graphs, its result and its drawer side by side.

What the unit leaves as it is.

- The rows view's rule and `D-AC-090`.
- It states no least size. The maintainer's answer to Q-10 was the form
  with "no size figure in Design". The region takes what the rows above
  it leave: by the baseline 300 px at 1280 by 720 and 147 px at 768 by
  640 for a result with no time buckets and no notice. A result with
  time buckets, a notice or an open drawer at 768 wide leaves less. The
  unit bounds none of those rows.
- It gives the viewer's list no other form at a narrow width. The three
  lie side by side at every supported width.
- It does not say where the viewer puts `Save current graph`, a saved
  graph's states or its notices.

A reading that the adoption record states. Design §13.1 already says that
flows "MUST keep surrounding controls stable during mode changes" and
that "Graph/table transitions MUST avoid layout jumps". With this unit,
moving between the rows view and the Graph view changes the query band's
block size at each size where the rows view keeps its controls open. The
band's block size already differs by view: at 1280 by 720 it is 229 px
over an unsaved exploration and 37 px over the saved graphs (section
8.9). The unit reads the two sentences as the product has been built
under them: the header, the table tabs, the view tabs and the diagnostics
line keep their places, and the band is the view's own.

Part 1, Design §13.1, after the paragraph on the two presentations. Now:

> The two presentations fill the same region beside the contributor drawer,
> so that choosing a tab moves no surrounding control, and the saved result
> viewer has the same two tabs.

Proposed, as two new paragraphs after that paragraph, which stays as it is:

> Design contract. In the Graph view the query controls MUST be collapsed at
> every size to one row that names the applied query, with its graph scope
> and aggregation, and offers one command to open them. Opened, they overlay
> the work area and take none of its block size; applying or closing them
> returns focus to their command. The Graph view MUST fill the work area, and
> the work area MUST NOT scroll: the presentations' region takes the block
> size that the rows above it leave, and neither it nor the open contributor
> drawer extends below the work area. A presentation or a drawer whose
> content needs more block size than it has scrolls inside itself.
>
> Design contract. The saved result viewer MUST arrange a saved result as the
> Graph view arranges an accepted one. The list of saved graphs, the result
> and the open contributor drawer lie side by side in that order, and the
> result's two presentations fill one region. The viewer MUST fill the work
> area, and the work area MUST NOT scroll: the region takes the block size
> that the result's rows above it leave, and neither the list, the region nor
> the open drawer extends below the work area. A list, a presentation or a
> drawer whose content needs more block size than it has scrolls inside
> itself.

Part 2, Design §18.3, after the row of `D-AC-113`. Now, the end of that row:

> a label drawn in descending flow count over a vertex whose flow count is at
> least its own vertex's.

Proposed, as a new row after that row, which stays as it is:

> | `D-AC-117` | §13.1 | Responsive geometry test | At every supported size the Graph view's query controls are one row with their command, and opening them changes no box below that row. With a result shown and the contributor drawer open, the work area does not scroll, and the presentations' region and the drawer end inside it, in the Graph view and in the saved result viewer. In the viewer the list of saved graphs, the result and the drawer lie side by side. | Query controls shown open in the Graph view without their command, a work area that scrolls, a region, a drawer or a list of saved graphs that extends below the work area, or a viewer's drawer laid below its result. |

Version and record. A Design minor, since §13.1 gains two contracts and
§18.3 one criterion. Appendix J takes one §J.1 record and one §J.2 row.
No token, component variant, fixture or contrast pair is added, and the
unit states no number, so Design §3.6 has nothing to register. Network
Flow does not change: its §7.5 and NF-REQ-170e say nothing of where the
Graph panel or the viewer place their parts.

What was read before the unit was offered. Design §13.1 whole; §2.1;
§7.1, whose rule for the workbook is the same ("MUST fill the remaining
work area", "independent internal scrolling", no document scrolling) and
whose order of screen-space priority puts a working list below record
detail; §7.3 for the drawer's widths; §7.4 for the supported sizes; the
rows `D-AC-090` and `D-AC-109` to `D-AC-113`; and in the Network Flow
NLSpec every sentence with "viewer", "drawer", "scroll" or "collapse".
None is against the unit.

Check. `gd5_check.py`, in the session's scratch folder, reads this section
and Design. It finds each `Now` quote once in Design with white space
normalized, and the second at the end of the row of `D-AC-113` under
§18.3. It finds neither proposed paragraph and no part of the proposed
row in Design already. It requires a statement class on both paragraphs,
and scans them for the excluded words of Design §2.1, for **MAY**, for a
token reference and for a figure. It requires that the proposed row has
five cells, that its criterion number is the next free one, and that its
validation kind is one Design already uses. It finds every `D-AC` row and
section this unit cites, and every phrase quoted from Design above. Run on 2026-12-28 over 2 `Now` quotes, 2 proposed paragraphs, 1 proposed row and 4 phrases quoted from Design: every check passed. Given nine altered copies of this section, it failed on each: a changed word of a `Now` quote, an excluded word, a lowercase permission, a paragraph without its statement class, a figure, a criterion number already taken, one that skips a number, a new validation kind, and a changed word of a phrase quoted from Design.
It proves the quotes and the citations, not that the proposed text is
right. It passed again before the unit was applied.

How it was applied. `gd5_apply.py`, in the same folder, took the words
from the file that generated this section, staged both documents in
scratch, proved that undoing each insertion gives the original, and wrote
only while both files still equalled the staged originals. Other sessions
had added three records to Appendix J since the draft; the record and the
ledger row went after theirs. `make lint-markdown` ran in the main
checkout and changed no file: 1647 requirements, 713 criteria and 11713
pairs, with no finding, as before the unit.

### 7.6 GD-6, which mark answers a press in Design

Drafted on 2026-12-29 from the maintainer's answer to Q-15 (section 6).
**Adopted 2026-12-29** as Design 0.28.0, with
`D-AC-118`, under the Appendix J record "Network Flow graph drawing GD-6,
GD-7 and GD-8". WS-8 builds it. The `Now` quotes give Design 0.27.0, the
text before adoption, and the `Proposed` blocks are in Design word for
word. Read Design, not this section, for what governs.

Corrected at adoption. The draft said "the mark a press selects" in the
last sentence, "the mark the press selects" in the pass cell, and "a mark
drawn as pointed at that the press does not select" in the fail cell. A
press on a line that stands for several edges selects nothing and opens a
list of them (Design §13.1, NF-REQ-054h), so a correct build would have
failed the criterion. The three places now say "acts on". Asked "Which
GD-6 should I adopt, together with GD-7 and GD-8 as drafted?", the
maintainer answered "The corrected one (Recommended)". The blocks below
hold the corrected words.

A reading for the build. The selected vertex is a circle with a ring.
"Circle" and "drawn edge" are the filled circle's and not the ring's,
since Design calls a vertex a filled circle and draws the ring around it.

Why. Each mark answers a press up to 4 CSS px beyond its drawn edge, so
in a dense drawing one point lies in the hit areas of several marks.
Design speaks of "The mark under the pointer" and does not say which of
them that is. As built, a vertex drawn later answers over the edge of
the vertex drawn before it, so a press on a vertex the analyst sees
selects its neighbor.

What the unit leaves as it is. The order in which marks are drawn, the
4 CSS px, and the size and color of every mark. It does not say which of
several lines answers where none of the vertices does; no miss of that
kind was looked for. "Uppermost" is by the drawn order of the moment, in
which the selected vertex and the vertices joined to it lie over the
others.

Part 1, Design §13.1, in the paragraph on a press. Now:

> A mark's hit area extends 4 CSS px beyond its drawn edge.

Proposed, as three new sentences after that sentence, which stays as it is:

> Where hit areas overlap, a vertex answers before a line. Of several
> vertices the one whose circle holds the pointer answers, and the
> uppermost of them where several circles hold it; where no circle holds
> it, the vertex whose drawn edge is nearest to the pointer answers. The
> mark that answers is the mark under the pointer and the mark a press
> acts on.

Part 2, Design §18.3, after the row of `D-AC-117`. Now, the end of that row:

> or a viewer's drawer laid below its result.

Proposed, as a new row after that row, which stays as it is:

> | `D-AC-118` | §13.1 | Interaction test | In a drawing whose hit areas overlap, a press at any point of a vertex's circle that no other circle covers selects that vertex, whatever was drawn after it. A press within 4 CSS px of several vertices and on none selects the one whose edge is nearest, and a press within the hit areas of a vertex and of a line selects the vertex. The mark drawn as pointed at is the mark the press acts on. | A press on a vertex's circle that selects another vertex or a line, a press beside several vertices that selects one whose edge is farther, or a press that acts on a mark other than the one drawn as pointed at. |

### 7.7 GD-7, the side a label lies on in Design

Drafted on 2026-12-29 from the maintainer's answer to Q-12 (section 6).
**Adopted 2026-12-29** as Design 0.28.0, with
`D-AC-119`, under the Appendix J record "Network Flow graph drawing GD-6,
GD-7 and GD-8". WS-9 built it (section 8.14). The `Now` quotes give
Design 0.27.0, the text before adoption, and the `Proposed` blocks are in
Design word for word. Read Design, not this section, for what governs.

Why. A label lies to the right of its vertex, which is the library's
default and no sentence of Design. In a fitted drawing the rightmost
labels run past the region's edge: `10.0.0.4` was read as `10.0.0.`.

What the unit adds to the answer. The maintainer's answer names the left
side where the right has no room for the whole label. It leaves open
what happens where neither side has room, as with a long IPv6 address in
a narrow region. The unit keeps that label on the right, as built: its
address then begins beside its vertex and loses its end, and `Lists`
holds it whole.

What the unit leaves as it is. Which vertices take a label, in which
order, and what a label covers: a label that lies on the left is held to
the same sentences there. The fitted view keeps its width.

Part 1, Design §13.1, in the paragraph on a vertex's label. Now:

> A label covers no part of its own vertex or of the selected vertex's ring.

Proposed, as two new sentences before that sentence, which stays as it is:

> A label lies to the right of its vertex. Where the region ends before
> the label does on the right and holds the whole label on the left, the
> label lies to the left.

Part 2, Design §18.3, after the row of `D-AC-117`, or of `D-AC-118` where
GD-6 is adopted first. Now, the end of the row of `D-AC-117`:

> or a viewer's drawer laid below its result.

Proposed, as a new row, with the next free number:

> | `D-AC-119` | §13.1 | Interaction test | A label whose vertex has room for it on the right lies there. A label that the region's edge would cut on the right and that the region holds on the left lies on the left, after a fit, a zoom, a move of the view and a change of the region's size. A label that neither side holds lies on the right. | A label cut by the region's edge that the other side holds whole, or a label on the left that the right holds. |

### 7.8 GD-8, a selection in the saved result viewer in Design

Drafted on 2026-12-29 from the maintainer's answer to Q-14 (section 6).
**Adopted 2026-12-29** as Design 0.28.0, with
`D-AC-120`, under the Appendix J record "Network Flow graph drawing GD-6,
GD-7 and GD-8". WS-10 builds it. The `Now` quotes give Design 0.27.0, the
text before adoption, and the `Proposed` blocks are in Design word for
word. Read Design, not this section, for what governs.

Why. Design states three rules for a selection in unsaved exploration
and names the saved result viewer in none of them. In the viewer a
selection and its contributor drawer stay open over a time bucket that
does not hold the object, the drawer gives the object no time context,
and a selection on a list page that is not shown is not said to be
there.

What the unit leaves as it is. The rules for exploration, word for word.
Network Flow does not change: its NF-REQ-199 speaks of a selection that
survives paging "Within the same accepted exploration result", which
these rules keep, and says nothing against them for a saved result.

What it reverses. WS-4 built the viewer to keep a selection made in
another bucket and to mark nothing in the bucket shown (section 8.7),
with a unit test of that title. Under this unit the change of bucket
clears it, and that test changes with the build.

Part 1, Design §13.1, after the paragraph on unsaved exploration. Now,
the end of that paragraph:

> These local UI policies refine the existing Network Flow navigation surface; they do not change server graph or contributor semantics.

Proposed, as a new paragraph after that paragraph, which stays as it is:

> Design contract. The saved result viewer MUST hold a selection in a saved
> result to the policies of the paragraph above. It presents the selected
> object's identity and its temporal context together. Changing the
> selected bucket clears the object interaction, with its contributor
> drawer, and resets the bounded object pages. Moving between object pages
> in the same bucket preserves the selection, identifies it as off-page
> when absent, and exposes `Reveal selected object`. Closing the drawer,
> including through Escape, clears the object interaction.

Part 2, Design §18.3, after the last row of this section's units that is
adopted, or after the row of `D-AC-117`. Now, the end of that row:

> or a viewer's drawer laid below its result.

Proposed, as a new row, with the next free number:

> | `D-AC-120` | §13.1 | State test | In the saved result viewer, as in unsaved exploration: the drawer names the selected object with its temporal context; a change of bucket leaves no object selected, no contributor drawer open and both lists on their first page; a selection absent from the list page shown is identified as off-page, and `Reveal selected object` shows its page and focuses its Select control. | A selection or a contributor drawer that outlives a change of bucket, a selected temporal object with no temporal context, or an absent selection with no `Reveal selected object`. |

**For the three units together.** Each is adopted by name and stands
without the others. Each is a Design minor, or one minor for those
adopted at once, with one Appendix J §J.1 record and one §J.2 row for
each. The criterion numbers are the next free ones in the order GD-6,
GD-7, GD-8 and move down where one is not adopted. No token, component
variant, fixture or contrast pair is added. The 4 CSS px stands in
Design already, so §3.6 has nothing to register.

Read before the units were offered: Design §13.1 whole; §2.1; the rows
`D-AC-109` to `D-AC-113` and `D-AC-117`; and in the Network Flow NLSpec
every sentence with "press", "selection", "off-page" or "selected
object". This section said that none is against a unit. That was wrong of
GD-6 as drafted, which the recheck before adoption found (section 7.6),
and holds of the adopted words. NF-REQ-054h calls a press on a vertex's
shape the vertex selection, which GD-6 makes true where shapes crowd.

Check. `units_check.py`, in the session's scratch folder, does for these
three units what section 7.5 describes for GD-5.

### 7.9 GD-9, the order of a graph's limits in the Network Flow NLSpec

Drafted on 2026-12-31 for G-20 and G-25 (section 8.22), in form A of Q-20.
**Adopted 2026-12-31** as Network Flow 11.6.0, with `NF-AC-132`, under the
Appendix J record "Network Flow graph drawing GD-9, GD-10, GD-11 and
GD-12". WS-19 builds it. The `Now` quotes give Network Flow 11.5.0, the
text before adoption, and the `Proposed` blocks are in the NLSpec word for
word. Read the NLSpec, not this section, for what governs.

Why. NF-REQ-138 fixes the order of four limits and is silent on a fifth.
NF-REQ-172 has a count stop at its first excess item, which read alone
forbids the reading that NF-REQ-138's order needs. NF-REQ-192 says that
the digits are checked while rows are read, when no sum is complete. And
Table 1-A has no class for bringing an error answer to text already
adopted.

Corrected on 2026-12-31 by WS-18's recheck, before it was put for
adoption: the first draft left NF-REQ-192 out, whose sentences it would
have contradicted. Part 3 is new. "Exceeds" replaces "passes", which
reads both ways of a limit, here and in GD-10.

What the unit leaves as it is. The order of the four limits, every limit
and default, every code, token and member, and what an accepted graph
holds.

Part 1, NF-REQ-138, its second paragraph. Now:

> The implementation MUST evaluate limits in this exact order after filter/time selection: distinct endpoint vertex count, distinct aggregate edge count, `bytes_sum` digit count by edge ID order, then `packets_sum` digit count by edge ID order. It MUST stop at the first failure and return respectively `reason_code='vertex_limit_exceeded'`, `edge_limit_exceeded`, `bytes_sum_digit_limit_exceeded`, or `packets_sum_digit_limit_exceeded`. For count limits, `actual_value` MUST be `limit_value + 1`, established by bounded streaming; for digit limits it MUST be the exact canonical decimal digit count of the first failing aggregate.

Proposed, in its place:

> The implementation MUST judge a graph's limits in this exact order: time bucket count, at admission and before any source row is read; contributing row count, over the rows that the table scope, the filters, and the time range select; distinct endpoint vertex count; distinct aggregate edge count; `bytes_sum` digit count by edge ID order; then `packets_sum` digit count by edge ID order. The last four are judged over all contributing rows. It MUST fail at the first limit in this order that the graph exceeds and return respectively `reason_code='time_bucket_limit_exceeded'`, `contributing_row_limit_exceeded`, `vertex_limit_exceeded`, `edge_limit_exceeded`, `bytes_sum_digit_limit_exceeded`, or `packets_sum_digit_limit_exceeded`. For count limits, `actual` MUST be `limit + 1`, established by bounded streaming; for digit limits it MUST be the exact canonical decimal digit count of the first failing aggregate over all of its contributing rows. Neither the reason nor `actual` depends on the order in which source rows are read.

Part 2, NF-REQ-172. Now:

> Count-based streaming enforcement MUST stop after proving one excess item and set `actual=limit+1`; it MUST NOT scan further merely to disclose a total.

Proposed, in its place:

> Count-based streaming enforcement MUST stop counting after proving one excess item and set `actual=limit+1`; it MUST NOT scan further merely to disclose a total. A graph read continues past a proven excess only while a limit that NF-REQ-138 places earlier is undecided, and it MUST NOT hold more than `limit+1` of any counted object.

Part 3, NF-REQ-192, the start of its second paragraph. Now:

> Contributing-row, vertex, edge, counter-digit, example-reference, and
> cancellation checks occur during iteration. Count-based rejection stops after
> proving `limit+1`.

Proposed, in its place:

> Contributing-row, vertex, edge, example-reference, and cancellation checks
> occur during iteration. Counter-digit checks read complete sums and occur
> after it. NF-REQ-138 decides which limit a rejection names, and NF-REQ-172
> when a proven excess ends the iteration.

Part 4, Table 1-A, before its row on any other changed default. Now, the
start of that row:

> | Any other changed default, limit, ordering, normalization, identity, digest, lifecycle, authorization, disclosure, or audit behavior |

Proposed, as a new row before it:

> | An error answer brought to adopted text, in the limit an over-limit request names, the `actual` it reports, or the human-readable summary of Core 01 REQ-01-229, that changes no route, status, error code, reason token, wire member, schema, accepted result, or stored resource | Increment minor version. |

Part 5, Table 23-A, after the row of `NF-AC-131`. Now, the start of that
row:

> | `NF-AC-131` | For one accepted result the graph drawing holds exactly the objects of the object lists

Proposed, as a new row, with the next free number:

> | `NF-AC-132` | For each two limits of NF-REQ-138 that one selection exceeds at once, every order of its source rows returns the reason of the earlier limit and the same `actual`, with and without time buckets, and no partial output. |

### 7.10 GD-10, a request refused for a limit in Design

Drafted on 2026-12-31 for G-24 (section 8.22). **Adopted 2026-12-31** as
Design 0.30.0, with `D-AC-121`, under the Appendix J record "Network Flow
graph drawing GD-9, GD-10, GD-11 and GD-12". WS-21 has built it (section 8.27). The `Now`
quotes give Design 0.29.0, the text before adoption, and the `Proposed`
blocks are in Design word for word. Read Design, not this section, for what
governs.

Why. Design's table of error families is "exhaustive for the current
design contract", and every family of it that a failed read falls in
offers `Retry`. A request over a limit is refused again when it is
repeated, and Network Flow declares for it the action
`reduce_scope_or_limits`.

Corrected on 2026-12-31 by WS-18's recheck, before it was put for
adoption. Five codes declare that action, and two of them refuse because
of the number of tables or of saved graphs, which no filter lowers. For
the number that is retained the analyst has no way under it at all. The
first draft asked for a way in every case and named only those of a query
and a graph.

What the unit leaves as it is. Every other family, and the rule that text
never selects one.

Part 1, Design §10.8, after the row of `initial_load_failure`. Now, that
row:

> | `initial_load_failure` | Blocking grid state. | Retain no fabricated rows. | `Retry` after failure. | Do not focus the action automatically. | Assertive. |

Proposed, as a new row after it:

> | `scope_limit_refusal` | The controls that set the refused request's scope, and the region its result would fill. | Retain the refused request's draft and any previously accepted result. | Open the controls that narrow the request, where it has any; no `Retry`. | No automatic move. | Assertive. |

Part 2, Design §13.1, after the paragraph on table, query, graph,
contributor and indicator-link flows. Now, the start of that paragraph:

> Design contract. Table, query, graph, contributor, and indicator-link flows MUST keep surrounding controls stable during mode changes and refreshes.

Proposed, as a new paragraph after that one, which stays as it is:

> Design contract. Network Analysis MUST word a failed request from its
> typed code and reason, in the workbook's nouns, and MUST NOT show the
> code, the reason token, a limit key or the server's own text. A code
> whose declared retry action is `reduce_scope_or_limits` selects the
> `scope_limit_refusal` family of §10.8. Its text names what exceeds the
> limit, the limit's value where the answer carries one, and, where the
> analyst has one, a way under it, such as a filter, a time window or
> fewer tables for a graph, or deleting a table where the number of active
> tables is the limit. No command beside it repeats the same request. Text
> beside a failure MUST NOT claim that an earlier query or result still
> applies unless one does.

Part 3, Design §18.3, after the row of `D-AC-120`. Now, the start of that
row:

> | `D-AC-120` | §13.1 | State test | In the saved result viewer, as in unsaved exploration:

Proposed, as a new row, with the next free number:

> | `D-AC-121` | §10.8, §13.1 | State test | A first graph refused for its vertices names that limit with its value and a way under it, offers the query controls and no `Retry graph`, and claims no earlier query. A later one says that the earlier graph still applies, and shows it. Every code of the Network Flow error registry that a route answers has text of its own. | An error code, reason token or limit key in visible or accessible text, a command that repeats a request refused for a limit, or a claim of an earlier result where there is none. |

### 7.11 GD-11, lists opened from a control in Design

Drafted on 2026-12-31 for G-23 and G-26 (section 8.22). **Adopted
2026-12-31** as Design 0.30.0, with `D-AC-122`, under the Appendix J record
"Network Flow graph drawing GD-9, GD-10, GD-11 and GD-12". WS-22 has built
it (section 8.28).
The `Now` quotes give Design 0.29.0, the text before adoption, and the
`Proposed` blocks are in Design word for word. Read Design, not this
section, for what governs.

Why. GD-5 has the closed query controls be one row and is silent on the
applied filters, which open inside that row and take the drawing's room.
§12.6 and §8.5 have rules for a popover, and no text says that these lists
are popovers.

Corrected on 2026-12-31 by WS-18's recheck, before it was put for
adoption: the first draft's criterion had a second Escape close the query
controls wherever they are open. In the rows view of a large window they
are always open and nothing closes them.

What the unit leaves as it is. GD-5's paragraphs and the query controls
themselves, which are no popover: they close to a row and open over the
view by GD-5's rule.

Part 1, Design §13.1, after the paragraph on the saved result viewer's
arrangement. Now, the start of that paragraph:

> Design contract. The saved result viewer MUST arrange a saved result as the Graph view arranges an accepted one.

Proposed, as a new paragraph after that one, which stays as it is:

> Design contract. The applied filters, the applied diagnostic filters,
> the advanced field filters and the column choices of Network Analysis
> are popovers of §12.6, each opened by one control. Opened, a popover
> overlays the view, takes none of its block size and moves neither a
> control nor a drawn mark. It opens on the side of its control with more
> room when its content does not fit below, and scrolls inside itself
> where that side is too small. Escape closes the innermost open popover
> alone, before the query controls it lies in, and returns focus to the
> control that opened it.

Part 2, Design §18.3, after the row of `D-AC-121`, or after the last row of
this plan's units that is adopted. Proposed, as a new row, with the next
free number:

> | `D-AC-122` | §12.6, §13.1 | Responsive geometry and interaction test | At every supported size, opening each of the four popovers changes no box outside it, and its last entry is reachable. Escape closes it alone and returns focus to its control. Where the query controls about it were opened by their command, a second Escape closes them. | A control, a row or a drawing that moves when a popover opens, content that no scrolling reaches, an Escape that closes more than one layer or none, or focus that does not return. |

### 7.12 GD-12, the active table's tab in Design

Drafted on 2026-12-31 for G-22 (section 8.22). **Adopted 2026-12-31** as
Design 0.30.0, with `D-AC-123`, under the Appendix J record "Network Flow
graph drawing GD-9, GD-10, GD-11 and GD-12". WS-23 has built it (section
8.29). The `Now`
quotes give Design 0.29.0, the text before adoption, and the `Proposed`
blocks are in Design word for word. Read Design, not this section, for what
governs.

Why. The strip of tables scrolls when its tabs do not fit, and no text says
which of them it then shows.

What the unit leaves as it is. The tabs' order, names and keys, and
§12.1's Tab family.

Part 1, Design §13.1, after the paragraph of GD-10, or, where that is not
adopted, after the paragraph on table, query, graph, contributor and
indicator-link flows. Proposed, as a new paragraph:

> Design contract. The active table's tab MUST lie whole inside the strip
> of tables whenever a table becomes active, by a command or by an import,
> and whenever the strip or its tabs change size, if the strip is at least
> as wide as that tab. Only the strip scrolls for it, and focus does not
> move. An analyst's own scroll of the strip stands until the next of
> these changes.

Part 2, Design §18.3, after the row of `D-AC-122`, or after the last row of
this plan's units that is adopted. Proposed, as a new row, with the next
free number:

> | `D-AC-123` | §13.1 | Responsive geometry test | With more tables than the strip holds, the active table's tab lies whole inside the strip and is marked after an import, after a choice of table and after the window narrows, and nothing but the strip has scrolled. | An active table with no marked tab in view, a page or a view that scrolls with the strip, or a strip that takes back an analyst's own scroll. |

### 7.13 GD-13, the text of an error in Core 01

Drafted on 2027-01-01 for G-29 (section 8.32). **ADOPTED on 2027-01-01** on
the maintainer's answer "Adopt GD-13 (Recommended)", and applied to Core 01
and Core 04 with its record in Appendix J. Before the question the anchors
were read again on `8062e0ccf` and the whole unit was tried with the lint
(section 8.35).

Why. REQ-01-229 asks for "a human-readable summary" and does not say that a
code is none; 17 writers took it for one. For a failed job §3.3.9.1 names
the message and asks nothing of it.

What the unit leaves as it is. Every code, status, detail and retry hint;
the fixed answer for `internal_error`; REQ-01-707's rule of what must be
identical; and who words an error on a screen, which Design owns.

Part 1, REQ-01-229, after the list of members and before the paragraph "For
`error.code='internal_error'`". Proposed, as a new paragraph:

> `error.message` MUST be text for a reader. It MUST NOT be the error code,
> a reason token or another identifier of this contract, and a client MUST
> NOT branch on its contents. The paragraph below states the one exception.

Part 2, §3.3.9.1, after the item that begins "`error_summary` MUST be
compact and generic". Proposed, as a new item:

> - `error_summary.message` is operator-visible text. It MUST NOT be the
>   `error_summary.code`, a reason token or another identifier of this
>   contract, and a client MUST NOT branch on its contents.

Part 2 makes no exception for `internal_error`: the exception of REQ-01-229
is for the HTTP boundary, and a job's text can say that the work failed.
Section 8.35 names the passage and the test that were found to touch this.

Part 3, Core 04 §9.1A, after AC-719, as a new criterion. It joins the trailers
of REQ-01-229, REQ-01-248 and REQ-01-249 and the registry's row for
`internal_error`, which repeats the first of them:

> - **AC-723**: For each code with which an answer to a request or a job can
>   fail, `error.message` of the answer and `error_summary.message` of the
>   job are text for a reader, and neither is the code, a reason token or
>   another identifier of this contract. The one exception is an answer with
>   `internal_error`, whose message is fixed. A job that fails with
>   `internal_error` carries a text.
>   - Claim: `base`

## 8. Workstreams

| Workstream | Gap | Depends on | Status |
| --- | --- | --- | --- |
| WS-0 Baseline and proofs | All | The maintainer's word to start | Done 2026-12-27 (section 8.2), but for an accelerated browser and a real result |
| WS-S Specification units | G-1, G-3 to G-8 | The maintainer's adoption by name | DONE 2026-12-27: GD-1 and GD-2 adopted; GD-3 not needed |
| WS-1 The drawing of an exploration result | G-1, G-2, G-3, G-5, G-6, G-9 | The maintainer's word to start | DONE: built 2026-12-27, landed 2026-12-28 as `b3cce9846` (section 8.4) |
| WS-2 What the marks say | G-4 | WS-1, Q-9 | DONE: built and landed 2026-12-28 as `c6d2a6e34` (section 8.6) |
| WS-3 Time buckets | G-7 | WS-1 | DONE: built with WS-1, the last criterion's proof on 2026-12-28, landed that day as `d2a394a3c` (section 8.5) |
| WS-4 Saved graph results | G-8 | WS-2, WS-3 | DONE: built and landed 2026-12-28 as `394d40aa2` (section 8.7) |
| WS-5 Proof at the caps | G-10 | WS-2 | DONE: built, run and landed 2026-12-28 as `06ecfb6c6` (section 8.8) |
| WS-6 Example row references | G-11 | None | DONE: built and landed 2026-12-28 as `d2a394a3c` (section 8.5) |
| WS-7 Room for the Graph view | G-12 | Q-10, Q-13 and the adoption of a Design unit | DONE: built and landed 2026-12-29 as `90e312b81` (section 8.9), under GD-5, adopted 2026-12-28 (section 7.5) |
| WS-V Closing validation | All | Every workstream above | DONE 2026-12-29 on `90e312b81` (section 8.10) |
| WS-8 Which mark answers a press | G-14 | None; GD-6 is adopted and Q-15 is answered (form D) | DONE: built and landed 2026-12-29 (section 8.13) |
| WS-9 A label at the edge and at the ring | G-15 | None; GD-7 is adopted and Q-12 is answered (form A); after WS-8 | DONE: built 2026-12-29, landed 2026-12-30 (section 8.14) |
| WS-10 Selection in the saved result viewer | G-16 | None; GD-8 is adopted and Q-14 is answered (form A) | DONE: built and landed 2026-12-30 (section 8.15) |
| WS-11 Rows that come and go above a saved result | G-17 | None; Q-18 is answered; after WS-10 | DONE: built and landed 2026-12-30 (section 8.16) |
| WS-12 Room in the states not measured | G-18 | None; Q-19 is answered (form A) | DONE: measured and its browser row landed 2026-12-30 (section 8.17); the merge of rows built and landed 2026-12-30 (section 8.18) |
| WS-13 The graph read's columns and sort | G-13 | None; Q-16 is answered (form A) | DONE: built and landed 2026-12-29 (section 8.12) |
| WS-14 The answer's size, to the platform's owner | Q-17 | None; Q-17 is answered (form A) | DONE: written up 2026-12-30, nothing built (section 8.19) |
| WS-15 Fewer pictures for a selection | G-19 | Nothing | NOT BUILT, decided 2026-12-31: the figures show it is not worth doing (section 8.20) |
| WS-16 Proofs no run has reached | G-10's remainder | The maintainer's browser, for its first item | DONE 2026-12-31: the three faults it found are repaired and landed, and the first item has run in the maintainer's browser (section 8.20) |
| WS-V2 Closing validation | All of WS-8 to WS-16 | Every one of them that was built | DONE 2026-12-31 on `97801d69c`, without WS-15 (section 8.21) |
| WS-17 Baseline and probes | G-20 to G-26 | The maintainer's word to start | DONE 2026-12-31: every cause confirmed, G-27 found, no product file changed (section 8.23) |
| WS-18 Specification units | G-20, G-22 to G-26 | WS-17; Q-20 to Q-22; the adoption of GD-9 to GD-12 by name | DONE 2026-12-31 (section 8.22): Network Flow 11.6.0, Design 0.30.0 |
| WS-19 One judge of a graph's limits | G-20 | GD-9 | DONE: built and landed 2026-12-31 (section 8.25) |
| WS-20 The server's error texts | G-25 | WS-19, Q-22 | DONE: built and landed 2026-12-31 (section 8.26) |
| WS-21 Words and commands of a refusal | G-24 | GD-10 | DONE 2026-12-31 (section 8.27) |
| WS-22 One popover part | G-23, G-26 | GD-11, WS-21 | DONE: built and landed 2027-01-01 (section 8.28) |
| WS-23 The active tab in view | G-22 | GD-12, WS-21 | DONE 2027-01-01 (section 8.29) |
| WS-24 The arrowhead's hit area and the loop's reach | G-21, G-27 | Q-21 for G-21; nothing for G-27 | DONE: built and landed 2026-12-31 (section 8.24) |
| WS-V3 Closing validation and handoff | G-20 to G-27 | Every one of WS-17 to WS-24 that is built | DONE 2027-01-01 (section 8.31) |
| WS-25 Tests that wait for what they read | G-31, G-32, G-33 | The maintainer's word to start | Built and landed 2027-01-01 (section 8.33) |
| WS-26 One measure of the pointer | G-28 | The maintainer's word to start | Built and landed 2027-01-01 (section 8.34) |
| WS-27 The decision and the text on error texts | G-29 | Q-23; the adoption of GD-13 by name | Done 2027-01-01 (section 8.35) |
| WS-28 One text for each error code | G-29 | WS-27 | Planned (section 8.32) |
| WS-29 The workbook shows the sentence | G-29 | Q-23; best after WS-28 | Planned (section 8.32) |
| WS-V4 Closing validation and handoff | G-28, G-29, G-31, G-32 | Every one of WS-25 to WS-29 that is built | Planned (section 8.32) |

WS-1 is one step and not several, for two reasons. A package with no
importer and a module that only tests reach both fail the dead-code pass,
so the packages arrive with the code that uses them. And a drawing without
its keys or without the no-WebGL case breaks Design §14.1 or throws, so G-5
and G-6 are part of the first drawing, not additions to it. WS-1 draws
equal shapes and equal lines in token colors with the selection shown; WS-2
gives them meaning.

WS-6 depends on nothing else here and may go first. It halves the response
whether or not a drawing is ever built.

Each workstream's exit is the "Passes when" of its gaps, the rows it added
proven by mutation, and this tracker updated.

### 8.1 WS-0, baseline and proofs

All scratch work is outside the tree, and rows run in a worktree of their
own so that no run shares files with a session in the main checkout. Exit:
each item is recorded here with its figure and how it was taken.

1. The rows that cover the Graph view and the saved result viewer, and a
   passing baseline of each, with the explicit-only visual and measurement
   rows.
2. Whether the pinned Chromium, launched as the browser lane launches it,
   gives a `webgl2` context, and what renderer it names. The same for the
   UI-review browser. What the console holds when the context is refused,
   since a browser row fails on a console error.
3. Sigma 4.1.4 on a scratch page in that browser with a synthetic graph at
   500 and 1,000, at 2,000 and 5,000, and at 5,000 and 10,000: the time to
   the first frame, the frame time while the view moves, with and without
   edges hidden during movement, the memory held, a pick by pointer, and a
   lost and restored context.
4. The layout function in a module worker built by the web build's bundler
   from the CommonJS packages: that it builds and runs, the time per
   iteration at the three sizes with and without the Barnes-Hut option, the
   iterations to a settled picture, and the same positions from two runs.
5. Sizes, raw and compressed: the chunk that would hold Sigma and
   Graphology, and the worker. Whether the chunk holds Sigma's fetch path
   and its gesture hint when neither is used.
6. Whether the notices text lists a package that only a worker imports, and
   whether the dead-code pass counts a worker entry as used.
7. Every color-bearing default of Sigma 4.1.4, as the list G-4's test
   overrides.
8. One small fixed drawing captured twenty times under the visual profile:
   the number of differing pixels between captures.
9. A synthetic result at the caps, with and without example references:
   its size and the time the browser takes to parse it. The measurement
   fixture already builds such results.
10. The word the telemetry check refuses, searched in the built chunk.
11. Label text at the default zoom and at 200%: the font used and whether
    it is legible.
12. The marks as GD-2 gives them, drawn at the three sizes of item 3: the
    least and greatest vertex, the least and greatest line, the selection
    ring, the muted marks, the arrowheads, the curved paths of lines that
    share two endpoints, and the 4 CSS px hit area. Whether each reads at
    the default zoom, and the figures that replace any that do not.

Not in WS-0: a graph query over 400,000 rows in PostgreSQL. It is a
separate measurement and is on hold.

### 8.2 WS-0 results

Started on 2026-12-27 on the maintainer's word "Start the proofs". Each
entry is written when its item is done, because the scratch folder does
not outlive a host restart: the host reset once during item 2 and the
folder was empty afterwards. Versions: Playwright 1.63.0, Chromium
153.0.8010.12 (revision 1243), Sigma 4.1.4, Graphology 0.26.0, the layout
package 0.10.1, Vite 8.0.8 with Rolldown 1.0.0-rc.15, Node 24.15.0.

**Item 1, the rows that cover the Graph view and the saved result viewer.
Done: all 28 passed.**

Run with `make test-slice` by row in a worktree of the session's own at
commit `a95e59b84`, which was removed afterwards.

| Rows | Count | Result |
| --- | --- | --- |
| `module.networkflow.accessibility.exploration_navigation` | 1 | Passed |
| `module.networkflow.browser.network_flow_selector_covers_default_graph_mode_fc65f0ecfd`, `..._selecting_a_graph_e_346ec21519`, `..._selecting_a_graph_v_171429ad9e` | 3 | Passed |
| `module.networkflow.browser_stateful.exploration_navigation`, `saved_graph_deferred_navigation`, `saved_graph_exact_result_lifecycle`, `saved_graph_read_recovery` | 4 | Passed |
| `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`, explicit-only | 1 | Passed |
| `module.networkflow.measurement.exploration_graph_dom_ceiling`, `saved_graph_dom_ceiling`, explicit-only | 2 | Passed |
| `web.networkflow.regression.*` whose name holds `exploration`, `saved_graph` or `temporal_graph` | 17 | Passed |

- The first nine ran as one slice in 95 s, the two measurement rows in
  124 s, the seventeen unit rows in 10 s.
- The measurement slice overlapped another session's slice, so it proves
  the two ceilings hold and nothing about their timing.
- Not run: the owner's second visual row, which captures the arrival from
  an Indicator and not the Graph view, and the Go rows behind the graph
  query, which a drawing in the browser does not touch.

**Item 2, WebGL 2 in the pinned browser. Done.**

- The browser lane. `tools/harness/browser/visual-renderer-lease.mjs`
  starts the pinned Playwright image as a container and runs `run-server`
  in it. A row connects with default launch options, so its browser is
  the headless shell inside that container. A scratch container started
  the same way (the same image digest, the same command, the same
  Playwright copied in) gave a WebGL 2 context. Its renderer is `ANGLE
  (Google, Vulkan 1.3.0 (SwiftShader Device (Subzero)), SwiftShader
  driver)`, its greatest texture is 8,192, and the page saw no console
  line and no page error. The lane draws in software.
- The UI-review browser is the headless shell on the host
  (`ui-review/browser.mjs`). It gave the same renderer and no console
  line.
- Playwright passes `--enable-unsafe-swiftshader` itself. Launched without
  it, Chromium 153 still drew through SwiftShader and wrote one console
  warning: "Automatic fallback to software WebGL has been deprecated".
  F-6 expected a refusal from Chromium 139 on; on Linux at 153 it is a
  warning, and the lane does not see it.
- A refusal. With the GPU and the software rasterizer both switched off,
  `getContext("webgl2")` returned null and the canvas received a
  `webglcontextcreationerror` event with a message. The console and the
  page-error list stayed empty. A feature test therefore costs a browser
  row nothing, and G-5's first case can be tested with those two
  switches.
- No hardware drawing was reached. Full Chromium with ANGLE's GL backend
  gave a context that was lost at once, and with ANGLE's Vulkan backend
  it drew through Mesa's `llvmpipe`, which is software too. A further
  attempt, ANGLE over EGL with Mesa's D3D12 driver and Vulkan through
  `dzn`, was running when the host reset. Whether it caused the reset is
  not known. It was not repeated. Every figure below is therefore
  software drawing: what the harness will see, and slower than an
  analyst's accelerated browser.
- Inside a harness row. A temporary probe at the end of the registered
  test "Network Analysis table graph defaults to active-table scope",
  run in the session's own worktree and never committed, created a
  context on the application's page. It reported WebGL 2.0, the same
  SwiftShader renderer, a greatest texture of 8,192, the
  `WEBGL_lose_context` extension, a cleared pixel read back with the
  right color, and `HeadlessChrome/153.0.8010.12`. Reading the pixel
  wrote one console warning, "GPU stall due to ReadPixels".
- The row passed with the context made and that warning asserted
  present. A row fails on a console error and not on a warning, so
  Sigma's picking, which reads pixels, does not fail a row. K-1 is
  closed, and GD-3 is not needed.
- The application's own pages carry no content security policy: the
  only policies in the repository are on downloads and on the report
  builder's diagram frame. Nothing in a header refuses a module worker
  of the page's own origin (K-12 stays a risk for a later policy).

**Item 3, Sigma on a scratch page. Done in software drawing only.**

Method: a synthetic graph with a few busy servers and many clients, laid
out first, then drawn at 1,280 by 720 with labels, arrowheads and curved
paths for lines that share two endpoints. The host's headless shell drew
it through SwiftShader while another session's harness run was active
(CPU pressure 4% to 9% over a minute). One run a cell. "Redraw" is the
interval between frames while a script moves the view one step a frame;
"drag" and "wheel" are the same interval while the pointer moves the view.

| Vertices and lines | First frame after positions | JavaScript heap | Redraw, median | Drag, median | Wheel, median | Drag with lines hidden while moving |
| --- | --- | --- | --- | --- | --- | --- |
| 500 and 1,000 | 0.47 s | 4.6 MB | 40 ms | 17 ms | 36 ms | 17 ms |
| 2,000 and 5,000 | 0.53 s | 11.2 MB | 120 ms | 59 ms (mean) | 86 ms | 31 ms (mean) |
| 5,000 and 10,000 | 0.74 s | 20.8 MB | 252 ms | 207 ms | 219 ms | 103 ms |

- The time is the software rasterizer's. Sigma's own work on the page's
  thread was about 1 ms a frame at every size, and its constructor took
  60 to 130 ms. An accelerated browser was not measured (item 2), so
  whether the default caps are pleasant to move on an analyst's machine
  is still open. In the harness's browser a drawing at the caps moves at
  about four frames a second: enough for a row to assert on, too slow to
  judge by eye.
- A copy of the lane's container, once at the caps on a quiet host:
  first frame 0.57 s, heap 20.9 MB, redraw 169 ms, wheel 202 ms, the
  pick and the lost context as on the host, no page error.
- Sigma draws its first frame inside its constructor, before a listener
  can be attached.
- A pick by pointer found the busiest vertex at every size, 34 ms after
  the pointer moved. Line events raise the redraw time by a third to a
  half (398 ms against 252 ms at the caps), because a second, picking
  picture is drawn.
- A pick aimed at the middle of one line in these dense pictures
  returned another line at 500 vertices and none within five seconds at
  the two larger sizes. On a sparse scene every line pick landed (items
  11 and 12). Picking one line inside a mass was not shown to work, and
  the cause was not looked for.
- A lost context: Sigma emitted `webglContextLost`, no page error
  followed while it was lost, and after `restoreContext()` it emitted
  `webglContextRestored` and drew again without being rebuilt. G-5's
  second case can be driven with the `WEBGL_lose_context` extension.
- Console: the first pick wrote a warning, "GPU stall due to ReadPixels",
  up to four times. It is a warning, and a browser row fails on console
  errors only (`e2e/support/runtime/runtimeErrors.ts`).
- Importing Sigma outside a browser fails at once: the module reads the
  global `WebGL2RenderingContext` while it loads. A unit test under jsdom
  therefore cannot import the module that imports Sigma, which is one
  more reason for G-1's pure drawing model in a module of its own.
- Defaults that the build has to set, read from `DEFAULT_SETTINGS`:
  `itemSizesReference` is `positions`, so sizes are not screen pixels
  until it is `screen`; `enableCameraRotation` and
  `enableCameraMouseRotation` are on; `minEdgeThickness` is 1.7;
  `labelRenderedSizeThreshold` is 6; `gestureTarget` is `graph`, under
  which the gesture hint and its `style` element are never created.

**Item 4, the layout in a module worker. Done.**

Method: the pairs of endpoints joined by any line, once each, laid out
for 300 iterations from fixed start positions, twice, in a module worker
of each of two forms. The page asked for ten iterations at a time and
read the positions after each. Settings: strong gravity 0.05, scaling
ratio 10, slow-down 1 + ln(vertices), as the package infers them. Host
headless shell; CPU pressure 1% to 5% over a minute.

| Vertices (pairs) | Each iteration, exact | Each iteration, Barnes-Hut | 300 iterations, exact | 300 iterations, Barnes-Hut |
| --- | --- | --- | --- | --- |
| 500 (965) | 0.7 ms | 0.9 ms | 0.22 s | 0.31 s |
| 2,000 (4,924) | 9.9 ms | 6.4 ms | 3.0 s | 2.0 s |
| 5,000 (9,941) | 62.4 ms | 15.4 ms | 19.4 s | 4.7 s |

- The figures are those of the form whose worker holds the matrices. The
  other form was equal at 500 and 5,000 vertices and slower at 2,000
  (14.3 ms exact, 7.4 ms Barnes-Hut).
- Barnes-Hut is worth turning on above about 1,000 vertices and costs a
  little below that.
- Settling: the mean distance a vertex moves in one iteration fell below
  0.1% of the picture's diagonal by iteration 80 to 90 at every size and
  below 0.05% by iteration 110 to 150. It was still 0.01% to 0.02% at
  iteration 300, so a fixed count of about 150 is a better stop than a
  wait for rest. At the caps that is about 2.3 s with Barnes-Hut.
- Repeatable: the two runs ended at identical positions, bit for bit, in
  all twelve cells.
- The page stayed free while the worker ran: median frame interval
  16.7 ms in every cell, longest 32 ms. The same 100 iterations on the
  page's own thread held it for 1.8 s at the caps (item 3's run), so the
  worker is needed there; at 500 vertices they took 80 ms.
- **Slicing changes the result in the form D-3 describes.** When the
  worker calls the package's main function once a slice, each call
  rebuilds its matrices and loses the per-vertex state the algorithm
  keeps between iterations. 150 iterations in slices of 10, of 50 and in
  one call ended at three different sets of positions. When the worker
  keeps the matrices and calls the package's `iterate` function, all
  three ended at the same positions, which were also those of the first
  form's single call. Checked at 500 and 2,000 vertices, exact and
  Barnes-Hut.
- So the second form is the one to build: the page builds the matrices
  with the package's `helpers.graphToByteArrays`, transfers them, and the
  worker iterates. Its worker is 5.5 KB against 78 KB (item 5), holds no
  Graphology, and its result does not depend on how progress is reported.
  The cost: `iterate.js`, `helpers.js` and `defaults.js` are files the
  package publishes and its own worker uses, but its README documents
  only the main function and the supervisor. The version pin and a unit
  test over fixed positions guard that.

**Item 5, the drawing as a chunk of its own. Done on a scratch build.**

Method: a page whose own chunk loads the drawing by a dynamic import, and
a drawing that starts a module worker for the layout, built with the
pinned Vite and its default minifier. The project's own build settings
were not used, so the sizes are near, not exact.

| Form | Drawing chunk, raw | gzip | Brotli | Worker, raw | gzip | Brotli |
| --- | --- | --- | --- | --- | --- | --- |
| D-3 as written: the worker holds Graphology and the layout package's main function | 450,052 bytes | 112,521 | 91,382 | 78,300 bytes | 16,421 | 14,435 |
| The page builds the layout's matrices; the worker holds the iteration function alone | 451,233 bytes | 113,015 | 91,756 | 5,501 bytes | 1,967 | 1,768 |

- The page's own chunk grew by a dynamic import and nothing else; Sigma,
  Graphology and the layout package all landed in the drawing chunk.
- The bundler built both module workers from the CommonJS packages
  without a setting beyond `worker.format: "es"`.
- No `eval` and no `new Function` in either chunk or worker.
- `Math.random` occurs once, in Graphology, where it seeds the keys of
  edges added without one. The layout package has none. GD-1's "no
  random source" is met when every edge is added with its own key.
- `fetch`, `innerHTML` and a `Blob` URL occur in Sigma's attachment
  feature, which draws HTML or SVG onto a vertex. Nothing reaches it
  unless a vertex declares an attachment, and the drawing declares none.
- The gesture hint's three sentences and its style rule are in the chunk
  as default settings. The hint element is created only under
  `gestureTarget: "shared"` (item 3).
- The layout package's `helpers.createWorker` builds a worker from a
  `Blob` URL. It is carried in the first form's worker and never called;
  the second form's worker does not hold it.

**Item 6, the notices and the dead-code pass with a worker. Done on
scratch copies; not run in the project.**

- Notices: a scratch plugin that reads the bundle as the project's
  `third-party-notices` plugin does (the packages of each chunk's
  rendered modules, in `generateBundle`) saw the worker as an asset, not
  a chunk, and none of the worker's modules. In the form D-3 describes
  the layout package is held by the worker alone, so the notices would
  leave it out. In the second form of item 4 the page imports the
  package's `helpers.js` and `defaults.js`, and the plugin saw it.
- That is by chance of what the page imports. The same plugin listed
  under `worker.plugins` saw the worker's packages, so the lasting form
  is for the notices plugin to read both builds. This is a change to
  `apps/web/vite.config.ts` that WS-1 has to carry, and the browser test
  of acceptance G-9 proves it.
- One line is lost in minifying. Sigma's published files hold Babel's
  `regenerator-runtime` helper with its own line, "Copyright (c)
  2014-present, Facebook, Inc. -- license (MIT)". The built chunk does
  not keep that comment, and Sigma's own license text does not name it.
  Whether the notices should carry the line is the maintainer's reading
  of the license, not a technical finding.
- Dead code: Fallow 2.93.0, the pinned version, on a six-file scratch
  project. It followed `new Worker(new URL("./x.worker.ts",
  import.meta.url))`: the worker file and a module only the worker
  imports were not reported, a package only the worker imports was not
  reported as unused, and an orphan file and an unused export of the
  worker's module were. A worker needs no entry of its own in
  `.fallowrc.json`. The project's own policy over Fallow was not run.

**Item 7, Sigma's color-bearing defaults. Done by reading the source.**

Supplied `styles.nodes` and `styles.edges` replace the default styles
whole; they are not merged. What then remains is the display data a rule
does not set:

| Where | Default | Met by |
| --- | --- | --- |
| Vertex fill | `#666` | A `color` rule |
| Vertex label | `#000`, font `sans-serif`, 12 px | `labelColor`, and the label primitive's font |
| Line | `#ccc` | A `color` rule |
| Line label | `#666` | No line label is drawn |
| Backdrop fill, shadow and border | `transparent` | The selection rule, which sets all three |
| Label background | `transparent` when unset | `labelBackgroundColor` |
| Stage background | The container's own | `stage.background` |
| Label text border, when one is configured by attribute | `#ffffff` | No text border is configured |
| Gesture hint | `#00000066` on `#ffffff` text, in a `style` element | Never created under `gestureTarget: "graph"` |

The default styles, which apply only when none are supplied, add a white
backdrop with a 12 px shadow of `rgba(0, 0, 0, 0.5)` behind a hovered
vertex. A build that supplies its own rules does not get it.

**Item 8, one fixed drawing captured twenty times. Done.** A scene of
ten vertices and thirteen lines with labels and one vertex selected,
each capture from a fresh page at 1,280 by 720, device scale 1, locale
`en-US`: all twenty files were byte for byte the same on the host's
headless shell, and all twenty again in a copy of the lane's container.
The container's capture and the host's had no differing pixel. Fills
came out one level below the token on each channel (`#cad4e0` for
`#CBD5E1`, `#f7f9fb` for `#F8FAFC`), the same in every capture. A browser
update was not crossed, so this shows a golden of the drawing is stable
on the pinned browser, no more.

**Item 9, a result at the caps with and without example references.
Done on a synthetic result.**

Method: a result of the shape `explorationTestSupport.ts` builds, with
ten example references an edge (the default limit) and with none,
fetched from a local server and parsed in the host's headless shell.
Median of five.

| Vertices and edges | Example references | Size | `JSON.parse` | Heap holding the parsed result |
| --- | --- | --- | --- | --- |
| 500 and 1,000 | 10 an edge | 5.0 MB | 5 ms | 4.9 MB |
| 500 and 1,000 | None | 2.1 MB | 2 ms | 2.4 MB |
| 5,000 and 10,000 | 10 an edge | 50.2 MB | 43 ms | 44.4 MB |
| 5,000 and 10,000 | None | 21.1 MB | 19 ms | 18.8 MB |

- F-12's estimate holds: the references are 29 MB of a 50 MB response
  at the caps.
- Parsing is not the cost; 50 MB parsed in 43 ms (53 to 64 ms in Node).
  The cost of the references is the transfer and about 25 MB of heap.
- With the drawing's own 21 MB at the caps (item 3), a page that holds
  one result without references and one drawing has about 40 MB of
  JavaScript heap. Graphics memory was not measured, and neither were
  raised caps.
- Compressed sizes are left out: the synthetic identifiers are counters
  and compress far better than real digests would.

**Item 10, the word "sentry" in the built chunks. Done.** It does not
occur, in any letter case, in the drawing chunk or in either worker.

**Items 11 and 12, labels and the marks as GD-2 gives them. Done; they
change GD-2.**

Method: GD-2's sizes, colors and states on the fixed scene of item 8 and
on synthetic graphs in which every vertex has a line, as in a real
result. Captures read by eye and by pixel.

What GD-2 asks for and Sigma gives without a further package:

- Sizes: with `itemSizesReference: "screen"` and a constant
  `zoomToSizeRatioFunction`, a vertex's `size` is its radius in CSS
  pixels at every zoom. Asked 28, 16.8, 11.4 and 6.4 px across; drawn
  27, 17, 11 and 6.
- The selection ring: the node backdrop with `backdropPadding: 4`,
  `backdropBorderWidth: 2` and `backdropCornerRadius: 0` draws a 2 px
  ring at a 2 px gap in which no line shows. `@sigma/node-border` is not
  needed. The label's background covers the ring on the label's side of
  a small vertex, so a selected vertex's label has to start beyond it.
- Arrowheads on directed lines only, a loop on a vertex joined to
  itself, and unjoined marks in `{colors.ink-tertiary}` at least size.
- Device scale 2 with a halved viewport, the nearest scratch stand-in
  for 200% zoom: every mark kept its CSS size and labels were sharp. At
  scale 1 a 12 px label is legible and a little softer than the page's
  own text, since Sigma draws glyphs from a distance field.

What the build has to do that the plan did not say:

- **Parallel curves.** Sigma mirrors the curve of a directed line whose
  source key is the larger, and not that of an undirected one. An
  `unknown` line added with its larger key first fell exactly on another
  line: three curves showed for four lines. Added with the smaller key
  first, four showed.
- **Label font.** The font is the style variable `labelFont`, a CSS-like
  string such as `500 Inter`. The label primitive's `font.family` is
  never reached, because the display default `sans-serif` is not empty.
- **Font timing.** Glyphs are drawn once into an atlas. With Sigma
  built before the face had loaded, the capture was byte for byte that
  of a missing family and stayed so. The drawing waits for
  `document.fonts.load` first.
- **Hit area.** `nodePickingPadding` and `edgePickingPadding` reach
  about half their number in CSS pixels: 4 gave 2 px beyond a vertex and
  0 to 1 px beyond a line; 8 gave 4 px and 2 to 3 px. GD-2's 4 px is
  reachable; a row has to assert the reach, not the setting.
- **Labels by default.** `labelRenderedSizeThreshold` 6 hides the label
  of every vertex drawn under 6 px in radius: 2 of 10 labels in the
  fixed scene. At 0 all ten showed, and Sigma's label grid still thins
  them where they would collide, which is GD-2's "where it fits".
- **Depth under a selection.** Marks joined to the selection have to be
  raised above the unjoined ones. Left at the same depth, a selected
  vertex's own lines were hidden under the unjoined marks at the caps.

What changes GD-2's first values:

| Vertices and lines | The fitted view at 1,280 by 720 |
| --- | --- |
| 500 and 1,000 | Readable: busy vertices, their spokes and clusters of leaves show, with six labels. |
| 2,000 and 5,000 | The rim is readable; the middle is one mass of vertices and lines. |
| 5,000 and 10,000 | A solid disc with a fringe. With the least diameter cut from 6 px to 3 px the vertices separate and the lines still fill the disc. |

- The sizes hold at 500 vertices and are too heavy for the fitted view
  from about 2,000. Zooming separates the marks, since they keep their
  size while positions spread.
- No change of size alone made the larger views read: the mass is the
  lines. One variant did at both larger sizes: a least vertex diameter of
  3 px, line widths of 1 to 3 px, and lines at a quarter opacity. Busy
  vertices, their spokes, the clusters of leaves and the fringe then
  show at the caps.
- That variant breaks a rule GD-2 sets: one line at a quarter opacity is
  about 1.6:1 against `{colors.surface-1}`, under the 3:1 of the
  `cp.graph-line.surface1` pair. It would need a rule that a line's opacity falls
  as the number of lines rises, with hovered, selected and joined lines
  at full strength. That is a design decision, not a measurement.
- A selection at the caps shows the ring, the label and the joined
  vertices; the unjoined rest in `{colors.ink-tertiary}` stays a mass
  behind them.
- The graph is the hard case: joins made at random toward a few busy
  vertices, which no layout can untangle. A real result may cluster and
  read better. None was drawn.
- A vertex with no line to another vertex (a result's vertex that only
  talks to itself) is pushed far out by the layout and shrinks the
  fitted picture; the fit should leave such vertices aside.

**After Q-8, 2026-12-27: the figures of form B.**

Method: the scratch page of item 12 with the same synthetic graph, at
1,280 by 720 and device scale 1, in the host's headless shell on a quiet
host. "Reads" is the session's judgement of a capture: busy vertices,
their spokes and clusters of leaves can be told apart in the middle of
the picture.

| Lines and vertices | Sizes of the first row, full strength | Diameter 3 to 22 px, width 1 to 3 px, opacity 0.25 |
| --- | --- | --- |
| 1,000 and 500 | Reads; heavy around the busy vertices | Reads; a single line at the rim is dim |
| 1,500 and 750 | Crowded: wide lines and arrowheads fill the middle | Reads |
| 2,000 and 1,000 | The middle is close to a mass | Reads |
| 3,000 and 1,500 | The middle is a mass | Reads |
| 5,000 and 2,000 | A mass | Reads |
| 10,000 and 5,000 | A solid disc | Reads |

- **The threshold.** The first row's sizes hold at 1,000 lines and not at
  1,500, so the second row starts above 1,000. No size between the two
  was drawn.
- **The opacity.** With the second row's sizes, lines at 1, 0.55 and 0.4
  left the middle a mass at 10,000 lines; 0.25 separated it. At 5,000
  lines 0.55 showed the busy vertices and 0.25 was the clearest. Nothing
  under 0.25 was drawn for a resting line.
- **A selection at the caps,** with the busiest vertex selected. Lines
  not joined to it at full opacity in `{colors.ink-tertiary}` are a mass
  that hides all but the joined vertices. Left faint, they fall back and
  the selection's lines stand out. So a line not joined to the selection
  stays faint under the second row.
- **A small selection at the caps,** a vertex with two lines: the ring
  and the label show, and the label's backdrop covers the ring on the
  label's side. GD-2 now says a label covers no part of the ring.
- **Zoom.** At four times the fitted view of the caps, faint lines read
  and lines at full strength are still a mass.
- **Paint.** The commonest line color in a faint capture is `#313740`;
  `{colors.ink-subtle}` at 0.25 over the surface computes to `#323740`,
  one level off as in item 8.
- Not drawn: a real result, an accelerated browser, a device scale
  other than 1, and a temporal result.

### 8.3 What the results change

Settled:

- The harness can prove a drawing. Its browser gives WebGL 2 in
  software, inside a registered row as well, and a fixed drawing
  captures identically every time. GD-3 is not needed.
- The packages do what the plan needs: Sigma 4.1.4 draws the marks GD-2
  describes without a further package, restores a lost context, and
  builds with Graphology into one chunk of about 113 KB gzip.
- The layout is repeatable bit for bit, leaves the page free, and takes
  about 2.3 s at the caps.
- The drawing's bound stays at the default caps (Q-5).

Corrected:

- D-3: the worker keeps the matrices and calls `iterate` (section 6.1).
- The notices plugin has to read the worker's build as well as the main
  one (G-9 stands; item 6 shows how).

For WS-1, none of which the plan said before:

- Add each `unknown` line with its smaller key first, or its curve falls
  on another line's.
- Set the label font with `labelFont`, and wait for the face before
  Sigma is created.
- Set the picking paddings to about twice the reach wanted, and assert
  the reach in a row.
- Set `labelRenderedSizeThreshold` to 0, `itemSizesReference` to
  `screen`, a constant `zoomToSizeRatioFunction`, and both rotation
  settings off.
- Raise the marks joined to a selection above the rest.
- Keep the drawing's model in a module that does not import Sigma, so
  that unit rows under jsdom can import it.
- Stop the layout at a fixed count of about 150 iterations, with
  Barnes-Hut above about 1,000 vertices, and leave a vertex that has no
  line to another vertex out of the fit.

Open:

- Q-8 was answered on 2026-12-27 (form B), and GD-2 now holds the sizes
  by number of lines, the faint-line rule and the sentence on a label
  and the ring. Their figures are first values.
- Speed in an accelerated browser. In software a drawing at the caps
  moves at 4 to 6 frames a second. The scratch pages can be served for
  the maintainer to open in a browser of their own.
- A real result's picture. The synthetic graph is the hard case.
- Whether the notices carry the one copyright line that minifying drops
  (item 6).

### 8.4 WS-1 results

Built on 2026-12-27 in the worktree `.claude/worktrees/nf-graph-ws1`
(branch `nf-graph-ws1`, cut from `a95e59b84`) and landed on 2026-12-28 as
commit `b3cce9846`. "Landing", at the end of this section, has the
record.

**What an analyst gets.** The Graph view's panel has two tabs, Drawing and
Lists. Drawing is shown first where the browser can draw and the result is
within the bound. It shows the accepted result as equal circles and equal
lines in token colors, with the selection drawn on its marks. A press on a
vertex selects it as its list control does. A press on a line of one edge
selects that edge; a press on a line of several lists them with their own
counts and asks the server for nothing. The view moves by pointer, by the
keys Design §13.1 names and by Fit. Lists holds what the panel held before.

**Where it is.**

| Gap | Built |
| --- | --- |
| G-1 | `apps/web/src/networkFlow/graphDrawing/` (twelve files), the only importer of the packages, held there by the rule `frontend-graph-drawing-package-boundary`. The panel loads the drawing's surface when a drawing is first shown. The lists moved to `NetworkFlowExplorationLists.tsx` and the tab list to `NetworkFlowViewTabs.tsx`. |
| G-2 | `graphDrawingArrangement.ts`, `graphDrawingLayoutSteps.ts` and the module worker. One layout serves the whole result: 150 iterations, Barnes-Hut above 1,000 vertices, start positions from order, vertices with no line placed in rows beside the rest. |
| G-3 | Presses route through the panel's own selection action. A line groups the edges of one direction between two endpoints (Q-3). |
| G-5 | Three statements in Design §13.1's words: no graphics context, a stopped drawing with Draw again, and a result over the bound with its counts. |
| G-6 | One tab stop named Graph drawing with a description, the arrow, plus, minus and zero keys, Fit, Center selected object, and motion that ends at once under reduced motion. |
| G-9 | The notices plugin reads the worker's build as well as the page's. |

Packages, all MIT: `sigma` 4.1.4, `graphology` 0.26.0,
`graphology-layout-forceatlas2` 0.10.1 and `graphology-types` 0.24.8 as
direct dependencies of the web client, and `events` 3.3.0 and
`graphology-utils` 2.5.2 with them. The lockfile was regenerated by
`make frontend-lockfile-update`.

**Where the build departs from this plan.**

- The worker builds the layout's matrices itself and imports only the
  package's `iterate` function. Section 8.2 had the page build them with
  the package's helper. A unit test holds the result equal, bit for bit,
  to the package's own main function, exact and Barnes-Hut.
- The layout runs once and posts positions once. There are no slices, no
  progress and no budget of time: section 8.2 found a fixed count the
  better stop, and nothing reads progress.
- One layout for every bucket (WS-3's G-7) and lines that group edges
  (Q-3, planned for WS-2) are built here. NF-REQ-054h asks for both of
  the first drawing, and a drawing per bucket would have been thrown
  away. WS-3 keeps what is left of G-7.
- The statements use the workspace's existing status style. The project
  has no shared inline banner component.
- An object set that cannot be drawn whole, which a result of the contract
  never holds, shows the stopped statement and does not throw.
- Leaving a stopped drawing for Lists ends it: returning to Drawing draws
  anew, with no Draw again step.
- The saved result viewer (WS-4), sizes by count, arrowheads, labels,
  hover and the faint form (WS-2) are not built, as planned.

**What the build found.**

- **Sigma's sizes are not drawn sizes.** Measured in the harness's
  browser at device scale 1: a line is drawn at half its `size`; a vertex
  is drawn one device pixel short of twice its `size`; a picking padding
  reaches half its number; the ring is drawn a quarter pixel thinner than
  its border width and is placed from the vertex's `size`, not its drawn
  edge. The surface converts each, and the selection row measures the
  result: a vertex 5.9 CSS px across, a line 1.00, the selected line
  3.01, the ring 2 px wide at a 2 px gap, and a hit area of 4 px beyond a
  vertex and about 4 px beyond a line. The vertex and ring conversions
  were measured at device scale 1 only, and both were wrong at any other:
  a vertex is one CSS px short of twice its `size` on every screen, not
  one device pixel, and a ring's reach is in device pixels. Repaired on
  2026-12-30 (section 8.20). Corrected on 2026-12-28: the
  row's first check of a hit area pressed single points and could not
  find its edge to the pixel. Section 8.5 has the repaired check and its
  figures.
- **The pictures of section 8.2 drew every line at half its stated
  width.** The scratch pages passed widths as `size`. So "1 to 5 CSS px"
  was drawn 0.5 to 2.5, and form B's "1 to 3 CSS px at opacity 0.25" was
  drawn 0.5 to 1.5. Design §13.1's table was chosen from those pictures.
  Drawn true, its lines are twice as heavy as what was looked at. This is
  Q-9.
- **At 1280 by 720 about 130 px of the drawing shows.** The Graph view's
  work area is 257 px tall there, under the query controls. The panel
  keeps a floor of 24rem that is older than this work, so the work area
  scrolls: the drawing's region is 294 px tall with 127 px in view, and
  the lists are 335 px tall with 168 px in view. Design §13.1 gives the
  Rows view a rule for this case (the query controls collapse to one
  row) and the Graph view none. This is G-12 and Q-10. The drawing rows
  use a viewport 1,100 px tall.
- **The frame has to be set before the marks.** Sigma places marks by the
  frame it holds when it takes the graph, and setting the frame later
  only schedules a paint. The first build set it after: a vertex kept its
  place across buckets only when the panel happened to resize afterwards.
  The positions row found it.
- **Two quick presses were one press and a zoom.** Sigma's double-click
  zoom swallowed the second press and moved the view. It is switched off:
  Design §13.1 gives a double press no meaning.
- **A key pressed during a move started from the view in mid-move.** The
  view now moves toward a goal, and a further key adds to the goal.
- **The default caps equal the drawing's bound.** A result over the bound
  reaches a browser only where a deployment raised the caps, so that case
  is proven by a unit test and by no browser row.
- The project's lint refuses an object with a `then` member, which is the
  form of Sigma's style rules. Each value that changes with the selection
  is a function of the mark's state instead.
- One existing row read the lists straight after opening the Graph view
  (the Cisco Flow Search example). It now chooses Lists first, as the
  other rows do through `openGraphLists`.

**The repository's own example, drawn.** The Cisco example (1,200 flows,
173 vertices, 875 edges) shows a dense core, a second cluster and a small
outlying group at the fitted view in a window 1,100 px tall. This is the
first real result drawn; section 8.2 had only the synthetic graph. It is
drawn in software, and no accelerated browser has shown it.

**Informative figures.** The drawing's part is about 454 KB (115 KB gzip)
and the worker 6 KB in a build with the project's settings. The layout's
150 iterations took 0.11 s at 500 vertices, 1.2 s at 2,000 and 2.6 s at
5,000 with two pairs a vertex, in Node on this host under no load.

**Checks.** All ran in the worktree on 2026-12-27, local time. Another
session's runs were active on the host during most of them; none of
these checks times anything.

| Check | Result |
| --- | --- |
| The six new browser rows: `module.networkflow.browser_stateful.graph_drawing_selection`, `_positions`, `_no_context`, `_stopped` and `_layout_worker`, and `module.networkflow.accessibility.graph_drawing_keyboard` | Pass (run `ws1-a-browser-module-networkflow-0`) |
| The three new unit rows: `web.networkflow.regression.graph_drawing_model`, `_arrangement` and `_presentations` | Pass |
| The other 33 non-visual browser rows of Network Flow, the three rows of `extensions.stateful.spec.ts`, the report builder's notices row and the three Recovery rows that open the Graph view | Pass. The Cisco example's row failed first and passed once repaired (above). |
| `make test-slice AFFECTED=check` over the 40 changed paths | 908 rows pass in 304 s (run `ws1-c-affected-check`) |
| The 67 rows outside `check` that the change reaches and that are no browser group, run by owner; they include the licence report, the SBOM and the two analyzer assurance rows | 66 pass. `module.workbook.frontend_unit.verify_active_view_schema_id_selects_inspector_c_82f9499272` fails at `TimelineEvidencePanel.test.tsx:131`. That is F-1 of the cross-owner tracker, a failure of the main line whose repair is uncommitted in the main checkout. This change touches neither the test nor what it tests. |
| `make frontend-fallow-static` | Pass |
| `make generate`, `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary`, `types` and `scripts`, and `make source-check` with `CHECK=generated` and `schema` | Pass. The formatter's last pass fixed nothing. |
| `make browser-e2e SUITE=visual`, the baseline | 55 of 56 rows pass. One capture differs, `network-flow-analysis-graph-contributors`: the tab row now stands before the result's totals and the lists sit 12 px lower. |
| `make browser-e2e-visual-update`, then the ordinary suite twice | One golden replaced, `network-flow-analysis-graph-contributors-linux.png`, pixel for pixel the capture that was reviewed, with its line of the manifest. Both ordinary passes: 56 of 56 rows. The 29 `check` rows that the two files reach pass. |

**Proof by mutation.** Each mutation changed one passage of product code,
ran one registered row and was restored by digest. Every row failed.

| Mutation | Row | The row failed on |
| --- | --- | --- |
| A line's size left unconverted | `graph_drawing_selection` | The marks never read as settled |
| A selected line 1 CSS px wider, not 2 | `graph_drawing_selection` | A selected width of 1.99 against more than 2.6 |
| No gap inside the ring | `graph_drawing_selection` | An outer extent of 10 px against at least 13 |
| A hit area of 1 CSS px | `graph_drawing_selection` | A press on a line that reached nothing |
| A vertex of 9 CSS px | `graph_drawing_selection` | A diameter of 8.94 against less than 6.5 |
| The frame set after the marks | `graph_drawing_positions` | "10.0.0.2 kept its position across the Saved switch" |
| Support claimed without a graphics context | `graph_drawing_no_context` | Lists not selected |
| No listener for a lost context | `graph_drawing_stopped` | The stopped statement never shown |
| The layout not stopped with the view | `graph_drawing_layout_worker` | One worker still running |
| Arrow keys that move a quarter | `graph_drawing_keyboard` | A step of 159 px against an eighth of the region |
| Every line keyed as one direction | `graph_drawing_model` | A line's key |
| A vertex's mass counted twice | `graph_drawing_arrangement` | Positions unequal to the package's own |
| Lists always first | `graph_drawing_presentations` | "Lists" selected where "Drawing" is expected |
| Drawing always first | `graph_drawing_presentations` | "Drawing" selected where no drawing can be made |
| The bound never applied | `graph_drawing_presentations` | "Drawing" selected for a result over the bound |
| A restored context ignored | `graph_drawing_presentations` | The stopped statement still shown |
| A line of one edge treated as one of several | `graph_drawing_presentations` | Passed at first: the test's title named that press and its body never made it. With the press added, the row fails on the selection it expects. |

**Not run, and why.** The change reaches 1,588 rows of `ci`, most of them
through the lockfile and the client's build settings. 1,009 ran: 1,008
pass and one fails, as above. 564 browser rows of other owners did not
run. They reach this change only through the shared build, which the 45
browser rows that ran, in five owners, and the 56 rows of the visual
suite load. WS-V runs them. Fifteen operation rows that every `ci` runs,
and that this change gives no reason to fail, did not run either. The
strict comparison of goldens that pass belongs to WS-V too.

**Not proven.**

- No accelerated browser has shown the drawing. Every picture and every
  measurement here is from software drawing.
- The vertex and ring conversions at a device scale other than 1. Run
  since, and repaired, on 2026-12-30 (section 8.20).
- A result over the bound in a browser, since the default caps equal the
  bound.
- G-7's last criterion for the drawing, that a bucket change clears the
  object interaction. Proven since, on 2026-12-28 (section 8.5).
- That a selection made in a superseded result is refused, by a row of
  its own. The surface is rebuilt for each accepted result, a press that
  names no object of the shown set is ignored (unit test), and the
  existing stale-result tests cover the selection action it routes
  through.

**Landing.** Asked "Go on with the plan, starting by landing WS-1 on
main?", the maintainer answered "Yes, continue to plan land ws-1" on
2026-12-28.

- The work became one commit on its branch and was replayed onto the main
  line's tip, `841a0602f`, eight commits past the branch's base. Six
  paths had changed on both sides. Five merged without a conflict; the
  generated render index conflicted and was regenerated by `make
  generate`.
- Checked on the combined tree, in the worktree: `make source-check` with
  `CHECK=generated` and `schema`; `make format`, which fixed nothing;
  `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`;
  the 67 unit rows of `web.networkflow` and the 39 browser rows of
  Network Flow; the three rows of `extensions.stateful.spec.ts`, the
  notices row, the three Recovery rows, the licence report, the SBOM and
  the two analyzer assurance rows; `make browser-e2e SUITE=visual`, 57 of
  57; and one `make check`, 2,103 rows in 826 s (run `ws1-L-check`). All
  pass.
- The main line was fast-forwarded to `b3cce9846` at 05:16 UTC, once no
  build or test process had its working directory in the main checkout.
  No Make target ran there and nothing was stashed.
- One pending file of another session was on the commit's paths: the
  generated render index, with that session's hash for
  `module.assessments.json`. It was kept. The file is the commit's copy
  with that hash and `input_digest` recomputed by the generator's
  formula, which reproduces the digests of three known copies. `make
  generate` was not run there.
- Proof: the main line's tree is the checked commit's tree; the 42 paths
  on disk equal the worktree's; the other sessions' 98 pending entries and
  the patch id of their pending diff are the same before and after.
- Left to do in the main checkout: `make bootstrap PART=frontend`. Four
  interactive sessions were sent a notice that says so. The address of
  the session whose notice named the pending index line was stale.
- Not rerun on the combined tree: the 564 browser rows of other owners,
  and the rows outside `check` other than those named above.

### 8.5 WS-3's remainder, WS-6 and a repaired row

Built on 2026-12-28 in the worktree `nf-graph-ws1`, on the main line's
tip `b3cce9846`. The maintainer's "Yes, continue to plan land ws-1"
answered a list that named both steps after the landing. Twelve paths
changed. They landed the same day as `d2a394a3c` ("Landing", below).

**WS-3's remainder: a bucket change clears the drawing's interaction.**

- Two tests joined the registered row
  `web.networkflow.regression.graph_drawing_presentations`.
- The first selects a vertex, and later opens the list of a line's edges,
  and steps to another bucket each time. The selection and the list are
  gone. The last bucket draws a line between the same endpoints with no
  list open, and stepping back does not bring the list back.
- The second accepts another result while a list is open. The line of the
  same key is drawn and no list is open.
- **A guard that did nothing was removed.** The pressed line was bound to
  its bucket as well as to its result. A mutation that removed the bucket
  binding survived every test: only the panel's Previous and Next buttons
  change the bucket, and the panel clears the pressed line when either is
  pressed. The binding is gone. The pressed line is bound to its result
  and cleared by the panel's own navigation.
- G-7 now passes whole. WS-1 proved its first three criteria.

**WS-6: the Graph view asks for no example row references.**

- Read first, as Q-6's answer required. No production source of the web
  client reads `example_row_refs` or an `example_refs_*` field. No Go package
  outside Network Flow reads them but tests. Reporting's graph source
  admits a member by its type alone. So the change is not limited to
  unsaved exploration.
- The choice is stated once. `graphAggregation` in
  `networkFlowQueryModel.ts` builds the aggregation of every Graph view
  request, for default flow edges and for time buckets. The controls and
  the controller call it, and their own literals went.
- NF-REQ-047's default of `include_example_row_refs=true` is the API's
  default for a request that omits the aggregation. The workspace always
  sends one, so no adopted sentence changes.
- `example_refs_total_count` is an edge's row count whether or not
  examples are returned, so the two browser checks that sum it keep their
  figures. The audit event's `truncated_example_ref_count` now counts
  each edge's full total, as the NLSpec defines it for a query with
  examples off.
- No row pins the digest of a Graph view request; the browser rows
  compute it on the real server. G-11's second criterion had nothing to
  derive again.
- A graph is saved with its result's own query, so one saved from an
  exploration after this change is declared without examples. A graph
  saved earlier keeps its declaration. The test support that creates a
  saved graph through the API still declares examples: that is a
  declaration of its own and not a Graph view request.
- Not measured: the response's size. The 55 MB and 29 MB of G-11 stay
  estimates.

**A WS-1 row that fails in some runs, and its repair.**

- `module.networkflow.browser_stateful.graph_drawing_selection` failed
  once in a slice of 39 rows and passed alone three times. It was on the
  main line in that form from `b3cce9846` to `d2a394a3c`.
- Cause: the row pressed single points 1 CSS px inside and 2 CSS px
  outside the edge of a hit area. The library answers a press from a
  picking image whose cells are 2 CSS px square at device scale 1, and
  the frame the row measures marks in sits about 1 px off the canvas's.
  So a press that close to the edge is answered by where a cell falls,
  which depends on the direction from the mark.
- It fails by run and not by timing. Vertex IDs are issued per run, the
  layout follows them, and the same chain of four vertices is drawn
  turned differently each time. One layout missed 60 times in 60.
- The product is right. A scan of presses round two vertices found a hit
  disc of radius 7.0 CSS px for a designed 3 + 4, in 38 and 39 cells.
- Repair: the row presses once in every cell within 11 CSS px of a vertex
  and of a line's midpoint. The share of presses that select the mark
  gives its hit area, whatever the direction and wherever the cells fall.
  Presses are two frames apart, because the library takes two presses
  handled together as a double click and moves the view.
- Measured over 13 runs: a vertex's reach of 4.13 to 4.32 CSS px and a
  line's of 3.94 to 4.49, for a designed 4. A later run measured a line
  at 4.82, since a line that runs along the cells is answered in whole
  rows of them. The row accepts 3.4 to 5 for a vertex and 3 to 5.6 for a
  line.
- So the row holds a vertex's reach to about 1 CSS px and a line's to
  about 1.5. Nothing finer can be measured while the cells are 2 px.
- The row takes about 46 s alone, against about 38 s before.
- Left for WS-5: a picking image at full resolution would make a hit area
  exact, at about four times the fill cost of the picking pass
  (Estimate). It is one setting of the library. The measurement at the
  caps is where that cost can be read, so the setting is unchanged.

**Checks.** All in the worktree, on the final tree unless a line says
otherwise.

| Check | Result |
| --- | --- |
| `make generate`, `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, and `make source-check` with `CHECK=generated` and `schema` | Pass |
| `make test-slice AFFECTED=check` over the 11 paths changed before the repair | 200 rows pass in 164 s (run `ws6-affected-check`). The twelfth path, the browser test, adds no row of `check`: `make test-affected` gives 189 rows in 45 units with it and without. |
| The 39 browser rows of Network Flow outside the visual suite | 39 pass (run `ws1-W7-browser-module-networkflow-0`). Before the repair, 38 of 39. |
| The 15 rows outside `check` that the change reaches and that are no browser group, run by owner: the packaged server's and the operator's process rows, the harness's native fixture rows and two fixture admission rows | 15 pass (runs `ws6-X-…`) |
| The repaired row, `make test-stress` with `REPEAT=16 LOAD=none` | 16 of 16 (run `ws6-stress-3`). Under tighter bounds before: 12 of 12, then 7 of 8, the eighth being the 4.82 above. |
| The two visual rows of Network Flow | Pass (run `ws6-visual-nf`) |
| Browser rows of other owners that open the Graph view: two of Extensions, one of the workbook, the report builder's notices row | Pass, before the repair. The repair changes one test file, which only the six drawing rows read. |

**Proof by mutation.** As in section 8.4: one passage of product code
changed, one registered row run, the file restored by digest. Every row
failed.

| Mutation | Row | The row failed on |
| --- | --- | --- |
| The pressed line not cleared on a bucket change | `graph_drawing_presentations` | A line still selected in the last bucket |
| The pressed line not bound to its result | `graph_drawing_presentations` | A line still selected in the result that replaced the first |
| The default request asks for examples | `module.networkflow.frontend_integration.verify_production_network_flow_grids_read_only_b_f662be335e` | The request's aggregation |
| A time bucket request asks for examples | `web.networkflow.regression.temporal_graph_controls_bucket_navigation` | The request's aggregation |
| A hit reach of 2.5 CSS px for every mark | `graph_drawing_selection` | A vertex's reach of 2.98 against more than 3.4 |
| A hit reach of 5.5 CSS px for every mark | `graph_drawing_selection` | A vertex's reach of 5.77 against less than 5 |
| A line's hit reach of 0 | `graph_drawing_selection` | A press on a line that reached nothing, before the count |
| A line's hit reach of 7 CSS px | `graph_drawing_selection` | A line's reach of 7.28 against less than 5.6 |

A hit reach of 1 CSS px for every mark was run under the earlier lower
bound of 3.5 and measured 1.39.

**Not run, and why.** The twelve paths reach 833 rows of `ci`. 189 are
in `check` and pass. Of the 644 others, 610 are browser rows: 42 ran and
pass, and 568 of other owners did not. Those reach this change only
through the shared build, which the rows that ran load. WS-V runs them.
Of the remaining 34, the 15 that the change itself reaches ran. The other
19 are rows that every `ci` runs, and this change gives them no reason to
fail. No whole `make check` ran: the change is the Network Flow client
and its tests, and the affected part of `check` covers it.

**Not proven.**

- The response's size with examples off.
- The repaired row at a device scale other than 1. Its cell size is the
  harness's.
- No accelerated browser has shown the drawing, as before.

**Landing.** Asked "Want me to land WS-3, WS-6 and the test repair on
main: one commit on the branch nf-graph-ws1, rechecked at main's tip,
then a fast-forward of main in the main checkout?", the maintainer
answered "Yes, land them on main" on 2026-12-28.

- The twelve paths became one commit on the branch, `d2a394a3c`. The main
  line was still at `b3cce9846`, the commit's parent. Nothing was
  replayed, the committed tree is the tree that was checked, and no check
  was rerun.
- The main line was fast-forwarded at 11:23 UTC, once no build or test
  process had its working directory in the main checkout. No Make target
  ran there and nothing was stashed.
- One pending file of another session was on the commit's paths, as at
  the first landing: the generated render index, with that session's hash
  for `module.assessments.json`. It was kept the same way. The digest
  formula again reproduced the three known copies.
- Proof: the main line's tree is the commit's tree; the twelve paths on
  disk equal the worktree's, but for the index's two pending lines; the
  other sessions' 99 pending entries and the patch id of their pending
  diff are the same before and after.
- Four interactive sessions were sent a notice of the move.
- Still to do in the main checkout: `make bootstrap PART=frontend`.

### 8.6 WS-2 results

Built on 2026-12-28 in the worktree `nf-graph-ws1`, on the main line at
`63934c67e`. Asked "Want me to start WS-2 with Design's stated line
widths kept?", the maintainer answered "Yes, start ws-2", which is form A
of Q-9. Sixteen paths changed. It landed the same day as commit
`c6d2a6e34` ("Landing", at the end of this section).

**Its labels follow the rule of GD-4** (section 7.4). The rule was
proposed when this was built, and the maintainer adopted it into Design
later the same day.

**What an analyst gets.** A vertex's area follows its flow count and a
line's width the rows it stands for. A line whose direction is known ends
in an arrowhead. The busiest vertices show their addresses. A selected
vertex has a ring, a selected line is wider, the marks joined to the
selection keep their color and size, and every other mark is drawn small
and dim beneath them. The mark under the pointer is drawn in the
strongest color with its address, or for a line its two endpoints'
addresses. A drawing of more than 1,000 lines draws its lines thin and
faint, and whole where one is selected, pointed at or joined to the
selection.

**Where it is.** All under `apps/web/src/networkFlow/graphDrawing/`.

| Part of G-4 | Built |
| --- | --- |
| Sizes | `graphDrawingScale.ts` holds the two rows of Design §13.1's table once. A result has one scale: a row and two greatest counts. The row is the second where the result's drawing, or any one bucket's, holds more than 1,000 lines. The greatest row count is taken over the lines of every bucket and the greatest flow count over the result's vertices. `graphDrawingModel.ts` gives a line its row count, the sum of its edges' `flow_row_count`. |
| Colors, states and layers | `graphDrawingStyles.ts` gives every value the library paints for each state of a vertex and a line. Every color is a token's, read from the generated token values. Muted marks are painted first, then marks at rest, then labels, then the selected and the pointed-at vertex. |
| Arrowheads | In the same file: an arrowhead where the line's edges are `client → server` or `source → destination`, none for unknown direction. |
| Selection | `graphDrawingEmphasis.ts` names the selected mark and the marks joined to it in one drawing. It answers with nothing for a selection the drawing holds none of. The panel never hands it one: its navigation state checks every selection against the objects shown. |
| Labels | `graphDrawingLabels.ts` chooses the labels from the vertices' places in the view. `GraphDrawingSurface.tsx` asks it again after a frame at another zoom or region size. Moving the view chooses nothing again, since every label moves alike. |

The five new files are entered in `tools/frontend_source_ownership.json`.

**Readings of Design that are this plan's own.** Design leaves each of
these open. The build took the reading named, and another reading would
change the drawing.

- A label lies to the right of its vertex, which is the library's
  default. Design names no side (Q-12).
- The labels of the selected vertex, of a selected line's endpoints, of
  the vertex under the pointer and of a pointed-at line's endpoints are
  drawn whatever they cover. The adopted "each only where it covers no
  label already drawn" is taken to bind the vertices offered in
  descending flow count. That reading does not reach the next sentence,
  "A label covers no part of its own vertex or of the selected vertex's
  ring", which is stated of every label. There the build and Design
  differ in one case: the label of the vertex under the pointer, and of
  a pointed-at line's endpoints, is drawn where it covers the selected
  vertex's ring. Found on 2026-12-28 at the recheck for GD-4, by reading
  `graphDrawingLabels.ts`. No capture shows it and no row tests it. Not
  changed: Design also says that the label of the vertex under the
  pointer is drawn and gives a label no side, so the remedy turns on
  Q-12.
- An arrowhead is five times as long and four times as wide as its line
  is drawn, the library's proportions: about 30 by 24 CSS px on the
  widest line of a small drawing and 5 by 4 on a line 1 px wide. Design
  gives an arrowhead no size.
- The mark under the pointer changes color and does not change size, so
  that it does not move from under the pointer.
- Vertices of equal flow count are offered their labels in the order of
  their identifiers, so the same result labels the same vertices.

**A WS-1 defect found and repaired.** The library keeps a mark's state
when the marks of its drawing are replaced and a new mark has the same
key. On the main line the surface forgot its own record of the selection
on such a change and left the library's. So a vertex selected in one
bucket kept its ring in the next bucket that drew the same vertex, with no
selection and no drawer. The surface now clears the selected and joined
states before the marks are replaced. The positions row selects a vertex,
steps to a bucket that draws it too, and reads every mark at rest.

**Labels in a dense drawing.** A test result of two busy vertices with
500 one-flow neighbors each (1,002 vertices, 1,001 lines) was drawn in
the product by the rule as Design states it. Labels covered most of both
clusters. A one-flow vertex's label lay on the two busiest vertices, and
the capture reader found one of the two. The same result by the rule of
GD-4 shows a label on each of the two busiest vertices, along the right
rim of each cluster and in the clear band round each hub. Captures of
both are in the session's scratch folder, which is not kept, and went to
the maintainer on 2026-12-28.

**Found and not built.**

- A label is cut where the region ends. The rightmost vertex of a fitted
  drawing has its label past the region's edge or under the contributor
  drawer: with the drawer open, `10.0.0.4` read `10.0.0.` (Q-12).
- In a dense drawing the pointer raises a neighbor of the vertex it is
  on. A hit area reaches 4 CSS px beyond a mark's edge, as Design states,
  and the library resolves it in cells of 2 CSS px. Where the one-flow
  vertices of the large test result lie about 5 px apart, the hit areas
  of several hold the pointer, and the library answers with one of them.
  In four of ten runs it was not the vertex whose drawn shape the pointer
  was on. In one later run the vertex that answered had its center 7.3
  CSS px from the pointer. Design does not say which mark answers where
  hit areas overlap. A press there selects the neighbor. Zooming in separates the marks, since sizes do not follow the
  zoom. Left for WS-5 with the picking image of section 8.5: the remedy
  is to answer with the mark whose drawn shape holds the pointer before
  one whose margin does, which the library's picking does not do.
- The selection row has little room in its time limit. It takes 36 to 46
  s alone against a limit of 60 s. Under another session's harness run
  on the same host it took 72 s and failed. It is the WS-1 row that
  section 8.5 repaired, and it is not changed here.
- On the scratch page of the pointer repair, the browser drew a canvas
  that lies at a fraction of a pixel on whole pixels. The library places
  the pointer from the canvas's box, so it takes the pointer to be up to
  half a CSS px from where the picture shows it. That is inside one cell
  of the picking image. Not measured in the product, and left as it is.
- Q-9's form A asked for a look at true widths on a real result. The
  widths were seen at their true size in the product on two test results
  (7 and 1,002 vertices). No analyst's data was drawn, and no figure of
  the table changed.

**How the browser rows read the drawing.** A mark on the canvas is not an
element. The rows read a capture of the region, a screenshot of it. Each
token color lies at its own distance along one line from the surface's
color, so a pixel is told by that distance. The reader returns each
vertex's place, paint, diameter and ring and whether its label shows. For
a line asked about, it returns paint, width, strength and whether the
line ends in an arrowhead.

**Five faults in that reading, and their repairs.** The four changed
rows failed in 3 to 5 of every 40 repeat runs. Three repairs of the
reader each read the captures that had failed and misread others. A
failed row's trace keeps every capture its reader was given, so the 73
distinct captures of the thirteen traces kept by then were read again,
outside the harness, by every version of the reader. That showed two
causes in the reader. Later runs showed a third, and two in the rows.

- Reader, measuring by whole pixels. It summed the paint along a ray
  from a shape's center, and across a line, one pixel at a time. By
  direction, such a sum is up to half a pixel off. A busy vertex centered
  on a pixel read 10.45 px on its diagonals and 10.94 elsewhere, and the
  limit for a round shape was 0.6. One capture's selected line, drawn at
  45 degrees, read 5.35 or 6.12 CSS px as its endpoints were taken a
  tenth of a pixel apart, for a true 5.89 and a limit of 0.5 either way.
  The reader now reads between pixels at a quarter-pixel pace, and places
  an edge where a color's share passes one half. That line reads 5.888 to
  5.889. A ring reads 1.94 to 2.07 CSS px from its vertex and 1.86 to
  2.00 wide, for Design's 2 and 2.
- Reader, shapes that touch taken for one. A step meant to drop a shape
  found twice dropped every shape that overlapped a larger one. A raised
  vertex among close neighbors was found and then dropped for a neighbor
  0.2 px larger. Two shapes are now one only where their centers lie
  within 1 CSS px.
- Reader, a neighbor's label taken for a vertex's own. A vertex read as
  labelled where any text began within 40 CSS px to its right. In a
  large drawing another vertex's label lies that near, so the
  large-drawing row could fail on a correct tree. It did so in the run of
  one mutation, on a line that the mutation cannot reach. A vertex now
  reads as labelled where text begins within 8 CSS px of a point 5 CSS px
  past its edge; a label's text begins 6 past it. All 238 readings of a
  labelled vertex of at least 5.2 CSS px in the captures stay labelled,
  with the first stroke 2 to 5 CSS px past that point, and so does the
  vertex under the pointer in all 8 captures that have one. The nearest
  shape that reads as labelled is 29 to 132 CSS px from the vertex the
  row points at, where it was 13 to 120, and in the capture that failed
  it is 32, where it was 7.7.
- Rows, a press left the pointer where it pressed. A press that opens
  the drawer moves the drawing 210 CSS px, and the mark that came under
  the pointer was drawn raised: in one run, the line the row then read as
  joined. A press now rests the pointer in the region's corner.
- Rows, the pointer placed from the box's corner. A capture of the region
  begins at the whole pixel at or before the corner of the region's box.
  The box's top is at a fraction of a pixel, 560.84 CSS px, and the
  browser gives a pointer event a whole pixel. The rows put the pointer
  at the box's corner plus a point read in a capture, so it fell up to
  0.84 CSS px below that point. In one run that put a neighbor's center
  7.98 CSS px from where the row took the pointer to be, against the
  row's bound of 7.91. A scratch page with one red pixel in a canvas, at
  four tops from 560 to 560.84, showed where a capture begins and that a
  pointer position is cut to a whole pixel. One function of the reader's
  module now places the pointer, on a whole pixel of the capture's own
  frame, and the row measures from that pixel.

One rule now tells a vertex. Its radius is the reach that the most of its
48 rays end at, and a shape is a vertex where at least four fifths of the
rays end within 0.4 px of that. The limit is from the captures and not
from an estimate: in the 57 captures of small drawings, each of the 178
true vertices has at least 92 in 100 of its rays there, and no other
shape as large has over 69. An edge still reads up to a quarter pixel off
where another color lies under it.

| Read by the rebuilt reader | Result |
| --- | --- |
| 57 captures: drawings of 4 and 7 vertices, and the two busiest of 1,002 | In every capture the vertices that at least two of the three earlier readers agreed on. None missed and none added. |
| 16 captures of the 1,002 vertices, read for shapes from 3 CSS px | Both busy vertices in all 16, and the raised vertex in all 8 taken with the pointer on one. Of the others 186 to 1,002, where the reader before found 68 to 1,002. |
| The 35 lines the rows asked about in those captures | The same paint and strength. A muted line reads 0.99 to 1.00 CSS px (0.96 to 1.01 before) and a faint line 0.74 (0.72 to 0.75). |
| Scratch page: a chain of four at two layouts, eight selection states, sixteen places a quarter pixel apart | 256 of 256 read whole. The first reader missed a vertex in 15. |
| Scratch page: two busy vertices with 500 muted lines each, eight variants | Both busy vertices in all eight, asked for shapes of at least 11 CSS px |

What the reader does not do, stated in its notes:

- It does not tell a shape of about 5 CSS px from a square as wide. A
  piece of a selected line at least 5.2 px wide that shows between a
  vertex and a label reads as a vertex, and so does a clump of smaller
  marks. The large-drawing row therefore asks for shapes of at least 11
  CSS px where it reads its two busy vertices. The rows of small drawings
  count every shape of at least 5.2, since a muted vertex is 6.
- It does not find a muted vertex that several muted lines end at, nor a
  vertex that a label hides more than a fifth of.
- It looks for a label on the right only.

**Repeat runs.** `make test-stress` with `REPEAT=10 LOAD=none`, but for
the fourth line.

| Run | Rows | State | Passed | Failures and their causes |
| --- | --- | --- | --- | --- |
| `ws2-stress-01` | The four changed | First reader | 35 of 40 | Selection row once: a muted vertex missed (whole pixels). Large-drawing row four times: the pointer raised a neighbor, and the row now takes the raised vertex within one hit area of the pointer. |
| `ws2-stress-02` | The four changed | Second reader | 36 of 40 | Large-drawing row three times: a patch of piled muted lines read as a vertex. Selection row once: a ring's gap read 0.25 (whole pixels). |
| `ws2-stress-03` | The four changed | Third reader | 37 of 40 | Large-drawing row twice: a busy vertex not read as round (whole pixels), and a raised vertex dropped (shapes that touch). Marks row once: the pointer left over a line. |
| `ws2-draw-07` | All eight, once | Rebuilt reader, lines as before | 7 of 8 | Selection row: the 45-degree line above. The line measure then took the reading between pixels too. |
| `ws2-stress-04` | All eight | Rebuilt reader | 80 of 80 | None. The label fault and the pointer fault were both present. |
| `ws2-stress-05` | The two that read labels | With the label repair | 19 of 20 | Large-drawing row once: the pointer placed from the box's corner. |
| `ws2-stress-06` | All eight | With the pointer repair. Only the ownership manifest's entries came later. | 80 of 80 | None |

**Checks.** All in the worktree, on the final tree unless a line says
otherwise.

| Check | Result |
| --- | --- |
| `make generate` after the catalog edits, `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, and `make source-check` with `CHECK=generated` and `schema` | Pass |
| `make test-slice AFFECTED=check` over the sixteen paths | 201 rows pass in 74 s (run `ws2-affected-check-3`). A first run failed one of them: the five new files were not in the frontend source ownership manifest. `make test-affected` gives the same 190 rows in 45 units with that manifest among the paths and without. |
| The eight drawing rows, ten times each | 80 of 80 (run `ws2-stress-06`) |
| The 41 rows of Network Flow outside `check` and outside the visual suite: 40 browser rows and one process row | 41 pass on a free host (run `ws2-G-nf-browser`). A first run beside another session's harness run failed nine: eight on a resource conflict with that run, and the selection row at its time limit. |
| The 16 rows outside `check` that the change reaches and that are no browser group, run by owner: the packaged server's and the operator's process rows, six rows of the harness's browser support, and one row each of its command surface, its evidence accounting, the object store and Network Flow, the process row of the line above | 16 pass (runs `ws2-G-x-…`) |
| The two visual rows of Network Flow | Pass (run `ws2-F-visual-nf`) |
| Browser rows of other owners that open the Graph view: two of Extensions, one of the workbook, the report builder's notices row | Pass (runs `ws2-F-graph-…`) |

**Proof by mutation.** As in section 8.4: one passage of product code
changed, the registered row run, the file restored by digest. Thirty
mutations. Twenty-nine fail their row, each on a check that its change
reaches, and the failing line was read for every one. The thirtieth
passes its rows and is under "Not proven". The thirteen mutations of the
marks' unit row ran before the reader's and the rows' last repairs,
which change no product file and no unit test but the model's. The
first mutation ran again after that test's change. The sixteen browser
mutations ran after every repair of the reader and the rows. Only the
five entries of the ownership manifest came later, and no drawing row
reads that file.

Two of the first runs proved less than they seemed to, and both are
repaired:

- A line's rows counted by its edges passed the model row. The row's
  result gives every edge one row, so a sum and a count were equal. The
  test now also sums edges of four rows each.
- A raised line left faint failed the large-drawing row on a line that
  the mutation cannot reach. That was the label fault above.

| Mutation | Row | The row failed on |
| --- | --- | --- |
| A line's rows counted by its edges, not summed | `web.networkflow.regression.graph_drawing_model` | Lines of 5, 5 and 6 rows for 8, 8 and 12 |
| Sizes by a count's share, not its square root | `web.networkflow.regression.graph_drawing_marks` | A vertex of 11.5 for 17, and a line of 2 for 3.24 |
| The table's second row from 1,000 lines, not from 1,001 | The same | The sizes of a drawing of 1,000 lines |
| The greatest row count taken over the whole result, not over each bucket | The same | A greatest row count of 6 for 15 |
| A selected vertex's lines not joined to it | The same | The marks joined to a selected vertex |
| A label drawn over a label already drawn | The same | A label beside one already drawn |
| A label kept off a busier vertex only, not one as busy | The same | A label over a vertex of its own count |
| No label color given to the library | The same | A label in the library's black |
| A muted vertex keeps its size | The same | A muted vertex at its own 20 CSS px, for 6 |
| A line joined to the selection stays faint | The same | A joined line's opacity of 0.25 for 1 |
| An arrowhead on every line | The same | An arrowhead on a line of unknown direction |
| No color given for a label's backdrop shadow | The same | A backdrop shadow that is not the surface's color |
| Labels offered in ascending flow count | The same | The order of the labels drawn |
| The selected vertex's ring not kept clear of labels | The same | A label over the ring |
| A line drawn at half its width | `graph_drawing_marks` | A line of 3.0 CSS px for 6 |
| A vertex drawn 2 CSS px wider | `graph_drawing_marks` | A vertex of 30.0 CSS px for 28 |
| No labels chosen | `graph_drawing_marks` | The busiest vertex without its label |
| Nothing muted under a selection | `graph_drawing_marks` | The selected, joined and muted vertices, counted 1, 1 and 5 |
| No arrowhead on a line of known direction | `graph_drawing_marks` | A line's end 0.99 times as wide as its line, for more than 1.6 |
| The vertex at the other end of a selected vertex's line not joined | `graph_drawing_marks` | The selected, joined and muted vertices, counted 1, 1 and 5 |
| A muted line keeps its width | `graph_drawing_marks` | Five vertices read for seven. A muted vertex is not read under muted lines as wide as itself, so the row stops before it measures a muted line. |
| The vertex under the pointer not recorded for its label | `graph_drawing_faint_lines` | The vertex under the pointer without its label |
| Lines at full opacity above 1,000 lines | `graph_drawing_faint_lines` | A line's strength of 1 at rest, for under 0.3 |
| The table's first row whatever the number of lines | `graph_drawing_faint_lines` | A busiest vertex of 28 CSS px for 22 |
| A selected line 1 CSS px wider, not 2 | `graph_drawing_faint_lines` | A selected line of 4.0 CSS px for 5 |
| Labels by Design's sentence as it stands, without the rule of GD-4 | `graph_drawing_faint_lines` | The two busiest vertices never read as two: labels lie on them |
| A line under the pointer stays faint | `graph_drawing_faint_lines` | A pointed-at line's strength of 0.25, for over 0.9 |
| A ring 2 CSS px further out | `graph_drawing_marks` and `graph_drawing_selection` | No ring read at the selected vertex, in both rows |
| The selection's state left on marks drawn again | `graph_drawing_positions` | A mark not at rest in the next bucket, with nothing selected |

**Not run, and why.** The sixteen paths reach 837 rows of `ci`. 190 are
in `check` and pass. Of the 647 others, 612 are browser rows: 44
ran and pass, and 568 of other owners did not. Those reach this
change only through the shared build, which the rows that ran load. WS-V
runs them. Of the remaining 35, the 16 that the change itself reaches
ran. The other 19 are rows that every `ci` runs, and this change gives
them no reason to fail. No whole `make check` ran: the change is the
Network Flow client and its tests, and the affected part of `check`
covers it. Another session's harness run shared the host during the
browser mutation runs, the visual rows and the other owners' rows. None
of those makes a timing claim.

**Not proven.**

- The labels of a pointed-at line's two endpoints, which Design states.
  The build draws them. The mutation that leaves them out passes both
  rows that point at a line. In the small drawings every vertex shows
  its label at rest. In the large one the pointer can be put with
  certainty only on the line between the two busiest vertices, which
  show their labels at rest. A proof needs a drawing in which an
  endpoint has no label at rest and its line can be pointed at alone.
  Proven since, by WS-9's row (section 8.14).
- That no fault of the five kinds above is left in the rows. The fourth
  repeat passed 80 of 80 with two of them present.
- How the sizes, the labels and the faint lines read on an analyst's
  data. Two test results were looked at.
- The cost of choosing labels at the caps. Labels are chosen again after
  a frame at another zoom or region size. WS-5 measures it.
- The rows at a device scale other than 1.
- No accelerated browser has shown the drawing, as before.

**Landing.** The maintainer's instruction was "Do step 2, then stop: Land
WS-2 on main: one commit, replayed onto main's tip and rechecked, then
fast-forwarded", given on 2026-12-28 after the question "Land WS-2 on
main as built, with the ring case left open in the plan?". Q-11 was
answered and GD-4 adopted before it, so the rule of the build's labels is
Design's.

- The sixteen paths became one commit on the branch, `d3b47d0b8`, at the
  worktree's base `63934c67e`. Its tree is the tree this section's checks
  ran on. The branch `nf-graph-ws2-validated` keeps it.
- The main line had moved seventeen commits, to `075f6b9e3`, and they
  change three of the sixteen paths. The commit was replayed there as
  `5bee19aeb`. Only the generated render index conflicted: the main
  line's copy was taken and `make generate` rebuilt it. The browser batch
  manifest and the source ownership manifest joined without conflict, and
  the ownership manifest holds the five new files. `make format` changed
  nothing. Thirteen of the sixteen paths are byte for byte those of
  `d3b47d0b8`. The other three are those two generated files and the
  ownership manifest.
- One of the seventeen commits moved field groups, disclosures and labels
  to the control layer and draws form labels in a narrower face, which
  can move the drawing's region on the page. The sixteen paths hold no
  field group, disclosure or form label, and the rows do not depend on
  where the region lies. They pass on the replayed commit (table below).
- While the checks ran on `5bee19aeb`, the main line moved two commits
  more, to `9bdfac310`: another thread's tracker, and the Go file that
  seeds the Recovery browser fixture's deck. The commit was replayed
  again as `c6d2a6e34`. Nothing conflicted and `make generate` changed
  nothing. The sixteen paths are byte for byte those of `5bee19aeb`, and
  the two trees differ by those two files only.

| Check | On `5bee19aeb` | On `c6d2a6e34`, the commit that landed |
| --- | --- | --- |
| `make lint CHECK=frontend`, `frontend-boundary` and `types` | Pass | Pass, reused |
| `make source-check CHECK=generated` and `schema` | Pass | Pass, run again |
| The affected part of `check`, 201 rows | 199 pass in a first run, 201 in a second on a quiet host | 201 pass: 19 cached units run again, 15 reused |
| The 41 Network Flow rows outside `check` | 41 pass | 41 pass: all nine cached units reused |
| The two Network Flow visual rows and the visual fixture registry row | 3 pass | 3 pass, run again |
| The four rows of other owners that open the Graph view | 4 pass | 4 pass, reused |
| The 16 other rows the change reaches | 16 pass | 16 pass: five units run again |
| The eight drawing rows, ten times each | 80 of 80 | Not run again |

- The two rows of the first run failed while two other sessions' harness
  runs shared the host. A Network Flow unit test of the grids took
  15.3 s against its limit of 15 s. A Recovery test of the operator's
  backup replay allows under one second between the first run's
  timestamps and the replay's, and the gap was 1.08 s. Each passed three
  times alone on a quiet host, the first in 1.1 s as before this
  workstream, the second in 47 s for 82 s beside the other runs. The
  grids test's file reaches no drawing code, and neither this change nor
  the main line's nineteen commits touch the Recovery module or its
  operator test. Neither row was changed. The Recovery test's allowance
  is its owner's to judge.
- Not run again on `c6d2a6e34`: the ten repeats of the eight drawing
  rows. Each of their units reads 4,654 files, and every one has the same
  bytes in the commit that landed, by the two runs' plans. The Go file
  that the main line changed is read by Go architecture and harness
  units and by none of the cached browser units. The visual rows are
  never cached, and they ran again.
- Not run on either replay: the thirty mutations, since neither replay
  changes a product file or a test among the sixteen paths; a whole
  `make check`; and the 568 browser rows of other owners, as before.
- The main line was fast-forwarded at 21:14 UTC. The landing held the
  main checkout's workspace lock alone and found no build or test process
  with its working directory there. No Make target ran there and nothing
  was stashed.
- One pending file of other sessions was on the commit's paths, as at the
  earlier landings: the generated render index, now with four pending
  input hashes (the view schemas of hosts and of identities, a harness
  module of schema object ownership, and `module.assessments.json`).
  They were kept the same way. The digest formula again reproduced the
  three known copies.
- Proof: the main line's tree is the commit's tree; the sixteen paths on
  disk equal the commit's, but for the index's four pending hashes and
  its digest; the other sessions' 318 pending entries and the patch id of
  their pending diff are the same before and after, and so is the main
  checkout's status list.
- Five sessions were sent a notice of the move. Three on this host have
  it in their inboxes. Two on another machine were offline, and theirs
  are queued.
- The four drawing packages were found installed in the main checkout
  before the landing. This plan did not run `make bootstrap
  PART=frontend` there, and the item is closed.
- The case of the selected vertex's ring, under "Readings of Design that
  are this plan's own" above, is open.

### 8.7 WS-4 results

Built on 2026-12-28 in the worktree `nf-graph-ws1`, on the main line at
`9ef245566`. The maintainer's instruction was "Do step 3, then stop: WS-4:
draw saved graph results in the Graph view". Twenty-six paths changed. That
instruction ended at the build. They landed the same day as commit
`394d40aa2` ("Landing", at the end of this section).

**What an analyst gets.** A saved graph's result opens on its drawing
where the browser can draw it, under the same two tabs as an exploration
result. It is the drawing of sections 8.4 and 8.6, with the same sizes,
labels, selection and keys. A press on a vertex, or on a line of one edge,
opens the saved graph's contributors as that object's entry in the lists
does. A press on a line of several edges lists them in the same drawer,
and choosing one opens its contributors. The choice between `Drawing` and
`Lists` is one choice for the Graph view: made on a saved result, it holds
for the exploration result, and the other way. A saved result keeps its
drawing's positions while it stays the viewer's result, across the two
tabs and across the switch to Explore and back.

**The saved states still show.** The saved graph's heading, its status
line, its notices, a build's progress, a failure and the last safe result
stand above the two tabs as before, and the Network Flow browser rows
that exercise them pass, among the 42 of the table below. One state is
new: a result with no object, or a bucket with none, states so in the
exploration panel's words and shows no canvas, as NF-REQ-054h requires.
The viewer had no such statement before.

**Where it is.** All under `apps/web/src/networkFlow/`.

| Part of G-8 | Built |
| --- | --- |
| One component, two hosts | `graphDrawing/GraphPresentations.tsx` holds what the exploration panel and the saved result viewer share of the two presentations: the tabs, which shows first, the three cases with no drawing, the stopped statement with `Draw again`, what a press on a mark selects, the description, and the statement of a selection outside the view. Each host gives it its lists, its drawer and its way to select. The exploration panel went from 840 lines to 629. |
| One reading of a result | `networkFlowGraphObjects.ts` holds the index that the exploration navigation built for itself: a result's vertices and edges with their selectors and labels, the objects of each bucket, and the object a selection names. Both hosts read a result through it, so the lists and the drawing of either hold the same objects. |
| A line's edges | `NetworkFlowGraphLineEdges.tsx` is the list of the edges of a line of several, moved out of the exploration panel. Both drawers show it. |
| The viewer | `NetworkFlowSavedGraphPanel.tsx` builds its lists and its drawing from one object set, selects through the saved graph's own controller, and holds the pressed line as its own state, bound to its result. |
| Session memory | `graphDrawingSession.ts` gives the Graph panel one choice of presentation and each host's result positions of its own. The workspace holds both, so they outlive the viewer. |

The four new files are entered in `tools/frontend_source_ownership.json`
and in the folder's `README.md`.

**Readings of the adopted text that are this plan's own.** The adopted
text leaves each of these open. The build took the reading named, and the
maintainer overturns any of them by saying so.

- **One choice of presentation for the whole Graph view.** NF-REQ-054h
  says "The panel shows one presentation at a time" and that the chosen
  presentation is session memory. "The panel" is read as the Graph panel,
  which holds the exploration result and the saved result viewer in turn.
  The other reading gives each of the two a choice of its own.
- **The viewer's lists take the exploration lists' order.** Both read one
  index, so a saved result's vertices are listed by address and its edges
  by endpoints, protocol and port, compared by code unit. Before, the
  viewer ordered both by label in the browser's locale. An object the
  result gives no selector for is no longer listed; before it was listed
  and could not be pressed. A valid result gives every object a selector.
- **The two presentations share a box at least 24rem tall**, the Graph
  panel's existing floor. Design says of the Graph view that "choosing a
  tab moves no surrounding control" and of the viewer only that it "has
  the same two tabs". With the box, choosing a tab moves nothing below it
  for lists shorter than the box. Lists longer than it still push what
  lies below, and short lists now leave room under them (Q-13).
- **A line's edges are listed in the viewer's drawer**, where its
  contributors are shown. Close and Escape return focus to the drawing's
  region while `Drawing` is shown, and otherwise to the selected entry,
  then to a list's page navigation, the bucket navigation and `Reload`.
  That is the order of Design's chain for a graph drawer. Design ends it
  at the graph region and the workspace's fallback, and the viewer ends
  it at its own `Reload`.
- **Focus returns only from Close and Escape.** Before, the viewer put
  focus on the entry last pressed whenever the selection became empty
  and that entry was still listed, whatever had emptied it. Design says
  "Newer interaction, result replacement, subview departure, and
  authority loss invalidate obsolete focus intentions."
- **The selected entry of the lists is a pressed button**, as the
  exploration lists' Select controls are, so that a selection made in the
  drawing shows in the lists.

**Three defects found and repaired.**

- **WS-1: a drawing shown again could keep "Selected object is outside
  the view".** The surface remembered what it last told its host about
  the selection's place and started that memory at "in view". A surface
  that came back fitted, after `Lists`, therefore said nothing, and the
  host kept the statement of the surface before it. The memory now starts
  empty, so a surface's first answer is always given. The new browser row
  moves a selection out of view, goes to `Lists` and back, and reads no
  statement.
- **The saved graphs panel moved its result when the drawer opened.** Its
  rows shared the panel's spare height. The drawer took that height, and
  the result card moved by 9 px under the pointer that had just pressed
  it. The rows now take their own heights.
  The new browser row found it: marks read with the drawer open lay one
  pixel from the same marks read with it closed.
- **WS-2: an export nothing imports.** `graphDrawingFaintAbove` in
  `graphDrawingScale.ts` is read only in that file, and
  `make frontend-fallow-static` fails on it on the main line since
  `c6d2a6e34`. Another session found it on 2026-12-28. That gate runs in
  `ci` only, and WS-2's checks left it out. The name is no longer
  exported. The gate's one remaining finding in the web client is the
  report builder's `textLimit`, which its own tracker holds.

**Found and not built.**

- **The viewer's drawer opens below its result.** In the exploration
  panel the drawer opens beside the drawing. In the viewer it opens under
  the result card, whose two presentations now take at least 24rem. At
  1440 by 900 the card ends below the window, so a press on a mark
  shows the ring and nothing else until the analyst scrolls. The
  operation notice that follows a save lies below the window as well.
  This is the viewer's layout from before the drawing, and its remedy is
  a matter of room (Q-13, with WS-7).
- **The viewer follows none of Design's selection rules for exploration**
  (Q-14). A bucket change keeps the selection and its drawer; the build
  marks the selected object only in a bucket that holds it. The drawer
  names the saved graph and not the selected object. A result of more
  than 500 vertices or 1,000 edges pages its lists, a selection made in
  the drawing may be of an object on a page not shown, and `Lists` then
  marks nothing and offers no way to it. All of this was so before the
  drawing but the last, which the drawing makes reachable.
- **The viewer's drawer states no temporal context.** Design says "A
  temporal vertex's contributor context MUST identify the full query
  range; a temporal edge's context MUST identify its exact bucket" and
  names no host. The exploration drawer says both. The viewer's drawer
  says neither, as before this change.
- **No border was given to the viewer's drawing.** The result card bounds
  it, and its focus ring shows its box. Looked at in four captures taken
  from the new row at 1280 by 1100.

**Checks.** All in the worktree, on the final tree unless a line says
otherwise.

| Check | Result |
| --- | --- |
| `make generate`, `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, and `make source-check` with `CHECK=generated` and `schema` | Pass. The types check failed once, on a test's own typing, and passed once that was repaired. |
| `make frontend-fallow-static` | One finding in the web client, the report builder's `textLimit`. None of this change's, and WS-2's is gone. |
| `make test-slice AFFECTED=check` over the 26 changed paths | 202 rows pass in 158 s (run `ws4-f3-affected-check`): the 191 that the change reaches and 11 of a unit that every `check` runs. A first run over 22 of the paths passed 149 rows. |
| The 42 browser rows of Network Flow outside the visual suite, the new row among them | 42 pass (run `ws4-f3-nf-browser`), as they did before the last three repairs (run `ws4-nf-browser`). |
| The new browser row, `make test-stress` with `REPEAT=10 LOAD=none` | 10 of 10 (run `ws4-stress`), before the last three repairs below. Another session's run started on the host meanwhile; the row makes no timing claim. |
| `make browser-e2e SUITE=visual`, the baseline | 56 of 57 rows pass. Two captures of one row differ, `network-flow-analysis-saved-graph-result` and `network-flow-analysis-delete-dialog`, which shows the same viewer behind a dialog. |
| `make browser-e2e-visual-update`, then the ordinary suite twice | Two goldens replaced, each pixel for pixel the capture that was reviewed, with their two lines of the manifest. Both ordinary passes: 57 of 57 rows. |
| Browser rows of other owners that open the Graph view: two of Extensions, one of the workbook, the report builder's notices row | 4 pass (runs `ws4-f3-graph-module-…`) |
| `module.networkflow.measurement.saved_graph_dom_ceiling`, which now chooses `Lists` before it counts their elements | Pass (run `ws4-f3-measure-saved`) |
| The 16 rows outside `check` that the change reaches and that are no browser group, run by owner, and the release inventory operation | 16 pass and the operation passes (runs `ws4-f3-x-…` and `ws4-f3-op-release-inventory`). They are the 16 rows of section 8.6. |
| `make lint-markdown` in the worktree, for the folder's `README.md` | Pass. It changed no file. |

The last three repairs are those made after the first mutation run: the
shared lookup of the selected object, the two strengthened unit tests,
and WS-2's export. They change no path of the new browser row but the
lookup, and the 42 rows ran again on the final tree.

**Golden refresh record**, as the maintenance guide requires.

- Trigger: an adopted UI contract changed. Design §13.1 says "the saved
  result viewer has the same two tabs" (GD-2, Design 0.20.0).
- Owner row: `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`.
- Fixture: `visual.fixture.claimed_network_analysis_workspace_states`.
- Goldens: `network-flow-analysis-saved-graph-result-linux.png` and
  `network-flow-analysis-delete-dialog-linux.png`.
- Viewport, browser zoom, masks, scroll normalization and screenshot
  scope: unchanged.
- Runs: `ws4-visual-baseline`, `ws4-visual-update`, `ws4-visual-pass-1`
  and `ws4-visual-pass-2`, under the worktree's `.cartulary/test-results/`.
- Review: both captures show `Lists`, since the row chooses it before it
  opens Saved graphs. The tab row stands before the result's totals. The
  result card stands 29 px higher, because the panel's rows no longer
  share its spare height, and it now runs past the window's lower edge,
  because the two presentations share a box of 24rem. The operation
  notice under the card is out of the picture. Nothing else differs.
  The compact capture of Saved graphs did not change.

**Proof by mutation.** As in sections 8.4 to 8.6: one passage of product
code changed, one registered row run, the file restored by digest. The
first fifteen ran against the unit row
`web.networkflow.regression.graph_drawing_saved` and the last six against
the browser row `module.networkflow.browser_stateful.graph_drawing_saved`.
Every failure is on the line the mutation was written for.

| Mutation | The row failed on |
| --- | --- |
| A drawing claimed possible in every browser | "Drawing" selected where no drawing can be made |
| No drawing handed to the presentation panel | No drawing found, or no statement of why there is none, in eight of the nine tests |
| The lists never mark the selection | No pressed entry for the vertex selected in the drawing |
| The drawing never told the selected vertex | A drawing with no selected vertex |
| A pressed line of several edges keeps the selection | The list of the line's edges never shown |
| Focus return skips the drawing's region | Focus on a button, for the region |
| Focus returned whenever the drawer is gone | Passed at first: after a reload focus was already on `Reload`, which is also the chain's last stop. With every call for focus watched, the row fails on one call. |
| An empty bucket treated as one to draw | No empty statement in the empty bucket |
| An edge selected in another bucket marked in this one | A line marked selected in a bucket that lacks the selected edge |
| A vertex selected in another bucket marked in this one | A selected vertex in a bucket that lacks it |
| The bound judged on no counts | "Drawing" selected for a result over the bound |
| One memory of positions for both results | The saved result's positions gone when the viewer returned |
| No choice shared between the two hosts | A chosen tab not shown, in eight tests |
| The first bucket's objects drawn in every bucket | Passed at first: the fixture's first and third buckets held the same edges. With a third bucket that lacks two of them, the row fails on five edges drawn for three. |
| A bucket change keeps the pressed line | The list of a line's edges still shown where none is expected after a bucket change |
| One session for both hosts | A third layout, for two |
| The panel's rows share its spare height | "10.0.0.3 kept its position across the Explore switch" |
| The surface's first report of the selection's place withheld | The outside-view statement still shown after `Lists` and back |
| A line of several edges selects its first edge | The list of the line's edges never shown |
| Escape ignored in the drawer | The list still open |
| A press on a vertex selects nothing | No contributors request |

Two further unit mutations, the selected edge and the selected vertex
matched by identifier alone, passed and showed a check that added
nothing: the viewer looked the selection up among the objects shown,
which already binds it to its bucket. The viewer and the exploration
navigation now share one lookup in the result's index, and the viewer
adds only whether the objects shown hold the object. The two rows above
on another bucket's edge and vertex prove that part.

**Not run, and why.** The 26 paths reach 841 rows of `ci`. 191 are in
`check` and pass. Of the 650 others, 615 are browser rows: 45 ran and
pass, and 570 of other owners did not. Those reach this change only
through the shared build, which the rows that ran load. WS-V runs them.
Of the remaining 35, the 16 that the change itself reaches ran. The other
19 are rows that every `ci` runs, and this change gives them no reason to
fail. No whole `make check` ran: the change is the Network Flow client
and its tests, and the affected part of `check` covers it. The 57 rows of
the visual suite are in neither count and ran three times.

**Not proven.**

- A saved result at the drawing's bound of 5,000 vertices and 10,000
  edges. The rows draw four vertices, and the measurement row 501 with
  1,001 edges, which it only counts. WS-5 is the proof at the caps.
- A saved temporal result in a real browser. The unit row proves the
  bucket shown, the empty bucket and the selection across buckets on a
  recorded surface. The browser row saves a default graph.
- The viewer's drawing stopped by a lost graphics context, and a browser
  that cannot draw, in the viewer. Both are the shared component's, and
  the exploration rows prove them there.
- The rows at a device scale other than 1.
- No accelerated browser has shown the drawing, as before.

**Landing.** The maintainer's instruction was "Do step 4, then stop: Land
WS-4 on main: one commit, replayed onto main's tip, goldens retaken,
rechecked, fast-forwarded", given on 2026-12-28 after the question "Go on
with the plan and land WS-4 on main?". The six readings above, Q-13 and
Q-14 were put with that question and are not answered. The change landed
as built.

- The 26 paths became one commit on the branch, `93270a8ba`, at the
  worktree's base `9ef245566`. Its tree is the tree this section's checks
  ran on. The branch `ws4-validated` keeps it.
- While the build's last checks ran, the main line had moved two commits,
  to `d8ecb0f3f`. The second puts fields and choices on the control layer
  in 345 files, and the two change eight of the 26 paths. The commit was
  replayed there. Three paths conflicted: the generated render index, the
  delete dialog's golden and its line of the golden manifest. The main
  line's copy of each was taken, and `make generate` rebuilt the index.
- The other five joined without conflict, and both sides of each were
  read. The main line's part is one import and one text field of the save
  dialog in the viewer's file, the file input in the workspace's file,
  one selector in the measurement row's test, two lines of the folder's
  `README.md` and one test title in the `web.networkflow.json` catalog.
  The change's own lines in the viewer's file are the same lines before
  and after the replay. `make format` changed nothing.
- The main line's commit removes `NetworkFlowTextInput`,
  `NetworkFlowSelect` and `NetworkFlowChoice` and forbids a native input,
  select or textarea outside the control layer. The 26 paths use none.
- Eighteen of the 26 paths are byte for byte those of `93270a8ba`. The
  other eight are the eight that the main line changed.
- **Goldens on the main line's tip.** The visual suite's baseline on the
  replayed commit passed 56 of 57 rows, and one capture differed: the
  delete dialog's. The saved result's golden of the refresh record above
  passed there unchanged. The dialog's capture was reviewed. It differs
  from the main line's golden only inside the saved graphs panel behind
  the dialog, by the tabs, the card 29 px higher and the card running
  past the window. The dialog's own column is the main line's golden
  pixel for pixel. Against the capture reviewed at the old base it
  differs only in the dialog's column, from the lower edge of its field
  down to its buttons, which the main line's commit moved.
  `make browser-e2e-visual-update` replaced that one golden,
  byte for byte the capture reviewed, with its line of the manifest.
  Trigger, owner row and fixture are those of the refresh record above,
  and viewport, zoom, masks, scroll normalization and scope are
  unchanged. Runs: `ws4-land-visual-baseline`, `ws4-land-visual-update`,
  `ws4-land-visual-pass-1` and `ws4-land-visual-pass-2`.
- The commit that landed is `394d40aa2`. Every check below ran on it,
  with nothing uncommitted in the worktree, and the main line was still
  at `d8ecb0f3f` when the last one ended.

| Check on `394d40aa2` | Result |
| --- | --- |
| `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, `make source-check` with `CHECK=generated` and `schema`, `make lint-markdown` | Pass. Format and the Markdown lint changed no file. |
| `make frontend-fallow-static` | One finding in the web client, the report builder's `textLimit`, as before. `graphDrawingFaintAbove` is gone from it. |
| `make test-slice AFFECTED=check` over the 26 paths | 202 rows pass in 149 s (run `ws4-land-affected-check`): 28 cached units ran again and 6 were reused |
| The 42 browser rows of Network Flow outside the visual suite | 42 pass (run `ws4-land-nf-browser`), none reused |
| The new browser row, `make test-stress` with `REPEAT=10 LOAD=none` | 10 of 10 (run `ws4-land-stress`) |
| `make browser-e2e SUITE=visual`, twice, after the golden was replaced | 57 of 57 rows both times |
| The four rows of other owners that open the Graph view | 4 pass, run again |
| `module.networkflow.measurement.saved_graph_dom_ceiling` | Pass, run again |
| The 16 other rows the change reaches, and the release inventory operation | 16 pass and the operation passes, run again |

- Not run on the replay: the 21 mutations, whose passages are the
  change's own lines and are the same lines in the commit that landed; a
  whole `make check`; and the 570 browser rows of other owners, as
  before.
- The main line was fast-forwarded at 00:00 UTC on 2026-12-29, which is
  19:00 on 2026-12-28 on the host's clock. The landing held the main
  checkout's workspace lock alone and found no build or test process
  with its working directory there. No Make target ran there and nothing
  was stashed.
- No pending file of other sessions was on the commit's paths this time,
  so the fast-forward wrote nothing but the commit's own files.
- Proof: the main line's tree is the commit's tree; the 26 paths on disk
  equal the commit's; the main checkout's seven pending entries and the
  patch id of its pending diff are the same before and after.
- Five sessions were sent a notice of the move. Three on this host have
  it in their inboxes. Two on another machine were offline, and theirs
  are queued.
- The change adds no package.
- Open after the landing: the six readings above, Q-13, Q-14, and the
  items under "Found and not built" and "Not proven".

### 8.8 WS-5 results

Built and run on 2026-12-28 in the worktree `nf-graph-ws1`, at
`394d40aa2`. The maintainer's instruction was "Do step 5, then stop: WS-5:
prove the drawing at its caps (includes the 400,000-row measurement now on
hold)". Seven paths changed: two new test files, one test helper, two
catalog files and the two generated files that follow them. No product
source changed. That instruction ended at the record. The paths landed
the same day as commit `06ecfb6c6` ("Landing", at the end of this
section).

**What the proof found.** Both figures are of this host and say nothing of
an analyst's browser.

- The server answers a graph of 5,000 vertices and 10,000 edges over
  400,000 accepted rows of export width in 5.6 s at one processor, and in
  5.5 to 6.4 s over the three runs taken. The browser gives the read
  30 s.
- The Graph view shows the finished drawing of a result at the caps 5.9 s
  after the press on `Graph`, and 5.9 to 6.4 s over eight runs. The
  table has 10,000 rows, and the picture is made in software. One
  picture of that drawing then costs about 0.3 s, so a drag shows about
  three pictures a second.
- The two together, for a table of 400,000 rows, come to about 10 s from
  the press to the finished picture. That is a sum of the two rows'
  figures and was not run as one.
- G-10's criterion is met: the measurement row records the time to a
  settled drawing, the cost of a picture while the view moves and the
  memory held, at 5,000 vertices and 10,000 edges, and both new rows fail
  under a mutation of what they name.
- Four things were found, or measured for the first time, and are listed
  under "Found and not built": what the graph read's whole rows cost, an
  answer that travels uncompressed, a fitted view at the caps that is
  one disc of vertices, and a press there that falls in ten or more hit
  areas.

**The two rows.** Both are informative measurement rows, run only when
named, and neither asserts a duration (Q-7).

| Row | What it does | Evidence |
| --- | --- | --- |
| `module.imports.measurement.network_flow_graph_query_over_the_default_accept_136bf06553` | Imports a CSV of 400,000 rows, 116 columns and 424,802,046 bytes, the size of the scaling sweep's export-width source, through the public import routes. Asks the graph route four times and asserts each answer: 5,000 vertices, 10,000 edges, and example row references only when asked. Watches every statement the server sends PostgreSQL meanwhile, and has PostgreSQL explain the one that reads the rows. | `network-flow-graph-query-measurement.json` in the unit's artifacts |
| `module.networkflow.measurement.graph_drawing_caps` | Imports a CSV of 10,000 rows that composes the same graph, opens the Graph view, and follows the drawing from the press to rest. Then drags it 40 steps, zooms it six wheel steps, selects a mark by a press in the middle of the vertices, saves the graph and opens the saved result's drawing. Asserts the drawing's own statement of 5,000 vertices and 10,000 edges, one layout for each drawing, and marks on the canvas. | `network-flow-graph-drawing-caps.json`, `network-flow-saved-graph-drawing-caps.json` and three captures, attached to the test |

The graph is the same in both: 50 servers, 4,950 clients that each reach
two servers, and each server reaching the next two. That is 10,000
distinct edges over 5,000 vertices, with 2 to 202 edges at a vertex, and
no pair of endpoints has two edges, so the drawing has 10,000 lines. In
the server's row, row `i` is a flow of edge `i mod 10,000`, so each edge
has 40 rows, and the rows are in time order.

The server's row lives in the imports family, beside the 400,000-row
scaling sweep, because it uses that sweep's source and harness. The
harness gained one thing: a test may hand it an observer of the server's
statements (`sourceAdmissionHarnessObserving`). Its five other callers
are unchanged.

**The server, over 400,000 rows.** Run `ws5-final-go`, with no other
session's run on the host and no CPU pressure before or after. The harness
runs the server at one processor; PostgreSQL in its container is not held
to one. The import took 24.4 s.

| Request | Answered | Body read | Answer | Row statement open | Peak memory |
| --- | --- | --- | --- | --- | --- |
| Default graph, first | 5,594 ms | 5,632 ms | 28,456,414 bytes | 3,922 ms, first row at 591 ms | 559 MB |
| Default graph, again | 5,688 ms | 5,714 ms | the same | 3,909 ms, first row at 468 ms | 553 MB |
| With example row references | 6,830 ms | 6,909 ms | 55,735,313 bytes | 4,998 ms, first row at 500 ms | 1,577 MB |
| Default graph, after `ANALYZE` | 5,514 ms | 5,545 ms | the same | 3,678 ms, first row at 203 ms | 570 MB |

- "Row statement open" runs from the statement that reads the table's
  rows being sent until its rows are closed, so it holds PostgreSQL's
  sort, the sending of 400,000 rows and the server's work on each. Each
  request sent exactly one such statement, and 24 to 31 small ones went
  to PostgreSQL meanwhile.
- "Peak memory" is the resident peak of the test's process during the
  request. That process is the server and the test's client, which reads
  and decodes the answer. It stood at 102 to 193 MB before each request.
- An import does not gather the table's statistics, and PostgreSQL had
  none when the first three requests ran. The fourth ran after an
  `ANALYZE` the row asks for, as it would some time after an import.
- Two more runs of the final test. `ws5-quiet-1-go` began while a type
  check of this work still held the processors: 6,350, 6,115, 7,417 and
  5,847 ms to the body read. `ws5-closing-go`, after the checks below:
  5,785, 5,755, 7,078 and 5,833 ms.

PostgreSQL's own account of the row statement, taken by the row with
`EXPLAIN (ANALYZE, BUFFERS, SERIALIZE BINARY)` on the statement the
server sent, with the server's arguments, outside the timed requests:

| Statement | Runs | Encodes its output | Output | Temporary files | Sort on disk |
| --- | --- | --- | --- | --- | --- |
| As the server sent it | 2,070 ms | 1,361 ms | 1,070,313 kB | 860,472 kB | 429,824 kB |
| The same without `unmapped_values` | 698 ms | 164 ms | 316,797 kB | 590,912 kB | 295,152 kB |
| As the server sent it, after `ANALYZE` | 1,747 ms | 1,351 ms | 1,070,313 kB | 860,648 kB | 160,040 kB in the largest of the parallel sorts |
| Without `unmapped_values`, after `ANALYZE` | 518 ms | 174 ms | 316,797 kB | 591,112 kB | 110,232 kB |

PostgreSQL's kB is 1,024 bytes, so the output is 1.10 GB and 0.32 GB,
and the temporary files 0.88 GB. Without statistics the plan reads the
rows through `network_flow_rows_direction_idx` and sorts all of them in
one group, since only the table's rank arrives sorted. With statistics it
scans the table in parallel and sorts in parallel. Either way every row
is sorted on disk.

**The browser, at the caps.** Run `ws5-record-web`, on a quiet host.
Chromium at 1440 by 900 and one device pixel to a CSS pixel, drawing
through SwiftShader. The drawing's region was 1440 by 320 CSS px.

| Stage | Exploration result | Saved result |
| --- | --- | --- |
| Press to the request for the result | 17 ms | 2,907 ms, which holds the build of the saved result |
| Request to the answer's first byte | 1,306 ms | 1,158 ms |
| Answer received | 742 ms for 28,326,412 bytes | 703 ms for 28,330,314 bytes |
| Answer received to region shown | 2,665 ms, of which the layout worker ran 2,072 ms | 2,335 ms, of which 2,082 ms |
| First picture | 842 ms, of it 52 ms the page's own work | 969 ms, 49 ms |
| Second picture | 304 ms | 372 ms |
| Press to the finished picture | 5,884 ms | 8,451 ms |

| Move | Steps | Pictures' cost, all steps | For a step | One frame that draws | The page's own work in a frame |
| --- | --- | --- | --- | --- | --- |
| Drag across the region | 40 | 11,040 ms | 276 ms | 95th percentile 301 ms, greatest 339 ms | median 0.3 ms |
| Wheel, three in and three out | 6 | 4,834 ms | 806 ms | median 242 ms, 95th percentile 314 ms | median 1.7 ms, 95th percentile 37 ms |
| Press in the middle of the vertices | 1 | 1,238 ms in five pictures | 1,238 ms | median 285 ms, greatest 391 ms | median 37 ms, greatest 57 ms |

- The selection is named in the region's statement 15 ms after the
  press. Its last picture is done 1,285 ms after the press.
- A wheel step moves the zoom over several frames, and each is a picture.
  The 37 ms of a zoom frame is the choice of labels, which a drag does
  not make.
- A drag asks for more frames than it draws: 119 for 40 steps, most of
  them at 1 ms. The sum over the frames is the cost of the moves.
- Memory: the page's heap after a forced collection was 17.6 MB with the
  Rows view of the table open and 62.7 MB with the drawing at rest, so
  45.1 MB for the result and its drawing. With the saved result open as
  well it was 87.7 MB. The page had 9,366 elements in the Rows view and
  3,023 with the drawing. What the graphics context holds was not read.
- The page's thread was held for 64 ms just after the answer arrived and
  for 145 ms just before the region was shown, and the first picture's
  own work was 52 ms. The browser reported two longer stretches, of 847
  and 308 ms; 790 and 302 ms of them were this row's own wait for a
  picture, described below.
- Over the eight runs of the final row, which are this one, a closing
  run and six repeats, the press to the finished picture was 5.88 to
  6.38 s, the layout 2.07 to 2.42 s, a drag step 276 to 319 ms and a
  wheel step 806 to 931 ms. The selection was drawn 1.28 to 1.88 s after
  its press, and the heap held was 45.1 MB every time. The saved
  result's drawing was finished 8.45 to 9.80 s after `Save graph`.

**How a picture is timed.** The browser hands graphics work to another
process and returns at once, so the time between two frames says little
of a slow renderer. After the drawing's frame callbacks the row reads one
pixel of each of the drawing's canvases back, which returns only when the
work asked for is done, and a frame's cost runs from the start of its
callbacks to that return. The product makes no such read. So the figures
are what a picture costs, and in the product the page still answers keys
and the pointer while a picture is being made. A first version of the
instrument measured the time between frames and reported a drag frame of
17 ms; it was wrong, and no figure of it is kept here.

**What the picture shows.** The first pictures of a drawing at the caps.

- At the fitted view the 5,000 vertices form one disc about 250 px
  across in the middle of the region, with eight labels at its rim. No
  line can be told from another. The vertices' own areas come to more
  than twice the disc's: 4,950 of about 5 px and 50 of 22 px in a disc of
  about 51,000 square px.
- After three wheel steps in, the servers, their labels, the clients
  around them and the faint lines are distinct.
- The disc is as wide as the region is tall. In a region three times as
  tall the same drawing would have nine times the area. The room of Q-10
  and Q-13 decides what a fitted drawing at the caps can show.

**Found and not built.**

- **The graph read takes whole rows (G-13).** Section 1 said so when the
  plan was written; this is what it costs. The statement that reads a
  graph's rows names every column of the row table, `unmapped_values`
  among them. A search of the module found no graph code that reads that
  column. It is 70% of what PostgreSQL sends: 1.10 GB for one graph
  query, against 0.32 GB without it. PostgreSQL's part of the read falls
  from 3.4 s to 0.9 s without it. What the whole request would save was
  not measured, since the server's scan of each row is not in that
  figure.
- **The read sorts every row on disk.** 0.88 GB of temporary files for
  one query, with statistics or without. The composition places an
  edge's example rows by its own comparison, and an edge's sums and its
  first and last times do not depend on the order of arrival. Which
  failure a result over several limits reports may. That was not read
  further.
- **The answer travels uncompressed (Q-17).** 28.5 MB for a graph at the
  caps, which is 1.9 kB an object. Compressed with gzip it is 4.6 MB. On
  one host the transfer is 0.7 s.
- **Example row references cost nearly three times the memory.** The
  answer is 55.7 MB and the process peaked at 1.58 GB, against 0.56 GB.
  The Graph view no longer asks for them (WS-6). The route still serves
  them to a caller that asks.
- **A press at the fitted view falls in ten or more hit areas (Q-15).**
  A hit area reaches 4 CSS px beyond its mark, so each of the 5,000 is
  at least 11 px across and here about 13 px. Together they come to
  about thirteen times the disc's area. Design speaks of "the mark under
  the pointer" as if there were one.
- **A selection draws five pictures.** In software that is 1.2 s. Whether
  each of the five is needed was not read.
- **The layout is a third of the opening**, 2.1 s of 5.9 s, and it is on
  a worker, so the page answers meanwhile.
- **The picking image at full resolution costs nothing measurable here.**
  WS-2 left the question. With `pickingDownSizingRatio` at 1 in place of
  the library's 2, one run gave a drag step of 305 ms and a wheel step of
  852 ms, inside the spread above. One run, in software, in a region
  320 px tall.

**Readings that are this plan's own.**

- **Two rows and not one from end to end.** The browser's row draws the
  same result object over 10,000 rows that 400,000 rows compose, and the
  server's row measures the part that grows with the rows. A browser row
  over 400,000 rows would spend its time uploading 425 MB.
- **The server's row asserts the result and no time.** It fails when the
  graph at the limits is refused or is not the graph expected, and when
  the rows are read by more than one statement.
- **A frame belongs after a mark when its callbacks ran after it.** The
  browser stamps a frame that follows a long task with a time before the
  task's end, and the first picture of a drawing is such a frame.

**Checks.** All in the worktree, on the final tree.

| Check | Result |
| --- | --- |
| `make generate`, `make format` | Pass |
| `make lint` with `CHECK=frontend`, `frontend-boundary`, `types`, `go` and `backend-boundary` | Pass |
| `make source-check` with `CHECK=generated`, `schema` and `catalog` | Pass |
| `make test-slice AFFECTED=check` over the seven paths | 71 rows pass in 158 s (run `ws5-affected-check`): 33 of the imports module, whose test package holds the changed helper, and 38 of other owners |
| The server's row, by `ROWS=` | Pass in each of the three runs of the final test: `ws5-quiet-1-go`, `ws5-final-go`, `ws5-closing-go` |
| The browser's row, by `ROWS=` | Pass in `ws5-record-web` and `ws5-closing-web`, on the final test. Earlier forms of the instrument passed in five runs before them, and two runs failed on the row's own assumptions. One read the answer's body back, which the browser's inspector does not keep at 28 MB. One looked for a vertex 16 px across standing free, which that run's layout did not give; the row now asks only for shapes in the vertices' color. |
| The browser's row, `make test-stress` with `REPEAT=6 LOAD=none` | 6 of 6 (run `ws5-stress`) |

Both rows are outside `check` and `ci`: a measurement row runs when it is
named.

**Proof by mutation.** As in sections 8.4 to 8.7: one passage of product
code changed, the row run, the passage restored and its digest compared,
and a run counted only when the change was planted.

| Mutation | The row failed on |
| --- | --- |
| The server refuses a result of exactly 5,000 vertices | The server's row: its first request answered 413, `network_flow_graph_limit_exceeded`. The browser's row: 413 where the Graph view's request expects 200. |
| No drawing for a result of more than 4,000 vertices | The browser's row: no drawing region within 180 s |
| The canvas given no marks | The browser's row: no shape in the vertices' color in a capture of the region |

Not mutated: the server row's assertion that one statement reads the
rows, and the browser row's count of one layout for each drawing.

**Not run, and why.** A whole `make check` and `ci`: the change is two
informative rows and a test helper, and the affected part of `check`
covers the helper's package. The dead-code pass: no export of the web
client changed.

**Not proven.**

- **An accelerated browser.** Every figure of a picture here is
  SwiftShader's. This host's browsers cannot be given the graphics device
  (the host reset on 2026-12-27 during one attempt), so the figure needs
  the maintainer's browser on a served page.
- **400,000 rows through the browser, press to picture, as one run.**
- **A temporal graph at the caps**, a filtered one, and one over several
  tables.
- **Real traffic.** The fixture's graph is regular. A capture has a few
  vertices with most of the edges, and its layout and its picture differ.
- **Several analysts at once.** Each graph query at the limit writes
  0.88 GB of temporary files; two at once were not run.
- **A larger region or two device pixels to a CSS pixel.** A software
  picture's cost grows with the pixels drawn.
- **The test database's room.** Its data directory is a 1 GiB memory
  file system, and the row's table and one query's sort space fit in it
  in every run taken. How near the limit they stand was not read.

**Landing.** The maintainer's instruction was "Do step 6, then stop: Land
WS-5 on main: one commit of the two measurement rows, replayed onto main's
tip and rechecked".

- The seven paths became one commit on the branch, `6b6c8d2bc`, at the
  worktree's base `394d40aa2`. Its tree is the tree this section's checks
  ran on. The branch `ws5-validated` keeps it.
- The main line had moved one commit, to `d90c4b65c`, which changes one
  tracker of another plan. The commit was replayed there without
  conflict, as `05a9fccfd`, and every check of the table below passed on
  it (runs `ws5-land-affected-check`, `ws5-land-go` and `ws5-land-web`).
- While those ran the main line moved again, two commits to `c8e96db84`:
  the listener's offer of HTTP/2, in eight paths, the generated render
  index among them. The commit was replayed a second time. The index
  conflicted and took the main line's copy, and `make generate` rebuilt
  it. Each of the other six paths is the same change by patch id as at
  the first base.
- The commit that landed is `06ecfb6c6`. Every check below ran on it,
  with nothing uncommitted in the worktree, and the main line was still
  at `c8e96db84` when the last one ended.

| Check on `06ecfb6c6` | Result |
| --- | --- |
| `make generate`, `make format` | Pass. Neither changed a file. |
| `make lint` with `CHECK=frontend`, `frontend-boundary`, `types`, `go` and `backend-boundary`, `make source-check` with `CHECK=generated`, `schema` and `catalog` | Pass |
| `make test-slice AFFECTED=check` over the seven paths | 71 rows pass in 158 s (run `ws5-land2-affected-check`): 23 cached units ran again and 12 were reused |
| The server's row | Pass (run `ws5-land2-go`): 6,110, 5,757, 6,893 and 5,639 ms to the body read, in the order of the table above |
| The browser's row | Pass (run `ws5-land2-web`): the finished picture 5,909 ms after the press, a drag step 317 ms and a wheel step 842 ms |

- The three test selections were started once before on that tip and
  ran nothing: they were given the run names of the first replay, and
  the harness refuses a run root that is not empty. They ran under new
  names.
- The main line's commit has the server's listener offer HTTP/2. Both
  rows pass on it, and their figures are inside the spreads above.
- Not run on the replays: the three mutations, whose passages are
  product code that neither replay changes; the six repeats of the
  browser's row; and a whole `make check`.
- The main line was fast-forwarded at 01:54 UTC on 2026-12-29, which is
  20:54 on 2026-12-28 on the host's clock, on the first try. The landing
  held the main checkout's workspace lock alone and found no build or
  test process with its working directory there. No Make target ran
  there and nothing was stashed.
- One path of the commit was pending in the main checkout: the generated
  render index, with another session's hash of its pending
  `tools/test_families/module.workbook.json`. The landing wrote the
  commit's copy with that hash carried over and the digest recomputed,
  so the index's pending difference there is still that hash and the
  digest.
- Proof: the main line's tree is the commit's tree; the six other paths
  on disk equal the commit's; the main checkout's status listing, 17
  entries, is the same before and after; the patch id of its pending
  diff outside the index is the same before and after.
- Six sessions were sent a notice of the move. Four on this host have it
  in their inboxes. Two on another machine were offline, and theirs are
  queued.
- The change adds no package.
- Open after the landing: G-13, Q-15 to Q-17, and the items under "Found
  and not built" and "Not proven".

### 8.9 WS-7 results

Started 2026-12-28 on the maintainer's instruction "Do step 7, then stop:
WS-7: room for the Graph view, once Q-10 and Q-13 are answered and a
Design unit is adopted". **Status: DONE. Built on 2026-12-29 and landed
the same day as `90e312b81`** (the passage "Landing" at this section's
end). The baseline and the decisions were written as the work went, and
the rest when it was done.

**Baseline, before any change.** A temporary probe in the saved-drawing
browser test measured both views at eight window sizes on the main line's
`3b75c0d26` (runs `ws7-probe-1` and `ws7-probe-2`; the probe was removed
and the test file equals the commit's). It read each part's box, and for
the sizes where the query controls are open it also applied the product's
own collapse rules to the page and read the boxes again. Heights are in
CSS px. "In view" is the part of the drawing's region above the status
strip without scrolling.

| Window | Exploration today: region in view, of its height | Exploration with the controls collapsed and the panel fitted to the work area | Viewer today: region in view, of 343 | Viewer today: drawer in view, of 190 |
| --- | --- | --- | --- | --- |
| 1920 by 1080 | 540 of 540, controls open | 660 | 343 | 115 |
| 1440 by 900 | 320 of 320, controls open | 480 | 303 | 0 |
| 1366 by 768 | 188 of 294, controls open | 348 | 171 | 0 |
| 1280 by 720 | 120 of 294, controls open | 300 | 123 | 0 |
| 1024 by 720 | 92 of 294, controls open | 300 | 123 | 0 |
| 1024 by 640 | 220 of 294, controls collapsed | 220 | 43 | 0 |
| 768 by 720 | 227 of 294, controls collapsed | 227 | 0 | 0 |
| 768 by 640 | 147 of 294, controls collapsed | 147 | 0 | 0 |

- **The panel's floor of 24rem is what scrolls the work area**, at six of
  the eight sizes, and at three of them the controls are already
  collapsed. The work area is 350, 357 and 277 px tall at the last three
  sizes, and the panel in it is 384.
- **G-12's pass condition could not be met as written.** It asked for the
  panel at no less than a least "at or above the panel's floor of 24rem"
  at every supported size. With the controls collapsed the panel has 310,
  317 and 237 px at the last three sizes.
- **Between the work area and the drawing's region lie 130 px**: the bar
  of the two graph surfaces (40), the bar of the presentation tabs and
  the result's statement (49) and the row of the `Fit` command (41). At
  768 wide with the drawer open the second bar wraps and takes 77.
- **Above the work area at 1280 by 720 lie 258 px collapsed and 438
  open**: the shell's bar (40), the workspace's header (60), the table
  tabs (40), the view tabs (41), the diagnostics line (27) and the query
  band (49 collapsed, 229 open). At 768 wide the header takes 104 and the
  diagnostics line 57.
- **The exploration drawer is 420 px wide** from 1024 wide up, and 346 at
  768 wide, where it leaves the region 422.
- **The viewer's result card is 563 px tall at every size** and its
  surface is 783 px, or 985 with the drawer. The region begins 207 px
  below the card's top: the card's header (45), the saved graph's state
  (36), the presentation bar (32), the `Fit` row and the gaps between
  them. Below 768 wide the list of saved graphs lies above the card and
  takes 125 px more.

**Decisions.** Q-10: the Graph view's query controls are collapsed at
every size. Q-13: form B, the viewer takes the exploration panel's
arrangement. Both answered 2026-12-28 (section 6). GD-5 states both and
was adopted the same day as Design 0.25.0, with `D-AC-117` (section 7.5).

**The maintainer's second instruction.** While the build was under way
the maintainer wrote: "Maybe do something about the enormous amount of
wasted space at the top of the graph display. Why are there so many
separate ribbons for each control?" The first cut of the build, with the
controls closed and the panel fitted, still stacked eight rows of the
workspace over a drawing at 1280 by 720, under the shell's bar: the
workspace's header, the table tabs, the view tabs, the import facts, the
query band, the bar of the two graph surfaces, the bar of the
presentation tabs and the row of `Fit`. Each came from a separate piece
of work and none was ever merged. Design asks for "restrained
workbook-native bands" and requires no row per control. The build below
answers both instructions, and the rest of this section describes the
tree as it stands.

**What an analyst gets.**

- **Four rows of the workspace above a drawing, for eight before.** At
  1280 by 720 the drawing's region is 468 px tall and all of it is in
  view. On the main line 120 px of it is.
  1. The workspace's name, its table tabs and the commands on the active
     table, in the View bar's height. The line "1 active table ·
     drawing-source" under the name is gone: the status strip gives the
     count and the tab the name.
  2. The three views, then the active table's import facts.
  3. The query band. In the Graph view it is one row: the tabs
     `Unsaved exploration` and `Saved graphs`, then "Query applied.",
     the applied scope and aggregation, the applied filters and the
     command `Query controls`.
  4. `Drawing` and `Lists`, the result's statement and `Fit`.
- **The Graph view's query controls are closed at every size** (GD-5).
  `Query controls` opens them over the work area, and they take none of
  its block size. An applied query or Escape closes them and returns
  focus to the command. A refused query leaves them open on its fields.
  Each view is entered with its controls closed.
- **The Graph view fills the work area, which does not scroll.** The
  panel's floor of 24rem is gone. The region takes the block size the
  rows above it leave, and the contributor drawer has the work area's
  whole block size beside it.
- **The saved result viewer is three parts side by side**: the list of
  saved graphs, the result and the contributor drawer. The result's two
  presentations fill one region, as in the Graph view. What the saved
  graphs' operations report stands under the list. At 1280 by 720 the
  viewer's region is 420 px tall, where 123 px of it were in view and
  the drawer opened below the window.
- **The rows view and the rejected view have the same first two rows**,
  so their grids gain the block size of the two rows that went. See the
  first reading below.

**Figures.** A probe in the saved-drawing browser test read every part's
box at eight window sizes on the final tree (run `ws7-probe-final-3`), as
the baseline's did. It was removed, and the test file's digest is what it
was before the probe. Heights are in CSS px. Nothing scrolls in any
state: every part between the region and the work area holds what it
shows. The table has one short name and the result no time buckets.

| Window | Exploration: region | With the drawer | Viewer: region | With the drawer | Main line: exploration region in view | Main line: viewer region in view |
| --- | --- | --- | --- | --- | --- | --- |
| 1920 by 1080 | 828 | 828 | 780 | 780 | 540 | 343 |
| 1440 by 900 | 648 | 648 | 600 | 600 | 320 | 303 |
| 1366 by 768 | 516 | 516 | 468 | 468 | 188 | 171 |
| 1280 by 720 | 468 | 468 | 420 | 420 | 120 | 123 |
| 1024 by 720 | 446 | 446 | 398 | 369 | 92 | 123 |
| 1024 by 640 | 366 | 366 | 318 | 289 | 220 | 43 |
| 768 by 720 | 348 | 308 | 312 | 215 | 227 | 0 |
| 768 by 640 | 268 | 228 | 232 | 135 | 147 | 0 |

- **Above the drawing's bar and below the shell's bar lie 131 px at 1280
  wide**: the header (41), the views with the import facts (41) and the
  query band (49). At 1024 wide the facts take a second line, 153 px in
  all. At 768 wide all three wrap: 77, 85 and 89, 251 in all.
- **The region begins 220 px below the window's top at 1280 by 720**:
  the shell's bar (40), those 131 and the presentations' bar (49). On
  the main line it began at 568 with the controls open.
- **The open drawer has the work area's whole block size**: 517 px at
  1280 by 720 in both surfaces. On the main line none of the viewer's
  drawer was in view below 1920 by 1080.
- **With the drawer open the region's inline size** is 860 px in the
  Graph view and 594 in the viewer at 1280 wide, 604 and 404 at 1024,
  and 422 and 254 at 768. The viewer's list is 240 px wide from 1366
  up, 226 at 1280, 180 at 1024 and 176 at 768.
- **Where the region loses block size to the drawer**, at 768 wide in the
  Graph view and from 1024 down in the viewer, the bar above it has
  wrapped in the narrower column.

**Where it is.** All under `apps/web/src/networkFlow/` but the tests'
support.

- `NetworkAnalysisWorkspace.tsx`: the header that holds the name, the
  table tabs and the commands; the import facts in the views' row; the
  graph's two surfaces as the query band's lead; the Graph view's box
  without a scroll.
- `NetworkFlowQueryControls.tsx`: the band's closed form for the Graph
  view, its lead, the applied graph statement in the first row, the
  note that stands in the row over saved graphs, and a disclosure that
  each view enters closed.
- `NetworkFlowControls.tsx`: one set of rules for a closed band, used by
  the size rule of D-AC-090 and, without a condition, by the Graph view;
  the first row's layout; the workspace's placed rows, now two fewer.
- `NetworkFlowExplorationPanel.tsx` and `NetworkFlowSavedGraphPanel.tsx`:
  no floor, one region, `Fit` in the presentations' bar, and the
  viewer's three parts.
- `graphDrawing/GraphDrawingSurface.tsx` and
  `graphDrawing/GraphPresentations.tsx`: the surface is its region alone
  and hands its host the command that fits the view; `GraphDrawingFit`
  is that command for a host's bar.
- Tests: `expectNetworkAnalysisGraphRoom` in
  `apps/web/e2e/support/workbook/presentationGeometry.ts`,
  `openGraphQueryControls` in the Network Flow workspace support, one
  new browser row, `module.networkflow.browser_stateful.graph_view_room`,
  and one new unit title in the query authoring row of
  `web.networkflow`. Five unit files and three browser files changed
  with the layout.
- 33 paths in all: 20 of source, tests and catalog, two generated by
  `make generate`, ten goldens and the golden manifest.

**Readings and choices that are this plan's own.** GD-5 and the second
instruction leave each of these open, and the maintainer may overturn
any of them.

- **The merged rows serve all three views.** The instruction named the
  graph display. The name, the table tabs, the commands, the views and
  the import facts are rows the three views share, and Design says
  "Graph/table transitions MUST avoid layout jumps", so they were merged
  once for all three. The rows view's grid and the rejected view's gain
  the same block size, and their goldens changed with the Graph view's.
- **The line under the workspace's name was removed.** It said "1 active
  table · drawing-source". The status strip says "1 active table" and
  the selected tab is the name.
- **The commands give way to the table tabs.** The name and the tabs are
  one part of the header and the commands another. Where one line
  cannot hold both with every tab's name whole, the commands take a
  second line. With one table of an ordinary name that is below 1024 px
  wide. Tabs cut their names short only where a whole line cannot hold
  them.
- **The applied statement reads "Applied scope: drawing-source · default
  flow edges".** Inside the open controls it read "Applied graph scope:
  drawing-source. Aggregation: default flow edges.", and its title still
  does. Where the row lacks room the scope is cut short and the
  aggregation stays whole, since GD-5 has the row name both.
- **`Fit` stands last in the presentations' bar.** Design says "A `Fit`
  button precedes the region in focus order", which still holds. It is
  offered only while a drawing is shown.
- **What the saved graphs' operations report stands under the list**:
  the notice, other jobs, the acknowledgement with `Reload operation
  graph` and `Resume updates`, and a write in progress. Over the result
  they took up to 140 px from the region. GD-5 "does not say where the
  viewer puts `Save current graph`, a saved graph's states or its
  notices".
- **A command in the list wraps its label.** The list is 176 to 240 px
  wide, and `Reload operation graph` is wider than the narrow end of
  that. Everywhere else in Network Analysis a command keeps one line.
  The narrow end is 176 px so that `Save current graph` keeps one line.
- **A saved result's state is one line beside its name.** It read
  "Graph built." beside the name and took a second line when it grew.
  Now it keeps one line, and where the result's column is narrow it is
  cut short with the whole in its title. The note "Showing the last
  successful result while refresh continues." follows it in that line.
  It was a row of its own with a caution mark, which it has lost. The
  result's commands take a second line by the column's inline size
  alone, below about 554 px. See the first defect below for why.
- **The viewer's drawer takes 40% of the viewer, to 420 px.** The Graph
  view's takes 45%. The viewer has the list beside it as well.
- **Entering a view closes its controls.** This also holds for the rows
  view at the sizes where D-AC-090 closes them. Before, controls opened
  in one view stayed open in the other.
- **Over saved graphs the band is a note**, "Saved graphs use their saved
  queries. Your unsaved exploration draft is kept.", beside the two
  tabs. It was a row of its own.

**Defects found and repaired during the build.**

- **A build that ended moved every mark of a shown drawing.** While a
  saved graph builds over a result that is shown, the note "Showing the
  last successful result while refresh continues." took a row above the
  region. When the build ended the row left, the region grew by 72 px
  and each mark moved 35 px under the pointer. On the main line the
  presentations' box has a fixed least height, so the row's leaving
  moves the box and not the marks in it. This build's fitted region made
  the hazard. The measuring probe found it: in its run a press on a
  vertex missed, and the trace shows the three positions. The plain
  browser row had passed five times by the order of its waits. The
  state is now one line of the header, and nothing that a build changes
  takes block size above the region. A first form of the repair put the
  note in an element inside that line. Cut off, the element's box still
  ran past the panel's edge, and the Cisco Flow Search browser row
  failed on it once at 768 by 640, when a build was still under way at
  the moment it measured (run `ws7-h-nf-a`). The line is now one text.
  The lifecycle browser row holds a refresh open at 768 by 640, reads
  the region's box before, during and after it, and reads the panel's
  edges during it. The unit row reads where the note stands.
- **A pressed surface tab lost focus.** With the two tabs in the query
  band, choosing `Saved graphs` exchanged one band for another, and the
  tab that had just been pressed was built again without focus. One
  band now serves both surfaces and keeps its tabs. A unit row that
  returns from `Saved graphs` and reads the focused tab found it.
- **`Reload operation graph` ran 3 px past the list's edge** at 1024 px
  wide, and further at 768. The accessibility row's reflow check at 768
  by 540 found it. The room check now reads every part of the list at
  every size, and failed on the unrepaired list before the repair.
- **`Save current graph` took two lines at 768 px wide**, in a list
  column of 160 px. Found in the review of the first new captures. The
  column's narrow end is now 176 px.
- **The applied aggregation was cut off at 1024 and 768 px wide**, where
  the row showed "Applied graph scope: drawing-source. Aggregati…". GD-5
  says the row names "its graph scope and aggregation". Found by looking
  at the capture. The room check now reads the aggregation's box with a
  table name too long for the narrow sizes.
- **A first form of the header cut table names short while the commands
  kept the line.** The tab strip had a fixed share of the row. Found by
  asking what several tables would do; the room check reads it with the
  long name.
- **The room check read a drawing one frame early.** After a resize the
  drawing takes its region's new size a frame after the page does, and
  under load the first form of the check read 16 px of excess that was
  gone a moment later. The check now reads until the view has settled,
  and still fails on an excess that stays.

**Found and not built.**

- **At 768 px wide the rows wrap.** The commands take a second line, the
  import facts a line under the views, and the applied row a line under
  the two tabs: 251 px above the drawing's bar, for 131 at 1280. With
  the drawer open the viewer's presentation bar wraps to three lines
  there. The regions' heights are in the table.
- **A temporal result adds its bucket row** between the query band and
  the presentations' bar. It was not merged and not measured at the
  eight sizes. Neither was a result with a notice.
- **A long applied scope is cut short** where the row lacks room, with
  the whole in its title. Several selected tables will not fit at any
  size.
- **Several tables, or long names, put the commands on a second line.**
  The header is then 77 px for 41, as measured at 768 wide. On the main
  line the header and the table tabs took 100.
- **The list shows both the notice and the acknowledgement after one
  operation**, as the result card did before. With a short work area it
  scrolls inside itself.
- **A paused observation and a failed load still add a row above the
  region**, each with its recovery command: `Resume updates`, `Retry
  result` or `Reload saved graph`. Each comes on its own while a result
  may be shown, and the drawing is then fitted to a smaller region.
  Design says "Editing controls, errors and required recovery content
  MUST NOT be truncated", so they were not put in the one line of state.
  They are rare and stay until the analyst acts. Where they should
  stand is Q-18 of section 6.
- **No least size.** GD-5 states none. At 768 by 640 with the drawer
  open the viewer's region is 135 px tall.

**Checks.** All in the worktree, on the final tree unless a line says
otherwise. The tree is `3b75c0d26` with 33 changed paths. Nothing is
committed.

| Check | Result |
| --- | --- |
| `make generate`, after the catalog's last change | Pass. It rendered the batch manifest and the render index. `make source-check CHECK=generated` passes on the final tree, with the goldens in it. |
| `make format`, `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, `make source-check` with `CHECK=generated` and `schema`, `make lint-markdown` | Pass. Format and the Markdown lint changed no file. |
| `make frontend-fallow-static` | One finding in the web client, the report builder's `textLimit`. The main line has dropped that export since, in `cfe4d69c0`, which this tree lacks. None is this change's. |
| `make test-slice AFFECTED=check` over the 33 changed paths | 202 rows pass (run `ws7-k-check`): the 191 that the change reaches and 11 of a unit that every `check` runs. They passed before the goldens too (run `ws7-i-check`). |
| The 42 browser rows of Network Flow outside the visual suite, the new row among them | 42 pass (runs `ws7-i-nf-a` and `ws7-i-nf-b`) |
| Browser rows of other owners that open Network Analysis: two of Extensions, one of Imports, three of Recovery, two of the workbook | 8 pass (runs `ws7-i-extensions`, `-imports`, `-recovery`, `-workbook`) |
| The new row, the lifecycle row and the saved-drawing row, `make test-stress` with `REPEAT=10 LOAD=none` | 30 of 30 (runs `ws7-j-stress-r01` to `-r10`). The rows make no timing claim. |
| The 35 rows outside `check` that the change reaches and that are no browser row, run by owner | 35 pass (runs `ws7-j-x-…`, ten owners) |
| The five measurement rows of Network Flow, two of them the caps rows of WS-5 | 5 pass on a quiet host (run `ws7-k-measure`) |
| `make browser-e2e SUITE=visual`, the baseline | 55 of 57 rows pass (run `ws7-visual-baseline-4`). Two rows fail on ten captures, every Network Analysis golden, by pixels only. The fixture's own error in one of them follows from its test not passing. |
| `make browser-e2e-visual-update`, then the ordinary suite twice | Ten goldens replaced, with their ten lines of the manifest (run `ws7-visual-update`). Both ordinary passes: 57 of 57 rows (runs `ws7-visual-pass-1` and `-2`). |
| `make lint-markdown` in the worktree, for the folder's `README.md` | Pass. It changed no file. |

The same rows passed in two earlier rounds on trees that lacked the last
repairs (runs `ws7-f-…` and `ws7-g-…`). In a third, one row failed (run
`ws7-h-nf-a`) on the first form of the repair of the first defect
above.

**Golden refresh record**, as the maintenance guide requires.

- Trigger, for the captures of the Graph view and of the saved result
  viewer: "an adopted UI contract intentionally changed". GD-5, Design
  0.25.0, closes the Graph view's query controls and arranges the viewer
  as three parts.
- Trigger, for the captures of the rows view, the rejected view and the
  import dialog: "the old golden is otherwise stale relative to
  already-validated behavior". The first two rows of the workspace were
  merged on the maintainer's instruction of 2026-12-28, the unit rows of
  `web.networkflow` assert the header's parts, and the rows above passed
  before the update. That this trigger covers it is this plan's reading.
- Semantic owner rows:
  `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`
  (nine captures) and
  `module.networkflow.visual.capture_the_seeded_network_analysis_arrival_from_89d51000e6`
  (one).
- Stable fixtures:
  `visual.fixture.claimed_network_analysis_workspace_states` (six
  goldens), `visual.fixture.claimed_network_analysis_narrow_workspace`
  (one) and `visual.fixture.claimed_network_analysis_compact_workspace`
  (one). Their recorded focus, editor and inspector states still
  describe the captures. The fixture registry lists neither
  `-filtered-empty-grid` nor `-seeded-arrival`. The normalization file
  binds them as captures `visual.capture.fe480d656c364c906d09` and
  `visual.capture.d0eb7b27a350fba35580`. That was so before this change.
- Changed goldens, all under `apps/web/e2e/visual-goldens/` and each
  ending `-linux.png`: `network-flow-analysis-accepted-inspector`,
  `-compact-saved-graphs`, `-delete-dialog`, `-filtered-empty-grid`,
  `-graph-contributors`, `-mapping-dialog`, `-narrow-query-controls`,
  `-rejected-diagnostics`, `-saved-graph-result` and `-seeded-arrival`,
  with their ten lines of `tools/frontend_visual_golden_manifest.json`.
- Viewport, zoom, masks and scroll normalization: unchanged. Screenshot
  scope: unchanged in the test. `-filtered-empty-grid` captures the
  grid's element, which is now 465 px tall for 401.
- Validation: runs `ws7-visual-baseline-4`, `ws7-visual-update`,
  `ws7-visual-pass-1` and `ws7-visual-pass-2` under the worktree's
  `.cartulary/test-results/`.
- Review: every changed image was looked at whole, in the baseline's
  captures. What changed in each is the merged rows at its top, and in
  the four captures of the Graph view the closed controls or the
  viewer's three parts. Eight written goldens are pixel for pixel the
  captures that were looked at. Two differ from them, in 18 pixels by 11
  of 255 at most and in 7 pixels by 36 at most, at the corners of
  buttons and at one letter's edge. Captures of one state taken in
  different runs differ as little, and the comparison passes them.

**Proof by mutation.** As in sections 8.4 to 8.8: one passage of product
source changed at a time, the registered row or rows run, and the file
restored and proven by its digest. Unit rows were run with Vitest
directly over the folder, browser rows through `make test-slice`.

| Mutation | Unit rows: tests failing | Browser row failed on |
| --- | --- | --- |
| The Graph view's band not closed | 4 | The room row: no `Query controls` command |
| A view entered with the other view's open controls | 1 | Not run |
| The closed row without the applied graph statement | 2 | Not run |
| The two surface tabs outside the band's first row | 9 | Not run |
| The band built again when the surface changes | 1: focus on the page's body | Not run |
| `Fit` that does nothing | 2 | Not run |
| `Fit` offered under `Lists` | 2 | Not run |
| `Fit` never handed to the host | Not run | The keyboard row: the view not returned after `Fit` |
| The commands in a header of their own | 1 | Not run |
| The import facts in a row of their own | 1 | Not run |
| The closed band's rules only under the size condition | 4 | Not run |
| The aggregation given the scope's cut | 1 | Passed: the row's own rule still kept it whole |
| The aggregation shrinking with the scope | Not run | The room row at 1024 by 720: the aggregation hidden |
| The name and tabs taking what the commands leave | Not run | The room row at 1024 by 720: a table's name cut short by 142 px |
| The list's commands on one line | 1 | Not run. The unrepaired list failed the room row at 1024 by 720 (runs `ws7-room-red-3` and `-4`) |
| The exploration panel's floor of 24rem back | Not run | The room row at 768 by 640: the region 66 px below the work area |
| The viewer's floor of 24rem back | Not run | The room row at 1024 by 720: the region 14 px below the work area |
| The viewer's drawer below its result | Not run | The room row at 1440 by 900: the drawer not beside the region |
| Open controls taking a row of the work area | Not run | The room row: boxes 120 px lower when opened |
| The build note in a row of its own | 1 | The lifecycle row at 768 by 640: the region 51 px tall for 124 |
| The build note in an element inside the line | 1 | The lifecycle row at 768 by 640: one element past the panel's edge |
| The header's second line decided by the state's text | 0, as expected without layout | The lifecycle row at 768 by 640: the region 95 px tall for 124 |

Two mutations passed the room row and were replaced there. One made the
tab strip a fixed share of the header, which changed no box in the row's
fixture: table names are cut before the strip scrolls. The room check
now reads each tab's name, the test's table has a long one, and the
mutation that has the name and tabs take what the commands leave fails.
The other is the aggregation's row above. Every mutation of the unit
rows was run again on the final tree with the same counts, and so were
the two of the viewer against the room row. The other browser runs are
of trees before the last three repairs, which change none of the
passages they mutate.

**Not run, and why.** The 33 paths reach 842 rows of `ci`. 191 are in
`check` and pass. Of the 651 others, 616 are browser rows: Network
Flow's 42 and eight of other owners ran and pass, and 566 of other
owners did not. Those reach this change through the shared build, which
the rows that ran load, and through two shared support files of the
browser tests, where the change touches only Network Analysis's own
checks. WS-V runs them. The other 35 ran and pass. No whole `make check`
ran. The 57 rows of the visual suite and the five measurement rows are
in neither count and ran. The replays onto the main line are in the
passage "Landing" below.

**Not proven.**

- **An accelerated browser.** Every capture and measurement here was
  drawn in software.
- **A temporal result, a result with notices, several tables and a long
  applied scope** at the eight sizes. The room check's result has one
  table with a long name, no buckets and no notice.
- **A real analyst's judgement of the merged rows.** Three captures went
  to the maintainer during the build, and the final ones with this
  record.
- **The region's least useful size.** At 768 by 640 the lifecycle
  browser row's viewer has 124 px of region, with a longer source name
  than the probe's fixture, which has 232.

**Landing.** The maintainer's instruction was "Do step 8, then stop: Land
WS-7 on main: one commit, replayed onto main's tip, goldens retaken,
rechecked, fast-forwarded", given on 2026-12-29 after the question "Go on
with the plan?". The readings and choices above and Q-18 were put with
that question and are not answered. The change landed as built.

- The 33 paths became one commit on the branch, `bfeddad79`, at the
  worktree's base `3b75c0d26`. Its tree is the tree this section's checks
  ran on. The branch `nf-graph-ws7-validated` keeps it.
- The main line had moved during the build, and it moved six times more
  while the landing was under way, by other sessions' commits. The
  commit was replayed five times. A replay cannot be made while one of
  the worktree's runs is active, so each waited for its round to end.
  The first round was stopped between two of its steps.

| Replay | On the main line's | What the main line had gained | What happened |
| --- | --- | --- | --- |
| `ca6e9bfb6` | `3d0de61d1` | Six commits of the report builder plan on five paths, none of the 33 | No conflict. Format, three lints, two source checks, the Markdown lint and the dead-code pass passed. The round was stopped there, because the main line had moved. |
| `06a4fecb9` | `a09138b64` | One commit: a catalog file of the WebSocket transport and the render index | The render index conflicted. The main line's copy was taken and `make generate` rebuilt it. The whole round passed (runs `ws7-land2-…`). The main line moved twice during it. |
| `76c83dcf5` | `b24ff314d` | Two commits, one tracker document | No conflict. The short round passed (runs `ws7-land3-…`). The fast-forward waited on another session's run in the main checkout, the main line moved meanwhile, and the script's guard refused before it wrote anything. |
| `bc325d90e` | `97e2e928b` | One commit of 91 paths: Recovery, the workbook's startup, test fixtures of memberships, three catalog files and the render index. None under `apps/web`. | The render index conflicted, as before. The whole round passed (runs `ws7-land4-…`). The main line moved twice during it. |
| `90e312b81` | `80f342a84` | Two commits, four documents under `docs/` | No conflict. The short round passed (runs `ws7-land5-…`), and the fast-forward ran at once. |

- In every replay 32 of the 33 paths are byte for byte those of
  `bfeddad79`. The other is the generated render index. Its two inputs of
  this change and its outputs are those of `bfeddad79`, and the rest is
  the main line's.
- The commit that landed, `90e312b81`, differs from `bc325d90e`, on
  which the whole round ran, in the four documents that the main line
  gained and in nothing else. Asked for those four paths, `make
  test-affected TARGET=ci` names each as outside every unit's inputs.
  The short round ran on `90e312b81` itself, with nothing uncommitted in
  the worktree, and the main line was still at `80f342a84` when the
  fast-forward ran.
- **Goldens on the main line's tip.** On `06a4fecb9` and again on
  `bc325d90e`, whose server the main line had changed, the visual
  suite's baseline passed 57 of 57 rows with the ten goldens of the
  refresh record, before any update. `make browser-e2e-visual-update`
  then changed no file, both times, and the ordinary suite passed 57 of
  57 again. No golden was retaken: the ten that landed are byte for byte
  those of the refresh record above. Runs: `ws7-land2-visual-baseline`,
  `ws7-land2-visual-update`, `ws7-land2-visual-pass` and the same three
  of `ws7-land4`.
- **The fast-forward.** One script, under an exclusive hold of the main
  checkout's workspace lock: guards, the join of the pending render
  index, `git reset` of that one index entry, `git merge --ff-only
  --no-autostash`, and proofs. It ran on the first try at 13:14 UTC
  (08:14 on the host's clock). The guards: the branch at the tested
  commit and its tree the tested tree, nothing uncommitted in the
  worktree, the main line at the base, no pending edit in the main
  checkout on the commit's paths but the render index, and no build or
  test process there.
- The main checkout's render index was pending with one input hash of
  another session, for `tools/test_families/module.workbook.json`. That
  line is kept on top of the commit's copy with the digest recomputed,
  and its pending difference is four lines.
- Proofs: the main line's tree is the tested tree; the 32 other paths in
  the main checkout are byte for byte the commit's; the status listing
  there, 72 entries, is identical before and after; and the patch id of
  the other pending work is the same. No Make target ran in the main
  checkout. The three other sessions were told what landed.
- The commit changes no lockfile, so the main checkout needs no
  bootstrap.
- Design in the main checkout now reads 0.25.1: another plan's unit, the
  report builder's AL-6, was applied over GD-5's 0.25.0. Both are
  uncommitted there, with Appendix J and this tracker.

| Check | On `bc325d90e`, the whole round | On `90e312b81`, the short round |
| --- | --- | --- |
| `make generate`, `make format` | Changed no file | Changed no file |
| `make lint` with `CHECK=frontend`, `frontend-boundary` and `types`, `make source-check` with `CHECK=generated` and `schema`, `make lint-markdown` | Pass | Pass |
| `make frontend-fallow-static` | Pass, no finding: the main line had dropped the export of `textLimit` | Pass |
| `make test-slice AFFECTED=check` over the 33 paths | 202 rows pass (run `ws7-land4-affected-check`) | 202 rows pass (run `ws7-land5-affected-check`), 18 cached units reused |
| The 42 browser rows of Network Flow outside the visual suite | 42 pass (runs `ws7-land4-nf-a` and `-nf-b`) | The new row, the lifecycle row and the saved-drawing row pass, their unit reused (run `ws7-land5-rows`) |
| The eight browser rows of other owners that open Network Analysis | 8 pass | Not run |
| The 35 rows outside `check` that are no browser row | 35 pass | Not run |
| The five measurement rows of Network Flow | 5 pass on a quiet host | Not run |
| The new row, the lifecycle row and the saved-drawing row, `make test-stress` with `REPEAT=10 LOAD=none` | 30 of 30 | Not run |
| `make browser-e2e SUITE=visual`, `make browser-e2e-visual-update`, the suite again | 57 of 57, no file changed, 57 of 57 | Not run |

The whole round also passed on `06a4fecb9`, with the same counts.

Not run on any replay: the 22 mutations, whose passages no commit of the
main line touched; a whole `make check`; and the 566 browser rows of
other owners. WS-V runs the last two.

### 8.10 WS-V results

The maintainer's instruction was "Yes, continue the plan", given on
2026-12-29 to the question "Go on with the plan?", whose one step was
"WS-V: closing validation of the graph drawing work, with one make
check". **Status: DONE on 2026-12-29.** No product file changed.

**What was validated.** The main line's `90e312b81`, in the worktree
`.claude/worktrees/nf-graph-ws1` with nothing uncommitted. It was the
main line's tip from the first run to the last. The plan's work is six
commits there: `b3cce9846`, `d2a394a3c`, `c6d2a6e34`, `394d40aa2`,
`06ecfb6c6` and `90e312b81`. Together they change 76 paths: 48 under the
Network Flow client's folder and its goldens, and 28 others, among them
`apps/web/package.json`, the lockfile, `apps/web/vite.config.ts`, two
selector files of `packages/ui-contracts`, three support files of the
browser tests and two test files of Imports.

**Sizing.** `make test-affected` over the 76 paths: 946 rows of `check`
in 72 of its 409 units, and 1,644 rows of `ci`. The 698 that only `ci`
holds are 616 browser rows and 82 others. 566 of the browser rows are
other owners' and had not run on this work. They reach it through the
shared build and the shared support files, and no smaller selection
holds them. That is the reason a suite ran here and not rows chosen one
by one.

| Run | Result |
| --- | --- |
| `make test-slice SUITE=beyond-check`, first run (`wsv-beyond-check`) | 771 of 808 rows pass in 28 minutes. The other 37 are one browser group that never started. See below. |
| The same, second run (`wsv-beyond-check-2`) | 808 of 808 pass in 6 minutes: 130 units reused from the first run, and the group that had not started run fresh. The suite holds 678 of the 698 rows. |
| The other 20 rows, one slice per owner (runs `wsv-a-…`, six owners) | 20 pass. Nineteen are rows every `ci` runs, among them the license report, the software bill of materials and the dead-code pass's own assurance row. One is reached by the change: `harness.browser.unit.browser_lane_policy`, through the browser batch manifest. |
| `make browser-e2e SUITE=visual` with the probe below (`wsv-c1-visual-probe`), and without it (`wsv-c1-visual`) | 57 of 57 rows both times |
| `make check` (`wsv-c1-check`), last, on the clean tree | Pass: 409 of 409 units, 2,112 rows, in 431 s, with 92 units reused |

Every row of `ci` that the six commits reach has so run on the commit
that landed and passes: 946 inside `make check`, 678 in the suite and 20
by owner. `make ci` itself did not run.

**The group that never started.** Its test server failed to start, with
"frontend port 9412 became unavailable before readiness", at 13:43:43
UTC. The harness classed it `infra`, `resource_conflict`, and none of
its 37 rows ran a step. Another session's visual run began in its own
worktree in that minute (`ws9-visual-pass1` under `rb-authoring-ws0`),
which is the likely holder of the port. Two runs in two worktrees can
so take one port. That is the harness's, it is not repaired here, and
nothing of this plan reaches it. The group passed when it ran again.

**Strict comparison of the goldens.** A comparison passes a difference
below its tolerance, so a golden can pass while behind the product. A
temporary probe in `apps/web/e2e/support/visual/capture.ts` attached
each capture's image just before its comparison. It was removed after
the run, and the file's digest is what it was before. All 275 captures
were compared with their 275 goldens, pixel by pixel and channel by
channel.

- **The ten Network Analysis goldens are pixel for pixel the captures.**
- 169 of the 275 are. 51 more differ nowhere by more than 12 of 255
  levels.
- 55 differ by more than 12 levels somewhere, from one pixel to 9,767.
  None is a Network Analysis golden, and the six commits change no file
  that those surfaces load but the build's settings and the lockfile.
  Each of the 55 is already named in another plan's tracker: 54 in the
  workbook interaction feedback tracker and 38 in the other-surfaces
  tracker, whose F-60 and F-61 are of this kind. They are listed in
  the scratch file of the comparison and were not looked into here.

**Not run, and why.**

- `make ci` as one command: each of its rows that the work reaches ran
  as above, and the maintainer limits that command.
- `make release-check`. No row that only it runs was looked for. The two
  release rows of the twenty ran.
- The measurement rows, which no suite holds. The five of Network Flow
  passed on `bc325d90e`, which differs from `90e312b81` in four
  documents (section 8.9, "Landing").
- The mutations of each workstream again. Each is recorded with its
  workstream.

**Not proven, as before.** How a drawing at the caps moves in an
accelerated browser, and a real capture seen there; a temporal result
and a result with notices at the eight window sizes; and an analyst's
judgement of any of it. Every picture this plan has taken was drawn in
software.

**What the plan leaves open.** Q-12 and Q-14 to Q-18 of section 6; G-13
of section 5; the ring case of section 8.6; WS-4's six readings and
WS-7's readings and choices. The commit of the adopted text, its
records and this tracker waited for the maintainer's word when this was
written, and followed the same day (section 11).

### 8.11 Remaining work, for the thread that takes it up

The maintainer's instruction of 2026-12-29 was "Update the tracker with
all of the remaining work streams left in the plan for another thread
to finish the work". This section is that list. **Nothing in it is
built, and no decision in it is answered.** Everything the plan set out
to build is on the main line. What is left is what the workstreams
found on the way and did not build, the decisions those findings
raised, and the proofs no run reached.

**Where things stand.**

- The main line holds the work as six commits, `b3cce9846`,
  `d2a394a3c`, `c6d2a6e34`, `394d40aa2`, `06ecfb6c6` and `90e312b81`,
  and the adopted text with this tracker as `4c2218370`.
- The closing validation is of `90e312b81` (section 8.10). The main
  line has moved since: `46999753b` merges another plan's work and
  regenerates the browser batch manifest, the golden manifest and the
  render index, and `3c93b9580` commits another plan's Design text. Up
  to `3c93b9580` no commit after `90e312b81` changes Network Flow
  source, client or server, as read on 2026-12-29.
- With the text of GD-9 to GD-12, Network Flow is 11.6.0 and Design 0.30.0.
  Units GD-1, GD-2 and GD-4 to GD-12 are adopted and GD-3 was not needed;
  GD-13 is adopted into the Core, so the next unit is GD-14. Design's last
  criterion is `D-AC-123` and the NLSpec's is `NF-AC-132`. Read `version:` and
  the last `D-AC` number again right before a unit is offered or applied,
  since other sessions adopt into Design.
- The drawing is under `apps/web/src/networkFlow/graphDrawing/`. One
  component, `GraphDrawingSurface.tsx`, owns every call into the
  library. Its two hosts are `NetworkFlowExplorationPanel.tsx` and
  `NetworkFlowSavedGraphPanel.tsx`, one folder up.
- The browser rows are in `apps/web/e2e/network-flow-drawing.spec.ts`.
  They read the canvas through
  `apps/web/e2e/support/extensions/network_flow_activity/drawing.ts`;
  section 8.6 says how, and which five faults that reading had.
- The rows of owner `module.networkflow` that prove the drawing are the
  `browser_stateful` rows `graph_drawing_answer` (since WS-8),
  `graph_drawing_faint_lines`, `graph_drawing_labels` (since WS-9),
  `graph_drawing_layout_worker`, `graph_drawing_marks`,
  `graph_drawing_no_context`, `graph_drawing_positions`,
  `graph_drawing_saved`, `graph_drawing_saved_buckets` (since WS-10),
  `graph_drawing_saved_paused` (since WS-11), `graph_drawing_selection`, `graph_drawing_stopped` and
  `graph_view_room`, and the row
  `accessibility.graph_drawing_keyboard`. Owner `web.networkflow` has
  the `regression` rows `graph_drawing_arrangement`,
  `graph_drawing_marks`, `graph_drawing_model`,
  `graph_drawing_presentations` and `graph_drawing_saved`.
- Two measurement rows, run only by name, give the figures of section
  8.8: `module.networkflow.measurement.graph_drawing_caps` for the
  browser, and for the server the row of owner `module.imports` whose
  identifier begins
  `module.imports.measurement.network_flow_graph_query_over_the_default`.
- The session that built this worked in the worktree `nf-graph-ws1`
  with scripts in its own scratch folder. Neither carries over. A new
  thread works from the main line in a worktree of its own. Sections
  8.2 to 8.10 describe each method, so a script can be written again.

**How to start.**

1. Read section 2, whose rules all stand, then section 6 from Q-12 on,
   and this section.
2. Put the open decisions below to the maintainer. A recommendation in
   this tracker is not an answer, and a workstream that waits on a
   decision does not start before it.
3. Run `make task-guide OWNER=module.networkflow`, then the drawing's
   rows above by name, on the main line as it then stands. Take the
   visual baseline before any change to how a view is drawn.
4. Reread a workstream's gap against the main line before starting it.
   Other threads land there daily, and "if the code contradicts this
   file, trust the code and correct this file".
5. For a workstream that needs a unit, draft it in section 7 in the
   form of section 7.1. It is adopted only by name, and recorded in
   Appendix J and in section 11.
6. Build, prove each new assertion by mutation, record the workstream
   here, and land only on the maintainer's word.

**Decisions.** Section 6 has each in full with its forms. Four were
answered on 2026-12-29. Q-12, Q-14 and Q-15 each need a Design unit
adopted before anything is built; the units are adopted (sections 7.6 to
7.8).

| Decision | Answer, or the recommendation recorded | Workstream |
| --- | --- | --- |
| Q-15. Which mark answers a press where hit areas overlap | Answered: form D, the mark that is seen. Unit GD-6 (section 7.6) | WS-8 |
| Q-12. Where a label goes that the region's edge cuts | Answered: form A, to the left of its vertex where the right has no room. Unit GD-7 (section 7.7) | WS-9 |
| Q-14. Whether the saved result viewer follows Design's selection rules for exploration | Answered: form A, it does. Unit GD-8 (section 7.8) | WS-10 |
| Q-16. Whether the remedy of G-13 comes into this plan | Answered: form A, now | WS-13 |
| Q-18. Where a saved result's paused observation and failed load stand | Answered: a compact row above the region (section 8.16) | WS-11 |
| Q-17. Whether a large answer is compressed on the wire | Answered: form A, the figure is handed to the platform's owner and nothing is built (section 8.19) | WS-14 |

The readings the builds took also stand until the maintainer overturns
one: five of Design in section 8.6, six of the adopted text in section
8.7, three in section 8.8 and eleven in section 8.9. The first of
section 8.9 reaches the rows view and the rejected view. The third of
section 8.7, a shared box of 24rem, was overtaken by GD-5. They are not
workstreams. One that is overturned becomes one.

**The workstreams.** Each exit is the "Passes when" of its gap in
section 5, the new rows proven by mutation, and this tracker updated.

- **WS-8. Which mark answers a press (G-14).** Built, section 8.13; what
  follows is what it started from. GD-6 is adopted. The
  library's picking image cannot give the order GD-6 states, since a
  vertex's margin is painted over the vertex before it (Q-15), so the
  surface decides from the vertices' positions and drawn sizes. It is
  first among the client workstreams because a press on the wrong mark
  misleads, and the others only inconvenience. With it: the selection
  row (`graph_drawing_selection`) takes 36 to 46 s alone against a limit
  of 60 s and failed at 72 s beside another session's run, so give it
  room or split it. `graph_drawing_faint_lines` is as close: 42 s, and
  over the limit beside four runs (section 8.12). A canvas that lies at a fraction of a pixel is drawn
  on whole pixels, so the library may place the pointer up to half a CSS
  px off (section 8.6); read it in the product while here.
- **WS-9. A label at the edge and at the ring (G-15).** Built and landed;
  section 8.14 has what changed, its readings, its proofs and its cost.
  No golden moved.
- **WS-10. Selection in the saved result viewer (G-16).** Built and
  landed; section 8.15 has what changed, its readings and its proofs. No
  golden moved.
- **WS-11. Rows that come and go above a saved result (G-17).** Built and
  landed; section 8.16. No golden moved.
- **WS-12. Room in the states not measured (G-18).** Measured; section
  8.17. The merge of rows is built and landed; section 8.18. A
  stated least size would take a Design unit. Any change to a row above
  the region changes the region's block size and so moves every mark of
  every drawing (section 8.9).
- **WS-13. The graph read's columns and sort (G-13).** Built; section
  8.12 has what changed, the figures and what it found. The sort stays,
  since a refused graph's reason depends on the order of the rows. Left
  over: two graph queries at the limit at once, which WS-16 has since run,
  and four (section 8.20).
- **WS-14. The answer's size, to the platform's owner (Q-17).** Done
  (section 8.19). It builds nothing: the figures of section 8.8 and the
  reason the decision is not this plan's stand in section 21 of the
  cross-owner tracker.
- **WS-15. Fewer pictures for a selection (G-19).** Not built. The figures
  of WS-16's first item show it is not worth doing (section 8.20).
- **WS-16. Proofs no run has reached (the remainder of G-10).** Run on
  2026-12-30, and its first item, how a drawing at the caps moves in an
  accelerated browser, on 2026-12-31. Section 8.20 has the figures and the
  three faults the proofs found and repaired. Every other picture and
  figure of this plan is from software drawing.
  The browsers of the host this plan ran on cannot be given the graphics
  device, and one attempt reset that host (2026-12-27).
- **WS-V2. Closing validation.** Done, section 8.21. WS-15 is not built,
  so nothing follows it.

**A suggested order.** The three units are adopted, and WS-8 to WS-11 have
landed. WS-12 has measured, and the merge of rows that Q-19 decided has
landed. WS-14 is written up.
WS-16 and WS-V2 have run, and WS-15 is not built. Nothing of this list is
left.

**What this plan met that the next thread will meet.**

- A drawing is fitted to its region. Whatever changes the region's
  block size moves every mark, and with it every golden that shows a
  drawing (section 8.9).
- A mark on the canvas is not an element. The rows find marks by
  reading pixels and the picking image, and five faults in that reading
  cost more time than the product changes they tested (section 8.6).
  Prove a drawing row with ten repeats before trusting it.
- Until WS-8 the picking image had cells of 2 CSS px, so a row held a
  vertex's hit area to about 1 CSS px and a line's to about 1.5 (section
  8.5). Since WS-8 a cell is a pixel, and one press 1 px inside or
  outside the edge settles it (section 8.13).
- A golden is refreshed only under the maintenance guide, and a visual
  difference alone does not authorize it.
- The dead-code pass runs only in `make ci`. Run
  `make frontend-fallow-static` before landing a change to the web
  client's exports.
- Design and Appendix J in the main checkout hold other sessions'
  uncommitted text most days. Compare before applying a unit, and
  commit only this plan's lines (section 11, the last entries).

**Not in this list.** Reduction of a large graph on the server, which
K-11 calls the real answer to a tangle of 5,000 vertices, and the items
of section 10. Each is outside the plan's scope and would be a plan of
its own.

### 8.12 WS-13 results

Started 2026-12-29 on the maintainer's instruction "Start the next phase
of a plan on a work tree" and the answer to Q-16. **Status: DONE on
2026-12-29.** Built in the worktree `nf-graph-ws1` on the main line's
`23ccf6a5c`, replayed onto `b30023381`, and landed in the commit that
adds this section, on the maintainer's word "Commit ws13 and land it on main".

**What changed.** All of it is in `internal/modules/networkflow`, but for
one test of Imports and two harness registries.

- A graph query's row statement names 19 columns, where it named 31. The
  twelve it leaves out are the incident's identifier, the two row
  digests, the TCP flags, the application label, `unmapped_values`, the
  two authorship columns, and the four that hold a direction's evidence.
- The 19 are a type of their own, `flowFacts`. What filters, sorts,
  composes or refers to a row takes that type, so graph code that reads
  a column the statement does not load does not compile. A row read
  whole gives its facts through `flowRow.facts()`.
- The statement also bounds the selected tables by
  `network_flow_table_id = ANY($2::text[])`, as the rows route does. See
  the next paragraph.
- The contributor read keeps the whole row, since its rows are shown
  whole.
- The order of the read stays, and so does its sort. Which limit is
  reported depends on it (below), and
  `TestNetworkFlowGraphContributorsAndIndicatorLinkRoutes` pins the
  visited order.

**The table bound was missing, as W-13 warned.** Planned in an incident
of twenty tables with 2,000 rows each, the statement over three of them
scanned all 40,000 rows (4,004 shared buffers). With the bound it reads
the three tables' 6,000 through an index (609). Over one table both
forms use the index, and over sixteen of the twenty both scan. So a
graph over a few small tables cost what the incident's other tables
cost.

**Tests.**

| Test | What it holds |
| --- | --- |
| `TestNetworkFlowGraphRowsPlanReadsOnlySelectedTables`, new, row `module.networkflow.integration.graph_rows_plan_reads_only_the_selected_tables_29ed2c1e59` | Over three of twelve tables the planner's own choice reaches the rows through an index bounded by the table identifier, and reads the selected tables' rows and no others |
| `TestNetworkFlowGraphContributorsAndIndicatorLinkRoutes`, extended | What the graph reads of a row equals what the whole row holds, member by member, over rows that leave no member empty |

No expected value of any other test changed; their rows took the new
type. The measurement of section 8.8 lost its two variants without
`unmapped_values`, which are now the statement itself.

Mutations, each run against both tests: the bound removed fails the
first; the exporter and the input interface swapped in the scan, the
output interface dropped from `facts()`, and the direction's origin and
reason swapped in the column list each fail the second. The last also
fails the module's request tests.

**The figures.** Run `ws13-measure`, the measurement row of section 8.8
over the same 400,000 rows. "Before" is run `ws5-final-go` of
2026-12-28, on the same host. Another session's run was active this
time, with CPU pressure under 1% before and after, so the times compare
loosely and the byte counts exactly.

| Request | Body read, before | After | Row statement open, before | After | Peak memory, before | After |
| --- | --- | --- | --- | --- | --- | --- |
| Default graph, first | 5,632 ms | 4,564 ms | 3,922 ms | 2,246 ms | 559 MB | 624 MB |
| Default graph, again | 5,714 ms | 4,531 ms | 3,909 ms | 2,160 ms | 553 MB | 579 MB |
| With example row references | 6,909 ms | 6,343 ms | 4,998 ms | 3,477 ms | 1,577 MB | 967 MB |
| Default graph, after `ANALYZE` | 5,545 ms | 4,300 ms | 3,678 ms | 2,055 ms | 570 MB | 585 MB |

| PostgreSQL's account of the statement | Runs | Encodes its output | Output | Temporary files |
| --- | --- | --- | --- | --- |
| Before | 2,070 ms | 1,361 ms | 1,070,313 kB | 860,472 kB |
| After | 673 ms | 127 ms | 133,594 kB | 252,424 kB |
| Before, after `ANALYZE` | 1,747 ms | 1,351 ms | 1,070,313 kB | 860,648 kB |
| After, after `ANALYZE` | 359 ms | 126 ms | 133,594 kB | 126,432 kB |

- PostgreSQL sends an eighth of what it sent, 0.14 GB for 1.10 GB, and
  writes 0.26 GB of temporary files where it wrote 0.88 GB. Section 8.8
  foresaw a third by leaving out `unmapped_values` alone; the other
  eleven columns, two digests of 64 characters among them, are the rest.
- The answers have the byte counts of before: 28,456,414, and 55,735,313
  with example row references.
- A default graph answers about 1.1 s sooner. What is left of its 4.5 s
  is mostly the server's: the statement is open for about half of it.
- The peak with example row references fell by 0.6 GB. The peak of the
  other three requests rose by 15 to 65 MB. Why was not looked for, and
  one run of each does not tell a change from the spread.

**Found and not built.**

- **The limit a graph reports can differ from the one NF-REQ-138
  names.** The requirement orders the checks: vertices, then edges, then
  the digits of the byte sums and of the packet sums, each by edge
  identifier. The composition checks all of them row by row and reports
  the first one passed. A scratch test over three rows, with a limit of
  three vertices and one edge, reported `edge_limit_exceeded` in one
  order of the rows and `vertex_limit_exceeded` in the other. The
  requirement gives `vertex_limit_exceeded` for both. The rows are read
  in one order, so an analyst gets the same answer each time, and a
  graph over a limit is refused either way; only the reason named can be
  the wrong one of two that are both true. It was so before this change.
  A digit limit is judged on the sum so far, which was read and not
  tested. The remedy is the composer's: count to the end within bounds
  and judge in the stated order: G-20.
- **The contributor read joins without the bound too.** Its statement
  has the same shape, with a condition on the endpoints or the edge
  beside it. Whether its plan reads the whole incident was not measured.
- **Two graph queries at the limit at once** still have not been run.

**Checks**, all on this tree: `make lint CHECK=go`,
`make lint CHECK=backend-boundary`, `make source-check CHECK=schema` and
`make generate` pass. All 120 Go rows of the module's own package that
`check` holds pass, and so do the 25 Go rows of twelve owners whose names
or tests speak of Network Flow or of a graph. `make test-affected` sizes
the change at 283 units of `ci`, because it re-keys the server and with
it every browser group. The answers have the byte counts of before and
no fixture's expectation moved.

**Before landing**, replayed onto the main line's `b30023381`, which
moved during a first round that passed and changes no path of this work.
The affected set of `check` passes (run `ws13-land2-affected`, 974 rows
in 212 units), and so do `make source-check CHECK=generated`, `make lint
CHECK=go` and `make lint CHECK=backend-boundary`. Of the 20 browser rows
of the module that query, draw, save or link from a graph, 19 passed
beside those four runs and `graph_drawing_faint_lines` ran out of its 60
s (`ws13-land2-browser`). Its trace has the graph query at 0.6 s and the
two contributor queries at 0.2 s and 0.1 s; the rest went to reading
pixels of a picture drawn in software. The same row took 42 s in the
first round. Run with nothing else of this session, all 20 pass
(`ws13-land3-browser`), that row in 39 s. It has as little room as the
selection row, which WS-8 is to split or give room.

Not run: the other owners' browser rows that `ci` alone holds, which the
change reaches only through the rebuilt server, and the visual rows,
since no client file changed.

### 8.13 WS-8 results

Started 2026-12-29 after the host's restart, on the maintainer's "ok,
restart" to the question "Start WS-8 once the host is back?". **Status:
DONE on 2026-12-29.** Built in the worktree `nf-graph-ws1` on the main
line's `43e8ca6f9`, replayed onto `59725ca7f`, and landed in the commit
that adds this section, on the maintainer's word "Do step 1, then stop:
Land WS-8 on main".

**What changed.** The client only, under
`apps/web/src/networkFlow/graphDrawing/`.

- The drawing finds the vertex under a point itself, from the vertices'
  places and drawn sizes: the circle that holds the point, the higher
  layer first; else the nearest drawn edge within 4 CSS px; else none.
  The rule is one function, `graphDrawingVertexAt` in the new
  `graphDrawingPointer.ts`. The pointer and a press both go through it,
  so the mark drawn as pointed at is the mark a press acts on.
- The library is asked for lines only, and a line answers only where no
  vertex does. Its picking image has the picture's own resolution, where
  a cell was 2 CSS px, and gives a vertex no margin.
- The library's own hover state is no longer read. It comes a frame or
  two late and follows the painting order. The styles read a state of
  the drawing's, `pointed`.
- The mark under a still pointer is found again after every picture, so
  zooming, fitting or a new bucket moves the emphasis with the marks.
- A canvas whose box begins between two pixels of the screen is drawn on
  the nearest whole one. Read on five offsets, the picture lay up to
  0.45 CSS px from its box. The vertex rule corrects for it. The library
  does not, so a line may answer up to half a pixel off.

**A reading of Design that is this plan's own.** "The uppermost" of
circles that overlap is the one in the higher layer: selected or pointed
at, then at rest or joined, then muted. Within a layer circles are opaque
and of one color, so the picture does not show which is above, and the
later in the result's order is taken.

**Tests.**

| Test | What it holds |
| --- | --- |
| `graph_drawing_answer`, new browser row of `module.networkflow` | In a drawing zoomed out until its marks crowd, for each of four cases the vertex drawn as pointed at and the one the press selects are the one the rule gives: a circle inside a neighbor's hit area, both ways round for at least four pairs; the nearest edge of two; a vertex over a line; the selected vertex over another. Then a leaf that fitting brings under a still pointer is raised |
| `graph_drawing_marks` of `web.networkflow`, one title more | The rule by itself: both painting orders, nearest edge and not nearest center, the reach in each direction, layers, the canvas offset, and that a muted vertex answers at its muted size |
| `graph_drawing_selection`, changed | A vertex's and a line's reach, by single presses 1 to 1.7 px inside and outside the edge, where it scanned an area of cells |
| `graph_drawing_saved`, repaired at the landing | As before. The view now moves away from the side the selected vertex is on, where it always moved down and right |
| `graph_drawing_faint_lines`, changed | The vertex whose circle holds the pointer is the one raised and labelled, where any neighbor within reach passed |

Mutations, on a scratch page that serves the real component without a
server, with the new row's own code, three layouts each: the code
before this change, the library's hover state, the nearest center, a
line before a vertex, a reach of 2 px, no layers, a muted vertex at its
full size, and no second look under a still pointer. Each fails, and the
code as built passes the same three. No
layers and the full size pass in some layouts; the unit test fails the
first in every run. That the canvas offset is applied is held by no row,
since the rows keep 1 px clear of every edge.

Three mutations of the reach, on the selection row in the product: the
line's halved, the line's half as wide again, and the vertex's at 6 px.
Each fails at the press it should.

**The rows' time.** The selection row took 36 to 46 s alone and now takes
17 to 20. The faint-lines row went past its 60 s in two of a first ten
repeats: six readings of a picture of 1,002 vertices took 3.3 s each. The
reader now skips bare surface, and can be asked for the vertices about
one point. Old and new reader gave the same answer in twelve comparisons
over two drawings. The row takes 22 to 34 s, on a limit of 60.

**Repeats.** The first ten gave 7 clean. Two were the faint-lines row's
time. One was the new row's last check, which compares one color exactly:
the leaf it asked for lay under the shadow the open contributor drawer
casts on the drawing, raised as it should be and 10 steps darker. It now
asks for the leaf farthest from the drawer. The second ten, run
`ws8-stress2`: ten of ten for each of the three rows, with other
sessions' runs on the host for part of the time.

**The cost at the caps.** `graph_drawing_caps`, old and new code run in
turn, two of each and one more of the new, region 648 px tall:

| | Old | New |
| --- | --- | --- |
| Press to the finished drawing | 6.3 and 6.5 s | 6.7, 6.3 and 6.2 s |
| One drag step | 319 and 364 ms | 398, 355 and 354 ms |
| One wheel step | 1,249 and 1,265 ms | 1,154, 1,372 and 1,283 ms |
| The page's own work in a drag frame, 95th percentile | 0.9 ms | 1.4 to 1.6 ms |
| Pictures a selection draws | 6 | 3 or 4 |
| Press to the selection drawn | 2,018 and 1,444 ms | 965, 1,141 and 1,147 ms |

The search itself, on the scratch page over 5,000 vertices, took 0.2 ms
at the median and 1.1 ms at the 95th percentile. The picking image at
full resolution costs nothing that shows here. The first run of the new
code was the slowest in parts this change does not touch, the layout
worker among them.

**Checks**, all on this tree: `make generate`; `make lint` for `types`,
`frontend` and `frontend-boundary`; `make source-check CHECK=generated`;
`make frontend-fallow-static`; `make test-slice OWNER=web.networkflow`;
and by name the eleven browser rows that draw, the two Network Analysis
visual rows, whose goldens are unchanged, and the measurement row. All
pass.

**Before landing.** The first replay, onto `2031fde1d`, found two faults
that the checks above do not reach:

- `graphDrawingPointer.ts` was missing from
  `tools/frontend_source_ownership.json`. The policy test that says so is
  a row of `web.application`, in the affected set of `check` alone.
- `graph_drawing_saved` failed once. It zoomed in, moved the view down
  and right, and asked for the statement that the selection is out of
  view. In that run's layout the vertex lay in the lower right and was
  still in view, as the last picture of the trace shows, so the product
  was right. Any run could have met it since WS-4. Repaired, it passes
  five of five (`ws8-land2-stress`).

The main line then moved to `59725ca7f`. Its status strip change edits one
line of `NetworkAnalysisWorkspace.tsx`, so everything ran again there
(runs `ws8-land3-*`): `make generate`; `make lint` for `types`,
`frontend` and `frontend-boundary`; `make source-check CHECK=generated`;
`make frontend-fallow-static`; the eleven browser rows that draw; the two
visual rows with their goldens unchanged. All pass. Of the affected set of
`check`, 57 of 58 units passed. In the other, the server's bootstrap row
`required_bootstrap_failures_on_the_real_process` waited out its 15 s for
a process to exit, beside five other runs of this session and at 96 to 99
percent processor pressure. Alone, on the same commit, it passes.

Not run: `make check` as a whole, the rows that `ci` alone holds for other
owners, and the measurement row on the new tip, since the main line's
move does not touch the drawing.

**Found and not built.** The arrowhead's hit area, G-21. And a part of
G-19 is done by the way: a selection draws 3 or 4 pictures where it drew
6. The likely cause, not tested, is that the library's late hover
answers no longer ask for a picture.

### 8.14 WS-9 results

Started 2026-12-29 on the maintainer's "Do step 2, then stop: WS-9: a
label moves left of its vertex at the edge, and stays off the selected
ring (GD-7)". **Status: DONE on 2026-12-30.** Built on 2026-12-29 in the
worktree `nf-graph-ws1` on `357127ae1`, replayed onto `2dbe9dd8e`, and
landed in the commit that adds this section, on the maintainer's "Yes
continue the plan" to the question "Go on with the plan, starting by
landing WS-9 on main?".

**What changed.** The client only, under
`apps/web/src/networkFlow/graphDrawing/`.

- A label lies to the right of its vertex. Where the region ends before
  the label does on the right and holds the whole label on the left, it
  lies to the left. The rule is one function, `graphDrawingLabelSide` in
  `graphDrawingLabels.ts`, and a label takes its room among the others on
  the side it lies on.
- No label but its own is drawn where it covers a part of the selected
  vertex's ring, the label of the vertex under the pointer and those of a
  pointed-at line's two ends included. This closes the one case in which
  WS-2's build and Design differed. The ring is tested as a circle, where
  it was the box about it, so a label may now lie in the box's corner.
- The labels are chosen again when the view moves, where only a zoom or
  a new size did so before. `D-AC-119` names a move of the view.
- One function, `shownVertex`, gives the size and layer a vertex is drawn
  at to both the pointer's rule and the labels'.
- The graph carries the order its labels are offered room in, where the
  surface held it beside the graph.

**The cost of choosing on every moved frame.** The first build took about
20 ms a frame at 4,915 vertices, which a drag would have shown. A profile
put nine tenths of it in asking the library for each vertex's place and
size. The surface now works both out itself, from one origin and one
factor for the view. On the scratch page, drawn in software:

| Choosing the labels of 4,915 vertices | Median | 95th percentile |
| --- | --- | --- |
| A drag of the fitted view, first build | 20.2 ms | 30.3 ms |
| The same, as built | 2.5 ms | 7.8 ms |
| A drag of the zoomed view, first build | 18.3 ms | 24.0 ms |
| The same, as built | 2.1 ms | 2.9 ms |

**Readings of Design that are this plan's own.**

- "The region" is the drawing inside the region's border, which is 2 CSS
  px wide on each side. A label that ends under the border is cut.
- A label is held on the left only where the region holds all of it, its
  height too. A vertex at the upper or lower edge whose label is cut
  there keeps it on the right.
- The label of the vertex under the pointer is not drawn at all where it
  would cover the selected vertex's ring. Design moves a label to the
  left for the region's edge and for nothing else.

**Tests.**

| Test | What it holds |
| --- | --- |
| `graph_drawing_labels`, new browser row of `module.networkflow` | On a hub with 24 leaves: every label that shows is on the side the rule gives, and the rightmost leaf's goes left, right and left again with a fit, a zoom, a move of the view and two changes of the region's size. At the upper edge, where neither side holds it, it is on the right. A leaf with no label at rest shows it, with the hub's, while its line is pointed at. With the hub selected, a pointed-at leaf whose label would cover the ring shows none, and shows it once it is selected itself |
| `graph_drawing_marks` of `web.networkflow`, one title more | The two rules by themselves, at the exact pixel where each answer changes, and the ring as a circle |
| The picture reader, `drawing.ts` | It names the side a label shows on, where it said only whether one shows |

The new row is also the proof section 8.6 lists as "Not proven", of a
pointed-at line's two labels where an end has none at rest.

Mutations, on the scratch page of WS-8 with the new row's own code: the
code before this change; always right; left though the left cuts it; left
wherever the left holds it; the ring kept clear of resting labels only;
the side kept through a move, through a zoom and through a new size; and
a pointed-at line's ends left unnamed. Each of the nine fails, and an
unchanged copy passes.

**A fault of the first build, found by a row that was there.** The library
draws as soon as it is given another bucket's graph, and the surface then
still held the order of the bucket before. The faster choice of labels
asked the new graph for a vertex it does not hold, which is an error, and
the drawing was gone. `graph_drawing_positions` caught it. The order is now
an attribute of the graph it belongs to, so the two cannot differ.

**Four faults of the new row, repaired before its first pass in the
product.** For the next row that reads labels:

- The region's border is 2 CSS px and no part of the drawing.
- One text between two close vertices reads as a label of both. The reader
  says what it sees, and the row does not judge a leaf whose text can be a
  neighbor's.
- The view glides on after a drag, by a multiple of the drag's last step.
  The row's last step is one pixel.
- The scratch page did not load the product's font, and a measure taken
  there did not hold in the product. It loads it now.

**The cost at the caps.** `graph_drawing_caps`, three runs, beside the
range of WS-8's (section 8.13), region 648 px tall:

| | WS-8 | WS-9 |
| --- | --- | --- |
| Press to the finished drawing | 6.2 to 6.7 s | 6.1, 6.3 and 6.5 s |
| One drag step | 354 to 398 ms | 374, 358 and 370 ms |
| One wheel step | 1,154 to 1,372 ms | 1,284, 1,257 and 1,014 ms |
| The page's own work in a drag frame, 95th percentile | 1.4 to 1.6 ms | 4.4, 4.4 and 4.7 ms |
| Press to the selection drawn | 965 to 1,147 ms | 1,406, 1,058 and 806 ms |

The page's own work in a drag frame is the one figure that rises for a
reason: it now holds the choice of the labels. It is 5 ms of the 16.7 a
frame has at 60 a second.

**Checks**, all on the built tree (runs `ws9b-*`): `make generate`;
`make lint` for `types`, `frontend` and `frontend-boundary`;
`make source-check CHECK=generated`; `make frontend-fallow-static`;
`make test-slice OWNER=web.networkflow`; the affected set of `check`; the
twelve browser rows that draw; the two Network Analysis visual rows, whose
goldens are unchanged; and the measurement row. All pass.

**Repeats.** `graph_drawing_labels`, `graph_drawing_marks`,
`graph_drawing_faint_lines` and `graph_drawing_positions`, ten of ten each
with nothing else of this session's running (`ws9b-stress`). An earlier
ten, `ws9-stress`, failed ten of ten at the new row's window, which left
the region wider than tall; it is the first round of the four faults
above.

Not run: `make check` as a whole, and the rows that `ci` alone holds for
other owners.

**Landing.** Replayed twice, since the main line moved during the first
round of checks. In that round two tests that start the packaged server,
`TestReadyState_Process` and
`TestFreshEnvironmentRestoreWorkbookConsistency_Integration`, timed out
waiting for it to be ready, both in the same 16 seconds and with two other
sessions' runs on the host. Neither reads the drawing. Both passed in the
second round, in which one workbook test, `gridProvenance`, reached its
15-second limit while two other sessions' runs began. It then passed five
of five alone, and the affected set passed whole. The other checks listed
above passed too; the repeats and the measurement row were not run again.
Landed as `c8f310699`. The landing script then hung at its last proof for
5 h 43 min and held the main checkout's workspace lock meanwhile, because
nothing was pending there and it asked for a list of nothing. Repaired in
the session's saved scripts; the landed files were proven afterwards.

**Found and not built.** Nothing new.

### 8.15 WS-10 results

Started 2026-12-30 on the maintainer's "Yes continue the plan". **Status:
DONE on 2026-12-30.** Built in the worktree `nf-graph-ws1` on
`bb40135e4`, replayed onto `d63bfd790`, and landed in the commit that adds
this section, on the maintainer's "Do step 1, then stop: Land WS-10 on
main: one commit, replayed onto main's tip, rechecked, fast-forwarded".

**What changed.** The client only, under `apps/web/src/networkFlow/`.

- `SavedGraphResultNavigation.ts` holds no page, bucket or selection rules
  of its own any more. It moves a saved result by `transitionExploration`,
  the pure rules unsaved exploration already follows, so a bucket change
  ends the selection, its contributors and a read of them that is under
  way, and starts both lists on their first page. A move between list
  pages keeps all three. One method, `navigate`, takes the place of
  `selectObject` and `setPage`.
- `NetworkFlowSavedGraphPanel.tsx`: the drawer names the selected object,
  `Vertex 10.0.0.1` or an edge's label, and says what its contributors
  cover: the full query range, or for an edge of a temporal result its
  bucket. In Lists, a selection on a page not shown is said to be
  off-page, and `Reveal selected object` shows its page and puts focus on
  its Select control.
- `graphDrawing/GraphPresentations.tsx` holds what both hosts say of a
  selection, `GraphSelectionContext`, and their polite announcements,
  `GraphAnnouncement`. The exploration panel uses the same two parts and
  shows what it showed before.

**Readings.** The maintainer may overturn any of them.

1. "Concise polite announcements" of a bucket or page change name no host.
   The viewer now makes them, in the words exploration uses.
2. The drawer's title named the saved graph, as `Contributors ·` and its
   name. It names the object instead, as in exploration. The saved graph's
   name stands beside the drawer, on the result's own line.
3. The off-page statement is made in Lists alone, as in exploration. The
   drawing shows every object of its bucket, so there it would be untrue.
4. Closing the viewer's drawer leaves the lists where they are scrolled,
   as before this workstream. In exploration a close scrolls to the entry.
   Only `Reveal selected object` scrolls in the viewer.
5. The shared rules keep their names, `Exploration…`, in some 150 places.
   Renaming them would touch eleven files and change nothing seen.

**Proof.**

- New browser row `graph_drawing_saved_buckets`, the first to open a saved
  temporal result: 501 vertices in the first of three hours, none in the
  second, two in the third, read through the real server. It covers the
  three rules in Lists and in the drawing.
- Unit rows: two new tests of the viewer and one of its state. The test
  that held a selection to survive a bucket change is replaced by one
  that holds it to end.
- Planted faults: 16 in the unit rows, 15 caught, with two unplanted
  controls that pass. The sixteenth, a read's count that a selection
  change no longer raises, makes no difference: the answer is refused by
  its object as well, and choosing the same object again starts a new
  read. Two in the browser row, a selection that outlives its bucket and
  a `Reveal selected object` that does not scroll, both caught.

**Checks**, all on the built tree (runs `ws10d-*`): `make lint` for
`types`, `frontend` and `frontend-boundary`; `make source-check
CHECK=generated`; `make frontend-fallow-static`; the affected set of
`check`, 202 rows; 28 browser rows, which are every row that draws and
every row that opens a saved graph, with the two Network Analysis visual
rows, whose goldens are unchanged; and the measurement row
`saved_graph_dom_ceiling`. All pass.

**Repeats.** `graph_drawing_saved_buckets` and `graph_drawing_saved`,
ten of ten each (`ws10d-stress`).

Two rounds before it failed, by faults of this workstream and none of
the product's behavior. The new row passed eight of ten: its third hour
held two endpoints joined by a flow, which the layout pulls together
until their circles touch and are read as one. It then passed ten of ten
with `Reveal selected object` broken on purpose, since the entry it
revealed was alone on its page and always in view. The accessibility row
of the viewer looked for the renamed graph's name in the drawer. The
unused-code check found an exported type that no file imports.

Not run: `make check` as a whole, and the rows that `ci` alone holds for
other owners.

**Landing.** Replayed onto `d63bfd790`, a migration that drops ten
indexes and touches no file of this change but the generated render index.
The checks listed above ran again there, but for the repeats, the planted
faults and the measurement row.

**Found and not built.** Nothing new.

### 8.16 WS-11 results

Started 2026-12-30 on the maintainer's "Do step 1, then stop: WS-11: rows
that come and go above a saved result, once Q-18 is answered". **Status:
DONE on 2026-12-30.** Built in the worktree `nf-graph-ws1` on
`1dc561689`, replayed onto `e207c46c3`, and landed in the commit that adds
this section, on the maintainer's "Do step 1, then stop: Land WS-11 on
main: one commit, replayed onto main's tip, rechecked, fast-forwarded".

**Two things the plan had wrong.**

- **A failed load never stands above a drawing.** G-17 and Q-18 said that
  it can. The viewer reads a result only when it shows none: a new
  binding clears the result before it is read, and `Retry result` and
  `Reload saved graph` are offered only after that. So one row alone comes
  and goes above a drawing, that of paused updates.
- **Form A as built did not meet `D-AC-117`.** With the row above it and
  the drawer open, the region had no block size at 768 by 640 and the
  result scrolled. The recommendation of form A was withdrawn on that
  figure, and the question put again with the figures.

**The answer to Q-18.** "Above, but compact": the row stays above the
drawing with less padding, and its command follows the sentence on the
same line where that fits. The recommendation was the top of the list's
column.

**What changed.** `NetworkFlowSavedGraphPanel.tsx`: the paused row is one
paragraph with its command in the text's flow, in the compact size of
Design's button, and half the block padding. The failed load's row is
unchanged, as the question said.

**The region's block size in px**, without the row, with the row as it
was, and with the row as built.

| Window | Drawer closed | Drawer open |
| --- | --- | --- |
| 1440 by 900 | 600, 496, 552 | 600, 475, 532 |
| 1280 by 720 | 420, 316, 352 | 420, 295, 352 |
| 1024 by 720 | 398, 273, 329 | 369, 224, 281 |
| 1024 by 640 | 318, 193, 249 | 289, 144, 201 |
| 768 by 720 | 312, 187, 223 | 215, 30, 86 |
| 768 by 640 | 232, 107, 143 | 135, 0, 6 |

At 1440 and 1280 the figures with a row are the first less the row's
measured block size and its gap. The others were read from the region.

The last figure is less than the maintainer was told to expect, which was
about 20 to 40 px. The row takes 121 px there, in a column 254 px wide.
The bar of the tabs takes three lines in that column, and `Fit` has the
third to itself. With `Fit` beside the tabs the region would gain, by
estimate, 22 px at that size, with or without the row. That is a merge of
rows, which WS-12 leaves to the maintainer.

**Proof.** New browser row `graph_drawing_saved_paused`. It opens a saved
graph whose result fails to load, reads that row and its command whole at
six sizes with no drawing, and loads it. It then refreshes the graph with
the job's status unreadable, holds `D-AC-117` at the six sizes with the
drawer open and closed, and reads the command whole and pressable at each.
Resumed, the row goes, the selection and its drawer stay, and the region
has the box it had. Four planted faults are
all caught: a row with the padding it lost, a command on a line of its
own, and a paused row and a failed load's row that are cut short.

**Checks**, all on the built tree (runs `ws11a-*`): `make lint` for
`types`, `frontend` and `frontend-boundary`; `make source-check
CHECK=generated`; `make frontend-fallow-static`; the affected set of
`check`, 202 rows; and 29 rows by name, which are the 28 of section 8.15
with the new one. The two Network Analysis visual rows are among them and
their goldens are unchanged. All pass.

**Repeats.** `graph_drawing_saved_paused` and `graph_view_room`, ten of
ten each (`ws11a-stress`).

Not run: `make check` as a whole, the rows that `ci` alone holds for other
owners, and the measurement rows, since no code they time has changed.

**Landing.** Replayed onto `e207c46c3`. The main line had gained tables in
slide text, a change of the UI-review browser and a record of the report
builder's plan, which share only two generated files with this change. The checks listed above ran again
there, but for the repeats and the planted faults.

**Found and not built.**

- **After the analyst's own refresh the message stands twice**, above the
  drawing and in the list's report of the operation, each with a
  `Resume updates`. It did before this workstream. The recommended answer
  to Q-18 would have shown it once; the chosen one leaves it.
- **A temporal result adds its bucket row** to the same column. With the
  paused row and the drawer open at 768 by 640 nothing would be left for
  the region. Not measured; it is a state of WS-12.

### 8.17 WS-12 results

Started 2026-12-30 on the maintainer's "Do step 1, then stop: WS-12:
measure the Graph view's room in the states not measured yet". **Status:
measured on 2026-12-30.** Nothing in the product changed. Its browser row
was built in the worktree `nf-graph-ws1` on `7300d7950`, replayed onto
`de1142cb7`, and landed in the commit that adds this section, on the
maintainer's "Do step 1, then stop: Land WS-12 on main: the new browser
test and its record, no product change".

**What it found.** A saved temporal result does not meet `D-AC-117` in the
smallest window. At 768 by 640 with the contributor drawer open the
drawing has no block size and the result scrolls. With the updates of its
build paused as well the same holds at 768 by 720. Every other state
measured meets it.

**The regions' block sizes in px**, read by a probe in the browser at the
eight sizes of section 8.9, without and with the contributor drawer. The
first row gives section 8.9's figures again, to the pixel.

| Graph view (closed, open) | 1920 by 1080 | 1440 by 900 | 1366 by 768 | 1280 by 720 | 1024 by 720 | 1024 by 640 | 768 by 720 | 768 by 640 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| As section 8.9 measured it | 828, 828 | 648, 648 | 516, 516 | 468, 468 | 446, 446 | 366, 366 | 348, 308 | 268, 228 |
| Time buckets | 771, 771 | 591, 591 | 459, 459 | 411, 375 | 388, 328 | 308, 248 | 255, 153 | 175, 73 |
| Four tables | 828, 828 | 648, 648 | 516, 516 | 432, 432 | 410, 410 | 330, 330 | 348, 308 | 268, 228 |
| Seven tables, long scope, time buckets | 735, 735 | 555, 555 | 423, 423 | 375, 339 | 352, 292 | 272, 212 | 255, 153 | 175, 73 |
| The same, `Applied filters` opened | 652 | 472 | 340 | 292 | 270 | 190 | 172 | 92 |
| The seed notice (closed) | 787 | 607 | 475 | 405 | 405 | 325 | 279 | 199 |

| Saved result viewer (closed, open) | 1920 by 1080 | 1440 by 900 | 1366 by 768 | 1280 by 720 | 1024 by 720 | 1024 by 640 | 768 by 720 | 768 by 640 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Time buckets | 740, 740 | 560, 520 | 428, 388 | 380, 312 | 318, 241 | 238, 161 | 204, 66 | 124, 0 |
| Four tables | 780, 780 | 600, 600 | 468, 468 | 384, 384 | 362, 333 | 282, 253 | 312, 215 | 232, 135 |
| Seven tables, long scope, time buckets | 704, 704 | 524, 484 | 392, 352 | 344, 276 | 282, 205 | 202, 125 | 204, 66 | 124, 0 |
| Time buckets, updates paused (open) | 692 | 452 | 320 | 243 | 152 | 72 | 0 | 0 |

**Where it goes.**

- **The bucket row is the largest.** In the Graph view it is one line of
  32 px, and 113 at 768 with the drawer open. In the viewer, whose result
  column is 254 px wide there, it is 141: a line with one button and the
  bucket's number, three lines of the range and the counts, and a line
  with the other button.
- **The tabs' bar takes 100 px in that column**, with `Fit` alone on its
  third line.
- **The Graph view says one sentence more** of a temporal result, above
  the region: 25 px, and 43 at 768 with the drawer open.
- **Several tables cost 36 px once**, where the workspace's commands then
  take a line of their own: four tables at 1280 and 1024 wide, seven at
  every width from 1024 up. At 768 the commands always do.
- **A long scope costs nothing.** It is cut short in its row, and the
  aggregation after it stays whole.
- **The seed notice takes 41 px, and 69 at 768.** Its result came from an
  import whose facts wrap at 1280 as well, for 22 more.

**One premise of G-18 was wrong.** A result with a notice of its own never
stands above a drawing in the Graph view. "Graph sources changed" with
`Recompute graph`, and a query the client refuses, withdraw the result
first. The seed notice is the one notice that comes above a drawing there.
In the viewer it is the row of paused updates (section 8.16).

**What a merge would give**, measured by restyling the page in the probe
and not built. The changes are numbered as in Q-19.

| Saved, time buckets, drawer open | 1280 by 720 | 1024 by 640 | 768 by 720 | 768 by 640 |
| --- | --- | --- | --- | --- |
| As built | 312 | 161 | 66 | 0 |
| 1. `Fit` beside the tabs | 312 | 161 | 106 | 26 |
| 2. A compact bucket row | 355 | 207 | 115 | 35 |
| 1 and 2 | 355 | 207 | 155 | 75 |
| 1, 2 and 3 (no import facts) | 355 | 229 | 199 | 119 |
| 1 to 4 (nor the note on saved queries) | 355 | 229 | 227 | 147 |

| The same, with the updates paused | 1280 by 720 | 1024 by 640 | 768 by 720 | 768 by 640 |
| --- | --- | --- | --- | --- |
| As built | 243 | 72 | 0 | 0 |
| 1 and 2 | 286 | 118 | 26 | 0 |
| 1, 2 and 3 | 286 | 140 | 70 | 0 |
| 1 to 4 | 286 | 140 | 98 | 18 |

The estimate of section 8.16 was wrong. `Fit` beside the tabs gives 40 px
in the viewer's column at 768 wide, not 22. In the Graph view it gives 12.
With all four changes 18 px are left in the worst state measured. The seed
notice above that state would take more than those, by sum.

**What was built.** Two checks, and no change of the product.

- The browser row `graph_view_room_states`: four tables, three of them
  with names as long as a name may be, all in the applied scope; then the
  same by the hour. It holds `D-AC-117` in the Graph view and in the
  viewer, with the drawer closed and open, at the six supported sizes. The
  one state that does not meet it, the viewer's temporal result beside the
  drawer at 768 by 640, is left out with its reason in the row, and joins
  it with the merge.
- The entry row that reaches the seed notice now also holds `D-AC-117`
  under it, with the drawer open, at 1280 by 720 and at 768 by 640.

The room helper takes a word for a strip of tables that may scroll. It
still finds a name cut short there.

**Proof.** Four planted faults, all caught: a least size of 6rem for the
Graph view's region, one of 5rem for the viewer's, table names cut at
24rem, and a taller seed notice. The first three pass the older
`graph_view_room`.

**Checks**, all on the built tree (runs `ws12a-*`): `make lint` for
`types`, `frontend` and `frontend-boundary`; `make source-check
CHECK=generated`; `make frontend-fallow-static`; the affected set of
`check`, 30 rows; and the four rows that read the room. All pass.

**Repeats.** `graph_view_room_states` and the entry row, ten of ten each
(`ws12a-stress`).

Not run: `make check` as a whole, the rows that `ci` alone holds for other
owners, the measurement rows and the visual rows. No product file changed.

**Landing.** Replayed onto `de1142cb7`. The main line had gained one
record of the report builder's plan. The checks listed above ran again
there, but for the repeats and the planted faults.

**Found and not built.** G-22 and G-23 of section 5. The Graph view's
bucket row and its sentence on buckets also touch the panel's left edge,
where the bar between them is inset.

### 8.18 The merge of rows (WS-12, Q-19)

Started 2026-12-30 on the maintainer's "All four changes". **Status: built
and landed on 2026-12-30.** It was built in the worktree `nf-graph-ws1` on
`87d526943`, replayed onto `a1ef8c6ae`, and landed in the commit that adds
this section, on the maintainer's "Do step 1, then stop: Land the four
changes on main: one commit, replayed onto main's tip and rechecked".

**What changed.** The numbers are those of Q-19.

1. `Fit` stands beside the `Drawing` and `Lists` tabs, before what the bar
   says of the result, in both hosts. It still precedes the region in focus
   order.
2. Both hosts have one part for the steps through the buckets,
   `GraphBucketNavigation`. `Previous`, the bucket's number and `Next` are
   compact and hold one line. The range and the counts follow them where
   the line has room, and stand below in the metadata size otherwise. The
   commands keep their accessible names, `Previous bucket` and `Next
   bucket`.
3. The Graph view does not show the active table's import facts. The rows
   and the rejected view do.
4. The sentence on saved queries is gone, and with it the band's form for
   a note. For saved graphs the band is the view's own tablist, which
   keeps its place and its focus.

**The regions' block sizes in px**, read in the browser on the built tree,
without and with the contributor drawer.

| State (closed, open) | 1920 by 1080 | 1440 by 900 | 1366 by 768 | 1280 by 720 | 1024 by 720 | 1024 by 640 | 768 by 720 | 768 by 640 |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Graph view | 828, 828 | 648, 648 | 516, 516 | 468, 468 | 468, 468 | 388, 388 | 392, 364 | 312, 284 |
| Graph view, time buckets | 763, 763 | 583, 583 | 451, 451 | 403, 403 | 403, 381 | 323, 301 | 327, 242 | 247, 162 |
| Saved | 780, 780 | 600, 600 | 468, 468 | 420, 420 | 420, 392 | 340, 312 | 384, 327 | 304, 247 |
| Saved, time buckets | 740, 740 | 560, 560 | 428, 407 | 380, 359 | 380, 313 | 300, 233 | 323, 231 | 243, 151 |
| Saved, time buckets, updates paused (open) | 692 | 492 | 338 | 290 | 224 | 144 | 102 | 22 |

Every state measured now meets `D-AC-117`. The saved figures are up to 4 px
above section 8.17's estimates. The last figure meets the rule and is not a
drawing one can use: the paused message takes 121 px of that column.

At 1280 px wide and more, the Graph view with buckets has up to 8 px less
than before with the drawer closed. Its bucket row had no inset and now has
4 px above and below, so that the panel's edge does not cut the focus ring
of its commands. Its inline inset is the bar's, which also ends what section
8.17 found of the panel's left edge.

**Readings and choices**, any of which the maintainer may overturn.

- **Table 7-A.** It has the workspace contain the diagnostics summary and
  names no view. The rows and the rejected view hold it. The maintainer
  approved this reading with Q-19.
- **"Graph/table transitions MUST avoid layout jumps".** Where the facts
  take a second line, the views' row is now taller in the rows view than
  in the Graph view, and what is below it moves on the change. The tabs
  that make the change do not move. GD-5's record reads the sentence the
  same way for the query controls.
- **`Fit` under `Lists`.** It keeps its place, out of sight and out of
  reach. "Choosing a tab moves no surrounding control", and beside the
  tabs its absence would move what follows it. The bar shows a gap of its
  width there.

**Proof.** The browser row `graph_view_room_states` now holds `D-AC-117` in
the state it left out, and in the viewer with buckets and paused updates, at
the six supported sizes. Unit rows assert `Fit` beside the tabs and in its
place under `Lists`, and the Graph view without the import facts and with
the tablist alone for saved graphs. Five planted faults, all caught:

| Planted fault | Browser row | Unit rows |
| --- | --- | --- |
| `Fit` last in the viewer's bar | Fails | Fail |
| The bucket's commands at full size and with their full words | Fails | Pass |
| The import facts in the Graph view | Fails | Fail |
| The sentence on saved queries | Fails | Fail |
| `Fit` taken away under `Lists` | Not run | Fail |

**Checks**, on the built tree (runs `ws12b-*`): `make lint` for `types`,
`frontend` and `frontend-boundary`; `make source-check CHECK=generated`;
`make frontend-fallow-static`; the affected set of `check`, 202 rows with
the goldens in the tree; and the 47 browser and accessibility rows of
Network Flow. All pass.
`graph_view_room_states` passed ten of ten repeats (`ws12b-stress`).

**Golden refresh record**, as the maintenance guide requires.

- Trigger: "an adopted UI contract intentionally changed". `D-AC-117` did
  not hold (section 8.17), and the maintainer chose the change of the rows
  that makes it hold.
- Owner row: `module.networkflow.visual.capture_deterministic_claimed_network_analysis_a_47b1c2cce6`.
- Fixtures: `visual.fixture.claimed_network_analysis_workspace_states` and
  `visual.fixture.claimed_network_analysis_compact_workspace`.
- Goldens, under `apps/web/e2e/visual-goldens/` and each ending
  `-linux.png`: `network-flow-analysis-graph-contributors`,
  `-saved-graph-result`, `-compact-saved-graphs` and `-delete-dialog`,
  with their four lines of `tools/frontend_visual_golden_manifest.json`.
- Viewport, browser zoom, masks, scroll normalization and screenshot
  scope: unchanged.
- Review: each of the four was laid beside its old one. The import facts
  and the sentence are gone, what is below stands higher, and the gap for
  `Fit` stands after `Lists`. Nothing else differs. The refreshed files
  equal the reviewed captures pixel for pixel.
- **One golden was replaced and put back.** The refresh also replaced
  `workbook-more-views-menu-linux.png`, which no change here reaches. Its
  capture differed in 182 pixels along the menu's edges in that run
  alone. Both ordinary passes drew the committed golden exactly, and so
  failed that one row against the replaced file. The committed file and
  its manifest line were restored, and the row passes
  (`ws12b-moreviews-1`).
- Runs: `ws12b-vis1`, the two Network Flow rows before the refresh, which
  failed on those four captures only; `ws12b-visual-update`; and
  `ws12b-visual-pass-1` and `-2`, 59 of 60 rows each. The whole suite ran
  once more on the main line's tip, for the landing.

Not run: `make check` as a whole, the rows that `ci` alone holds for other
owners, and the measurement rows.

**Landing.** The main line had gained three commits. One of them,
`9695fe3e6`, replaces other goldens and shares one path with this change,
the golden manifest, on other lines. The checks listed above ran again on
the replayed commit, and the whole visual suite with them. The repeats and
the planted faults did not.

In that round two of the 202 affected rows failed first: the server's
readiness row and the packaged Recovery server's. Both started in the same
second beside another session's run and waited out their 15 seconds. On a
quiet host each passed five of five (`ws12b-ready-app`, `ws12b-ready-rec`),
no slower than before the main line's migration 64, and the affected set
ran again before the landing.

### 8.19 WS-14: the answer's size, handed over

Status: written on 2026-12-30 on `4e9135794`, and committed to `main` in
the commit that adds this section. Documents only; nothing is built, and
no test ran.

**Where it stands.** Section 21 of the
[cross-owner tracker](cross-owner-residual-gaps-tracker.md). No tracker
is the platform's own. That one settled the last rule that binds every
JSON route, the media type of a request body, and its section 15 already
received gaps from another plan as "received, not planned", which is the
form used here. Its owner has not been asked and has not accepted it.

**What it holds.** The figures of section 8.8, read again from the
records of six runs; what the code and the Core say today; the reason
the rule is not one route's; and the questions its owner would settle,
with no recommendation among the answers.

**What the reading added to Q-17.**

- The CSRF token, the usual target of the attack Q-17 describes, travels
  in a cookie, and no answer body was found that holds it. Other answers
  do carry a secret or a capability.
- The graph answer's contract has no token-like member. It holds values
  of imported traffic, which an outsider can influence.
- A proxy in front of the server may compress already. Core 04 §8.2
  allows the proxy and no sentence speaks of its compressing.

**Not measured.** What compressing would cost the server, a real network,
and any other route's answers.

### 8.20 WS-16 results

Started 2026-12-30 on the maintainer's "Do step 1, then stop: WS-16: the
proofs no run has reached, the first one in your own browser", in the
worktree `nf-graph-ws1` on `ce4faefff`. **Status: DONE on 2026-12-31. The
proofs found three faults in the drawing this plan built. The repairs are
built and landed on 2026-12-31**, replayed onto `99f88d6f1`, in the commit
that adds this section, on the maintainer's "Land the three screen repairs
on main". The first item ran the same day in the maintainer's browser.

**The three faults.** All were in how the drawing meets a screen whose
pixels are not one to a CSS pixel, which is most laptops' screens. No row
drew at another ratio.

1. *The selected vertex's ring closed on its vertex.* Design §13.1 gives
   the ring a gap of 2 CSS px. It was about 0.2 at two device pixels to a
   CSS pixel, and there was none at three. The library takes every size in
   CSS px but the ring's reach, which it takes in device pixels.
2. *A window moved to another screen drew the graph at the wrong scale.*
   The library gives its canvas new pixels only when the region's CSS size
   changes. Where only the ratio changed, the next picture had part of the
   graph at twice its size, or the whole shrunk into a corner. The surface
   now follows the ratio, has the canvas made again and gives the styles
   the new ratio.
3. *Every vertex was half a CSS px too small at two device pixels.* The
   conversion took the library's softened edge for one device pixel. It is
   one CSS px on every screen. Section 8.3 said the former, from a
   measurement at one pixel only.

At one device pixel to a CSS pixel every size is what it was, so no golden
changes.

**What changed.** `graphDrawingStyles.ts` (faults 1 and 3) and
`GraphDrawingSurface.tsx` (fault 2). Tests: a new row,
`module.networkflow.browser_stateful.graph_drawing_pixel_ratio`; a new row
`graph_drawing_superseded`; and the rows `graph_drawing_no_context` and
`graph_drawing_stopped` extended to the saved result viewer.

**Measured with the repair.** The new row moves a window from one device
pixel to two and back, and opens a drawing at two:

| Read, in CSS px | One device pixel | Two |
| --- | --- | --- |
| Diameters of the four vertices | 5.97, 21.48, 24.97, 27.97 | 5.99, 21.56, 24.97, 27.99 |
| The ring's gap and width | 2.03, 1.98 | 2.00, 2.00 |

The ring's outer edge stands 3.8 to 3.9 CSS px from the vertex at the
ratios 1, 1.25, 1.5, 2 and 3, read from a scratch page.

**The large graphs, from the press to the picture.** One run each, in the
measurement row's browser at 1440 by 900 with a temporary body, drawn in
software. The files have nine columns, not the 116 of the export-width
file of section 8.8.

| Graph | Rows | Import | Answer awaited and received | Layout | Press to finished picture | JavaScript heap |
| --- | --- | --- | --- | --- | --- | --- |
| The repository's Cisco example, 173 vertices and 875 edges | 1,200 | 2.8 s | 0.2 s | 0.02 s | 1.1 s | 26 MB |
| At the caps, one table | 400,000 | 14.9 s | 3.1 s | 2.1 s | 7.1 s | 64 MB |
| At the caps, a few vertices with most edges and flows | 395,101 | 16.6 s | 3.3 s | 2.2 s | 7.3 s | 64 MB |
| At the caps, four tables | 10,000 | 7.5 s, four files | 2.0 s | 2.1 s | 5.8 s | 66 MB |
| At the caps, after a time window | 15,000 | 2.0 s | 2.0 s | 2.1 s | 6.2 s | 64 MB |
| At the caps, three time buckets | 10,000 | 2.0 s | 2.0 s | 2.1 s, once for all | 5.1 s | 53 MB |

- A step to another bucket draws in 0.3 to 0.4 s, with no new layout.
- The graph with the time window was refused before it: 10,000 vertices
  passed the limit, the server answered 413, and the window brought it to
  the caps.
- The page's own thread was held for at most 0.16 s at a time by the
  product. The first picture took up to 1.0 s more in software, which the
  measurement waited out.

**What the pictures show (Q-9, form A).** In the Cisco example the busy
servers stand in the middle, the smaller groups at the side, and two heavy
flows to outside addresses stand out. At the caps the graph with a few
busy vertices reads far better than the regular one of section 8.8: the
hubs are told by size at the fitted view, and zoomed in, a hub's lines and
the heaviest flow are plain while the faint lines stay behind the labels.
The regular graph is still one disc (K-11). Nothing in them asks for
another width, size or opacity.

**Over the drawing's bound.** With the server's limits raised by
configuration, `Lists` is shown first, and `Drawing` states "This result
has 20,000 vertices and 40,000 edges. A drawing holds at most 5,000
vertices and 10,000 edges. Lists shows the whole result." No region is
made and no layout runs.

| Result | Answer | Awaited and received | JavaScript heap |
| --- | --- | --- | --- |
| 5,100 vertices, 10,200 edges | 28.9 MB | 2.1 s | 18 to 45 MB |
| 20,000 vertices, 40,000 edges | 113 MB | 8.0 s | 18 to 129 MB |

**What the graphics context holds at the caps (K-10).** The buffers and
textures the library asks for, summed while they live, and the canvas,
taken as two color buffers and one of depth. A browser may hold more.

| Window, device pixels to a CSS pixel | Library | Canvas | Together |
| --- | --- | --- | --- |
| 1440 by 900, one | 10 MB | 12 MB | 22 MB |
| 1440 by 900, two | 34 MB | 47 MB | 80 MB |
| 1920 by 1080, one | 16 MB | 20 MB | 36 MB |
| 1920 by 1080, two | 55 MB | 79 MB | 134 MB |

The graph itself is under 3 MB of each. The rest is the picture's pixels.

**Several graph queries at once.** The server's measurement row of section
8.8, over 400,000 rows of 116 columns, with a temporary addition. The
server had one processor (`GOMAXPROCS` 1).

| Queries at once | Each answered in | Server's peak memory |
| --- | --- | --- |
| 1 | 3.4 to 3.5 s | 0.6 GB |
| 2 | 6.8 to 6.9 s | 0.8 GB |
| 4 | 13.7 to 13.8 s | 1.4 GB |

Every answer was whole. The time grows with the number of queries, so on
one processor about eight at once would reach the route's 30 seconds; that
is a calculation and was not run.

**The saved result viewer and a superseded result.** The viewer states a
browser that cannot draw and shows its lists. It returns from a lost
context by each of the three ways, with its selection and its drawer. A
selection made in the drawing of a table deleted since is refused: the
drawing and drawer go, the graph is stale, and `Recompute graph` draws the
tables that are left with nothing selected.

**What the tests are worth.** Seven faults were planted, each proven in the
file before its run counted.

| Planted fault | Row that failed |
| --- | --- |
| The ring's reach not scaled | `pixel_ratio` |
| The vertex's softened edge scaled | `pixel_ratio` |
| The ratio not followed | `pixel_ratio` |
| Followed, but only its first change | `pixel_ratio` |
| Followed, the canvas not made again | `pixel_ratio` |
| Followed, the styles not given the ratio | `pixel_ratio` |
| The viewer told that all is well, and a stale graph kept | `no_context`, `stopped` and `superseded` |

The row's first form passed and proved nothing. A Playwright screenshot
puts the page back to its context's own ratio, so it read the same picture
twice, equal to the last digit. The reader now captures through the
session that changed the ratio, and the row asserts the ratio after each
reading. Its second form missed the fourth fault, because it opened a new
drawing between the two moves.

**Checks.** On the final tree, in the worktree.

| Check | Result |
| --- | --- |
| `make format`; `make lint` with `CHECK=types`, `frontend` and `frontend-boundary`; `make source-check` with `CHECK=generated`, `schema` and `catalog`; `make frontend-fallow-static` | Pass |
| `make test-slice AFFECTED=check` over the eight paths | 143 rows pass (run `ws16-affected-230703`) |
| The Network Flow browser and visual rows, by `ROWS=` | 52 pass: 35 in `ws16-nfrest-230929`, two of them visual, and the 17 of the drawing in `ws16-nfdraw-231119`. No golden changed |
| 13 rows of the drawing at two device pixels to a CSS pixel, by a temporary line in the spec file | 13 pass (run `ws16-dpr2-final-231258`). Four passed before the repairs, and 11 with faults 1 and 2 repaired |
| The four new or extended rows, `make test-stress` with `REPEAT=10 LOAD=none` | 10 of 10 repeats pass (run `ws16-stress-231516`) |

Not run by WS-16: `make check`, the whole visual suite, the measurement
rows on the final tree, and the rows that only `ci` selects for other
owners. The landing ran the visual suite, and WS-V2 the rest (section
8.21).

**Found and not built.**

- G-24 of section 5: a graph refused for its size names an error code and
  not what to do.
- An import that fills the database is reported as a failed validation,
  "Import apply failed. Sending the same request again will not work."
  The browser tests' database holds 512 MB, and 400,000 rows did not fit;
  the same file went in once it held 3 GB. The cause is taken from that
  contrast and not from PostgreSQL's log. It is the Imports owner's.

**The first item: an accelerated browser.** Run by the maintainer on
2026-12-31 in their own Chrome 159, which drew through Intel graphics and
Direct3D 11, at one device pixel to a CSS pixel and a region of 1,486 by
575. The page is a scratch page. It shows the product's own drawing
component, with WS-16's repairs, and two made-up graphs at the caps: one
with its edges spread evenly and one with a few busy vertices. It moves,
zooms and selects by itself. One run.

| Figure at the caps | Even graph | Uneven graph |
| --- | --- | --- |
| Layout, before the first picture | 3.3 s | 2.3 s |
| Dragging without a pause | 59 pictures a second | 57 |
| Zooming without a pause | 58 pictures a second | 60 |
| One picture of a drag, waited for | 17 ms | 22 ms |
| One picture of a zoom, waited for | 19 ms | 29 ms |
| Press to the selected vertex's name | 9 to 47 ms | 10 to 24 ms |
| Press to the last picture of a selection, each waited for | 73 ms: 39, 25 and 1 | 130 ms: 61, 50 and 2 |

- The browser itself draws 60 pictures a second, so moving and zooming
  keep up with it. What an analyst waits for is the layout, which runs
  once per graph and does not use the graphics device.
- **WS-15 is not worth doing.** Leaving out every picture of a selection
  but the first would save 26 ms in one graph and 52 ms in the other. The
  maintainer was offered to have WS-15 decided from these figures, and
  sent them. A browser without acceleration still takes about a second.
- The uneven graph drew 78 pictures in the 2.4 s after it opened, where
  the even one drew two. The same page in this host's browser draws two
  with no mouse or a still one, and 23 with a mouse moving over the
  drawing. So a moving mouse accounts for it, though the run does not say
  whether there was one. The figures above are taken after the drawing had
  come to rest.
- Not measured: a screen of a higher density or a larger window, which
  have more pixels to fill, other graphics hardware, and the whole product
  around the drawing.

**Not proven.** A real change of screen: the row and the scratch pages
change the ratio by the browser's emulation. A capture larger than the
Cisco example from a real network. More than four queries at once.

### 8.21 WS-V2 results

The maintainer's instruction was "Once it lands, continue the plan with
WS-V2", given on 2026-12-31 while WS-16's repairs were being landed.
**Status: DONE on 2026-12-31.** No product file changed.

**What was validated.** The main line's `97801d69c`, in the worktree
`nf-graph-ws1` with nothing uncommitted. It was the main line's tip from
the first run to the last. The work since WS-V is eight commits that
change more than documents: `58c803239`, `357127ae1`, `c8f310699`,
`a3bf3fe90`, `8b60aabac`, `87d526943`, `4e9135794` and `97801d69c`.
Together they change 67 such paths. WS-15 is not among them.

**Sizing.** `make test-affected` over the 67 paths: 1,095 rows of `check`
and 1,836 of `ci`. Of the 741 that only `ci` holds, 633 are browser rows,
most of them other owners', which the work reaches through the shared web
build.

| Run | Result |
| --- | --- |
| `make test-slice SUITE=beyond-check` (`wsv2-beyond`) | 810 of 810 rows pass, in 34 minutes. It holds 715 of the 741 |
| `make test-slice AFFECTED=check` over the 67 paths, beside it (`wsv2-affected`) | 1,095 of 1,095 rows pass, in 23 minutes |
| The other 26 rows, one slice per owner, `harness.browser` last (`wsv2-left-*`, seven owners) | 26 pass |
| `make browser-e2e SUITE=visual` with the probe below (`wsv2-probe`) | 60 of 60 rows pass |
| `make check` (`wsv2-check`), on the clean tree | Pass: 2,138 rows, in 194 s, 253 units from the cache |
| The six measurement rows of Network Flow and the server's graph query row, alone and in turn (`wsv2-m-*`) | 7 pass |
| `make go-gosec-audit`, and `make test-slice OPERATION=harness.release_inventory_artifacts` | Pass |

Nothing failed, and nothing was run a second time.

**Strict comparison of the goldens.** The probe of section 8.10, fitted to
the helper as it is now and removed after the run, with the file's digest
what it was before. All 279 captures were compared with their goldens.

- 227 are pixel for pixel the captures, where WS-V found 169 of 275.
- 48 differ nowhere by more than 12 of 255 levels.
- Four differ by more, each in one to three pixels:
  `incident-create-pending`, `contextual-decision-authoring`,
  `linked-note-authoring`, and one of this plan's,
  `network-flow-analysis-saved-graph-result`.
- The other nine Network Analysis goldens are pixel for pixel the
  captures.
- The one of this plan holds a faint red speck of two pixels on empty
  ground, right of "Graph built.". The capture is clean there. It looks
  like the remnant of a repaint, caught when the golden was taken (section
  8.18); its cause was not looked into. The golden was not replaced: the
  product is right, and the comparison passes.

**The measurements.** One run each, beside the earlier figures.

| Figure | First measured (section 8.8) | Now |
| --- | --- | --- |
| A graph of 400,000 rows, asked of the server | 5.5 to 5.7 s | 3.4 to 3.9 s |
| The same with example row references | 6.9 s, 1.6 GB at the peak | 5.0 s, 0.8 GB |
| Press to the finished drawing at the caps | 5.9 s | 6.4 s |
| The same for a saved result | 8.5 s | 8.8 s |
| One drag step | 276 ms | 341 ms |
| One wheel step | 806 ms | 1,204 ms |
| Press to the selection drawn | 1,238 ms, five pictures | 1,069 ms, four |

The server is faster since WS-13. The drawing's steps cost more than in
section 8.8 because its region is taller since WS-7, and software pays by
the pixel. Neither is slower than the runs since then: 354 to 398 ms for a
drag step and 1,014 to 1,372 ms for a wheel step (sections 8.13 and 8.14).

**Not run, and why.**

- `make ci` as one command: each of its rows that the work reaches ran as
  above, and the maintainer limits that command.
- The operation `harness.deployable_shape`. Only `make ci` and
  `make package-release` run it.
- `make release-check`. Another session ran it on `4e9135794`, which holds
  all of this work but WS-16's repairs, and it passed (cross-owner
  tracker).
- The planted faults of each workstream again. Each is recorded with its
  workstream.

**What the plan leaves open.** At the time of this validation, WS-16's
first item and WS-15, which waited for it. Both were settled later the
same day (section 8.20). G-20 to G-24 of section 5 are found and not
built. Section 21 of the
cross-owner tracker, the size of a large graph answer, which waits for the
platform's owner. The readings listed under "Open" at the head of this
document.

### 8.22 Remediation plan for G-20 to G-26

Written on 2026-12-31 on `4c8916738`, at the maintainer's request to
"Create a complete remediation plan for the identified specification and
implementation gaps", which named G-20 to G-24. **Status: WS-17 and WS-18
are done, so the text is adopted. Section 8 says what is built since.** Planning added G-25 and G-26, and
WS-17 added G-27. What WS-17 measured has been written into this section.

The register entries of section 5 hold, for each gap, the remediation, the
area, the rationale, the long-term benefit, the compatibility and
migration, the risk if left and what proves it done. Section 6 holds the
three decisions, Q-20 to Q-22, and sections 7.9 to 7.12 the adopted text.
This section holds the order of work.

**What was read, and what was run.** Read: the composers, the judge and
the read loop of `internal/modules/networkflow`; the public error's way
from a failure to the browser's text; the query band, the table strip and
the three `details` forms; the arrowhead in the published build of Sigma
4.1.4; NF-REQ-138, NF-REQ-172, Tables 1-A, 20-A and 21-B1, Core
REQ-01-229, and Design §8.5, §10.8, §12.6 and §13.1; and the frozen
fixtures' expected answers. Run: one scratch test of the row composer, by
an overlay that wrote nothing to the tree. It gave:

| Rows of one selection | One order | Another order |
| --- | --- | --- |
| One edge whose byte sum has 6 digits, limit 1 | `actual` 2 | `actual` 6 |
| Past the vertex and the edge limit | `edge_limit_exceeded` | `vertex_limit_exceeded` |
| Past the row and the vertex limit | `contributing_row_limit_exceeded` | `vertex_limit_exceeded` |

Not run while planning: anything in a browser. WS-17 has since run what
was only read, G-26 and the cause of G-21 (section 8.23).

WS-19 and WS-20 are server work, which section 1 leaves out of the drawing.
The request for this plan takes them in; each still starts on the
maintainer's word.

**Where each change belongs.**

| Gap | Specification | Implementation | Tests | Documents and data |
| --- | --- | --- | --- | --- |
| G-20 The limit named | GD-9, NLSpec minor | Server: one composer, one judge | Order-independence, both ways of aggregating | 2 fixtures frozen again |
| G-21 The arrowhead | None; Design has the rule | Browser: a head of the drawing's own | Presses about a head | None |
| G-22 The table's tab | GD-12, Design minor | Browser: the strip uses the shared tablist | Geometry after an import, a choice, a resize | None |
| G-23 Applied filters | GD-11, Design minor | Browser: one popover part | Geometry of four lists | None |
| G-24 Words of a failure | GD-10, Design minor | Browser: one module of words, commands by action | Every code has words; the first and a later refusal | The design projection gains a family |
| G-25 Server's error text | None of its own; GD-9's version class | Server: one table of texts | Every code's text is not the code | 11 fixtures frozen again, 2 of them G-20's |
| G-26 Escape | GD-11 | With G-23 | Escape and focus on four lists | None |
| G-27 The loop with an arrowhead | None; Design has the rule | Browser: a loop path of the drawing's own | Loops at both ends of width and size | None |

**Order.**

| Workstream | Gaps | Depends on | May run beside |
| --- | --- | --- | --- |
| WS-17 Baseline and probes | All | The maintainer's word to start | Nothing; its runs are timed |
| WS-18 Specification units | G-20, G-22 to G-26 | WS-17's figures; Q-20 to Q-22; each unit by name | WS-24 |
| WS-19 One judge of a graph's limits | G-20 | GD-9 | WS-21 to WS-24 |
| WS-20 The server's error texts | G-25 | WS-19, whose fixtures it shares; Q-22 | WS-21 to WS-24 |
| WS-21 Words and commands of a refusal | G-24 | GD-10 | WS-19, WS-20, WS-24 |
| WS-22 One popover part | G-23, G-26 | GD-11; WS-21, whose files it shares | WS-19, WS-20, WS-24 |
| WS-23 The active tab in view | G-22 | GD-12; WS-21, whose file it shares | WS-19, WS-20, WS-24 |
| WS-24 The arrowhead's hit area and the loop's reach | G-21, G-27 | Q-21 for G-21; nothing for G-27 | All but WS-17 |
| WS-V3 Closing validation and handoff | All | Every one above that is built | Nothing |

A unit that is not adopted stops its own workstreams and no other. "May run
beside" means that no file is shared; one session still builds one
workstream at a time. Each workstream is its own commit and its own
landing, on the maintainer's word, but for WS-19 and WS-20, which land
together because they freeze two fixtures in common.

**WS-17. Baseline and probes.** Done on 2026-12-31 (section 8.23). No
product file changed.

1. Read this section's line of files again on the main line's tip.
2. Measure how long a refused graph takes over 400,000 rows on today's
   build, with an excess of vertices met early, and what a read to the end
   costs without composing. These two bracket forms A and B of Q-20.
3. Run in a browser what was only read: Escape on the four lists, with the
   query controls open and closed; and the drawing with a head of its own,
   in scratch, at the presses of G-21.
4. Write the failing checks: the table of row orders for G-20, the refused
   first graph for G-24, and the geometry of the four lists for G-23. They
   stay in scratch, because a failing row cannot land.

- Risk: a probe disproves a cause. Then its gap's remediation is written
  again before its unit is offered.
- Exit: each gap has a check that fails on today's build for the stated
  cause; Q-20 has its figures; and section 7 is corrected where the probes
  ask for it.

**WS-18. Specification units.** Documents only.

1. Put Q-20 to Q-22 and the four units to the maintainer.
2. Apply what is adopted: the quotes checked again, one minor version of
   the NLSpec for GD-9, one of Design for the others adopted with it, and
   the Appendix J record and ledger row.

- Risk: another session's pending text in Design or Appendix J. Section 2's
  recheck, and a commit that leaves that text out, handle it.
- Exit: `make lint-markdown` passes; each adopted block is in its document
  word for word; nothing else in it changed.
- **Done on 2026-12-31.** The maintainer answered Q-20 to Q-22, each with
  form A, and adopted the four units by name. The recheck before that
  corrected three of them, as sections 7.9 to 7.11 say. A script took the
  words from section 7, compared them with the words the questions showed,
  and undid each change in the written documents, which gave back the text
  of `7bf39ad5e`. The adopted text reaches the main line with the commit
  that adds this line. Until WS-21, Design's table of error families holds
  a row that the design projection lacks.

**WS-19. One judge of a graph's limits.** `graph.go`, `graph_temporal.go`,
`graph_source_composer.go`, their tests, and the three fixtures.

1. Characterize: accepted graphs in both ways of aggregating are the same
   to the byte over shuffled rows, wherever the text makes them so.
2. Merge the two composers into one with an optional bucket. No behavior
   changes, no fixture changes. Checkpoint: the module's own rows.
3. Take the result's limits out of the row composer. It counts rows and
   stops the read at their limit; it adds no vertex or edge past the limit
   plus one, and composes nothing more once the vertices are over. The
   ordered judge decides after the read, and nothing else does.
4. Turn the tests that expect a refusal from a single row into tests of
   the whole composition, and add the row orders of WS-17.
5. Work out the three fixtures' new answers by hand from their rows, then
   freeze them. Only `visited_rows` is expected to change.
6. Measure WS-17's two cases again.

- Risk: a refused graph takes longer. WS-17's prototype refused for
  vertices after 0.8 s and for edges after 1.6 to 1.8 s (section 8.23).
  Bound: 2.5 s for either at 400,000 rows on this host, and no longer than
  an accepted graph for a refusal by digits, whose sums need every row.
- Risk: memory. The counts stay held to the limit plus one.
- Exit: G-20's criteria; the time bound holds; the saved graph's build and
  an import's preparation, which compose by the same code, pass their rows.

**WS-20. The server's error texts.** The three files of G-25, a conformance
test and the fixtures. (Built also in the platform's binding: section 8.26.)

1. One table of sentences by failure kind, read by the one constructor. The
   text parameter and the fallback to the code go.
2. A conformance test over the registry's 31 route codes.
3. Freeze the fixtures together with WS-19's. A script strips `message` and
   `visited_rows` from the old and the new files and finds them equal.

- Risk: a client in the tree that reads the text. A search of the client's
  tests for a text that is a code found none; the build repeats it over
  the whole tree.
- Exit: G-25's criteria, and the import and browser helpers that pin a
  fixture's revision are up to date.

**WS-21. Words and commands of a refusal.** Under
`apps/web/src/networkFlow/`: `networkFlowErrors.ts`, a new module of
words, and what shows a failure today, which is
`useNetworkFlowQueryAuthoring.ts`, `NetworkFlowQueryControls.tsx`,
`NetworkFlowExplorationPanel.tsx`, `NetworkAnalysisWorkspace.tsx`,
`NetworkFlowSemanticGrid.tsx`, `NetworkFlowMappingPanel.tsx`,
`NetworkFlowSavedGraphPanel.tsx`, `savedGraphOperation.ts` and
`NetworkFlowTableController.ts`. Then
`contracts/design/presentation.v2.json`, its schema and its generator.

1. The request error carries `limit_key`, `limit`, `actual` and `phase` as
   one typed value, or none.
2. The module of words: a record over the generated route codes and those
   the browser makes itself, with the reason and the limit filled in. The
   codes of an import that the mapping panel shows join it.
3. Every place above reads its text there, and the server's text is no
   longer carried into the browser's error. One place, the band, states a
   refusal in full. The status strip names it in short.
4. Commands by `retry_action`. The band is told whether an earlier query
   is applied. Of the five codes that declare `reduce_scope_or_limits`, the
   two that count tables and saved graphs name a way only where the active
   ones are the limit: nothing lowers the number retained (GD-10).
5. The family of GD-10 in the design projection, by `make generate`.

- Risk: words that change under tests which quote them. No browser row
  quotes a code today; unit tests may.
- Exit: G-24's criteria, with `D-AC-121` held by a browser row that is
  refused for real by a lowered limit, and `make lint` with
  `CHECK=frontend-boundary` for any new selector.

**WS-22. One popover part.** `NetworkFlowQueryControls.tsx`,
`NetworkFlowControls.tsx`, `NetworkFlowSemanticGrid.tsx` and the new part.

1. The part: a control, a surface placed from it, Escape and focus return.
   The workbook's filter, sort and column controls open such surfaces with
   the browser's own `popover`; read them first and take what fits.
2. The four lists use it. The three ways of being placed go, with their
   rules.

- Risk: a part made general for users it does not have. It stays in the
  Network Flow folder, with four uses and no option that only one needs.
  The workbook's controls are left as they are (section 10).
- Exit: G-23's and G-26's criteria, `D-AC-122` held by a browser row, and
  the closed row's goldens unchanged.

**WS-23. The active tab in view.** `NetworkFlowViewTabs.tsx` and
`NetworkAnalysisWorkspace.tsx`.

1. The strip of tables becomes a use of `ViewTabs`. No behavior changes.
   Checkpoint: the workspace's own unit rows.
2. `ViewTabs` keeps its chosen tab in view when the choice, the tabs or
   the strip's size changes, by scrolling the strip alone.

- Risk: a scroll that also moves the page or the view, or that fights the
  analyst's. The row checks both.
- Exit: G-22's criteria, with `D-AC-123` held by a browser row with seven
  tables.

**WS-24. The arrowhead's hit area and the loop's reach.** A new module in
`apps/web/src/networkFlow/graphDrawing/`, `GraphDrawingSurface.tsx`, where
the library's head is asked for now, and `graphDrawingStyles.ts`. The loop
comes first: it needs no decision, it is the larger fault, and the head's
presses on a looped line need a loop that is drawn.

1. The reach of a loop, from its line's width and its vertex's size, held
   by a browser row on loops at both ends of each. Then the two cases WS-17
   did not try: several loops at one vertex, which the library spaces
   itself only while it also sets their reach, and a loop at the edge of a
   fitted drawing.
2. The head, with its picked distance taken from the pointer's true
   distance to the axis. Its painted distance stays the library's.
3. The presses of G-21 as a browser row, on a straight, a curved and a
   looped line.

- Risk: a release of the library renames what the head reads. The shader
  then fails to compile, which the drawing's rows show at once.
- Exit: G-27's and G-21's criteria, and the drawing's goldens the same to
  the pixel, since none of them holds a loop.

**WS-V3. Closing validation and handoff.**

1. The rows the changes reach, by owner, those of `ci` alone included;
   then one `make check`; then the measurement rows of the graph alone,
   one at a time.
2. The whole visual suite, since the band and the strip stand in many
   captures.
3. Handoff: this section's results, the module guides of
   `apps/web/src/networkFlow` and `internal/modules/networkflow`, the open
   list at the head, and the main checkout proven clean of this plan's
   files.

- Exit: every "Passes when" of G-20 to G-27 is quoted with the row that
  holds it, and what did not run is named.

**Rules while it is built.**

- Section 2 governs. In short: work in a worktree; public Make targets; the
  smallest rows that cover a change; no generated file by hand; nothing
  lands or is pushed without the maintainer's word.
- A step marked "no behavior changes" is proven before the next begins, so
  that a failure has one possible cause.
- Each new check is proven by a planted fault, shown to be in the file
  before its run counts. New browser rows pass ten repeats.
- A frozen fixture's new answer is worked out from its source before the
  product's answer is looked at.

**What can drift.** The Network Flow error answer: its text (G-25), and for
a graph over two limits its reason and figure (G-20). Its status, code,
members and retry action do not. The design projection gains one family.
Routes, schemas, stored state, digests, telemetry's names, saved graphs'
identities and the Extensions contract do not change, and no migration is
needed.

**The framework's criteria** (`RF-AC-001` to `010`). One module is the
target, Network Flow with its browser part. The files read are named above, by workstream. Left to read are the
workbook's three popover controls (WS-22), the generator and schema of the
design projection (WS-21) and the tool that freezes a fixture (WS-19). What can drift is listed. Steps
that keep behavior are apart from those that change it, in WS-19 and
WS-23. The characterization needed is WS-17's and WS-19's first step.
Entry gates and checkpoints are the "Depends on" and "Exit" of each
workstream. No module boundary moves: the words, the popover and the head
stay in Network Flow's folders. No generated file is edited by hand, and
no workstream's name reaches the product.

**To take it up.** Nothing is left: WS-17 to WS-24 and WS-V3 are done. What
stays open is listed at the head.

### 8.23 WS-17 results

Run on 2026-12-31 on `4c8916738`, at the maintainer's "Start WS-17".
**Status: DONE. No product or test file is changed.** The scratch edits to
two server files, one measurement test and one browser test were taken back
and proven by digest. Main had not moved in any file the plan names.

**A refused graph over 400,000 rows.** The measurement of section 8.8, one
import and one server process with one processor, with the limits lowered to
2,500 vertices or 5,000 edges, each kind asked three times in turn on an
otherwise quiet host. "Form A" is a prototype: it goes on reading, adds
nothing past the limit, and lets the ordered judge refuse.

| Request | Rows read | Answered after | Greatest memory |
| --- | --- | --- | --- |
| Too many vertices, today | 4,901 | 0.61 to 0.66 s | 163 MB |
| Too many vertices, form A | 400,000 | 0.84 to 0.86 s | 184 MB |
| Too many edges, today | 5,001 | 0.59 to 0.61 s | 132 MB |
| Too many edges, form A | 400,000 | 1.61 to 1.81 s | 194 MB |
| An accepted graph | 400,000 | 3.69 to 4.23 s | 612 MB |

The early stop saves little because the first row comes only after about
0.4 s, when the database has sorted every row. Not measured: a refusal by
digits in form A. It needs every sum, so its read takes about the 1.8 to
2.1 s of an accepted graph's.

**The four lists.** The real application at 1440 by 900, 1280 by 720, 1024
by 640 and 768 by 640.

| List | What opening it moves | Escape |
| --- | --- | --- |
| `Applied filters`, Graph view | The drawing, by 20 px with no filter and 69 px with a time window | The list stays open |
| `Applied filters`, Rows view | The grid, by 20 or 21 px with no filter and 69 px with a time window, 97 px at 768 by 640 | The list stays open |
| `Applied diagnostic filters` | The band about it, by 48 px at 1280 by 720 | The list stays open |
| `Advanced field filters` | Nothing | Alone, the list stays open. Inside open query controls, the controls close and the list stays open in them |
| `Columns` | Nothing | The list stays open |

**A refused first graph.** 2,600 flows between 5,200 addresses, refused by
the real server at the default 5,000. The page says "Query failed. The last
successful query remains applied.", `network_flow_graph_limit_exceeded
(vertex limit exceeded).` and, in the status strip, `Error:
network_flow_graph_limit_exceeded`. It offers `Query controls` and `Retry
graph`. The answer carries the limit, the count, the key, the phase and
`reduce_scope_or_limits`, so the browser has all that G-24 needs.

**The active tab.** At 1280 by 720 with four tables of long names the new
table's tab is whole. With the fifth, 261 of its 315 px lie outside the
strip, which stays at its start.

**The arrowhead.** The product's drawing component in scratch, four layouts
of nine lines and a loop each, every pixel of the lookup picture against the painted
lines.

| Head | Lines that answer past 5.2 px | Farthest, 6 px lines | Channels of the picture that differ |
| --- | --- | --- | --- |
| The library's | 36 of 36 | 7.1 to 7.6 px | |
| The drawing's own | 5 of 36, by one or two pixels each | 4.2 to 5.1 px | 0 of 3,042,624 in each layout |

The lone pixels that were looked at, on two of the five lines, lie 1 px
from a vertex at the arrow's tip. A press there is the vertex's in the
product, by GD-6.

**The loop (G-27).** The real application, given a chain with two addresses
that also talk to themselves, says "4 vertices · 6 edges" and draws neither
of those two lines. In scratch, loops of five widths, 1.8 to 6 px, were all
missing with an arrowhead and all drawn without one. Of seven others, one
was partly drawn, a thin line on a large vertex. With the reach of G-27 all
seven were drawn and answered. WS-0's proof saw a loop (section 8.2), in a
page whose sizes were not the product's.

**A failing check for each gap.** Each fails today for its stated cause.

| Gap | Check | Fails today |
| --- | --- | --- |
| G-20 | Every order of three rows, for three pairs of limits | 8 of 18 orders |
| G-21 | Reach of every line's lookup area | All 36 lines |
| G-22 | The new table's tab is whole in the strip | At the fifth table |
| G-23 | A box beside each list keeps its height | The three applied lists |
| G-24 | No code, the limit's value, a way under it, no earlier query, no `Retry graph` | All five |
| G-25 | Each route code's text holds no underscore | 31 of 31 codes |
| G-26 | Escape closes the list alone and focus is on its control | All four lists |
| G-27 | Every loop is drawn whole | 7 of 7 loops |

The checks stay outside the repository, because a failing row cannot land.
Each workstream writes its own from the criteria of its gap. A copy is kept
with this session's scripts, which a restart does not remove.

**What this changes in the plan.** No cause is disproven, and none of the
results asks for other words in sections 7.9 to 7.12. (WS-18's recheck
against the adopted text then corrected three of the units.) Form A of Q-20 costs less than was
feared, so K-13 and WS-19's bound are tighter. G-21's head reads two names
of the library and not one. WS-24 takes in G-27, whose loop comes first and
needs no decision.

**What ran.** `make test-slice` with `OWNER=module.imports` for the
measurement row, passed once with the scratch requests in it. The same with
`OWNER=module.networkflow` for browser rows that carried the probes and the
checks, which end in a failure by design; one more run ended before any
test, on a scratch file that did not parse. Two scratch Go tests by an
overlay. The scratch page's Playwright cases. Not run: `make check` and
every other row, since no product file changed.

### 8.24 WS-24 results

Started 2026-12-31 on the maintainer's "Do step 2, then stop: WS-24: draw a
line from an address to itself whole, and our own arrowhead". **Status:
DONE on 2026-12-31.** Built in the worktree `nf-graph-ws1` on `038b265b2`,
replayed onto `79cee451b`, and landed in the commit that adds this section,
on the maintainer's "Do step 1, then stop: Land WS-24 on main: one commit,
replayed onto main's tip and rechecked".

**The plan's remedy for the loop was replaced.** G-27 proposed a reach for
the library's own loop, a multiple of the vertex's size chosen for each
line. That multiple is of the size the vertex is *drawn* at, which a
selection elsewhere shrinks to its least, so the loop of a muted vertex
would shrink with it and be lost again. The drawing now has a loop path of
its own, which reaches a length in CSS px that no state changes.

**What changed.**

- `graphDrawingLineShapes.ts`, new: the arrowhead, the loop's path, and
  where the loops of one vertex lie. It is the one file that names the
  library's shader.
- `GraphDrawingSurface.tsx` hands both shapes to the library and places the
  loops. A selected loop counts as in view while the segment from its
  vertex to its far point is, where only its vertex counted before.
- `graphDrawingStyles.ts` gives a line its loop.

**The arrowhead (G-21).** The library's shape with one change, in the
lookup picture alone: the distance to the head's side is taken from the
pointer's distance to the line's axis. On four layouts of ten lines the
painted picture is the same in all 3,042,624 channels. With the library's
head all 40 lines answered more than 5.2 px out, by up to 8.0. With the
drawing's own, 5 did, by one or two pixels each, all of them 1 px from a
vertex, which answers first in the product.

**The loop (G-27).** Design §13.1 says only that such a line "is a loop at
that vertex". The rest is this build's choice:

- It reaches 11 widths of its line beyond the vertex's edge, for the width
  it has when selected, so selecting it does not move it. The library
  straightens a line where its head takes too much of it, by hand
  arithmetic from 10.5 widths down for the widest opening used. In the
  layouts tried, loops were still whole at 8 widths and lost at 6, so 11
  has a margin.
- It stands above or below its vertex, whichever is towards the drawing's
  middle, so it stays inside the fitted view. From there it turns towards
  the middle's side, by 50 degrees at most, to where it lies farthest from
  the vertex's other lines, and stops short of the vertex's label. The
  first build had no such turn. Its loops often lay on the vertex's other
  lines, which mostly run towards the middle too.
- Loops that share a vertex are narrower and lie 50 degrees apart. There
  can be three, one for each kind of direction. Two have room to turn by 10
  degrees and three have none, so these can still lie over another line. A
  third can also reach the label.

**Proof.** New browser row `graph_drawing_loops`. It imports three
addresses that also talk to themselves, one of them in two kinds of
direction. It finds every line by what the pointer raises, and holds that
there are seven, that each loop closes about bare ground inside the view,
and that the two at one address do not meet again beyond it. Beside every
arrowhead that lies clear it asks for an answer at 1 to 2 px and for none
at 5 to 6 px, on both sides and at three places. It then selects the
thinnest loop, whose arrowhead grows the most, and holds that it is still
whole. Last it selects a thick one and drags the view until the loop's
vertex has left it, where the loop still counts as in view, and then until
the loop has left it too. New unit checks hold where loops lie, and that no
state changes a loop's reach.

The row's bounds are not quite those of G-21, which names 3 px and 5 px.
The answer at 3 px fails on one side of some lines, by G-28.

The straight, the curved and the looped line of G-21 are all in the row's
data, and which heads lie clear differs by layout: at least three places
beside a loop's head and one beside another's are required.

Faults planted, each caught. By the browser row, on the scratch page with
the product's own component, in every layout tried: the library's head, the
library's loop, a reach of 6 widths, a reach without the selected width, a
loop on the side away from the middle, loops at one vertex 8 degrees apart,
and a view test that looks at the vertex alone. By the unit checks: no turn,
a turn as far as the label, and a reach in the wrong size.

The row's own faults, repaired while it was built. Twice it failed on a
drawing that was right: the open drawer casts its shadow over the last 50 px
or so of the drawing, so no color is read there now, and on a screen of
twice the pixels an arrow's tip can be read only to 2.25 px from its vertex.
And its count of enclosed ground could begin under a label, which let one
planted fault through in some layouts.

**Checks**, on the built tree before the replay: `make lint` for `types`,
`frontend` and `frontend-boundary`; `make source-check` for `generated`,
`catalog` and `schema`; `make frontend-fallow-static`; the affected set of
`check`, 202 rows; and 53 rows by name, all but one of them Network Flow's,
with both Network Analysis visual rows and the 18 rows of the drawing among
them. The new row passed ten repeats of ten, and six of six at two device
pixels to a CSS pixel, where the 13 other rows of the drawing's set for
that screen pass too. All pass. Of the ten Network Analysis goldens nine
are the same to the pixel, and `saved-graph-result` differs by the two
pixels that section 8.21 records, so none is retaken. The rows outside the
drawing ran before the last repairs of the new row, which touch nothing
else.

**After the replay.** The main line had changed how the browser rows set the
window's size, which merged without a conflict. The static checks, the
affected set of `check` and the same 53 rows ran again on the replayed tree
and pass. The repeats, the runs at two device pixels, the planted faults and
the comparison of goldens by pixel were not repeated.

**Not run.** `make check` as a whole, the whole visual suite, the measurement
rows, which would show what a loop's three values for every line cost a
drawing at the caps, and the rows that only `ci` runs for other owners.
WS-V3 has them.

### 8.25 WS-19 results

At the maintainer's "Do step 1, then stop: WS-19: the server checks a
graph's limits in one order, rows first". **Status: DONE on 2026-12-31.**
Built in the worktree `nf-graph-ws1` on `379776c00`, and landed with WS-20
in the commit that adds this section (section 8.26 has the landing).

**What is built.**

- One row composer, `composeGraphRow`, with an optional time bucket. The
  second one, `composeTimeBucketGraphRow`, is gone.
- The row composer names no limit. It adds a row to what is counted, holds
  each count at its limit plus one, and leaves a count alone once it can no
  longer change the judgement: nothing more is composed when the vertices
  are over, and only vertices are still counted when the edges are.
- `validateGraphLimits` is the only judge after admission. It has gained
  the contributing rows, which it judges first. Digits are judged on whole
  sums, since it runs when the read has ended.
- The read ends early for one reason, the contributing rows' limit, because
  no limit is judged before it.
- A limit of 0 contributing rows no longer means none. Nothing in the
  product relied on it: every request carries the effective limit.

**What a caller sees.** No accepted graph changes. A graph over two limits
names the first of them in NF-REQ-138's order. The figure for digits is that
of the whole sum. Saved graphs, imports of a bundle and the restore of a
backup compose by the same code and follow.

**Proof that accepted graphs are the same.** Before the change, 3,000 made-up
rows of two tables, with every kind of direction and with and without
ports, were composed in six orders in each way of aggregating, and the
projection's input was digested. All twelve digests are the same after it.

**Tests.** `graph_limits_test.go` holds NF-AC-132. One selection of five
rows is put over every combination of the limits, 96 in all with the time
buckets', and read in each of its 120 orders through the real composition.
The code, reason, limit, `actual`, phase and number of rows read are the
expected ones each time, nothing is returned beside a refusal, and an
accepted graph is the same to the byte. A second test holds that no count
goes past its limit plus one. The refusals that two older tests expected
from a single row are in the first of these. A third check, beside the
portable reader's tests, holds that a bundle's read ends at the row limit.
Both new tests fail on the server as it was, and nine planted faults are
caught. Two of the nine passed at first, because the edge that broke the
edge limit also broke the vertices'; the rows were changed for it.

**Fixtures.** `NF-FIX-008` and `NF-FIX-028` are at revision 9. Their new
answers were worked out from their source rows before the product's were
looked at, and the runs agree with them. Only `visited_rows` changes.

| Refused query | Rows selected | Read before | Read now |
| --- | --- | --- | --- |
| `008`, over the contributing rows, limit 32 | 64 | 33 | 33 |
| `008`, over the vertices and over the edges | 64 | 1 | 64 |
| `028`, over the digits of bytes and of packets | 3 | 2 | 3 |
| `028`, the three that hold one limit before another | 2 | 1 | 2 |

`NF-FIX-018` stays at revision 9 here, and WS-20 takes it to 10. The plan named it, but its two refused
graphs come from sources of one row each.

**Time.** The measurement of section 8.23 again, one processor and an
otherwise quiet host, each asked three times in turn.

| Request over 400,000 rows | Answered after | Greatest memory |
| --- | --- | --- |
| Too many vertices | 0.87 to 0.92 s | 166 to 217 MB |
| Too many edges | 1.37 to 1.46 s | 184 to 189 MB |
| Too many rows, by the last one | 1.95 to 2.04 s | 196 to 210 MB |
| An accepted graph | 3.86 to 4.14 s | 613 to 631 MB |

The third stands in for a refusal by digits, which a request cannot bring
about at this size: only a deployment lowers that limit. It reads and sums
every row but the last, as such a refusal would. All are under the bound of
2.5 s. The probe was taken out of the measurement test again.

**Checks.** All of these pass, on the change as it stands in the worktree:

- `make lint CHECK=go` and `CHECK=backend-boundary`; `make source-check`
  with `CHECK=generated`, `catalog` and `schema`; `make lint-markdown`.
- `make test-slice OWNER=module.networkflow` over 43 rows of the graph, the
  fixtures and saved graphs, chosen by name, those that only `ci` runs
  among them.
- `make test-slice AFFECTED=check` over the change: 978 rows of every owner
  it reaches, 250 of them reused from earlier runs.
- `make test-slice OWNER=module.networkflow` over 28 browser rows of the
  graph and of saved graphs, by themselves.
- `module.imports`' measurement row, with the probe of "Time" in it.

Not run: `make check` as a whole, the visual suite, the browser
measurements, and the rows of other owners that only `ci` runs. WS-V3 has
them.

### 8.26 WS-20 results

At the maintainer's "Do step 1, then stop: WS-20: readable texts for the
server's 31 Network Flow errors". **Status: DONE on
2026-12-31.** Built in the worktree `nf-graph-ws1` on `379776c00` and WS-19,
replayed onto `da5d6a288`, and landed in the commit that adds this section,
on the maintainer's "Do step 1, then stop: Land WS-19 and WS-20 on main: one
commit, replayed onto main's tip and rechecked".

**What is built.**

- One table of texts, `routeErrorTexts` in `route_error_details.go`, with an
  entry for each of the 31 codes that a Network Flow route answers.
- `completeRouteError`, through which every Network Flow error passes
  before it is written, sets the text from the table. No constructor names
  one, and one that a caller hands in is not used.
- A text follows from the code alone. It is the same for every reason, so it
  tells a caller nothing that the code does not, and what is particular to a
  request stays in the details.
- `transaction_conflict` and `service_unavailable` had the same fault where
  this module answers them. They are Core's codes, so they are worded where
  the module makes them. The second has the platform's own words.
- `internal_error` is unchanged, as REQ-01-229 has it.
- The platform answers a malformed table or graph identifier itself, from the
  route contract, which declares a code, a status and details and no text. It
  sent the code. `httpapi.OwnerOrder`, by which this module alone binds its
  routes, now carries the owner's texts (`NotFoundTexts`), and the module
  hands it the same table. Binding fails for a code that has none, so a new
  identifier cannot bring the fault back. No contract file changes.

**Found by the first full round.** The plan had not seen the platform's
answer. With the module's texts alone, a malformed table identifier was
answered with other words than a missing table, where Core REQ-01-707 has the
two alike.
`TestNetworkFlowRoutesAreAdmittedCentrally_Integration` caught it. The same
round found that `NF-FIX-010` pins these texts too, under another spelling of
the member, which the search for the plan's ten had passed over.

**Choices the maintainer may overturn.**

- The texts are clauses without a capital or a full stop, such as "graph
  exceeds one of its limits". The module's other answers read so ("incident
  closed", "authorization denied").
- The writer keeps its fallback from an empty text to the code. The plan had
  it go, but the platform builds some of its errors without a text, and a
  concealed incident would then be answered with none (G-29). No Network
  Flow code can reach it.

**What an analyst sees.** Until WS-21 the page shows the server's text as it
comes. A refused graph now reads "graph exceeds one of its limits (vertex
limit exceeded)." where the error's code stood, and the status strip says
"Error: graph exceeds one of its limits". A temporary browser test read this
from the page with a graph of 5,200 addresses, and was taken out again. The
page still offers `Retry graph` and still names an earlier query that there
was not. WS-21 replaces these words with the page's own.

**Fixtures.** Eleven are frozen again, not the plan's ten. For ten of them a
script changes the text of Network Flow's errors, 78 of them, and what
follows from it. With the texts,
the revisions and WS-19's row counts taken out, old and new are equal.
`NF-FIX-009`, `014`, `017`, `018`, `024`, `025`, `026` and `027` go up by one
revision. `008` and `028` stay at the 9 that WS-19 gave them, which has not
landed. The probe behind `008`, `018` and `028` read an error before it was
completed. It now reads what a route sends.

`NF-FIX-010` goes from 7 to 8. Its probe read an error before it was
completed too. Its eleven rejections now have the text "request is not
valid", and three of them gain the details that NF-REQ-175 asks for and the
route always sent: the expected contract, the retry action and the kind of
the value. The new values were written from Table 21-B before the first run.
Eight of the eleven had the platform's "request body must be one JSON
object". That sentence was readable and said more, and is given up so that a
text follows from its code alone. The reason in the details still tells the
cases apart.

No helper outside the module pins the revision of any of the eleven, and the
29 registrations equal their manifests.

**Tests.** A check beside those of the error's details takes every route code
from the packaged registry and writes it in three ways: from each of the
module's two constructors, and with a text handed in. The text is words
alone, differs from every other code's, and is the same each time. It also
holds the two Core codes and `internal_error`. On the server as it was it
fails for all 31 and for the two. Seven planted faults are caught. The
platform's test of an owner's order now holds the owner's text for a
malformed identifier and the refusal to bind without one, and catches the two
faults planted there.

**Found on the way.** Answers that the platform and other modules build have
the same fault: G-29.

**Checks.** Static: `make lint` with `CHECK=go` and `CHECK=backend-boundary`,
`make source-check` with `CHECK=generated`, `catalog` and `schema`.
`make test-slice AFFECTED=check` over WS-19 and WS-20 together: 1,058 rows, 310
from the cache. By name: 72 rows of this module with its fixtures, routes,
linking and saved graphs, and 50 browser and process rows, which only `ci`
runs. All pass. So do four browser rows of Extensions, Imports and Workbook
that use Network Flow. Not run: the whole `make check`, the visual suite,
the measurements, and the other rows that only `ci` runs for other areas.
WS-V3 has them. The refusal times of section 8.25 were not taken again, since
only the words of an answer changed.

**Landing.** The main line had gained two commits, a tracker and a change of
where the workbook keeps focus. They share one file with this one, the
generated index of the test catalog, which was built again. The checks above ran again on
the replayed tree before main moved.

### 8.27 WS-21 results

At the maintainer's "Do step 1, then stop: WS-21: wording an analyst can act
on for a refused graph, no Retry where it can't help". **Status: DONE on
2026-12-31.** Built in the worktree `nf-graph-ws1` on `e14b006b2`, replayed
onto `8e0f7ffad`, and landed in the commit that adds this section, on the
maintainer's "Do step 1, then stop: Land WS-21 on main: one commit, replayed
onto main's tip and rechecked".

**What an analyst sees.** A first graph over the limit reads "Query failed."
in the query row, and on a line of its own below it "The graph is over its
limit of 5,000 vertices. Narrow it with a filter, a shorter time window or
fewer tables." The panel and the status strip name the limit in short. There
is no code, no `Retry graph` and no word of an earlier query. A later graph
that is refused says the same and "The earlier graph still applies." The
earlier graph is drawn where it stood, under "Earlier graph shown".

**What is built.**

- One module of words, `networkFlowFailureWords.ts`: a record over the
  generated route codes and their reasons, with a sentence for what happened
  and, where there is one, a way on. A route code without words does not
  compile. Codes of other owners and those the browser makes have words too,
  and a code that it does not know is worded by its status.
- The request error takes its text from that module and carries the limit's
  value. The server's own text is no longer read. The band, the panel, the
  status strip, paging, the grid, the table commands and the saved graphs
  all take their words from the error.
- `Retry graph` shows only where the error's `retry_action` allows the same
  query again. For the same reason `Restart query` is off for a page refused
  at a limit, and a saved graph's dialog does not send a refused request
  again until its name changes or it is opened anew. It keeps the name.
- The last accepted graph is held while a later query runs and given back
  when that query fails, with its layout and its place. It ends with the
  reader, the incident, the access and the source tables it was read under.
- The band claims an earlier query only where one was answered. `Clear
  query` used to count as applied at once. It now applies when it is
  answered, as any other query does.
- A failure's reason stands below the query row. In the row, as before, it
  lay under the `Query controls` command at 768 px and pushed the applied
  filters out of the window.
- The family `scope_limit_refusal` is in the design projection, its schema
  and its generator, so the projection has all of Design's families again.

**Where it differs from the plan.**

- The panel has no `Query controls` in the place of `Retry graph`. The query
  row directly above has that command, and the first build showed two of one
  name, one above the other.
- The error carries the limit's value alone. Nothing would show the key, the
  count or the phase.
- The mapping panel keeps the words of Imports, whose failures it shows. Only
  the code and reason behind them are gone.
- The browser row is refused by 2,600 flows between 5,200 addresses at the
  default limit, not by a lowered one.

**Choices the maintainer may overturn.**

- An earlier graph that is given back can be selected in, linked and saved,
  since it is a current answer to its own query. It comes back at its first
  time bucket and its first page of lists.
- A refusal that counts deleted tables or retired graphs names no way,
  because an analyst has none (GD-10).

**Tests.** `D-AC-121` is held by a new browser row,
`module.networkflow.browser_stateful.graph_refusal`: a first graph refused,
a shorter window that gives one, a cleared query refused with the earlier
graph kept and not laid out again, and the parts of the row apart at six
window sizes. It passes ten repeats of ten. A new unit row takes every code
and reason of the packaged registry and finds words of its own for each,
without an identifier or the server's text. Three more unit tests are new,
on the panel, the band and the graph that is given back. Of 17 faults
planted under the unit tests 16 were caught at once. The other, a limit's
value that is not read, is caught since the unit test asks for it. Five
faults planted in the page are caught by the browser row.

**Found on the way.** The first full round had two failures, both in tests.
One was a new check with a member's name misspelled. The other, of saved
graphs, expected the server's own sentences on the page, which GD-10 rules
out, and now expects the page's. The first ten repeats failed six times: the
new row counted the drawn vertices while the open query controls lay over
some of them. It counts them now when the controls are closed.

**Checks.** Static: `make lint` with `CHECK=types`, `frontend`,
`frontend-boundary` and `scripts`, `make source-check` with
`CHECK=generated`, `catalog` and `schema`, `make frontend-fallow-static` and
`make lint-markdown`. `make test-slice AFFECTED=check`: 707 rows, 656 of
them from the cache of the round before. By name: the 54 browser rows of
this module, its two visual rows among them, five browser rows of Extensions,
Imports and Workbook that use Network Flow, and two rows of the import
workflow in Design. All pass, and no golden changed. Not run: the whole
`make check`, the whole visual suite, the measurements, and the other rows
that only `ci` runs for other areas. WS-V3 has them.

**The landing.** `main` had gained nine commits, and the one file they share
with WS-21 is the generated index, which was built again. The checks above
ran again on `8e0f7ffad`. Two rows failed in that round, beside another
session's run. Neither failing line is of WS-21, each row passed alone, and
neither test is repaired:

- `module.networkflow.browser.cisco_flow_search_upload_builds_and_saves_the_co_06fe25b179`
  waits for a refreshed graph with a predicate that reads each answer's
  body. The run's trace shows the page end such a read for a newer one after
  its status had come. The body is then gone, and the predicate throws where
  it should pass on to the next answer. Alone it passed five of five.
- `module.reportcomposition.frontend.screenshot_picker_lists_image_evidence_with_prev_f370d82a8b`
  counts the observed previews as soon as the first button is found. It
  found none of three. The likely cause, read and not proven, is that React
  had not yet run the effect that observes them. Alone it passed ten of ten.

### 8.28 WS-22 results

At the maintainer's "Start WS-22, the four opened lists". **Status: DONE on
2027-01-01.** Built in the worktree `nf-graph-ws1` on `341a252b0`, replayed
onto `fe0b826d8`, and landed in the commit that adds this section, on the
maintainer's "Do step 1, then stop: Land WS-22 on main: one commit, replayed
onto main's tip and rechecked".

**What an analyst sees.** `Applied filters`, `Applied diagnostic filters`,
`Advanced field filters` and `Columns` open over the view, beside their own
control, and nothing else moves: no row, no grid and no mark of a drawing. A
list too long for the room takes the side of its control with more of it and
scrolls inside. Escape closes the open list alone and puts focus back on its
control. Inside opened query controls a second Escape closes those.

**What is built.**

- One part, `NetworkFlowPopover.tsx`: a `details` element whose summary is
  the control, with a named surface. It has four uses and no option that
  only one of them needs. The closed controls are drawn as before.
- One rule places all four, in the chrome's stylesheet, by the browser's own
  anchor positioning. The surface lies in the nearest positioned box, which
  ends above the status strip. The three earlier ways of being placed are
  gone, with their rules.
- Opening moves focus into the surface, so the arrow keys, `Home` and `End`
  scroll a list that has nothing to focus. Where a refused field opened the
  editor, focus stays on that field.

**What was taken from the workbook.** Its filter, sort and column controls
compute a place in script and use the browser's top layer, because a grid
around them clips. Here the positioned box is large enough, so the
stylesheet does it alone. The rule of leaving is the same as theirs: see the
first choice below.

**Choices the maintainer may overturn.**

- A press or focus that goes elsewhere closes an open list, as the
  workbook's popovers do. GD-11 does not say so. Before, a list stayed open
  until its control was pressed again. This also makes sure that an open list
  always has focus and so gets its own Escape.
- The filter editor is placed by its own control and is at most 50rem wide.
  Before, it stood in the middle, and took the whole width at 1,024 px and
  below. The golden
  `network-flow-analysis-narrow-query-controls` shows that editor open and
  was replaced. It differs from the old one in nothing else. The goldens of
  the closed row are unchanged.
- The column list is no longer held to 20rem. It uses the room there is, as
  the other three do.

**Tests.** `D-AC-122` is held by a new browser row,
`module.networkflow.browser_stateful.view_popovers`. At the six window sizes,
in the Graph view, Rows, Rejected and the contributor drawer, it opens each
list that the view has, compares the box of every element outside it with
the one before, scrolls to the last entry, and presses Escape once or twice.
The drawer of a saved graph has no grid and so no column list. It passes ten
repeats of ten. In the first ten it failed four times, for a fault of its own:
it counted the drawn vertices while an open list covered one of them. It now
makes the list see-through for that one picture.

Three new unit tests hold focus and Escape. The eleven faults planted under
the unit tests are all caught, and so are seven planted in
the page. They lay a list out in the flow, drop the scrolling, the
placement above the control, the scope of the anchor or the box above the
status strip, and let Escape close two layers.

Two tests that were there have changed. The accessibility row opens the
filter editor again after it presses `Query controls`, which now closes it.
The stylesheet's unit test allows one focus rule, the surface's.

**Checks.** Static: `make lint` with `CHECK=types`, `frontend`,
`frontend-boundary` and `scripts`, `make source-check` with
`CHECK=generated`, `catalog` and `schema`, `make frontend-fallow-static` and
`make lint-markdown`. `make test-slice AFFECTED=check`: 688 rows. By name:
the 55 browser rows of this module, its two visual rows among them, and
five browser rows of Extensions, Imports and Workbook that use Network Flow.
The whole visual suite ran once, to replace the golden, and matched in all
else. All pass. Not run: the whole `make check`, the measurements, and the
other rows that only `ci` runs for other areas. WS-V3 has them.

**The landing.** `main` had gained seven commits. The files they share with
WS-22 are two generated ones, which were built again. The last of the seven
changes the shared grid that the column choices open over, and came while
the checks above ran again on `6f5b33af6`, where they passed. So they ran
once more on `fe0b826d8` and pass. In that round the harness's OpenTelemetry
check (`harness.otel_conformance`) failed once: a second run in the same
worktree replaced `apps/web/dist` while the check read it, as the two runs'
events show. The affected set was run again alone, and passes with that
check. Not repeated: the ten repeats, the planted faults and the whole visual
suite.

### 8.29 WS-23 results

At the maintainer's "Do step 1, then stop: WS-23: keep the active table's tab
in view". **Status: DONE on 2027-01-01.** Built in the worktree
`nf-graph-ws1` on `71748601d`, and landed on it, with the code as tested, in
the commit that adds this section, on the maintainer's "Land WS-23 on main".

**What an analyst sees.** With more tables than the line holds, the active
table's tab is always whole and marked: after an import, after a choice by
press or key, after a rename or a deletion, and after the window gets
narrower. The strip of tables scrolls for it by the least that is needed, and
nothing else scrolls. Where the analyst scrolls the strip to, it stays while
the same table is active, also across the three views and `Refresh tables`.

**What is built.**

- The strip is a use of `ViewTabs`, as the other three tab lists of the
  workspace are. The tabs keep their names, order, keys and test
  identifiers. An attribute with the table's identifier is gone: nothing
  read it.
- `ViewTabs` keeps its chosen tab in view. One `ResizeObserver` watches the
  strip and its tabs, and starts anew when the choice or the tabs change. It
  reports once at each start, so one piece of code covers every case, and it
  runs before the next paint, so nothing is seen to jump.

**Readings of GD-12 that the maintainer may overturn.**

- A table that another analyst adds or deletes also brings the active tab
  back into view. GD-12 names the strip's and the tabs' sizes, and a tab
  more or fewer moves the others in the same way.
- A tab wider than the strip shows its start, which holds the name. GD-12
  leaves that case open. No supported window is that narrow.

**Tests.** `D-AC-123` is held by a new browser row,
`module.networkflow.browser_stateful.table_strip`, in
`network-flow-navigation.spec.ts`. It imports seven tables with names of 64
characters, six of them each at another supported size, and reads after each
step which tab is marked, whether it lies whole in the strip, and what else
on the page is scrolled. It passed ten
repeats of ten. Two new unit tests hold the
amount of the scroll and the cases that cause none. The eleven faults planted
under the unit tests are all caught, and so
are six planted in the page: nothing is kept in view, the strip's size or
the tabs' sizes are not watched, every render looks again, and another choice
or other tabs are not looked at.

**Found on the way: G-30.** The strip cuts the focus ring of its tabs, as it
did before this workstream. In a workspace with one table nothing of the ring
shows. It is not repaired here.

**Checks, on the final tree.** `make lint` with `CHECK=types`, `frontend`,
`frontend-boundary` and `scripts`, `make lint-markdown`, `make source-check`
with `CHECK=generated`, `catalog` and `schema`, and
`make frontend-fallow-static` pass. So do the affected set (205 rows, 78 of
them from earlier passes), the module's other browser rows with the new one
(37), two rows of extensions, two of imports and one of the workbook, and the
20 drawing rows, run last and alone. Both visual rows of Network Analysis are
among them: its ten goldens match as they are.

**Not run.** The full `make check`, the whole visual suite, the performance
measurements, and most `ci`-only rows of other owners. WS-V3 covers them.

### 8.30 G-30: room for the tabs' focus ring

At the maintainer's "Fix G-30 first, then run WS-V3". **Status: BUILT and
LANDED on 2027-01-01.** It was built in the worktree `nf-graph-ws1` on
`84c9fea15`, and landed on `854e3e832` in one commit with WS-V3's record.

**What an analyst sees.** A table's tab that has the keyboard's focus shows
its whole ring: with one table, at the strip's two ends, and on a tab that
the strip has just scrolled to. No row of the header moves or changes its
height.

**What is built.** The strip has 4 px of padding, which hold the ring, and a
margin of -4 px, which takes that room back from the line. `ViewTabs` shows
its chosen tab whole between the strip's paddings. The three other tab lists
do not scroll, so nothing cuts their rings, and they are as they were.

**Tests.** The browser row `table_strip` reads the ring of the focused tab
with one table and after each of seven keys. It compares the ring with the
box of the strip and of every part about it that clips. Two of the keys reach
a tab that the strip cuts, one on each side. The row fails without the
padding, on all four sides, and when the tab list ignores the padding at the
strip's start or at its end. An ignored padding passed at first, because
every key led to a tab that was whole already or last; the two keys were
added for it. A unit test holds the amount of the scroll beside a padding,
and catches the same two faults.

**Checks.** On `84c9fea15` with the repair in it: `make lint` with
`CHECK=types`, `frontend`, `frontend-boundary` and `scripts`,
`make lint-markdown`, `make source-check` with `CHECK=generated`, `catalog`
and `schema`, and `make frontend-fallow-static` pass. So do the affected set
(141 rows), the module's other browser rows with `table_strip` (37), two rows
of extensions, two of imports and one of the workbook, ten repeats of
`table_strip`, and the 20 drawing rows, run last and alone. The ten goldens
of Network Analysis match as they are. WS-V3 (section 8.31) then ran on
`854e3e832` with the same repair in it.

### 8.31 WS-V3 results

At the maintainer's "Fix G-30 first, then run WS-V3". **Status: DONE on
2027-01-01.** The validation itself changed no product file. It ran with G-30's
repair in the tree, which then landed as it was validated.

**What was validated.** The main line's `854e3e832` with the repair of
section 8.30, in the worktree `nf-graph-ws1`. The digest of the uncommitted
code was the same before and after each part. The work since WS-V2 is five
landed commits, `2331ac506`, `e14b006b2`, `341a252b0`, `71748601d` and
`6f6d63ad0`, and the repair: 122 paths that are not documents.

**Sizing.** `make test-affected` over the 122 paths: 1,696 rows of `check`
and 2,483 of `ci`. All 787 that only `ci` holds ran.

| Run | Result |
| --- | --- |
| `make test-slice SUITE=beyond-check` (`wsv3-beyond`) | 823 of 823 rows pass, in 34 minutes. It holds 759 of the 787 |
| `make test-slice AFFECTED=check` over the 122 paths, beside it (`wsv3-affected`) | 1,696 of 1,696 rows pass, in 25 minutes |
| The other 28 rows, one slice per owner, `harness.browser` last (`wsv3-left-*`, seven owners) | 28 pass |
| `make browser-e2e SUITE=visual` with the probe of section 8.10 (`wsv3-probe`) | 60 of 60 rows pass |
| `make check` (`wsv3-check`) | Pass: 2,141 rows, in 125 s |
| The six measurement rows of Network Flow and the server's graph query row, in turn (`wsv3-m-*`) | 7 pass |
| `make go-gosec-audit`, and `make test-slice OPERATION=harness.release_inventory_artifacts` | Pass |

Nothing failed. One thing was run twice, the server's measurement, because
other runs were beside the first.

**What holds each gap.** The "Passes when" of each entry in section 5, word for
word, and the rows that hold it. Each of these rows ran in this validation and
passed. The clauses about a mutation were shown in each workstream's own
section and were not run again.

- **G-20.** "for each two limits a selection passes at once, every order of
  its rows gives the same reason and the same `actual`, in both ways of
  aggregating; `actual` for digits is that of the whole sum; no check of a
  result's limit is left in the row composer; and a mutation that judges edges
  before vertices, or a partial sum, fails." Held by
  `module.networkflow.unit.bounded_graph_aggregation_and_selectors`, with
  `NF-FIX-008` and `NF-FIX-028`. That the composer judges no limit was read in
  the code (section 8.25).
- **G-21.** "a press 5 CSS px or more outside a thick line's arrowhead selects
  nothing, on both sides and at three places along the head; a press 3 CSS px
  outside it selects the line; no pixel of the drawing's goldens changes; and
  the library's own head fails the first of these." Held by
  `module.networkflow.browser_stateful.graph_drawing_loops`. It asks for an
  answer 1 to 2 px outside the head and for none 5 to 6 px outside, not at 3
  px, because of G-28 (section 8.24). The goldens: the strict comparison
  below.
- **G-22.** "after an import of a table whose tab does not fit, that tab lies
  whole inside the strip and is marked, at every supported size; the same
  after a choice by command and after the window narrows; an analyst's own
  scroll of the strip stands until one of these; nothing but the strip
  scrolls; and a browser row holds it." Held by
  `module.networkflow.browser_stateful.table_strip` and
  `web.networkflow.regression.view_tabs`.
- **G-23.** "opening any of the four changes no box below its row, at every
  supported size and in every view that has it; its content is reachable
  whole; and a mutation that lays it out in the flow fails." Held by
  `module.networkflow.browser_stateful.view_popovers`.
- **G-24.** "a refused first graph names the limit and a way under it, shows
  no code, claims no earlier query and offers no `Retry graph`; a refused
  later graph says that the earlier one still applies; a unit test over the
  whole registry finds words for each code with no code, reason token or limit
  key in them; and a failed build of a saved graph is worded by the same
  module." Held by `module.networkflow.browser_stateful.graph_refusal` and
  `web.networkflow.regression.failure_words`.
- **G-25.** "for every route code of the registry the answer's text is not
  empty, is not the code and holds no underscore; the fixtures differ from
  today's in the text alone, but for what G-20 changes and for the details of
  three cases of `NF-FIX-010` (section 8.26); and `internal_error` is
  unchanged." Held by
  `module.networkflow.unit.network_flow_selector_covers_every_route_local_e_5288e318ae`,
  over the whole registry;
  `platform.httpruntime.unit.central_admission_runs_an_owner_s_declared_gate_210ffd2098`,
  for the answers that the platform gives; the rows of the eleven fixtures
  (section 8.26).
- **G-26.** "with each of the four open, Escape closes it alone and focus is
  on its control; a second Escape closes the query controls; and a mutation
  that drops the handler fails." Held by
  `module.networkflow.browser_stateful.view_popovers` and
  `web.networkflow.regression.popover`. A second Escape closes the query
  controls where their command opened them, as GD-11 has it.
- **G-27.** "a directed loop is drawn and answers a press at the least and the
  greatest line width, on the smallest and the largest vertex, in both rows of
  Design's table of sizes; two loops at one vertex do not cover each other; a
  loop at the edge of a fitted drawing lies inside the region; and the
  library's own reach fails the first of these." Held by
  `module.networkflow.browser_stateful.graph_drawing_loops` and
  `web.networkflow.regression.graph_drawing_marks`.
- **G-30**, which the plan did not have:
  `module.networkflow.browser_stateful.table_strip` and
  `web.networkflow.regression.view_tabs` (section 8.30).

G-28 and G-29 stay open and are in no plan.

**Strict comparison of the goldens.** The probe was removed after the run,
with the file's digest what it was before. Of 279 captures, 221 are pixel for
pixel their goldens, 50 differ nowhere by more than 12 of 255 levels, and
eight differ by more.

- Nine of the ten Network Analysis goldens are pixel for pixel the captures,
  and `network-flow-analysis-saved-graph-result` differs by one level at
  most. The red speck that section 8.21 found in it is gone: another
  session's `da5d6a288` replaced it.
- None of the eight is this plan's. Three, `decision-supersession-review-narrow`
  and the two `workbook-view-bar-maximum-pressure` ones, hold the older shape
  of the small arrow beside `Return`, which that same commit changed. They
  pass, and were left to their owner. The other five differ by more than 12
  levels in 1 to 100 pixels, and by 37 at most.

**The measurements.** One run each, but two of the server's, beside the
earlier figures.

| Figure | WS-V2 (section 8.21) | Now |
| --- | --- | --- |
| A graph of 400,000 rows, asked of the server | 3.4 to 3.9 s | 3.5 to 3.9 s |
| The same with example row references | 5.0 s | 5.3 s |
| Press to the finished drawing at the caps | 6.4 s | 5.5 s |
| The same for a saved result | 8.8 s | 8.6 s |
| What the browser receives for it | 28.3 MB | 4.6 MB |
| One drag step | 341 ms | 356 ms |
| One wheel step | 1,204 ms | 1,065 ms |
| Press to the selection drawn | 1,069 ms, four pictures | 857 ms, three |

The answer is smaller because another plan's `84c9fea15` compresses it. The
server's time holds WS-19's judging of the limits and that compression.
Its first run gave 4.0 to 4.4 s, and 5.8 s with references, beside runs of
other sessions. The figures above are from a second run, which had at most one
other run beside it.

**Handoff.** The guide of `apps/web/src/networkFlow` lacked two files of this
plan, `graphDrawingPointer.ts` and `NetworkFlowViewTabs.test.tsx`. Both have
their entries now, and every entry names a file that exists.
`internal/modules/networkflow` has no guide of its own. The main checkout
holds no uncommitted file of this plan.

**Not run, and why.**

- `make ci` as one command on this tree. Another session's run passed on
  `84c9fea15` (`main-ci-4`, cross-owner tracker), which holds all of this
  plan but G-30's repair. That run also holds `harness.deployable_shape`,
  which has no target of its own.
- `make release-check`.
- The planted faults of each workstream again. Each is recorded with its
  workstream.

### 8.32 Remediation plan for G-28, G-29, G-31 and G-32

Written on 2027-01-01 on `352d39fbc`, at the maintainer's request to "Plan a
comprehensive end-to-end solution to these outstanding issues", which named
G-28, G-29 and the two tests of section 8.27. Their entries became G-31 and
G-32. **Status: WS-25 and WS-26 are BUILT and landed (sections 8.33 and
8.34), and WS-27 is DONE (section 8.35). WS-28, WS-29 and WS-V4 are
PLANNED and not built.** The change of the HTTP layer
that WS-28 waited for is on `main` since the same day, as `0467590f6`.

Section 5 holds, for each gap, the remediation, the area, the rationale, the
long-term benefit, the compatibility and migration, the risk if left and
what proves it done. Section 6 holds Q-23 and section 7.13 the proposed
text. This section holds the order of work.

**What was read, and what was run.** Read: every place under `internal/`
that builds or writes an error, by script; `contracts/errors/index.json`
and its generator; REQ-01-229, REQ-01-707 and §3.3.9.1 of Core 01; the
pointer code of Sigma 4.1.4; and the two tests with their support. Run, all
in scratch and with no file of the tree changed:

- **The looked-up pixel, with real mouse input.** 45 positions in each of 12
  cases, a browser started at each screen scale. "Off" is the shift from the
  pixel under the pointer, across and down.

| Scale | Region at whole px | At .3 and .7 | At .7 and .3 | With the layer moved |
| --- | --- | --- | --- | --- |
| 1 | 0, -1 | -1, 0 | 0, -1 | none off |
| 1.25 | none off | 0, -1 | -1, 0 | none off |
| 1.5 | 0, -1 in a third of them | -1, -1 | -1, -1 | none off |
| 2 | 0, -1 | 0, -1 | -1, 0 | none off |

- **A dropped answer.** The page drops the first answer after its headers
  and asks again. The unguarded wait is rejected, the guarded one resolves
  with the second answer.
- **The unit suite with late effects.** 2,011 tests at 15 ms: 6 fail. The
  four files concerned, at 0, 15 and 60 ms: 0, 4 and 7 fail. The two tests
  that failed in the whole run and not alone at 15 ms fail alone at 60.
- **What the workbook shows.** Its error policy, run on six answers whose
  text is their code, gives that code as the message for all six.

Two things a later probe should know. A scale that the test browser
emulates places the picture otherwise than a browser started at that scale,
so only the second counts. And at 1.5 a press at a whole CSS pixel can lie
between two pixels of the screen, where no real mouse presses.

Not run: any of it in the whole application, and the whole unit suite at 60
ms.

**Where each change belongs.**

| Gap | Specification | Implementation | Tests | Documents and data |
| --- | --- | --- | --- | --- |
| G-28 The line's hit area | None; Design has the rule | Browser: the pointer layer's place, one measure for all marks | A row that measures both sides of a line at four scales | None |
| G-29 Error texts | GD-13, Core 01 | Server: registry, generator, one writer. Browser: two places | Every code has a text; rows that quote a code | 2 fixtures frozen again |
| G-31 The browser test's wait | None | None | One helper, three uses | None |
| G-32 The unit tests' reads | None | None | Seven tests, one support file | None |

**Order.**

| Workstream | Gaps | Depends on | May run beside |
| --- | --- | --- | --- |
| WS-25 Tests that wait for what they read | G-31, G-32 | The word to start | WS-26, WS-27 |
| WS-26 One measure of the pointer | G-28 | The word to start | WS-25, WS-27 |
| WS-27 The decision and the text | G-29 | Q-23; GD-13 by name | WS-25, WS-26 |
| WS-28 One text for each error code | G-29 | WS-27 | WS-26, WS-29 |
| WS-29 The workbook shows the sentence | G-29 | Q-23; best after WS-28, whose sentences it shows | WS-26, WS-28 |
| WS-V4 Closing validation and handoff | All | Every one above that is built | Nothing |

WS-25 goes first. It is the smallest, it needs no decision, and every later
run is more trustworthy for it. WS-26 is second, for the same reasons. If
Q-23 is answered with form C, WS-27 to WS-29 end there and the others do not
change. Each workstream is its own commit and landing, on the maintainer's
word.

**WS-25. Tests that wait for what they read.**
`apps/web/e2e/support/transport/`, `network-flow.spec.ts`,
`keyboard.spec.ts`, `drawerTestSupport.tsx` and the four files of G-32.

1. Run the whole unit suite at 60 ms from the scratch configuration, and add
   to G-32 what it finds. A test that only runs out of time is not one.
2. The helper of G-31, tried on the scratch case first, then its three uses.
   It tells a dropped body from a wrong one, and only passes over the first.
3. `reveal()` waits, and the seven tests wait for what they read. No title
   changes, so the catalog's rows stay.
4. The delayed suite again at 15 and 60 ms; ten repeats of the Cisco row;
   the affected rows; the static checks.

- Risk: a wait that hides a fault of the product. Each repaired test is
  shown to fail on a planted fault.
- Exit: G-31's and G-32's criteria.

**WS-26. One measure of the pointer.** `GraphDrawingSurface.tsx`,
`graphDrawingPointer.ts` and their tests.

1. The failing check first: a browser row that presses beside a straight, a
   curved and a looped line, on both sides, with the region at whole and at
   fractional places. It fails on today's build.
2. Set the layer's place in one function, from the region's box and the
   screen's scale. It runs before the library hears a pointer event, in the
   capture phase of the listeners the region already has, and after a change
   of size or scale. The library sets the layer's size and not its place.
3. Vertices take the library's point as it is. `graphDrawingCanvasOffset`
   and its unit test go; the unit test of the new function takes their
   cases.
4. Drag, wheel zoom, touch and the press on the region's outermost pixels,
   where the layer then begins and ends up to one pixel of the screen
   earlier.

- Risk: the layer covers a control that lies at the region's edge. Step 4
  looks at each.
- Exit: G-28's criteria; the drawing's rows pass ten repeats, last and
  alone; its goldens are the same to the pixel.

**WS-27. The decision and the text.** Documents only.

1. Put Q-23 and GD-13 to the maintainer, the anchors read again in Core 01.
2. Apply what is adopted, with its Appendix J record and ledger row.
3. Enter G-29 in the cross-owner tracker as an item received, so that the
   owners of the 21 packages can see it. Another session has that file
   pending on `main`, so this waits for it or for the maintainer's word.

- Risk: another session's pending text in Core 01 and Appendix J. Section
  2's recheck handles it, and a commit that leaves that text out.
- Exit: `make lint-markdown` passes, and each adopted block is in its
  document word for word.

**WS-28. One text for each error code.** `contracts/errors/index.json`,
`tools/contractgen`, a generated package under `internal/gen`,
`internal/platform/httpapi`, and the 71 files that build an error.

It waited for another session's change of `internal/platform/httpapi` and of
four modules' routes, which is on `main` as `0467590f6`. Before it starts,
every worktree is looked at again for pending changes of these files.

1. Characterize. Record status, code, details, conflict and retry hint of
   every error answer that the existing rows produce. Nothing but the text
   may differ at the end.
2. One writer. The platform's takes the conflict and the retry hint from
   the error, and the 16 copies go. No behavior changes. Checkpoint: the
   record of step 1, text included, is the same.
3. The texts. `message` joins the 130 entries; 34 codes have some wording in
   the server today, which is the starting point. The generator requires a
   text of at most 240 characters, which is what the browser shows, with no
   underscore or backquote, that is not its code. `internal_error` alone is
   exempt. The list is put to the maintainer to read before it is used.
4. The type. A generated value for each code carries its text. `APIError`
   takes it in place of a string, and its text member goes. Network Flow
   keeps its own table and makes its values from it by one constructor, as
   do the control routes that only tests have; the constructor refuses a
   bad text when the server starts. The conversion is done by a tool over
   the syntax tree, so that it can run again on a new tip.
5. The answers the platform gives itself: a malformed identifier, an
   unknown route, a wrong method, a missing session. All read the same
   value.
6. The two jobs' writers read the same texts.
7. Work out the new text of `NF-FIX-013` and `NF-FIX-025` from the registry,
   freeze them, and show by script that only `message` moved.

- Risk: a text that says more than its code. K-17 handles it.
- Risk: specifics lost. A few errors word their cause, such as "exactly one
  auth mode is allowed" and that of a malformed JSON body. Each goes to a detail that its code's contract
  already has, or is named in the record as lost, as in section 8.26.
- Exit: G-29's criteria for the server; no `if message == ""` is left; the
  static checks, which include the boundary check and schema check, pass.

**WS-29. The workbook shows the sentence.**
`workbookOperationErrorPolicy.ts`, `WorkbookMutationRuntime.ts` and the
tests that quote a code.

1. The decision at line 1500 reads the failure's `publicCode`, which it
   already carries, in place of its message. No behavior changes.
2. The line of the policy that prefers the code for
   `invalid_mutation_payload` goes.
3. The browser row that expects that code (`assessments.recovery`) expects
   the sentence. Rows and unit tests that model a server's answer with its
   code as the text get a real one. A reason token after the sentence
   stays, by form A, and with it what `parties.recovery` expects.
4. Look at a stale change, a closed incident and a refused value in a
   browser, before and after.

- Risk: a golden that shows a code. The visual suite runs once here, since
  the texts stand in areas of several owners.
- Exit: G-29's criteria for the browser.

**WS-V4. Closing validation and handoff.**

1. The rows the changes reach, by owner, those that only `ci` runs
   included. WS-28 reaches nearly every server owner, so this is most of
   the suite.
2. One `make check`, the whole visual suite, and the seven measurement rows
   one at a time.
3. One `make ci`, if the maintainer wants it in place of step 2's check:
   WS-28 changes a contract input and a generator that many artifacts hold
   a digest of, which is the concrete risk that asks for it.
4. Handoff: this section's results, the module guides of `httpapi` and
   `graphDrawing`, the open list at the head, the cross-owner item closed,
   and the main checkout proven clean of this plan's files.

- Exit: every "Passes when" of the four gaps is quoted with the row that
  holds it, and what did not run is named.

**Rules while it is built.** Those of section 8.22 hold. In short: a
worktree; public Make targets; the smallest rows that cover a change; no
generated file by hand; a planted fault for every new check; ten repeats for
a new browser row; and nothing lands or is pushed without the maintainer's
word.

**What can drift.** The text of error answers and of two jobs' failures. No
status, code, detail, retry hint, route, schema, stored row, digest of
evidence or saved graph changes, and no migration is needed. The registry
gains one member, and artifacts that hold its digest are made again.

**The framework's criteria** (`RF-AC-001` to `010`). The targets are one
browser component, one platform package with its callers, and test support.
The files read are named above; left to read are the 71 files in full
(WS-28), the library's touch path (WS-26) and the boundary rules for a new
generated package (WS-28). Steps that keep behavior are apart from those
that change it: WS-28's steps 1 and 2 come before its texts. Entry gates and
checkpoints are the "Depends on" and "Exit" of each workstream. One module
boundary moves, by WS-28: writing an error becomes the platform's alone. No
workstream's name reaches the product.

**To take it up.** Start with WS-25 or WS-26, in a worktree, on the
maintainer's word. The probes are kept with the session that wrote this;
each can be written again from the lines above.

### 8.33 WS-25: tests that wait for what they read (G-31, G-32, G-33)

Built on 2027-01-01 on `0467590f6`, on the maintainer's "Yes, Start the plan
with WS-25, the tests that fail by their own timing". **Status: BUILT AND
LANDED.**

**What was found first.** The whole unit suite with React's scheduler 60 ms
late: 2,011 tests, 10 fail. Seven were known. Two more read too early
(`useWorkbookWorkbench.test.tsx`). The tenth, of the Timeline's bulk tag,
was right: it had met a fault of the product, G-33. To make that test wait
would have hidden it. WS-25 was planned as tests alone, and it repairs
G-33 because its own exit asks for the whole suite to pass.

**What was built.**

- `acceptedBody` (`apps/web/e2e/support/transport/acceptedBody.ts`): it
  looks at answers by address and status, reads each body once, passes over
  one that the page dropped and returns the body it accepted. The Cisco
  test uses it twice and the keyboard tests once. No wait in a browser test
  reads a body in its own condition any more.
- `reveal()` of the picker's test support waits until an item is observed,
  and says so when none is.
- The nine tests wait for what they read. In the slide editor an edit takes
  the marks and the tools away until the slide is redrawn, as Design §13.2
  has it, so those two tests wait for the tools to be available.
- One record of the selection in `useTimelineBulkTagController.ts`, and one
  new unit test, "assigns the tag to the records shown as selected when the
  choice changes while new rows are applied".

**The same fault elsewhere.** Of 167 state updaters in the web code, one
more writes such a record, the Timeline's conflict queue
(`useTimelineConflicts.ts`). All its writes go through React's own queue, so
it ends on the right value, and it stays. This was read, not run.

**Proofs.**

| Proof | Result |
| --- | --- |
| Whole unit suite, effects 60 ms late | 2,012 of 2,012 pass; 10 failed before |
| The same, 15 ms late | 2,012 of 2,012 pass; 6 failed before |
| The same, 150 ms late, more than the plan asks | 2,011 pass; one test of many steps runs out of its 15 s (`networkFlowPageRecovery`), which is no early read |
| The new unit test on the old controller | Fails in both directions |
| A dropped answer, in scratch | The helper resolves with the next one; an unguarded wait is rejected |
| A body that is no JSON, or of another shape | Fails the wait |
| A planted fault for each repaired behavior | All 12 caught |

**Checks in the worktree, all passing.** `make lint` with `CHECK=types`,
`frontend` and `frontend-boundary`; `make source-check` with
`CHECK=generated`, `catalog` and `schema`; `make frontend-fallow-static`;
235 rows of `make test-slice AFFECTED=check` for the changed files; ten bulk
tag and selection rows of the Timeline and both keyboard rows that use the
helper, in a browser; and by `make test-stress` ten repeats of the Cisco row
and ten of the picker's row.

The Cisco row's first run did not start: another session's run on the same
computer had just taken the port of its web server (run root
`ws25-cisco-160341`, `resource_conflict`). Its ten repeats came after that.

Not run: `make check`, the visual suite, and the rows of other owners that
only `ci` runs, apart from those named. WS-V4 covers them.

**The landing.** Replayed onto `1dfe21c45`. The main line had gained a
change of 47 files of the workbook, which shares one generated file with
WS-25, built again, and a change of one other tracker. There the same checks
pass: the static ones, 236 affected rows (17 of them from the
cache), the ten Timeline rows, the two keyboard rows and the Cisco row in a
browser. The whole unit suite with effects 60 ms late passes there too, all
2,012 tests. That probe itself ends with an error code: a callback that it
delays can run after its file's page is gone ("window is not defined", four
times), which no test meets. Not repeated: the repeats, the planted faults
and the run at 15 ms.

**To take it up.** WS-26, which is built (section 8.34).

### 8.34 WS-26: one measure of the pointer (G-28)

Built on 2027-01-01 on `bdbdb84e0`, on the maintainer's "Land WS-25 on main,
then continue with WS-26". **Status: BUILT AND LANDED.**

**What was built.**

- `pointerLayerBox` (`GraphDrawingSurface.tsx`) lays the library's pointer
  layer over the picture on the screen, from the region's box and the
  screen's scale, and returns the layer's box. It runs before each use: at a
  move and a press of the pointer and at a turn of the wheel, in the capture
  phase, and when the drawing itself looks again at what lies under the
  pointer.
- `graphDrawingPointerLayerOffset` (`graphDrawingPointer.ts`) gives the
  layer's place on one axis: half a pixel of the screen before the picture's
  first pixel. It replaces `graphDrawingCanvasOffset`.
- Vertices take the library's point as it is. Lines and vertices now have
  one measure.

**A change from the plan.** No extra listener follows a change of size or of
scale. The page can move the region without either, so the layer's place is
set at each use and nowhere else.

**What holds it.** A new browser row,
`module.networkflow.browser_stateful.graph_drawing_line_sides`. It cuts a
straight, a curved and a looped line where each lies clear, reads the drawn
edge to a quarter of a pixel, and asks the pixel on either side of the 4 px
bound, on both sides of the line. It does so with the drawing begun on a
pixel, between two, and halfway between two. The unit test of the marks asks
for every sixty-fourth of a pixel at scales 1, 1.25, 1.5, 2 and 3 that the
library looks up the pixel under the pointer.

Three older rows had allowed for this fault and no longer do. The selection
row's points lie 0.5 to 1.2 px from their bounds, where it was 1 to 1.7. The
loops row's inner points lie 1 px from theirs, where it was 2. The crowded
drawing's row measures from a pixel's middle.

**Proved in scratch, with the product's own component and real mouse input
at the screen's real scale.** The harness's row runs at scale 1 alone,
because a scale that the browser only emulates paints on other pixels.

| Question | `main` | WS-26 |
| --- | --- | --- |
| The pixel looked up for a move or a press, at scales 1, 1.25, 1.5 and 2, with the region at 4 places and moved without notice | beside the pointer at 13 of the 16 resting places | the one under it, every time |
| A press after the region moved under a resting pointer | not asked | 480 of 480 right |
| A touch, 48 of them | 10 right | 48 right |
| How far a line answers from its drawn edge, at scales 1, 1.25, 1.5 and 2 | not asked | 4 px to within 0.6 of a screen pixel, at 10,446 of 10,550 places; the other 104 lie on loops, beside the loop's other side or its arrowhead |
| A drag | the ground stays under the pointer | the same |
| A threefold zoom by the wheel: how far the ground leaves the pointer | 1.3 px at most | 0.9 px at most |
| The region's outermost pixels | the drawing's | the same: no control lies there |

The browser gives a turn of the wheel in whole CSS px, so at a scale between
two whole numbers that event can be one pixel off. A turn of the wheel picks
no mark.

**Planted faults.** The new row fails on `main`'s drawing and on five faults
planted in the repair, one at a time: no place across, no place down, half a
pixel left out, no rounding, and a reach of 5 px. The sixth, a listener in the
bubbling phase, passes the row, because it shows only when the region moves
under a resting pointer and a press follows. The scratch page shows it: 241 of
480 presses then begin on the pixel beside. The row first missed the rounding
too, and got the halfway place for it.

**Found while testing the row.**

- It first took a loop's opposite wall and a line's own arrowhead for clear
  ground. The product was right there: in the library's own hit picture each
  line's area follows the line evenly. The row now keeps clear of both, and
  with that rule none of 11,008 points over eight layouts contradicts that
  picture at scale 1.
- Moving the region left put it outside the window, and a capture of it then
  held other ground. The row gives the region a margin first.

**Checks in the worktree, all passing.** `make lint` with `CHECK=types`,
`frontend`, `frontend-boundary` and `scripts`; `make source-check` with
`CHECK=catalog`, `schema` and `generated`; `make frontend-fallow-static`; 206
rows of `make test-slice AFFECTED=check` for the changed files, 56 of them
from the cache; 26 graph and drawing rows in a browser; and by `make
test-stress` ten repeats of each of the 19 drawing rows, last and alone.

No golden was taken again. Nine of the ten goldens of Network Analysis are the
same to the pixel. The saved result's differs by one level in some pixels, as
it did before this change. In one of two runs of this code the accepted
inspector's had a pixel that was 11 levels off; the other run and a run of
`main`'s drawing had none. That view shows no drawing.

Not run: `make check`, the rest of the visual suite, the performance
measurements, and the rows of other owners that only `ci` runs. WS-V4 covers
them.

**The landing.** Replayed onto `8ea0df41f`, which changes documents alone and
no file of WS-26, so the checks above hold for the landed tree and were not
run again.

**To take it up.** WS-27 (section 8.35).

### 8.35 WS-27: the decision and the text on error texts (G-29)

Done on 2027-01-01 on `8062e0ccf`, on the maintainer's "Land WS-26 on main,
then continue with WS-27". Documents only. **Status: DONE AND LANDED.**

**What was decided.**

- Q-23: form A, the server, the two jobs and the workbook. Three screens go on
  printing the code on a line of its own, and the workbook goes on naming a
  reason token after its sentence.
- GD-13: adopted as shown in the question. It is in Core 01 REQ-01-229 and
  §3.3.9.1, in Core 04 as AC-723, and in Appendix F, with its record and
  ledger row in Appendix J.

**What the recheck changed before the question.**

- The criterion is AC-723. The draft said "the next free number", which is
  AC-720 on `main`, but the worktree `ws29-part-a` uses 720 to 722 and is not
  landed.
- The registry's row for `internal_error` repeats the criteria of REQ-01-229.
  The lint found it in a trial of the unit, so the row joins the unit.
- The draft's criterion asked that each code have "a text" which both kinds of
  answer show. A job may word its failure in its own way, as an import's does,
  so the criterion asks for a text and not for the same one.

**Found after the question was answered.**

The question said that no rule stands against the unit. One passage and one
test touch it, and neither had been read by then. Core 01's rules on Incident
Bundle verdicts say that a failure of the server's own work ends the Job "with
`internal_error` under REQ-01-229". `requireGenericInternalFailure`
(`internal/modules/incidentbundles/worker_transitions_test.go`, line 893)
takes the message of such a Job to be `internal_error` too.

The passage names the code. REQ-01-229 fixes the message for the shared HTTP
boundary, and the adopted item of §3.3.9.1 and AC-723 both say that the job
carries a text. So the unit was applied as adopted, the passage keeps its
words, and WS-28 changes the test. The maintainer may ask for the passage to
say so itself.

**Handed on.** G-29 is entered in the cross-owner tracker as an item received
(its §23), so that the owners of the packages WS-28 changes can see it.

**Checks.** `make lint-markdown` passes: 1659 requirements, 728 criteria and
11745 pairs with no finding. A script compared the words in the documents with
those shown in the question. No product test ran, because only documents
changed.

**The landing.** On the maintainer's "Land WS-27 on main, then continue with
WS-28", replayed onto `d965b0d18`, another plan's text in Core 01 and Appendix
J. Both records and both ledger rows stand, that plan's first.

**To take it up.** WS-28, whose list of texts the maintainer reads before it
is used. WS-29 shares `WorkbookMutationRuntime.ts` with the pending work of
`ws29-part-a`.

## 9. Risks

| Risk | Effect | Handling |
| --- | --- | --- |
| K-1. The harness's browser gives no WebGL 2. | No browser row can show a drawing, and the picture cannot be captured. | Closed by WS-0 item 2: the lane draws WebGL 2 in software, inside a row too. No launch switch is needed. |
| K-2. An analyst's browser gives no WebGL 2. | The analyst sees the lists only. | Q-2, answered 2026-12-27: analysts' browsers have acceleration, so this is the exception. G-5 makes that case a sentence and not a fault. |
| K-3. Sigma 4 is new. | A defect in a line eleven weeks old. | Exact pin; one component owns every call into it. WS-0 items 3, 11 and 12 ran it and list what the build has to set. |
| K-4. The layout package's last release is of October 2022. | A defect would go unrepaired upstream. | Its code is about 1,200 lines with one dependency. The worker's interface lets `d3-force` or another layout replace it. |
| K-5. Layout at 5,000 vertices is slower than an analyst will wait. | A long pending state. | WS-0 item 4: about 2.3 s for 150 iterations at the caps with Barnes-Hut, in a worker that leaves the page free. WS-5 measured 2.1 s in the product (section 8.8). |
| K-6. The picture differs between runs. | A golden that fails some runs. | WS-0 item 8: twenty captures identical on the host and in the lane's container. Whether G-10 takes a golden is then a choice, not a constraint. |
| K-7. The response takes most of the 30-second bound. | No result, so no drawing. | G-11 halves it. The server's cost per query is out of scope (section 1). WS-5 measured 5.6 s at the caps over 400,000 rows on this host, and 0.7 s to receive the answer on one host (section 8.8). |
| K-8. CommonJS packages in a worker bundle. | The worker fails to build or to load. | Closed by WS-0 items 4 and 5: both worker forms built and ran. |
| K-9. Network Analysis's chunk grows. | The workspace opens more slowly for every analyst. | The drawing is a chunk of its own, loaded when first shown: about 450 KB raw and 113 KB gzip, with a worker of 5.5 KB (WS-0 item 5). |
| K-10. Memory at the caps. | A parsed 55 MB response, a second copy as a graph and the graphics buffers. | G-11. WS-0 items 3 and 9: about 40 MB of JavaScript heap at the default caps without references. WS-5 measured 45 MB in the product (section 8.8). WS-16 measured about 65 MB at the default caps over 400,000 rows, 129 MB for a result of 20,000 vertices and 40,000 edges, which is listed and not drawn, and 22 to 134 MB of graphics memory by window and screen (section 8.20). |
| K-11. A drawing of 5,000 vertices is a tangle however fast it is. | The picture tells little. | Neighbor emphasis and labels by size (G-4). WS-0 item 12 confirmed the tangle and found one variant that reads; Q-8 took it, and GD-2 states it. The real answer is reduction on the server, which is out of scope. WS-5's first pictures of the product's drawing at the caps show one disc of vertices at the fitted view (section 8.8). |
| K-12. A content security policy is added to the application later. | Sigma's injected `style` element or a worker address is refused. | The worker is a module of the application's own origin. D-8 removes the gesture hint; WS-0 item 5 checks what remains. |
| K-13. A graph refused for its size takes longer than today. | An analyst who narrows by trial waits longer for each refusal. | WS-17's prototype: 0.8 s for vertices and 1.6 to 1.8 s for edges at 400,000 rows, against 0.6 s before (section 8.23). As built 0.9 s and 1.4 s, and 2.0 s for a refusal that needs every sum, under WS-19's bound of 2.5 s (section 8.25). |
| K-14. Fixtures frozen again to fit the product. | A wrong answer becomes the expected one. | Section 8.22: the new answer is worked out from the source first, and a script shows that nothing but the two named members moved. |
| K-15. The drawing's own arrowhead reads two names inside the library. | A new release breaks it. | The exact pin (D-1), one module, and a row that fails when the shader does not compile. |
| K-16. The server's errors change in 21 packages at once (G-29). | Every session that touches a route meets it. | WS-28 starts when no other change of those files is pending, is converted by a tool that can run again on a new tip, and lands as soon as it passes. |
| K-17. A sentence tells more than its code did. | An outsider learns whether a hidden thing exists. | One text for each code: what has one code has one text. The texts of concealing answers are reviewed as a list of their own. |
| K-18. The pointer layer is a part of the library. | A release sets its place, and the drawing's is lost. | The exact pin (D-1), one place that sets it, and a row that measures the looked-up pixel. |

## 10. Considered and not planned

- **Cytoscape.js.** MIT, no dependencies, and already in the lockfile
  through Mermaid. It draws on the 2D canvas and so needs no WebGL, and it
  is the slower choice at this size. It was form C of Q-2, which the
  maintainer's answer set aside.
- **cosmos.gl.** MIT, with layout on the graphics processor. It needs WebGL
  too, brings further packages and is built for graphs far larger than
  the caps.
- **`d3-force` with a renderer of the project's own.** ISC. The layout is
  sound; the renderer, picking and labels would all be written here.
- **Commercial libraries.** yFiles, KeyLines, Ogma and GoJS are capable and
  proprietary, with a price per developer or per deployment. An open
  library meets the need.
- **Excluded on license.** Cosmograph (CC-BY-NC-4.0), `ccnetviz` (GPL-3.0)
  and Neo4j's visualization library (usable with Neo4j products only).
- **The Mermaid flowchart Reporting makes of a saved graph.** It is capped
  at 80 nodes and is a report figure, not a view to explore.
- **Positions computed on the server.** They would be new wire members,
  which Table 1-A makes a contract major, and NF-REQ-047b keeps layout out
  of the snapshot.
- **Positions kept between visits.** NF-REQ-068 forbids storing layout with
  a table, and the same result gives the same picture without storing
  anything (D-5).
- **Communities, centrality and other computed measures.** They would show
  an analysis the server does not own beside figures it does.
- **Image export of the drawing.** It belongs with report insertion (Design
  §16.3).
- **A three-dimensional drawing.**
- **A second judge of a graph's limits in SQL.** Counting in the database
  first would refuse sooner, and would state each limit's meaning twice.
- **The library's line held to its drawn shape in the page.** It was the
  first sketch of G-21. It would write out again the library's curves and
  loops, which the picked image already follows.
- **One popover for Network Flow and the workbook.** The workbook's
  filter, sort and column controls have their own forms and work. Joining
  them belongs to the workbook's owner, once WS-22 shows what is common.
- **The applied filters inside the query controls.** It would leave one
  command in the closed row, but the rows view keeps its controls open on a
  wide window, where the list would then always take room from the grid.
- **The interface's words in the error contract.** One source for the
  server's text and the browser's would tie each change of wording to a
  contract, and the two have different readers.

- **A drawing region that begins on a whole pixel (G-28).** It leaves the
  error of one row, and every later change above the region could undo it.
- **A correction of the library's events, or a call of its private lookup
  (G-28).** The first depends on the order of its listeners, the second on a
  name that a release may drop.
- **A text given at each place that raises an error (G-29).** About 200
  places would word 130 codes, and nothing would hold them to one wording.
- **The registry's `summary` as the text (G-29).** It tells a developer when
  a code applies. Three are longer than the 240 characters the browser
  shows, and 30 hold names of members or requirements.
- **A check in test runs that looks at each answer's text (G-29).** With
  the code's type it has nothing left to find.
- **A lint rule against reading a body in a wait, or the delayed unit run as
  a gate (G-31, G-32).** Each would be new blocking enforcement, which the
  harness's specification has to ask for first, for three places in 191
  and seven tests in 2,011. The delayed run stays a tool.

## 11. Execution record

- **2026-12-27. Plan written.** Read: the files of section 3.2, the Network
  Flow NLSpec and Design passages named there, and the published files of
  six packages in a scratch folder. One web search, on Chromium's software
  WebGL. Nothing was installed, built or run, and no product file changed.
  Check: `make lint-markdown` passed over 166 files with no fix applied,
  and its trace step reported no finding and changed no file.
- **2026-12-27. Q-2 answered: form A.** The maintainer said that analysts'
  browsers reliably have graphics acceleration. The plan stays on Sigma,
  and a browser without WebGL 2 shows the lists with a sentence. G-1, G-5,
  GD-1 and WS-S no longer wait on Q-2. Open: Q-1 and Q-3 to Q-7. Check:
  `make lint-markdown` passed.
- **2026-12-27. Q-1 and Q-3 to Q-7 answered as recommended.** Asked "Take
  my recommendations for the other six decisions?", the maintainer
  answered "Take them all". Section 6 gives each answer. No decision is
  open, and nothing is adopted. Next in order: WS-S drafts GD-1 and GD-2.
  WS-0 waits on the maintainer's word, since measurement is on hold, and
  no build has been asked for, WS-6 included. Check: `make lint-markdown`
  passed.
- **2026-12-27. GD-1 and GD-2 drafted (section 7).** Asked "Draft the
  specification units GD-1 and GD-2 now?", the maintainer answered "Draft
  them". Read whole for the drafts: the passages listed under each unit.
  Found while reading: Q-4's switch has to be tabs (Design §12.2), and
  the entry in section 6 is corrected; NF-AC-130 is in use, so the new
  criterion is NF-AC-131; the saved result viewer is named in GD-1, so
  the unit serves G-8 too. WS-0 gains item 12, the marks as GD-2 gives
  them. Neither unit is offered: both wait on WS-0. No adopted document
  and no product file changed. Check: the units check of section 7.1
  passed, failed on an altered copy as it should, and `make
  lint-markdown` passed.
- **2026-12-27. WS-0 run (sections 8.2 and 8.3).** Asked "Start the WS-0
  scratch proofs now?", the maintainer answered "Start the proofs". The
  host reset once during item 2, the maintainer wrote "the host reset,
  please continue", and the attempt at hardware graphics that was
  running was not repeated. Done: items 1 to 12. In a scratch folder
  outside the tree: the six packages, Vite, Playwright and `pngjs` from
  the public registry, and copies of the lane's container that were
  removed after each run. In a worktree of the session's own, removed
  afterwards: 28 rows, all passed, and one registered row twice with a
  temporary probe, once failing on purpose to carry the probe's report
  and once passing. Outcome: the lane draws WebGL 2 in software; D-3 is
  corrected; GD-3 is not needed; GD-1 can be offered; Q-8 is raised and
  GD-2 waits on it. Not reached: an accelerated browser and a real
  result. One slip: the measurement slice started while another
  session's slice was active; it passed, and the other session's result
  was not read. No product file changed and nothing is committed. Check:
  `make lint-markdown` passed.
- **2026-12-27. Q-8 answered and GD-2 redrafted (sections 6, 7 and
  8.2).** Asked "Take form B for Q-8, fainter and thinner lines in a
  large drawing?", the maintainer answered "Take form B". Done: 24 more
  captures of the scratch page fixed the figures (the second row
  above 1,000 lines, diameters 3 to 22 CSS px, widths 1 to 3 CSS px,
  opacity 0.25, unjoined lines left faint, no change with zoom). GD-2
  gained the sizes table, the faint-line paragraph, the label sentence,
  the two reworded contrast rows and D-AC-113. Three corrections to the
  earlier drafts came with it: GD-1's sentence that forbade any other
  derived figure was narrowed to figures of a vertex, an edge or a line;
  D-AC-111 no longer claims a cue other than color for pointed-at and
  unjoined marks; and §3.6 of Design, not weighed before, is now read
  and noted. Both units can be offered; neither is adopted. No adopted
  document and no product file changed. Check: the units check of
  section 7.1 passed and failed on an altered copy as it should, and
  `make lint-markdown` passed.
- **2026-12-27. GD-1 and GD-2 adopted (WS-S done).** Asked "Adopt GD-1
  and GD-2 into the Network Flow NLSpec and Design?", the maintainer
  answered "Adopt both". Before writing: the units check passed, the two
  target documents had no uncommitted edit, and a search found no other
  document and no typed contract that restates a changed line. Applied
  by a script that matched each quoted passage once, staged the five
  files in scratch for review, then wrote them byte for byte. Changed:
  the Network Flow NLSpec to 11.4.0 (eight parts, the status paragraph
  and NF-REQ-181); Design to 0.20.0 (three parts and the version
  paragraph); Extensions EXT-REQ-170 and the Core 00 profile row, which
  name 11.4.0; Appendix J, with one record, one ledger row and a
  later-records entry on the Unit K row. One version step of this
  tracker was corrected: Extensions keeps its own version, as in the
  three earlier Network Flow minors. Another session's uncommitted
  record sits in Appendix J beside this one. After writing: each of the
  eleven proposed blocks is in its adopted file exactly once, the added
  Design lines hold none of §2.1's excluded words, and `make
  lint-markdown` passed with no file rewritten. No product file changed
  and nothing is committed. The main line still draws no graph; WS-1
  waits on the maintainer's word.
- **2026-12-27. WS-1 built (section 8.4).** Asked "Go on with the build,
  starting with WS-1?", the maintainer answered "Do step 1, then stop:
  WS-1: build the drawing of an exploration result (adds six MIT
  packages)". Built in the worktree `.claude/worktrees/nf-graph-ws1`: the
  Drawing and Lists tabs of the Graph view's panel, the drawing's folder
  with its model, its layout in a worker and its surface, the three
  statements for a drawing that cannot be shown, the keys, the notices of
  the worker's build, six browser rows and three unit rows. Found: Sigma
  draws a line at half its `size`, so the pictures of section 8.2 showed
  lines at half their stated width (Q-9); at 1280 by 720 about 130 px of
  a drawing is in view (G-12 and Q-10); the frame has to be set before
  the marks; one existing row read the lists without choosing them. A
  mutation that survived showed a unit test that named a press it never
  made; the press was added. Two slips: early runs started while another
  session's run was active, because the guard only printed; and one
  mutation's rerun reused a run name, so it read the earlier result
  until it ran again under a new name. Nothing is committed, the main
  checkout holds none of it, and no adopted document changed. Check: the
  table of section 8.4; one row outside `check` fails for a reason that
  is the main line's; `make lint-markdown` passed on this file.
- **2026-12-28. WS-1 landed (section 8.4, "Landing").** Asked "Go on with
  the plan, starting by landing WS-1 on main?", the maintainer answered
  "Yes, continue to plan land ws-1". One commit, replayed onto the main
  line's tip and checked there, then fast-forwarded: `b3cce9846`. The
  generated render index was regenerated in the replay and, in the main
  checkout, kept with another session's pending line. No Make target ran
  in the main checkout; its `node_modules` lack the four new packages
  until `make bootstrap PART=frontend` runs there. The adopted text of
  GD-1 and GD-2 and this tracker are still uncommitted. Check: `make
  check` on the combined tree, 2,103 rows; the visual suite, 57 of 57; the
  rows listed in section 8.4; `make lint-markdown` passed on this file.
- **2026-12-28. WS-3's remainder and WS-6 built, and a WS-1 row repaired
  (section 8.5).** Under the maintainer's "Yes, continue to plan land
  ws-1", whose list named both steps after the landing. Twelve paths in
  the worktree `nf-graph-ws1`, not committed; the main checkout holds
  none of it and no adopted document changed. Found on the way: the
  landed row `graph_drawing_selection` fails in some runs, because it
  pressed single points at the edge of a hit area that the library
  resolves in cells of 2 CSS px. The product's hit area is as designed.
  A guard that did nothing was removed from the panel. Check: the tables
  of section 8.5; `make lint-markdown` passed on this file.
- **2026-12-28. WS-3's remainder, WS-6 and the row repair landed
  (section 8.5, "Landing").** The maintainer answered "Yes, land them on
  main". One commit, `d2a394a3c`, fast-forwarded. The main line had not
  moved, so the tree landed as it was checked. The generated render index
  was kept in the main checkout with another session's pending line. No
  Make target ran in the main checkout. The adopted text of GD-1 and GD-2
  and this tracker are still uncommitted. Check: the tables of section
  8.5; `make lint-markdown` passed on this file.
- **2026-12-28. Q-9 answered: form A, and WS-2 built (section 8.6).**
  Asked "Want me to start WS-2 with Design's stated line widths kept?",
  the maintainer answered "Yes, start ws-2". Sixteen paths in the
  worktree `nf-graph-ws1`, not committed; the main checkout holds none
  of it and no adopted document changed. Not landed: its labels follow
  GD-4 (section 7.4), drafted the same day and not adopted, and Q-11
  asks for it. Q-12 is raised too. Found on the way: a WS-1 defect, a
  selection's state kept on marks drawn again, repaired; five faults in
  how the browser rows read the drawing, repaired, two of them after a
  repeat of 80 runs had passed; and that the pointer raises a neighbor
  in a dense drawing, left for WS-5. Check: the tables of section 8.6;
  `make lint-markdown` passed on this file.
- **2026-12-28. Q-11 answered: form A, and GD-4 adopted (section 7.4).**
  The maintainer's instruction was "Do step 1, then stop: Adopt GD-4 into
  Design: a label stays off a vertex as busy as its own (Q-11, form A)".
  Design is 0.23.0: one sentence of §13.1 and the pass and failure cells
  of `D-AC-113`. Appendix J holds the record "Network Flow graph drawing
  GD-4", its ledger row, and a later-records entry on the row of GD-1 and
  GD-2. The recheck before applying found no adopted sentence against the
  unit. Beside the unit it found one case in which WS-2's build and
  Design differ: a label that is always drawn may cover the selected
  vertex's ring (section 8.6). Nothing was built. WS-2 is not landed, and
  Design, Appendix J and this tracker are uncommitted in the main
  checkout. Check: `make lint-markdown` passed in the main checkout with
  1645 requirements, 711 criteria and 11710 pairs, and it changed no
  file.
- **2026-12-28. WS-2 landed (section 8.6, "Landing").** The maintainer's
  instruction was "Do step 2, then stop: Land WS-2 on main: one commit,
  replayed onto main's tip and rechecked, then fast-forwarded". One
  commit, `c6d2a6e34`, fast-forwarded at 21:14 UTC after two replays: the
  main line had moved seventeen commits before the first and moved two
  more during its checks. Only the generated render index conflicted,
  once, and `make generate` rebuilt it. Every check passed on the commit
  that landed but one that was not run again there: the ten repeats of
  the eight drawing rows passed 80 of 80 on the first replay, and every
  file their units read has the same bytes in both. Two rows outside the
  drawing failed once beside two other sessions' runs and passed alone.
  The render index was kept in the main checkout with four pending
  hashes of other sessions. No Make target ran in the main checkout. Not
  run on either replay: the thirty mutations and a whole `make check`.
  Design 0.23.0, Appendix J and this tracker are still uncommitted. The
  case of the selected vertex's ring is open. Check: the table of that
  passage; `make lint-markdown` passed on this file.
- **2026-12-28. WS-4 built, not landed (section 8.7).** The maintainer's
  instruction was "Do step 3, then stop: WS-4: draw saved graph results
  in the Graph view". Built in the worktree on `9ef245566`: 26 paths,
  uncommitted. The saved result viewer shows the drawing under the same
  two tabs through one component that it shares with the exploration
  panel, and both read a result through one index. Three defects were
  repaired on the way: WS-1's stale statement of a selection outside the
  view, the saved graphs panel moving its result when the drawer opened,
  and WS-2's unused export, which fails the dead-code gate on the main
  line until this lands. Two goldens were replaced through the update
  target for the viewer's two tabs. Checks on the final tree: the
  affected part of `check` (202 rows), the 42 Network Flow browser rows,
  the visual suite twice (57 of 57), the four rows of other owners, the
  saved measurement row, the 16 other reached rows and 21 mutations, all
  as section 8.7's tables say; the new browser row passed 10 of 10
  before the last three repairs. Raised: Q-13 and Q-14, and six
  readings. Not run: a whole `make check`, and 570 browser rows of other
  owners. The main line moved to `d8ecb0f3f` during the checks and
  changes eight of the paths; nothing was run on that tip. Check:
  `make lint-markdown` passed in the main checkout with 1646
  requirements, 712 criteria and 11711 pairs, and it changed no file but
  this one, which was being written.
- **2026-12-28. WS-4 landed (section 8.7, "Landing").** The maintainer's
  instruction was "Do step 4, then stop: Land WS-4 on main: one commit,
  replayed onto main's tip, goldens retaken, rechecked, fast-forwarded".
  One commit, `394d40aa2`, fast-forwarded at 00:00 UTC on 2026-12-29
  (19:00 on 2026-12-28 on the host's clock) after one replay onto
  `d8ecb0f3f`. Three paths conflicted and took the main line's copy: the
  render index, rebuilt by `make generate`, and the delete dialog's
  golden with its manifest line, retaken on that tip after review. The
  saved result's golden held unchanged there. Every check of the
  passage's table passed on the commit that landed, among them the
  affected part of `check` (202 rows), the 42 Network Flow browser rows,
  the visual suite twice and the new row 10 of 10. No pending file of
  another session was on the commit's paths. No Make target ran in the
  main checkout. Not run on the replay: the 21 mutations, a whole
  `make check` and 570 browser rows of other owners. Design 0.23.0,
  Appendix J and this tracker are still uncommitted. Open: the six
  readings, Q-13 and Q-14. Check: the table of that passage;
  `make lint-markdown` passed on this file.
- **2026-12-28. WS-5 built and run (section 8.8).** The maintainer's
  instruction was "Do step 5, then stop: WS-5: prove the drawing at its
  caps (includes the 400,000-row measurement now on hold)", which also
  ends the hold of 2026-12-27 on that measurement. Two informative
  measurement rows in the worktree `nf-graph-ws1` at `394d40aa2`, in
  seven paths and no product source: the server's row over 400,000 rows
  of export width, and the browser's row over a result at the caps.
  Figures of record, on this host: the graph answered in 5.6 s at one
  processor, in 28.5 MB; the drawing was finished 5.9 s after the press,
  and a picture then cost about 0.3 s, in software. G-10's criterion is
  met. Found: what the graph read's whole rows and its sort cost, an
  answer sent uncompressed, a fitted view at the caps that is one disc,
  and a press there that falls in ten or more hit areas. Raised: G-13
  and Q-15 to Q-17. Section 1, the workstream table and risks K-5, K-7,
  K-10 and K-11 are brought up to the figures. A first form of the
  browser's instrument timed the gap between frames and was wrong; it
  was replaced before any figure was recorded here. Checks on the final
  tree: `make generate`, `make format`, five lints, three source checks,
  the affected part of `check` (71 rows), both rows again, and the
  browser's row six times of six. Three mutations, each failing the row or
  rows that name it. Not run: a whole `make check`. Not proven: an
  accelerated browser, and 400,000 rows through the browser as one run.
  Nothing is committed and nothing landed. Check: `make lint-markdown`
  passed in the main checkout and changed no file but this one.
- **2026-12-28. WS-5 landed (section 8.8, "Landing").** The maintainer's
  instruction was "Do step 6, then stop: Land WS-5 on main: one commit of
  the two measurement rows, replayed onto main's tip and rechecked". One
  commit, `06ecfb6c6`, fast-forwarded at 01:54 UTC on 2026-12-29 (20:54
  on 2026-12-28 on the host's clock) after two replays: onto `d90c4b65c`
  without conflict, and onto `c8e96db84`, where the render index took
  the main line's copy and was rebuilt by `make generate`. Every check
  of the passage's table passed on the commit that landed: generation,
  format, five lints, three source checks, the affected part of `check`
  (71 rows) and both measurement rows. The render index was pending in
  the main checkout with another session's hash, which the landing
  kept. No Make target ran in the main checkout. Not run on the replays:
  the three mutations, the six repeats and a whole `make check`. Design
  0.23.0, Appendix J and this tracker are still uncommitted. Open: G-13
  and Q-15 to Q-17. Check: the table of that passage; `make
  lint-markdown` passed on this file.
- **2026-12-28. Q-10 and Q-13 answered, and GD-5 adopted (sections 6
  and 7.5).** The maintainer's instruction was "Do step 7, then stop:
  WS-7: room for the Graph view, once Q-10 and Q-13 are answered and a
  Design unit is adopted". A probe on the main line's `3b75c0d26` gave
  the baseline of section 8.9 first. Asked with those figures, the
  maintainer answered Q-10 "Always (Recommended)" and Q-13 "Like
  exploration (Recommended)", and then "Adopt GD-5 (Recommended)" to the
  unit that states both. Design is 0.25.0 with two paragraphs of §13.1
  and `D-AC-117`, under the Appendix J record "Network Flow graph
  drawing GD-5". G-12's pass condition, a least of 24rem at every size,
  could not be met and is replaced by the criterion. Design, Appendix J
  and this tracker are uncommitted in the main checkout. Check: `make
  lint-markdown` passed there and changed no file but these.
- **2026-12-29. WS-7 built, not landed (section 8.9).** During the build
  the maintainer wrote "Maybe do something about the enormous amount of
  wasted space at the top of the graph display. Why are there so many
  separate ribbons for each control?", and the build answers both
  instructions. Eight rows of the workspace above a drawing became
  four: the name, the table tabs and the commands in one; the views and
  the import facts in one; the query band, closed in the Graph view at
  every size, with the two surface tabs as its lead; and the
  presentations' bar with `Fit`. The Graph view and the saved result
  viewer fill the work area, which does not scroll, and the viewer is
  three parts side by side. At 1280 by 720 the region is 468 px tall in
  the Graph view and 420 in the viewer, for 120 and 123 in view. The
  merged rows also change the rows view and the rejected view, which is
  this plan's reading of the instruction. Seven defects of the build
  were found and repaired before this record, one of them a hazard the
  fitted region made: a build that ended moved every mark of a shown
  drawing. Raised: Q-18. Ten goldens replaced, every Network Analysis
  one. Checks on the final tree: format, three lints, two source checks,
  the affected part of `check` (202 rows), the 42 browser rows of
  Network Flow, eight of other owners, 35 rows outside `check`, five
  measurement rows, three rows ten times each, and the visual suite
  twice after the update. Twenty-two mutations, each failing a row that
  names it, and one more that passed and was replaced. The dead-code
  pass has
  one finding, not this change's, which the main line has since
  removed. Not run: a whole `make check`, and 566 browser rows of other
  owners. Not proven: an accelerated browser, a temporal result and a
  result with notices at the eight sizes. Nothing is committed and
  nothing landed; the main line moved to `3d0de61d1` meanwhile, so a
  landing replays onto it. Check: `make lint-markdown` passed in the
  main checkout and changed no file but this one.
- **2026-12-29. WS-7 landed (section 8.9, "Landing").** The maintainer's
  instruction was "Do step 8, then stop: Land WS-7 on main: one commit,
  replayed onto main's tip, goldens retaken, rechecked, fast-forwarded".
  One commit, `90e312b81`, fast-forwarded at 13:14 UTC (08:14 on the
  host's clock) after five replays: the main line moved six times
  meanwhile, by other sessions' commits. The render index conflicted
  twice and was rebuilt by `make generate`; the other 32 paths are byte
  for byte the commit of the build. The whole round of checks passed on
  the second and the fourth replay, the fourth after a backend commit of
  91 paths: the affected part of `check` (202 rows), the 42 Network Flow
  browser rows, eight of other owners, 35 rows outside `check`, five
  measurement rows, three rows ten times each, the dead-code pass and
  the visual suite. The commit that landed differs from the fourth
  replay in four documents of the main line, which no unit reads, and
  the short round passed on it. No golden was retaken: on the main
  line's tip the visual suite passed with the ten goldens of the build
  and the update changed no file. One pending input hash of another
  session in the main checkout's render index was kept. No Make target
  ran in the main checkout. Not run on the replays: the 22 mutations, a
  whole `make check` and 566 browser rows of other owners. Design, now
  0.25.1 there by another plan's unit, Appendix J and this tracker are
  still uncommitted. Open: WS-7's readings and Q-18. Check: the table
  of that passage; `make lint-markdown` passed on this file.
- **2026-12-29. WS-V, the closing validation (section 8.10).** The
  maintainer's instruction was "Yes, continue the plan". On the main
  line's `90e312b81`, with nothing uncommitted: the `beyond-check` suite
  (808 rows; a first run lost one browser group of 37 rows to a port
  that another session's run took, and the second run passed all 808),
  the twenty rows of `ci` that neither it nor `check` holds, the visual
  suite twice (57 of 57) and last one `make check` (409 units, 2,112
  rows). Every row of `ci` that the plan's 76 paths reach has run there
  and passes; `make ci` itself did not run. A strict comparison of all
  275 goldens with fresh captures: the ten Network Analysis goldens are
  pixel for pixel the product, and the 55 that differ by more than 12
  levels are other owners', each already named in another plan's
  tracker. No product file changed. Every workstream is done. Open: the
  questions and readings listed at the end of section 8.10, and the
  commit of the adopted text and this tracker. Check: `make
  lint-markdown` passed in the main checkout and changed no file but
  this one.
- **2026-12-29. The adopted text and this tracker committed.** The
  maintainer's instruction was "Commit the plans adopt text and
  tracker". One commit, the one that adds this file, holds six files:
  the Network Flow NLSpec at 11.4.0 with its pin in the Extensions
  NLSpec and its row in Core 00 (GD-1), Design (GD-2, GD-4 and GD-5),
  Appendix J (three records, three ledger rows and one later-records
  entry on the row of Unit K) and this tracker. The NLSpec, the pin and
  the row held this plan's lines only. Design and Appendix J also hold
  other plans' pending text in the main checkout, which stays out: each
  committed copy is the main line's copy plus this plan's lines. Both
  were compared with the staged copies of the three adoptions. Design
  gains their 161 lines and no other. Appendix J gains their 206, the
  two lint sentences written after them and the row of Unit K.
  **In the committed Design the version paragraphs go 0.19.1, 0.20.0,
  0.23.0, 0.25.0 and 0.25.1.** The line `version: 0.25.1` and the last
  of those paragraphs came with another plan's commit of the same day
  (AL-6, `e6ffef900`), which this commit follows. The units adopted
  between this plan's are another plan's: OS-34 and OS-35 as 0.21.0,
  OS-33 as 0.22.0 and OS-36 as 0.24.0. They are still uncommitted, with
  criteria `D-AC-114` to `D-AC-116`. The records of GD-4 and GD-5 name
  the versions the working copy held at their rechecks, 0.22.0 and
  0.24.0, and give the lint's
  counts of the main checkout at adoption, which held another plan's
  pending requirement and criterion. Check: `make lint-markdown` passed
  on the tree to be committed, in the worktree `nf-graph-ws1`, with the
  counts of the main line before it (1,646 requirements, 712 criteria,
  11,711 pairs), and left Appendix F as it was. It passed in the main
  checkout too.
- **2026-12-29. The remaining work set out for another thread (section
  8.11).** The maintainer's instruction was "Update the tracker with all
  of the remaining work streams left in the plan for another thread to
  finish the work". Every open item of sections 8.4 to 8.10 was read
  again and is now a workstream, WS-8 to WS-16 with a closing WS-V2, in
  the table of section 8 and in section 8.11. Six gaps are new in
  section 5, G-14 to G-19, and G-13 has its workstream. Each workstream
  names the decision it waits on (Q-12, Q-14 to Q-18), whether it needs
  a Design unit, where its code and rows are, and what proves it done.
  The open items were checked against the main line at `3c93b9580`: no
  commit after `90e312b81` changes Network Flow source, and no other
  plan's tracker in the main checkout takes up any of them. Nothing was
  built and no decision was answered. Committed the same day on the
  maintainer's word ("Yes, commit the updated tracker to main"), this
  file alone. Check: `make lint-markdown` passed in the main checkout
  and on the tree to be committed, and changed no file.
- **2026-12-29. Four decisions answered, WS-13 built and three Design
  units drafted (sections 6, 7.6 to 7.8 and 8.12).** The maintainer's
  instruction was "Start the next phase of a plan on a work tree". Asked
  the four decisions that hold workstreams, the maintainer took the
  recommended form of each: Q-16 form A, Q-15 a new form D, Q-12 form A
  and Q-14 form A. Form D replaced the form B this tracker had
  recommended, once the library was read. Built in the worktree
  `nf-graph-ws1`: the graph read's nineteen columns as a type of their
  own, and the table bound the statement lacked. Drafted, each to be
  adopted by name: GD-6, GD-7 and GD-8. New in section 5: G-20. Not
  done: no unit is adopted. Another session's run was on the host during
  the measurement. Landed the same day on the maintainer's word "Commit
  ws13 and land it on main", in the commit that adds this entry,
  replayed onto `b30023381` and rechecked there (section 8.12).
  Check: `make lint-markdown` passed in the worktree.
- **2026-12-29. GD-6, GD-7 and GD-8 adopted (sections 7.6 to 7.8).** The
  maintainer's instruction was "Do step 1, then stop: Adopt GD-6, GD-7
  and GD-8 into Design". The recheck before the write found a fault in
  GD-6 as drafted, put to the maintainer with both wordings; the answer
  was "The corrected one (Recommended)". Applied in the main checkout
  over `4d1be5ae1`: Design 0.28.0 from 0.27.0, with `D-AC-118` to
  `D-AC-120`, and the Appendix J record "Network Flow graph drawing
  GD-6, GD-7 and GD-8". No adopted sentence changes, and no code,
  contract or generated file. WS-8, WS-9 and WS-10 can start and are not
  started. Check: `make lint-markdown` passed in the main
  checkout, beside another session's pending text, and changed no file.
  Committed the same day on the maintainer's word ("Do step 1, then
  stop: Commit the adopted Design text, its record and the tracker on
  main"), in the commit that adds this entry.
- **2026-12-29. WS-8 built (section 8.13).** Started on the maintainer's
  "ok, restart" to "Start WS-8 once the host is back?". The drawing finds
  the vertex under the pointer itself, by GD-6's rule, and the library is
  asked for lines only. New: the browser row `graph_drawing_answer`, and
  G-21 in section 5. The selection and faint-lines rows have their room
  on the time limit. Built in the worktree `nf-graph-ws1` on `43e8ca6f9`.
  Check: section 8.13, and `make lint-markdown` passed in the worktree.
- **2026-12-29. WS-8 landed (section 8.13).** On the maintainer's "Do step
  1, then stop: Land WS-8 on main: one commit, replayed onto main's tip,
  rechecked, fast-forwarded". Replayed twice, since the main line moved
  during the first round of checks. That round found an unlisted source
  file and a row that depended on the layout; both are repaired in the
  same commit. Next: WS-9, which waits for its own word.
- **2026-12-29. WS-9 built (section 8.14).** On the maintainer's "Do step
  2, then stop: WS-9: a label moves left of its vertex at the edge, and
  stays off the selected ring (GD-7)". A label takes the left of its
  vertex where the region cuts it on the right, no other label covers the
  selected vertex's ring, and the labels are chosen again as the view
  moves. New: the browser row `graph_drawing_labels`. The picture reader
  names a label's side. An existing row caught a fault of the first build
  on a bucket change, which is repaired. Built in the worktree
  `nf-graph-ws1` on `357127ae1`. Check: section 8.14, and
  `make lint-markdown` passed in the worktree.
- **2026-12-30. WS-9 landed (section 8.14).** On the maintainer's "Yes
  continue the plan". Replayed onto `2dbe9dd8e` and checked again there.
  Next: WS-10.
- **2026-12-30. WS-10 built, not landed (section 8.15).** On the
  maintainer's "Yes continue the plan". The saved result viewer holds a
  selection by the rules of unsaved exploration, through the same code: a
  bucket change ends it, its drawer names it with its temporal context,
  and a selection on a list page not shown is said to be off-page and can
  be revealed. New: the browser row `graph_drawing_saved_buckets`, the
  first to open a saved temporal result. Built in the worktree
  `nf-graph-ws1` on `bb40135e4`. Check: section 8.15, and
  `make lint-markdown` passed in the worktree. Next: its landing, then
  WS-11, which waits on Q-18.
- **2026-12-30. WS-10 landed (section 8.15).** On the maintainer's "Do step
  1, then stop: Land WS-10 on main: one commit, replayed onto main's tip,
  rechecked, fast-forwarded". Replayed onto `d63bfd790` and checked again
  there. Next: WS-11, which waits on Q-18.
- **2026-12-30. WS-11 built, not landed (section 8.16).** On the
  maintainer's "Do step 1, then stop: WS-11: rows that come and go above a
  saved result, once Q-18 is answered", and their answer to Q-18, "Above,
  but compact". Measured first: the row as built left the drawing no block
  size at 768 by 640 with the drawer open. New: the browser row
  `graph_drawing_saved_paused`. Built in the worktree `nf-graph-ws1` on
  `1dc561689`. Check: section 8.16, and `make lint-markdown` passed in the
  worktree. Next: its landing, then WS-12.
- **2026-12-30. WS-11 landed (section 8.16).** On the maintainer's "Do step
  1, then stop: Land WS-11 on main: one commit, replayed onto main's tip,
  rechecked, fast-forwarded". Replayed onto `e207c46c3` and checked again
  there. Next: WS-12.
- **2026-12-30. WS-12 measured, its row built, not landed (section
  8.17).** On the maintainer's "Do step 1, then stop: WS-12: measure the
  Graph view's room in the states not measured yet". Found: a saved
  temporal result has no drawing at 768 by 640 beside the drawer, against
  `D-AC-117`. Raised: Q-19, G-22 and G-23. New: the browser row
  `graph_view_room_states`. No product file changed. Built in the worktree
  `nf-graph-ws1` on `7300d7950`. Check: section 8.17, and `make
  lint-markdown` passed in the worktree. Next: its landing, then the merge
  of rows once Q-19 is answered.
- **2026-12-30. WS-12's measurement landed (section 8.17).** On the
  maintainer's "Do step 1, then stop: Land WS-12 on main: the new browser
  test and its record, no product change". Replayed onto `de1142cb7` and
  checked again there. Next: the merge of rows, once Q-19 is answered.
- **2026-12-30. Q-19 answered with form A and built, not landed (section
  8.18).** On the maintainer's "All four changes". A saved temporal result
  keeps its drawing at every supported size, with its updates paused as
  well. Four goldens replaced. Built in the worktree `nf-graph-ws1` on
  `87d526943`. Check: section 8.18, and `make lint-markdown` passed in the
  worktree. Next: its landing.
- **2026-12-30. The merge of rows landed (section 8.18).** On the
  maintainer's "Do step 1, then stop: Land the four changes on main: one
  commit, replayed onto main's tip and rechecked". Replayed onto
  `a1ef8c6ae` and checked again there. Next: WS-14, once Q-17 is answered.
- **2026-12-30. Q-17 answered with form A, and WS-14 written up (section
  8.19).** On the maintainer's "Do step 1, then stop: WS-14: write up the
  graph answer's size for the platform's owner; builds nothing (Q-17)".
  Section 21 of the cross-owner tracker holds the figures, the reason and
  the open questions. No code changed. Check: `make lint-markdown` in the
  worktree. Next: WS-16, whose first item needs the maintainer's browser.
- **2026-12-30. WS-16 run but for its first item, and three faults
  repaired (section 8.20).** On the maintainer's "Do step 1, then stop:
  WS-16: the proofs no run has reached, the first one in your own
  browser". 400,000 rows go through the browser in one run, 7.1 s from the
  press to the picture in software. On a screen of two device pixels to a
  CSS pixel the selected ring closed on its vertex, vertices were half a
  pixel small, and a window moved to such a screen drew at the wrong
  scale; all three are repaired in the worktree `nf-graph-ws1` on
  `ce4faefff`, uncommitted. Raised: G-24. New rows:
  `graph_drawing_pixel_ratio` and `graph_drawing_superseded`. Check:
  section 8.20, and `make lint-markdown` in the worktree. Next: the
  maintainer opens the page of the first item, and the landing.
- **2026-12-31. WS-16's three repairs landed (section 8.20).** On the
  maintainer's "Land the three screen repairs on main". Replayed onto
  `99f88d6f1` and checked again there. Next: the first item, when the
  maintainer opens the page; then WS-15 if its figure calls for it, and
  WS-V2.
- **2026-12-31. WS-V2, the closing validation (section 8.21).** On the
  maintainer's "Once it lands, continue the plan with WS-V2". On
  `97801d69c`: 1,836 rows of `ci` that the work reaches, one `make check`
  and seven measurement rows pass, with nothing run twice. One golden of
  this plan holds a stray speck of two pixels. Check: section 8.21, and
  `make lint-markdown` in the worktree. Next: the maintainer opens the page
  of WS-16's first item, whose figure decides WS-15.
- **2026-12-31. WS-16's first item run, and WS-15 decided (section
  8.20).** The maintainer ran the page in their own accelerated browser and
  sent its figures. A drawing at the caps moves at the browser's own pace,
  and a selection is drawn within 73 to 130 ms. WS-15 is therefore not
  built, and G-19 is closed. Check: section 8.20, and `make lint-markdown`
  in the worktree. Next: nothing of section 8. The open items are at the
  head of this document.
- **2026-12-31. The remediation of G-20 to G-26 planned (section 8.22).**
  Read: the server's composers and error answers, the browser's failure
  texts, lists and table strip, the library's arrowhead, and the governing
  text of each. One scratch test ran, on the row composer. Found on the
  way: the server sends an error's code as its text (G-25), and four opened
  lists ignore Escape (G-26). No product file changed. Check:
  `make lint-markdown` in the worktree, and the units' quotes found once
  each in the adopted files. Next: WS-17, on the maintainer's word.
- **2026-12-31. WS-17 done (section 8.23).** Every cause of G-20 to G-26 is
  confirmed on today's build, each by a check that fails. A refused graph
  over 400,000 rows takes 0.8 to 1.8 s in form A of Q-20. Found on the way:
  a line from a vertex to itself is not drawn when it has an arrowhead
  (G-27), with a repair that works in scratch. No product file changed.
  Check: `make lint-markdown` in the worktree. Next: WS-18, on the
  maintainer's answers to Q-20 to Q-22 and their adoption of GD-9 to GD-12
  by name.
- **2026-12-31. WS-18 done (sections 7.9 to 7.12).** On the maintainer's
  "Do step 18, then stop". Q-20 is answered "Rows first (Recommended)", Q-21
  "Our own arrowhead (Recommended)" and Q-22 "Yes, fix it here
  (Recommended)", and GD-9 to GD-12 are adopted by name: Network Flow 11.6.0
  and Design 0.30.0, with one Appendix J record. The recheck before the
  questions corrected GD-9, GD-10 and GD-11. No product file changed. Check:
  `make lint-markdown` in the worktree, and a script that undoes the
  adoption and finds the earlier text. Next: WS-24's loop, WS-19 or WS-21,
  on the maintainer's word.
- **2026-12-31. WS-24 built and landed (section 8.24).** On the maintainer's "Do step
  2, then stop". A line from an address to itself is drawn whole, by a path
  of the drawing's own, and an arrowhead answers 4 px about its drawn edge
  (G-27, G-21). Found on the way: a line's hit area can lie 1 px beside its
  picture (G-28). Check: section 8.24. Next: WS-19 or WS-21, on
  the maintainer's word.
- **2026-12-31. WS-19 built (section 8.25).** On the maintainer's
  "Do step 1, then stop". The server has one row composer and one judge of a
  graph's limits, which names the first limit exceeded whatever order the
  rows are read in (G-20). `NF-FIX-008` and `NF-FIX-028` are frozen again;
  `NF-FIX-018`, which the plan named, did not have to be. Check: section
  8.25. It landed with WS-20.
- **2026-12-31. WS-20 built, and WS-19 and WS-20 landed (section 8.26).** On
  the maintainer's "Do step 1, then stop", twice. Each of the 31 errors that a Network Flow route
  answers has a text to read, from one table (G-25), and the platform's
  answer to a malformed identifier reads the same table. Eleven fixtures are
  frozen again, two of them together with WS-19. Found on the way: other
  owners' answers send their code as the text (G-29). Check: section 8.26.
  Next: WS-21, on the maintainer's word.
- **2026-12-31. WS-21 built and landed (section 8.27).** On the maintainer's
  "Do step 1, then stop", twice. The page words every Network Flow failure itself, from the
  typed code and reason, names a refused graph's limit and a way under it,
  offers `Retry graph` only where it can help, and gives an earlier graph
  back after a refusal (G-24). Check: section 8.27. Next: WS-22, on the
  maintainer's word.
- **2027-01-01. WS-22 built and landed (section 8.28).** On the
  maintainer's "Start WS-22, the four opened lists" and "Do step 1, then
  stop". One part opens the four lists of Network
  Analysis over the view, placed by one rule from their own control, and
  Escape closes each alone (G-23, G-26). Check: section 8.28. Next: WS-23,
  on the maintainer's word.
- **2027-01-01. WS-23 built and landed (section 8.29).** On the maintainer's
  "Do step 1, then stop" and "Land WS-23 on main". The strip of tables uses
  the workspace's shared tab list, which keeps the chosen tab whole in view
  by scrolling the strip alone (G-22). Found on the way: the strip cuts the
  focus ring of its tabs (G-30). Check: section 8.29. Next: WS-V3, on the
  maintainer's word.
- **2027-01-01. G-30 built (section 8.30).** On the maintainer's "Fix G-30
  first, then run WS-V3". The strip of tables leaves room for the focus ring
  of its tabs. Check: section 8.30. Next: WS-V3 on the same tree.
- **2027-01-01. WS-V3 done (section 8.31).** On the maintainer's "Fix G-30
  first, then run WS-V3". On `854e3e832` with G-30's repair in the tree:
  2,483 rows that the plan's changes reach, the visual suite, `make check`
  and seven measurement rows pass, and nothing failed. G-30 and this record
  landed in one commit on the maintainer's "Yes, Land the focus ring fix and
  WS-V3's record on main". Nothing of the plan is left.
- **2027-01-01. Plan written for G-28, G-29, G-31 and G-32 (section 8.32).**
  At the maintainer's "Plan a comprehensive end-to-end solution to these
  outstanding issues". Probed in scratch: where the library looks up the
  pointer at four screen scales, a wait whose answer the page drops, and the
  whole unit suite with React's scheduler delayed. The remedy recorded for
  G-28 would not have worked and is replaced. Five more tests with the
  picker's habit were found, and one more in its own file. No product, test
  or adopted text is changed. Next: WS-25 or WS-26, on the maintainer's
  word.
- **2027-01-01. WS-25 built and landed (section 8.33).** At the
  maintainer's "Yes, Start the plan with WS-25, the tests that fail by their
  own timing". G-31 and G-32 are repaired: one helper for waits that read an
  answer, and nine unit tests that wait for what they read. A tenth test had
  met a fault of the product, G-33, by which a tag could go to other
  Timeline records than the ticked ones; it is repaired with a test of its
  own. The HTTP change that WS-28 waited for is on `main`. Landed in one
  commit on the maintainer's "Land WS-25 on main, then continue with
  WS-26". Next: WS-26.
- **2027-01-01. WS-26 built and landed (section 8.34).** On the
  maintainer's "Land WS-25 on main, then continue with WS-26" and "Land
  WS-26 on main, then continue with WS-27". The library's pointer layer lies
  over the picture's pixels, and one measure of the pointer serves lines and
  vertices. Next: WS-27, which waits on Q-23 and GD-13.
- **2027-01-01. WS-27 done and landed (section 8.35).** The maintainer
  answered Q-23 with form A and adopted GD-13: an error's text is never its
  code, in an answer and in a failed job. It is in Core 01 and Core 04,
  AC-723. Landed on "Land WS-27 on main, then continue with WS-28". Next:
  WS-28.
