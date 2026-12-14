# Core define-once economy: plan and drafts

Status: units E-1 to E-5, E-6a, E-6b and E-7 are adopted and applied, E-2
in form A. E-10a to E-10f are adopted and applied, which closes the E-10
sweep. E-9 is adopted and applied in all five parts. E-8 is adopted and
applied in all six parts, E-8a to E-8f. E-6c awaits an owner decision,
and E-11 is a decision.

Date: 2026-12-13.

## Source

The second finding of the 2026-12-13 review of Core 00 to Core 05 against
`docs/research/nlspec-spec.md`, section "Spec Economy": define each fact
once and refer to it; repeated statements must be kept in step and drift
when they are not.

The first finding, present-tense and freestanding text, is closed in
`docs/handoffs/core-present-tense-freestanding-tracker.md`. Two points of
the second finding were settled there: Core 01 no longer has two sections
numbered 21, and the Reference Pack paragraph repeated in three files is
removed.

## What was measured

Measured on Core 00 to Core 04 as they stood on 2026-12-13, by script:

- 10,375 sentences of twelve words or more. 170 of them, in 70 groups,
  occur word for word more than once. That is 1.6 per cent.
- 53 of the 70 groups lie inside Core 01. 4 groups span two or more Core
  files; units E-3 and E-6 cover them.
- 23 groups, 61 sentences, name an HTTP status or an error code. They are
  rules stated once for each route. Unit E-10 covers them.
- The script compares whole sentences. It does not find a rule restated in
  other words, so these figures are a floor.

Verbatim repetition is small. The larger departures are structural: one
fact with more than one owner, lists that overlap, and sections placed far
from what they change.

## Rules every unit applies

1. One statement owns each fact. The owner is the section Core 00 §5.1
   names, or where it names none, the requirement a reader meets first.
2. A copy is removed only after the unit quotes the owner statement and
   shows it carries everything the copy says. A copy that says more than
   its owner is not a copy: the extra moves to the owner first.
3. A non-owner keeps a reference only when it needs the fact to state its
   own rule, and the reference names the owner requirement.
4. Core 04 acceptance criteria may repeat owner text to verify it, as
   REQ-00-005 allows. No unit removes criterion text for repetition alone.
5. A requirement identifier is removed only when the unit says so and no
   document cites it.
6. A section number that other documents cite is changed only by a unit
   that lists every citation.
7. Removed text that recorded an adoption is quoted in Appendix J.

## Units

| Unit | What it does | Size | State |
| --- | --- | --- | --- |
| E-1 | Gives the second Core 01 section numbered 2.1 the number 2.2 | 1 heading; 4 citations in 2 non-normative documents | Adopted 2026-12-13 |
| E-2 | Removes the open record-type list beside the closed registry | 1 requirement of Core 02 | Adopted 2026-12-13 in form A |
| E-3 | Removes the companion paragraph held in four Core files | 4 paragraphs, 2 section openings | Adopted 2026-12-13 |
| E-4 | Makes Core 00 §6 the one list of what is out of scope | 3 items added to Core 00; Core 04 §10 reduced to a reference | Adopted 2026-12-13 |
| E-5 | States once the rule held in seven Core 00 requirements | 1 requirement added; 7 sentences removed | Adopted 2026-12-13 |
| E-6 | Settles facts stated in two or three Core files | E-6a: 2 sites; E-6b: 1 site; E-6c: not drafted | E-6a and E-6b adopted 2026-12-13; E-6c open |
| E-7 | States the current bundle version once | 2 sentences removed; 1 reworded | Adopted 2026-12-13 |
| E-8 | Places late sections with what they change | E-8a: 4 requirements moved. E-8b: 2 criteria moved. E-8c: 392 lines moved, 8 headings, 18 citations. E-8d: 6 citations. E-8e: 18 heading levels, 1 line break. E-8f: 7 citations in Appendix F §F.2 | Adopted 2026-12-14 |
| E-9 | Numbers unnumbered headings and orders two sections | E-9a: 9 headings, 2 citations. E-9b: 2 captions. E-9c: 5 sections numbered and moved. E-9d: 4 headings, 4 requirements moved. E-9e: 1 section renumbered | Adopted 2026-12-14 |
| E-10 | Sweep: rules repeated for each route | E-10a: 1 requirement added, 19 sentences removed. E-10b: 1 requirement added, 8 sentences removed. E-10c: 1 sentence added, 14 removed, 3 reworded. E-10d: 1 sentence reworded, 11 removed, and REQ-01-180 removed whole. E-10e: 6 sentences become 3. E-10f: 1 sentence added, 4 removed | E-10a adopted 2026-12-13; E-10b to E-10f adopted 2026-12-14 |
| E-11 | Decides whether REQ-00-005 keeps permitting restatement | 1 requirement | Decision |

## E-1. Core 01 has two sections numbered 2.1

Adopted 2026-12-13 and applied as drafted. The text below is the
draft as approved; "current" means before the unit.

Core 01 §2 holds `### 2.1 Internal capability ownership`, then `### 2.1A
Schema ownership and migration history policy`, then `### 2.1 Phase 2
Workbook Import Assistant`. The citation "Core 01 §2.1" is therefore
ambiguous. It is used 18 times outside Core 01, and the reader must tell
from the context which section is meant:

- 14 uses mean Internal capability ownership: once in each of Core 00
  REQ-00-070 to REQ-00-075, seven times in rows of the Core 00 §5.1 table,
  and once in `docs/domain.md` (the row "Collaboration capability versus
  bounded context").
- 4 uses mean the Import Assistant: three rows of `docs/domain.md` and the
  row `DQ-002` of Appendix E.

Core 01 has no §2.2. The unit renumbers the second section and changes the
four citations that mean it. Neither `docs/domain.md` nor Appendix E is
normative.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 01 §2 | "### 2.1 Phase 2 Workbook Import Assistant" | "### 2.2 Phase 2 Workbook Import Assistant" |
| `docs/domain.md`, row "Import unit versus worksheet/table" | "Core 01 §2.1; development guide §11" | "Core 01 §2.2; development guide §11" |
| `docs/domain.md`, row "worksheet" | "Core 01 §2.1" | "Core 01 §2.2" |
| `docs/domain.md`, row "Excel table" | "Core 01 §2.1" | "Core 01 §2.2" |
| Appendix E, row `DQ-002` | "Core 01 §2.1 and §17.2" | "Core 01 §2.2 and §17.2" |

Effect on Appendix F: `make lint-markdown` rewrites the owner cell of the
requirements declared under that heading, REQ-01-010 to REQ-01-014.

The first draft of this unit said no document cited the Import Assistant
section by number. Reading the 18 uses showed four that do.

## E-2. An open list beside the closed registry

Adopted 2026-12-13 in form A and applied as drafted. The text below is the
draft as approved; "current" means before the unit.

Core 02 states the first-class record types twice, in consecutive
requirements, and the two statements disagree on whether the set is open:

- REQ-02-006: "The base record types MUST include, at minimum:" followed
  by ten types.
- REQ-02-262: "The current-profile first-class record-type registry is
  closed to exactly" the same ten types, and it states how a type is
  added.

REQ-02-262 is the owner: it carries the membership, the closure and the
rule for adding a member. REQ-02-006 adds nothing to it. The phrase "base
record types" occurs nowhere else under `docs/`.

No document other than Core 02 and Appendix F names REQ-02-006, and no
file outside `docs/` names it. AC-277, its only criterion, is listed by
17 other requirements.

Form A, recommended: remove REQ-02-006.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 02 §3, REQ-02-006 | The declaration, the sentence "The base record types MUST include, at minimum:", its ten list items and its two trailer lines | Removed |

Effect: the requirement count falls by one, and Appendix F loses the row
of REQ-02-006 and its entry in the AC-277 row.

Form B: keep the identifier as a reference.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 02 §3, REQ-02-006 | "The base record types MUST include, at minimum:" and its ten list items | "The base record types are the members of the first-class record-type registry that REQ-02-262 closes." |

Form B changes no count. It leaves a requirement whose whole content is a
reference.

Not in this unit: REQ-02-003 lists 23 "core objects", ten of which are the
record types. It describes each object in a phrase and is not a second
registry.

## E-3. The companion paragraph in four Core files

Adopted 2026-12-13 and applied as drafted. The text below is the
draft as approved; "current" means before the unit.

The same two-sentence paragraph opens four sections:

- Core 01 §21 "Coordinated Extensions Subsystem companion contracts".
- Core 02 §20 "Coordinated extension-state ownership boundary".
- Core 03 §21 "Coordinated extension-availability lifecycle".
- Core 04 §13 "Coordinated Extensions Subsystem process contracts".

The paragraph reads: "Companion adoption is recorded by human owner
review. Executable Extensions inputs contain only typed operational facts
and dependencies under Extensions §1.1, without an owner-document
manifest."

Owner statements:

- The second sentence is carried by Core 00 REQ-00-065: "Executable
  dependency declarations MUST identify only imported typed schemas,
  algorithms, and artifacts with real executable resolvers, as required by
  Extensions §1.1. They MUST NOT bind document versions, document digests,
  owner-document manifests, or requirement-accounting metadata." The
  Extensions NLSpec §1.1 states the same for owner fragments.
- The first sentence has no owner statement in Core 00 to Core 04. It
  states how an adoption is recorded and binds no behavior. See Q-E2.

Two of the four sections also open with a sentence about their adoption.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 01 §21 | "This section is active through the same atomic adoption as `docs/extension-subsystem-nlspec.md`. It supersedes the narrower prior rule; no compatibility producer or partial contract remains current." | Removed |
| Core 01 §21 | "Companion adoption is recorded by human owner review. Executable Extensions inputs contain only typed operational facts and dependencies under Extensions §1.1, without an owner-document manifest." | Removed |
| Core 02 §20 | The same paragraph | Removed |
| Core 03 §21 | The same paragraph | Removed |
| Core 04 §13 | The same paragraph | Removed |
| Core 04 §13 | "This section is active through the atomic adoption of the Extensions NLSpec and all companion owners. Core 04 remains the sole configuration-container, authorization, application-process lifecycle, readiness, and exit-code owner." | "Core 04 is the sole configuration-container, authorization, application-process lifecycle, readiness, and exit-code owner." |

The removed paragraph and the two adoption sentences are quoted in the
unit's Appendix J record.

Not in this unit, found beside it: REQ-02-261 begins "When the Extensions
Subsystem is atomically adopted", and REQ-00-065 ends "This requirement is
current through the atomic Extensions companion adoption; no pre-adoption
recognition or capability contract remains current." Both are history
wording of the kind the first finding covers; Core 00 was not swept for it.

## E-4. Lists of what is out of scope

Adopted 2026-12-13 and applied as drafted. The text below is the
draft as approved; "current" means before the unit.

Two lists state what is out of scope for current conformance, with
different members:

- Core 00 §6 "System boundary": eight items.
- Core 04 §10 "Non-goals preserved from the source artifact": eight items.

Five Core 04 items are covered by four Core 00 items. Three are in Core 04
only: generalized field-level ACLs, generalized approval workflows, and
character-by-character cell CRDT behavior. Four are in Core 00 only. A
reader of either list alone gets an incomplete answer.

Core 00 §6 is the owner: it states the system boundary. No document cites
Core 04 §10 by number or by name, and the section declares no requirement.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 00 §6, last item of the out-of-scope list | "- arbitrary field-picker rollback from historical snapshots." | "- arbitrary field-picker rollback from historical snapshots," followed by three items: "- generalized field-level ACLs,", "- generalized approval workflows outside the bounded artifact-release gate in the Snapshot and Reporting Extension Profile,", "- character-by-character Google-Sheets-style cell CRDT behavior." |
| Core 04 §10, heading | "## 10. Non-goals preserved from the source artifact" | "## 10. Non-goals" |
| Core 04 §10, body | "The following remain explicit non-goals for current conformance:" and its eight list items | "Core 00 §6 lists what is out of scope for current conformance." |

Where each Core 04 item is after the change:

| Core 04 item | In Core 00 §6 as |
| --- | --- |
| generalized field-level ACLs | Added |
| generalized approval workflows outside the bounded artifact-release gate | Added |
| character-by-character Google-Sheets-style cell CRDT behavior | Added |
| full spreadsheet formula engines; merged cells | "formulas, macros, merged cells, and spreadsheet computation engines" |
| manual row-range grouping | "manual row-range grouping" |
| arbitrary field-picker rollback | "arbitrary field-picker rollback from historical snapshots" |
| automatic entity merge based on fuzzy similarity alone | The same words |

Statements that stay, because each is a rule of its owner with a criterion
of its own: Core 04 REQ-04-026 ("Field-level ACLs, generalized approval
workflows, and generalized record-level ACL systems are out of scope for
the base profile."), Core 03 REQ-03-264 ("formulas, macros, and merged
cells are not part of the model"), and Core 03 §14.8 "Grouping non-goals".

## E-5. One rule in seven Core 00 requirements

Adopted 2026-12-13 and applied as drafted. The text below is the draft as
approved; "current" means before the unit.

REQ-00-070 to REQ-00-076 each name one implementation architecture
contract, and each ends with the rule for a conflict between that contract
and a behavioral owner. The inventory counted five; reading all seven
showed the rule in each, in three wordings.

| Requirement | Its sentence |
| --- | --- |
| REQ-00-072 to REQ-00-076 | "The architecture contract MUST be revised or withdrawn when it conflicts with a later adopted behavioral owner; an implementation, tracker, test, contract projection, or generated artifact MUST NOT settle such a conflict." |
| REQ-00-071 | "The architecture contract MUST be revised or withdrawn when it conflicts with a later adopted behavioral owner; an implementation, contract projection, test, tracker, or generated artifact MUST NOT settle such a conflict." |
| REQ-00-070 | "The architecture contract MUST be revised or withdrawn when it conflicts with a later adopted behavioral owner; implementation or tracker text MUST NOT be used to settle such a conflict." |

No other Core 00 requirement states the rule; a search for "settle" found
these seven only.

The unit states the rule once, in a new requirement placed directly before
REQ-00-070. REQ-00-081 is the next free identifier: REQ-00-080 is the
highest named anywhere under `docs/`.

Proposed new text:

```text
**REQ-00-081**
Each implementation architecture contract that REQ-00-070 to REQ-00-076
name MUST be revised or withdrawn when it conflicts with a later adopted
behavioral owner. An implementation, tracker, test, contract projection, or
generated artifact MUST NOT settle such a conflict.
Profiles: base
Verified by: profile gate
```

| Site | Current | Proposed |
| --- | --- | --- |
| Core 00 §5.1, before REQ-00-070 | Nothing | REQ-00-081 as above |
| Core 00 REQ-00-070 | Its sentence in the table above | Removed |
| Core 00 REQ-00-071 | Its sentence in the table above | Removed |
| Core 00 REQ-00-072 to REQ-00-076 | The shared sentence, five times | Removed |

Effects:

- The requirement count rises by one, and Appendix F gains the row of
  REQ-00-081.
- The rule widens for one contract. REQ-00-070 names "implementation or
  tracker text" only. Under REQ-00-081 a test, a contract projection or a
  generated artifact cannot settle a conflict over the Projections
  contract either. See Q-E7.

Not in this unit: "Core 04 remains authoritative for security and
conformance." is in five of the seven requirements, beside other "remains
authoritative" sentences that differ from one contract to the next. Each
list is the boundary of its own contract and stays.

## E-6. Facts stated in two or three Core files

E-6a and E-6b were adopted on 2026-12-13 and applied as drafted; E-6c is
not drafted. The inventory listed three pairs. Reading them showed one of them is in three files, and one
has drifted and cannot be drafted until its owner is named.

### E-6a. The identity of an import unit

Three requirements state the semantic identity of an `import_unit` as the
tuple `source_content_sha256 + canonical_locator + parser_version`:

- Core 01 REQ-01-014, in its first sentence. The rest of the requirement
  is about what modules outside `imports` may consume.
- Core 02 REQ-02-051, in §7.2.1 "Import-session, unit, and mapping
  identity", with the rule for a derived key.
- Core 03 REQ-03-173, in §11.2.3, with the same derived-key rule in the
  same words.

No document cites REQ-02-051 or REQ-03-173.

The Core 00 §5.1 matrix does not settle the owner. Its row "Import
orchestration, target registry, analytical binding shape, and exact
analytical target payload ownership" names Core 01 §17.2 for
"upload/session/unit/mapping/source integrity" and Core 03 §11.2 for
workflow consequences. Core 01 §17.2 does not state the identity, and the
row names no Core 02 section. See Q-E8.

Drafted with Core 02 REQ-02-051 as the owner: its section is named for
this fact, and it holds the full statement with the widest criteria.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-014, first sentence | "The semantic identity of an `import_unit` MUST be the tuple `source_content_sha256 + canonical_locator + parser_version`." | Removed |
| Core 03 REQ-03-173 | "The semantic identity of an `import_unit` MUST be the tuple `source_content_sha256 + canonical_locator + parser_version`. If the implementation stores one derived key for that identity, it MUST compute that key as the SHA-256 of the canonical JSON serialization of `{source_content_sha256, locator, parser_version}`." | "An `import_unit` has the semantic identity and the derived key that Core 02 REQ-02-051 defines." |

REQ-03-173 keeps its identifier and trailers. It stays as a reference
because its owner is in another document; E-2 removed a requirement whose
owner was the next requirement of the same section.

### E-6b. Upload hints are advisory

Core 01 REQ-01-244 and Core 02 REQ-02-187 both state that `filename_hint`
and `content_type_hint` are advisory and "MUST NOT determine storage keys,
authorization, portability layout, preview allowlisting, or release
posture."

Core 02 REQ-02-187 is the owner: it sits in §13 "Evidence and object
metadata" and states which metadata is authoritative. REQ-01-244 lists how
the blob-create contract is normalized for idempotency comparison, and its
first list item is not a normalization rule.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-244, first list item | "- `filename_hint` and `content_type_hint` are advisory metadata only. They MUST NOT determine storage keys, authorization, portability layout, preview allowlisting, or release posture." | "- `filename_hint` and `content_type_hint` are advisory metadata only, as Core 02 REQ-02-187 states," |

### E-6c. The rendered-output lifecycle

Not drafted. The shared sentence was the visible part of a larger
duplicate. Core 01 §10.2.1 "Rendered artifact lifecycle" and Core 02 §10.5
"Snapshot and reporting extension objects" each state the whole lifecycle
of `release_state`: what is persisted, the logical output slot, and when a
rendered output enters each of five states.

The two statements have drifted. Each says something the other does not:

| Point | Core 01 §10.2.1 | Core 02 §10.5 |
| --- | --- | --- |
| The five states | Listed in the section | Referred to the §18 registry |
| Entering `approved` | Approval requirements of Core 04 §2.1 met "for that exact release record, logical output slot, and `output_sha256`" | Required approvals met "for that exact release record" |
| Entering `invalidated` | Only "after approval or publication"; three causes, one of them an explicit mark by the implementation | No such limit; three causes, one of them "when `output_sha256` changes for that slot" |
| Entering `render_failed` | A failed-closed candidate "that did not produce publishable output bytes" | "an admitted durable render candidate that fails closed before output bytes exist" |
| In `render_failed` | "MUST NOT transition to `approved` or `published`" | "output and manifest fields are nullable and `render_failed_reason_code` is required" |

The Core 00 §5.1 matrix has no row for this lifecycle. Rule 2 forbids
removing either statement until the differences are settled, and settling
them is the maintainer's decision. See Q-E9.

## E-7. The current bundle version

Adopted 2026-12-13 and applied as drafted. The text below is the draft as
approved; "current" means before the unit.

Core 01 REQ-01-635 is the owner. It states:

- "Every newly generated Incident Bundle MUST use
  `bundle_format='cartulary.incident_bundle'` and numeric
  `bundle_version=8`. Only version `8` is admitted for import and export."
- "Every integer other than `8`, including retired numeric versions `1`
  through `7`, MUST fail at the same boundary with
  `reason_code='unsupported_bundle_version'`." The boundary is "before
  source preparation".
- "No fallback version exists." and "No Job codec for another version,
  automatic job rewrite, or compatibility bundle reader is admitted."

Two other places define the current version again.

| Site | Current | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-685 | "Bundle version 8 is current; versions 1 through 7 are rejected before source preparation. There is no historical bundle reader or conversion." | Removed |
| Core 04 "Complete incident transfer security" | "Current complete-incident transfer requires bundle version 8 and compatible, enabled Network Flow major 11/state 7 whenever that state is present." | "Complete-incident transfer requires the bundle version that Core 01 REQ-01-635 admits and compatible, enabled Network Flow major 11/state 7 whenever that state is present." |

Where the removed REQ-01-685 words are carried: the version and the
rejection of versions 1 to 7 by the REQ-01-635 sentences above; "no
historical bundle reader" by its "compatibility bundle reader" sentence;
and "no conversion" by Core 04 "Complete incident transfer security": "No
automatic reset, conversion, backfill, reader for another format or
in-place downgrade is supplied."

Statements that stay:

- The fourteen scope prefixes such as "For Incident Bundle version `8`,".
  Each scopes a row shape to one version. See Q-E3.
- Core 04 AC-506, "Incident Bundle version 8 is the sole admitted
  import/export format.", under rule 4.
- Core 01 REQ-01-021, which refers to "REQ-01-635's bundle version 8".

Other version constants are stated once or twice each and are left alone:
Network Flow contract major 11 and state 7, and the migration lineage
`cartulary.prod_ddl_rebaseline.v5`.

## E-8. Sections placed far from what they change

Parts E-8a to E-8e were adopted on 2026-12-14 and applied as drafted. The
text below is the draft as approved; "today" means before the unit. Part
E-8f was drafted at adoption and adopted the same day.

The inventory of 2026-12-13 listed twelve sections that end their file
and said each adds to a contract stated earlier in that file. Reading
them shows that this is true of some only. The table gives each section,
with Core 04 §13, as it stands after unit E-9.

| File | Section | What it is | Drafted |
| --- | --- | --- | --- |
| Core 01 | §19 Parties system-view addendum | Eight of the view registries that §7.4 owns | E-8c |
| Core 01 | §20 Enterprise Authentication Extension Profile public contract | A route family, of the kind §17 holds | Left |
| Core 01 | §21 Coordinated Extensions Subsystem companion contracts | What the platform provides to the Extensions Subsystem | Left |
| Core 01 | §22 Committed sources and complete incident portability | Additions to §17.2 and §12.3 | Left |
| Core 02 | §19 Incident-scoped party model | A topic of its own | E-8a |
| Core 02 | §20 Coordinated extension-state ownership boundary | A topic of its own | E-8a |
| Core 03 | §20, §21 and §22 | Three topics of their own | Left |
| Core 04 | §13 Coordinated Extensions Subsystem process contracts | A topic of its own, apart from §13.2 | E-8b |
| Core 04 | §14, §15 and §16 | Additions to contracts that other sections own | Left |

Reading also found three things outside the inventory, drafted as E-8d
and E-8e:

- Unit E-9d gave three sections of Core 01 §7.4 their own numbers. Six
  hand-written lines still name §7.4.1A for what those sections hold.
  E-9d should have listed them.
- Eighteen numbered headings stand at a level that does not match their
  number. `### 12.2.1.1 Portable recovery sets`, for example, is set at
  the level of §12.2.
- One requirement declaration, REQ-01-686, has its text on the same
  line.

### E-8a. Core 02: four Party requirements under the wrong heading

The heading of §20 and its one requirement, REQ-02-261, stand in the
middle of the Party requirements. REQ-02-229 to REQ-02-232, on Party
creation, references and merging, follow REQ-02-261, so they belong to
§20 "Coordinated extension-state ownership boundary" in the outline, and
Appendix F lists them there.

Proposed: REQ-02-229, REQ-02-230, REQ-02-231 and REQ-02-232 move, word
for word and with their trailers, to follow REQ-02-228 and stand before
the heading of §20. §19 then holds the nine Party requirements, and §20
holds REQ-02-261 and ends the file.

No heading, number or citation changes. Appendix F will name §19 for the
four requirements.

### E-8b. Core 04: two acceptance criteria outside §9

AC-570 and AC-571 are the only acceptance criteria of Core 04 that stand
outside §9 "Conformance criteria". They are in §13.2, under the heading of
the Extensions Subsystem process contracts, and they test entity
discovery and the inspector.

| Heading today | Proposed |
| --- | --- |
| `### 13.2 Entity discovery and inspector acceptance` | `### 9.18 Entity discovery and inspector acceptance` |

The section moves, word for word, to the end of §9: after AC-648 and
before `## 10. Non-goals`. Nothing cites §13.2. §13 then ends with §13.1.

### E-8c. Core 01: §19 becomes §7.4.10 to §7.4.17

REQ-01-307 lists fourteen view schemas as "the authoritative base-profile
registry". §7.4.1 to §7.4.9 hold the registries of nine. The registries
of the other five, and of three optional surfaces, are in §19, 6,400
lines later, and seven of the eight have no heading of their own.
Fourteen hand-written citations name the two sections as a pair, in the
form "Core 01 §7.4 and §19".

Proposed: the text of §19, 392 lines, moves word for word to the end of
§7.4, after §7.4.9 and before `## 8. Projection model`. Each view takes a
heading in the form of §7.4.1 to §7.4.9:

| Heading | Stands before | Today |
| --- | --- | --- |
| ``#### 7.4.10 `cartulary.view.parties.v1` `` | REQ-01-499 | `## 19. Parties system-view addendum` |
| ``#### 7.4.11 `cartulary.view.comm_log.v1` `` | REQ-01-503 | `### 19.1 Additional coordination and optional artifact-backed surface addenda` |
| ``#### 7.4.12 `cartulary.view.handoff.v1` `` | REQ-01-504 | New |
| ``#### 7.4.13 `cartulary.view.status_review.v1` `` | REQ-01-505 | New |
| ``#### 7.4.14 `cartulary.view.lesson.v1` `` | REQ-01-506 | New |
| ``#### 7.4.15 `cartulary.view.findings.v1` `` | REQ-01-507 | New |
| ``#### 7.4.16 `cartulary.view.investigative_queries.v1` `` | REQ-01-508 | New |
| ``#### 7.4.17 `cartulary.view.forensic_keywords.v1` `` | REQ-01-509 | New |

§7.4.10 holds REQ-01-499, REQ-01-500, REQ-01-501, REQ-01-668, REQ-01-669
and REQ-01-502, as §19 does today.

The number 19 is then not in use in Core 01. §20, §21 and §22 keep their
numbers, as the identifiers after a removed requirement keep theirs. See
Q-E20.

Eighteen hand-written citations change:

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 §3.3.5, text before its first requirement | "the relevant field registries in §7.4 and §19 and are" | "the relevant field registries in §7.4 and are" |
| Core 01 Table 3.3.5-B, one cell | "the bound field contract in §7.4 or §19" | "the bound field contract in §7.4" |
| Core 01 REQ-01-309 | "Each schema subsection below, together with the addenda in §19, is" | "Each schema subsection below is" |
| Core 01 REQ-01-309 | "and §19 closes the Parties, coordination-artifact," | "and §7.4.10 through §7.4.17 close the Parties, coordination-artifact," |
| Core 00 §5.1, five places in three rows | "Core 01 §7.4 and §19" | "Core 01 §7.4" |
| Core 02 REQ-02-251 | "Core 01 §7.4 and §19." | "Core 01 §7.4." |
| Appendix D §3c | "Core 01 §18B, Core 01 §19, and" | "Core 01 §18B, Core 01 §7.4.10, and" |
| Appendix D §3f | "remains Core 01 §19 plus" | "remains Core 01 §7.4.11 to §7.4.14 plus" |
| Appendix E rows `DQ-016` and `DQ-030`, and two paragraphs | "Core 01 §7.4 and §19" | "Core 01 §7.4" |
| Appendix E row `DQ-024` | "Core 01 §7.3-§7.4 and §19" | "Core 01 §7.3-§7.4" |
| Appendix E §E.1.3, one list item | "Core 01 §7.4 or §19" | "Core 01 §7.4" |

Appendix J and the handoff files keep "§19" where they record what was
adopted. No source file or typed contract cites Core 01 §19.

Checked: the only words in §19 that depend on position are "defined
below", twelve times, each inside the requirement whose later lines give
the collection-review wire contract it means. Appendix F will name the eight new sections
for the thirteen requirements.

### E-8d. Six citations that name §7.4.1A for what now has its own number

| Where | Today | Proposed |
| --- | --- | --- |
| Core 00 §5.1, row "Record-context entry" | "Core 01 §7.4.1A for the `record_context_entry_v2` shape" | "Core 01 §7.4.1B for the `record_context_entry_v2` shape" |
| Core 01 REQ-01-503, REQ-01-504, REQ-01-505, REQ-01-506 | "coordination source-context contract in §7.4.1A" | "coordination source-context contract in §7.4.1C" |
| Core 03 REQ-03-258 | "The 15 contextual coordination actions in Core 01 §7.4.1A" | "The 15 contextual coordination actions in Core 01 §7.4.1C" |

The record-context entry registry is §7.4.1B. The coordination
source-context contract is REQ-01-674, in §7.4.1C; its table gives the
fifteen source and target pairs, and it says "Each of these 15 inspector
features".

Read and left, because each means the key, variant, membership, seed or
pivot tables that §7.4.1A still holds: the other fifteen hand-written
lines that name §7.4.1A, in Core 00, Core 01, Core 03, Core 04,
`docs/design.md`, `docs/domain.md`, Appendix D and Appendix E.

### E-8e. Eighteen headings set to the level of their number

Core 00 to Core 04 set a heading one level deeper for each part of its
number: `## 3.`, `### 3.3`, `#### 3.3.4`, `##### 3.3.4.3`. Eighteen
headings do not, so each stands in the outline beside its parent or
beside its grandparent.

| File | Headings | Level today | Proposed |
| --- | --- | --- | --- |
| Core 01 | §3.3.5.0, §3.3.5.1, §3.3.5.1A, §3.3.5.2, §3.3.5.3, §3.3.5.4, §3.3.5.4A, §3.3.5.5 | 4 | 5 |
| Core 01 | §3.3.5.3.1, §3.3.5.3.2 | 5 | 6 |
| Core 01 | §10.2.1, §11.4.1, §12.2.1, §12.2.2 | 3 | 4 |
| Core 01 | §12.2.1.1 | 3 | 5 |
| Core 02 | §7.2.1, §15.3.1 | 3 | 4 |
| Core 03 | §3.3.3.1 | 4 | 5 |

Only the number of `#` characters changes. No number, heading name,
citation or Appendix F cell changes.

With it, one layout change: in Core 01 the line
`**REQ-01-686** Bundle version 8 exports ZIP and accepts ZIP, TAR and TAR.GZ with the`
is broken after the declaration, as every other requirement has it. It
is the only declaration in Core 00 to Core 04 with text on its line.

### E-8f. Seven citations of Core 01 §19 in Appendix F §F.2

Adopted 2026-12-14 and applied as drafted. Drafted the same day, when
E-8c was applied.

The E-8c draft said eighteen hand-written citations of Core 01 §19
change. That count was wrong. It left out Appendix F, whose §F.1 to §F.3
are written by hand; only §F.4 to §F.6 are generated. Seven rows of §F.2
cite Core 01 §19 in a list, and since E-8c was applied they name a
section that Core 01 does not have.

| Row of §F.2 | Today | Proposed |
| --- | --- | --- |
| `9. How denormalized entity/evidence views are composed` | "Core 01 §7.4, §18, and §19, Core 02" | "Core 01 §7.4 and §18, Core 02" |
| Artifact-backed note/coordination/finding tagged-variant registry | "Core 01 §7.4 and §19; Core 03" | "Core 01 §7.4; Core 03" |
| `16. Open question on incident-scoped party identity, dedupe, and coordination references` | "Core 01 §7.2, §7.4, §18, and §19, Core 02" | "Core 01 §7.2, §7.4, and §18, Core 02" |
| `16. Open question on incident-specific custom metadata promotion` | "Core 01 §7.2, §8.5, and §19, Core 02" | "Core 01 §7.2, §7.4.10 to §7.4.17, and §8.5, Core 02" |
| `16. Open question on direct-scalar timestamp boundary completeness` | "Core 01 §3.3.5, §7.4, §18A, and §19, Core 03" | "Core 01 §3.3.5, §7.4, and §18A, Core 03" |
| `16. Open question on nullable direct-reference scalar boundary completeness` | "Core 01 §3.3.5, §7.4, §18B, and §19, Core 02" | "Core 01 §3.3.5, §7.4, and §18B, Core 02" |
| Define-once create-time defaults and initial-value ownership | "Core 01 §7.4 and §19, Core 02" | "Core 01 §7.4, Core 02" |

Six rows already name §7.4 and lose "§19". The fourth names no §7.4, so
it takes the eight new sections. The "§19" that follows "Core 02" in
four of the rows is Core 02's own section and stays.

Checked after E-8c was applied: no other maintained document outside
Appendix J and the handoff files cites Core 01 §19, in a pair or in a
list.

### Sections left where they are

- **Core 01 §20.** It would sit with the route families of §17. Sixteen
  hand-written lines in six documents cite it by number, another
  session's handoff file cites it eight times, and seven table names
  carry "20". Core 01 already points to it from §3 three times. Left.
- **Core 01 §21.** Six requirements on what the platform provides to the
  Extensions Subsystem. No hand-written line cites it by number. Left as
  a topic of its own.
- **Core 01 §22.** REQ-01-685 adds to the Imports contract of §17.2, and
  REQ-01-686 to REQ-01-688 add to the bundle contract of §12.3;
  REQ-01-689 names the Recovery generation. §7, §12 and §17 already cite
  REQ-01-685 and REQ-01-686 by identifier eight times. No
  hand-written line cites §22 by number, so a move would cost no
  citation. Not drafted; see Q-E21.
- **Core 02 §19 and §20; Core 03 §20, §21 and §22; Core 04 §13.** Each
  states a topic that no earlier section owns.
- **Core 04 §14, §15 and §16.** Thirty-three lines of text that add to the
  deployment configuration contract of §12, to portability and to
  Recovery. They hold four MUST statements and no requirement
  identifier, so Appendix F traces none of their rules. A move would not
  mend that. Not drafted; see Q-E22.

Found and not drafted:

- Four headings carry "Coordinated" or "companion", words for how the
  sections were adopted: Core 01 §21, Core 02 §20, Core 03 §21 and
  Core 04 §13.
- Core 04 §14 states the configuration keys
  `reference_packs.clock_trusted` and
  `reference_packs.trust_bootstrap_path`. §12 states only the three
  `limits.reference_packs.*` keys.

## E-9. Unnumbered headings and two sections out of order

Adopted 2026-12-14 in all five parts, E-9a to E-9e, and applied as
drafted. The text below is the draft as approved; "today" means before
the unit.

What exists today:

- Nineteen headings below the document title have no number: 4 in
  Core 01, 3 in Core 03 and 12 in Core 04.
- The trace tool that writes Appendix F reads a requirement's owner
  section from the last numbered heading above it and passes over a
  heading without a number. Thirty-one requirements stand directly under
  an unnumbered heading, so Appendix F names the enclosing section for
  them, or the section before. REQ-01-674, on the coordination source
  context, is listed under "Core 01 §7.4.1A Inspector feature-group
  registry".
- In Core 01 §7.4 the levels are wrong as well. §7.4.1A and the two
  unnumbered headings after it are set one level above §7.4.1 to §7.4.9,
  so in the outline the nine view-schema sections belong to "Evidence
  anchor for contextual creation" and not to §7.4.
- Four requirements that bind every view schema, REQ-01-309, REQ-01-310,
  REQ-01-311 and REQ-01-569, stand at the end of "Evidence anchor for
  contextual creation". REQ-01-309 begins "Each schema subsection
  below".
- Two sections carry a number that does not match their place: §3.3.5.0A
  stands before §3.3.5, and §7.4.1A before §7.4.1.

No heading that changes is the target of a link fragment in any
maintained document.

### E-9a. Nine headings numbered where they stand

Each takes the next free number under its parent. No text moves.

| File | Heading today | Proposed |
| --- | --- | --- |
| Core 01 | `### Additional coordination and optional artifact-backed surface addenda` | `### 19.1 Additional coordination and optional artifact-backed surface addenda` |
| Core 03 | `#### Explicit Timeline batch review` | `#### 10.2.1 Explicit Timeline batch review` |
| Core 03 | `#### Selected Timeline cell clearing` | `#### 13.3.1 Selected Timeline cell clearing` |
| Core 03 | `#### Retained range keyboard entry` | `#### 13.4.1 Retained range keyboard entry` |
| Core 04 | `### Extension profile configuration file references` | `### 13.1 Extension profile configuration file references` |
| Core 04 | `### Entity discovery and inspector acceptance` | `### 13.2 Entity discovery and inspector acceptance` |
| Core 04 | `## Reference Pack configuration revision 2` | `## 14. Reference Pack configuration revision 2` |
| Core 04 | `## Complete incident transfer security` | `## 15. Complete incident transfer security` |
| Core 04 | `## Current Recovery generation` | `## 16. Current Recovery generation` |

Two adopted lines cite the last heading by name. Each takes the number:

| Where | Today | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-689 | "the one named in Core 04 "Current Recovery generation"." | "the one named in Core 04 §16." |
| Core 04 AC-657 | "named in Core 04 "Current Recovery generation", which" | "named in Core 04 §16, which" |

No number proposed here is in use as a heading of its file, and no
maintained document cites one of them for that file. Appendix F will name
the new sections for the nine requirements that stand under them:
REQ-01-503 and the six after it, REQ-03-139 and REQ-03-140.

### E-9b. Two table captions set as headings

Core 04 §9.9.0 sets two captions as level-5 headings. Core 04 captions
three other tables, and Core 01 sixty-nine, as a bold line.

| Today | Proposed |
| --- | --- |
| `##### Table 9.9-A. Failure and blocked-follow-on fixtures` | `**Table 9.9-A. Failure and blocked-follow-on fixtures**` |
| `##### Table 9.9-B. Replay and duplicate-delivery fixtures` | `**Table 9.9-B. Replay and duplicate-delivery fixtures**` |

The 24 acceptance criteria that follow Table 9.9-B then stand under
§9.9.0 and no longer under a caption.

### E-9c. Five sections of Core 04 §12.3 numbered and placed

Five level-4 sections stand between the heading of §12.3 and §12.3.1.
The numbers 12.3.1 to 12.3.4 are taken and cited. The five take the next
free numbers and move, unchanged, to follow §12.3.4:

| Heading today | Proposed |
| --- | --- |
| `#### Application public origin` | `#### 12.3.5 Application public origin` |
| `#### Revisions conflict-token key ring` | `#### 12.3.6 Revisions conflict-token key ring` |
| `#### Network Flow cursor key ring` | `#### 12.3.7 Network Flow cursor key ring` |
| `#### Network Flow safe-digest key ring` | `#### 12.3.8 Network Flow safe-digest key ring` |
| `#### Network Flow retention and import-source hooks` | `#### 12.3.9 Network Flow retention and import-source hooks` |

The text that moves runs from `#### Application public origin` to the
line before `#### 12.3.1 Resource-limit registry`, 179 lines, and is
placed before `### 12.4 Filesystem-root path contract`. No word of it
changes. §12.3 has no text of its own, so its heading is then followed
by §12.3.1.

Fifteen requirements stand in the five sections: REQ-04-110, REQ-04-128
to REQ-04-134, REQ-04-139 to REQ-04-142 and REQ-04-147 to REQ-04-149.
Appendix F lists them today under "Core 04 §12.3 Key registry and
binding model" and will name the new sections.

The alternative keeps the five where they stand and numbers them
12.3.0A to 12.3.0E. Nothing moves, and the numbers are harder to cite.

Checked: the one positional word in the five sections, "above" in
REQ-04-110, refers to text of the same requirement. Not checked beyond
the matched phrases: that "above" and "below" in §12.3.1 to §12.3.4 never
mean one of the five sections; the five matches read as numeric bounds
or as keys of their own section.

### E-9d. Core 01 §7.4: levels, three numbers, four requirements

§7.4.1A keeps its number and its place. Five table names, comments in
five source files and the released 2.0.0 change set carry "7.4.1A".

| Heading today | Proposed |
| --- | --- |
| `### 7.4.1A Inspector feature-group registry` | `#### 7.4.1A Inspector feature-group registry` |
| `#### Record-context entry registry` | `#### 7.4.1B Record-context entry registry` |
| `### Coordination source context for contextual creation` | `#### 7.4.1C Coordination source context for contextual creation` |
| `### Evidence anchor for contextual creation` | `#### 7.4.1D Evidence anchor for contextual creation` |

REQ-01-309, REQ-01-310, REQ-01-311 and REQ-01-569 move, unchanged and
with their trailers, from the end of "Evidence anchor for contextual
creation" to the end of the text of §7.4 itself: after REQ-01-710 and
before the heading of §7.4.1A. "Each schema subsection below" stays
true there.

What this gives:

- §7.4.1 to §7.4.9 are sections of §7.4 again.
- "Record-context entry registry" stands beside §7.4.1A, no longer one
  level below it. REQ-01-711 says an entry "is not a feature group, not a
  member of `inspector_config_v1`".
- Appendix F lists all seven requirements today under "Core 01 §7.4.1A
  Inspector feature-group registry". It will name §7.4.1B for
  REQ-01-711, §7.4.1C for REQ-01-674, §7.4.1D for REQ-01-713 and §7.4
  for the four that move.

What stays out of order: §7.4.1A to §7.4.1D stand before §7.4.1. The
letters B to D follow the number that cannot change.

The alternative for "Record-context entry registry" is level 5 with the
number 7.4.1A.1. The trace tool does not read a number with a letter
before its last part, so Appendix F would keep naming §7.4.1A for
REQ-01-711.

### E-9e. §3.3.5.0A takes the number 3.3.4A

| Heading today | Proposed |
| --- | --- |
| `#### 3.3.5.0A Timeline time-conversion profile` | `#### 3.3.4A Timeline time-conversion profile` |

The section stands after §3.3.4 and its subsections and before §3.3.5,
at the level of both. Core 01 numbers a section added after another with
a letter: §3.3.5.1A, §3.3.5.4A, §7.4.5A. No hand-written line cites
§3.3.5.0A; three generated owner cells of Appendix F do, for REQ-01-611
to REQ-01-613. No source file cites it, and no table is named after it.

### What the five parts leave

- Every heading of Core 00 to Core 04 below the title has a number, apart
  from the two captions, which are no longer headings.
- §7.4.1A to §7.4.1D stand before §7.4.1.
- Core 01 §3.3.5 keeps its subsections §3.3.5.0 to §3.3.5.5 at its own
  heading level. That is unit E-8's kind of question and is not drafted.

## E-10. Sweep: rules repeated for each route

Started on 2026-12-13. The first family, E-10a, is adopted and applied.
The second, E-10b, and the third, E-10c, are adopted and applied. The
last three, E-10d, E-10e and E-10f, are adopted and applied.

### Families

| Family | What repeats | Size in Core 01 | General statement today |
| --- | --- | --- | --- |
| Idempotency conflict (E-10a) | A reused key with a different normalized request fails | 39 sentences in 33 requirements and one list item | The registry row of REQ-01-234; REQ-01-470 for the routes of §17 only |
| Exact replay (E-10b) | A replay returns the original committed result and repeats no effect | 150 sentences use replay wording; at least 82 mean an idempotency replay | None in Core 00 to 04 |
| Pagination failures (E-10c) | `invalid_pagination_request` on a list route; a singleton route rejects pagination members | 70 lines name the code: 42 table rows and 28 others | REQ-01-242 for routes that are not pageable; none for pageable routes |
| Visibility and role failures (E-10d) | "lacks visibility" gives `404`; "lacks sufficient role" gives `403` | 18 sentences in 11 requirements; 14 give a status and no code | REQ-01-704 for visibility; none names the default authorization failure |
| Malformed bodies (E-10e) | A body that is not one JSON object fails with the route's malformed-body code | 3 requirements state the whole rule; 13 sentences name it in a list | REQ-01-715 |
| No effect on rejection (E-10f) | "Every rejected case" creates no mutation, history, projection, idempotency record or event | 4 requirements in 2 wordings; 7 narrower sentences | REQ-01-704, REQ-01-715 and REQ-01-716, each for one kind of rejection |

All six families have been read route by route.

### E-10a. The idempotency conflict

Adopted 2026-12-13 and applied as drafted. The text below is the draft as
approved; "today" and "current" mean before the unit.

What exists today:

- The error registry of REQ-01-234 has the row `client_txn_conflict`, `409`,
  "The caller reused a `client_txn_id` within the same route-defined
  idempotency scope for a different normalized request." REQ-01-234
  requires the API to "use the following stable `error.code` tokens for
  the listed conditions".
- REQ-01-470 requires every mutating route of §17 to "apply route-scoped
  idempotency keyed by the authenticated actor, the addressed family
  resource identity or incident scope, and the normalized request contract
  for that route". It does not state what a changed request receives.
- No requirement says, for every route that takes `client_txn_id`, that a
  changed request under a used key fails. Each route says so itself.

What the routes say:

- 36 sentences name `client_txn_conflict`, in 24 wordings.
- 3 more state the same rule with the status alone and no error code:
  REQ-01-072 (delete and restore), REQ-01-102 (rollback) and REQ-01-187
  (merge) each end "the server MUST fail with `409`."
- The cancel rule is held twice within forty lines: in REQ-01-249 and in a
  list item of §3.3.9.1.
- 58 rows of route-index tables name `client_txn_id`; 38 of them name the
  code. Index rows are summaries and are not in this unit.

The unit states the rule once and removes the sentences that add nothing
to it. REQ-01-717 is the next free identifier: REQ-01-716 is the highest
named anywhere under `docs/`. It goes at the end of §3.3.6.1.

Proposed new text:

```text
**REQ-01-717**
A route that accepts `client_txn_id` as an idempotency key defines its
idempotency scope and the normalized request it compares. A request that
reuses a `client_txn_id` within that scope with a different normalized
request MUST fail with `client_txn_conflict`. The route's requirement
states where this check falls among the route's other checks.
Profiles: base
Verified by: AC-125, AC-128, AC-173, AC-176, AC-225, AC-260, AC-299, AC-305, AC-308, AC-330, AC-336, AC-349, AC-421, AC-430..AC-431, AC-483, AC-486
```

The trailer lists the seventeen Core 04 criteria that name
`client_txn_conflict`. The draft had not tested whether the trace checker
accepts that trailer; at adoption the lint accepted it with no finding.

Sentences removed: nineteen, of which eighteen are in eighteen
requirements and one is in a list item. Each is a whole sentence, and none says more than REQ-01-717 and the
registry row:

| Sentence | Removed from |
| --- | --- |
| "Reuse of the same route-scoped key with a different normalized request MUST fail with `409` and `error.code = client_txn_conflict`." | REQ-01-524, REQ-01-527, REQ-01-528, REQ-01-529, REQ-01-478 |
| "Reuse of the same key with a different normalized request MUST fail with `409` and `error.code = client_txn_conflict`." | REQ-01-538, REQ-01-539, REQ-01-540 |
| "If the same actor reuses that key with a different normalized request, the server MUST fail with `409` and `error.code = client_txn_conflict`." | REQ-01-209 |
| "If the same actor reuses that key with a different normalized attach request, the server MUST fail with `409` and `error.code = client_txn_conflict`." | REQ-01-245 |
| "If the same actor reuses that key with a different normalized cancel request, the server MUST fail with `409` and `error.code = client_txn_conflict`." | REQ-01-249; the list item of §3.3.9.1 that begins "Cancel idempotency is keyed by" |
| "If the same actor reuses that key with a different normalized request, the server MUST fail with `409`." | REQ-01-072, REQ-01-102, REQ-01-187 |
| "Reusing the same route key with a different normalized request fails with `client_txn_conflict`." | REQ-01-652 |
| "Changed requests with the same key fail with `client_txn_conflict`." | REQ-01-481 |
| "A changed request MUST fail with `409` and `client_txn_conflict`." | REQ-01-132a |
| "Changed input under the same identity MUST fail with `client_txn_conflict`." | REQ-01-674 |

Effect on meaning: for delete, restore, rollback and merge the error code
is now required by a requirement, where the route sentence gave the
status alone. For every other route the outcome is the same.

Sentences that stay, because each says more than the rule:

| Requirement | What it adds |
| --- | --- |
| REQ-01-599, REQ-01-601 | The conflict is step 4 of an ordered procedure, and it holds "even when" the base version is stale |
| REQ-01-070 (three sentences) | `error.details` "MUST include at least `client_txn_id`"; the conflict holds "even when the supplied `base_row_version` is stale" |
| REQ-01-087 | The conflict is decided "before stale `base_row_version` evaluation" |
| REQ-01-122, REQ-01-166, REQ-01-245 (blob create) | `error.details` "MUST include at least `client_txn_id`"; REQ-01-122 names `initial_password` as compared |
| REQ-01-587 | What the normalized request consists of |
| REQ-01-525 | Another condition with the same code: a different key or auth scope while an enrollment is pending |
| REQ-01-452a | The condition cannot arise: "the route never returns `client_txn_conflict`" |
| REQ-01-672, REQ-01-669 | The conflict shares a sentence with the replay rule |
| REQ-01-061 | The comparison for a request variant recorded earlier |
| REQ-01-471, REQ-01-541 | The code in a list of codes a route family keeps |
| REQ-01-705 | The position of the conflict among numbered steps |

Found while reading, and not drafted:

- Four requirements say, in five sentences, that the failure's
  `error.details` "MUST include at least `client_txn_id`": REQ-01-070
  twice, REQ-01-122, REQ-01-166 and REQ-01-245. The others do not say
  what it carries. See Q-E11.
- Four requirements say where the conflict falls relative to a stale base
  version; the others leave it unstated. REQ-01-717 leaves it to each
  route, which keeps today's meaning and does not close the gap.
- REQ-01-061 speaks of "A historical request variant that fails the
  legacy comparison", which is history wording of the first finding's
  kind.

### E-10b. The exact replay

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

What exists today:

- No requirement, heading or owner-matrix row in Core 00 to 04 states what
  a replayed request receives. Each route says so itself.
- REQ-01-717 gives the other half of the rule: a changed request under a
  used key fails.
- REQ-01-248 states the rule for routes that start a Job: "An exact
  idempotent replay identifies the original operation rather than
  starting another operation. Its canonical job receipt MAY already be
  terminal."

What the routes say. 150 sentences of Core 01 outside tables use replay
wording. At least 82 mean an idempotency replay; the others mean replay
protection in authentication, event replay, or the browser's queue. Of
the 82:

- 28 use the words "exact replay" or "exact committed replay", and 14
  begin "If the same authenticated actor replays the same normalized
  request". The 42 come in 35 wordings.
- The other 40 state what is compared, what is not repeated, or what
  holds after deletion or closure.

The family repeats less than its size suggests. Four things vary by
route, and the unit does not make any of them general:

| What varies | Examples |
| --- | --- |
| Response status | `200 OK` on record create and incident create, whose first success is `201`; a Job-starting route keeps its status under REQ-01-248; REQ-01-599 and REQ-01-212 give none |
| Place of the check | "before any fresh `user_version` evaluation" (REQ-01-599); "follows current authorization but precedes fresh source/lifecycle validation" (REQ-01-674); count failures come "before idempotency replay comparison" (REQ-01-069) |
| Result read from current state | A cancel replay returns "the current authoritative job resource" (REQ-01-249); a Job receipt "MAY already be terminal" (REQ-01-248) |
| End of replay | A pending TOTP enrollment replays only "while its enrollment remains pending and unexpired" (REQ-01-525); for TOTP completion "a stale or different replay fails rather than creating a second activation" (route table of §3.3.2); a cancel replay returns `404` once the Job passes `retained_until` (§3.3.9.1) |

What is the same on every route: a replay repeats no effect of the
original success, and it returns that success's result unless the route
says otherwise. The unit states that once, names the thing, and removes
the sentences that say nothing else. REQ-01-718 is the next free
identifier, and it goes directly after REQ-01-717.

Proposed new text:

```text
**REQ-01-718**
For a route that accepts `client_txn_id` as an idempotency key, a request
that reuses a `client_txn_id` within the route's idempotency scope with the
same normalized request as a committed success is an exact replay of that
success. An exact replay MUST NOT repeat any effect of that success. It
MUST return the result that success committed, unless the requirements
that govern the route state that part of the result is read from current
state or that the success is no longer replayable. Those requirements also
state the response status of an exact replay and where the replay check
falls among the route's other checks.
Profiles: base
Verified by: AC-065, AC-068, AC-125, AC-128, AC-145, AC-154, AC-173, AC-176, AC-181, AC-187, AC-199, AC-208, AC-216, AC-220, AC-225, AC-260, AC-262, AC-264B, AC-266, AC-275, AC-299, AC-305, AC-308, AC-330, AC-336, AC-348, AC-351, AC-369, AC-412, AC-419, AC-421, AC-430..AC-431, AC-467, AC-476..AC-477, AC-483, AC-523, AC-532, AC-569, AC-634
```

The trailer lists 41 Core 04 criteria. A search found 48 that speak of an
idempotency replay; the replay clause of each was read, not the whole
criterion, and seven were left out because they test something else:
AC-175 (a cursor), AC-267, AC-270 and AC-273 (which values compare
equal), AC-289 (a route with no key), AC-486 (the browser) and AC-671 (a
body check that precedes replay). The draft had not tested whether the
trace checker accepts the trailer; at adoption the lint accepted it with
no finding.

Sentences removed, eight in eight requirements. Each is a whole sentence
that applies the rule to its route and says nothing else:

| Sentence | Removed from | Carried by |
| --- | --- | --- |
| "An exact normalized match MUST replay the original success." | REQ-01-070 | Returns the committed result |
| "Replay emits no second postcommit effect." | REQ-01-166a | Repeats no effect |
| "Exact receipt replay returns its original result." | REQ-01-322 | Returns the committed result |
| "Exact Job replay never starts another read." | REQ-01-452a | Repeats no effect; REQ-01-452a also says "a replay returns the original Job" |
| "Exact replay MUST return the original Job." | REQ-01-477 | Returns the committed result; REQ-01-248 |
| "Route-idempotent replay creates no additional audit event." | REQ-01-606 | Repeats no effect |
| "Exact replay creates no additional record." | REQ-01-685 | Repeats no effect |
| "Exact replay returns the committed result without additional effects." | REQ-01-688 | Both clauses |

Effect on meaning:

- A route whose requirements say nothing about replay is now bound by
  the rule. Of the 80 requirements that name `client_txn_id`, 29 use no
  replay wording. Most are covered by a neighbouring requirement or a
  route-table row; they were not traced one by one.
- TOTP completion is the one found whose replay is stated only in a
  route-table row. REQ-01-526 itself says nothing, and the exception in
  REQ-01-718 relies on that row.
- No sentence that states a status, an order, a returned member or an end
  of replay is touched.

Sentences that stay:

| Group | Why |
| --- | --- |
| The 14 that begin "If the same authenticated actor replays" (11 requirements, one list item) | Each gives the status `200 OK`; most name the effect not repeated; three carry the actor only in these words (see below) |
| The other 25 that use "exact replay" or "exact committed replay" | Each gives a status, an order, or what holds after deletion or closure |
| REQ-01-609, REQ-01-524, REQ-01-070, REQ-01-591 | Each lists the particular effects not repeated or the members returned |
| REQ-01-248, REQ-01-249, REQ-01-246, REQ-01-525 | Each states an exception that REQ-01-718 leaves to the route |
| Sentences on what is compared (REQ-01-527 to REQ-01-529, REQ-01-058, REQ-01-477, REQ-01-484) | They define the normalized request |

Found while reading, and not drafted:

- **Twelve names for one thing.** "exact replay" (18 uses), "exact
  committed replay" (10), "idempotent replay" (8), and nine more used
  three times or fewer, such as "route-idempotent replay" and "exact
  receipt replay". REQ-01-718 defines "exact replay"; the other names are
  left as they are.
- **How long a success stays replayable is not stated.** Only the TOTP
  and Job routes above bound it. Core 04 says "job expiry does not erase
  route-idempotency replay obligations".
- **Authorization on replay is stated for some routes only.** REQ-01-166a
  says "Incident-scoped replay MUST rederive current caller authorization
  before returning the receipt", and REQ-01-674 and REQ-01-675 say the
  like; the others are silent.
- **Three sentences give the key as `(record_id, client_txn_id)`**
  (REQ-01-076, REQ-01-085, REQ-01-087), where the route table of §3.3.5
  gives `(actor_user_id, record_id, client_txn_id)`. They do not conflict:
  each sentence adds "the same authenticated actor" or "by the same
  actor". A later step that shortens these sentences must keep the actor.
- **A second step is possible.** With the term defined, the 14 "If the
  same authenticated actor replays" sentences could shrink to the status
  alone. Each route's scope would have to be checked first, for the
  reason just given.
- REQ-01-674 says "Existing linked-Note requests and replay receipts are
  unchanged", and REQ-01-322 describes a one-time repair of Timeline tag
  labels. Both are wording of the first finding's kind.

### E-10c. Pagination failures

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

Unlike the first two families, most of the general rule exists today:

- The error registry of REQ-01-234 has the row `invalid_pagination_request`,
  `400`: "A non-view pageable or singleton route uses a page-size member
  or page-size value not allowed by the route, replays a cursor against a
  different bound route contract, or supplies pagination members to a
  route that does not support pagination."
- The reason registry of REQ-01-238 gives the family five reason codes,
  each with a meaning.
- REQ-01-242 states the rule for a route that is not pageable: "Non-view
  routes that are not declared pageable in their owner section MUST
  reject `limit`, `cursor_token`, and any pagination alias with `400`,
  `error.code=invalid_pagination_request`, and
  `error.details.reason_code=pagination_not_supported` rather than
  ignoring them."
- REQ-01-583 states the alias rule for list routes, REQ-01-584 the rule
  for a cursor reused with another search or filter, and REQ-01-559 the
  rule for a rejected cursor.

Two things cause the repetition:

- REQ-01-240 says "GET singleton routes MUST reject pagination members as
  stated by their owner requirement", which sends the reader to each
  route for a rule that REQ-01-242 states.
- No sentence says, for pageable routes in general, what a pagination
  failure returns. Six list routes each say it.

What the routes say. 38 sentences outside tables concern a pagination
failure, in 33 wordings:

- 13 restate REQ-01-242's rule for a route that is not pageable.
- 6 say that pagination failures on a list route use the code and a
  reason from the registry. Four of the six are identical.
- The rest give the order of a route's query checks, the alias rule, or
  the cursor rule.

The unit adds one sentence to REQ-01-242, points REQ-01-240 at it, and
removes the route sentences that say nothing else. No identifier, heading
or trailer changes.

Sentence added to REQ-01-242, directly before its sentence that begins
"Non-view routes that are not declared pageable":

```text
Pagination failures on a non-view route that is declared pageable in its
owner section MUST fail with `400`, `error.code=invalid_pagination_request`,
and `error.details.reason_code` from the `invalid_pagination_request`
registry in §3.3.6.2, unless that owner section names another error code.
```

It is the sentence four routes hold today, with "on this route" made
general. The last clause is new: REQ-01-559A gives Network Flow routes
"the Network Flow route-owned cursor error code".

Sentences removed, fourteen in thirteen requirements:

| Sentence | Removed from | Carried by |
| --- | --- | --- |
| "Pagination failures on this route MUST fail with `400`, `error.code=invalid_pagination_request`, and `error.details.reason_code` from the `invalid_pagination_request` registry in §3.3.6.2." | REQ-01-117, REQ-01-129, REQ-01-144, REQ-01-168 | The added sentence |
| "Pagination failures MUST fail with `400`, `error.code=invalid_pagination_request`, and a reason code from §3.3.6.2." | REQ-01-607 | The added sentence |
| "Pagination failures MUST use `400`, `error.code='invalid_pagination_request'`, and the relevant `invalid_pagination_request` reason code." | REQ-01-610 | The added sentence |
| "Reusing a `cursor_token` with a different canonical search or filter state MUST fail with `400`, `error.code='invalid_pagination_request'`, and `error.details.reason_code='cursor_query_mismatch'`." | REQ-01-610 | REQ-01-584, which says the same of every GET collection route that declares `search` or filters |
| "Because this route is singleton, it MUST reject `limit`, `cursor_token`, and pagination aliases with `400`, `error.code=invalid_pagination_request`, and `error.details.reason_code=pagination_not_supported`." | REQ-01-027, REQ-01-118 | REQ-01-242 |
| "Because this route is singleton, it MUST reject `limit`, `cursor_token`, and pagination aliases such as `page`, `offset`, `page_size`, and `block_size` with `400`, `error.code=invalid_pagination_request`, and `error.details.reason_code=pagination_not_supported`." | REQ-01-598, REQ-01-600 | REQ-01-242; REQ-01-240 names the four aliases |
| "The route MUST reject `limit`, `cursor_token`, and pagination aliases with `400`, `error.code = invalid_pagination_request`, and `error.details.reason_code = pagination_not_supported`." | REQ-01-511 | REQ-01-242 |
| "Extension-family singleton reads and extension-family action routes defined in this section MUST reject `limit`, `cursor_token`, and pagination aliases with `400`, `error.code = invalid_pagination_request`, and `error.details.reason_code = pagination_not_supported` rather than silently ignoring them." | REQ-01-468 | REQ-01-242 |
| "Both routes are singleton action routes and MUST reject pagination members." | REQ-01-474 | REQ-01-242 |

Rewordings, three:

| Site | Current | Proposed |
| --- | --- | --- |
| REQ-01-240 | "GET singleton routes MUST reject pagination members as stated by their owner requirement;" | "GET singleton routes MUST reject pagination members as REQ-01-242 states;" |
| REQ-01-545 | "It MUST reject `limit`, `cursor_token`, and pagination aliases with `400`, `error.code = invalid_pagination_request`, and `error.details.reason_code = pagination_not_supported`." | "It rejects pagination members as REQ-01-242 states." |
| REQ-01-168 | "`GET /api/v1/incidents/{incident_id}` MUST return the common success envelope with `data` equal to the requested incident resource, any current incident member MAY call this route, and because it is singleton the route MUST reject `limit`, `cursor_token`, and pagination aliases with `400`, `error.code=invalid_pagination_request`, and `error.details.reason_code=pagination_not_supported`." | "`GET /api/v1/incidents/{incident_id}` MUST return the common success envelope with `data` equal to the requested incident resource, and any current incident member MAY call this route." |

REQ-01-545 keeps a reference because its only other sentence is "`GET
/api/v1/extensions` is a singleton discovery route."; removing the second
would leave the requirement with nothing to verify.

Effect on meaning:

- The added sentence binds every non-view pageable route whose owner
  section names no other error code. Six routes say it today. The
  view-schema list and other pageable routes that are silent become bound
  by a requirement; REQ-01-559 already bound them for a rejected cursor.
- The routes that lose a sentence on singleton rejection keep the same
  outcome under REQ-01-242, which is unchanged.
- No sentence that states an order of checks is touched.

Sentences that stay:

| Requirement | Why |
| --- | --- |
| REQ-01-611, REQ-01-144B, REQ-01-480 | Each says where the rejection falls among the route's checks |
| REQ-01-288 | The single view-schema read. "Non-view route" is not defined, and this route's name holds "view" |
| REQ-01-144A, REQ-01-472, REQ-01-554a, REQ-01-685 | Ordered query checks particular to the route |
| REQ-01-654 | Adds "no partial page" |
| REQ-01-035 | View queries fail with `invalid_view_query` |
| REQ-01-583, REQ-01-584, REQ-01-559, REQ-01-559A | The general rules and the Network Flow exception |
| The 42 table rows | Route summaries |

Found while reading, and not drafted:

- **"Non-view route" is not defined.** REQ-01-242 and the registry row
  rest on it. REQ-01-559 speaks of "View-query routes" and "Other
  pageable public routes".
- **The alias list is open.** REQ-01-240 rejects "`page`, `offset`,
  `page_size`, `block_size`, or any other pagination alias". REQ-01-144B
  and REQ-01-480 each list exactly six member names.
- **An alias has two outcomes.** On a pageable list route it fails with
  `invalid_limit` (REQ-01-583); on a route that is not pageable it fails
  with `pagination_not_supported` (REQ-01-242). The two do not conflict,
  but no sentence sets them side by side.
- **REQ-01-559 has no exception for Network Flow.** It says "Other
  pageable public routes MUST fail with `400`,
  `error.code='invalid_pagination_request'`", and REQ-01-559A then gives
  Network Flow routes their own code.
- **A sibling sentence repeats in the same way.** "List-query validation
  failures on this route MUST fail with `400`,
  `error.code=invalid_list_query`, and `error.details.reason_code` from
  the `invalid_list_query` registry in §3.3.6.2." is in REQ-01-117 and
  REQ-01-168; REQ-01-583 states those failures.
- REQ-01-554a says aliases "use the existing pagination reason registry",
  and REQ-01-583 says aliases "remain pagination failures". Both are
  wording of the first finding's kind.

### E-10d. Visibility and role failures

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

What exists today:

- REQ-01-704, "Visibility precedes resource state", binds "every public
  operation that addresses a resource inside an incident". It says "A
  caller who cannot see the incident MUST receive the resource's ordinary
  not-found response, for example `incident_not_found` for a record", and
  that the response "MUST be identical in status, `error.code` and
  `error.details` to the response for a resource that does not exist".
- REQ-01-704 ends: "A caller who can see the incident but lacks the
  route's role receives that route's authorization failure."
- The error registry of REQ-01-234 has the rows `incident_not_found`,
  `404`, and `authorization_denied`, `403`, for a caller who "lacks the
  current authorization required by that route or operation".
- No requirement names the authorization failure of a route that names
  none itself.

What the routes say:

- Eighteen sentences in eleven requirements state one of the two
  outcomes again.
- Fourteen of them, in eight requirements, give a status and no error
  code: "MUST receive `404`" or "MUST receive `403`".
- Four name the route's own code: one in REQ-01-208, and REQ-01-477,
  REQ-01-478 and REQ-01-712.
- REQ-01-074, REQ-01-186 and REQ-01-208 state the outcomes twice: once
  with a status alone, and once in their next paragraph with the codes
  and the order of the checks.

Proposed change, in two parts.

Part 1. REQ-01-704 names the default authorization failure, and eleven
sentences that give a status alone are removed.

The last sentence of REQ-01-704 becomes:

```text
A caller who can see the incident but lacks the route's role receives that
route's authorization failure, which is `403` `authorization_denied` unless
the route's requirements name another.
```

The clause "unless the route's requirements name another" is needed:
REQ-01-477 says "release and preview denial use `release_render_failed`
and `initiating_actor_unavailable`".

| Sentence removed | From | Carried by |
| --- | --- | --- |
| "A caller who lacks visibility to `record_id` MUST receive `404`." | REQ-01-048, REQ-01-100 | REQ-01-704 and the registry row `incident_not_found` |
| "A caller who lacks visibility to the target record MUST receive `404`." | REQ-01-074, REQ-01-085, REQ-01-087 | The same; REQ-01-074 also says "a malformed, missing, or hidden record returns `incident_not_found`" |
| "A caller who can see the record but lacks sufficient role MUST receive `403`." | REQ-01-074, REQ-01-085, REQ-01-087 | REQ-01-704 as reworded; REQ-01-074 also says "a visible record with insufficient role and a malformed body returns `authorization_denied`" |
| "A caller who can see `record_id` but lacks sufficient role MUST receive `403`." | REQ-01-100 | REQ-01-704 as reworded |
| "A caller who lacks visibility to the targeted mention, or whose `entity_mention_id` identifies a deleted mention row, MUST receive `404` and `error.code = entity_mention_not_found`." | REQ-01-208 | The next paragraph of REQ-01-208: "A malformed, missing, deleted, or hidden mention identifier MUST use the common error envelope with `404` and `error.code='entity_mention_not_found'`." |
| "A caller who can see the mention but lacks sufficient role MUST receive `403`." | REQ-01-208 | REQ-01-704 as reworded; the next paragraph of REQ-01-208 names `authorization_denied` |

That is eleven sentences in six requirements. The role each route
requires is stated elsewhere and stays: REQ-01-074, REQ-01-084,
REQ-01-086, REQ-01-100 and REQ-01-208 name it.

Part 2. REQ-01-180 is removed whole. Its body is two sentences and
nothing else:

```text
A caller who lacks visibility to the incident MUST receive `404`. A caller who can see the incident but lacks sufficient role MUST receive `403`.
```

REQ-01-704 carries the first for the incident itself, and as reworded
carries the second; REQ-01-172 names the role. Removing the body removes
the identifier. Nothing outside Core 01 and the generated Appendix F
names REQ-01-180. Its criteria, AC-170 to AC-174, AC-211 to AC-214 and
AC-219 to AC-220, stay verified through REQ-01-172 and REQ-01-176 to
REQ-01-179, which have the same trailer.

Sentences that stay:

- REQ-01-186, both sentences: "A caller who lacks visibility to either
  record MUST receive `404`." and "A caller who can see both records but
  lacks sufficient role MUST receive `403`." They disagree with the next
  paragraph of the same requirement in one case; see Q-E16.
- REQ-01-477, REQ-01-478 and REQ-01-712. Each names the not-found or
  authorization code of its own resource, which REQ-01-704 leaves to the
  route.

Effects on meaning:

- Every operation on a resource inside an incident that names no
  authorization code of its own is bound to `403` `authorization_denied`.
  The registry row already gives that code its meaning; no requirement
  made it the default.
- REQ-01-048, REQ-01-085, REQ-01-087 and REQ-01-100 gave statuses with no
  code. Their codes now come from REQ-01-704 and the registry.

Checked by script: each removed sentence is held by the requirement
named, and the body of REQ-01-180 is those two sentences and nothing
else. Not checked: that every route under REQ-01-704 that states no
code of its own answers a role failure with `authorization_denied` in its
criteria.

### E-10e. Malformed bodies

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

What exists today:

- REQ-01-715 binds "every public operation whose request body is declared
  as JSON". It requires the body to be admitted "as exactly one
  duplicate-free JSON object", and says "A malformed body, a scalar, an
  array, a top-level `null`, a duplicate member at any nesting level, or
  a trailing JSON value or token MUST fail with `400 Bad Request`, the
  operation's declared malformed-body error code, and the malformed-body
  reason code it declares for that failure class". The failure "MUST
  precede any idempotency lookup and MUST have no mutation, projection,
  history, idempotency, lock or collaboration effect".
- REQ-01-715 names the codes of two of the routes below as its example:
  "`invalid_mutation_payload` with `request_not_object` for REQ-01-183 and
  REQ-01-200". It also says "A route clause that states this rule MAY
  cite this requirement instead of repeating it, and MUST NOT state a
  weaker rule."

What the routes say:

- Three requirements state the whole rule again, in two sentences each:
  REQ-01-183 and REQ-01-200 word for word, and REQ-01-069 for four
  Entities operations.
- Thirteen sentences name a body that is not an object as one item of a
  longer list of the route's own checks, with the route's error code.
- Ten sentences say "The request body MUST be a JSON object" and go on to
  list the members the route accepts.

Proposed change: the three requirements cite REQ-01-715 and keep the two
codes they declare. Six sentences become three.

In REQ-01-183 and in REQ-01-200, the two sentences that begin "The
request MUST decode as exactly one duplicate-free JSON object." and end
"or collaboration effect." become:

```text
The request body is one JSON object, admitted under REQ-01-715 with
`error.code=invalid_mutation_payload` and, for every failure class,
`error.details.reason_code=request_not_object`.
```

In REQ-01-069, the two sentences that begin "Public Entities JSON
admission for row create" and end "or collaboration effect." become:

```text
Public Entities JSON admission for row create, patch, clipboard paste, and same-field conflict resolution follows REQ-01-715, with `error.code = invalid_mutation_payload` and, for every failure class, `error.details.reason_code = request_not_object`.
```

What REQ-01-715 carries of the removed words:

| Removed words | REQ-01-715 |
| --- | --- |
| "MUST decode as exactly one duplicate-free JSON object" | "MUST admit that body as exactly one duplicate-free JSON object" |
| "A malformed body, scalar, top-level `null`, duplicate member at any nesting level, or trailing JSON value or token" | The same list, with "an array" added |
| "MUST fail with `400 Bad Request`" | The same |
| "with no mutation, projection, history, idempotency-success, or collaboration effect" | "MUST have no mutation, projection, history, idempotency, lock or collaboration effect" |

Sentences that stay:

- The thirteen list sentences. Each is where the specification names the
  route's malformed-body error code, and each lists other checks of the
  route.
- The ten "MUST be a JSON object and MUST accept" sentences. Each
  introduces the route's member list.
- REQ-01-328a, REQ-01-481 and REQ-01-550. Each states a closed reason set
  of its own family, and REQ-01-715 leaves the multipart `metadata` part
  to §17.1.1.

Effect on meaning: none. REQ-01-715 already binds the three routes, and
the codes stay where they are.

No identifier, heading or trailer changes.

### E-10f. No effect on rejection

Adopted 2026-12-14 and applied as drafted. The text below is the draft as
approved; "today" means before the unit.

What exists today:

- Three requirements say a rejection has no effect, each for one kind of
  rejection: REQ-01-704 for a caller who cannot see the incident,
  REQ-01-715 for a malformed body, and REQ-01-716 for a body over its
  size bound.
- No requirement says so for a failed role check, validation failure,
  conflict or precondition failure.
- REQ-01-705, "Record target classification order", governs "routes that
  address one record through a path identifier, including routes that
  create something under that record, and the source record of a mention
  action". Twelve mutation routes of Core 01 address one record, or one
  mention, by a path identifier. Batch routes keep "the whole-request and
  per-row outcomes their own requirements define".

What the routes say:

- Four requirements end their paragraph on the order of checks with one
  of two sentences. REQ-01-074 (delete and restore) and REQ-01-100
  (rollback): "Every rejected case commits no idempotency, source,
  history, projection, or Collaboration effect." REQ-01-186 (merge) and
  REQ-01-208 (mention action): "Every rejected case MUST create no source
  mutation, history entry, projection change, idempotency record, or
  collaboration event."
- Seven other sentences say that one named failure creates one named
  thing: three in REQ-01-070 and one each in REQ-01-310, REQ-01-335,
  REQ-01-473 and REQ-01-480. REQ-01-473, for example: "Those rejections
  MUST create no durable `import_session`, no idempotency commit, and no
  discovery job."

Proposed change: one sentence is added at the end of REQ-01-705, in the
words REQ-01-704 uses, and the four sentences are removed.

```text
A request to a route this order governs that fails with an error response
MUST commit no idempotency, source, history, projection or Collaboration
effect.
```

| Sentence removed | From |
| --- | --- |
| "Every rejected case commits no idempotency, source, history, projection, or Collaboration effect." | REQ-01-074, REQ-01-100 |
| "Every rejected case MUST create no source mutation, history entry, projection change, idempotency record, or collaboration event." | REQ-01-186, REQ-01-208 |

All five routes of the four requirements are among the twelve that
REQ-01-705 governs.

Sentences that stay: the seven that name one failure and one thing. Each
says more than the added sentence, or belongs to a route REQ-01-705 does
not govern.

Effect on meaning. This is the one unit of the three that binds routes
that say nothing today. Seven of the twelve routes carry no sentence of
this kind for a failed role check, validation, conflict or precondition:
patch, mark-reviewed, supersede, same-field conflict resolution, note
association, linked note and indicator observation. REQ-01-070 and
REQ-01-335 say it for some failures of patch only. The added sentence
binds all seven.

The trailer of REQ-01-705 stays `AC-614, AC-616`. AC-616 tests "commits
no effect" for a closed incident, a soft-deleted target and a caller
without visibility. The criteria of the four requirements keep testing
their own routes. No criterion tests the rule for the seven routes.

Not checked: whether any of the seven routes states an effect of a
failure in words this search did not match. The search was for
"rejected", "failed" or "denied" beside "attempt", "request", "audit" or
"records".

### Found while reading E-10d to E-10f, and not drafted

- **REQ-01-186 gives two answers for one caller.** Its first paragraph
  says a caller "who lacks visibility to either record MUST receive
  `404`". Its second says survivor visibility and the role gate "MUST
  precede request-body decoding", and the loser is named in the body. A
  caller who can see the survivor, lacks the role and names a hidden
  loser receives `404` under the first and `authorization_denied` under
  the second. See Q-E16.
- **Three lists say what "no effect" means.** REQ-01-704: "idempotency,
  source, history, projection or Collaboration effect". REQ-01-715:
  "mutation, projection, history, idempotency, lock or collaboration
  effect". AC-616: "source, history, projection, idempotency, object, job
  or Collaboration effect".
- **No requirement says that a request rejected at route resolution,
  authentication or path-parameter validation has no effect**, for a
  route REQ-01-705 does not govern.
- **No requirement says that an undeclared top-level member is
  rejected.** Thirteen route sentences say it, each for its own route.
- REQ-01-715 says each operation declares "the codes it answers a
  malformed body with today", and REQ-01-550 says "the existing family
  `request_not_object` path". Both are wording of the first finding's
  kind.

## E-11. REQ-00-005 permits restatement

Decision; nothing drafted.

REQ-00-005 requires one primary owner for each contract family and then
permits copies: "Non-owner sections MAY restate the owner only to declare
local consequences, UI affordances, storage realization, or conformance
checks." It settles a difference in the owner's favour: "the owner governs
and the restatement is editorial drift that MUST be repaired."

The standard's remedy is to state a fact once and refer to it. REQ-00-005
instead manages copies. See Q-E6.

## Questions

- **Q-E1. REQ-02-006 (E-2).** Answered on 2026-12-13 by the adoption of
  form A: the requirement is removed.
- **Q-E2. "Companion adoption is recorded by human owner review."
  (E-3).** Answered on 2026-12-13 by the adoption of E-3 as drafted: the
  sentence is removed and quoted in Appendix J.
- **Q-E3. Bundle-version scope prefixes (E-7).** Keep the number in each
  of the fourteen statements, or refer to "the admitted bundle version"
  of REQ-01-635. Recommended: keep the number. Each prefix scopes a row
  shape to one version, and a later version would have to restate or
  change those shapes in any case.
- **Q-E4. Late sections (E-8).** Answered on 2026-12-14 by the adoption
  of E-8a to E-8e. The question read: move each into the section it
  belongs with, or keep its place and add a reference from that section.
  As drafted: Core 01 §19 moves (E-8c), two smaller blocks
  move (E-8a, E-8b), and the other sections stay, for the reasons under
  "Sections left where they are".
- **Q-E5. §3.3.5.0A and §7.4.1A (E-9).** Answered on 2026-12-14 by the
  adoption of E-9 as drafted:
  §3.3.5.0A takes the number 3.3.4A (E-9e), because only generated cells
  cite it; §7.4.1A keeps its number and place (E-9d), because five table
  names, comments in five source files and the released 2.0.0 change set
  carry it. Counted again that day, 8 hand-written documents mention
  §7.4.1A 34 times, apart from Appendix J.
- **Q-E18. The five sections of Core 04 §12.3 (E-9c).** Answered on
  2026-12-14 by the adoption of E-9c as drafted: numbered and moved. The
  question read: number them
  12.3.5 to 12.3.9 and move them after §12.3.4, or number them 12.3.0A
  to 12.3.0E where they stand. Recommended: the first.
- **Q-E19. "Record-context entry registry" (E-9d).** Answered on
  2026-12-14 by the adoption of E-9d as drafted: beside §7.4.1A, as
  §7.4.1B. The question read: beside §7.4.1A as
  §7.4.1B, or below it as §7.4.1A.1, a number the trace tool does not
  read. Recommended: the first.
- **Q-E20. The number 19 in Core 01 (E-8c).** Answered on 2026-12-14 by
  the adoption of E-8c as drafted: the number is unused. The question
  read: leave it unused and change
  the eighteen citations, as drafted, or keep `## 19.` as one sentence that
  refers to §7.4.10 to §7.4.17 and change no citation outside Core 01.
  Recommended: the first; unit E-4 took the second course for Core 04
  §10.
- **Q-E21. Core 01 §22.** Move REQ-01-685 into §17.2 and REQ-01-686 to
  REQ-01-688 into §12.3, or leave §22 whole. No recommendation; neither
  form loses a citation.
- **Q-E22. Core 04 §14, §15 and §16.** Whether their rules take
  requirement identifiers and acceptance criteria. That is a change to
  the requirement set, not a move, and is not drafted.
- **Q-E6. REQ-00-005 (E-11).** Recommended: leave it until E-10 is done.
  Narrowing it first would put every remaining copy out of conformance
  with Core 00.

- **Q-E7. REQ-00-081 (E-5).** Answered on 2026-12-13 by the adoption of
  E-5 as drafted: yes to both. The question read: whether a new identifier
  is acceptable for
  the one statement of the rule, and whether REQ-00-070 is meant to be
  as wide as the other six. Recommended: yes to both. A test, a contract
  projection or a generated artifact is downstream of the specification
  for every contract.
- **Q-E8. Owner of the import-unit identity (E-6a).** Answered on
  2026-12-13 by the adoption of E-6a as drafted: Core 02 REQ-02-051. The
  question read: Core 02 REQ-02-051 (recommended, and drafted), or Core 01
  §17.2, which the §5.1 matrix
  names for import units and which does not state the identity today.
- **Q-E9. Owner of the rendered-output lifecycle (E-6c).** Core 01 §10.2.1
  or Core 02 §10.5, and for each of the five differences in the E-6c
  table, which wording is the rule. No recommendation: the differences
  are behavior.

- **Q-E10. REQ-01-717 (E-10a).** Answered on 2026-12-13 by the adoption
  of E-10a as drafted: yes to both. The question read: whether one
  API-wide rule is right for
  every route that takes `client_txn_id`, and whether its trailer should
  list the seventeen criteria that name the code. Recommended: yes to
  both. Thirty-two requirements already state the rule route by route,
  and the registry row states it for the API.
- **Q-E11. `error.details` of the conflict (E-10a).** Four requirements
  require `client_txn_id` in it. Either that is the rule for every route
  and belongs in REQ-01-717, or it is particular to those five. No
  recommendation: it changes what a caller receives.

- **Q-E12. REQ-01-718 (E-10b).** Answered on 2026-12-14 by the adoption
  of E-10b as drafted: yes to both. The question read: whether "returns
  the committed result
  unless the route's requirements state otherwise" is the intended rule
  for every keyed route, including the routes that are silent today, and
  whether the trailer should list the 41 criteria. Recommended: yes to
  both; the alternative trailer is `profile gate`.

- **Q-E13. The sentence added to REQ-01-242 (E-10c).** Answered on
  2026-12-14 by the adoption of E-10c as drafted: yes to both. The
  question read: whether the
  default for pageable routes belongs in REQ-01-242 with the clause
  "unless that owner section names another error code", and whether
  REQ-01-545 should keep a reference. Recommended: yes to both. The
  alternative for the first is a new requirement in §3.3.7.
- **Q-E14. The default in REQ-01-704 (E-10d).** Answered on 2026-12-14
  by the adoption of E-10d as drafted: yes. The question read: whether
  REQ-01-704 names
  `403` `authorization_denied` as the authorization failure of a route
  that names none. Recommended: yes. Without it, "that route's
  authorization failure" points at sentences the unit removes, and the
  code rests on the registry row alone.
- **Q-E15. REQ-01-180 (E-10d, part 2).** Answered on 2026-12-14 by the
  adoption of both parts of E-10d: removed whole. The question read:
  whether the requirement is
  removed whole, identifier included. Recommended: yes; its two
  sentences are its whole body and REQ-01-704 carries both. The
  alternative keeps REQ-01-180 as the one remaining copy.
- **Q-E16. REQ-01-186, one caller with two answers.** A caller who can
  see the survivor, lacks the role and names a hidden loser: `404`
  `incident_not_found`, as the first paragraph reads, or `403`
  `authorization_denied`, as the order in the second paragraph gives.
  No recommendation: this is a behavior decision. Until it is made, the
  two sentences of the first paragraph stay.
- **Q-E17. The sentence added to REQ-01-705 (E-10f).** Answered on
  2026-12-14 by the adoption of E-10f as drafted: yes. The question
  read: whether a failed
  request to any route REQ-01-705 governs commits no effect, which binds
  seven routes that say nothing today. Recommended: yes. The alternative
  leaves the four route sentences as they are.

## Verification

Documentation-only: `make lint-markdown`. An adopted unit is applied by a
script that asserts each site's current text, and is checked by comparing
each changed file with its state before the unit. Each adoption is
recorded in Appendix J.

## Adoption record for E-1 to E-4

Adopted on 2026-12-13 at the maintainer's "Adopt E-1 to E-4" and applied
the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted each site's current text and
that each proposed text is in this file:

- E-1: the Core 01 heading is `### 2.2 Phase 2 Workbook Import Assistant`.
  Three rows of `docs/domain.md` and the row `DQ-002` of Appendix E cite
  "Core 01 §2.2".
- E-2, form A: REQ-02-006 is removed from Core 02, sixteen lines.
- E-3: the companion paragraph is removed from Core 01 §21, Core 02 §20,
  Core 03 §21 and Core 04 §13. The opening paragraph of Core 01 §21 is
  removed, and the opening of Core 04 §13 is the one ownership sentence.
- E-4: the Core 00 §6 list has eleven members. Core 04 §10 is named
  "Non-goals" and holds one sentence that refers to Core 00 §6.
- Appendix F, rewritten by `make lint-markdown` and not by hand: the owner
  cell of REQ-01-010 to REQ-01-014 names §2.2; the row of REQ-02-006 is
  gone; and the AC-277 row no longer lists it.

Recorded in Appendix J:

- §J.1 has an "Adopt E-1 to E-4" paragraph, with four removed or replaced
  texts quoted after it.
- §J.2 has the row "Define-once units E-1 to E-4".
- No earlier record or ledger row names the removed texts, so no "Later
  records" cell changed.

Exit checks, all met:

- Each of Core 00 to Core 04 equals its earlier text with the approved
  changes and nothing else. The files differ from their earlier state in
  1, 2, 2, 1 and 3 places.
- `docs/domain.md` differs in three lines and Appendix E in one, each by
  "§2.1" becoming "§2.2" alone.
- One identifier is gone, REQ-02-006, and none is added. Two headings
  changed, and each file has as many headings as before.
- `make lint-markdown` passes on 141 files: requirements 1631, one fewer;
  criteria 681; pairs 11602, one fewer; findings 0.
- No maintained document outside Appendix J and `docs/handoffs` holds the
  companion sentence, the old §10 heading or the identifier REQ-02-006.

## Adoption record for E-5, E-6a, E-6b and E-7

Adopted on 2026-12-13 at the maintainer's "Yes adopt E-5, E-6a, E-6b and
E-7 as drafted" and applied the same day to the working tree; the change
is not committed.

Applied as drafted, by a script that asserted each site's current text,
the requirement that holds it, and that each proposed text is in this file:

- E-5: REQ-00-081 is in Core 00 §5.1 directly before REQ-00-070, taken
  from the code block of the E-5 section. The conflict sentence is removed
  from REQ-00-070 to REQ-00-076.
- E-6a: the identity sentence is removed from Core 01 REQ-01-014, and the
  body of Core 03 REQ-03-173 is the one-sentence reference.
- E-6b: the first list item of Core 01 REQ-01-244 is the reference to
  Core 02 REQ-02-187.
- E-7: the two sentences are removed from Core 01 REQ-01-685, and the
  first sentence of Core 04 "Complete incident transfer security" refers
  to REQ-01-635.
- Appendix F, rewritten by `make lint-markdown` and not by hand: a row for
  REQ-00-081; REQ-00-081 added to the AC-231 row; and the seven rows of the
  profile table, whose ranges now end at REQ-00-081.

Recorded in Appendix J:

- §J.1 has a "Yes adopt E-5, E-6a, E-6b and E-7 as drafted" paragraph,
  with the three removed wordings of the conflict rule and the removed
  REQ-01-685 sentences quoted after it.
- §J.2 has the row "Define-once units E-5, E-6a, E-6b and E-7".
- No earlier ledger row names the changed sentences, so no "Later records"
  cell changed.

Exit checks, all met:

- Each of Core 00, Core 01, Core 03 and Core 04 equals its earlier text
  with the approved changes and nothing else. The files differ from their
  earlier state in 8, 3, 1 and 1 places. Core 02 is unchanged.
- One identifier is added, REQ-00-081, and none is removed. Every heading
  and every earlier trailer line is unchanged.
- `make lint-markdown` passes on 141 files: requirements 1632, one more;
  criteria 681; pairs 11602; findings 0.
- Core 00 holds the word "settle" once, in REQ-00-081. No Core file holds
  "Bundle version 8 is current". The identity tuple of an `import_unit` is
  stated in Core 02 only.

## Adoption record for E-10a

Adopted on 2026-12-13 at the maintainer's "Yes adopt E-10a" and applied
the same day to the working tree; the change is not committed. The
question put to the maintainer was to adopt the unit "without the
error-details rule in REQ-01-717", so Q-E11 stays open.

Applied as drafted, by a script that asserted, for each sentence, the
requirement or list that holds it and that the sentence is in this file:

- REQ-01-717 is at the end of Core 01 §3.3.6.1, taken from the code block
  of the E-10a section.
- Nineteen sentences are removed: eighteen from the eighteen requirements
  the E-10a table names and one from the §3.3.9.1 list item that begins
  "Cancel idempotency is keyed by".
- Appendix F, rewritten by `make lint-markdown` and not by hand: a row for
  REQ-01-717; REQ-01-717 added to the rows of its seventeen criteria and
  of AC-231; and the seven rows of the profile table.

Recorded in Appendix J:

- §J.1 has a "Yes adopt E-10a" paragraph, with the ten removed wordings
  quoted after it.
- §J.2 has the row "Idempotency conflict stated once".
- No earlier ledger row names the removed sentences, so no "Later records"
  cell changed.

Exit checks, all met:

- Core 01 equals its earlier text with the nineteen removals and the new
  requirement, and nothing else. It differs from its earlier state in 20
  places.
- One identifier is added, REQ-01-717, and none is removed. Every heading
  and every earlier trailer line is unchanged.
- `make lint-markdown` passes on 141 files: requirements 1633, one more;
  criteria 681; pairs 11619, seventeen more; findings 0.
- Core 01 names `client_txn_conflict` outside tables 21 times: once in
  REQ-01-717 and twenty times in the sentences the E-10a "stay" table
  lists. No sentence states the conflict with `409` alone.

One layout effect: in REQ-01-652 the two lines around the removed sentence
were rewrapped, which left one short line. The words are unchanged.

## Adoption record for E-10b

Adopted on 2026-12-14 at the maintainer's "Yes, adopt E-10b" and applied
the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted, for each sentence, that it
occurs once, that the named requirement holds it, that it is a whole
sentence, and that it is in this file:

- REQ-01-718 is directly after REQ-01-717 in Core 01 §3.3.6.1, taken from
  the code block of the E-10b section.
- Eight sentences are removed, one from each of the eight requirements
  the E-10b table names.
- Appendix F, rewritten by `make lint-markdown` and not by hand: a row for
  REQ-01-718; REQ-01-718 added to the rows of its 41 criteria and of
  AC-231; and the seven rows of the profile table.

Recorded in Appendix J:

- §J.1 has a "Yes, adopt E-10b" paragraph, with the eight removed
  sentences quoted after it.
- §J.2 has the row "Exact replay stated once".
- No earlier ledger row names the removed sentences, so no "Later records"
  cell changed.

Exit checks, all met:

- Core 01 equals its earlier text with the eight removals and the new
  requirement, and nothing else. It differs from its earlier state in 9
  places.
- One identifier is added, REQ-01-718, and none is removed. Every heading
  and every earlier trailer line is unchanged.
- `make lint-markdown` passes on 141 files: requirements 1634, one more;
  criteria 681; pairs 11660, forty-one more; findings 0.
- No Core file holds any of the eight sentences.

One thing learned at adoption: the sentence removed from REQ-01-606 stood
at the end of that requirement's paragraph on Reference Pack deployment
actions, not at the end of the requirement. Its wording was general, and
the Reference Pack routes take `client_txn_id` under REQ-01-470, so
REQ-01-718 carries it.

## Adoption record for E-10c

Adopted on 2026-12-14 at the maintainer's "Adopt E-10c" and applied the
same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted, for each sentence, the
requirement that holds it, that it is a whole sentence, and that it is in
this file:

- REQ-01-242 holds the added sentence directly before its sentence on
  routes that are not pageable, taken from the code block of the E-10c
  section.
- The clause of REQ-01-240 and the sentences of REQ-01-545 and REQ-01-168
  read as the rewording table gives them.
- Fourteen sentences are removed from the thirteen requirements the
  removal table names.
- Appendix F is unchanged: no identifier, heading or trailer changed.

Recorded in Appendix J:

- §J.1 has an "Adopt E-10c" paragraph, with the nine removed wordings,
  the two replaced sentences and the replaced clause quoted after it.
- §J.2 has the row "Pagination failures stated once".
- No earlier ledger row names the changed sentences, so no "Later records"
  cell changed.

Exit checks, all met:

- With white space set aside, Core 01 equals its earlier text with the
  one sentence added, the three rewordings and the fourteen removals, and
  nothing else. It differs from its earlier state in 17 places.
- Every identifier, heading and trailer line is unchanged.
- `make lint-markdown` passes on 141 files with unchanged counts:
  requirements 1634, criteria 681, pairs 11660, findings 0.
- "Because this route is singleton" remains once, in REQ-01-611, which
  the draft keeps for its order clause.

One layout effect. In REQ-01-027, REQ-01-598 and REQ-01-600 the removed
sentence was a paragraph of its own, the last of the requirement. The
blank line before it went with it, so each requirement's last paragraph
is again followed directly by its `Profiles` line. The first run of the
script stopped on a guard at that case before writing anything; the
script was changed to handle it and rerun.

## Correction of requirement labels, 2026-12-14

Found while drafting the last three E-10 families. Eleven requirements of
Core 01 carry a title on their declaration line, such as `**REQ-01-704 —
Visibility precedes resource state**`. The lookup that named the
requirement holding a sentence matched only the untitled form, so it
walked past a titled declaration to the requirement above it or to the
section heading.

What that got wrong:

- E-10b named REQ-01-452 as the holder of "Exact Job replay never starts
  another read." The sentence stood in REQ-01-452a. The sentence removed is
  the one the maintainer approved; only the label was wrong.
- E-10a called one sentence "§17.1 prose"; it is in REQ-01-705. E-10a
  counted "32 requirements, one list item and one prose paragraph"; the
  count is 33 requirements and one list item.

What was checked:

- Every sentence removed or reworded by E-10a, E-10b and E-10c was looked
  up again, in the text as it stood before each unit, with a lookup that
  matches both forms: 46 occurrences, one wrong label.
- Every place where Core 00 to 04 differ from the last commit was looked
  up both ways. Two lie inside a titled requirement: the REQ-01-452a
  sentence, and one sentence of Core 03 REQ-03-309 that the first plan
  labelled correctly.

What was corrected: the tables of this file above; in Appendix J, the
"Yes, adopt E-10b" record and its ledger row, and the "Yes adopt E-10a"
record. Each corrected record says that it was corrected. No Core text
changed.

## Adoption record for E-10d, E-10e and E-10f

Adopted on 2026-12-14 at the maintainer's "Adopt all three" and applied
the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted the text and the holding
requirement of every site before it changed anything:

- E-10d. The last sentence of REQ-01-704 reads as the code block of the
  E-10d section gives it. Eleven sentences are removed from the six
  requirements its table names. REQ-01-180 is removed with its
  identifier.
- E-10e. REQ-01-183, REQ-01-200 and REQ-01-069 each hold the one sentence
  of their code block in place of two.
- E-10f. REQ-01-705 ends with the sentence of the E-10f code block. Four
  sentences are removed from REQ-01-074, REQ-01-100, REQ-01-186 and
  REQ-01-208.
- Appendix F was rewritten by the lint, not by hand: the row of
  REQ-01-180 is gone, and the rows of its eleven criteria end their
  range at REQ-01-179.

Recorded in Appendix J:

- §J.1 has an "Adopt all three" paragraph that names E-10d, with the
  twelve removed or replaced wordings quoted after it. Other records of
  §J.1 quote the same answer for other units.
- §J.2 has the row "Visibility, malformed bodies and rejection effects
  stated once".
- No earlier ledger row names the changed sentences, so no "Later
  records" cell changed. The three rows that name REQ-01-715 cover its
  own text, which is unchanged.

Exit checks, all met:

- With white space set aside, Core 01 equals its earlier text with the
  four rewordings, the one added sentence, the fifteen removals and the
  removal of REQ-01-180, and nothing else. It differs from its earlier
  state in 16 places.
- REQ-01-180 is the only identifier removed and none is added. Every
  heading is unchanged, and every trailer line apart from the two of
  REQ-01-180.
- `make lint-markdown` passes on 141 files: requirements 1633, one
  fewer; criteria 681; pairs 11649, eleven fewer; findings 0.
- No Core file holds "Every rejected case" or "MUST decode as exactly
  one". "lacks sufficient role" remains once in Core 01, in REQ-01-186,
  which Q-E16 keeps.

Two things about the run. The first run of the script stopped on its own
check before writing anything: it looked for the whole of the two
replaced passages in this file, which names them by their first sentence
and last words. The check was changed to match that and the script
rerun. In REQ-01-100 the two removed sentences were the first paragraph
of the requirement; the blank line after them went with them.

## Adoption record for E-9

Adopted on 2026-12-14 at the maintainer's "Adopt all five" and applied
the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted every heading, both move
boundaries and both citations before it wrote any file:

- E-9a. Nine headings carry the numbers of the E-9a table. REQ-01-689 and
  AC-657 cite Core 04 §16.
- E-9b. The two captions of Core 04 §9.9.0 are bold lines.
- E-9c. The five sections stand after §12.3.4 as §12.3.5 to §12.3.9.
- E-9d. §7.4.1A is one level lower; §7.4.1B, §7.4.1C and §7.4.1D are
  numbered; REQ-01-309, REQ-01-310, REQ-01-311 and REQ-01-569 stand at
  the end of the text of §7.4.
- E-9e. §3.3.5.0A is §3.3.4A.
- Appendix F was rewritten by the lint, not by hand: 34 owner cells name
  the new sections, the rows of the 19 moved requirements changed place,
  and nothing else changed.

Recorded in Appendix J:

- §J.1 has an "Adopt all five" paragraph, with the two replaced
  citations quoted after it.
- §J.2 has the row "Heading numbers and section order".
- The "Later records" cell of "Core amendment sections and history
  sentences" (2026-12-13) names the new row, for the Core 04 headings
  that record named and for the two citations.

Exit checks, all met:

- Each of Core 01, Core 03 and Core 04 equals, line for line, the text
  rebuilt from its earlier state by a second route: the headings
  renamed, the two blocks moved, the two citations reworded. 8, 3 and 13
  lines changed; every other line is kept, so the moved text is
  identical.
- Every identifier and every trailer line is unchanged in all three
  files.
- No heading of Core 00 to Core 04 below the title lacks a number that
  the trace tool reads.
- `make lint-markdown` passes on 141 files with unchanged counts:
  requirements 1633, criteria 681, pairs 11649, findings 0.
- No maintained document outside Appendix J holds "3.3.5.0A" or cites
  "Current Recovery generation" by name.

One layout point. The heading of Core 04 §12.3 was followed by two blank
lines before the first of the five sections. Both remain, now before
§12.3.1.

## Adoption record for E-8a to E-8e

Adopted on 2026-12-14 at the maintainer's "Adopt all five" and applied
the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted every citation, heading and
move boundary before it wrote any file:

- E-8a. REQ-02-229 to REQ-02-232 stand in Core 02 §19, before the
  heading of §20.
- E-8b. Core 04 §13.2 is §9.18, the last section of §9.
- E-8c. The text of Core 01 §19 is §7.4.10 to §7.4.17. Eighteen
  citations are reworded as the E-8c table gives them.
- E-8d. Six citations name §7.4.1B or §7.4.1C.
- E-8e. Eighteen headings stand at the level of their number, and
  REQ-01-686 has its declaration on a line of its own.
- Appendix F was rewritten by the lint, not by hand: 17 owner cells name
  the new sections, the rows of the 17 moved requirements changed place,
  and nothing else changed.

Three sentences differ from the draft by one word each. Where "Core 01
§7.4 and §19" was the subject of a verb, the verb takes the singular:
"owns only per-field bindings" in two cells of Core 00 §5.1, and "now
acts as" in one paragraph of Appendix E.

Missed by the draft and not applied: seven citations in the hand-written
§F.2 of Appendix F, which is part E-8f above.

The first run of the script stopped on one of its own assertions, about
the blank line before Core 04 §14, before it wrote any file. One slice
was corrected and the script was run again.

Recorded in Appendix J:

- §J.1 has an "Adopt all five" paragraph that names E-8a, with the
  replaced sentences of REQ-01-309 quoted after it.
- §J.2 has the row "Late sections placed with their owners".
- The row "Heading numbers and section order" names the new row in its
  "Later records" cell, and its record pointer now says "that names
  E-9a". The row "Inspector connection closure, Units G and H" names the
  new row for the citation in REQ-03-258.

Exit checks, all met:

- Each of Core 00 to Core 04, Appendix D and Appendix E equals, byte for
  byte, the text rebuilt from its earlier state by a second route. Every
  line outside the changed ones is kept, so the moved text is identical.
- Every requirement and criterion identifier and every trailer line is
  unchanged in all five Core files.
- No heading of Core 00 to Core 04 below the title lacks a number, and
  none stands at a level that differs from its number.
- No acceptance criterion of Core 04 stands outside §9.
- `make lint-markdown` passes on 141 files with unchanged counts:
  requirements 1633, criteria 681, pairs 11649, findings 0.

## Adoption record for E-8f

Adopted on 2026-12-14 at the maintainer's "Adopt E-8f" and applied the
same day to the working tree; the change is not committed.

Applied as drafted: the seven rows of Appendix F §F.2 carry the proposed
wording of the E-8f table.

Recorded in Appendix J: an "Adopt E-8f" paragraph in §J.1, the row
"Appendix F citations of the former Core 01 §19" in §J.2, and a note in
the "Later records" cell of "Late sections placed with their owners".

Exit checks, all met:

- Appendix F differs from its earlier state in lines 56, 78, 85, 90, 92,
  93 and 94 only, all in the hand-written §F.2, and equals that state
  with the seven rewordings.
- No maintained document outside Appendix J and the handoff files cites
  Core 01 §19, in a pair or in a list. The check sets aside the "§19"
  that belongs to Core 02 in four of the rows.
- `make lint-markdown` passes on 141 files with unchanged counts:
  requirements 1633, criteria 681, pairs 11649, findings 0.

The first run of the script stopped before it wrote any file. Its own
leftover check counted Core 02's §19 as Core 01's. The check was
corrected and the script was run again.
