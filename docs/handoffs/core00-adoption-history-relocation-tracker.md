# Core 00 adoption-history relocation: amendment drafts

Status: every unit in this file is adopted and applied. Item H-3c was applied
in its corrected form, "H-3c, corrected" below; its first draft was wrong and
was never applied. Question Q-2 is open.

Unit H-3 was adopted on 2026-12-13 at the maintainer's "Adopt H-3", which
also answers Q-3 as drafted. "Adoption record for H-3" at the end says what
was applied and why H-3c was held.

The corrected item H-3c was adopted on 2026-12-13 at the maintainer's "Adopt
corrected H-3c". "Adoption record for the corrected H-3c" at the end says what
was applied.

Units H-1 and H-2 were adopted on 2026-12-13. The maintainer answered "Adopt
H-1, H-2" to the question "Adopt units H-1 and H-2 with Appendix J as the
destination?", which also answers Q-1. For those units this file stays as the
record of what was proposed; "Adoption record for H-1 and H-2" at the end says
where the adopted text lives and where it differs from the draft.

The drafts were written against commit
`0f44dc697d002641d347b4d64bcfe8a852c00df6`. Unless a section says otherwise,
every line number below is a line of
`docs/spec/00_document_set_status_and_precedence.md` (Core 00) at that commit,
before H-1 and H-2 were applied.

## Why

`docs/research/nlspec-spec.md` asks that a specification record the current
state of decisions and keep the history of how they were made in commit
messages, decision records or appendix notes. Core 00 §1 "Status" does the
opposite. Of its 1,086 lines (57% of the file), 908 are dated paragraphs that
quote an approval and list what it changed, and 105 are the adoption ledger
that indexes them. A sixteen-line adoption record also follows §10.

The history has already produced one contradiction. Line 5 calls Network Flow
"major-10/state-7" current, while the REQ-00-065 table (line 1175) and Core 04
"Complete incident portability security amendment" name major 11, adopted on
2026-12-04.

The drafts move the records out of Core 00 without changing their words, and
leave in §1 only statements about the present.

## Units

| Unit | What it does | Adopted lines it changes | Needs |
| --- | --- | --- | --- |
| H-1 Relocate the records | Creates `docs/spec/J_adoption_records.md` (Appendix J) and moves into it the 54 dated paragraphs of §1, the adoption ledger and the final section of Core 00. Adds one paragraph to §1 that says where records live and how they are cited. | Core 00 §1 (text removed, one paragraph added) and the final section (removed). No requirement, criterion, trailer or table of requirements. | None |
| H-2 Present-tense status preamble | Removes the stale opening sentence of §1 and moves two change notes of the preamble to Appendix J. | Core 00 §1, lines 5 to 9, 38 and 42 to 55. | H-1 |
| H-3 History inside two requirements | Three separately adoptable rewordings, H-3a to H-3c, in REQ-00-062 and REQ-00-065. | The text of REQ-00-062 and REQ-00-065. No identifier or trailer. | H-1 for H-3a; none for H-3b and H-3c |

Combinations that hold together:

- H-1 alone. Core 00 falls from 1,748 lines to about 730. The preamble keeps
  its stale sentence until H-2.
- H-1 with H-2. This is the recommended minimum: §1 then states only current
  facts.
- H-3b and H-3c can be adopted without H-1. Each replaces a pointer at a
  record with a pointer at the owner.

No unit changes behavior, a requirement or criterion identifier, a `Profiles`
or `Verified by` trailer, a `Claim` line, a typed contract, a generated
artifact, a document version, or any subsystem NLSpec.

## What stays and what moves in §1

| Lines | Opening words | Disposition |
| --- | --- | --- |
| 5 to 9 | "The current Network Flow major-10/state-7 declarations" | Removed by H-2. Stale; see "H-2". |
| 11 to 36 | "This document set is the authoritative normative core" through "It is derived from the exploratory design artifact" | Unchanged. |
| 38 | "This revision records behavior-affecting closure" | Moved to §J.1 by H-2. |
| 40 | "Contract-owner coverage for repeated families is complete" | Unchanged. |
| 42 to 55 | "The application cryptographic cutover in Core 04 §1.3" | Moved to §J.1 by H-2. |
| 57 | "Current-profile workbook-surface identity and registry closure" | Unchanged. |
| 59 to 72 | REQ-00-051 and REQ-00-062 | Unchanged by H-1 and H-2. H-3a and H-3b reword REQ-00-062. |
| 74 to 981 | 54 dated paragraphs, from "The maintainer's 2026-11-09 instruction to implement the Links remediation plan" to the 2026-12-13 "Adopt E-4 (Recommended)" paragraph | Moved to §J.1 by H-1, in the same order. |
| 983 to 1087 | "Adoption ledger" heading, its two introductory paragraphs and its 85 rows | Moved to §J.2 by H-1. |
| 1733 to 1748 | "Complete incident portability adoption (2026-11-05)" | Moved to §J.3 by H-1. |

The 54 dated paragraphs contain no **MUST**, **SHOULD** or **MAY**. Each one
reports an approval and names the requirements, criteria and documents that
the approval changed; the changed text itself is in those owners.

## H-1. Relocate the records

Adopted 2026-12-13 and applied.

### Appendix J

A new file, `docs/spec/J_adoption_records.md`, with this layout:

> # Appendix J: Adoption Records
>
> Appendix J is non-normative. It holds the record of each adoption decision
> for the Cartulary document set: what the maintainer adopted, on which date,
> and which later records amend it. Core 00 §1 says how a record is cited and
> what governs current status.
>
> The records were written in Core 00 and are kept here in their original
> words. In a record, a bare section number such as §4.2 names a section of
> Core 00.
>
> ## J.1 Records
>
> (the 54 dated paragraphs, in their Core 00 order)
>
> ## J.2 Adoption ledger
>
> This ledger lists the adoption records of this document set under the
> identifiers that other documents cite.
>
> The full text of every record dated on or before 2026-11-08 was removed
> from Core 00 §1 on 2026-11-09. It is retained in repository history, in
> Core 00 as of commit `8501d4449f17975aeac917f6c239a9104aa0f583`. Later
> records are in §J.1 or in the document the row names.
>
> (the ledger table, 85 rows)
>
> ## J.3 Complete incident portability adoption (2026-11-05)
>
> (the two paragraphs of the final section of Core 00)

Core 00 §1 already says "Appendices remain non-normative", so Appendix J needs
no new status rule. `biome.markdown.json` includes `docs/spec/*.md`, so the
file is linted. `tools/docs/spec-trace.mjs` loads Core 00 to Core 05, the
subsystem NLSpecs and Appendix F only, so it does not read Appendix J.

### Rewordings made by the move

The moved text is otherwise identical to Core 00. These are all the changes:

| Where | Current words | Words in Appendix J | Count |
| --- | --- | --- | --- |
| Ledger, "Scope adopted" cells | "paragraph of §1 above this ledger" | "paragraph of §J.1" | 54 rows |
| Ledger, Links remediation row | "the last paragraph of §1 above this ledger" | "the 2026-11-09 paragraph of §J.1" | 1 of those 54 |
| Ledger, Complete incident portability row | "The record is the final section of this document." | "The record is §J.3." | 1 row |
| Ledger, Linux reference profile row | "as summarised in §1 above" | "as summarised in Core 00 §1" under H-1 alone; "as summarised in §J.1" when H-2 is adopted | 1 row |
| Ledger introduction | "was removed from this section on 2026-11-09", "in this document as of commit" and "Later records are in this document" | "from Core 00 §1", "in Core 00 as of commit" and "Later records are in §J.1", as quoted under "Appendix J" above | 3 sentences |
| Ledger introduction | The four sentences on citation, what a record states, currency and what adoption establishes, and the sentence on executable consumption | Not carried over; see "The paragraph added to §1" | 5 sentences |

The Links remediation cell is already inexact in Core 00: its paragraph was
the last of §1 when the row was written, and 53 paragraphs now follow it.

### The paragraph added to §1

In place of the moved paragraphs and ledger, after the REQ-00-062 trailer:

> Appendix J holds the adoption records of this document set and of the
> adopted subsystem NLSpecs. A citation of "Core 00 §1.N", or of a Core 00
> adoption record by name, anywhere in the corpus identifies the Appendix J
> record with that identifier or name. A record states that the maintainer
> made the named adoption decision on that date. It does not state that the
> adopted revision is still current: each document's status header and the
> current-profile declarations in §4.2 govern current status. Adoption never
> establishes implementation conformance, release qualification, or
> deployment approval.

The second to fifth sentences are the ledger introduction's own (lines 986 to
992), with "the ledger row" changed to "the Appendix J record" and "or of a
Core 00 adoption record by name" added, because most rows are named and not
numbered.

One sentence of the ledger introduction is dropped and not replaced:
"Executable contracts, tests, generators, runtime admission, and release
evidence MUST NOT read, stat, hash, or otherwise consume this ledger or any
other Markdown." The same rule stays in §1 (lines 25 to 28), in REQ-00-065
(line 1181) and in the last paragraph of §4.2 (lines 1212 to 1214), which
names adoption records.

### Citations that keep resolving

Because §1 keeps the citation sentence, no citing document changes.

| Document | Records it cites |
| --- | --- |
| Core 01 | §1.2, §1.5 |
| Core 03 | §1.4 |
| Appendix D | §1.1 |
| `docs/design.md` | §1.1; "the Core 00 adoption ledger" |
| `docs/domain.md` | §1.2 |
| Extensions NLSpec | §1.3, §1.4, §1.5, §1.5.1 |
| Graph Projection NLSpec | §1.5.1, §1.7 |
| Network Flow NLSpec | §1.3, §1.4, §1.5.1 |
| Report Composition NLSpec | §1.2, §1.7 |
| Reporting NLSpec | §1.2, §1.7 |

Appendix E row `DQ-039` and the Appendix F rows for REQ-00-051 and REQ-00-062
cite "Core 00 §1" as the section that holds those statements. They stay
correct. Trackers under `docs/handoffs/` cite "Core 00 §1" 22 times as the
place a record was written; they are working files and are left as written.

## H-2. Present-tense status preamble

Adopted 2026-12-13 and applied.

**Lines 5 to 9 are removed.** Current text:

> The current Network Flow major-10/state-7 declarations and coordinated owner
> amendments are adopted under the complete incident portability instruction
> recorded below. Earlier adoption records, including major 8 in §1.3, remain
> historical evidence. Implementation evidence remains separate from adoption
> and specification-to-projection fidelity.

The first sentence is out of date: the REQ-00-065 table names contract major
11, and the ledger row "Closure follow-on Network Flow major 11" (2026-12-04)
records that adoption. The second sentence describes records, which the
paragraph added by H-1 covers. The third is covered by that paragraph
("Adoption never establishes implementation conformance…") and by lines 30 to
34 on projections. No record is written for the removal, because both
adoptions already have ledger rows.

**Line 38 is moved to §J.1**, ahead of the dated paragraphs. It begins "This
revision records behavior-affecting closure for deployment administration
entry" and lists what one revision closed. Line 36 already states that the
base profile and the extension-profile boundaries are closed.

**Lines 42 to 55 are moved to §J.1**, after line 38. The paragraph begins "The
application cryptographic cutover in Core 04 §1.3 is a subsequent
behavior-affecting source amendment". It is the record the ledger row "Linux
reference profile" (2026-11-25) cites as "summarised in §1 above". Core 04
§1.3 owns the facts it restates: the Ubuntu x86_64 reference target, that
Windows-native execution is not supported, and that engineering acceptance
does not establish formal CMVP applicability. Its remaining sentences say what
the amendment did not change (Reference Pack signed bytes and method identity,
subsystem owners, deployment approval); they describe the adoption and are not
rules of their own.

After H-1 and H-2, §1 holds: the authority and conformance-corpus statements,
the design-owner statement, the downstream-projection statement, the closure
statement, the contract-owner and Appendix E statement, the workbook-surface
owner statement, REQ-00-051, REQ-00-062, and the Appendix J paragraph.

## H-3. History inside two requirements

Adopted 2026-12-13. Items H-3a and H-3b are applied as drafted; item H-3c is
applied in its corrected form. Each
item changes the text of an adopted requirement. In Core 00 as amended by H-1
and H-2, the second
and third paragraphs of REQ-00-062 are lines 44 and 46, and the REQ-00-065
paragraph is line 152.

### H-3a. REQ-00-062, re-audit completion

In the second paragraph of REQ-00-062 (line 67 before the move), the first
sentence states the rule and stays:

> When a projections-specific NLSpec is adopted or substantively revised,
> projection-related Core sections, implementation trackers, provider
> descriptors, rebuild behavior, query behavior, and boundary guard tests MUST
> be re-audited before accepting new projection changes.

The two sentences after it report that one re-audit was done. They move to
§J.1 of Appendix J, after the two paragraphs that H-2 placed at its head:

> Graph Projection NLSpec 2.2.0 has completed that owner-level re-audit
> against Core 01's workbook projection provider and restore adapter
> contracts, Core 04's generation, serving-lease, journal, and
> reinitialization rules, the Graph implementation tracker, Network Flow
> producer, Reporting consumer, Recovery contribution, and positive boundary
> guards. GP4 machine projections and behavioral evidence remain downstream
> work and cannot be inferred from this owner adoption.

Core 04 AC-469, the criterion in the REQ-00-062 trailer, tests the rule and
does not mention the completed re-audit.

### H-3b. REQ-00-062, Graph Projection version

In the third paragraph of REQ-00-062 (line 69):

- Current: "Graph Projection NLSpec 2.2.0 owns the distinct catalog-resolved
  Graph restore participant and pure deterministic graph derivation."
- Proposed: "The adopted Graph Projection NLSpec owns the distinct
  catalog-resolved Graph restore participant and pure deterministic graph
  derivation."

`docs/graph_projection_nlspec.md` is at `document_version: 2.2.2`, and its
status paragraph says that version is "adopted/current under Core 00 §1.5.1
and §1.7". The first paragraph of REQ-00-062 already names the document
without a version. The alternative is to write 2.2.2, which keeps a second
place that must follow every Graph Projection adoption.

### H-3c. REQ-00-065, offline source-producer exception

Adopted with the unit but not applied. The draft in this section is wrong and
is kept as the record of what was proposed; "Why the draft is wrong" follows
it.

In the paragraph after the REQ-00-065 profile table (line 1181):

- Current: "The explicit offline upstream-data producer exception in the Entra
  v2 adoption applies."
- Proposed: "The offline source-producer exception stated in Reference Pack
  RP-REQ-145 applies."

The exception's words are in RP-REQ-145 of
`docs/reference-pack-subsystem-nlspec.md`: "Production source stages may parse
the pinned upstream Markdown; product tests and witnesses consume canonical
artifacts and JSON expectations without reading Markdown or live websites."
The Entra v2 adoption record is a single ledger cell; its full text left Core
00 on 2026-11-09. The requirement therefore points at a summary of a record
where it could point at the owner.

Why the draft is wrong. It was written from the ledger cell alone. The full
Entra v2 record, in Core 00 at commit
`8501d4449f17975aeac917f6c239a9104aa0f583`, states the exception for every
offline source producer:

> The Markdown prohibition protects specification independence. Offline source
> producers MAY acquire, hash and parse immutable upstream Markdown datasets
> explicitly admitted by a source profile. Such inputs are inert source data,
> never executable instructions or product requirements. Runtime, generators
> of product contracts, product tests, conformance and release witnesses MUST
> NOT consume Cartulary specification/adoption prose or upstream Markdown
> documents. Product verification consumes canonical artifacts and
> machine-readable expectations. Producer source acquisition, checking and
> assembly remain distinct from product verification. This clarification
> supersedes broader historical wording; it does not permit reading owner
> documents or silently substituting upstream sources.

RP-REQ-145 is the Entra producer's requirement and states the exception for
that producer alone. RP-REQ-274 states the matching prohibition for the VERIS
profile. Citing RP-REQ-145 from REQ-00-065 would narrow a Core 00 exception
that covers every source profile to one producer.

No adopted document states the general exception today. Outside repository
history it is in the one ledger cell and in `AGENTS.md`.

### H-3c, corrected. REQ-00-065 states the exception itself

Adopted 2026-12-13 and applied, with the two sentences as proposed. In the
paragraph after the REQ-00-065 profile table (line 152 of Core 00 as amended):

- Current: "The explicit offline upstream-data producer exception in the Entra
  v2 adoption applies."
- Proposed: "Offline source producers MAY acquire, hash and parse immutable
  upstream Markdown datasets explicitly admitted by a source profile. Such
  inputs are inert source data, never executable instructions or product
  requirements."

Both proposed sentences are the Entra v2 record's own words. The sentence
before them in REQ-00-065 already states the prohibition the record repeats:
"Tests, generators of product contracts, runtime metadata and release evidence
MUST NOT read, stat, hash or otherwise depend on Markdown."

Two statements of the record are not carried into the proposal:

- "Product verification consumes canonical artifacts and machine-readable
  expectations." RP-REQ-145 and RP-REQ-274 state this for their profiles.
- "It does not permit reading owner documents or silently substituting
  upstream sources." The words "immutable", "upstream" and "explicitly
  admitted by a source profile" exclude both. The alternative is to carry
  this sentence as a third sentence of the proposal.

## Left as it is

These are also history in Core 00, and no unit here touches them:

- §4.2, "The source artifact mixes current-state requirements with roadmap
  language", and §10 "Source-preservation note". They describe derivation from
  Appendix G, not adoption.
- REQ-00-065, "The Reference Pack major-4 row is the coordinated generic
  pre-production cutover amendment … 0.6.0 and 0.7.0 amend the 0.5.0 generic
  cutover" and "This requirement is current through the atomic Extensions
  companion adoption". They are candidates if H-3 is widened.
- The dated amendment sections that end Core 01, Core 02 and Core 04. They
  hold requirements, so removing their dates means folding each rule into its
  owner section. That is a different kind of change from a move.

## Questions for the maintainer

- **Q-1. Destination.** Answered on 2026-12-13: Appendix J, as drafted and
  recommended. The records stay
  in the document set, linted and searchable, and the move can be proved
  exact. The alternative follows the 2026-11-09 precedent: keep only the
  ledger and leave the paragraphs to repository history. That is smaller, but
  54 ledger cells would then name a commit in place of a paragraph.
- **Q-2. Owner row for committed-source provenance.** The final section of
  Core 00 says "Core 01 REQ-01-685 through REQ-01-689 own committed
  provenance, streamed bundle coordination, atomic publication and Recovery
  distinction" and allocates the rest to Network Flow, Extensions, Graph
  Projection, Reporting and Core 04. §5.1 has no row that names committed
  sources or those requirements, although Core 01, Core 03 §22 and Core 04
  all state rules for them. The gap exists today; H-1 makes it visible by
  moving the only Core 00 sentence on the allocation into a non-normative
  appendix. A §5.1 row would be a separate amendment and is not drafted here.
- **Q-3. H-3b wording.** Answered on 2026-12-13 by the adoption of H-3 as
  drafted: no version. The alternative was "Graph Projection NLSpec 2.2.2".

## Applying and checking

1. Create Appendix J from Core 00 at the commit being amended, apply the
   rewordings in "Rewordings made by the move", and delete the moved ranges
   from Core 00.
2. Add the §1 paragraph. Apply H-2 and the approved H-3 items.
3. Record the adoption as the first record written in Appendix J: one
   paragraph appended to §J.1 that quotes the approval, and one row appended
   to §J.2. From then on an adoption adds a paragraph to §J.1 and a row to
   §J.2, and Core 00 §1 gains nothing.

Exit checks:

- The text of §J.1, §J.2 and §J.3 equals the moved Core 00 ranges after the
  listed rewordings and nothing else, shown by a scripted comparison against
  the amended commit.
- `git grep -c "^The maintainer" docs/spec/00_document_set_status_and_precedence.md`
  reports no match (53 today: 52 paragraphs of §1 and the first line of the
  final section).
- Every identifier in "Citations that keep resolving" has a row in §J.2.
- `make lint-markdown` passes, checks one more file than before, and prints
  the same `spec-trace` line. With this draft file present the baseline at
  `0f44dc697` is 135 files and "requirements 1630 (block 1571, matrix 59);
  criteria 679 (AC 673, PC 6), Claim lines 679; pairs 11573; findings 0".

## Adoption record for H-1 and H-2

Adopted on 2026-12-13 at the maintainer's "Adopt H-1, H-2" and applied the
same day to the working tree; the change is not committed.

Where the adopted text lives:

- `docs/spec/J_adoption_records.md` is new, 1,075 lines. §J.1 holds the two
  preamble paragraphs of H-2, the 54 dated paragraphs, and the record of this
  adoption. §J.2 holds the ledger, 86 rows; the last row, "Adoption record
  relocation", is new. §J.3 holds the complete incident portability record.
- Core 00 is 701 lines, down from 1,748. §1 holds the statements listed at the
  end of "H-2" and the Appendix J paragraph, as drafted.

Where the adopted text differs from the draft:

- The second introductory paragraph of Appendix J reads "Records that predate
  this appendix were written in Core 00 and are kept here in their original
  words. In those records, a bare section number such as §4.2 names a section
  of Core 00." The draft said "The records were written in Core 00", which
  the record of this adoption, written in the appendix, would have made false.

Exit checks, all met:

- A line comparison against commit `0f44dc697`: all 883 non-blank lines of
  moved prose are in Appendix J, unaltered and in order. Of the 85 ledger
  rows, 29 are identical and 56 differ only by the listed rewordings. Core 00
  differs from the commit by removed lines and the one added paragraph.
- Core 00 has no line that starts "The maintainer".
- §J.2 has a row for each cited identifier: §1.1, §1.2, §1.3, §1.4, §1.5,
  §1.5.1 and §1.7.
- `make lint-markdown` passes on 136 files with the `spec-trace` line quoted
  above. Appendix F is unchanged.

Found during adoption and left as it is: the "External dependency" paragraph
of `docs/design.md` §1 names "the Core 00 adoption ledger" once and "the same
ledger" six times. The Core 00 §1 citation sentence still resolves the records
it means, but the ledger itself is now §J.2. `docs/design.md` is outside the
adopted units.

## Adoption record for H-3

Adopted on 2026-12-13 at the maintainer's "Adopt H-3" and applied the same
day to the working tree; the change is not committed.

Applied:

- H-3a. The second paragraph of Core 00 REQ-00-062 ends at "MUST be
  re-audited before accepting new projection changes." The two sentences on
  the completed re-audit are the third paragraph of Appendix J §J.1, in their
  original words.
- H-3b. The third paragraph of REQ-00-062 begins "The adopted Graph Projection
  NLSpec owns", as drafted.

Not applied:

- H-3c. Core 00 REQ-00-065 is unchanged. "Why the draft is wrong" under H-3c
  gives the reason, and "H-3c, corrected" is the replacement proposal.

Recorded in Appendix J as the "Adopt H-3" paragraph of §J.1 and the ledger row
"History sentences in REQ-00-062". Appendix J is 1,094 lines and §J.2 has 87
rows.

Exit checks, all met:

- Core 00 differs from its state after H-1 and H-2 in lines 44 and 46 only.
- Core 00 has no "Graph Projection NLSpec 2.2.0". No other maintained
  document stated either replaced wording.
- Appendix J gained 19 lines and lost none.
- `make lint-markdown` passes on 136 files with the `spec-trace` line quoted
  under "Applying and checking". Appendix F is unchanged.

## Adoption record for the corrected H-3c

Adopted on 2026-12-13 at the maintainer's "Adopt corrected H-3c" and applied
the same day to the working tree; the change is not committed.

Applied as proposed, with two sentences: in line 152 of Core 00, the paragraph
after the REQ-00-065 profile table states the offline source-producer
exception itself. The record's sentence on owner documents and substituted
sources was not carried.

Recorded in Appendix J as the "Adopt corrected H-3c" paragraph of §J.1 and the
ledger row "Offline source-producer exception in REQ-00-065". The "Later
records" cells of the rows "Entra reference pack v2" and "History sentences in
REQ-00-062" name that row. Appendix J is 1,112 lines and §J.2 has 88 rows.

Exit checks, all met:

- Core 00 differs from its state after H-3a and H-3b in line 152 only, and no
  longer contains "Entra v2 adoption".
- The replaced sentence entered Core 00 on 2026-11-07 with the Entra v2
  adoption, so that ledger row is the one it amends. No other maintained
  document cites the replaced sentence.
- `make lint-markdown` passes on 136 files with the `spec-trace` line quoted
  under "Applying and checking". Appendix F is unchanged.

Noticed and left as it is: Table 1-B of the Network Flow NLSpec pins Core 00
as `cartulary.core00.current.v1` with a SHA-256 that matches neither Core 00
nor `contracts/extensions/fragments/core00.recognition.json` as a file, at
commit `0f44dc697` or after these changes. What it digests was not traced.
