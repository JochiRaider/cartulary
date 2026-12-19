# Report builder end-to-end fixtures tracker

**Audit remediation complete.** [FX-65 through FX-69](#audit-validation-and-handoff) closed A-01 through A-04. All 19 functional browser cases passed uncached. The final standard gate passed all 2,077 planned rows.

**K-5 release scenarios complete.** [FX-62 through FX-64](#k-5-release-validation-and-handoff) passed all seven release-check rows. The three package scenarios rendered the shared investigation map twice each. All six PDFs matched byte for byte.

**Visual promotion safeguard complete.** [FX-56 through FX-61](#visual-golden-promotion-validation-and-handoff) closed the rejected update in §12. Registry rejection blocked all screenshot groups and the finalizer. All 270 PNGs and the manifest remained byte-identical. The ordinary visual suite and cold `beyond-check` passed.

[FX-55](#pdf-alignment-validation-and-handoff) closed the 1 px alignment follow-up for [all six shared decks](#five-remaining-shared-decks), including the [four-step investigation map](#four-step-investigation-map). All 14 reveal pages and seven completed slides matched at zero whole-page offset. No measured region exceeded 1 CSS pixel. The [WS-114 briefing](#ws-114-briefing-redesign) remains a separate capture.

Execution started on 2026-12-19 at `51b65f26a`. The historical measurements
below describe the plan at `8e4639d45` plus the staged builder. Section 11
controls execution order and completion. Each row depends on the preceding
work being accounted for. Record results before moving to the next row.

This tracker records one frozen fixture corpus for the report builder and Report
Composition, a library that seeds it into a running stack, and the browser
scenarios that use it. The sources were the seed kit in `temp/cartulary-report-builder-seed` and the sample
slides in `temp/story-slide-samples.pdf`.

## 1. Outcome

A browser test gets a real incident in one call: hosts, accounts, Timeline
events with their links, screenshots in three image formats attached to those
events, and a deck bound to them. It checks what it sees against expected
results held as data beside the fixture.

Acceptance requires all of the following.

- the corpus is admitted by a manifest that pins every byte, and a changed,
  missing or unlisted file fails admission before a browser starts;
- the seeding library builds either dataset through public routes only, and
  stops on a missing record, a wrong incident or a digest mismatch;
- the eight original scenarios in §6 pass against the corpus, including
  the two migrated tests, and each has a recorded negative control;
- E-9 verifies confidentiality in both page modes and the inspector
  rejects the disclosure controls recorded in §14;
- one `make check` passes on the final tree.

## 2. Authority and working rules

- The [Report Composition NLSpec](../report-composition-nlspec.md) (initially 2.6.0)
  governs behavior. The [Testing Harness NLSpec](../testing-harness-nlspec.md)
  governs fixtures, rows and cache keys. Q-6 and Q-7 authorize the corrections recorded in Appendix J.
  REQ-RC-084 requires no fixture corpus; building one is a choice.
- Tests never read `docs/` or a README. The corpus root holds no README,
  because a row's `fixture_input_roots` put every file below the root into its
  cache key.
- Fixtures are seeded through public routes, as the product stores things.
  The one exception is the harness custody-fault route, which existing tests
  already use to quarantine a file.
- Never hand-edit generated outputs. Change the authored input and run
  `make generate`.
- Each work item runs the smallest rows that cover it. No source edits while
  a harness run is in flight.
- When an expected value and the product disagree, the NLSpec decides which
  one is wrong. Record each case in section 11. Never loosen an expectation to
  make a run pass.
- Nothing is committed or pushed unless the owner asks.
- Update section 11 after each work item.

Identifiers: owner decisions Q-n, scenarios E-n, work items FX-nn, risks K-n.

## 3. Baseline before implementation (measured 2026-12-19)

### 3.1 Original tests

- `module.reportcomposition` has 90 rows: 58 Vitest, 17 Go and 15 Playwright.
  The Playwright rows are 12 functional tests in
  `apps/web/e2e/report-builder.spec.ts` (2,043 lines), one accessibility row,
  one visual row and one typing measurement.
- Every browser test builds its own data inline. The only image is a
  generated PNG of four color bands with no metadata. No browser test uses a
  JPEG, a GIF, a WebP file, a quarantined file, another incident's record, a
  retired deck or `Copy slide and dim the rest`.
- `contracts/report-composition/fixtures/` holds the six shared decks of
  RC-FIX-101. Go, the slide kit and the renderer read them. No browser test
  does, although the build tracker (§11.2) meant them for browser tests too.
- The four image blocks of those decks name files by SHA-256, and no file
  with those digests is in the repository. Each consumer makes a stand-in PNG.
- Their three `sources` entries name the field `summary`, which the builder
  does not serve; the builder's event field is
  `timeline.activity_synopsis_text`. The three digests are the SHA-256 of
  `Phishing reaches two people. MFA stops one.`, `Attacker returns through
  the beacon` and `Admin hash reused on the domain controller`.
- The shared decks give 7 pages by slide and 14 by step in all (before-after
  2 and 3, full-map 1 and 4, key-step 1 and 2, overlap 1 and 2, sequence 1
  and 2, text-only 1 and 1).
- At baseline there was no PDF rasterizer. FX-53 added a pinned test-only reader.

### 3.2 The seed kit

`temp/cartulary-report-builder-seed` holds 26 files in 1.4 MB. It describes a
synthetic identity incident: seven failed sign-ins and one success in 21
seconds, then a later sign-in from a managed device.

| Check made for this plan | Result |
| --- | --- |
| All 26 entries of `SHA256SUMS` | Verify |
| `deck.template.json` through the slide kit's reader, with its five `BIND_` references replaced by identifiers | Admitted: 6 slides, 16 blocks |
| Pages from the slide kit's `deckPages` | 6 by slide and 10 by step, as `expected/export.json` says |
| Each `BIND_` placeholder | Appears exactly once |
| Probe pixel (980, 96) of `sign-ins.png` | (255, 63, 174), as expected |
| That pink in `sign-ins.png` | 296 pixels, all inside the cover |
| That pink in `replacement.png` | 296 pixels, all inside the cover to re-apply, none inside the old one |
| `result-strip.gif` | Two frames; the second is mostly (99, 51, 148) |
| Map counts recomputed from `records/events.csv` | 13 boxes, 24 lines, 6 circles and 11 spokes, as `expected/map.json` says |
| Image metadata | Both PNGs carry gamma, sRGB and resolution chunks; both JPEGs are baseline with a JFIF density |

At baseline the following items needed attention.

- The kit cited NLSpec 2.4.0. The baseline used 2.6.0 and FX-S1 adopted 2.6.1.
- Its README says the expected values were never measured in a running
  deployment. They are predictions until section 6 runs.
- `expected/export.json` gives no `image_reason` for the WebP case.
- `optional/kev-headlines.csv` has CRLF line ends. `.gitattributes` already
  keeps fixture CSV bytes as they are.
- `temp/` is ignored by Git, so none of the kit is in the repository yet.

### 3.3 The story samples

`temp/story-slide-samples.pdf` has five pages. They are four of the six
shared decks as first sketched, drawn outside the product's renderer: the
full map, the key step, before and after (two pages) and the overlap. The PDF
holds four screenshot pictures: an endpoint alert (1040 × 410), a DC01 system
log (1040 × 360), a VPN sign-in log (1040 × 344) and a proxy log
(1040 × 344). These are the pictures the shared decks' image blocks stand
for. The key-step deck crops its endpoint alert at y = 40 with height 410, so
that original was at least 450 pixels high.

### 3.4 The pattern to follow

`fixtures/ir-incident/v1` is the model: a `manifest.json` checked by a
registered schema, an admission module (`tools/harness/fixtures/ir-incident.mts`)
that copies only listed, verified files into the test's output directory, a
Vitest row that proves admission refuses a changed file, and browser rows
that declare `fixture_input_roots`.

## 4. Owner decisions

The owner resolved Q-1 through Q-8 on 2026-12-19 and subsequently requested the general golden refresh.

| ID | Decision | Resolution | Waits on it |
| --- | --- | --- | --- |
| Q-1 | May third-party material enter the repository: LogTriage log samples (CC BY 4.0), one Microsoft Fluent Emoji WebP and one PNG (MIT)? | Yes, with `provenance.json`, the license texts and an attribution file in the corpus. The deck's first slide already carries the credit. Leave out what no scenario uses: three of the four icons and the CISA headlines. | Phase 1 |
| Q-2 | Where do the four story screenshots come from? | Extract the four pictures from the sample PDF and add a 40-pixel band above the endpoint alert so that its crop keeps the picture. | FX-13 |
| Q-3 | May the shared decks be corrected: four `file_sha256` values to the real files' digests, and three `sources` fields to `timeline.activity_synopsis_text`? | Yes. A digest then proves something, and the decks open in the builder without offers. | FX-14 |
| Q-4 | New visual goldens? | Add four desktop captures covering the covered table, replacement warning, event map and dimmed story copy. Preserve the existing six. | FX-V1 to V6 |
| Q-5 | Which existing tests move onto the corpus? | Two: the thirty-event map and the replaced screenshot. The corpus gives both stronger data. The other ten keep their inline data. | Phase 3 |
| Q-6 | Resolve conflicting requirements? | Apply the owner-reviewed map, source and image clarifications before dependent changes. | FX-S1 |
| Q-7 | How do retired decks appear? | After active decks, read-only with Past exports and deletion by editors and above. | FX-S2 |
| Q-8 | Add PDF rasterization? | Originally deferred to the renderer owner. The owner subsequently requested the comparison across all six shared decks. | FX-S3, FX-52 through FX-55 |

## 5. Design

### 5.1 Corpus

```text
fixtures/report-builder/v3/
  manifest.json
  provenance.json
  licenses/            LogTriage.txt, Microsoft-MIT.txt, ATTRIBUTION.txt
  identity/            the seed kit: seven failures, then a success
    source/            the two unchanged LogTriage JSON files
    records/           entities.csv, events.csv, sign-ins.csv
    images/            sign-ins.png, last-failure.png, first-success.jpg,
                       managed-device.jpg, result-strip.gif, replacement.png,
                       shield_3d.png, readme_banner.webp
    decks/             walkthrough.v2.json
    bindings.json
    expected/          export.json, map.json, images.json
  story/               the invented ransomware incident of the shared decks
    records/           entities.csv, events.csv
    images/            endpoint-alert.png, dc01-system-log.png,
                       vpn-sign-ins.png, proxy-log.png
    bindings.json
    expected/          export.json
  cases/               small decks for failures and hostile input
    broken-slide-7.v2.json, hostile-text.v2.json
    expected/          cases.json
```

Every file is named by a scenario, a consistency check or a license. FX-F1
froze v1. FX-40 moved the active corpus to v2 for the shared map change and
FX-42 verified its inventory. FX-44 advanced to v3 for the other five decks.
A later change to any frozen byte requires a new
revision directory and matching manifest revision.

### 5.2 Changes to the kit on adoption

| Kit | Corpus | Why |
| --- | --- | --- |
| `README.md`, `SHA256SUMS` | Left out | Tests may not read or hash a README. `manifest.json` pins the bytes. The credit line moves to `licenses/ATTRIBUTION.txt`. |
| `deck.template.json` with `BIND_` placeholders | `decks/walkthrough.v2.json` with fixed fixture identifiers, written as indented canonical JSON like the shared decks | The file is then a valid deck that the slide kit and the server admit as it is. |
| `bindings.json` keyed by placeholder | Keyed by `block_id` | Follows from the row above. |
| `records/*.csv` | Same bytes, with each column's view field key listed in the manifest | The IR manifest maps columns the same way. |
| `expected/export.json` | Same values, plus the `image_reason` of each withheld case in `images.json` | The kit leaves the reasons open. Each is pinned from REQ-RC-123 and confirmed by the first run. |
| `images/optional/*`, `optional/kev-headlines.csv` | One transparent PNG kept; the rest left out | Q-1: nothing would read them. |

### 5.3 Story dataset

Written from the full-map deck and page 1 of the sample PDF:

- eleven records: hosts WS-207, WS-114, VPN gateway, Domain controller, File
  server, Backups, VM hosts, Command server and Cloud storage; accounts a.lee
  and j.doe;
- twelve events: steps 1 to 9, responses A and B, and the help desk call that
  is not linked to the attack. Each synopsis is the text of the full-map key,
  so the three existing source digests match their events;
- four screenshots (Q-2), each attached to its event;
- `bindings.json`, which names for each shared deck the image file behind
  each image block and the event behind each `sources` entry.

The manifest pins the six shared decks by path and digest as a dependency, so
a change to a shared deck fails admission until the corpus follows.

### 5.4 Manifest and admission

- New schema `cartulary.report_builder_fixture_manifest.v1` in
  `tools/schemas/`, attached in `tools/harness_schema_attachments.json`. Its
  validator and its Go schema ID are generated. The schema version identifies
  the format. The manifest revision identifies the corpus directory.
- The manifest lists each file with its size, SHA-256, media type, role and
  license and dataset-relative path. A separate inventory pins the shared decks.
- New module `tools/harness/fixtures/report-builder.mts`, built on
  `fixture-artifacts.mts` as the IR module is. It validates the manifest,
  copies each listed file after checking its digest, checks the dependency,
  and returns a reader that refuses an unlisted name. Its reads directive
  names `fixtures/report-builder/v3` and `contracts/report-composition/fixtures`.

### 5.5 Seeding library

New modules under `apps/web/e2e/support/reportBuilder/`:

| Module | What it does |
| --- | --- |
| `corpus.ts` | Admits the corpus into the worker's Playwright output directory and gives typed access to records, images, decks, bindings and expected values. |
| `incidentSeed.ts` | Creates an incident from one dataset: hosts and accounts, then events with their resolved host and account links, then each image as an Evidence record with its real content type, linked to its events. A scenario may name the record keys it needs, so it seeds no more than it uses. Returns the assigned IDs by fixture key. |
| `deckBinding.ts` | Pure. Puts the assigned IDs into a deck: each binding must resolve exactly once, each image block's `file_sha256` must equal its file's digest, and each bound source's digest must equal its record's text. |
| `expectations.ts` | Typed readers for the `expected/` files. |
| `checkStoryFrame.ts` | Checks visible blocks, marks, placed maps and layout on every presentation step across all six shared decks. |
| `pdf.ts` | Reads page text and counts, resolves images by size and inspects pixels and covers. |
| `pdfImages.ts` | Enumerates PDF objects, decodes supported image streams and checks for private data across the export. |
| `confidentialImages.ts` and `confidentialEvidence.ts` | Create tagged PNG and JPEG inputs in memory, upload them, compare original records and bytes and verify the exported rasters. |
| `pdfAlignment.ts` | Checks the original page box, renders the downloaded PDF offline and pairs each page with its live presentation frame. |
| `measureAlignment.ts` | Measures whole-page and regional offsets and checks for unsupported detail in both directions. The adjacent Vitest suite exercises the acceptance boundary. |

After each upload the seeding compares the preview handle's digest with the
binding and stops on a mismatch. The pure CSV, binding and map checks also run in Vitest.

### 5.6 Expected values

Expected values are data in `expected/`, read by the tests. Scenario counts, pixel positions, map shapes and refusal reasons come from these files or are derived directly from the test deck. A
consistency test recomputes what it can without a browser:

- the walkthrough's and the shared decks' page counts, from the slide kit;
- the map's boxes, lines, circles and spokes, from `events.csv`;
- `sign-ins.csv` against the two LogTriage originals;
- every binding's digest against its file and its block.

## 6. Scenarios

| ID | Scenario | Dataset | Passes when | NLSpec | Test |
| --- | --- | --- | --- | --- | --- |
| E-1 | Walkthrough: open the bound six-slide deck, present it, export it in both page modes and export one mode again | identity | Six slides draw. PNG, JPEG and GIF images show. The GIF's purple second frame appears nowhere on screen or in the PDF. Presenting gives 1, 2, 3, 2, 1 and 1 steps. The PDFs have 6 and 10 pages and never contain `PRIVATE-NOTES-8351`. The table image is 1408 × 808, its cover is black, pixel (964, 80) is black and no pixel is pink. The repeated export holds the same image bytes. | RC-FIX-109, 110, 112, 122 | New |
| E-2 | Replace the table's file with `replacement.png` | identity | The image is withheld with `Use the new file`. The export fails with `image_unavailable` and `file_changed`, naming the slide and block. After `Use the new file` and moving the cover to (652, 70, 366, 63), no pink pixel is on screen or in the PDF. | RC-FIX-121 | Existing, moved |
| E-3 | Images that must not show: a WebP file, a file quarantined after it was placed, and another incident's record. One transparent PNG that must show. | identity | Each of the three is withheld with Evidence's reason in the builder and is an empty space when presented. Each export fails with `image_unavailable` and the `image_reason` in `images.json`. The transparent PNG shows and exports. | RC-FIX-109, 111 | New |
| E-4 | Draft the map from the 30 events, ticked in the two orders of `map.json` | identity | The two drafts are equal apart from the fresh slide and block IDs. Boxes appear in the expected order. Every numbered line and circle has the expected ends. Counts are 30, 24, 6 and 11. The event with no time is number 30. | RC-FIX-119 | Existing, moved |
| E-5 | Bind and present all six shared decks, then export each in both page modes | story | Every slide draws without a fault or source offer. Blocks and marks appear on cue. Placed maps show the expected nodes and labels. Visible content fits without collisions. All 14 steps and seven final slides match the corresponding browser frames in text and within 1 CSS px in geometry. Both endpoint covers remain black in each export. | RC-FIX-101, 108 and RC-AC-BUILDER-001 | New |
| E-6 | `Copy slide and dim the rest` with a box of the full map selected | story | The copy dims the other blocks, the other boxes and their arrows. The stored original is unchanged. | RC-FIX-123 | New |
| E-7 | A seven-slide deck whose seventh diagram does not parse, and a deck of hostile text | cases | The builder names the reason on slide 7, and the export fails with `slide_number` 7. The hostile text shows as typed and makes no element, link or request. | RC-FIX-106, 107, 113 | New |
| E-8 | A viewer opens the walkthrough; an editor exports it, then retires it | identity | The viewer can present and download and has no editing or export control. After retirement the deck is listed after active decks and can be read, presented, downloaded and have an export deleted. Saving and exporting are refused. | RC-FIX-116, 118 | New |
| E-9 | Present and export two cropped and covered images with author, location and thumbnail data | identity incident with synthetic PNG and JPEG | In the editor and Present the covers are opaque black. Both PDF modes contain exactly the two expected cropped rasters, with every covered pixel black and no source file, private metadata or thumbnail. Each original record, row version, blob, size, digest and file remains unchanged. | AC-687, RC-FIX-110 | FX-65 |

[FX-55](#pdf-alignment-validation-and-handoff) completed the renderer comparison for all six shared decks. The text comparison follows PDF paint order for list rows and badges and ignores whitespace and the zero-width break emitted for an empty sequence label. It preserves per-page character order and multiplicity.

## 7. Remediation, dependencies and acceptance

Section 11 controls execution. Within a phase each row inherits the earlier
rows' verified inputs. The following decisions explain the scope of the
changes, costs of migration and consequences of incomplete work. Section 6
supplies the detailed browser pass criteria.

| Phase and prerequisite | Gap and remedy by area | Rationale and long-term benefit | Compatibility and risk if left open | Exit |
| --- | --- | --- | --- | --- |
| 0 · FX-01 through FX-02 · owner decisions | Specification and design. Reconcile fresh IDs, spoke attribution, source fields, image reasons and retention. Record renderer follow-up. | A single definition of semantic equality and permissions gives later clients a consistent target. | No wire or schema migration. Literal byte equality would reject valid copies. An ambiguous failure could reveal another incident's state. | Appendix J records decisions. Functional and visual baseline evidence retained. |
| 1 · FX-03 through FX-08 · reviewed scope | Test assets and documentation. Pin only used material with provenance, attribution and licenses. Extract story RGB and preserve the endpoint crop. | A versioned, offline inventory keeps future runs reproducible and auditable. | New fixture directory. No runtime dataset. Untracked copies could drift or lose attribution. | All members accounted for, verified dimensions and complete license inventory. |
| 1 · FX-14 · FX-13 pixels | Shared contracts and tests. Correct the four file hashes and three synopsis fields in the authored decks. | ID-only binding exposes stale upstream data. Runtime digest rewriting would hide mismatches. | Shared fixture digests change. Re-evaluate Go, slide-kit and renderer consumers. Existing customer decks stay intact. | Seven value changes and passing shared-deck checks. |
| 1 · FX-04, FX-06 to FX-09 · complete candidate inventory before admission | Harness, schema and tests. Validate, confine and seal inputs. Check projection, mapping, relationship, digest, selection and page expectations independently. | One admission boundary keeps browser tests independent of source producers and rejects unexpected paths before use. | Only corpus rows opt in. Undeclared inputs would poison cached results or allow an unreviewed file. | Negative admission cases, reader and consistency rows, generated and schema checks pass. |
| 2 · FX-10 through FX-12 · admitted inputs | Browser support and tests. Seed through public routes, verify incident ownership and links, bind only record IDs. Inspect decoded screen pixels and encoded PDF images. | Shared seeding avoids repeated construction and catches stale references and disclosure before a snapshot can legitimize them. | Browser tests need the slide kit's explicit TypeScript imports. No product route changes. Missing checks could miss a leaked cover or notes. | E-1 passes twice. Both cover and page-count mutations fail for the intended reason. |
| 3 · FX-15 to FX-18 · walkthrough support | Browser and unit tests, export error presentation. Migrate two existing rows. Exercise stale files, custody and map invariants in both orders. Use the export Job vocabulary for its messages. | Real files and resolved records expose authorization and ordering errors. Separating preview and Job codes preserves useful diagnostics. | Keep row identities, retire inline scaffolding. Otherwise file replacement or a false connection can silently mislead an analyst. | E-2 through E-4 and message tests pass. All three mutations detected. |
| 4 · FX-20a to FX-20c · corrected story bindings and PDF reader | Tests and support. Check the six shared presentations page by page, source offers and the saved and rendered dimmed copy. | Ordered text, disclosure and opacity checks distinguish data loss from geometry defects. | Raster comparison followed in FX-52 through FX-55. Unchecked paint order or stale sources could hide inconsistent briefing content. | E-5 and E-6 pass, both sensitivity checks fail as expected. |
| 5 · FX-21b, FX-22a to FX-22c · case and role fixtures | Product UI and tests. Reject malformed diagrams, keep literal text inert, page all decks and separate draft editing from export management. | Retirement preserves history while incident access remains authoritative. Confirmation must follow current permissions. | Retired rows now visible. No data backfill. Otherwise old PDFs become unreachable or a stale permission could expose destructive controls. | E-7 and E-8, list, drawer and access-transition tests pass. |
| 5 · FX-23 through FX-F1 · complete candidate | Go unit and fixture tests. Inspect the PNG before PDF conversion. Prove remaining assertions by mutation, then freeze the inventory. | Checking the actual producer detects metadata and nondeterminism that PDF encoding conceals. | No production codec changes. Freeze protects future reviews against silent sample changes. | Go, sensitivity, admission and consistency checks pass. Record manifest digest. |
| 6 · FX-V1 through FX-V6 · frozen corpus | Browser visual tests, registry and generated goldens. Add four focused, deterministic desktop states. | Targeted views catch clipping, warning and contrast regressions beyond functional assertions. | Preserve prior builder captures. Unreviewed refreshes risk accepting existing defects. | Reconcile, promote through Make, inspect all differences and pass two fresh visual runs on the same manifest. |
| 6 · FX-V5p · captured overflow | Harness and tests. Include slide-kit in both web build keys. Validate package coverage and derive test package stubs from the import rules. | A green standalone drawing test cannot establish which JavaScript reached a browser. Dependency checks protect every future renderer change. | Both bundles and consumers rebuild once. An incomplete key would serve obsolete, possibly unsafe code. | New artifact digest, passing graph and boundary checks, actual browser behavior verified. |
| 6 · FX-V5a to FX-V5c · corrected web build | Shared rendering, tests and visual documentation. Fit overflowing small text, preserve reveal geometry, capture the opening dimmed state and exercise final opacity. | One algorithm serves the canvas and export. Inspecting content bounds catches missing event rows that text equality misses. | Existing overflowing slides meeting the narrow conditions may reflow on the next render. Stored content and saved PDFs are unchanged. Unresolved clipping omits evidence from a briefing. | All 30 entries within bounds in both orders. Stable layout and readable opening frame reviewed. |
| 7 · FX-24 to FX-26 · reviewed visuals | Validation and documentation. Compare all functional rows with the baseline. Check projections, run the aggregate gate, hand off unresolved evidence. | Timings make expansion costs visible. The initial gate preceded the geometric comparison completed in FX-55. | No deployment operation. Unqualified claims would misstate renderer coverage. | Report timings, gate and cleanup results, limitations and next owner. |
| Audit · FX-65 to FX-69 · reviewed exports | Tests, documentation and validation. Check the PDF object inventory, align retirement guidance and run the final gate. | A visible black cover alone cannot rule out a retained source. The inventory and source checks complement pixel inspection. | Test-only use of the renderer's pinned PDF library. No data migration. | E-9 and disclosure controls pass. Guidance agrees with Design §13.2. The final gate and affected rows pass on compatible source. |

## 8. Verification

| Change | Check |
| --- | --- |
| This tracker | `make lint-markdown` |
| Manifest schema, attachments | `make generate`, `make source-check CHECK=generated`, `make source-check CHECK=schema` |
| Catalog rows in `tools/test_families/` | `make generate`, then `make source-check CHECK=generated` |
| Harness module under `tools/` | `make lint CHECK=scripts`, and its Vitest row |
| Web test support | `make lint CHECK=types`, and its Vitest rows |
| One browser scenario | `make test-slice OWNER=module.reportcomposition ROWS=<row-id>` |
| Go test (FX-23) | Its row by `ROWS`, and `make lint CHECK=go` |
| Shared decks changed (Q-3) | The rows that read `contracts/report-composition/fixtures`, found with `make test-affected` |
| The whole effort | One `make check` at the end |

`make task-guide OWNER=module.reportcomposition` lists the exact rows. Visual
rows are explicit-only and run separately under Q-4.

## 9. Risks

| ID | Risk | Response |
| --- | --- | --- |
| K-1 | The kit's expected values are predictions. | Section 2: the NLSpec decides each disagreement, and each is recorded. |
| K-2 | E-5 makes twelve exports, one per deck in each page mode. | Keep the paired comparisons together. E-5 checks 14 reveal pages and seven completed slides. E-1 also checks repeatability and E-9 checks confidentiality in both modes. Section 13 records historical timings. |
| K-3 | A catalog edit changes the cache keys of many browser cohorts. | Register each slice before advancing. Batch projection regeneration across the four capture declarations and select functional scenarios by `ROWS`. |
| K-4 | Third-party terms: CC BY needs its credit and license to travel with the files. | Q-1. The license texts, the attribution file and the provenance pins are corpus members. |
| K-5 | A corrected shared deck changes inputs of Go, renderer and release rows. | Closed. FX-14 covered the Go and renderer consumers. [FX-62 through FX-64](#k-5-release-validation-and-handoff) verified the shared map in all three package scenarios under `release-check`. |
| K-6 | The builder may treat a `sources` field it does not serve in a way E-5 does not expect. | A missing field alone cannot prove record deletion. FX-20a verifies a real change offer after the initially clean open. |
| K-7 | Seeding 30 events and five uploads per test adds time. | Scenarios seed only the keys they name. FX-11 and FX-20a record full seed times. |

## 10. Out of scope

- Renderer profile changes. The separately requested general refresh is FX-R.
- The `report_deck_60_snapshot_v1` typing fixture.
- Moving the other ten browser tests onto the corpus (Q-5).
- Additional Go integration tests. FX-23 is a unit test.

## 11. Work tracker

Runs use `.cartulary/test-results/<run-id>`. Unless noted, a recorded passing
run includes command exit and cleanup. Make targets in section 8 apply by
change type. Each handoff includes `make lint-markdown`.

| Workstream | Deliverable | Status | Verification and findings |
| --- | --- | --- | --- |
| FX-01 | Decisions and tracker | DONE | Recorded approved Q-1 through Q-8 and corrected the candidate freeze and work sequence. Initial functional spec at execution had 2,082 lines and twelve tests. |
| FX-S1 | Map, image and source contracts | DONE | Applied Q-6 under Appendix J FX-S1. Preserved source confidentiality and current wire contracts. |
| FX-S2 | Retirement design | DONE | Applied Q-7 to Design §13.2. Read-only controls and deletion follow current incident roles. |
| FX-S3 | Renderer handoff | DONE | Initially deferred RC-AC-BUILDER-001. FX-52 through FX-55 completed the requested follow-up in §14. |
| FX-02 | Functional and visual baselines | DONE | fx02-functional passed all 12 uncached rows in 75,188 ms. Row suffix and duration in ms, 9898ed3e77 4750, a37a058aca 6056, 5eef5d9da5 5681, 6509a0cdb0 16682, de7e4f612e 16081, 08482dacca 6839, 5c9835e68e 13306, a4afbcead5 17966, 8ed28a8289 14561, e497f65e01 11234, 8af3548609 7731, c743d2572b 6982. fx02-visual failed after 202,765 ms on indicator_lifecycle_authoring (228 pixels). Reconciliation mapped all 266, zero orphans, missing or ambiguous. Resolved under FX-R. |
| FX-03 | Fixture boundaries | DONE | Use the direct generated validator and confined byte primitives. Declare corpus root per consuming row, shared contracts by reads directive. Admission is independent of pages and browser sessions. No planner changes. |
| FX-04 | Manifest schema | DONE | fx04-gen, fx04-schema and fx04-projections passed. Reviewed validator, identifier and parity outputs. Owner requested a general golden refresh before adoption of fixture data. |
| FX-R | General visual refresh | DONE | fx-general-refresh passed in 177,401 ms. Only visual.fixture.indicator_lifecycle_authoring desktop changed, 2324beb0 to 69805fc5. Canonical review of baseline expected, actual and diff confirmed two visible Select controls in the draft row, with unchanged focus and framing. New bytes equal reviewed actual. All 266 reconciled. Final two passes at V6. |
| FX-05 | Identity material | DONE | Verified supplied checksums on adoption. Retained licensed sources, shield, WebP, replacement and bound files. Assigned fixed document identifiers and block bindings. |
| FX-13 | Story pixels | DONE | Extracted original Flate RGB streams from PDF objects 32, 34, 39 and 44. Verified dimensions, added 40 black rows above object 32. |
| FX-14 | Correct shared decks | DONE | Only seven values changed in three shared decks. test-affected reviewed. fx14 passed all eight selected Go, sandbox, slide-kit and installed renderer consumers. |
| FX-19 | Story records | DONE | Authored eleven entities, twelve narrative events, links, six bindings and step/cover expectations. Checked source hashes against authored text. |
| FX-21a | Failure decks | DONE | Created a broken seventh slide and literal hostile content with a reserved probe origin. Kept both outside shared deck contracts. |
| FX-06 | Inventory and provenance | DONE | Pinned corpus and six shared decks by length and SHA-256 with CSV mappings, media types, attribution, licenses and transformation history. |
| FX-07 | Admission | DONE | fx07-gen, fx07-admit and fx07-scripts passed. Exercised regular file, size, digest, inventory, link, path and shared input failures before browser setup. |
| FX-09 | Readers and binding | DONE | fx09-gen and fx09-unit passed. Pure binding replaces IDs only and rejects foreign, missing, stale and unused references. Automatic worker admission has no session dependencies. |
| FX-08 | Consistency | DONE | All four fx08-unit checks passed. fx08-types exposed TS5097 on the slide kit. Matched the existing no-emit web config for explicit TS imports. fx08-types2 and fx08-generated passed. |
| FX-10 | Incident seeding | DONE | fx10-types passed. Creates requested incident closure through public routes and verifies resolved links, attachment membership, incident, media type and digest. Record full seed timings with FX-11 and FX-20a. |
| FX-11a | Image and PDF inspection | DONE | Added exact-size lookup with rejection of ambiguous matches, bounded pixel and rectangle reads, encoded image bytes and decoded browser checks. Exercise through FX-11, 15, 16 and 20a. |
| FX-11 | Walkthrough | DONE | fx11f and fx11g passed uncached. Full identity seed measured 2,465 ms in fx11d. Switched to static ESM imports for Playwright, compared unordered attachment membership with multiplicity, checked the stepped JPEG at its reveal and required identical pixels across all repeated table entries in step PDFs. |
| FX-12 | Walkthrough sensitivity | DONE | fx12-cover failed on 296 forbidden pixels after removing the bound cover. fx12-pages failed on 6 pages versus 7 expected. Both temporary test mutations restored. |
| FX-15 | Replacement | DONE | fx15 passed with the existing row and scenario identity. Verified refusal details, no export, preserved covers after adoption, revised X in the editor and full black rectangle without pink in both outputs. |
| FX-16 | Withholding | DONE | fx16 covered export Job vocabulary with the unit row. fx16b passed all three withheld images, exact reasons and the transparent PNG. The fault route creates inconsistent states only. Test-owned incident teardown removes the quarantined record. |
| FX-17 | Event map | DONE | fx17 passed with the original row and scenario ID. Both checkbox orders yielded identical content after only allocated IDs were removed. Checked every label, end, source field and digest, key row, 24 lines, six circles and eleven spokes. |
| FX-18 | Identity sensitivity | DONE | fx18 produced three targeted failures on a displaced cover (682 instead of 652), incorrect WebP Job reason and dropped direct line. Restored temporary mutations. |
| FX-20a | Shared presentations | DONE | fx20a5 passed. All shared decks and 14 step pages passed. Full story seed measured 1,646 ms during fx20a. Accounted for the diagram writer’s zero-width break and Chromium painting list badges after body text. Read Form XObjects in paint order for Gantt labels. Checked two solid covers and an actual changed-synopsis offer. |
| FX-20b | Dimming | DONE | fx20b3 passed. Saved original identical. Inspected the passive SVG at the final reveal by label and effective opacity. Only the kept box and its enclosing group stay bright. All remaining boxes and every connecting path dim. |
| FX-20c | Story sensitivity | DONE | fx20c detected the omitted first step and wrong opacity for all twelve arrows. Both mutations restored. |
| FX-21b | Hostile and invalid content | DONE | fx21b passed. Verified malformed slide 7 and its exact failed Job with no saved export. Hostile literals stayed inert on the canvas, in Present and the exported PDF with no request to the probe. |
| FX-22a | Retired list | DONE | fx22a passed. Deck list row passed for retired-only pages, active-first ordering, focus and removal of mutation actions. Retired conflicts retain a readable deck or refresh from the server. |
| FX-22b | Export permissions | DONE | fx22b passed. Export panel and open deck checks passed, including role loss during delete confirmation. New export depends on the editable deck. Delete depends on live incident permission. |
| FX-22c | Lifecycle | DONE | fx22c passed with separate viewer and editor sessions, identical PDFs, viewer refusals, active-first retirement, editor save/export conflicts, retained export deletion and viewer invalidation. |
| FX-23 | Go image proof | DONE | fx23 Go unit passed. Removed redundant minItems zero causing SA4024 in generated validation. fx23b-gen and fx23b-lint passed. Bound SHA-256 to the deck, compared the full crop pixel by pixel, required opaque black over the entire cover, only IHDR, IDAT and IEND, and identical repeated bytes. |
| FX-23a | Safety sensitivity | DONE | fx23a-png rejected a tEXt chunk. fx23a-browser failed on slide 6 instead of 7 and removal of expected editor deletion. Temporary mutations restored. |
| FX-F1 | Corpus freeze | DONE | fxf1-admit, fxf1-unit, fxf1-types2 and fxf1-schema passed after adding first-slide guards. Worker copies are sealed under Playwright output and removed at teardown. Freeze v1 manifest SHA-256 40f6ae2f50ee3900a3d5b92fd1d163f8556a81af420cf3940126b7aa218ee938 covering 33 members and six shared decks. |
| FX-V1 | Covered table | DONE | Registered 1440 × 900 covered table capture after exact pixel checks. |
| FX-V2 | Replacement warning | DONE | Registered replacement warning before adoption. Asserted no image is visible. |
| FX-V3 | Event map | DONE | Registered map after 30 public selections and durable save. |
| FX-V4 | Dimmed copy | DONE | Registered dimmed copy at the last reveal with rendered path and text checks. fxv4-gen passed. |
| FX-V5 | Golden generation and review | DONE | fxv5 failed on a missing registry identity list after writing candidates. Added all four IDs. fxv5-registry, fxv5-catalog and fxv5b passed with 270 active and zero discrepancies. fxv5-review confirmed both evidence states but exposed a clipped event key and overlapping final-reveal annotation. Address below before acceptance. |
| FX-V5p | Web producer inputs | DONE | Both web producers now key slide-kit. Added a guard on workspace dependencies. fxv5p-graph passed the producer test but failed on a missing synthetic package. Derived fixture roots from the boundary rules and fxv5p-boundary passed. Cold beyond-check fxv5p-cold rebuilt the web bundle (99c7cecb to c6ef6e2d) and passed 770/775 rows. E-4 clipped entries 29 and 30 at 10 px. Four separate workbook and timeline failures were referred to FX-27 through FX-32. |
| FX-V5a | Key layout | DONE | fxv5a-unit-gen regenerated the catalog. fxv5a2 passed E-4 in both orders, Chromium slide drawing and installed renderer after compacting list spacing before decreasing font size. Single-row, small, auto-height columns fit all reveals together down to 10 px. Short columns stay at 17 px. |
| FX-V5b | Dimming capture | DONE | fxv5b2-fmt passed. Return to Start after the last-step opacity checks. Keep all original annotations and the functional check of the final reveal. Verify the opening frame at FX-V5c. |
| FX-V5c | Capture review | DONE | fxv5c and fxv5c-review passed. Only the two intended candidate images changed. All 30 key entries fit and WS-114 stays bright. Authored box intersections remain visible in the shared story. The visual regression test tracks the dimming. See §12 for geometry limitations. Reconciled 270 of 270. |
| FX-V6 | Visual acceptance | DONE | fxv6-catalog passed. fxv6-generated flagged execution index drift. fxv6-gen refreshed it and fxv6-generated2, fxv6-schema, fxv6-scripts, fxv6-types and fxv6-frontend passed. fxv6-a and fxv6-b passed 55/55 visual rows uncached in 211,898 and 211,680 ms. Both reconciled all 270 captures across 34 fixtures, 41 cleanup steps each, same SHA-256 3d3e37d861f11a2e009ee67d30018794b4e308532a5385019d387c0a2c438673. |
| FX-24 | Timing comparison | DONE | fx24 passed all 18 rows in 101277 ms against 12 rows in 75188 ms. Wall time increased by 26089 ms (34.7%) with six new scenarios. See §13 for per-row results. |
| FX-25 | Final gate | DONE | make check fx25 exited 2 on the source ownership policy. Added the missing admission test under web.testing. fx25-ownership passed and make check fx25b exited 0, 408/408 units, 2,075 passing rows, 350 cache hits, 27 misses and 31 bypasses. No skips, 69 cleanup steps passed. |
| FX-26 | Validation and handoff | DONE | Validation and handoff recorded in §§12–14. Frozen inventory and golden hashes rechecked. All 34 local corpus paths are visible to Git. Final Markdown lint, spec trace and whitespace checks passed. Follow-up work covers the four CI-only failures. Later work closed the geometry and promotion findings in FX-55 and FX-61. |
| FX-27 | Filter control selection | DONE | fx27-gen, fx27-unit and fx27-text passed. The grid test helper inspects the control, uses selection for native lists and fill for text, and propagates rejected actions without applying the draft. Verified text entry in a saved workbook query. Test doubles for the value locator now need evaluate. |
| FX-28 | Timeline draft and assignment | DONE | fx28 passed the Timeline plan and both bulk-tag browser scenarios in cold mode. Separate expected literals verify exact decomposed authoring, trimmed NFC on the wire and in storage, and no second target after navigation (REQ-03-297, REQ-01-321 and REQ-01-322). |
| FX-29 | Assessment candidate query | DONE | fx29 passed. Selected canonical through the subject combobox. The original page of five remained visible and no query was sent until Apply. One exact host-state filter then excluded all seeded stubs without removing the selection (REQ-02-274). |
| FX-30 | Entity Find window | DONE | fx30 passed on Hosts and Identities. Replaced retired with canonical, verified the accepted window is empty and the new entity is a stub, then verified Find excludes it until filter removal. Kept eviction and retry checks intact. |
| FX-31 | Exact enum filtering | DONE | fx31 passed. Exact enum equality returns only the seeded row for disabled and zero for Disabled. Verify the accepted filter, matching row IDs, custom literal on the chip and settled result count independently, including the earlier empty result after retry. |
| FX-32 | Follow-up validation and handoff | DONE | Seven targeted rows passed cold across six commands, including all four previously outstanding rows. fx32-types, fx32-frontend, fx32-catalog, fx32-schema and fx32-generated passed. Updated §14 with the failure causes, evidence and verification scope. |
| FX-33 | Combined cold verification | DONE | fx33-cold exited 0 in 1,090.53 s. All 775 rows across 145 work units passed with the read boundary enforced and zero cache hits. Verified the completed row IDs against the original fxv5p-cold selection. All five prior failures passed together. No repairs needed. |
| FX-34 | Combined run handoff | DONE | Recorded the full command, scope, row comparison, cache and cleanup evidence in §14. All 278 cleanup steps passed. Markdown lint and specification trace passed. |
| FX-35 | Story slide review | DONE | Owner requested a redesign of report-builder-dimmed-copy-linux.png. fx35-before confirmed intersecting boxes, competing step labels and an overlong key. fxv6-b ordinary reconciliation accounts for 270 captures and 34 fixtures. Keep the full four-step shared story for E-6 and compose the workstation briefing from the same incident. |
| FX-36 | Workstation briefing | DONE | The new editable briefing pairs two access paths with three source-linked events. fx36-draft, fx36-route and fx36-align reached the expected mismatch with the old screenshot. fx36-look3 confirmed clear labels and separation. fx36-types caught an unbounded array. The explicit three-column row passed fx36-cols-types, fx36-lint and fx36-boundary. fx36-dim passed E-6 on the original four steps. |
| FX-37 | Golden review and refresh | DONE | fx37-refresh passed and reconciled 270 captures and 34 fixtures. Only report-builder-dimmed-copy-linux.png changed. The refreshed bytes match fx36-align. fx37-review confirmed clear separation, one highlighted workstation and three complete event captions. |
| FX-38 | Visual validation and handoff | DONE | fx38-registry, fx38-catalog, fx38-schema, fx38-policy and fx38-generated passed. Both ordinary comparisons fx38-a and fx38-b passed all 55 rows on the same manifest. All 270 captures and 34 fixtures reconciled. See §§12 and 14 for scope and evidence. |
| FX-39 | Full-map review | DONE | fx39-original passed E-5 despite touching boxes. fx39-frames repeated the row with raw diagnostics for artifact review. fx39-frames-view and fx39-mid confirmed overlaps on all four steps. Preserve 12 boxes, three groups, 12 connections, both source bindings, 11 event captions, two marks and the reveal order. Checked consumers via task-guide and test-affected. |
| FX-40 | Full-map design and fixture revision | DONE | Advanced the corpus to v2 with all 33 payloads byte-identical and only the shared full-map pin changed. fx40-gen, fx40-fmt, fx40-admit and fx40-unit passed. Refined the three zones, numbered paths, date key and annotation over fx40-map1 through fx40-map4. fx40-map4-view reviewed every frame, E-5 matched PDF text, and fx40-dim passed E-6. |
| FX-41 | Layout and reveal regressions | DONE | E-5 now checks placed nodes, arrow and group labels, mark timing, coverage, clipping and collisions in each frame. fx41-overlap on the original exposed an assumption about automatic placement. After correcting it, fx41-old-layout caught four first-frame collisions. Restored the reviewed deck and pin. Fixed the lint warning from fx41-frontend. fx41-types2, fx41-frontend2, fx41-boundary and fx41-final passed. |
| FX-42 | Full-map validation and handoff | DONE | fx42-shared passed nine rows. fx42-visual passed 55 rows with 270 unchanged images. fx42-cold passed 775 rows and all 278 cleanup steps. Lint, schema, catalog, generated drift, policy and Markdown checks passed. See §§12 and 14 for the four-step review, v2 pins and evidence. |
| FX-43 | Five-deck review | DONE | fx43-before passed E-5. fx43-evidence and fx43-timing reviewed ten frames on six slides. Found detached evidence, a misplaced process highlight, an arrow crossing timeline text, a loop label covering the actor and a text-only slide with no hierarchy. Preserve the facts, bindings, protected pixels and timing. Checked consumers with task-guide and test-affected. |
| FX-44 | Corpus revision | DONE | Moved the active corpus and its declared input roots to v3. fx44-gen, fx44-admit and fx44-unit passed. Keep the 33 payloads and full-map pin unchanged. Update each remaining deck pin only after editing its authored contract. |
| FX-45 | Before and after | DONE | fx45-evidence and fx45-pair passed E-5. fx45-pair-view confirmed matching columns, shorter lifelines and separated evidence on all three frames. The proxy log and its heading appear together on the last frame. The original message participants, directions and order remain intact. |
| FX-46 | Key step | DONE | fx46-key passed E-5, including both black covers in the exported endpoint image. fx46-key-view confirmed the outline and arrow now identify rundll32. The hash path, evidence and timeline are aligned. The second frame adds the VM hosts, path 9 and the DC01 log without shifting frame one. |
| FX-47 | Overlap | DONE | fx47-times and fx47-cleanup passed E-5. fx47-cleanup-view confirmed short labels clear the grid, both endpoints of the 59-hour interval are shown and the second-frame arrow points to the beacon bar. All ten task IDs and intervals stayed intact. |
| FX-48 | Sequence | DONE | fx48-two, fx48-aligned and fx48-routes passed E-5. fx48-routes-view confirmed the two aligned sequence panels number messages 1–9 continuously. The parallel operations and archive transfer use adjacent lifelines. The summary appears only on frame two. |
| FX-49 | Text only | DONE | fx49-actions and fx49-type passed E-5. fx49-type-view confirmed aligned sections for completed changes and open items, an unbroken two-line rule, literal HTML-like text, braces and the URL. The two original text blocks still appear together on the single frame. |
| FX-50 | Presentation checks | DONE | Extended E-5 to all decks. fx50-check exposed an expectation for empty arrow labels, corrected in fx50-labels. Two negative controls failed as intended. fx50-old caught the sequence collision and fx50-crossing caught the timeline arrowhead. Restored both reviewed files and pins. fx50-format, fx50-types, fx50-frontend, fx50-boundary and fx50-final passed. |
| FX-51 | Five-deck validation and handoff | DONE | fx51b-admit, fx51b-unit and fx51b-shared passed after correcting sequence field order. fx51-visual passed 55 rows. fx51-cold passed 775 rows, including all 18 Report builder browser cases. Verified the v3 inventory, five PDFs and ten reviewed captures. See §14 for the run evidence and the subsequent FX-55 renderer comparison. |
| FX-52 | PDF alignment criteria | DONE | RC-FIX-101 and RC-AC-BUILDER-001 require 1 px alignment. The earlier Phase 5 check compared global and local offsets. E-5 already pairs every live frame with a real download. Compare both at 1280 × 720 CSS pixels across six decks and 14 steps without rescaling either capture to force a fit. |
| FX-53 | Offline PDF rasterization | DONE | Pinned @hyzyla/pdfium 3.0.1 as a web dev dependency via fx53-lock and fx53-install. fx53-pairs verified all 21 downloaded pages at 960 × 540 pt, rendered offline at 96 dpi alongside 1280 × 720 CSS pixel slide captures. Each final step raster matched its slides-mode counterpart byte for byte. fx53-key reviewed the evidence page. Screen and print antialiasing differ. |
| FX-54 | Alignment and discrepancy checks | DONE | fx54-grid measured zero page drift and at most 1 px locally. fx54-control detected only the intentional 2 px title shift in both modes and accepted the 1 px shift. Removed both controls. fx54-guards covers movement, lost detail, blank and short inputs. fx54-gen2, fx54-finalformat and fx54b types, frontend and boundary lint passed after sorting the new test titles and declaring the existing Sharp version directly. |
| FX-55 | PDF validation and handoff | DONE | fx55-render passed five rows. fx55-browser passed both cases and all 21 PDF comparisons. Every page matched best at zero offset, with at most 1 CSS pixel of local displacement. Source checks, generated artifact policy, Markdown lint and whitespace checks passed. See §14 for evidence, controls and reproduction. |
| FX-56 | Trace rejected visual updates | DONE | fxv5 recorded a failed registry check and a passing update finalizer. The original graph selected the registry independently of all five visual groups. Recorded the 270 current file hashes and golden manifest before changes. |
| FX-57 | Registry prerequisite | DONE | fx57-before exposed the missing dependency. Both visual partitions now need the registry operation. fx57-gen and fx57-check passed. fx57-plan caught an overly broad expectation for independent support rows. fx57-groups passed after separating those from screenshot groups. The update plan has five groups waiting on one blocking service-free check. |
| FX-58 | Promotion boundary and controls | DONE | fx58-before reproduced the unguarded publication in scratch space. fx58-proof and fx58-guards passed after requiring the current registry unit and both metadata files to match the bytes used in reconciliation. Rejections preserved the old files, inventory and staged candidates. The same candidate promoted with valid evidence. fx58-gen regenerated the topology index. |
| FX-59 | Rejected update on the real graph | DONE | fx59-reject rejected an invalid fixture title and skipped all 49 screenshot rows. No screenshot group wrote a candidate. All 270 PNG hashes and the inventory were unchanged. The registry was restored byte for byte. The finalizer still ran and reported artifact_error, leading to FX-60. |
| FX-60 | Finalizer dependency | DONE | fx60-plan passed both visual plans. In fx60-reject only the registry check failed. All five groups, all 49 capture rows and the finalizer skipped. No candidates or receipts appeared. Restored the registry and verified that all 270 PNGs and the manifest were byte-identical to the baseline. |
| FX-61 | Promotion validation and handoff | DONE | fx61-browser passed the rejection and promotion controls. fx61-visual passed 55 rows and fx61-cold passed 775 rows. All 270 PNGs and the inventory still match FX-56. Updated the maintenance guide and recorded the rejection evidence and final checks in §14. |
| FX-62 | K-5 release scope | DONE | Inspected the release-check plan and the package platform probe. Package standup supplies full-map.v2.json to the renderer. The gate selects seven rows across 27 work units. |
| FX-63 | K-5 release scenarios | DONE | fx63-release passed all seven release-check rows and 27 work units with caching off. The command exited 0 and all 40 cleanup steps completed. No failures required repairs or reruns. |
| FX-64 | K-5 validation and handoff | DONE | All seven passing row IDs matched the plan. Verified three packaged renderer results and six identical map PDFs. K-5 is closed. See §14 for the source, evidence paths and scope. |
| FX-65 | Image confidentiality | DONE | Added E-9 and PDF disclosure controls. Separated detection of whole files from detection of metadata and added the missing EXIF type guard. fx65-unit2, fx65-types2, fx65-private and fx65-browser passed, including all six PDF image consumers. Catalog, toolchain, schema, generated and policy checks passed. The v3 corpus is unchanged. |
| FX-66 | Retired-deck documentation | DONE | Corrected the analyst guide and the builder, list and drawer notes. Verified active-first paging, read-only access, existing jobs and export permissions against Design §13.2, Report Composition 2.6.1 §§5–6, the header, export panel and E-8. Markdown lint passed. |
| FX-67 | Tracker consistency | DONE | Added E-9 and its tests, corrected K-2 to twelve exports and 21 pages, linked completed alignment work, and distinguished FX-24 timing and FX-25 acceptance from current coverage. The catalog has 19 functional rows. The standard gate plan has 2,077 rows. |
| FX-68 | Final validation | DONE | fx68-builder passed the other 13 functional cases. Together with fx65-browser this covered exactly 19 distinct rows uncached. fx68-frontend passed. fx68-check exited 0 with all 2,077 planned rows, 408 work units, 537 cleanup steps and the retained-secret scan passing on the same implementation. |
| FX-69 | Validation and handoff | DONE | Closed A-01 through A-04 in the audit handoff. Matched the source, functional selections, planned gate rows, cleanup and scans. Verified the 33 fixture files, six decks and 270 goldens against both manifests. Recorded the staging state and separate owner responsibilities. |

### Decision history

| Date | Entry |
| --- | --- |
| 2026-12-19 | Initial plan and offline probes only. Section 11 records subsequent execution. |
| 2026-12-19 | Applied the decisions in §4. Added FX-R for the general refresh and FX-V5p through FX-V5c for issues found by visual inspection. |

## 12. Visual refresh record

The owner requested the general refresh in FX-R and the four focused captures in Q-4. Paths below are relative to `apps/web/e2e/visual-goldens/`. The first row changed an existing desktop baseline. The four builder rows add new states. The six older builder images are unchanged.

| Authored row | Registry fixture | Linux golden |
| --- | --- | --- |
| `module.workbook.visual.indicator_lifecycle_authoring` | `visual.fixture.indicator_lifecycle_authoring` | `indicator-lifecycle-authoring-linux.png` |
| `module.reportcomposition.visual.builder_covered_table` | `visual.fixture.report_builder_covered_table` | `report-builder-covered-table-linux.png` |
| `module.reportcomposition.visual.builder_replaced_file` | `visual.fixture.report_builder_replaced_file` | `report-builder-replaced-file-linux.png` |
| `module.reportcomposition.visual.builder_drafted_map` | `visual.fixture.report_builder_drafted_map` | `report-builder-drafted-map-linux.png` |
| `module.reportcomposition.visual.builder_dimmed_copy` | `visual.fixture.report_builder_dimmed_copy` | `report-builder-dimmed-copy-linux.png` |

The existing viewport, theme, renderer pins, zoom, scope, masks and scroll normalization are unchanged. The four new full-viewport captures use 1440 × 900, device scale 1, zoom 100%, compact density, dark graphite, top-left workspace anchoring and focus on the selected rail entry. Normalization covers only the generated account label and incident key. Authored evidence remains visible.

- `fx02-visual` exposed a difference in 228 pixels on the indicator lifecycle authoring page. Inspection confirmed two Select controls in an otherwise unchanged draft row. `fx-general-refresh` replaced just that PNG with the reviewed actual (SHA-256 `69805fc58e5f82564c64447428e4b7ee30d29070367230e7e5cf047ae1b8c504`).
- The initial update `fxv5` wrote the four new PNGs even though the companion registry check rejected their missing identities in the checker. After registration, `fxv5b` passed with inventory digest `4261bb66c42cde654e2bb362d37603a3634a6c7c4d36738025e3fce5f5d92b35`. [FX-56 through FX-61](#visual-golden-promotion-validation-and-handoff) closed the promotion gap and verified rejection on the real update path.
- `fxv5-review` confirmed the opaque black cover, warning and withheld image. It also found the numbered key cut off during event 14, and a label over the group heading on the final story reveal. `fxv5c` changed only the map and dimmed copy from those candidates. `fxv5c-review` confirmed that the key ends at 30 with room to spare and WS-114 and its group remain highlighted. The two artifact review sessions closed normally.
- FX-V5c used the opening reveal to isolate dimming. In the original full map the workstation boxes intersected, as did File server and Backups. A later annotation crossed the User network heading. FX-39 through FX-42 addressed these issues in the shared deck. E-6 still inspects final-step opacity.
- The **10 px minimum** applies to fitting small text in a single row of the shared slide layout. Only columns consisting entirely of auto-height small text can shrink. Arbitrarily long authored text can still exceed the available space. The measured E-4 check covers the full 30-event example and its reverse selection order.

### WS-114 briefing redesign

The owner requested a clearer slide for the dimmed copy. The last row in the table above is the only affected capture. The old image showed the opening reveal of a crowded investigation map. The new slide leads with the three-day gap between VPN revocation and the attacker's return. It separates the revoked VPN route from the active beacon on WS-114. Three dated columns quote the seeded Timeline records for events 3, A and 8.

`apps/web/e2e/support/reportBuilder/beaconBriefing.ts` authors the editable slide through the public deck route. The browser uses **Copy slide and dim the rest** and checks that the original is intact, the new copy is saved and the other boxes, arrows and text blocks are dimmed. E-6 keeps the shared four-step investigation map. The owner subsequently requested the four-step redesign below. The briefing itself did not change the frozen corpus, application renderer, opacity, viewport, zoom, masks, scroll position, focus, screenshot scope or tolerances.

The focused comparison in `fx36-align` passed its behavior assertions and differed from the old image by 64,287 pixels. `fx36-look3` confirmed the expected new layout. After `make browser-e2e-visual-update` in `fx37-refresh`, `fx37-review` confirmed separated labels, a single dark workstation, the interrupted VPN link and three unclipped captions. Only `report-builder-dimmed-copy-linux.png` changed among 270 images. Its SHA-256 is `a61159f962032ff7814ec58377d97ca5e8fedbe6524c604ce7b6a856ed855278`, identical to the reviewed preview.

### Four-step investigation map

The owner requested a redesign of the original shared deck. `contracts/report-composition/fixtures/full-map.v2.json` remains one editable slide. Its three zones separate the attacker, workstations and servers. Every box has a fixed position, including the unrelated help desk call. Short edge labels refer to the 11 original captions in a dated key. Dashed paths show the two failed attempts. Blue paths show the two responses. WS-114 has space for the outline and beacon callout.

| Presentation step | Additional visible content |
| --- | --- |
| 1 | Opening network, both phishing outcomes, the VPN and file server path, data theft, domain access and the failed wipe. The event key and unrelated call stay visible throughout. |
| 2 | SOC and IT, with response A at the VPN gateway. |
| 3 | Command server, the beacon connection (3) and return (8), plus both WS-114 marks. The beacon connection waits for its command server endpoint. |
| 4 | VM hosts, ransomware (9) and domain isolation (B). |

Compared with the pre-redesign deck, all 12 node identities and labels, three group memberships, 12 edge IDs, directions, endpoints, event keys, source bindings, reveal arrays and mark timing are unchanged. The speaker notes and headline were rewritten. The three longer edge captions now use their event keys alone. Their full explanations remain in the timeline. No stored deck, past export, renderer or golden changed.

`fx40-map4` exercised all six story decks with diagnostic captures enabled. In `fx40-map4-view` all four 1280 × 720 presentation frames showed separate boxes and readable labels with no clipped content. The WS-114 annotation cleared the group heading. The response paths stayed clear of the domain access label. The review session closed normally. Diagnostic capture code was removed after inspection. E-5 now checks every frame in the browser and compares each page's text with the export. FX-55 subsequently checked PDF geometry on all four steps and the completed slide.

### Five remaining shared decks

The review covered six slides and ten presentation frames. Each slide had a composition issue. FX-45 through FX-49 changed the editable sources in `contracts/report-composition/fixtures/`. The investigation map, WS-114 briefing, slide renderer and approved visual goldens are unchanged.

| Deck | Frames | Composition and reveal |
| --- | ---: | --- |
| Before and after | 3 | Matching columns put the response and the reconstruction in the same reading order. Each log sits next to the activity it explains. The VPN log appears immediately on slide one. The proxy evidence appears only on the second step of slide two. |
| Key step | 2 | The map separates the admin hash path from VPN access. The endpoint annotation now points to the rundll32 process instead of the word processor. The second step adds the VM hosts, edge 9 and DC01 service log. |
| Overlap | 2 | The header gives the exact bounds of the 59 hours between cleanup and isolation. Short task names fit the chart. The second step points to the continuing beacon without covering the response row. |
| Sequence | 2 | Two editable diagrams on one slide preserve messages 1–9. Authentication and its alternatives occupy the left panel. Parallel file access and log clearing precede the archive transfer on the right. The three findings appear together on the second step. |
| Text only | 1 | Completed work and open items have separate columns. The detection rule keeps its indentation. The example markup, braces and URL remain literal text. |

The original decks passed the page and text checks in `fx43-before` despite the visual problems. E-5 now measures visible text and images, map nodes, diagram arrowheads and annotations on every frame. It compares block and mark timing with the authored document. Both placed maps also check the visible nodes and labels, including deferred edges. Image marks intentionally overlay evidence. A reviewer still checks what they point to and whether the composition communicates the incident clearly.

## 13. Functional timing

This comparison predates the E-5 geometry checks and E-9. The current catalog has 19 functional rows, nine in the corpus spec and ten in the original spec. Section 14 records verification on the updated selection.

`fx02-functional` and `fx24` used `CARTULARY_HARNESS_CACHE_MODE=off make test-slice OWNER=module.reportcomposition ROWS=…` with the complete functional selection at each point. Both include setup and teardown. fx24 passed all 18 rows in 101277 ms against 12 rows in 75188 ms. Wall time increased by 26089 ms (34.7%) with six new scenarios. The rows below use the unique suffix or the new row name. Rows can run concurrently. The wall times are single observations with different workloads and do not establish a performance trend.

| Functional row | Baseline (ms) | FX-24 (ms) |
| --- | ---: | ---: |
| `9898ed3e77` | 4750 | 5133 |
| `a37a058aca` | 6056 | 6035 |
| `5eef5d9da5` | 5681 | 11959 |
| `6509a0cdb0` | 16682 | 17238 |
| `de7e4f612e` | 16081 | 16201 |
| `08482dacca` | 6839 | 6433 |
| `5c9835e68e` | 13306 | 13314 |
| `a4afbcead5` | 17966 | 17828 |
| `identity_briefing` | new | 28977 |
| `image_custody` | new | 13724 |
| `literal_content` | new | 11564 |
| `8ed28a8289` | 14561 | 15673 |
| `e497f65e01` | 11234 | 11142 |
| `8af3548609` | 7731 | 7663 |
| `c743d2572b` | 6982 | 16066 |
| `retained_exports` | new | 17445 |
| `story_dim` | new | 5952 |
| `story_steps` | new | 37585 |

## 14. Validation and handoff

### Original acceptance before follow-ups

The standard gate passed on the FX-25 tree before the follow-up test edits. `CARTULARY_TEST_RUN_ID=fx25b make check` exited 0 after 72,458 ms with 2,075 passing rows and no skips. The harness reused 350 of 408 work units. The earlier `fx25` gate failed only the source ownership check and completed 537 cleanup steps. The only product-tree change between those gates registered the new test in the ownership manifest. It does not affect the functional or visual recordings.

The eight original cases passed with verified data. Each functional case has a recorded negative control in FX-12, FX-18, FX-20c or FX-23a. None of those temporary mutations is retained. The six shared contracts required seven value corrections in three decks and no persisted customer data migration. Product changes affect web presentation, shared drawing and diagnostics. Existing export bytes stay unchanged.

### Reproducing the acceptance checks

Run from the repository root with a distinct `CARTULARY_TEST_RUN_ID` for each invocation. Section 11 gives the retained run names under `.cartulary/test-results/`. Inspect `run-summary.json`, row results and cleanup for the corresponding run. Use `make explain-run RESULTS_DIR=.cartulary/test-results/<run-id>` for a failure.

1. Use `make task-guide OWNER=module.reportcomposition` to locate the two functional spec files and their 19 row IDs. Set `CARTULARY_HARNESS_CACHE_MODE=off` and run `make test-slice OWNER=module.reportcomposition ROWS=<comma-separated-ids>`. Select the entire `module.reportcomposition.browser` family, including `image_confidentiality`. Expect nine corpus cases and ten inline cases. The worker needs no seed kit, PDF, website or documentation at runtime.
2. Keep the v3 manifest, provenance, credits, licenses and six corrected deck dependencies together. Any byte change within the frozen inputs requires deliberate versioning. Run the admission and consistency rows before adding a consumer. For shared drawing changes, exercise the Chromium drawing and installed renderer rows as well as the browser cases. Production and measurement bundles now key the shared drawing package.
3. Compare with `make browser-e2e SUITE=visual` using fresh run IDs and cache disabled. Reconcile 270 active images, including the four additions in §12. Preserve the prior six builder images. Keep the general refresh separate from drift investigation. FX-38 records the two ordinary runs after the briefing redesign.
4. Run `make test-slice OWNER=module.reportcomposition ROWS=module.reportcomposition.frontend.pdf_confidentiality,module.reportcomposition.frontend.pdf_alignment` for the disclosure and alignment controls.
5. Run `make check` on the completed implementation and `make lint-markdown` for tracker changes. FX-25 is historical. Visual comparison, cold CI-only work and release acceptance have separate scopes.

### Additional findings and ownership

The producer regression test passed under `make harness-contract SUITE=contract` in `fxv5p-graph`. The command exited 2 with one product assertion failure in the boundary fixture. The failing unit passed in `fxv5p-boundary` after replacing its stale package list with the actual policy roots.

`CARTULARY_HARNESS_CACHE_MODE=cold make test-slice SUITE=beyond-check` in `fxv5p-cold` exercised CI-only work affected by the bundle key change. It exited 2 with product assertion failures. It completed 145 work units and all 278 cleanup steps. Five of 775 rows failed. The map failure drove the FX-V5a refinement and passed on recheck in `fxv5a2` and `fx24`. The remaining four failures were outside Report Composition. The owner requested targeted fixes and rechecks after the original handoff.

### Workbook and Timeline follow-up

All four rows passed after aligning the scenarios with the adopted contracts. These changes affect tests, their shared helper and catalog only. No application, stored data, query behavior or golden changes were needed for this follow-up.

| Owner | Row | Cause and verification | Cold run |
| --- | --- | --- | --- |
| Workbook | `authoring_candidates_assessments` | The subject state picker is a combobox. Choosing `canonical` filters out the newly created stubs. Verify staging, one explicit query and retained selection. | `fx29` |
| Workbook | `entity_find_window` | `retired` is not a Host or Identity state. The helper masked this with a text action on a select. Use `canonical` and verify the new stub remains outside the query until filter removal on both sheets. | `fx30` |
| Workbook | `enum_equality_choices_remain_explicit_and_preser_28bc32bc06` | The test assumed case folding. Exact enum comparison returns the one seeded row for `disabled` and none for `Disabled`. Verify that the second result is current and the custom spelling survives. | `fx31` |
| Timeline | `bulk_tag_characterization` | The earlier expectation removed spaces but kept a decomposed accent. Verify the exact raw draft separately from the NFC submission, stored label and unchanged unselected record. | `fx28` |

Core 01 defines exact enum inclusion and the two entity state tokens. Core 02 REQ-02-274 defines initial state. Core 03 REQ-03-297 and Core 01 REQ-01-321 and REQ-01-322 distinguish authoring from tag binding.

The six invocations used `CARTULARY_HARNESS_CACHE_MODE=cold make test-slice OWNER=<owner> ROWS=<row-ids>` with distinct run IDs. The table uses row suffixes under `module.workbook.browser`, `module.workbook.browser_stateful` (enum) and `module.timeline.browser`. Run `fx28` also selected `module.timeline.frontend.timeline_bulk_tag_plan_a111000001`. Run `fx27-unit` covered `package.test_utils.boundary_support.index_suite_466a5263a0` and `fx27-text` covered `module.workbook.browser_stateful.query_continuation_canonical`. All seven selected rows passed with zero cache hits and no failed or blocked cleanup steps. These targeted checks preceded the full cold rerun below.

### Combined cold verification

On 2026-12-19, FX-33 reran the entire `beyond-check` selection on the working tree based on `51b65f26a` after the targeted fixes. The command was

```sh
CARTULARY_TEST_RUN_ID=fx33-cold CARTULARY_HARNESS_CACHE_MODE=cold make test-slice SUITE=beyond-check
```

The command exited 0 in 18 min 10.53 s. All **775 unique rows passed** across 582 Playwright, 144 Go and 49 Vitest rows. The completed row IDs exactly matched the plan from `fxv5p-cold`. The 30-event map, assessment candidate filtering, Entity Find, exact enum equality and Timeline bulk tagging all passed together. No further code or test changes were needed.

All 145 work units passed with 130 cache misses, 15 bypasses and zero hits. The read boundary was enforced. No units were skipped or cancelled. All 278 cleanup steps succeeded without a blocked step.

The retained run is `.cartulary/test-results/fx33-cold/`. Its `run-manifest.json` records the source digest and cold selection. The results are in `run-summary.json`, `rows/` and `cleanup-results.json`. Use `make explain-run RESULTS_DIR=.cartulary/test-results/fx33-cold` for the summary. This verifies the complete `beyond-check` selection. The standard gate and visual comparisons have their own earlier results in §11.

### Briefing validation and handoff

FX-35 through FX-38 followed the cold run. The redesign changes only the browser fixtures, their tests, the requested image, its generated inventory and this record. The earlier aggregate and cold results apply to the earlier tree.

The following checks passed. Each run has a directory under `.cartulary/test-results/` with its run ID.

- `make lint` with `CHECK=types`, `CHECK=frontend` and `CHECK=frontend-boundary` ran as `fx36-cols-types`, `fx36-lint` and `fx36-boundary`.
- `fx36-dim` ran `make test-slice OWNER=module.reportcomposition ROWS=module.reportcomposition.browser.story_dim` with caching off. The full investigation still exercises the final reveal and preservation of the original slide.
- The visual fixture registry and generated artifact policy rows passed in `fx38-registry` and `fx38-policy`. The catalog, schema and generated drift checks passed in `fx38-catalog`, `fx38-schema` and `fx38-generated` via `make source-check`.
- `fx38-a` and `fx38-b` each ran `CARTULARY_HARNESS_CACHE_MODE=off make browser-e2e SUITE=visual` and exited 0. Each passed all 55 rows, reconciled 270 captures and 34 registered fixtures without discrepancies, and completed all 41 cleanup steps. Both ran on the same source and golden manifest (SHA-256 `040daad92bf6e695e47f84d408a32d181cd468d3578b83d2824db65a224f3fb2`).

### Investigation map validation and handoff

FX-39 through FX-42 advanced the active corpus to `fixtures/report-builder/v2/`. All 33 payloads, including the incident data, source bindings, evidence and expected values, have the same sizes and hashes as v1. Only one shared dependency changed. The full-map file is 8,597 bytes with SHA-256 `44446e2c7f92d8bb55e9ccd114ba81ca131f61ce3cbce1bb30f859cc7274b78a`. The v2 manifest SHA-256 is `12c895b49cdf0d226c30ee8cda8ffc8503b846ae02eafd9804f66992301675f6`. The manifest format remains v1. Its revision is a positive integer and admission checks it against the chosen directory. FX-44 subsequently moved those consumers to v3.

- `fx40-gen` regenerated the validators. `fx40-admit` checked admission, including rejection of a mismatched revision. `fx40-unit` verified corpus consistency and covered image pixels. `fx40-dim` exercised E-6, including the final-step opacity of all unselected parts.
- The first control in `fx41-overlap` stopped on the original automatically placed help desk box. The revised check measures placed boxes and checks all visible labels. In `fx41-old-layout` it rejected the original workstation and server overlaps, a group heading collision and overlapping phishing labels. The restored deck passed `fx41-final` with all 14 story pages. No control mutation remains.
- Type checking, frontend lint and frontend boundaries passed under FX-41. `fx42-scripts`, `fx42-go`, `fx42-catalog`, `fx42-schema`, `fx42-generated` and `fx42-policy` passed script and Go lint, catalog validation, JSON shape, generated drift and generated artifact policy checks.
- `fx42-shared` passed all nine selected rows with caching off, including canonical save and store round-trip, deck document and stage contracts, page counts, Chromium drawing, SVG admission, installed renderer and sandbox export. The exact `make test-slice OWNER=module.reportcomposition` selection is in `.cartulary/test-results/fx42-shared/run-manifest.json` under `declared_inputs.ROWS`.
- `fx42-visual` ran `CARTULARY_HARNESS_CACHE_MODE=off make browser-e2e SUITE=visual`. All 55 rows passed, including the four corpus captures. The 270 active images and 34 registered fixtures reconciled without discrepancies. All 41 cleanup steps succeeded. The golden manifest hash matches FX-38.
- `fx42-cold` ran `CARTULARY_HARNESS_CACHE_MODE=cold make test-slice SUITE=beyond-check` to exercise the new fixture roots under the enforced read boundary. It exited 0 in 18 min 8.78 s. The same 775 unique rows as FX-33 passed, including admission, native schema parity and all 18 Report builder browser rows. All 145 work units passed with 130 misses, 15 bypasses and zero hits. All 278 cleanup steps completed.

The shared, visual and cold runs used the same source digest, `sha256:01f95f94a0bf0c4f21ba8860076d47bc1ddedf33a82119d358b7de1ae2c41d4d`. Their summaries, row results and cleanup records are under `.cartulary/test-results/<run-id>/`. This follow-up used the affected checks above. The earlier standard gate remains recorded at FX-25.

### Five-deck validation and handoff

FX-43 through FX-51 advanced the active fixture directory to `fixtures/report-builder/v3/`. The manifest SHA-256 is `aa3d595146fe7607bba3f51cd04e925107113b995c5e8b9fae2440f1ed1a8542`. The schemas are unchanged. Consumers that locate the corpus by path must use v3. The 33 payload entries and full-map pin match v2 exactly. Only the five redesigned deck pins changed.

The comparison with the original files preserved the slide IDs, all 15 original block IDs and steps, source bindings, evidence identities, crops, covers, diagram reveals and mark timing. The two views of the response retain 12 messages in total. The sequence retains nine messages, including the parallel operations. All ten timeline task IDs, time ranges and states match. The key-step graph retains its eight nodes and seven connections.

- `fx49-type` exported one PDF per deck. Its ten slide captures match the individually reviewed frames byte for byte. The five PDFs have 3, 2, 2, 2 and 1 pages in the order given in §12. The handoff archive includes those ten frames and five PDFs. Temporary capture code was removed before `fx50-final`. No PNG was promoted.
- `fx50-final` ran `make test-slice OWNER=module.reportcomposition ROWS=module.reportcomposition.browser.story_steps` with caching off. All six decks passed, including 14 presentation steps, PDF page counts, page text and the two black covers. The controls and frontend checks are recorded in FX-50.
- `fx51-scripts`, `fx51-go`, `fx51-catalog`, `fx51-schema`, `fx51-generated` and `fx51-policy` passed script and Go lint, catalog validation, JSON shape, generated drift and generated artifact policy checks.
- `fx51-shared` found one failure in `module.reportcomposition.unit.canonical_digests`. The sequence summary stored `size` before `markdown`. Reordering those fields and updating the manifest restored canonical bytes. The five parsed documents still match the reviewed versions. `fx51b-admit` and `fx51b-unit` passed admission, corpus and covered-image checks. `fx51b-shared` passed all nine rows from the original selection with caching off. Its exact row IDs are in `.cartulary/test-results/fx51b-shared/run-manifest.json` under `declared_inputs.ROWS`.
- `fx51-visual` ran `CARTULARY_HARNESS_CACHE_MODE=off make browser-e2e SUITE=visual`. All 55 rows and 41 cleanup steps passed. All 270 captures and 34 registered fixtures reconciled. The golden manifest hash still matches FX-38.
- `fx51-cold` ran `CARTULARY_HARNESS_CACHE_MODE=cold make test-slice SUITE=beyond-check` with the read boundary enforced. It passed the same 775 unique rows as FX-42 in 18 min 10.16 s, including all 18 Report builder browser rows. All 145 work units passed with 130 misses, 15 bypasses and zero hits. All 278 cleanup steps completed.

The final admission, unit, shared, visual and cold runs used source digest `sha256:f601d42df40e52da7c5576d33cffa574be7cc3a010e44f6905d983f2694e4bc6`. This follow-up used the affected checks above. FX-25 remains the earlier standard gate. The separate PDF geometry comparison followed in FX-52 through FX-55.

### PDF alignment validation and handoff

**RC-FIX-101 and RC-AC-BUILDER-001 passed for all six shared decks.** E-5 captures the drawn slide in the builder at each reveal and exports both page modes through the public workflow. The `steps` pages use those frames in order. Each `slides` page uses its slide's last frame. The previous text, page count, source and black-cover assertions still run. No change to the renderer, authored decks, fixture revision, profile, fonts, masks or goldens was needed.

The test worker loads the pinned local PDFium WebAssembly package and Sharp for PNG decoding. It reads only the test's own PDF downloads and screenshots. It checks 960 × 540 pt before rendering at 96 dpi, then requires both images to be 1280 × 720. It never resizes the pair or corrects their positions. The alignment measurements run on the unshifted images.

- Compare the page and each occupied 160 × 144 region. Score integer offsets from −2 through +2 on each axis by symmetric squared error, including the background. Prefer the smallest displacement on ties. The extra pixel beyond the acceptance limit lets the test reject a better match outside tolerance. The search window limits the reported offset for larger defects.
- Check every pixel against the other image's 3 × 3 neighborhood in both directions. Average RGB into an ink value to account for screen and print font smoothing. Reject missing or extra detail when the value lies at least 128 levels outside the local range on the 0–255 scale. This catches lost strokes even when the region's best offset is zero. Empty or malformed pairs fail. The comparison measures geometry and prominent detail. It does not establish identical color, subpixel placement or identical antialiasing.
- The early foreground comparison (`fx54-measure`) favored darker neighbors at tile edges. In the smaller regions of the diagnostic `fx54-distance`, the ambiguous offsets followed straight grid lines or a diagonal connector. `fx54-edges` and `fx54-regions` inspected those regions. `fx54-distance` exited 143 despite a passing graph and is excluded from acceptance. `fx54-grid` used the original Phase 5 region size, symmetric scoring and the independent detail check.
- In `fx54-control` a temporary 1 px title shift on the first before-and-after page passed. A 2 px title shift on the text-only slide failed in both modes, with a local horizontal offset of −2 px and global offset of zero. Both controls were removed. The five permanent cases in `module.reportcomposition.frontend.pdf_alignment` cover the inclusive boundary, larger shifts, isolated low-contrast movement, lost or added detail, and empty or truncated input.

**Final measurements in `fx55-browser`.** Each cell lists the largest local offset in CSS pixels per page in export order. All 21 whole-page offsets were (0, 0). The largest unmatched ink difference was 115 levels.

| Deck | Steps | Slides |
| --- | --- | --- |
| `before-after` | 0, 0, 0 | 0, 0 |
| `full-map` | 0, 0, 1, 1 | 1 |
| `key-step` | 0, 0 | 0 |
| `overlap` | 1, 1 | 1 |
| `sequence` | 1, 1 | 1 |
| `text-only` | 1 | 1 |

Reproduce from the repository root with fresh run IDs. After a dependency change use `make bootstrap PART=frontend`. For the page measurements use `CARTULARY_HARNESS_CACHE_MODE=off make test-slice OWNER=module.reportcomposition ROWS=module.reportcomposition.browser.story_steps HARNESS_DIAGNOSTICS=raw`. Read the selected Playwright report's JSON attachments named `alignment-<deck>-<mode>-<slide>-<step>`. Each gives the whole-page offset, occupied region count, largest regional offset and location, and peak unmatched intensity and location. Keep raw test artifacts local.

- `fx55-catalog`, `fx55-toolchain`, `fx55-schema`, `fx55-generated` and `fx55-policy` passed the source and generated artifact checks.
- `fx55-render` passed five rows covering the comparison controls, corpus, Chromium drawing, installed renderer and sandbox export. All 16 cleanup steps completed.
- `fx55-browser` passed both `identity_briefing` and `story_steps` in 104.74 s with 23 cleanup steps completed. The identity briefing shares the presentation helper. Both final test selections ran with caching off and the read boundary enforced on source digest `sha256:dff69aceb683ecf5c91c12d3ad7f11ba4fa14bac92651625ab877a2c7aca3265`. Exact row selections are in their run manifests. These targeted checks follow the earlier broad results in FX-51.

### Visual golden promotion validation and handoff

**FX-56 through FX-61 complete.** The original graph ran the registry check alongside snapshot work. The visual stage now requires a single successful schema and fixture identity check before any screenshot group starts. Both comparison and update finalizers depend directly on that check. A failed screenshot group can still report its evidence. A rejected registry blocks the finalizer because no screenshot group could run.

Before publishing a passing result, the finalizer verifies the current run's registry unit and requires both the registry metadata and fixture matrix to match the SHA-256 of the bytes used for reconciliation. A valid update still stages and promotes the PNG directory and inventory together. See the [maintenance guide](../guides/cartulary_visual_golden_maintenance.md#review-and-acceptance) for the registry check and refresh procedure.

**Rejection evidence.** Both real controls ran `make browser-e2e-visual-update` with an intentionally incorrect fixture title and caching off. The original registry was restored after each invocation.

- `fx59-reject` blocked all 49 capture rows. The finalizer still attempted to read absent group results and raised a secondary artifact error. FX-60 added the direct dependency.
- `fx60-reject` exited 2 as intended. Only `web.design.static.visual_fixture_registry` failed with `test_assertion_failure`. The harness skipped all five groups and the finalizer. All 49 capture rows reported `skipped_dependency`. No snapshot staging directory, candidate manifest, group result or target result appeared. All 20 cleanup steps completed.
- Before the changes, after each rejection and after the final suites, the same 270 relative PNG paths had identical SHA-256 values. The inventory `tools/frontend_visual_golden_manifest.json` stayed at `040daad92bf6e695e47f84d408a32d181cd468d3578b83d2824db65a224f3fb2`. The restored registry matched the ordinary comparison's digest `4bc8b89b815ed4b3c44a78748ddb1981c1f05935e18eeca7e228fe5ea0105293`.
- The permanent promotion test rejects missing, failed, skipped, unrelated, incomplete or stale registry evidence. It compares filenames and bytes in both the reviewed and staged folders, checks both inventories and verifies that no receipt or backups appeared. The same candidate then promotes with valid evidence in a temporary directory. No repository golden refresh was needed.

**Final checks.** Run IDs below resolve under `.cartulary/test-results/`. The planner, browser harness, visual and cold runs used source digest `sha256:d2bca3ca177a05880b02de42ddc77f6e8306f587e5fad7959387cb1c42a962ab` with the read boundary enforced.

- `fx60-plan` passed `harness.command_surface.unit.work_graph_planner` for both visual commands and the unaffected functional and stateful plans. `fx61-browser` passed artifact assurance, Playwright adapter and browser lane policy with caching off. Exact `make test-slice` row selections are in each run manifest under `declared_inputs.ROWS`.
- `fx61-scripts`, `fx61-go`, `fx61-schema`, `fx61-catalog`, `fx61-surface`, `fx61-generated` and `fx61-policy` passed script and Go lint, schema, catalog, command surface, generated drift and generated artifact policy checks.
- `fx61-visual` ran `CARTULARY_HARNESS_CACHE_MODE=off make browser-e2e SUITE=visual`. All 55 rows passed across the default and claimed network profiles in 211.25 s. Reconciliation accounted for 270 captures, 270 active PNGs and 34 registered fixtures with zero missing, ambiguous, orphaned or unresolved entries. All 41 cleanup steps completed.
- `fx61-cold` ran `CARTULARY_HARNESS_CACHE_MODE=cold make test-slice SUITE=beyond-check` because the shared planner controls when browser finalizers launch. All 145 work units and the same 775 unique rows as FX-51 passed in 18 min 15.16 s, including 18 Report builder browser rows. There were 130 cache misses, 15 bypasses and zero hits. All 278 cleanup steps completed.

### K-5 release validation and handoff

**K-5 closed.** `CARTULARY_TEST_RUN_ID=fx63-release CARTULARY_HARNESS_CACHE_MODE=off make release-check` exited 0 in 515.265 s. Use a fresh run ID for a new invocation. The read boundary was enforced on source digest `sha256:d2bca3ca177a05880b02de42ddc77f6e8306f587e5fad7959387cb1c42a962ab`, the same source as FX-61.

- The seven passing row IDs exactly matched `make target-plan TARGET=release-check DETAIL=rows JSON=1`. They covered package startup, operational recovery, reference packs, the benchmark claim, the license report, the software bill of materials and the recovery operator process. All 27 work units ran without cache reuse. All 40 cleanup steps completed. No repairs or reruns were needed.
- The package probe uses `contracts/report-composition/fixtures/full-map.v2.json` in `slides` mode. Its source SHA-256 was `44446e2c7f92d8bb55e9ccd114ba81ca131f61ce3cbce1bb30f859cc7274b78a`. Each attempt had to report a rendered one-page PDF with a digest matching the output bytes. The probe compared the two fresh outputs in each scenario.
- Inspected `artifacts/renderer-container.json` under each of `standup-package-smoke`, `standup-operational-recovery-smoke` and `standup-reference-pack-smoke` in `.cartulary/test-results/fx63-release/`. Each recorded two successful `deck_pdf` attempts, native loopback observation and verified cleanup. All three reported the same 62,749-byte PDF with SHA-256 `e255ec3673fe44bb9d9075322df6f99c56097f981280d53551f711819b39bcdd`.

This completes the release-check scope for the shared deck. [FX-55](#pdf-alignment-validation-and-handoff) covers alignment and reveal order across all six decks. The separate release measurement and release decision stages were outside K-5. No deployment, repository commit or push was performed.

### Audit validation and handoff

FX-65 through FX-69 closed all four findings. The passing targeted runs below and `fx68-check` enforced the same read boundary on source digest `sha256:139aa66b8f80bb78682b08eba4dd2a68da9b8f218cb89ff97f2e69519ba0d5b5`. Each passed its retained-secret scan. Run IDs refer to directories under `.cartulary/test-results/`.

| Finding | Resolution and evidence |
| --- | --- |
| A-01 · AC-687 and RC-FIX-110 | E-9 uploads synthetic PNG and JPEG sources with EXIF author, location and thumbnail data. It checks the editor, Present and both PDF modes. Only the two expected cropped rasters were present. Every covered pixel was black, all retained samples matched, and the inspector found no original files, thumbnails or private markers. Fresh previews and row comparisons verified that both originals, versions and blob identities survived each operation unchanged. |
| A-02 · Final acceptance | The final `make check` covered both the alignment and confidentiality controls. All 19 functional browser rows also ran without cache reuse. The earlier FX-25 gate and §13 timings describe the original implementation. |
| A-03 · Retirement | The [analyst guide](../user_guides/report_builder_analyst_guide.md#2-decks) and the builder, list and drawer notes now agree with Design §13.2 and E-8. Retired decks follow active decks and open read-only. Existing jobs can finish. Past exports remain available and deletion requires incident editing rights. |
| A-04 · Comparison scope | K-2 now counts both page modes for every shared deck. E-5 checks 14 reveal pages and seven completed slides in twelve exports. [FX-55](#pdf-alignment-validation-and-handoff) records the 1 px result. E-1 checks repeatability and E-9 checks disclosure separately. |

**Failure investigation and rechecks**

- The first `make test-slice` in `fx65-unit` rejected a planted original by its EXIF marker before reaching the whole-file assertion. The inspector now checks complete files first and separate controls exercise individual markers. The first `make lint CHECK=types` in `fx65-types` found an optional EXIF read. The fixture now asserts that EXIF exists before checking its contents. Both failures were in the new test code. No renderer change was needed.
- `fx65-unit2` passed the PDF disclosure controls, corpus tests and decoded PNG producer regression with caching off. `fx65-private` passed E-9 alone. The controls cover exposed pixels, hidden files, metadata, thumbnails, extra images and unsupported encodings. The test inspector uses the renderer's pinned `pdf-lib` version and checks the opaque fixtures against the renderer's current PDF profile. It rejects unexpected stream encodings. Its results apply to these exports and do not establish safety for arbitrary PDFs.
- `fx65-types2` and `fx68-frontend` passed `make lint` with `CHECK=types` and `CHECK=frontend` respectively. The four `make source-check` runs `fx65-catalog`, `fx65-toolchain`, `fx65-schema` and `fx65-generated` passed. The generated artifact policy row passed in `fx65-policy`.
- `fx65-browser` passed six affected browser cases and `fx68-builder` passed the other thirteen. The two selections together matched the full functional family with no overlaps or omissions. To repeat either selection, use the exact `declared_inputs.ROWS` from its `run-manifest.json` with `CARTULARY_HARNESS_CACHE_MODE=off make test-slice OWNER=module.reportcomposition ROWS=<comma-separated-ids>` and a fresh run ID.
- `CARTULARY_TEST_RUN_ID=fx68-check make check` exited 0 in 484.770 s. The 2,077 distinct passing rows matched `make target-plan TARGET=check DETAIL=rows JSON=1`. All 408 work units passed with 138 cache hits, 239 misses and 31 bypasses. None were cancelled or skipped. All 537 cleanup steps completed.

**Handoff**

The file sets and SHA-256 digests matched the manifests for 33 v3 files, six shared decks and 270 visual goldens. E-9 builds its inputs in memory. The frozen corpus, golden inventory and customer data require no migration. The separate visual, cold and release results in `fx61-visual`, `fx61-cold` and `fx63-release` apply to their earlier source. They were not repeated for this audit.

`make lint-markdown` and Git whitespace checks passed. The working tree at handoff includes 64 modified paths, the tracker and 66 untracked files across the full effort. Only the original tracker draft is staged. A commit from that index alone would omit the completed tracker, implementation and fixtures. Staging was left unchanged. No commit, push or deployment was made.

The [maintainer's deck review](report-builder-build-tracker.md) in row 6 Review and [owner follow-ups O-1 through O-3](report-builder-follow-on-remediation-tracker.md#owner-follow-ups-outside-this-delivery) remain with their respective owners.
