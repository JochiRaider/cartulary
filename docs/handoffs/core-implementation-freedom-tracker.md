# Core implementation freedom: plan and drafts

Status: plan written on 2026-12-14. Units M-1, M-2, M-3, M-4 and M-8 are
adopted and applied, M-8 with its third sentence. Adopting M-3 and M-4
answered Q-M3 and Q-M5, and Q-M1 was answered on 2026-12-14. M-7 is
adopted and applied in its part M-7a. Q-M2 was answered on 2026-12-14;
M-5 is adopted and applied in its parts M-5b, M-5c and M-5d, and its part
M-5a waits on Q-M7. M-6 is adopted and applied in both its parts.

Date: 2026-12-14.

## Source

The third finding of the 2026-12-13 review of Core 00 to Core 05 against
`docs/research/nlspec-spec.md`: the Core states internal mechanism as
requirements, points at downstream code, and rarely marks a freedom.

The first finding is closed in
`docs/handoffs/core-present-tense-freestanding-tracker.md`. The second is
closed, apart from owner decisions, in
`docs/handoffs/core-define-once-economy-tracker.md`.

## What the standard asks

Three passages of the standard bear on this finding.

- "Specify behavior, not mechanism" (Appendix B): say what the system
  does, "unless the internal mechanism is load-bearing". The test
  (section "How to Tell the Difference") is whether two implementations
  that choose differently are interchangeable to a caller.
- "When you don't care, say so" (Appendix B): a freedom is written down,
  because silence could be a gap.
- "What an NLSpec Is Not": the specification is the source and code is
  derived from it. A specification that cites a test file or a source
  folder as its evidence points the wrong way.

The standard does not forbid internal content. It says an NLSpec
describes "the surface *and internals*", and "When in doubt, over-specify
— but specify once". So a mechanism stated as a requirement is a cost the
owner may accept. The departures this plan treats as defects are narrower:

1. a pointer from the Core to a downstream file, test or command;
2. a mechanism rule with no statement of the property it protects, so the
   rule cannot be checked by behavior;
3. a mechanism rule stated outside the one place that owns it;
4. no statement of how silence is read.

## What Core 00 already decides

Core 00 REQ-00-070 to REQ-00-076 adopt seven contracts, each called an
"implementation architecture contract": Core 01 §2.1 for workbook-grid Projections, Revisions, the
backend Workbook module, Entities, Indicators and Collaboration, and Graph
Projection NLSpec §8.1 for Graph Projection. Each owns package topology,
construction and import direction for its owner "only", and each "MUST
NOT" change public behavior. REQ-00-081 says such a contract is revised
or withdrawn when it conflicts with a later adopted behavioral owner.

Package structure for those seven owners is therefore a deliberate,
labelled class, not an accident. This plan does not propose to remove it.
Question Q-M1 asks whether the class stays as it is.

## What was measured

Measured on Core 00 to Core 05 as they stood on 2026-12-14, by script.
Word patterns find mentions, not meanings, so each figure is a floor.

- **Downstream pointers.** 41 mentions of a source path, a contract
  file, a test file, a package folder or a Make target, on 23 lines. 23
  of the 41 are in one table, the telemetry table of Core 04 §4.4. 3 are
  in acceptance criteria. The other 15 are spread over Core 00, Core 01
  and Core 04.
- **Internal Go names.** 20 names in code spans that follow Go naming,
  such as `ListRestoredNonterminalPageTx`, in 25 mentions. 19 exist as
  identifiers in the Go source. One, `RestoreProjectionRebuilder`, is a
  contract the Core defines; the Go source has no identifier of that
  name.
- **Programming-technique rules.** 12 sentences forbid or require a
  technique by name, such as reflection, a goroutine queue or a CSS
  offset. Unit M-4 lists them. The first count, 10, missed two that a
  wider word list found.
- **Structure words.** 173 mentions of words such as "facade",
  "application assembly", "import topology" and "test support". 39 are
  inside the adopted architecture contracts and the seven criteria that
  verify Core 01 §2.1. 134 are outside them. The first version of this
  plan gave 153, 53 and 100; a recount with the same word list on
  2026-12-14 gives the figures here. Unit M-7 reads the mentions outside
  as whole sentences.
- **Freedom markers.** "MAY" occurs 443 times. "The implementation MAY"
  or "implementations MAY" occurs 24 times: 11 grant a freedom of
  mechanism or of presentation form, and 13 permit optional behavior that
  a caller can observe. 5 other sentences mark a freedom in other words,
  such as "does not prescribe cron, systemd, Kubernetes".
- **A rule on silence.** Core 00 has none. REQ-00-002 defines MUST, SHOULD
  and MAY and says nothing on what the absence of a rule means.

The finding is smaller than the first two. Most of what looked like
mechanism is the adopted architecture-contract class.

## Rules every unit applies

1. A pointer is removed only when the Core states the rule itself, or
   names the requirement or criterion that does. The file the pointer
   named is not edited.
2. A typed contract, test or command may be named when its name is a
   value a caller or operator meets, such as a constant in a wire object
   or a command an operator types. Unit M-3 marks those.
3. A mechanism rule is kept unless its owner releases it. A unit may add
   the property the rule protects; it removes the rule only on an explicit
   decision.
4. A freedom is written as "MAY" with the bound it must respect, or as
   "does not prescribe".
5. An acceptance criterion names what its requirement names. Where the
   requirement uses a module's name, the criterion does not use a folder.
6. Replaced text is quoted in Appendix J at adoption.
7. No unit changes a typed contract, a test or the threat-model contract.
   Where a unit shows that one of them lacks something, the plan reports
   it.

## Units

| Unit | What it does | Size | State |
| --- | --- | --- | --- |
| M-1 | The telemetry threat table names criteria in place of files | 6 cells, 1 heading cell, 1 paragraph | Adopted 2026-12-14 |
| M-2 | Three criteria name the module in place of its source folder | 3 clauses | Adopted 2026-12-14 |
| M-3 | Sorts the other 15 pointers at files and commands | 5 kept. M-3a: 5 reworded, 1 sentence removed. M-3b: 4 reworded | Adopted 2026-12-14 |
| M-4 | Restates technique rules as the property they protect | 12 sentences. M-4a: 1 removed. M-4b: 2 reworded. M-4c: 3 reworded. 2 unchanged; 4 follow Q-M1 | Adopted 2026-12-14 |
| M-5 | Names ports and their operations in words | 20 names in 25 mentions: 19 mentions reworded in four parts, 6 kept; 2 names outside code spans reworded | M-5b, M-5c and M-5d adopted 2026-12-14; M-5a waits on Q-M7 |
| M-6 | Takes two library names out and states the property beside two mechanisms | 72 sentences read (70 tool or product mentions, 14 mechanism mentions); 4 sentences change | Adopted 2026-12-14 |
| M-7 | Gives structure rules stated in an owner's own section their class | 28 sentences in 14 requirements; M-7a adds one Core 00 requirement and moves nothing | Adopted 2026-12-14 |
| M-8 | States how silence is read | 1 requirement added to Core 00 | Adopted 2026-12-14 |

## M-1. The telemetry threat table cites test files

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

Core 04 §4.4 holds two tables. The second has a column "Verification
hook" whose six cells name thirteen paths and two Make targets: six
contract files, three test files and four golden-corpus paths. No other
part of Core 00 to Core 05 cites a `_test.go` file.

AC-048 asks that each entry of the threat model map "the threat to at
least one control and one verification hook". The threat model is the
typed contract `contracts/security/threat-model.v1.json`. It records its
hooks as catalog rows and test names, and it has entries for the
telemetry boundary. So the Core table is a second statement, in another
form, of what the downstream artifact records.

The OpenTelemetry NLSpec has acceptance criteria for each surface. The
draft names those criteria, which are specification text, and leaves the
tests to the threat model.

Proposed paragraph before the table.

Today:

> When an adopted OpenTelemetry subsystem is present, the telemetry portion of this threat model also uses these explicit verification hooks. These hooks are implementation-support evidence for the telemetry boundary; they do not by themselves create a Core 05 publication claim.

Proposed:

> When an adopted OpenTelemetry subsystem is present, the telemetry portion of this threat model also covers the surfaces below. Each row names the OpenTelemetry NLSpec acceptance criteria that verify its control. The rows do not by themselves create a Core 05 publication claim.

Proposed heading cell: "Verification hook" becomes "Verifying criteria".

Proposed cells, by the row's first cell:

| Row | Today | Proposed |
| --- | --- | --- |
| Exporter endpoint configuration and no-default egress | `` `contracts/otel/telemetry_config_schema.v2.json`, `contracts/otel/config_hazard_fixture_matrix.v2.json`, `internal/platform/config/config_otel_test.go`, `internal/platform/telemetry/exporter_test.go`, `make otel-conformance` `` | OTEL-AC-003, OTEL-AC-004, OTEL-AC-005, OTEL-AC-006, OTEL-AC-036 |
| Exporter headers and secret references | `` `internal/platform/config/config_otel_test.go`, `contracts/otel/telemetry_config_schema.v2.json`, `make otel-conformance` `` | OTEL-AC-004A, OTEL-AC-034 |
| Source snapshots, generated constants, normalized goldens, and retained raw captures | `` `contracts/otel/otel_source_snapshot.v1.json`, `contracts/otel/generated_constants_manifest.json`, `internal/testutil/golden/otel/corpus_manifest.json`, `make otel-conformance` `` | OTEL-AC-001, OTEL-AC-002, OTEL-AC-043, OTEL-AC-044 |
| Redaction-before-recording and attribute governance | `` `internal/platform/telemetry/privacy_test.go`, `contracts/otel/error_class_registry.json`, `internal/testutil/golden/otel/cases/OTEL-CORPUS-013`, `internal/testutil/golden/otel/cases/OTEL-CORPUS-018`, `make otel-conformance` `` | OTEL-AC-012, OTEL-AC-013, OTEL-AC-014, OTEL-AC-014A |
| Browser telemetry boundary | `` `contracts/otel/import_boundary.json`, `make build COMPONENT=web`, `make otel-conformance` `` | OTEL-AC-040, OTEL-AC-041 |
| Runtime failure invariance | `` `internal/testutil/golden/otel/cases/OTEL-CORPUS-017`, `internal/platform/telemetry/exporter_test.go`, `make otel-conformance` `` | OTEL-AC-037, OTEL-AC-038, OTEL-AC-039, OTEL-AC-039A |

How each proposed cell was chosen: I read each named criterion in full
and matched it to a clause of the row's "Required control direction".

Control clauses for which I found no criterion:

- Row 2: "protocol-owned overrides" and "oversized headers".
- Row 3: "raw captures stay under the harness run root and outside
  committed golden directories". No criterion names raw captures, the run
  root or committed golden directories.
- Row 6: "log mapping failure".

I searched the criteria by word. A criterion that covers one of these in
other words may exist.

Effect on meaning: none on behavior. The Core no longer names the
thirteen paths and two targets in this table.

Not changed and not checked: whether the threat-model contract has an
entry for each of the six surfaces. A word search found five telemetry
entries in it.

Exit checks:

- Core 04 §4.4 names no path under `contracts/` or `internal/` and no
  Make target.
- Each proposed criterion identifier exists in
  `docs/opentelemetry-instrumentation-nlspec.md`.
- AC-048 is unchanged.

## M-2. Three criteria name a source folder

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

Rule 5 applies. Each criterion below verifies a requirement that names
the module, and the criterion names a folder of the source tree.

| Criterion | Today | Proposed | Owner statement |
| --- | --- | --- | --- |
| AC-463 | "no package outside `internal/modules/imports` imports XLSX/OpenXML parser packages" | "no package outside the `imports` module imports XLSX/OpenXML parser packages" | Core 01 REQ-01-006: "a dedicated internal `imports` module" |
| AC-539 | "The root `internal/modules/projections` package has no production API" | "The root Projections package has no production API" | Core 01 REQ-01-690, row "Workbook-grid Projections": "The root has no production API." |
| AC-552 | "are constructed only by `internal/app/workbookassembly`." | "are constructed only by application workbook assembly." | Core 01 REQ-01-690, row "Workbook": "Application workbook assembly constructs concrete source adapters." |

Effect on meaning: none. REQ-01-690 says "Machine policies project these
rules", so the exact package paths stay in the machine policy, which is
downstream.

Exit checks:

- No acceptance criterion of Core 04 names a path under `internal/`.
- AC-463, AC-539 and AC-552 differ from their earlier text in the quoted
  clause only.

## M-3. The other pointers at files and commands

Adopted 2026-12-14 and applied as drafted; see "Adoption record for M-3
and M-4". Fifteen mentions on fourteen lines, in three groups. M-3b
follows the answer to Q-M3.

### Kept as they are

Five mentions stay under rule 2.

| Where | Mention | Why it stays |
| --- | --- | --- |
| Core 01 REQ-01-657, Table 2.1A-A | `` `db/migrations` `` as the constant value of `migration_root` | A value in a wire object |
| Core 01 §1, packaged-deployment paragraph | `` `apps/web` runtime path `` and `` `node_modules` runtime path `` | What an operator can observe in a package |
| Core 00 §5.2 | `` `tools/docs/spec-trace.mjs` `` and `` `make lint-markdown` `` | The document set's own checker; it describes how the documents are kept, not the product |

### M-3a. Six pointers at contract files, a folder and a tool file

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-670 | "The authored schema path is `contracts/incident-bundles/parties.row.v1.schema.json` and its schema ID is `cartulary.incident_bundle.parties.row.v1`." | "The row schema ID is `cartulary.incident_bundle.parties.row.v1`." |
| Core 01 REQ-01-647 | "are projected under `contracts/recovery`;" | "are projected into the Recovery typed contracts;" |
| Core 00 §5.1, Collaboration requeue row | "typed projections under `contracts/collaboration`" | "the Collaboration typed contract family" |
| Core 00 REQ-00-065 | "The Reference Pack major-4 row is the coordinated generic pre-production cutover amendment and matches `contracts/extensions/fragments/core00.recognition.json`." | Removed |
| Core 01 §2.1A, opening paragraph | "`db/migrations` is schema-evolution and database-contract infrastructure for the modular monolith. It is not a domain module and it MUST NOT become a second source of product behavior outside the owning Core or adopted subsystem specification." | "The authored migrations are schema-evolution and database-contract infrastructure for the modular monolith. They are not a domain module and MUST NOT become a second source of product behavior outside the owning Core or adopted subsystem specification." |
| Core 01 §2.1A | "recorded in `tools/schema_object_ownership_manifest.json` or a successor owner manifest." | "recorded in the repository's schema-owner manifest." |

Notes on each row:

- REQ-01-670: the schema ID identifies the contract. The file path is
  where the projection is stored.
- REQ-01-647: no schema ID for the Recovery set is named in Core 01, so
  the draft names the contract family in words.
- Core 00 §5.1: the row's rule cell says "The typed contract family is a
  projection, not an owner." The proposed words keep that sentence's
  subject. Other cells of the same column also name things that are not
  sections, so the cell keeps the item and loses only the folder.
- REQ-00-065: the table above the sentence holds the row
  `reference_pack`, `true`, `4`, which states the fact. The sentence adds
  a label for the adoption, which is history wording, and a claim that a
  projection file agrees with the Core. No other maintained document
  names that file. The sentence would be quoted in Appendix J.
- Core 01 §2.1A, opening: "authored migrations" is the term the next
  paragraphs and REQ-01-661 already use.
- Core 01 §2.1A, manifest: today's text allows "a successor owner
  manifest", so the path is already not binding.

Effect on meaning: none on behavior. After M-3a no typed-contract file,
and no file under `tools/` other than the document checker, is named in
Core 00 to Core 04.

Exit checks:

- Core 00 to Core 04 name no path under `contracts/`.
- `tools/schema_object_ownership_manifest.json` is named in no Core file.
- Each "today" text above is gone and each proposed text is present once.

### M-3b. The migration command

The Core names its other commands as an operator types them: it writes
`` `operator …` `` 40 times, for example "`operator backup create`", and
never the folder `cmd/operator`. It names the migration command by its
source folder four times and writes "`migrate up`" once, in Core 04
REQ-04-176. The packaging
file `deploy/mvp/Containerfile` installs the binaries as
`cartulary-server`, `cartulary-migrate` and `cartulary-operator`; the Core
uses none of those names.

By the Core's own convention for `operator`, the migration command is
`migrate`.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-661 | "`cmd/migrate` MUST select the migration purpose" | "the `migrate` command MUST select the migration purpose" |
| Core 04 REQ-04-167 | "the code line of `cmd/migrate` (REQ-04-176)" | "the code line of the `migrate` command (REQ-04-176)" |
| Core 04 REQ-04-153 | "`cmd/migrate` and Recovery commands MUST retain" | "The `migrate` command and Recovery commands MUST retain" |
| Core 04 REQ-04-176 | "On failure, `cmd/migrate` writes exactly one line to standard error." | "On failure, the `migrate` command writes exactly one line to standard error." |

Effect on meaning: none. The REQ-04-153 sentence also says "retain their
existing", which the first finding's tracker lists as open; this unit
leaves that wording.

Exit check: `cmd/migrate` is named in no Core file.

## M-4. Technique rules

Adopted 2026-12-14 and applied as drafted in the parts M-4a, M-4b and
M-4c; see "Adoption record for M-3 and M-4".

Twelve sentences name a programming technique as a rule. The words
"panic" and "goroutine" also occur in eleven sentences that say what the
system does when a component fails, such as "Unexpected loop return or
panic is `published_component_lost`". Those state behavior and are not
listed.

| Where | Sentence | Outcome |
| --- | --- | --- |
| Core 01 REQ-01-455 | "Contribution discovery by package initialization, reflection, filesystem scanning, or runtime plugins is forbidden." | M-4a: removed; Core 04 REQ-04-111 owns the rule |
| Core 04 REQ-04-111 | "Package initialization, mutable global registration, runtime or source-tree scanning, reflection-based owner discovery, and dynamic plugin loading are forbidden." | M-4c |
| Core 04 REQ-04-166 | "it MUST NOT create an unbounded goroutine queue." | M-4b |
| Core 01 REQ-01-657 | "MUST NOT panic or expose filesystem accessors." | M-4b |
| Core 01 REQ-01-638 | "Nil-receiver dispatch, anonymous runner work, inline execution, `context.Background()` goroutines, raw goroutines, and every equivalent unmanaged fallback are forbidden." | M-4c |
| Core 03 REQ-03-286 | "Implementations MUST NOT satisfy this requirement by inserting synthetic rows, calculating surface height from row count, applying fixed `100vh - Npx` offsets, or adding surface-specific minimum-height workarounds." | M-4c |
| Core 04 AC-494 | "no nil-receiver, anonymous-work, inline, or unmanaged-goroutine path executes." | Unchanged; it names what REQ-01-638 names, before and after M-4c |
| Core 01 REQ-01-620 | "Tests, source scans, route discovery, package reflection, and frontend components MUST NOT be registry authority." | Unchanged; it is a rule on which artifact is the authority |
| Core 02 REQ-02-218 | "MUST NOT add a central source-type switch, relation-name registry, or projection-derived fallback." | Unchanged; architecture-contract content, which stays under Q-M1 |
| Core 02 REQ-02-265 | "it MUST NOT contain a target-kind/source-type switch, target-to- relation map, source JSON-key predicate, global provider registry, dynamic SQL, or legacy fallback." | Unchanged; architecture-contract content, which stays under Q-M1 |
| Core 01 REQ-01-690 | "captures no ambient process environment" | Unchanged; architecture-contract content, which stays under Q-M1 |
| Core 04 AC-558 | "reject nil and typed-nil required dependencies without panic" | Unchanged; it verifies an architecture contract, which stays under Q-M1 |

### M-4a. One rule in two files

Core 01 REQ-01-455 and Core 04 REQ-04-111 both forbid the same ways of
discovering a configuration contribution. Core 04 §12.1 owns the
configuration kernel, and REQ-01-455 says "Core 01 does not define the
operator-facing configuration artifact, discovery precedence, key
registry, default locations, or validation error contract."

Proposed: the last sentence of REQ-01-455 is removed.

The owner sentence in REQ-04-111 names each of the four techniques, in
its own words, and one more ("mutable global registration"). REQ-01-455
keeps the property: "Application composition MUST construct one closed
deterministic catalog of the Core 04 configuration contribution and every
adopted source-owner namespace contribution."

Effect on meaning: none.

### M-4b. The property stated in place of the technique

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 REQ-04-166 | "Admission follows cheap payload and authorization checks; it MUST NOT create an unbounded goroutine queue." | "Admission follows cheap payload and authorization checks; a request that finds the eight pending places full is rejected and is not held in any other queue." |
| Core 01 REQ-01-657 | "The canonical repository source MUST be one cached validated snapshot of the embedded authored catalog and MUST NOT panic or expose filesystem accessors." | "The canonical repository source MUST be one cached validated snapshot of the embedded authored catalog. A catalog that fails validation MUST be reported as a typed safe failure of this contract and MUST NOT end the process abnormally. The source MUST NOT expose filesystem accessors." |

Notes:

- REQ-04-166 already sets the bound in its first sentence: "at most two
  active credential workflows and eight pending requests". Its fourth
  sentence gives the response to overflow. The proposed clause says what
  the technique rule protects: nothing waits outside those eight places.
- REQ-01-657: "MUST NOT panic" becomes the outcome an operator sees. The
  requirement already says the source is "constructed fallibly" and that
  the refinement owns "typed safe failures"; the proposed middle sentence
  states outright what those two imply for the embedded catalog. It is the
  one place in M-4 where a draft adds words the Core does not yet hold.

### M-4c. Lists kept as examples

This part follows the answer to Q-M5. In each requirement
the property is stated first, and the list names known ways to break it.
The draft makes the property the rule and the list its examples.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 REQ-04-111 | "Package initialization, mutable global registration, runtime or source-tree scanning, reflection-based owner discovery, and dynamic plugin loading are forbidden." | "A contribution MUST NOT reach the kernel by any other route; package initialization, mutable global registration, runtime or source-tree scanning, reflection-based owner discovery and dynamic plugin loading are examples of such routes." |
| Core 01 REQ-01-638 | "Nil-receiver dispatch, anonymous runner work, inline execution, `context.Background()` goroutines, raw goroutines, and every equivalent unmanaged fallback are forbidden." | "Work MUST NOT execute by any other path; nil-receiver dispatch, anonymous runner work, inline execution and a goroutine the runner does not manage are examples of such paths." |
| Core 03 REQ-03-286 | "Implementations MUST NOT satisfy this requirement by inserting synthetic rows, calculating surface height from row count, applying fixed `100vh - Npx` offsets, or adding surface-specific minimum-height workarounds." | "Implementations MUST NOT insert synthetic rows to satisfy this requirement. Calculating surface height from row count, applying fixed `100vh - Npx` offsets, and adding surface-specific minimum-height workarounds are examples of techniques that do not satisfy it." |

The property each list follows:

- REQ-04-111: "Each adopted namespace owner supplies its closed paths,
  wire decoder, overlay application, semantic validation, projection, and
  clone behavior through an explicit statically assembled contribution."
- REQ-01-638: "New and recovered work MUST execute only through named
  job-ID dispatch."
- REQ-03-286: geometry "MUST be independent of rendered row count", the
  work area "MUST fill the available workbook shell block size", and
  layout "MUST NOT introduce document-level vertical scrolling".

Effect on meaning:

- REQ-04-111 widens. Today five named techniques are forbidden; the
  proposed sentence forbids every route other than the static assembly.
- REQ-01-638 does not change in reach: today's sentence already ends
  "every equivalent unmanaged fallback". It loses the Go name
  `context.Background()`.
- REQ-03-286 narrows by one step. Inserting synthetic rows stays
  forbidden. The other three techniques are no longer forbidden by name;
  each breaks one of the three properties above wherever a user could
  tell. No acceptance criterion tests the techniques by name: AC-593
  tests the geometry at stated widths and row counts.

The alternative to M-4c, if Q-M5 is answered the other way, removes the
three list sentences and keeps only "Implementations MUST NOT insert
synthetic rows to satisfy this requirement."

Exit checks for M-4a to M-4c:

- Each "today" text of a drafted row is gone and each proposed text is
  present once.
- "goroutine" remains in Core 00 to Core 04 only in REQ-01-453,
  REQ-01-638 and AC-494; "reflection" only in REQ-01-620 and REQ-04-111.
- AC-494 is unchanged.

## M-5. Internal Go names

Q-M2 was answered on 2026-12-14: the Core names a port in words. This
unit is drafted on that answer, in four parts. M-5b, M-5c and M-5d were
adopted on 2026-12-14 and applied as drafted; see "Adoption record for
M-5b, M-5c and M-5d". M-5a waits on question Q-M7 and is not adopted.

### What was read

Core 00 to Core 05 hold 23 names in code spans that follow Go naming, in
35 mentions. Three are names of outside standards and are not ports:
`HttpOnly`, `RelayState` and `AbortController`. That leaves 20 names in
25 mentions. Two more Go names stand outside code spans:
"NoteAssociationProvider" in Core 04 AC-552 and "PreservedIdentifier" in
Core 02 REQ-02-265.

Of the 20 names, 19 are identifiers in the Go source. The Core already
names one port's operations in words: the table of Core 01 REQ-01-639
lists "Descriptor", "Export", "Prepare import", "Apply import transaction"
and "Validate import transaction". The drafts follow that form.

### Kept as they are

| Name | Where | Why it stays |
| --- | --- | --- |
| `RestoreProjectionRebuilder` | Core 00 REQ-00-062; Core 01 REQ-01-353, REQ-01-625, REQ-01-625A | It is the Core's own name for a contract: "The restore projection rebuild adapter contract is `RestoreProjectionRebuilder`." The Go source has no identifier of that name, so the Core does not lean on the code here. Appendix I uses the name once |
| `EvaluateIndicatorValue` | Core 02 REQ-02-074 | The Reference Pack NLSpec defines the operation under that name |
| `ProjectV2` | Core 04 AC-568 | The Graph Projection NLSpec defines the entry point under that name |

That is 6 of the 25 mentions. The alternative for the first row writes
"the restore projection rebuild adapter contract" in all four places and
in Appendix I.

### M-5a. The delete-restore source port

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-650 | "MUST own the consumer-facing `DeleteRestoreSource` port and" | "MUST own the consumer-facing delete-restore source port and" |
| Core 01 REQ-01-650, table | "\| `SnapshotTx` \|" | "\| Snapshot \|" |
| Core 01 REQ-01-650, table | "\| `UpdateSourceDeleteStateTx` \|" | "\| Update source delete state \|" |
| Core 01 REQ-01-650, table | "\| `ViewSchemaID` \|" | "\| View schema ID \|" |
| Core 01 REQ-01-650, table | "\| `PrepareStateTransitionTx` \|" | "\| Prepare state transition \|" |
| Core 01 REQ-01-650, table | "\| `ValidateStateTransitionTx` \|" | "\| Validate state transition \|" |
| Core 01 REQ-01-665 | "Revisions MUST call every source owner's `ValidateStateTransitionTx` before changing the envelope." | "Revisions MUST call every source owner's Validate state transition operation before changing the envelope." |
| Core 04 AC-514 | "Revisions owns the `DeleteRestoreSource` interface and complete" | "Revisions owns the delete-restore source port and complete" |

One sentence is added to REQ-01-650, directly after the table, at the
start of the paragraph that begins "The catalog MUST fail application
assembly":

> Snapshot, Update source delete state, Prepare state transition and
> Validate state transition take the supplied transaction; View schema ID
> takes none.

The sentence states what four of the five Go names say with their `Tx`
ending, and the fifth by its absence. Without it the rewording would lose
that fact.

M-5a waits on Q-M7, because the code no longer matches the table it
rewords. REQ-01-650 says "The initial port has exactly these
responsibilities" and lists five operations, one of them `ViewSchemaID`.
The interface in the Go source has six methods. It has no `ViewSchemaID`;
it has `ViewSchemaIDsTx`, which takes a transaction and a list of
records, and it has a second snapshot method, `SnapshotsTx`. Commit
`0f44dc697` of 2026-12-13 made that change. REQ-01-650 also says "Future
optional behavior MUST use a separate narrow capability interface rather
than widening this port".

### M-5b. The restored-job read

Core 01 §3.3.9.3 describes one internal read. Three sentences name Go
identifiers.

| Today | Proposed |
| --- | --- |
| "`ListRestoredNonterminalPageTx` is an internal Common Jobs capability, not a public job-list endpoint." | "The restored-job page read is an internal Common Jobs capability, not a public job-list endpoint." |
| "It accepts a required context and borrowed `pgx.Tx`, a scope containing exact `JobKind` and `ExtensionOwnerProfileID`, an optional exclusive `afterJobID`, and a required limit in `[1,256]`." | "It accepts a required context and borrowed transaction, a scope containing the exact job kind and extension owner profile ID, an optional exclusive job ID cursor, and a required limit in `[1,256]`." |
| "Missing context, transaction, scope, a supplied zero cursor, or an invalid limit returns the Jobs `ErrInvalidJobDefinition` family before IO." | "Missing context, transaction, scope, a supplied zero cursor, or an invalid limit returns the Jobs invalid-job-definition error before IO." |

The Go function validates exactly the inputs the first two sentences
name, so the words lose nothing. "Borrowed transaction" is the term Core
01 §2.1 uses.

### M-5c. Portability port operations

Core 01 REQ-01-641 names two operations of the port that REQ-01-639
defines in words.

| Today | Proposed |
| --- | --- |
| "invoke source-family and extension `PrepareImport` without visible mutation" | "invoke source-family and extension Prepare import without visible mutation" |
| "invoke every applied port's `ValidateImportTx`" | "invoke every applied port's Validate import transaction" |

### M-5d. Criteria of the architecture contracts, and one word

| Where | Today | Proposed |
| --- | --- | --- |
| Core 04 AC-558 | "Projections exposes `EntityMutationRows`, `EntityQueryReader`, and `EntityReportingReader` interface views over one private implementation" | "Projections exposes separate Entities mutation-row, query-read and Reporting-read interface views over one private implementation" |
| Core 04 AC-560 | "and a nil `DependencySet.Now`;" | "and a nil clock dependency;" |
| Core 04 AC-564 | "explicit source-semantic `RevisionConflictFact` values" | "explicit source-semantic Revisions conflict facts" |
| Core 04 AC-552 | "the application-composed NoteAssociationProvider List/Apply route capability" | "the application-composed note-association list and apply route capability" |
| Core 02 REQ-02-265 | "Alias and PreservedIdentifier inverse admission" | "Alias and preserved-identifier inverse admission" |

Notes:

- AC-558: Core 01 §2.1 says the same in words: "Separate mutation, query
  and Reporting ports expose Projections; no aggregate concrete runtime
  crosses the boundary."
- AC-560: the clause goes on "or uses wall-clock fallback", so the
  dependency is the clock.
- REQ-02-265: "preserved identifier" is the term `docs/domain.md` uses.

Effect on meaning of M-5a to M-5d: none on behavior. After them the Core
names 3 Go-style names in 6 mentions, each kept for the reason given
above. The Go identifiers stay in the source.

Exit checks:

- Each "today" text is gone and each proposed text is present once.
- The only Go-style names left in code spans in Core 00 to Core 05 are
  the three kept names and the three names of outside standards.
- `pgx` is named once in Core 00 to Core 04, in Core 04 REQ-04-153,
  which unit M-6 lists.
- No identifier, heading or trailer changes.

## M-6. Storage and library mechanics

This unit was adopted on 2026-12-14 and applied as drafted; see "Adoption
record for M-6". It has two parts and changes four sentences. It is
smaller than the inventory suggested: most of what was read either names
something an operator meets or already states the property it protects.

### What was read

Core 00 to Core 05 hold 72 sentences and table rows that name a tool, a
product or a database mechanism: 70 mentions of a tool or product and 14
of a database mechanism, in 45 requirements, criteria and sections.

| Group | Mentions | Outcome |
| --- | --- | --- |
| Deployment products, formats and build facts: SeaweedFS, MinIO, Docker, Podman, Kubernetes, systemd, Chromium, Playwright, seccomp, `GOFIPS140`, gzip | 42 | Kept. An operator, a client or a retained artifact meets each one (rule 2) |
| Frontend libraries: React, Vite, Handsontable | 7 | Kept. Six say what must not define identity or be needed at run time; one is a measurement note |
| Go libraries: Goose, SQLC, pgx and the Go migration registry | 21 | Two sentences reworded (M-6a); one gains its property (M-6b); the rest kept, see below |
| Database mechanisms: advisory lock, `SKIP LOCKED`, `FOR UPDATE`, `ON CONFLICT`, `LISTEN`, TOAST, transaction ID | 14 | One sentence gains its property (M-6b); the rest kept, see below |

### Kept as they are

| Where | Text | Why it stays |
| --- | --- | --- |
| Core 01 REQ-01-686 | "Their identities include the current full transaction ID, checked at write time, so concurrent operations do not share uniqueness keys." and "Deferred owner constraints prohibit committing any scratch rows." | Each sentence already states the property it protects. The same paragraph denies the `TEMPORARY` privilege, so database temporary tables are not an alternative. AC-654 tests the property, not the technique |
| Core 02 REQ-02-271 | "An absent tuple MUST be serialized with a transaction-scoped advisory lock, and database uniqueness remains the final integrity boundary." | The sentence states the property ("serialized", for the transaction) with its means. Operations of several owners must agree on one means to exclude one another |
| Core 02 REQ-02-025A | "Locks acquired for preparation MUST NOT be upgraded to envelope `FOR UPDATE` locks" and the `FOR NO KEY UPDATE` rules | The lock mode is a contract between Records and Timeline: it decides what a concurrent writer waits for |
| Core 04 REQ-04-145 | "which holds its `LISTEN` for the process lifetime" | It gives the reason the session is held. The same requirement already says "The storage mechanism is non-normative but must preserve session identity." |
| Core 01 REQ-01-639, Core 04 AC-501 | "Generic `ON CONFLICT DO NOTHING` import is forbidden." | One named technique beside its property: the table row above it "requires affected-row equality" |
| Core 04 REQ-04-153 | `lz4` TOAST compression support, three mentions | A server capability the operator provisions, with its own failure code |
| Core 01 §2.1A, REQ-01-657, REQ-01-661; Core 02 REQ-02-254; Core 04 REQ-04-153, AC-599 | Goose, 11 of 12 mentions | REQ-01-661 fixes the "Goose ledger `public.goose_db_version`" as part of the database contract. The other mentions name that ledger's history and residue, the directives of an authored migration file, a command grammar an operator would meet, or error text that must not reach output. Two are in the AC-599 list noted under "Found while reading for M-6" |
| Core 01 REQ-01-649, REQ-01-650, REQ-01-639, REQ-01-661, REQ-01-690; Core 04 AC-542 | SQLC, 7 mentions | REQ-01-690, an architecture contract, makes SQLC a structure rule. REQ-01-661 and AC-542 control its generated output. "fixed owner-controlled SQL or SQLC" names it as an admitted form of fixed SQL |

### M-6a. Two library names

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-657 | "reclassify on the exact Goose execution session after that session acquires the lock" | "reclassify on the exact session that executes the migrations after that session acquires the lock" |
| Core 04 REQ-04-153 | "One-time pool initialization is insufficient, and pgx pool and `database/sql` construction MUST share one identity-establishment implementation." | "One-time pool initialization is insufficient, and every path that constructs a database connection MUST share one identity-establishment implementation." |

Effect on meaning:

- REQ-01-657: none. The session identity, which is the load-bearing
  part, stays.
- REQ-04-153: wider by one case. Today the sentence names two paths. The
  Go source has three: the pool, the `database/sql` handle and a single
  connection used for dedicated sessions. All three use the one
  initializer today. The sentence before this one already binds "Every
  newly created or recycled physical connection", and REQ-04-145 requires
  dedicated sessions to be "admitted like pooled connections".

After M-6a the Core names `pgx` nowhere.

### M-6b. Two mechanisms gain the property they protect

The mechanism stays a MUST in both sentences (rule 3). Each gains a
closing clause in the form REQ-01-686 uses.

| Where | Today | Proposed |
| --- | --- | --- |
| Core 02 REQ-02-195 | "Each sweep MUST first fail expired pending slots and then claim no more than 100 eligible failed/unattached blobs using row locks with `SKIP LOCKED`." | "Each sweep MUST first fail expired pending slots and then claim no more than 100 eligible failed/unattached blobs using row locks with `SKIP LOCKED`, so that concurrent sweeps neither claim the same blob nor wait for one another." |
| Core 01 REQ-01-657 | "Migration execution MUST use one invocation-local provider with the global Go migration registry disabled and logging discarded." | "Migration execution MUST use one invocation-local provider with the global Go migration registry disabled and logging discarded, so that it runs only the migrations of the validated source and the migration library writes no output of its own." |

Notes:

- REQ-02-195: AC-155 tests "`SKIP LOCKED` multi-instance exclusion". The
  added clause says what that exclusion is.
- REQ-01-657: the Go source builds the provider from the validated
  catalog with the global registry disabled and a discarding logger, so
  the clause states what the code does. AC-599 already requires that no
  "Goose or upstream error text" reaches output.
- Both clauses add words the Core does not hold today. They add no
  obligation an implementation that uses the named mechanism can fail.

A form not drafted makes the property the rule and the mechanism its
named means, for example "Row locks with `SKIP LOCKED` satisfy this."
That releases a MUST. Storage design is in the Core's declared scope and
a schema change needs the owner's authorization, so the draft keeps the
mechanism.

Exit checks for M-6a and M-6b:

- Each "today" text is gone and each proposed text is present once.
- `pgx` and `database/sql` are named nowhere in Core 00 to Core 05.
- Goose is named 11 times, where it was 12, and SQLC 7 times, as before.
- No identifier, heading or trailer changes.

### Found while reading for M-6

- **AC-512 names a behavior its requirement does not state.** It tests
  "caller-owned `FOR UPDATE NOWAIT`" and that the lock "distinguishes
  missing from SQLSTATE `55P03` contention". Core 01 REQ-01-649 says only
  "deterministic locking". Failing at once on a contended record, in
  place of waiting, is something a caller observes.
- **AC-599 holds values that no requirement states.** It names advisory
  lock `4097083626`, "one-second cancellation-aware acquisition intervals
  with a five-minute ceiling" and "bounded detached unlock within 30
  seconds". REQ-01-657 names "the repository migration advisory lock" and
  none of the numbers. Cooperating processes and an operator meet these
  values.
- **AC-599 records a finished cleanup.** Its list ends "no compatibility
  alias, forwarding package, duplicate implementation, generic Goose
  command surface, … legacy source or status type, or migration log-file
  environment path remains". This is a leftover of the first finding.

## M-7. Structure rules outside the architecture contracts

Q-M1 was answered on 2026-12-14: the architecture contracts stay in the
Core. This unit is drafted on that answer. Part M-7a was adopted on
2026-12-14 and applied as drafted; see "Adoption record for M-7a".

### What was read

Two word lists were run over Core 00 to Core 05, outside the seven
contract statements of Core 00, REQ-01-690 and its seven criteria. Every
match was read as a whole sentence.

- The first list ("facade", "adapter", "application assembly", "MUST NOT
  import" and similar) matches 120 sentences and table rows, which hold
  135 mentions.
- The second list ("application composition", "construct", "allowlist"
  and similar) matches 117 more.

How the 120 sort:

| Class | Count | What happens |
| --- | ---: | --- |
| The word names a part of the system inside a rule on behavior, on who owns a meaning, or on a wire value | 69 | Nothing; these are not structure rules |
| A structure rule of an owner Core 00 names: the seven contract owners and the Projections import boundary of REQ-00-063 | 23 | Nothing |
| A structure rule of an owner Core 00 does not name | 23 | M-7a |
| A criterion that records a finished cleanup | 1 | Listed under "Found and not drafted" |
| The word list matched something else, such as "the same packaged integrity closure" | 4 | Nothing |

The second list adds 12 sentences of the third class and none of a new
class. Four more sentences of that class are in Core 04 REQ-04-111, read
for M-4.

Examples of the first class: "`parser_version` MUST identify the stable
behavior version of the import adapter profile." (Core 03 REQ-03-166) and
"A filesystem-backed blob adapter MAY be used for development or very
small laboratories." (Core 01 REQ-01-281).

### A correction to this plan

The first version of this section gave Core 01 REQ-01-626 and REQ-01-650
as rules of owners with no contract. That was wrong. REQ-01-626 is the
Projections import boundary, which Core 00 REQ-00-063 assigns to Core 01
§8. REQ-01-650 states catalog rules of Revisions, which REQ-00-071 names.

### The seven named owners keep detail outside §2.1

Core 01 §2.1 states each named owner's boundary in one table cell. The
detail is in the owner's own sections. Examples:

- Core 01 REQ-01-650: "Revisions MUST NOT construct a concrete Records
  store."
- Core 01 REQ-01-701: "The current-state reader is a Revisions-owned
  consumer port whose providers are constructed by authoritative source
  owners and whose complete immutable catalog is validated by application
  composition."
- Core 02 REQ-02-218: "Application composition MUST reject missing,
  duplicate or invalid projectors before serving History."
- Core 01 REQ-01-626: "Production code MUST NOT import projection-owned
  internal packages, table-specific implementation packages, provider
  internals, rebuild internals, or test fixtures."

So §2.1 is not the one place that holds structure rules, even for the
owners it names. This changes the recommendation given with Q-M1, which
was to move the other owners' rules into §2.1.

### Owners with structure rules and no Core 00 statement

| Owner | Requirements | Criteria | Example |
| --- | --- | --- | --- |
| Incident Bundles | Core 01 REQ-01-637, REQ-01-639, REQ-01-642, REQ-01-651 | AC-492 | "Claimed-profile composition MUST use one Incident Bundles module facade that validates every required dependency before exposing transaction capabilities, work, or routes." |
| Timeline | Core 01 REQ-01-662; Core 04 REQ-04-160 | AC-546, AC-548, AC-551 | "Timeline application assembly and Timeline projection-provider construction MUST each construct an independent reader value from their own authorized capabilities." |
| Links and Reporting | Core 01 REQ-01-664 | AC-553 | "Application composition MUST be the only production layer that imports both boundaries" |
| Imports | Core 01 REQ-01-618, REQ-01-619; Core 03 REQ-03-156 | AC-028, AC-463 | "Source owners construct their view-owner adapters; analytical owners construct their exact facade implementation; application composition validates and injects the complete binding set." |
| Deployment configuration | Core 01 REQ-01-455; Core 04 REQ-04-111 | None found | "Each source owner constructs its contribution or an application adapter that delegates to the owner; application composition supplies dependencies and performs the static join." |
| Jobs | Core 01 REQ-01-453 | None found | "Application composition MUST construct one immutable catalog of job kind, progress-unit identity, handler identity, and optional owner policy." |
| The Workbook grid in the browser | Core 03 REQ-03-318 | None found | "Grid adapters, owner commands, query/locator transport, shell presentation and ephemeral navigation MUST remain independently testable, using semantic identities rather than vendor coordinates." |

That is 28 sentences in 14 requirements and 11 clauses in 7 criteria.
Core 01 §2.1 itself holds one more such rule, for Tasks, Decisions and
Links ("Tasks/Decisions inverse providers MUST obtain current Link
relation facts through narrow Links-owned capabilities adapted by
application assembly."), and no Core 00 statement names those owners.

Each of the 28 is stated once, beside the behavior it serves. What they
lack is what Core 00 gives the seven contracts: a statement that the rule
is structure, that it changes no behavior, and that it yields to a
behavioral owner.

### M-7a. One statement for structure rules stated in an owner's section

Proposed: a new requirement in Core 00 §5.1, directly after REQ-00-081.

> **REQ-00-083**
> To the extent that a normative statement in Core 01 to Core 04, outside
> the contracts that REQ-00-070 to REQ-00-076 name, fixes which owner
> constructs a part, where parts are composed, or which package may
> import another, it is an implementation architecture rule for the owner
> it names. Such a rule binds the implementation as written. It MUST NOT
> be read to define or change behavior that a client, operator, stored or
> exported artifact, or other owner can observe, and REQ-00-081 governs a
> conflict between it and a behavioral owner.
> Profiles: base
> Verified by: profile gate

Notes:

- "To the extent that" is for sentences that also state behavior. In
  Core 01 REQ-01-637, "and only then publish the route contribution"
  orders something an operator can observe; that part stays a behavioral
  rule.
- The second sentence repeats nothing new: the 28 sentences already say
  MUST. It is there so the third sentence is not read as a release.
- REQ-00-081 says a contract "MUST be revised or withdrawn when it
  conflicts with a later adopted behavioral owner". Today that reaches
  only the seven named contracts.
- REQ-00-082, adopted earlier, already lets "a normative statement" bind
  a matter nobody can observe. The two requirements agree.
- No text moves, and no sentence of Core 01 to Core 04 changes.

Effect on meaning: on a conflict with a behavioral owner, the 28
sentences and any later one of their kind are revised or withdrawn, and
nothing downstream settles the conflict. The requirement count rises by
one. The lint adds a row to Appendix F and new ranges to the base profile
rows.

Exit checks:

- Core 00 equals its earlier text with the one block inserted after
  REQ-00-081.
- REQ-00-083 is the only identifier added.
- `make lint-markdown` passes with one more requirement.

### Forms considered and not drafted

- **Move the 28 sentences into Core 01 §2.1.** This was the
  recommendation before the sentences were read. It takes text out of 14
  requirements in three Core files, splits sentences that also state
  behavior, and leaves 7 criteria testing a rule their requirement no
  longer holds. The seven named owners do not follow that layout either.
- **One Core 00 statement for each of the seven owners in the table.**
  It matches REQ-00-070 to REQ-00-076 and adds seven identifiers. A new
  owner with one structure sentence would need another.
- **A list in Core 01 §2.1 of the requirements that hold structure
  rules.** It names the class by membership, and it goes stale when a
  sentence is added elsewhere.
- **No change.** The rules are normative and stated once. What stays
  unsaid is their rank against a behavioral owner.

## M-8. How silence is read

Adopted 2026-12-14 and applied as drafted, with the third sentence. The
text below is the draft as approved.

Core 00 §3 defines MUST, SHOULD and MAY. Nothing in Core 00 to Core 05
says what the absence of a rule means, so a reader cannot tell a freedom
from a gap. The standard's remedy is to mark freedoms one by one. With 24
marked today, a general rule is the economical first step; marking single
freedoms can follow where a reader has in fact been misled.

Proposed, as a new requirement at the end of Core 00 §3:

> **REQ-00-082**
> A matter that no client, operator, stored or exported artifact, or other owner can observe is the implementation's choice, unless a normative statement or an implementation architecture contract named in REQ-00-070 to REQ-00-076 binds it. Internal data structures, helper functions, concurrency primitives, library choice and source layout are such matters. Where no normative statement settles a matter that one of those parties can observe, the silence is a defect of the specification: the implementation MUST NOT settle it by its own choice, and the owner named in §5.1 decides.
> Profiles: base
> Verified by: profile gate

The first two sentences state what the document set already practises.
The third is a new rule on what an implementer does at a gap. It follows
the posture of REQ-00-081, which forbids an implementation to settle a
conflict, and extends it from conflicts to gaps.

Effect on meaning: the requirement count rises by one. No product
behavior changes.

Not checked in the draft: whether a subsystem NLSpec states a different
reading of silence. Checked before the unit was applied; the adoption
record below gives the result.

## Questions for the owner

- **Q-M1. Do the implementation architecture contracts stay in the Core
  as they are?** Answered on 2026-12-14: yes. Unit M-7 gives the form
  that follows, which is not the move into §2.1 named below. Recommended: yes. Core 00 adopted the class
  deliberately, seven criteria verify it, and the standard accepts
  over-specification that is stated once. The work that follows is M-7,
  which gathers structure rules into the one place that owns them. The
  alternative moves the contracts to a companion document that Core 00
  names; it touches Core 00 REQ-00-070 to REQ-00-076, Core 01 §2.1 and
  seven criteria.
- **Q-M6. What is the layer that joins owners called?** The Core writes
  "application assembly" 16 times and "application composition" 19
  times, and "composition root" twice. Core 04 AC-560 uses two of them in
  consecutive sentences. The subsystem NLSpecs use the first two as well,
  seven times in all. No recommendation; a rename would touch adopted
  contracts and NLSpecs.
- **Q-M7. Is the delete-restore source port table of Core 01 REQ-01-650
  current?** It lists "exactly" five operations, one named
  `ViewSchemaID`. The Go interface has six methods since commit
  `0f44dc697` of 2026-12-13: it has `ViewSchemaIDsTx` and `SnapshotsTx`
  and no `ViewSchemaID`. Either the implementation departs from the Core
  or the table is behind. No recommendation: which one is right is the
  owner's call, and unit M-5a waits on it.
- **Q-M2. How does the Core name a port between owners?** Answered on
  2026-12-14: in words. Unit M-5 is drafted on that answer. Recommended:
  keep the port and its obligations, and name it in words, with the Go
  identifier left to the machine policy. The alternative keeps the Go
  names as the Core's vocabulary and adds a sentence in Core 01 §2.1
  saying so.
- **Q-M3. What does the Core call the migration command?** It writes
  `` `cmd/migrate` `` four times and `` `migrate up` `` once. Answered on
  2026-12-14 by the adoption of M-3b: `migrate`. Recommended:
  `migrate`, as the Core writes `operator` for the command built from
  `cmd/operator`. Unit M-3b is drafted on that answer. The alternative is
  the installed name, `cartulary-migrate`; the Core would then name one
  command by its installed name and the other by its short name.
- **Q-M4. Does REQ-00-082 keep its third sentence?** Answered on
  2026-12-14: yes; M-8 is adopted as drafted.
- **Q-M5. Do the technique lists stay as examples?** In REQ-04-111,
  REQ-01-638 and REQ-03-286 the property is already stated and the list
  names known ways to break it. Recommended: keep each list as examples,
  so it informs without being the rule. Unit M-4c is drafted on that
  answer. The alternative removes the lists. Answered on 2026-12-14 by
  the adoption of M-4c: the lists stay as examples.

## Found and not drafted

These belong to the first two findings and were met while reading.

- Core 04 AC-539: "across the package migration" and "after migration".
- Core 04 AC-552: "The former Store mutation facade, concrete provider
  constructors, redundant owner aliases, stale boundary sentinel,
  compatibility paths, and orphaned tests are absent".
- Core 01 REQ-01-624: "The initial implementation MAY delegate to the
  existing projection rebuild function to preserve behavior."
- Core 01 REQ-01-023 and Core 04 REQ-04-002 each state that the
  implementation MAY accept a bearer token.
- Core 01 REQ-01-455 and Core 04 REQ-04-111 each forbid the same
  discovery techniques.

## Found while reading for M-7

- **Three more technique rules.** Unit M-4 did not list them:
  - Core 01 REQ-01-656: "The Operator facade MUST NOT inspect, tokenize,
    lowercase, pattern-match, or perform substring matching on error
    message text to select a reason code." The property is stated beside
    it, and AC-536 tests it as "contains no error-string classifier".
  - Core 01 REQ-01-637: "Required dependencies MUST NOT be represented as
    optional functional options, and a second constructor, forwarding
    wrapper, or mutable replacement path is forbidden." AC-492 tests it.
  - Core 01 REQ-01-642: "Source-family failures MUST be constructed
    through a closed typed constructor that binds the declaring family to
    one of its descriptor invariant IDs."
- **Criteria that record a finished cleanup.** AC-516 ("Every helper
  formerly under Records test support"), AC-551 ("Timeline cleanup
  evidence proves that empty scaffolding and every superseded
  compatibility, adapter, formatter, and helper artifact is absent") and
  the last item of Core 04 REQ-04-160 ("complete removal and verification
  accounting for superseded artifacts"). They belong with the first
  finding's one-time-change criteria.
- **Who constructs an adapter is said two ways.** Core 01 §2.1 says
  "Application assembly constructs concrete cross-owner adapters".
  REQ-01-650 says "Each record-type source owner MUST construct its
  concrete adapter, and application assembly MUST be the join point." The
  two may mean different kinds of adapter; the text does not say.
- **"Adapter" names several different things:** a file source reader for
  CSV and XLSX, the browser's Grid Adapter, the Object Store and
  PostgreSQL adapters, an owner's implementation of another owner's port,
  and the import adapter profile that `parser_version` identifies.
- **Core 01 REQ-01-664 repeats part of §2.1.** Its adapter "MUST NOT …
  begin, commit, roll back, replace, or detach the transaction"; §2.1
  says "Borrowed transactions MUST NOT be begun, committed, rolled back,
  nested or detached by participants."

- **Core 01 §3.3.9.3 has no requirement identifier.** Its three
  paragraphs state rules of the restored-job read, and Appendix F traces
  none of them.

## What was not done

- The 153 structure mentions and the 443 uses of "MAY" were counted, not
  read, apart from the passages this file quotes.
- Core 05 and the subsystem NLSpecs were measured for pointers only.
  Core 05 names Playwright and a pinned version; that is its subject,
  reproducible benchmarks, and I did not review it further.
- No typed contract, test or machine policy was opened to check that it
  holds what a unit would stop saying in the Core, except the
  threat-model contract for M-1.

## Adoption record for M-1 and M-2

Adopted on 2026-12-14 at the maintainer's "Adopt M-1 and M-2" and applied
the same day to the working tree; the change is not committed.

Applied as drafted. Core 04 changed on eleven lines: the paragraph before
the telemetry table, the table's heading row, its six rows, and one line
each of AC-463, AC-539 and AC-552.

Recorded in Appendix J: an "Adopt M-1 and M-2" paragraph in §J.1, followed
by the replaced paragraph, the six replaced cells and the three replaced
clauses, and the row "Core 04 pointers at source files" in §J.2. No
earlier ledger row names the changed text, so no "Later records" cell
changed.

Exit checks, all met:

- Core 04 equals its earlier text with the eleven approved replacements,
  rebuilt from a snapshot by a second route and compared whole.
- Core 04 §4.4 names no path under `contracts/` or `internal/` and no
  Make target. No line of Core 04 names a path under `internal/`, and no
  Core file cites a `_test.go` file.
- Each of the 21 criterion identifiers in the table exists in
  `docs/opentelemetry-instrumentation-nlspec.md`.
- AC-048, every identifier, heading, trailer and Claim line of Core 04,
  and Appendix F are unchanged.
- `make lint-markdown` passes on 142 files with unchanged counts:
  requirements 1633, criteria 681, pairs 11649, findings 0.

Still open from M-1: four control clauses of the table have no criterion
that I found, and the threat-model contract was not checked for an entry
for each of the six surfaces.

## Adoption record for M-8

Adopted on 2026-12-14 at the maintainer's "Adopt M-8" and applied the
same day to the working tree; the change is not committed.

Applied as drafted: Core 00 §3 holds REQ-00-082 after REQ-00-002, with
the trailers `Profiles: base` and `Verified by: profile gate`.

The check the draft left open was made before the unit was applied. No
subsystem NLSpec reads silence differently. Two state a reading for their
own text:

- Extension NLSpec EXT-REQ-014: "Silence at any such boundary MUST NOT be
  interpreted as implementation freedom", where the boundaries are
  observable results. It also says freedom "is intentional only when a
  requirement states that the mechanism is not prescribed". REQ-00-082 is
  such a statement for matters no party can observe.
- Testing Harness NLSpec: "`MAY` means true implementation freedom whose
  divergent realizations remain interchangeable to callers".

The two documents now describe what can be observed in different words:
EXT-REQ-014 lists results, such as bytes, ordering and errors, and
REQ-00-082 lists who observes. Neither NLSpec is changed.

Recorded in Appendix J: an "Adopt M-8" paragraph in §J.1 and the row
"Reading of silence" in §J.2.

Exit checks, all met:

- Core 00 equals its earlier text with the one block inserted before
  section 4. REQ-00-082 is the only identifier added; no heading changed.
- Appendix F, rewritten by the lint: one new row for REQ-00-082 and new
  ranges in the row of the base profile gate AC-231 and the seven rows of
  the profile table. Nothing before §F.4 changed.
- `make lint-markdown` passes on 142 files: requirements 1634, one more
  than before; criteria 681; findings 0.

## Adoption record for M-3 and M-4

Adopted on 2026-12-14 at the maintainer's "Adopt both", given to the
question whether to adopt M-3 and M-4 as drafted, and applied the same
day to the working tree; the change is not committed.

Applied as drafted, sixteen sentences or clauses in fourteen requirements
and sections:

- M-3a: Core 00 §5.1 (Collaboration requeue row) and REQ-00-065; Core 01
  REQ-01-647, REQ-01-670 and two sentences of §2.1A.
- M-3b: Core 01 REQ-01-661; Core 04 REQ-04-153, REQ-04-167 and
  REQ-04-176.
- M-4a: Core 01 REQ-01-455.
- M-4b: Core 01 REQ-01-657; Core 04 REQ-04-166.
- M-4c: Core 01 REQ-01-638; Core 03 REQ-03-286; Core 04 REQ-04-111.

One difference from the draft, of one letter: in REQ-04-153 the words
follow a semicolon, so the sentence reads "the `migrate` command and
Recovery commands MUST retain", where the draft's table began it with a
capital.

Where the changed sentence stood in a wrapped paragraph, the paragraph
was rewrapped from that sentence to its end at the paragraph's own width.
The words of those lines are the same.

Recorded in Appendix J: an "Adopt both" paragraph dated 2026-12-14 in
§J.1, with the sixteen removed or replaced texts quoted after it, and the
row "Core pointers at repository files and technique rules" in §J.2.
Three earlier rows name the new row in their "later records" cell:
"Generic reference packs and independence", "Residual gap contracts" and
"Object-store initialization failure line".

Exit checks, all met:

- Each of Core 00, Core 01, Core 03 and Core 04 equals its earlier text
  with the approved changes, compared word for word after rebuilding the
  expected text from a snapshot by a second route. Changed places: 2, 8,
  1 and 6.
- Every heading, requirement and criterion declaration, `Profiles`,
  `Verified by` and `Claim` line is unchanged in the four files.
- Core 00 to Core 05 name no path under `contracts/` and no `cmd/`
  folder. The one path under `tools/` is the documentation checker.
- "goroutine" remains in REQ-01-453, REQ-01-638 and AC-494; "reflection"
  in REQ-01-620 and REQ-04-111. Neither `context.Background()` nor "MUST
  NOT panic" remains.
- AC-494 and Appendix F are unchanged.
- No maintained document outside Appendix J and the handoff files holds a
  replaced sentence.
- `make lint-markdown` passes on 142 files: requirements 1634, criteria
  681, findings 0, as before the units.

Open after these units:

- The sentence added to REQ-01-657 ("A catalog that fails validation MUST
  be reported as a typed safe failure of this contract and MUST NOT end
  the process abnormally.") has no acceptance criterion that names it.
  AC-599 tests that source construction rejects an empty or malformed
  catalog and that failures use the closed safe reason set; it does not
  name the embedded catalog's case.
- AC-599 still holds wording the first finding's units did not reach:
  "The evidence version 2 cutover preserves the logical Operator command,
  authorization boundary, …". REQ-01-657 no longer states an
  authorization boundary. AC-599 also names `errors.Is` and Goose, which
  units M-5 and M-6 list.
- REQ-04-111 now forbids every route other than the static assembly. No
  check was made that a criterion tests a route outside the five named.
- REQ-04-153 still says "retain their existing"; the first finding's
  plan lists that wording.

## Adoption record for M-7a

Adopted on 2026-12-14 at the maintainer's "Adopt M-7a" and applied the
same day to the working tree; the change is not committed. Earlier the
same day the maintainer answered Q-M1 with "Yes, keep them".

Applied as drafted: Core 00 §5.1 holds REQ-00-083 directly after
REQ-00-081 and before REQ-00-070, with the trailers `Profiles: base` and
`Verified by: profile gate`. The words are the draft's; the lines are
wrapped at the width of REQ-00-081.

Recorded in Appendix J: an "Adopt M-7a" paragraph in §J.1 and the row
"Structure rules stated in an owner's section" in §J.2. The row
"Define-once units E-5, E-6a, E-6b and E-7", which added REQ-00-081,
names the new row in its "later records" cell.

Exit checks, all met:

- Core 00 equals its earlier text with the one block inserted. REQ-00-083
  is the only identifier added; no heading changed.
- Appendix F, rewritten by the lint: one new row for REQ-00-083 and new
  ranges in the row of the base profile gate AC-231 and the seven rows of
  the profile table. Nothing before §F.4 changed.
- `make lint-markdown` passes on 142 files: requirements 1635, one more
  than before; criteria 681; findings 0.

Not done: no sentence of Core 01 to Core 04 was marked or changed, so a
reader finds the 28 sentences by the test REQ-00-083 states, not by a
label. The subsystem NLSpecs are outside the requirement's reach.

## Adoption record for M-5b, M-5c and M-5d

Adopted on 2026-12-14 at the maintainer's "Adopt the three", given to the
question whether to adopt M-5b, M-5c and M-5d as drafted, and applied the
same day to the working tree; the change is not committed. Earlier the
same day the maintainer answered Q-M2 with "Yes, in words".

Applied as drafted, ten sentences or clauses:

- M-5b: three sentences of Core 01 §3.3.9.3.
- M-5c: two list items of Core 01 REQ-01-641.
- M-5d: Core 04 AC-552, AC-558, AC-560 and AC-564, one clause each, and
  one word of Core 02 REQ-02-265.

M-5a is not applied. Core 01 REQ-01-650, REQ-01-665 and Core 04 AC-514
still name the delete-restore source port and its operations by their Go
identifiers.

A defect in the first run of the apply script was caught and repaired
before this record was written. The script rewrapped Core 04 AC-558 and
AC-560 to the end of each criterion, and in AC-558 it repeated part of a
code span that was split across two lines. The comparison with the
snapshot showed the extra words; the lint did not. Core 04 was restored
from the snapshot and the four clauses were applied again, rewrapping
only the lines that hold each clause.

Recorded in Appendix J: an "Adopt the three" paragraph in §J.1, with the
ten replaced texts quoted after it, and the row "Ports named in words" in
§J.2. The row "Core 04 pointers at source files" names the new row in its
"later records" cell, because both change AC-552.

Exit checks, all met:

- Each of Core 01, Core 02 and Core 04 equals its earlier text with the
  approved changes, compared word for word against a snapshot. Changed
  lines: 7 in Core 01, 1 in Core 02 and 6 in Core 04.
- Every heading, requirement and criterion declaration, `Profiles`,
  `Verified by` and `Claim` line is unchanged in the three files.
- Go-style names left in code spans in Core 00 to Core 05: the six of
  part M-5a, the three kept names, and the three names of outside
  standards.
- `pgx` is named once, in Core 04 REQ-04-153.
- Appendix F is unchanged.
- No maintained document outside Appendix J and the handoff files holds a
  replaced name.
- `make lint-markdown` passes on 142 files: requirements 1635, criteria
  681, findings 0, as before the parts.

## Adoption record for M-6

Adopted on 2026-12-14 at the maintainer's "Adopt both", given to the
question whether to adopt M-6a and M-6b as drafted, and applied the same
day to the working tree; the change is not committed.

Applied as drafted, four sentences:

- M-6a: one sentence of Core 01 REQ-01-657 and one of Core 04 REQ-04-153.
- M-6b: one sentence of Core 02 REQ-02-195 and one of Core 01 REQ-01-657.

Layout: only the lines that hold each sentence were rewrapped. Two short
lines remain in Core 01 REQ-01-657 where a sentence grew; the words are
as approved.

Recorded in Appendix J: a 2026-12-14 "Adopt both" paragraph in §J.1 that
names M-6a and M-6b, with the four replaced texts quoted after it, and
the row "Storage and library mechanics" in §J.2. The row "Core pointers
at repository files and technique rules" names the new row in its "later
records" cell, and its pointer to its own record now says "that names M-3
and M-4", because §J.1 holds two "Adopt both" paragraphs of that date.

Exit checks, all met:

- Each of Core 01, Core 02 and Core 04 equals its earlier text with the
  approved changes, compared word for word against a snapshot. Changed
  places: 2 in Core 01, 1 in Core 02 and 1 in Core 04.
- Every heading, requirement and criterion declaration, `Profiles`,
  `Verified by` and `Claim` line is unchanged in the three files.
- `pgx` and `database/sql` are named nowhere in Core 00 to Core 05. Goose
  is named 11 times, where it was 12, and SQLC 7 times, as before.
- Appendix F is unchanged.
- No maintained document outside Appendix J and the handoff files holds a
  replaced wording.
- `make lint-markdown` passes on 142 files: requirements 1635, criteria
  681, findings 0, as before the unit.
