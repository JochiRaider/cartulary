# Core 01–04: present-tense and freestanding text

Status: every unit of this file is adopted and applied: P-1 to P-7 (P-7 in
form A), P-10, and the eight sweep units P-8a to P-8d and P-9a to P-9d. The
items each sweep lists as not drafted are still open, with Q-5, Q-9, Q-10,
Q-11 and Q-15.

P-1, P-2 and P-3 were adopted on 2026-12-13 at the maintainer's "Adopt P-1 to
P-3". "Adoption record for P-1, P-2 and P-3" at the end says what was applied.

P-5, P-6, P-8a and P-9a were adopted on 2026-12-13 at the maintainer's "Adopt
all four". "Adoption record for P-5, P-6, P-8a and P-9a" at the end says what
was applied.

P-8b, P-9b, P-8c and P-9c were adopted on 2026-12-13 at a second "Adopt all
four". "Adoption record for P-8b, P-9b, P-8c and P-9c" at the end says what
was applied.

P-8d and P-9d were adopted on 2026-12-13 at the maintainer's "Adopt both".
"Adoption record for P-8d and P-9d" at the end says what was applied.

This file continues the first finding of the 2026-12-13 review of Core 00–05
against `docs/research/nlspec-spec.md` ("Specs in Iterative Development"): the
main specification records current decisions, and development history belongs
in decision records. The Core 00 part of that finding is closed by
`docs/handoffs/core00-adoption-history-relocation-tracker.md`. This file
covers what is left of it in Core 01, Core 02, Core 03 and Core 04.

Line numbers are those of commit `0f44dc697d002641d347b4d64bcfe8a852c00df6`.
P-1, P-2 and P-3 moved the working tree away from them by the amounts below.
Other work adds to that: on 2026-12-13 another session inserted proposed
blocks (units RC-1 and RC-2) in Core 02 and Core 04, after commit line 2585
in Core 04. Find a site by its quoted text.

| Document | Lines of the commit | Now |
| --- | --- | --- |
| Core 01 | 91 to 495 | 1 lower |
| Core 01 | 500 to 7523 | 3 lower |
| Core 01 | 7526 to 14911 | 4 lower |
| Core 01 | 14916 to 15126 | 8 lower |
| Core 02, Core 03 | All that remain | Unchanged by these units |
| Core 04 | 1716 to 5941 | 5 lower, from these units |
| Core 04 | 5957 | 18 lower, from these units |

## Where each part of the finding goes

| Part of the finding | Unit |
| --- | --- |
| Core 00 §1 is an adoption log | Done: H-1, H-2 of the Core 00 file |
| Stale narration in Core 00 §1 | Done: H-2 of the Core 00 file |
| Dated amendment sections end Core 01, Core 02 and Core 04 | P-1, P-2 |
| History inside requirement bodies | P-3, P-5, P-6 |
| A contract defined only as a difference | P-4 |
| Proposed text in the normative body | P-7 |
| Requirements phrased as differences from a prior state | P-8, P-9 |

## Rules for a rewrite

Each unit applies these rules. They are the test for whether a sentence is
history or behavior.

1. A sentence that says what was decided, when, by whom, or what it replaced
   is a record. It moves to Appendix J §J.1 in its original words.
2. A rule that rejects an older representation is behavior and stays. It names
   the rejected representation, the boundary where rejection happens, and the
   error the caller observes. It does not say "cutover", "pre-production",
   "coordinated", "clean", "this amendment" or "this revision".
3. A sentence that says something "remains unchanged", "is not altered" or
   "retains its existing" value states no rule of its own. It is replaced by a
   citation of the requirement that owns the value, or it is deleted when the
   surrounding text does not need the citation. When no other statement holds
   the value, the sentence states the value.
4. An operator step for a one-time change is a record. A standing operator
   rule stays and is written as a rule.
5. Before a sentence is deleted, the owner statement that carries its rule is
   found and its scope compared. The unit names that statement. A rule with no
   other owner stays, reworded.
6. No requirement identifier, criterion identifier, `Profiles` line or
   `Verified by` line changes unless the unit says so.
7. A heading names its topic.

## Units

| Unit | What it does | Adopted lines it changes | State |
| --- | --- | --- | --- |
| P-1 | Names the trailing amendment sections for their topics and moves one paragraph of narration to Appendix J | 4 headings; 1 paragraph removed | Adopted 2026-12-13 |
| P-2 | Removes the Reference Pack paragraph repeated in three files and gives the Recovery generation paragraph a stable name | 3 sections removed; 1 heading added; REQ-01-689 and AC-657 re-pointed | Adopted 2026-12-13 |
| P-3 | Rewords nine history sentences inside requirement text | 9 sentences in Core 01, Core 03 and Core 04 | Adopted 2026-12-13 |
| P-4 | States `cartulary.migration_history_evidence.v2` in full | 1 paragraph of Core 01 REQ-01-657 replaced by 5 paragraphs and 2 tables; 1 sentence of REQ-01-661 reworded | Adopted 2026-12-13 |
| P-5 | Replaces the layout and bundle upgrade paragraph with its standing rules | 1 paragraph of Core 01 | Adopted 2026-12-13 |
| P-6 | Removes the removed-key passages of the feature registry | 4 passages and 1 table of Core 01 §7.4.1A | Adopted 2026-12-13 |
| P-7 | Adopts the long-lived proposed Reporting text | Form A: 2 labels removed, 1 block moved within Core 04, 2 words removed | Adopted 2026-12-13 in form A |
| P-8 | Sweep: rules that reject older representations | About 90 candidate lines | Inventory only |
| P-9 | Sweep: wording that describes a difference from a prior state | About 190 candidate lines | Inventory only |
| P-8a | The P-8 sweep of Core 02 | 14 sentences in 7 requirements | Adopted 2026-12-13 |
| P-9a | The P-9 sweep of Core 02 | 1 sentence; 1 more open | Adopted 2026-12-13 |
| P-8b | The P-8 sweep of Core 03 | 4 sentences in 4 requirements | Adopted 2026-12-13 |
| P-9b | The P-9 sweep of Core 03 | 20 clauses in 13 requirements; 3 more open | Adopted 2026-12-13 |
| P-8c | The P-8 sweep of Core 04 | 17 sentences of requirement text and 10 clauses in 9 criteria | Adopted 2026-12-13; Q-7 open |
| P-9c | The P-9 sweep of Core 04 | 13 clauses; 4 groups open | Adopted 2026-12-13 |
| P-8d | The P-8 sweep of Core 01 | 28 sentences and clauses in 25 requirements and sections; 1 paragraph removed | Adopted 2026-12-13 |
| P-9d | The P-9 sweep of Core 01 | 42 clauses in 30 requirements and sections; 1 sentence removed; 6 more open | Adopted 2026-12-13 |
| P-10 | Rewords the criteria that test a one-time change (Q-7) | 13 clauses in 9 criteria; 3 sentences in 3 Core 01 requirements | Adopted 2026-12-13; Q-11 open |

Core 01, Core 02 and Core 04 are being edited by other work, so a unit names
each site by requirement and quoted text, and is applied by matching that
text.

## P-1. Trailing sections named for their topics

Adopted 2026-12-13 and applied as drafted.

### Headings

| Where | Current | Proposed |
| --- | --- | --- |
| Core 01 line 14910 | `## 21. Complete incident portability and committed-source amendment` | `## 22. Committed sources and complete incident portability` |
| Core 04 line 5829 | `### Saved-graph cutover configuration boundary` | `### Extension profile configuration file references` |
| Core 04 line 5841 | `### Inspector remediation acceptance` | `### Entity discovery and inspector acceptance` |
| Core 04 line 5910 | `## Complete incident portability security amendment (2026-11-05)` | `## Complete incident transfer security` |

Core 01 has two sections numbered 21: this one and
`## 21. Coordinated Extensions Subsystem companion contracts` at line 14770.
The proposed number removes the duplicate. No prose in the maintained
documents cites either section by number.

The two "Generic Reference Pack coordinated amendment — 2026-11-08" headings
that P-1 does not list belong to P-2.

### Narration

Core 01 lines 14912–14914, the paragraph under the first heading, is removed:

> This coordinated amendment is adopted on 2026-11-05. It replaces the previous
> inline-only incident portability representation and live-workflow provenance
> requirements. Historical adoption and migration records remain historical.

It is appended to Appendix J §J.3, which is the record of that adoption and
does not yet say what was replaced. REQ-01-685 then follows the heading.

### Consequences

- Appendix F §F.4 prints each requirement's owner heading. `make
  lint-markdown` regenerates it, so the five rows of REQ-01-685 to REQ-01-689
  change their owner cell. No trailer or count changes.
- The body of `## Complete incident transfer security` keeps "The successor
  deployment" and "Predecessor schemas from before the incident-portability
  cutover". Those sentences belong to P-8.

## P-2. The repeated Reference Pack paragraph

Adopted 2026-12-13 and applied as drafted.

### What is removed

One paragraph of thirteen lines appears under the heading `## Generic
Reference Pack coordinated amendment — 2026-11-08` in three files, word for
word: Core 01 lines 15129–15142, Core 02 lines 3885–3898 and Core 04 lines
5942–5955. The heading and the paragraph are removed from all three.

The paragraph is already out of date. It names Reference Pack 0.5.0; the
Reference Pack NLSpec is at 0.7.0, and the Core 00 REQ-00-065 profile table
says 0.7.0.

Every rule in it has an owner elsewhere:

| Sentence of the paragraph | Owner statement |
| --- | --- |
| "Reference Pack 0.5.0 / profile major 4 governs the generic pack-contract v3 cutover." | Core 00 REQ-00-065 profile table, row `reference_pack`: major 4, NLSpec 0.7.0 |
| "Current immutable pack sets and reference catalogs are v3; incident-bundle outer version is 8." | Reference Pack NLSpec, opening summary ("immutable sets and reference catalogs v3"); Core 01 REQ-01-635 ("Only version `8` is admitted for import and export") |
| "Manifest v2, consumer item/results v3, lookup request v2 and descriptor consumption are owned by Reference Pack RP-REQ-275–283." | The requirements it names |
| "Incompatible packs, sets, pending operations, snapshots and recovery inputs fail before mutation or readiness. No reset, historical rewrite, automatic conversion or compatibility reader is authorized." | Reference Pack NLSpec, opening summary ("Incompatible retained state fails before reconciliation writes, worker admission or readiness. No historical rewrite, compatibility reader, implicit reset or conversion is permitted") and RP-REQ-283; for recovery inputs, Core 01 REQ-01-689 and the Recovery generation paragraph below |
| "Base registry content and algorithms remain unchanged under new release-bound manifests." | States no rule (rule 3). The NLSpec opening summary has the same sentence |
| "Source-specific correctness belongs to independently buildable producers; runtime owns trust, generic structure, references, resource bounds and lookups." | Reference Pack NLSpec, opening summary and RP-REQ-275 |
| "Authorization, offline TUF, exact-set provenance and the trusted wall-clock requirement remain unchanged." | States no rule (rule 3) |
| "Optional data remains advisory and its absence never blocks core capture." | Core 00 REQ-00-015 item 10; the Reference Pack NLSpec rule that framework and enrichment data MUST be advisory or reference-only; RP-AC-038 |

Checked for the draft: the NLSpec opening summary (lines 15–25), the titles
of RP-REQ-275 to RP-REQ-283, and the Core lines quoted. Checked before
applying: the full text of RP-REQ-275 and RP-REQ-283. RP-REQ-283 states the
fourth sentence almost word for word: "Incompatible packs, sets, operations,
snapshots and recovery artifacts fail before mutation/readiness" and "There
is no automatic conversion, compatibility reader or implicit reset." Not
read: the full text of RP-REQ-276 to RP-REQ-282, which the third sentence
names as owners and no removed rule depends on.

One copy of the paragraph is appended to Appendix J §J.1 as the text of the
2026-11-08 record, whose ledger row is "Generic reference packs and
independence".

### What stays, under a stable name

Core 04 line 5957 is the last paragraph of the removed section and the only
place that names the current Recovery generation,
`recovery.revision_history_order.v5`. It stays word for word under a new
heading:

`## Current Recovery generation`

Two adopted lines cite that paragraph by the dated heading and are re-pointed:

| Where | Current | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-689, lines 15116–15117 | "The current Recovery generation is the one named in Core 04 "Generic Reference Pack coordinated amendment — 2026-11-08"." | "The current Recovery generation is the one named in Core 04 "Current Recovery generation"." |
| Core 04 AC-657, lines 4655–4656 | "the current generation named in Core 04 "Generic Reference Pack coordinated amendment — 2026-11-08"" | "the current generation named in Core 04 "Current Recovery generation"" |

### Consequences

- Core 02 ends at REQ-02-232. Core 01 ends at REQ-01-689.
- No requirement or criterion sits inside the removed text, so no trailer and
  no Appendix F row changes.
- Three handoff files quote the dated heading as part of their own records.
  They are not edited.

## P-3. History sentences inside requirement text

Adopted 2026-12-13 and applied as drafted.

Each row is one sentence or one phrase. Nothing else in the requirement
changes.

| Where | Current | Proposed |
| --- | --- | --- |
| Core 01 REQ-01-690, lines 88–89 | "The following durable capability rules replace the unavailable implementation decisions formerly referenced by Core 00 REQ-00-070–075." | Removed. The requirement begins "Application assembly constructs concrete cross-owner adapters". |
| Core 01 lines 496–498 | "The workbench amendment explicitly admits the additive Base Profile `POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/locate` route under §3.3.4.3 within v1. It changes no existing request, response, schema ID, cursor format, or source-write contract." | "`POST /api/v1/incidents/{incident_id}/views/{view_schema_id}/locate` is a Base Profile route under §3.3.4.3 within v1." |
| Core 01 lines 7523–7525 | "no compatibility PATCH adapter is defined for these formerly unimplemented capabilities." | "no compatibility PATCH adapter is defined for these capabilities." |
| Core 01 line 12973 | "is the only analytical extension target kind admitted by this revision." | "is the only analytical extension target kind admitted." |
| Core 01 line 13566 | "This coordinated pre-production amendment retires `snapshot_reporting.snapshot_create_v2` and v3; only `snapshot_reporting.snapshot_create_v4` carries these semantics." | "`snapshot_reporting.snapshot_create_v2` and `snapshot_reporting.snapshot_create_v3` are retired Job kinds; only `snapshot_reporting.snapshot_create_v4` carries these semantics." |
| Core 03 line 759 | "This revision MUST NOT render inline coordination queue previews or fetch their counts on opening." | "Work MUST NOT render inline coordination queue previews or fetch their counts on opening." |
| Core 03 lines 2853–2854 | "This adopted amendment follows Core 00 §1.4 and the exact Core 01 REQ-01-474 resource contract." | "Core 01 REQ-01-474 owns the exact resource contract." |
| Core 04 REQ-04-157, lines 1709–1715 | "The prior `cartulary.perf.evidence_heavy.v1` fixture is retired; its ambiguous binary workload and optional stubbing cannot qualify v3. The `cartulary.perf.evidence_heavy.v2` fixture is also retired: its measured steps read only the 100 linked objects and one new upload, so its other 9,900 objects of 2,097,152 bytes (about 21 GB) added construction and restoration cost without exercising measured behaviour. v3 keeps every count, link and complete object; only the unread objects are smaller." | "`cartulary.perf.evidence_heavy.v1` and `cartulary.perf.evidence_heavy.v2` are not members of this closed set." |
| Core 04 line 4917 | "Versions `1` and `2` are unsupported after this cutover and MUST NOT activate" | "Versions `1` and `2` are unsupported and MUST NOT activate" |

Why each removal loses no rule:

- REQ-01-690. Core 00 REQ-00-070 to REQ-00-075 now name Core 01 §2.1 as the
  owner of implementation structure, so the sentence reports a completed
  replacement.
- Core 01 lines 496–498. "It changes no existing … contract" states no rule
  (rule 3).
- REQ-04-157. The requirement opens "MUST use the following closed
  performance fixtures", so a fixture it does not list cannot qualify. The
  proposed sentence keeps the exclusion explicit. The reasons for retiring v1
  and v2 are a record.

The two removed passages that carry reasons (REQ-01-690 and REQ-04-157) are
quoted in the unit's Appendix J §J.1 record.

Left for a decision, not drafted: Core 04 AC-516 begins "Every helper formerly
under Records test support has one source-derived semantic owner". Dropping
"formerly under Records test support" would widen the criterion to every
helper. See Q-3.

## P-4. `cartulary.migration_history_evidence.v2` stated in full

Adopted 2026-12-13 and applied as drafted, with one label corrected: the
reworded sentence below is in REQ-01-661, not REQ-01-657. Drafted on
2026-12-13.

Core 01 REQ-01-657 defines the schema as "the version 1 object with
`manifest.path` removed". No document under `docs/` lists the members of
version 1, so the contract cannot be rebuilt from the specification. The
typed projection
`contracts/database-migrations/migration-history-evidence.v2.schema.json`
is the only place that holds them.

**Source of this draft.** Names, types and constraints are taken from the
typed projection. Values, finding rules, ordering and command behavior are
taken from the producer,
`internal/modules/database_migrations/migrationevidence/evidence.go`, and
the command, `internal/app/operator/operator_migration_evidence.go`, as
they stand. That is the reverse of the normal direction: the specification
governs and these are its projections. Every row states what the code does
today and needs the maintainer's confirmation that it is also the intent.

### What is replaced

The third paragraph of REQ-01-657, from "The current migration-history
evidence schema is" to "MUST remain unchanged by the version 2 cutover.",
is replaced by the proposed text below. The first two sentences of that
paragraph report a change and would be quoted in Appendix J.

One sentence of REQ-01-661 is reworded. The draft named REQ-01-657 for it
in error; the quoted text was right and occurs once.

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-01-661 | "The migration-history evidence contract remains `cartulary.migration_history_evidence.v2`; the remediation contract remains `cartulary.migration_remediation_report.v1`." | "The migration-history evidence contract is `cartulary.migration_history_evidence.v2`; the remediation contract is `cartulary.migration_remediation_report.v1`." |

### Proposed text

<!-- P-4 proposed text begins -->

The migration-history evidence schema is
`cartulary.migration_history_evidence.v2`. An evidence document is one closed
JSON object with the members of Table 2.1A-A, and every object inside it is
closed. Producers and validators MUST NOT emit, accept, translate, or
advertise another version. Evidence MUST NOT contain an absolute path,
repository-relative manifest path, embedded filesystem root, working
directory, path-derived identifier, or other filesystem locator.
`manifest.migration_root` is an opaque logical identity copied from the
authored manifest; producers and consumers MUST NOT resolve, join, or
advertise it as a filesystem locator.

Evidence compares the authored migration-history manifest, the embedded
migration source and the migration ledger of the bound database. The
manifest carries a schema identifier, a migration root, an immutable-through
version and one entry for each migration version, with a filename and a
SHA-256. Evidence is a report: it authorizes no change to migration history,
and collecting it changes neither the database nor the source.

**Table 2.1A-A. Members of the evidence document**

| Object | Member | Presence | Type and constraint | Value |
| --- | --- | --- | --- | --- |
| Evidence | `schema_id` | Required | Constant | `cartulary.migration_history_evidence.v2` |
| Evidence | `collected_at` | Required | UTC timestamp ending in `Z` | The collection time: the caller's as-of time when one is given, otherwise the producer's current time |
| Evidence | `evidence_only` | Required | Constant `true` | States that the document is a report |
| Evidence | `rewrite_authorized` | Required | Constant `false` | States that the document authorizes no change to migration history |
| Evidence | `database_binding` | Required | Database binding object | The binding of the inspected database |
| Evidence | `manifest` | Required | Manifest object | A summary of the authored manifest |
| Evidence | `source_audit` | Required | Array of source audit objects | One object for each migration of the embedded source, in ascending version order |
| Evidence | `goose_ledger` | Required | Ledger object | The state of the database's migration ledger |
| Evidence | `findings` | Required | Array of finding objects | The findings of Table 2.1A-B, in the order stated after it |
| Database binding | `binding_kind` | Required | String matching `^[a-z][a-z0-9_]*$` | The configured database storage binding kind, without surrounding whitespace |
| Database binding | `service_ref` | Optional | String matching `^[A-Za-z0-9._:@+-]+$` | The configured service reference, without surrounding whitespace; absent when the configuration gives none |
| Manifest | `schema_id` | Required | String matching `^[A-Za-z0-9._-]+$` | The manifest's schema identifier |
| Manifest | `sha256` | Required | 64 lowercase hexadecimal characters | SHA-256 of the manifest's bytes |
| Manifest | `migration_root` | Required | Constant `db/migrations` | The manifest's migration root |
| Manifest | `immutable_through_version` | Required | Integer, minimum 0 | The manifest's immutable-through version; 0 protects no version |
| Manifest | `expected_min_version`, `expected_max_version` | Required | Integers, minimum 0 | The lowest and the highest version among the manifest's entries; both 0 when it has no entry |
| Manifest | `expected_version_count` | Required | Integer, minimum 0 | The number of manifest entries |
| Source audit | `version` | Required | Integer, minimum 1 | The migration's version |
| Source audit | `filename` | Required | String matching `^[0-9]{5}_[a-z0-9]+(?:_[a-z0-9]+)*\.sql$` | The migration's filename |
| Source audit | `sha256` | Required | 64 lowercase hexadecimal characters | SHA-256 of the migration file's bytes |
| Source audit | `has_goose_up`, `has_goose_down` | Required | Booleans | Whether the file has an Up marker and a Down marker |
| Source audit | `phase_shaped_name` | Required | Boolean | True when the filename without `.sql` has a segment, bounded by `_` or an end of the name, that is `phase` followed by one or more digits |
| Source audit | `immutability_class` | Required | `protected` or `current` | `protected` when the immutable-through version is above 0 and the version is at or below it; otherwise `current` |
| Source audit | `manifest_filename`, `manifest_sha256` | Optional; present together | As `filename` and `sha256` | The filename and SHA-256 of the manifest entry for the same version; absent when the manifest has no such entry |
| Source audit | `manifest_hash_matches` | Required | Boolean | True only when the manifest has an entry for the version and its SHA-256 equals `sha256` |
| Ledger | `metadata_present` | Required | Boolean | Whether the database has the ledger table `public.goose_db_version` |
| Ledger | `row_count` | Required | Integer, minimum 0 | The number of ledger rows; 0 when `metadata_present` is false |
| Ledger | `latest_effective_states` | Required | Null when `metadata_present` is false; otherwise an array of state objects | One object for each version in the ledger, taken from the row with the highest ledger `id` for that version, in ascending version order |
| Ledger | `current_effective_applied_version` | Required | Integer, minimum 0 | The highest version whose state is applied; 0 when there is none or `metadata_present` is false |
| State | `version` | Required | Integer | A ledger version |
| State | `is_applied` | Required | Boolean | Whether that row marks the version applied |
| State | `tstamp` | Required | UTC timestamp ending in `Z` | That row's timestamp |
| Finding | `severity` | Required | `blocking`, `warning` or `info` | As Table 2.1A-B |
| Finding | `reason_code` | Required | One of the sixteen codes named in and after Table 2.1A-B | As Table 2.1A-B |
| Finding | `version` | Optional | Integer, minimum 1 | The version the finding concerns; absent where Table 2.1A-B says none |
| Finding | `filename` | Optional | As `filename` of a source audit object | The filename the finding concerns; absent where Table 2.1A-B says none |
| Finding | `detail` | Required | 1 to 1,024 characters, with no `/` and no `\` | Explanatory text; its wording is not specified |

**Table 2.1A-B. Findings**

| Reason code | Severity | Raised when | `version` | `filename` |
| --- | --- | --- | --- | --- |
| `manifest_schema_unsupported` | blocking | The manifest's schema identifier is not `cartulary.migration_history_manifest.v1` | None | None |
| `manifest_duplicate_version` | blocking | A manifest entry repeats the version of an earlier entry; one finding for each such entry | That version | That entry's filename |
| `manifest_version_gap` | blocking | The distinct manifest versions, in ascending order, are not 1, 2, 3 and so on; one finding, for the first version in that order that breaks the sequence | That version | The filename of the first entry with that version |
| `source_version_not_in_manifest` | blocking | A source migration's version has no manifest entry | The migration's version | The migration's filename |
| `manifest_filename_mismatch` | blocking | The manifest entry for a source migration's version has a different filename | The migration's version | The migration's filename |
| `manifest_hash_mismatch` | blocking | The manifest entry for a source migration's version has the same filename and a different SHA-256 | The migration's version | The migration's filename |
| `future_phase_shaped_filename` | warning | A source migration above the immutable-through version has a phase-shaped name | The migration's version | The migration's filename |
| `manifest_version_not_in_source` | blocking | A manifest entry's version is not in the source | The entry's version | The entry's filename |
| `migration_metadata_missing` | blocking | `metadata_present` is false | None | None |
| `db_version_not_in_manifest` | blocking | A ledger version other than 0 has no manifest entry | That version | None |
| `db_applied_version_gap` | blocking | A version from 1 to `current_effective_applied_version` has no state, or a state that is not applied; one finding, for the lowest such version | That version | None |
| `protected_boundary_applied` | info | The immutable-through version is above 0 and `current_effective_applied_version` is at or above it | The immutable-through version | None |

For one source migration at most one of `source_version_not_in_manifest`,
`manifest_filename_mismatch` and `manifest_hash_mismatch` is raised. The
closed reason-code set also holds `source_filename_invalid`,
`source_duplicate_version`, `source_marker_missing` and `source_version_gap`.
Source construction rejects those four conditions before evidence is
collected, so no evidence document carries them. `findings` is ordered by
ascending `version`, with a finding that has no version first; then by
ascending `reason_code`; then by ascending `filename`, with a finding that
has no filename first.

No evidence document is produced when the database binding fails its
constraints; when the manifest is absent, unreadable, not exactly one JSON
object of the manifest's closed shape, or holds a schema identifier,
migration root, filename or SHA-256 that fails the constraints of Table
2.1A-A; when the source fails inspection; or when the ledger cannot be read.

The logical Operator command `operator migration-evidence capture` collects
evidence through the runtime database binding and closes the database
resources it opened. On success it writes exactly one evidence object
followed by one LF to standard output and exits `0`. When no evidence
document is produced it writes nothing to standard output and exits `1`.
Invalid arguments exit `2` before any database access. Standard error
carries no configuration value, driver text, filesystem path or writer
error text.

<!-- P-4 proposed text ends -->

### Disposition of the current paragraph

| Current sentence | Disposition |
| --- | --- |
| "The current migration-history evidence schema is `cartulary.migration_history_evidence.v2`." | Kept, without "current" |
| "Version 2 is the version 1 object with `manifest.path` removed and no replacement locator." | Record; replaced by Table 2.1A-A |
| "Current producers and validators MUST NOT emit, accept, translate, or advertise version 1." | Kept as "another version" |
| "Evidence MUST NOT contain an absolute path, … or other filesystem locator." | Kept word for word |
| "The existing `manifest.migration_root` member remains an opaque logical identity …" | Kept, without "existing" and "remains" |
| "The logical Operator command, … MUST remain unchanged by the version 2 cutover." | Replaced by the last proposed paragraph; one item is not drafted |

### Confirm these before approving

- **Four reason codes are never raised (Q-13).** The projection's closed set
  has sixteen codes. The producer raises twelve. The other four name
  conditions that source construction rejects first.
- **The command is named here for the first time (Q-14).** No document
  under `docs/spec` names `operator migration-evidence capture` today. The
  exit statuses 0, 1 and 2 are the code's.
- **"Authorization boundary" is not drafted.** The current sentence lists
  it. The code shows no check beyond reading the deployment configuration
  and opening the database, so the draft has nothing to state.
- **Command defaults are not drafted.** The code defaults the manifest path
  to `tools/migration_history_manifest.json` and accepts an optional source
  configuration path.
- **The manifest has no specification.** `cartulary.migration_history_manifest.v1`
  is not described under `docs/spec`. The draft states only what the
  evidence needs from it.
- **`has_goose_up` and `has_goose_down` are always true.** Source
  construction rejects a file without both markers.
- **`protected` and `protected_boundary_applied` cannot occur today.**
  REQ-01-690 sets the immutable boundary to 0.
- **`source_audit` order is inferred.** The inspection treats its first and
  last entries as the lowest and highest version.
- **A state's `version` has no minimum.** The ledger's version 0 row is
  reported.

## P-5. Layout and bundle representations

Adopted 2026-12-13 and applied as drafted. The two open points of the first
draft are settled below. Q-6 is answered by the adoption: no new rule.

Core 01 lines 478–494, the paragraph "Layout/bundle coordinated-upgrade
exception.", is a runbook for one change. It sits after the trailer of
REQ-01-021, which requires a new major version root for a breaking route
change. Core 04 AC-506 calls the paragraph "the narrow REQ-01-021 exception":
it admits one breaking change inside v1.

### Proposed paragraph

> Layout and bundle representations. The v1 routes accept only REQ-01-143's
> closed layout.v2 representation and REQ-01-635's bundle version 8. This is
> the one departure from REQ-01-021 admitted within v1, and it authorizes no
> other breaking v1 route change. A request, stored layout or import in
> another representation fails as those two requirements state. There is no
> automatic conversion of data in another representation, silent default or
> reset, compatibility alias, dual decoder or in-place downgrade. Retaining
> state in another representation requires a separately adopted migration
> contract. Released schemas, historical baselines, archives, completed jobs
> and receipts are immutable.

### Disposition of each current sentence

| Current sentence | Disposition |
| --- | --- |
| "REQ-01-143's closed layout.v2 representation and REQ-01-635's bundle version 8 are the sole current accepted representations." | Kept |
| "Retirement of layout.v1 requests/storage reads and bundle version 3 import is an intentional coordinated pre-production break on the existing routes, extending the earlier layout.v2 response transition." | Record. Its standing part, that this departs from REQ-01-021, is the second proposed sentence |
| "It requires a matched server/client replacement and a reviewed breaking OpenAPI disposition; it is not an additive compatibility claim." | Record. See "Settled", item 1 |
| "Retire incompatible sessions, pending attempts and queued legacy imports at cutover;" | Record: operator step of the one-time change. See "Settled", item 1 |
| "an already admitted asynchronous import may finish with the safe unsupported-version failure before source preparation." | Removed as restated. See "Settled", item 2 |
| "Validate the replacement against disposable fresh state." | Record |
| "There is no automatic legacy-data conversion, silent default/reset, compatibility alias, dual decoder or in-place downgrade." | Kept, without "legacy" |
| "A need to retain incompatible live state requires a separately adopted migration contract before cutover." | Kept as a standing rule |
| "Released schemas, historical baselines, archives, completed jobs and receipts remain immutable." | Kept |
| "Roll back this owner amendment and its complete server/client build together with matching compatible state, never by downgrading newly admitted state in place." | Record. The standing part, no in-place downgrade, is in a kept sentence |
| "This narrow exception does not authorize other breaking v1 route changes." | Kept, in the second proposed sentence |

### Settled

1. The matched replacement. The phrase appears in this paragraph and in
   AC-506 ("Matched client/server cutover retires incompatible attempts and
   jobs") and nowhere else in Core 00–04. What that clause of AC-506 can
   observe is stated by the owners. REQ-01-143: a layout of another version
   "MUST fail explicitly", and a stored one "MUST fail safely when read,
   selected at startup, duplicated or updated". REQ-01-635: every bundle
   version other than 8 fails before source preparation with
   `unsupported_bundle_version`. The draft therefore moves the sentence to
   the record and leaves AC-506 as it is. Whether "server and client are
   replaced together" should be a standing deployment rule is Q-6.
2. The import admitted earlier. REQ-01-635 fixes the failure and its boundary
   for every import, and AC-506 already holds the criterion text: "An already
   admitted asynchronous legacy job terminates safely with no source
   preparation." The sentence restates both.

### Found while settling these

REQ-01-635 also says "The coordinated cutover MUST reject retained legacy
jobs and historical bundle artifacts during preflight before schema
mutation." This paragraph and AC-506 say a job admitted earlier runs and
terminates safely. Those are two outcomes for one job, rejected at preflight
or run to a safe failure, and the text does not say which applies when. P-5
does not touch that sentence. It is a site of the Core 01 sweep, where it
will be listed as a gap for the owner.

## P-6. Removed keys of the feature registry

Adopted 2026-12-13 and applied in form B: the passages are removed, and
Appendix J keeps them. The open point is settled under "Open point".

### Why nothing is lost

The registry is stated as closed, and a criterion tests that:

- REQ-01-617: "A current-profile implementation MUST NOT emit a feature group
  whose key is not declared by the exhaustive registry in §7.4.1A", with one
  exception for optional surfaces that are not implemented.
- REQ-01-710: "Every feature key has exactly one row in the §7.4.1A key
  table".
- Core 04 AC-619: "Every feature key emitted for every surface has exactly
  one row in the Core 01 §7.4.1A key table".

A removed key is a key the registry does not declare, and so is an alias for
one. Both prohibitions in the passages are already stated. No criterion and
no other document cites the removed-key table.

### What is removed

All five pieces are text of Core 01 §7.4.1A that follows the trailer of
REQ-01-710 and belongs to no requirement.

| Lines | Text | Why |
| --- | --- | --- |
| 6440–6446 | "Removing `assessment.support_refs.manage` and `evidence.refs.manage` and adding `create_related.assessment` is an adopted correction within `cartulary.view.assessments.v1`, not a schema-identity change. … Implementations MUST NOT emit aliases for either removed feature." | Record. The prohibition is REQ-01-617's |
| 6448–6449 | "The registry adopted on 2026-12-02 removed the keys below. Implementations MUST NOT emit any of them or an alias for one." | Record. The prohibition is REQ-01-617's |
| 6451–6460 | The table "Removed keys / Reason", eight rows | Record |
| 6462–6466 | "These removals, the added keys, and the removal of the `party_text_unavailable` disabled condition are a correction within each existing `view_schema_id`, not a schema-identity change. Field membership, field meaning, writeability, and every route contract are unchanged, and the removed record-patch keys never had a distinct route action." | Record. States no rule (rule 3) |
| 6468 | "This preserves the Core 03 rule that preseeded links remain editable context and do not satisfy minimum create signals." | Record. Open point |

The paragraph before them stays: "For `create_related.assessment`, submission
MUST use the existing assessment view-row create route and MUST re-evaluate
incident membership and role at that route."

The five pieces are quoted in full in the unit's Appendix J §J.1 record, and
the ledger row "Inspector connection amendments" (2026-12-02) names the unit
in its "Later records" cell.

### Open point

What "This" refers to in the last sentence is not clear where it stands. It
may belong to the `create_related.assessment` paragraph. The draft removes
it with the rest. The alternative keeps it beside that paragraph as a
citation of the Core 03 requirement that owns the rule; that requirement
begins "From a selected row, the analyst MUST be able to create each related
record that Core 01 §7.4.1A declares", and whether it states the rule the
sentence names has not been compared.

Settled before applying. Core 03 REQ-03-256 states the rule in full: "those
preseeded references MUST remain editable context and MUST NOT by themselves
satisfy the target surface's minimum create signal." Core 01 Table 7.4.1A-S
states it again for each `create_related` key. The sentence was removed with
the rest.

### Form A, if the list is wanted

Keep a table of the keys under "The keys in this table are not members of
the registry", without dates and without the account of the correction. The
reason column sometimes names the binding that covers the behavior now
(`details.update`, the `surface_pivot.*` keys, `relationships.open_record`).
Those bindings are rows of the key table, which form B relies on alone.

## P-7. Proposed text in the normative body

Adopted in form A on 2026-12-13 and applied as drafted. The recommendation changed
while drafting: adopt the two blocks where they are (form A). The earlier
recommendation, to move them to a handoff draft, was made before the facts
below were read.

### What was found

- Two blocks entered the Core as proposed text in commit `4fe7d1a76`
  (2026-10-16): Core 03 `**REQ-03-287b — proposed coordinated Reporting
  companion**`, and Core 04 `### Reporting job-progress workload — proposed
  coordinated companion`.
- **The adoption they waited on took place.** The §1.2 row of Appendix J
  §J.2 records "Incident hard cutover and coordinated Reporting adoption"
  on 2026-10-28, with "the reviewed incident amendments in Core 00 through
  Core 04". No record names REQ-03-287b or the workload.
- **Another companion's header was declared spent.** The Core 01 paragraph
  that P-8d moved to Appendix J said of the Core 01 Reporting companion:
  "The former proposal header is not a pending adoption gate."
- **Adopted text depends on both blocks.** The table of Core 04 REQ-04-158
  has the rows `perf.reporting_snapshot.visible_with_cancel.v1` and
  `perf.reporting_render.visible_with_cancel.v1`, for AC-030 and AC-046.
  Their start events are `Create snapshot` and `Render internal report`.
  Only REQ-03-287b defines those controls, and only the proposed Core 04
  block states the workload. That block opens "The two Reporting predicates
  above", yet it sits 4,100 lines below them under `## Reference Pack
  configuration revision 2`.
- **The surface is built and measured.** `apps/web/src/reporting/` holds the
  panel and its controller, and
  `apps/web/e2e/measurement/reporting-progress.spec.ts` runs the workload.
- **The checker leaves both out.** `tools/docs/spec-trace` skips a
  declaration marked "proposed", and Appendix F has no row for REQ-03-287b.

### Form A, recommended: adopt in place

| Document | Current | Proposed |
| --- | --- | --- |
| Core 03 | "**REQ-03-287b — proposed coordinated Reporting companion**" | "**REQ-03-287b**" |
| Core 03 REQ-03-287b | "Existing server role, profile and incident authorization applies, including to closed incidents." | "Server role, profile and incident authorization applies, including to closed incidents." |
| Core 04 workload | "Use the existing `cartulary.perf.large_grid.v1` population and seed," | "Use the `cartulary.perf.large_grid.v1` population and seed," |

The Core 04 block moves into REQ-04-158:

- The heading `### Reporting job-progress workload — proposed coordinated
  companion` is removed. No other workload of REQ-04-158 has a heading.
- Its four paragraphs, from "The two Reporting predicates above" to "change
  the backend cancellation/commit rules.", move word for word, but for the
  one rewording above. They go immediately before the paragraph that begins
  "The Evidence verification contract carries the ordered criterion IDs",
  which is the first paragraph after the table. "Above" is then true.
- `## Reference Pack configuration revision 2` then holds only its own
  three paragraphs.

Consequences of form A:

- The checker counts one more requirement, and `make lint-markdown` adds a
  row for REQ-03-287b to Appendix F.
- The `Profiles` and `Verified by` lines of REQ-03-287b do not change.
- Appendix J gains a record and a ledger row that say no earlier record
  named the two blocks.
- `docs/design.md` §16.5 is not changed by this unit (Q-15).

### Form B: move both blocks to a handoff draft

Both blocks move word for word to a new
`docs/handoffs/reporting-job-control-companion-tracker.md`, and the Core
keeps nothing of them. Not recommended: the two adopted REQ-04-158 rows
would name controls and a workload that no adopted text defines, and a
built surface would have no requirement.

### Form C: leave both as they are

The label stays, and the checker goes on leaving REQ-03-287b out.

### Not part of this unit

The two blockquotes in Core 01 that begin "Proposed, not adopted: unit
HI-1". They belong to work in progress elsewhere and are days old.

## P-8. Sweep: rules that reject older representations

Rule 2 applies. The behavior stays; the account of the change goes.

Candidate lines, by wording. A line can match more than one pattern, and a
match is a candidate, not a finding.

| Wording | Core 01 | Core 02 | Core 03 | Core 04 |
| --- | --- | --- | --- | --- |
| "cutover" | 16 | 7 | 0 | 11 |
| "legacy" | 21 | 7 | 0 | 8 |
| "pre-production" or "pre-release" | 12 | 11 | 0 | 0 |
| "predecessor" or "successor", outside cursor and draft rules | 2 | 0 | 0 | 5 |

Examples read for this plan:

- Core 01 lines 14873–14876: "The prior terminal-success schema is
  unsupported in current bindings. This cutover does not alter the public
  result-summary member set".
- Core 01 lines 9225–9229: "No automatic reset, data deletion, old readiness
  reader, converter or administrative "mark healthy" bypass is introduced.
  Previously initialized databases needing retained-data continuity require
  separately authorized operational treatment".
- Core 04 lines 5928–5939, under the section P-1 renames: "The successor
  deployment uses fresh-state initialization", "Predecessor schemas from
  before the incident-portability cutover belong to the v4 lineage".
- Core 02 line 3619: "This is a pre-production hard cutover."

Method: one batch per Core file. Each candidate is read in its paragraph and
placed in one of three classes: behavior already in present tense (no
change), behavior to reword under rule 2, or record. Each reworded rule is
checked for a named error and boundary; a rule that has neither is listed as
a gap and not invented.

## P-9. Sweep: wording that describes a difference

Rule 3 applies.

| Wording | Core 01 | Core 02 | Core 03 | Core 04 |
| --- | --- | --- | --- | --- |
| "retains its existing", "retain their existing" and the same with "current" | 6 | 0 | 8 | 5 |
| "unchanged" | 69 | 20 | 23 | 60 |

Most uses of "unchanged" describe behavior ("a rejected write leaves the row
unchanged") and stay. The candidates are the ones that describe the
specification ("Other current-profile bindings remain unchanged").

The site named in the review is Core 01 REQ-01-686, lines 15017–15044. It
has six such phrases:

- "retain their existing 64 MiB per-participant and aggregate control limits"
- "Existing resource ceilings are not raised."
- "sealed in the existing operation-scoped staged-object owner"
- "through the existing janitor lifecycle"
- "omission uses the existing default extracted-byte ceiling"
- "Upload metadata retains the 64 MiB control ceiling."

Each is settled by naming the requirement that owns the limit or the
lifecycle. Those owners have not been located yet.

Method: as P-8, one batch per file, after P-8 for that file so the two do
not edit the same paragraph twice.

## P-8a. The P-8 sweep of Core 02

Adopted 2026-12-13 and applied as drafted. Twenty-five paragraphs of Core 02 use the wording P-8 lists. Each
was read. Thirteen hold a sentence to reword, REQ-02-254 adds a fourteenth
site, four stay as they are, and eight are false matches.

Each rewording keeps the rule and its obligations and drops the account of
the change. No "requires reset" obligation is removed.

"Pre-production" is not narration by itself: Core 01 §2.1A declares "The
current project is pre-production" and makes a change of DDL lineage
reset-only. The rewordings do not depend on that declaration and leave it as
the one place that states it.

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-02-074 | "Historical pre-cutover identities require an explicit reset and must never be silently rekeyed or merged." | "Stored identities that this normalization did not produce require an explicit reset and must never be silently rekeyed or merged." |
| REQ-02-260, Observation history | "Pre-production history lacking this complete shape requires reset; there is no legacy missing-tombstone or partial-value reader." | "History lacking this complete shape requires reset; there is no missing-tombstone or partial-value reader." |
| REQ-02-260, interval history | "Pre-production interval history lacking this shape requires reset; no missing-member defaults or compatibility reader remain." | "Interval history lacking this shape requires reset; no missing-member default or compatibility reader exists." |
| REQ-02-143b | "The coordinated pre-release cutover rejects retired derivation and export-model representations without assigning guessed historical bindings or retaining a legacy reader." | "Retired derivation and export-model representations are rejected; no guessed historical binding is assigned and no reader for them exists." |
| REQ-02-265, Indicator values | "This hard cut has no partial-history compatibility reader." | "No partial-history compatibility reader exists." |
| REQ-02-265, artifact snapshots | "The current pre-production profile rejects retired flattened v1 snapshots; it MUST NOT invent missing parent/child facts or retain a legacy snapshot reader." | "The current profile rejects flattened v1 snapshots; it MUST NOT invent missing parent/child facts or retain a reader for them." |
| REQ-02-265, Party | "The pre-production cutover MUST reject incompatible Party state before migration or source mutation; rollback requires a matching application/data backup or fresh initialization." | "Incompatible Party state MUST be rejected before migration or source mutation; rollback requires a matching application/data backup or fresh initialization." |
| REQ-02-265, Mention history | "Existing pre-production partial Mention history must be discarded and regenerated from reset state; no alias, inferred default, migration or compatibility reader is admitted." | "Partial Mention history must be discarded and regenerated from reset state; no alias, inferred default, migration or compatibility reader is admitted." |
| REQ-02-265, preserved identifiers | "Existing pre-production partial/composite preserved-identifier history requires reset; no inferred physical identity, fallback, backfill or compatibility reader is admitted." | "Partial or composite preserved-identifier history requires reset; no inferred physical identity, fallback, backfill or compatibility reader is admitted." |
| REQ-02-265, Alias history | "The pre-production cutover rejects old partial or composite Alias history and requires reset; it MUST NOT infer physical IDs, fill fields, reinterpret old shapes, or retain a compatibility reader." | "Partial or composite Alias history is rejected and requires reset; the implementation MUST NOT infer physical IDs, fill fields, reinterpret other shapes, or retain a compatibility reader." |
| REQ-02-265, association facts | "A pre-production database containing such rows MUST be reset at the boundary migration rather than upgraded through historical-shape inference." | "A database containing such rows MUST be reset rather than upgraded through historical-shape inference." |
| REQ-02-266 | "The retired `timeline:` grammar is not a valid current Timeline value. Because this is a pre-production hard cutover, the implementation MUST provide no alias, migration, backfill, translation, dual read, or dual write; a database containing the retired grammar MUST be destructively reset before current code is deployed." | "The `timeline:` grammar is not a valid Timeline value. The implementation MUST provide no alias, migration, backfill, translation, dual read, or dual write for it; a database containing that grammar MUST be destructively reset before current code is deployed." |
| REQ-02-269 | "This is a pre-production hard cutover. A database or retained Incident Bundle containing an earlier Links history shape or tag-target grammar MUST be discarded and regenerated from reset state. The implementation MUST NOT add a migration, history rewrite, alias, fallback, inferred default, dual reader, dual writer, forwarding shim, compatibility mode, or bundle-version translation for the retired values." | "A database or retained Incident Bundle containing another Links history shape or tag-target grammar MUST be discarded and regenerated from reset state. The implementation MUST NOT add a migration, history rewrite, alias, fallback, inferred default, dual reader, dual writer, forwarding shim, compatibility mode, or bundle-version translation for such values." |
| REQ-02-254 | "Historical incident lifecycle and incident metadata migration boundaries are retired in the current production DDL rebaseline." and, at the end, "This requirement repairs the historical-boundary behavior only and does not standardize a physical table, index, file, or privilege topology." | The first sentence is removed. The last reads "This requirement does not standardize a physical table, index, file, or privilege topology." |

Two of these drop a detail on purpose. REQ-02-265, association facts, loses
"at the boundary migration", which names a one-time event. REQ-02-254 loses
its first sentence, a report that earlier boundaries were retired; the rule
that follows it is complete and is the model for the others, because it
names the lineage, the boundary, the report schema, the reason code and the
remediation hint.

### Stay as they are

- REQ-02-134: "MAY accept legacy `artifact_type='hypothesis'` only through
  migration or import pathways that normalize the row". A present-tense
  permission; "legacy" names the value.
- REQ-02-247: "No migration may manufacture … from legacy rows."
- REQ-02-265: the list ending "dynamic SQL, or legacy fallback", and "The
  retired v1 shape is not an active registry binding".
- REQ-02-254: "Alternate labels, legacy aliases, unknown non-null values, and
  case variants MUST fail".

### Gaps, listed and not filled

- None of the nine "requires reset" or "must be discarded" sentences says
  what the system returns when it meets such history. REQ-02-265 has a
  general rule, "A mismatch MUST fail with the canonical invalid-snapshot
  error". Whether that is the answer for each owner's history is the owner's
  to say.
- REQ-02-265, Party: "MUST be rejected before migration or source mutation"
  names no component and no error. "Rollback" there means returning to an
  earlier application, which the same document elsewhere uses for a
  Revisions rollback.
- REQ-02-074: the proposed wording names the rejected identities by what
  produced them. The current text names them only by time.

## P-9a. The P-9 sweep of Core 02

Adopted 2026-12-13 and applied as drafted. Fifty-one lines of Core 02 use the wording P-9 lists, with "no
longer", "retired" and "does not change" added. Each was read. Eight are
sites of P-8a. Of the other 43, one is reworded, one is open, and 41 stay.

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-02-273 | "Merge-time repointing under REQ-02-170 is not a fresh addition. Replay of an exact committed request is unchanged." | "Merge-time repointing under REQ-02-170 is not a fresh addition. Exact replay of a committed request is not a fresh addition." |

The current sentence says replay is "unchanged" without saying from what.
The rule it follows applies to "a fresh link addition", so the proposal says
why replay is outside it, in the words of the sentence before.

Open, not drafted: REQ-02-169, "Existing invalid-link error causes and
source-owned public admission mappings remain unchanged." It states no rule
of its own (rule 3). It should cite the requirement that lists those error
causes, and that requirement has not been located.

The 41 that stay are of three kinds:

- Behavior: "MUST leave authoritative persisted state unchanged", "a write
  that leaves `status` unchanged", "the survivor `record_id` MUST remain
  unchanged", and the definitions of `retired`, `cleared` and `canceled`.
- Ownership in present tense: "remain owned by Core 01", "remain separate
  derived/link records", "MUST remain separate".
- Limits of a rule's scope: "These rules define Reporting-facing source
  facts only and do not change live workbook sorting or editing", "This rule
  does not change source-owned non-row relationship/collection absence
  semantics".

## P-8b. The P-8 sweep of Core 03

Adopted 2026-12-13 and applied as drafted. Core 03 has no "cutover", "legacy" or
"pre-production". Two searches found its other history wording: 194
sentences matched the wording of P-8 and P-9 widened with "prior", "older",
"earlier", "replaces", "still" and "continues to", and 64 matched a second
list ("additive", "introduced", "adopted", "this decision", a date). Every
one was read. Almost all describe behavior at run time ("an older response",
"the prior row") and stay.

A row quotes the sentence, or for a long sentence the clause that changes.

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-03-066 | "Conflict token v2 and every unsealed or authentication-master-derived format are unsupported after v3 adoption." | "Conflict token v2 and every unsealed or authentication-master-derived format are unsupported." |
| REQ-03-218 | "This Timeline decision does not change another surface's outer navigation policy." | "This requirement's Timeline rules do not set another surface's outer navigation policy." |
| REQ-03-256 | "REQ-03-100 and REQ-03-299 govern suspension, concealment and retirement; no persistent draft archive is introduced." | "REQ-03-100 and REQ-03-299 govern suspension, concealment and retirement; no persistent draft archive exists." |
| REQ-03-306 | "These changes are additive to `cartulary.view.indicators.v1` and `cartulary.view.timeline.v2`; they do not change either `view_schema_id`." | "These bindings are part of `cartulary.view.indicators.v1` and `cartulary.view.timeline.v2` under those `view_schema_id` values." |

- REQ-03-066 keeps its rule. The sentence before it names what the caller
  observes: an unsupported-version token gets "the same authorized
  invalid-token response".
- REQ-03-306: "These changes" are the feature bindings the same paragraph
  lists. The proposal names them and drops the account of a change to the
  two view schemas.

Not drafted:

- "Companion adoption is recorded by human owner review." opens Core 03 §21.
  The same sentence is in Core 01 §21 and Core 04 §13, and Core 00 does not
  state it. It is one fact in three places with no owner (Q-9).
- REQ-03-287b is the proposed block that P-7 decides.

## P-9b. The P-9 sweep of Core 03

Adopted 2026-12-13 and applied as drafted. Twenty clauses in 13 requirements say that
something "existing" still holds. Each proposal says what holds, in present
tense, and names the owner where one was found. None adds or removes an
obligation.

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-03-292 | "Located, outside-query, unavailable, failure, and superseded outcomes follow REQ-03-314 unchanged." | "Located, outside-query, unavailable, failure, and superseded outcomes follow REQ-03-314." |
| REQ-03-292 | "Existing source-owner validation, conflict classes, specialized workflow policy, and REQ-03-299/100 security lifetimes continue to apply." | "Source-owner validation, conflict classes, specialized workflow policy, and REQ-03-299/100 security lifetimes apply." |
| REQ-03-292 | "Existing exact-replay and acknowledged read-recovery rules continue to apply." | "The exact-replay and acknowledged read-recovery rules of this requirement apply." |
| REQ-03-295 | "Existing retained authoring, query admission, saved-view replacement and authority transitions remain in force." | "Retained authoring, query admission, saved-view replacement and authority transitions apply as their owners state." |
| REQ-03-299 | "permission or incident-access loss clears protected rows and follows the existing access-loss path." | "permission or incident-access loss clears protected rows and follows this requirement's access-loss rules." |
| REQ-03-299 | "Pending work follows its existing owner lifetime;" | "Pending work follows its owner's lifetime;" |
| REQ-03-311 | "Coordination source models and legal transitions remain unchanged." | "This requirement does not define Coordination source models or legal transitions." |
| REQ-03-311 | "Recovery retains its existing owner catalog, admission and ordering;" | "This requirement does not define Recovery's owner catalog, admission or ordering;" |
| REQ-03-285 | "admitted History actions retain their existing independent owner lifetime." | "admitted History actions keep their independent owner lifetime." |
| REQ-03-147 | "Explicit CSV remains supported." | "Explicit CSV is supported." |
| REQ-03-147 | "A nonempty draft retains its existing Escape behavior." | "In a nonempty draft, Escape follows REQ-03-300." |
| REQ-03-149 | "Existing exact receipt replay still precedes fresh provenance admission;" | "Exact receipt replay precedes fresh provenance admission;" |
| REQ-03-309 | "Profile-specific mapping, approval, preview, receipt and handoff requirements continue to apply." | "Profile-specific mapping, approval, preview, receipt and handoff requirements apply." |
| REQ-03-157 | "existing authorization, claim, cancellation and uncertain-write recovery rules continue to apply." | "the authorization, claim, cancellation and uncertain-write recovery rules apply." |
| REQ-03-218 | "Existing correction-action access via `Alt+ArrowDown` MUST remain available from the primary editor" | "Correction-action access via `Alt+ArrowDown` MUST be available from the primary editor" |
| REQ-03-222 | "Every unresolved cell conflict and committed result remains available through existing recovery owners." | "Every unresolved cell conflict and committed result remains available through its recovery owner." |
| REQ-03-222 | "correction/new actions use existing new-request rules." | "correction/new actions are new logical actions under REQ-03-301." |
| REQ-03-222 | "Editors and nested controls retain their existing keys;" | "Editors and nested controls keep their own keys;" |
| REQ-03-256 | "Uncertain creation replay retains its existing immutable attempt and transaction identity under the ordinary create contract." | "Uncertain creation replay reuses its immutable attempt and transaction identity under the ordinary create contract." |
| REQ-03-326 | "Inline Evidence creation in the Evidence grid is unchanged and sends no anchor." | "Inline Evidence creation in the Evidence grid sends no anchor." |

Owners named by a proposal, each read:

- REQ-03-300 states "`Escape` MUST cancel the draft and return focus to the
  same semantic cell anchor."
- REQ-03-301 states "A new identifier MUST be created only for a new logical
  action or for the explicit `client_txn_conflict` recovery".
- REQ-03-299 itself holds the access-loss rules ("return to the incident
  directory", "require explicit incident reentry"), and REQ-03-292 itself
  holds the replay rules ("uncertain recovery reuses the same captured
  request, and acknowledged recovery performs reads only").

Not drafted, because the owner was not found:

- REQ-03-287a: "MUST apply the existing lifecycle and conflict behavior".
  The sentence does not say whose.
- REQ-03-222: "Ordinary stationary clicks retain their existing
  row-inspection behavior." REQ-03-300 covers the click that edits a cell;
  the statement that a click inspects its row was not located.
- REQ-03-235: "then the existing empty-grid fallback". No other sentence of
  Core 03 uses the term, so the fallback has no definition under that name.

Stay as they are, by the three kinds P-9a lists: behavior ("leaves layout
unchanged", "treat omitted cells … as unchanged", "MUST still record one
owner"), ownership ("remain owned by Core 01 REQ-01-655", "Core 01 §18A
continues to own"), and limits of scope ("do not change the WebSocket v1
JSON message shapes below", "does not alter ordinary editor-to-cell …
rules in REQ-03-218/300").

## P-8c. The P-8 sweep of Core 04

Adopted 2026-12-13 and applied as drafted. Core 04 is larger and was not read as completely as
Core 03. The same two searches matched 301 and 143 sentences. Read: the 50
of the first group that use "cutover", "legacy", "retired", "removed",
"former", "predecessor" or "successor"; the 122 that use "unchanged",
"existing", "continues to" or "remains"; and 90 of the second search. Not
read: 129 sentences that match only "prior", "older", "earlier", "new",
"replaces" or "still", a group that held no finding in Core 03; and 53 of
the second search set aside by pattern as run-time uses ("incident
closure", "no longer visible", "an adopted NLSpec").

### Requirement text

| Requirement or section | Current | Proposed |
| --- | --- | --- |
| REQ-04-164 | "There is no password conversion, legacy reader, dual writer or automatic deployment upgrade." | "There is no password conversion, reader for another format, dual writer or automatic deployment upgrade." |
| REQ-04-113 | "Unknown fields, removed Graph completion, malformed identities, noncanonical bytes and inconsistent tuples are invalid." | "Unknown fields, any Graph completion field, malformed identities, noncanonical bytes and inconsistent tuples are invalid." |
| REQ-04-113 | "This format cutover changes the codec-registry digest; an older control/backup/verification pair does not become current merely because other physical storage formats are unchanged." | "A control/backup/verification pair bound to another codec-registry digest is not current, even when its other physical storage formats match." |
| REQ-04-158 | "The three Reference Pack predicates replace the generic `perf.job_progress.visible_with_cancel.v1` identity; historical generic evidence does not qualify them." | "`perf.job_progress.visible_with_cancel.v1` is not one of the three Reference Pack predicates; evidence recorded under it does not qualify them." |
| REQ-04-158 | "The workload and predicate identities are unchanged; the retired single-criterion contract shape is not a current reader input." | "The single-criterion contract shape is not a reader input." |
| REQ-04-158 | "The four responsive.v2 predicates replace their visible_with_cancel.v1 predecessors without aliases or historical evidence conversion." | "The visible_with_cancel.v1 predicates are not current; the four responsive.v2 predicates carry no alias for them, and evidence recorded under them is not converted." |
| REQ-04-158 | "The former unspecialized v1 identity is retired; evidence for it does not establish this workload." | "The unspecialized v1 identity is not current; evidence for it does not establish this workload." |
| REQ-04-158 | "These exact predicates retire the ambiguous `perf.presence_delta.rendered.v1` identity;" | "`perf.presence_delta.rendered.v1` is not a current identity;" |
| REQ-04-158 | "Retired `perf.timeline_paste_20x5.v1` evidence is not v2 evidence." | "`perf.timeline_paste_20x5.v1` evidence is not v2 evidence." |
| REQ-04-158 | "This revised action/stop contract retires `perf.evidence_inspector.metadata_shell.v1`; old observations cannot be relabeled." | "`perf.evidence_inspector.metadata_shell.v1` is not a current identity; observations recorded under it cannot be relabeled." |
| REQ-04-158 | "These exact workload identities retire the ambiguous `perf.view_change.first_useful_viewport.v1` and `perf.view_change.stable_viewport.v1` identities. Historical observations cannot be relabeled." | "`perf.view_change.first_useful_viewport.v1` and `perf.view_change.stable_viewport.v1` are not current identities. Observations recorded under them cannot be relabeled." |
| REQ-04-073 | "The former `CARTULARY_POSTGRES_<REF>_DSN` input is retired and MUST NOT provide a fallback, alias, or warning-period value." | "`CARTULARY_POSTGRES_<REF>_DSN` is not an input and MUST NOT provide a fallback, alias, or warning-period value." |
| Complete incident transfer security | "The successor deployment uses fresh-state initialization and current-state reopening only." | "A deployment uses fresh-state initialization and current-state reopening only." |
| Complete incident transfer security | "No automatic reset, conversion, backfill, legacy reader or in-place downgrade is supplied." | "No automatic reset, conversion, backfill, reader for another format or in-place downgrade is supplied." |
| Complete incident transfer security | "Predecessor schemas from before the incident-portability cutover belong to the v4 lineage, which the Core 01 §2.1A lineage gate rejects before any DDL or migration-ledger mutation." | "The Core 01 §2.1A lineage gate rejects a v4-lineage schema before any DDL or migration-ledger mutation." |
| Current Recovery generation | "A predecessor catalog digest is rejected during immutable transfer preflight, before restore-target mutation." | "A catalog digest of another generation is rejected during immutable transfer preflight, before restore-target mutation." |
| Current Recovery generation | "The unchanged outer Recovery codecs do not authorize predecessor Reference Pack state." | "Matching outer Recovery codecs do not authorize Reference Pack state of another generation." |

- REQ-04-158 has eight of these. Each says an older workload identity was
  retired by a change. The rule in each is that the identity is not current
  and that evidence recorded under it proves nothing; the proposals keep
  that and nothing else. The clause "The workload and predicate identities
  are unchanged" is dropped: it reports that a change renamed nothing.
- REQ-04-113, Graph completion: the current text names a field only as
  "removed". No other sentence of Core 00, 01 or 04 names it, so the
  proposal cannot give its key. An unknown field is already invalid.
- REQ-04-113, codec registry: the proposal keeps the rule and drops "This
  format cutover changes the codec-registry digest", a report.
- "Complete incident transfer security": the third proposal drops "from before the incident-portability
  cutover". Core 01 §2.1A defines the lineages.

### Acceptance criteria

| Criterion | Current | Proposed |
| --- | --- | --- |
| AC-150 | "rejects every occurrence of the removed `view_schema_id` query field with" | "rejects every occurrence of a `view_schema_id` query field with" |
| AC-272 | "Retired `reference_pack_state_conflict` and Reference Pack `signature_mismatch` aliases are never emitted." | "The `reference_pack_state_conflict` and Reference Pack `signature_mismatch` aliases are never emitted." |
| AC-304 | "`task.completed_at` remains governed by task lifecycle semantics after the timestamp contract binding is added:" | "`task.completed_at` is governed by task lifecycle semantics under the timestamp contract binding:" |
| AC-470 | "without accepting descriptor v2 or the removed `source_authorities` member" | "without accepting descriptor v2 or a `source_authorities` member" |
| AC-480B | "stored empty/null/legacy/invalid layouts fail without data, timestamp, version or preference writes" | "stored empty, null or invalid layouts and stored layouts in another representation fail without data, timestamp, version or preference writes" |
| AC-506 | "An already admitted asynchronous legacy job terminates safely with no source preparation." | "An already admitted asynchronous job for another bundle version terminates safely with no source preparation." |
| AC-506 | "Matched client/server cutover retires incompatible attempts and jobs; immutable historical schemas, baselines, artifacts and receipts remain unchanged." | "Released schemas, historical baselines, artifacts and receipts are immutable." |
| AC-550 | "no retired `timeline:` fixture, import translation, alias, backfill, dual reader, or dual writer is accepted" | "no `timeline:` fixture, import translation, alias, backfill, dual reader, or dual writer is accepted" |
| AC-557 | "Pre-cutover databases and retained bundles are discarded and regenerated;" | "A database or retained Incident Bundle containing another Links history shape or tag-target grammar is discarded and regenerated;" |
| AC-619 | "No removed key and no alias for one is emitted." | "No alias for a key is emitted." |

- AC-619 follows from P-6, and the P-6 draft missed it. P-6 removed the
  table of removed keys, so "No removed key" now refers to a list the
  specification does not hold. The first sentence of AC-619 already
  requires every emitted key to have a row in the key table.
- AC-506 was left unchanged by P-5. The second proposal removes "Matched
  client/server cutover retires incompatible attempts and jobs", a one-time
  step that P-5 treated as a record, and states the rest in the words of the
  P-5 paragraph. REQ-01-635's two outcomes for a job admitted earlier are
  still open.
- AC-557 uses the words REQ-02-269 has since P-8a.

### Not drafted

- **Criteria that test a one-time change (Q-7).** AC-533 ("After the
  old-writer drain gate …", "malformed legacy upgrade"), AC-559 and AC-561
  ("A clean install and valid upgrade create and deterministically
  backfill"), AC-562 ("The replay cutover removes exactly …") and AC-565
  ("proves unchanged public shapes … across the catalog cutover"). "Check
  for Q-7" at the end says what the current migration line shows for each.
- AC-552: "The former Store mutation facade, concrete provider constructors,
  redundant owner aliases, stale boundary sentinel, compatibility paths, and
  orphaned tests are absent". It names things by their history; a present
  wording needs the current boundary rule it stands for.
- AC-599: "The evidence version 2 cutover preserves …". It goes with P-4.
- AC-516: "Every helper formerly under Records test support" (Q-3).
- AC-151A: "legacy unfiltered cursors … match REQ-01-144A". Core 01 does not
  use that term; REQ-01-144A was not read.
- Core 04 §13 opens with "This section is active through the atomic
  adoption of the Extensions NLSpec and all companion owners." and
  "Companion adoption is recorded by human owner review." (Q-9).

Stay as they are: "legacy fallbacks are forbidden" (REQ-04-163),
"compatibility alias, or forwarding path" lists, "Previously persisted safe
digests MUST NOT be rewritten, backfilled, or re-keyed", and "Historical
journal rows require their matching release". Each is a rule in present
tense.

## P-9c. The P-9 sweep of Core 04

Adopted 2026-12-13 and applied as drafted. Thirteen clauses, reworded as in P-9b.

| Requirement or criterion | Current | Proposed |
| --- | --- | --- |
| REQ-04-023 | "Unauthorized common job reads or cancel requests continue to use the common job visibility contract in Core 01 §3.3.9.1." | "Unauthorized common job reads or cancel requests use the common job visibility contract in Core 01 §3.3.9.1." |
| REQ-04-046b | "Source serialization continues to follow Reporting's closed headmatter contract." | "Source serialization follows Reporting's closed headmatter contract." |
| REQ-04-113 | "Loss of Recovery's exclusive target lease remains an owner-specific indeterminate mutation outcome:" | "Loss of Recovery's exclusive target lease is an owner-specific indeterminate mutation outcome:" |
| REQ-04-113 | "and retains the existing Recovery error mapping." | "and uses Recovery's error mapping." |
| REQ-04-113 | "The safe administrative-audit summary remains unchanged and exposes none of these private digests or source values." | "The safe administrative-audit summary exposes none of these private digests or source values." |
| REQ-04-158 | "Other owners' progress/cancellation predicates remain unchanged;" | "This contract does not define other owners' progress/cancellation predicates;" |
| REQ-04-163 | "Ed25519 under the unchanged adopted pack method and trust rules" | "Ed25519 under the adopted pack method and trust rules" |
| REQ-04-167 | "Application configuration parsing and purpose credential interpretation remain with their existing owners." | "The package does not own application configuration parsing or purpose credential interpretation." |
| REQ-04-167 | "Windows startup automation and automatic historical-state reset remain excluded." | "Windows startup automation and automatic historical-state reset are excluded." |
| AC-307 | "invalidated-state failures continue to use the `release_state_conflict` family" | "invalidated-state failures use the `release_state_conflict` family" |
| AC-534 | "Recovery's exclusive target-lease loss retains its existing Recovery error mapping and does not use either application failure token." | "Recovery's exclusive target-lease loss uses Recovery's error mapping and does not use either application failure token." |
| AC-580 | "and retains its existing non-disclosing route error" | "and returns the route's non-disclosing error" |
| AC-657 | "Existing capture, conflict, queue, saved-view and authorization criteria continue to apply." | "The capture, conflict, queue, saved-view and authorization criteria apply." |

Not drafted, because the owner was not found:

- REQ-04-113: "Existing top-level operation, attempt, backup,
  consistency-point and `target_binding_digests` members retain their
  meanings." and "Admission-record fields are otherwise unchanged." The
  statement that defines the admission record was not located.
- REQ-04-153 and REQ-04-176 point at each other. REQ-04-153 says
  "`cmd/migrate` and Recovery commands MUST retain their existing safe
  configuration-failure exit families." REQ-04-176 says "Its exit statuses
  do not change, and REQ-04-153 keeps its configuration-failure exit
  families." Neither states the families, and AC-666 tests "an unchanged
  exit status".
- REQ-04-144: "A proven indeterminate commit retains its existing fatal
  token." REQ-04-146 says such commits "use the same idempotent fatal
  lifecycle"; the token is not named.
- **Criteria that say a thing "remains unchanged" (Q-7).** AC-553 ("public
  snapshot, export-model, release, route, authorization, and generated
  contracts remain unchanged"), AC-559 ("Existing routes, operation IDs,
  request and success shapes … remain exact"), AC-568 ("Exact current
  Network Flow default and temporal identities remain unchanged."), AC-596
  ("Source-write, record-family, extension and authorization boundaries
  remain unchanged.") and AC-480B ("Saved-view authority and revocation
  remain unchanged."). Each compares with a state the specification does
  not hold, so none can be tested from the specification alone.

Stay as they are: behavior ("leaves `updated_at` unchanged", "leave active
selection unchanged", "remain separate mention rows"), ownership ("remains
governed by REQ-04-113"), and limits of scope ("This does not change
deployment configuration syntax or file resolution.", "does not change its
filesystem artifact limits").

## P-8d. The P-8 sweep of Core 01

Adopted 2026-12-13 and applied as drafted. Core 01 is the largest file and was read as Core 04
was. The two searches matched 436 and 35 sentences. Read: the 107 of the
first group that use "cutover", "legacy", "pre-production", "retired",
"removed", "introduced", "predecessor" or a compatibility noun; the 154
that use "unchanged", "existing", "continues to" or "remains"; and all 35
of the second search. Not read: 175 sentences that match only "prior",
"older", "earlier", "new", "replaces" or "still".

A row quotes the sentence, or for a long sentence the clause that changes.
A section number in the first column means text that no requirement block
holds.

| Requirement or section | Current | Proposed |
| --- | --- | --- |
| REQ-01-677 | "Historical SHA1/Argon2 records and clients are unsupported after the fresh-deployment cutover; no algorithm negotiation is introduced." | "SHA1/Argon2 records and clients are unsupported; no algorithm negotiation exists." |
| REQ-01-052A | "The `/api/v1` namespace and mutation/replay contracts remain unchanged; no legacy response adapter is defined." | "This representation does not define the `/api/v1` namespace or the mutation/replay contracts; no adapter to another response representation is defined." |
| REQ-01-665 | "The delete-only preparation method is not a compatibility surface and MUST be removed when this contract is implemented; no forwarding method or dual port is permitted." | "No delete-only preparation method, forwarding method or dual port is permitted." |
| REQ-01-132b | "Pre-cutover databases without complete issued-version history require reset;" | "A database without complete issued-version history requires reset;" |
| REQ-01-143 | "an absent, null, empty, legacy or invalid stored layout MUST fail safely" | "an absent, null, empty or invalid stored layout, or one in another representation, MUST fail safely" |
| REQ-01-166b | "These are clean pre-production admission limits, without legacy request readers." | "These are admission limits; no reader for another request shape exists." |
| §3.3.6.2 | "The retired `reference_pack_state_conflict` and Reference Pack `signature_mismatch` aliases are invalid in profile major 2." | "The `reference_pack_state_conflict` and Reference Pack `signature_mismatch` aliases are invalid in profile major 2." |
| REQ-01-241 | "Old/unprefixed cursors reject before decryption; there is no legacy reader." | "Cursors without the `pc2.` prefix reject before decryption; no reader for them exists." |
| REQ-01-554a | "Offset cursors are retired and MUST fail with `invalid_cursor_token`;" | "Offset cursors MUST fail with `invalid_cursor_token`;" |
| REQ-01-312 | "No additional persisted clear marker or pair-state enum is introduced." | "No additional persisted clear marker or pair-state enum exists." |
| REQ-01-675 | "Successful paging and existing valid cursor formats are unchanged. This coordinated correction defines no legacy error mode; POST source-admission errors and view-query error families are unchanged." | "This requirement does not define successful paging, valid cursor formats, POST source-admission errors or view-query error families, and defines no other error mode." |
| REQ-01-622 | "MUST NOT serialize the removed `source_authorities` member" | "MUST NOT serialize a `source_authorities` member" |
| §10.2 | "Incompatible history requires the coordinated pre-production cutover." | "Incompatible history requires reset." |
| §10.4 | "Template `@1`–`@3` and manifest v1/v2 are retired without aliases or reconstruction." | "Template `@1`–`@3` and manifest v1/v2 are unsupported, with no alias or reconstruction." |
| §10.4 | "Incompatible retained history is rejected before mutation under the coordinated clean cutover." | "Incompatible retained history is rejected before mutation." |
| §10.5 | "advance to version `5`; their version `1`–`4` tuples and authored profile schemas v1/v2 are unsupported under the coordinated clean cutover." | "are at version `5`; their version `1`–`4` tuples and authored profile schemas v1/v2 are unsupported." |
| REQ-01-572 | "Versions 1 and 2 of the prior object-store snapshot and version 1 of the private manifest and summary are retired and MUST NOT be admitted as restore input." | "Versions 1 and 2 of the object-store snapshot and version 1 of the private manifest and summary MUST NOT be admitted as restore input." |
| REQ-01-648 | "No automatic reset, data deletion, old readiness reader, converter or administrative “mark healthy” bypass is introduced." | "No automatic reset, data deletion, reader for another readiness format, converter or administrative “mark healthy” bypass exists." |
| REQ-01-663 | "for the retired `timeline:` grammar. A pre-cutover pre-production bundle is unsupported and MUST NOT be normalized into current history." | "for the `timeline:` grammar. A bundle that carries that grammar is unsupported and MUST NOT be normalized into current history." |
| REQ-01-635 | "Legacy version 3 archives fail before source preparation, target mutation or publication; no version-3 schema binding, reverse layout conversion or compatibility codec remains in the active catalog." | "Version 3 archives fail before source preparation, target mutation or publication; no version-3 schema binding, reverse layout conversion or compatibility codec is in the active catalog." |
| REQ-01-635 | "Historical released schemas and archives remain unchanged as evidence, not acceptance paths." | "Released schemas and archives of other versions are evidence, not acceptance paths." |
| REQ-01-635 | "No legacy Job codec, automatic job rewrite, or compatibility bundle reader is admitted." | "No Job codec for another version, automatic job rewrite, or compatibility bundle reader is admitted." |
| REQ-01-636 | "Retired numeric versions have no compatibility reader," | "Other numeric versions have no compatibility reader," |
| REQ-01-701 | "pre-production history without the required provenance must be recreated." | "history without the required provenance must be recreated." |
| REQ-01-659 | "The current pre-production profile defines database reset as the only remediation; it defines no backfill," | "Database reset is the only remediation; the profile defines no backfill," |
| §17.4 | "`pack_version_required` is retired without an alias." | "`pack_version_required` is not emitted and has no alias." |
| REQ-01-481 | "Retired `verification_result` and `signer_key_id` members are invalid." | "`verification_result` and `signer_key_id` members are invalid." |
| REQ-01-634 | "The prior terminal-success schema is unsupported in current bindings. This cutover does not alter the public result-summary member set, current cancellation semantics, or the separate live v1/v2 route-scoped idempotency identity contracts." | "A terminal-success schema of another version is unsupported in current bindings. These rules do not define the public result-summary member set, cancellation semantics, or the separate live v1/v2 route-scoped idempotency identity contracts." |

- REQ-01-665 turns an instruction to remove a method into a rule that the
  method is not permitted.
- REQ-01-241 names the rejected cursors by what they lack. The current
  "Old/unprefixed" names them by age; the sentence before gives the prefix,
  "`pc2.` authenticated as framing data".
- §10.2 follows Core 02 since P-8a, where the same phrase became "requires
  reset".
- REQ-01-675 and REQ-01-634 each fold two or three "unchanged" statements
  into one statement of what the requirement does not define.

One paragraph is removed as a record (rule 1). It follows the §10.4
paragraph that holds "Template `@1`–`@3`":

> Historical adoption: Core 00 §1.2 adopted this companion with Reporting
> 1.4.0 / Composition 1.3.0. The former proposal header is not a pending
> adoption gate.

Appendix J §J.2 has the §1.2 row. On adoption the paragraph is quoted after
the §J.1 record.

### Not drafted

- REQ-01-635, two sentences. "The coordinated cutover MUST reject retained
  legacy jobs and historical bundle artifacts during preflight before schema
  mutation." is the sentence that disagrees with AC-506 about a job admitted
  earlier; which outcome holds is not stated. "The operator must preserve
  historical receipts, bundles, and full backups with their matching
  historical application before an explicit development reset." is an
  operator step.
- **REQ-01-620b rests a rule on an adoption record (Q-10).** "Under the
  adopted fresh-environment boundary in Core 00 §1.5, the revised build
  requires a fresh database initialized through the canonical migration
  chain. Prior pre-production databases and pending plans are unsupported
  inputs; no predecessor-plan conversion or registry translation is
  provided." §1.5 is now a record in Appendix J.
- REQ-01-634: "It rejects retained imports using the retired identity before
  cutover mutation." A one-time step; what "It" is was not established.
- REQ-01-669: "The clean cutover removes only deterministically identified
  Party create, patch, and conflict-resolution replay rows." It is the
  requirement AC-562 tests (Q-7).
- REQ-01-657: "MUST remain unchanged by the version 2 cutover." It goes with
  P-4.
- §21 opens with "This section is active through the same atomic adoption as
  `docs/extension-subsystem-nlspec.md`. It supersedes the narrower prior
  rule; no compatibility producer or partial contract remains current." and
  the companion-adoption sentence (Q-9).
- REQ-01-052A: "The server and bundled browser adopt this representation
  together at the pending 2.0.0 OpenAPI compatibility boundary." Whether
  2.0.0 is still pending was not checked.
- REQ-01-648: "The affected restore marker and verification proof formats
  advance to v5 and reject v4." and the sentence after it narrate a version
  change, ending "the journal payload's existing lifecycle semantics remain
  unchanged." The paragraph was not read closely enough to reword.
- REQ-01-648: "Previously initialized databases needing retained-data
  continuity require separately authorized operational treatment;". It
  names no outcome.

Stay as they are:

- §2.1A: "The current project is pre-production." and the lineage sentences
  around it. This is the one place that declares the state.
- REQ-01-061: "receipts written with legacy admitted-request digests MUST
  retain their original comparison". A rule in present tense; "legacy" names
  the digest. It does not say which digests those are.
- "This release MUST NOT ship a legacy decoder, format converter or dual
  writer." and the other lists of prohibited readers and aliases.

## P-9d. The P-9 sweep of Core 01

Adopted 2026-12-13 and applied as drafted. Forty-two clauses, reworded as in P-9b: each says
what applies in present tense, or says what the requirement does not
define. The six phrases of REQ-01-686 that the review named are among them;
each now states its limit or names its owner without "existing".

| Requirement or section | Current | Proposed |
| --- | --- | --- |
| REQ-01-690 | "source-owner semantics and projection rebuild ownership remain unchanged." | "these operations do not define source-owner semantics or projection rebuild ownership." |
| REQ-01-661 | "Existing owner validation and readiness gates for immutable bytes, reference packs, extensions and projections remain required." | "Owner validation and readiness gates for immutable bytes, reference packs, extensions and projections are required." |
| REQ-01-677 | "Other routes retain their existing malformed-request families and the same bound." | "Other routes use their own malformed-request families and the same bound." |
| REQ-01-580 | "Unavailable preferences permit the existing default presentation and explicit retry." | "Unavailable preferences permit the default presentation and explicit retry." |
| §3.3.4.2 | "This ownership clarification does not change the public route contract in this section." | "This ownership rule does not define the public route contract in this section." |
| REQ-01-070 | "continue to use `row_version_conflict`" | "use `row_version_conflict`" |
| REQ-01-144B | "Normal session-read mechanics remain unchanged." | "Normal session-read mechanics apply." |
| REQ-01-212 | "Historical references and merge's repoint obligations are unchanged." | "This requirement does not define historical references or merge's repoint obligations." |
| §3.3.6.1 | "Existing route-specific errors such as `invalid_blob_create_request`, `blob_create_rejected`, `evidence_attach_rejected`, and `evidence_access_unavailable` retain precedence" | "Route-specific errors such as `invalid_blob_create_request`, `blob_create_rejected`, `evidence_attach_rejected`, and `evidence_access_unavailable` take precedence" |
| REQ-01-244 | "reject through the existing concealed upload rejection." | "reject through the concealed upload rejection." |
| REQ-01-244 | "Public target shapes, expiry, single-use lease semantics and live authorization are unchanged." | "The token format does not define public target shapes, expiry, single-use lease semantics or live authorization." |
| REQ-01-255 | "MUST continue to use the HTTP routes defined in §3.3.3 through §3.3.9." | "MUST use the HTTP routes defined in §3.3.3 through §3.3.9." |
| REQ-01-277A | "Field and array canonicalization requirements elsewhere in this section remain unchanged." | "Field and array canonicalization requirements elsewhere in this section apply." |
| REQ-01-627 | "Stable `view_schema_id`, `field_key`, query, and saved-layout identities remain unchanged by the v2 resource shape." | "The v2 resource shape does not define `view_schema_id`, `field_key`, query, or saved-layout identities." |
| REQ-01-305 | "Missing, deleted or unsupported sources retain the existing not-found result and leave no" | "Missing, deleted or unsupported sources return the not-found result and leave no" |
| REQ-01-674 | "The ordinary create operation and incident/view/actor transaction scope remain unchanged." | "The source input does not define the ordinary create operation or the incident/view/actor transaction scope." |
| REQ-01-713 | "The Evidence minimum create signal is unchanged, and an anchor does not satisfy it." | "An anchor does not satisfy the Evidence minimum create signal." |
| REQ-01-675 | "Core 02 relationship and revision rules continue to apply." | "Core 02 relationship and revision rules apply." |
| REQ-01-675 | "Other current-profile bindings remain unchanged. Unsupported bindings follow existing client omission behavior;" | "This requirement defines no other current-profile binding. Unsupported bindings follow client omission behavior;" |
| REQ-01-351 | "Existing claim tuple preparation and source/target admission still apply." | "Claim tuple preparation and source/target admission apply." |
| REQ-01-671 | "One caller-owned transaction MUST continue to contain every source write" | "One caller-owned transaction MUST contain every source write" |
| §10.5 | "in addition to the existing rule and presentation policies." | "in addition to the rule and presentation policies." |
| REQ-01-648 | "occur through the subsequent claim lifecycle under their existing owners." | "occur through the subsequent claim lifecycle under their owners." |
| REQ-01-648 | "Object-store restoration and independent Core rebuilds follow their existing owners after PostgreSQL restoration." | "Object-store restoration and independent Core rebuilds follow their owners after PostgreSQL restoration." |
| REQ-01-648 | "the subsequent claim lifecycle continues to own those obligations." | "the subsequent claim lifecycle owns those obligations." |
| REQ-01-699 | "Callers continue to own commit/rollback for their complete mutation." | "Callers own commit/rollback for their complete mutation." |
| REQ-01-659 | "Export MUST continue to emit exactly the existing portable members and MUST NOT leak the storage arrays." | "Export MUST emit exactly the portable members and MUST NOT leak the storage arrays." |
| REQ-01-700 | "Existing source-owner nullability, canonical text/time, lifecycle and reference contracts continue to apply." | "Source-owner nullability, canonical text/time, lifecycle and reference contracts apply." |
| REQ-01-642 | "are server-derived under their existing owners." | "are server-derived under their owners." |
| REQ-01-553 | "route-local validation continues to use existing family reasons such as" | "route-local validation uses the family reasons such as" |
| REQ-01-474 | "XLSX geometry and blank-cell semantics are unchanged." | "These rules do not define XLSX geometry or blank-cell semantics." |
| REQ-01-474 | "Raw upload admission and retained original bytes are unchanged." | "These rules do not define raw upload admission or retained original bytes." |
| REQ-01-474 | "XLSX geometry and its separately bounded materialization remain unchanged." | "This bound does not define XLSX geometry or its separately bounded materialization." |
| REQ-01-481 | "remain byte-based and continue to use the route's existing verification rules." | "are byte-based and use the route's verification rules." |
| REQ-01-685 | "retain their existing `table_immutable` policy." | "have the `table_immutable` policy." |
| REQ-01-686 | "metadata catalogs and prepared descriptors retain their existing 64 MiB per-participant and aggregate control limits." | "metadata catalogs and prepared descriptors have 64 MiB per-participant and aggregate control limits." |
| REQ-01-686 | "Existing resource ceilings are not raised." | "No resource ceiling is raised." |
| REQ-01-686 | "sealed in the existing operation-scoped staged-object owner." | "sealed in the operation-scoped staged-object owner." |
| REQ-01-686 | "Failure abandons the allocation through the existing janitor lifecycle;" | "Failure abandons the allocation through the janitor lifecycle;" |
| REQ-01-686 | "omission uses the existing default extracted-byte ceiling." | "omission uses the default extracted-byte ceiling." |
| REQ-01-686 | "Upload metadata retains the 64 MiB control ceiling." | "Upload metadata has the 64 MiB control ceiling." |
| REQ-01-686 | "their occurrence times continue to govern custody chronology." | "their occurrence times govern custody chronology." |

One sentence is removed (rule 3): "The current source v2 framing remains
unchanged." in §10.4. The sentence two before it states the framing:
"Canonical Slidev source v2 emits only model slides, with first-slide
layout in headmatter."

### Not drafted, because the owner was not found

- REQ-01-656: "`operator object-store init` retains its current
  deployment-local command grammar" and "Exit statuses are unchanged." The
  requirement does not state the grammar or the statuses.
- REQ-01-578: "The current `cartulary.restore_verification.v5` artifact
  shape remains unchanged."
- REQ-01-659: "… no-live-publication behavior of the Revisions source family
  remain unchanged." It compares bundle version 8 with an earlier version.
- REQ-01-695: "stable identity, physical-key and finalized-observation
  failures retain their existing invariants."
- §13: "failed, quarantined and associated blobs retain the existing
  concealed/lifecycle denials."
- REQ-01-674: "Existing linked-Note requests and replay receipts are
  unchanged."

Stay as they are, by the three kinds P-9a lists: behavior ("Existing
authored migration bytes MUST remain unchanged.", "omission remains
unchanged", "provided observable request validation … remain unchanged"),
ownership ("remain owned by the relevant field registries", "remains
governed by Core 04 §2.0A"), and limits of scope ("This does not change the
separate incident-bundle signature error below.", "Declaring the predicate
is additive under REQ-01-290").

## P-10. Criteria that test a one-time change

Adopted 2026-12-13 and applied as drafted. This unit answers Q-7. It rewords 13 clauses in the
nine criteria and 3 sentences of the Core 01 requirements those criteria
verify. It removes no clause without a replacement. "Check for Q-7" at the
end holds the evidence.

Three kinds of rewording:

- **A step becomes the state it leaves.** "create and deterministically
  backfill exactly" becomes "are exactly". The criterion then holds after
  any install or upgrade, and names no migration of an earlier lineage.
- **A finished change leaves the rule it established.** AC-533's expand and
  drain-gate sentences leave the rule REQ-01-653 owns: "Indicator source
  persistence MUST NOT retain an authoritative or fallback copy of those
  fields." AC-562's cutover sentence leaves the rule that one hasher exists.
- **"Remains unchanged" becomes a limit with a subject.** "X remain
  unchanged" becomes "the boundary changes no X". P-9a left that form in
  place as a limit of a rule's scope. AC-480B instead takes the wording of
  its owner, REQ-03-295: "apply as their owners state".

### Acceptance criteria

| Criterion | Current | Proposed |
| --- | --- | --- |
| AC-533 | "A clean install and an upgrade with valid existing Indicator rows create and deterministically backfill exactly one `indicator_active_identities` claim per Records-authoritative active canonical identity." | "After a clean install, and after an upgrade of a database that holds valid Indicator rows, exactly one `indicator_active_identities` claim exists per Records-authoritative active canonical identity." |
| AC-533 | "During expand compatibility, every writer maintains claims and mirrors atomically. After the old-writer drain gate, constraint validation and contract migration remove all Indicator envelope mirrors, legacy indexes, and mirror foreign keys; every source read obtains envelope state from Records." | "Indicator source persistence holds no envelope mirror and no mirror foreign key; every source read obtains envelope state from Records." |
| AC-533 | "Empty install, valid upgrade, malformed legacy upgrade, Down/Up reconstruction," | "Empty install, valid upgrade, upgrade of malformed rows, Down/Up reconstruction," |
| AC-559 | "A clean install and valid upgrade create the adopted Entities source constraints and deterministically backfill exactly the active Host and Identity claims defined by Core 02." | "After a clean install, and after a valid upgrade, the adopted Entities source constraints exist and the active Host and Identity claims are exactly those defined by Core 02." |
| AC-559 | "Existing routes, operation IDs, request and success shapes, authorization and concealment order, replay, history, projections, Collaboration events, schema IDs, and field keys remain exact." | "The claim contract changes no route, operation ID, request or success shape, authorization or concealment order, replay, history, projection, Collaboration event, schema ID, or field key." |
| AC-561 | "A clean install and valid upgrade create and deterministically backfill exactly the Parties active claims required by REQ-02-271;" | "After a clean install, and after a valid upgrade, the Parties active claims are exactly those required by REQ-02-271;" |
| AC-562 | "The replay cutover removes exactly deterministically identified Party rows, preserves every unrelated row byte-for-byte, and leaves no caller-supplied hash, old hasher, fallback, or dual comparison." | "No caller-supplied hash, second hasher, fallback, or dual comparison exists." |
| AC-565 | "evidence proves unchanged public shapes, lifecycle, authorization, transaction atomicity, persisted data, and effect ordering across the catalog cutover." | "evidence proves that the catalog changes no public shape, lifecycle, authorization, transaction atomicity, persisted data, or effect ordering." |
| AC-553 | "match Reporting §7.1.2, while public snapshot, export-model, release, route, authorization, and generated contracts remain unchanged." | "match Reporting §7.1.2, and the boundary changes no public snapshot, export-model, release, route, authorization, or generated contract." |
| AC-568 | "Exact current Network Flow default and temporal identities remain unchanged." | "The boundary changes no Network Flow default or temporal identity." |
| AC-568 | "Network Flow state 7 retains the orientation-aware source contracts and adds committed provenance and immutable selected-source bindings." | "Network Flow state 7 holds the orientation-aware source contracts, committed provenance and immutable selected-source bindings." |
| AC-596 | "Source-write, record-family, extension and authorization boundaries remain unchanged." | "Commands and navigation change no source-write, record-family, extension or authorization boundary." |
| AC-480B | "Saved-view authority and revocation remain unchanged." | "Saved-view authority and revocation apply as their owners state." |

### Requirement text that carries the same change

| Requirement | Current | Proposed |
| --- | --- | --- |
| REQ-01-669 | "The clean cutover removes only deterministically identified Party create, patch, and conflict-resolution replay rows. Every unrelated owner's replay row remains byte-for-byte unchanged. Pre-cutover Party transactions are not replayable after cutover, and no old hasher, dual comparison, fallback, or compatibility reader remains." | "No second hasher, dual comparison, fallback, or compatibility reader exists." |
| REQ-01-653 | "Portable Indicator rows retain the admitted source-major-`3` shape by joining Indicator subtype state to the Records envelope; neither storage contraction nor claim rebuild changes valid bundle version 8 source row shapes." | "Portable Indicator rows have the admitted source-major-`3` shape by joining Indicator subtype state to the Records envelope; claim rebuild changes no valid bundle version 8 source row shape." |
| REQ-01-671 | "remain explicit owner-behavior policy rather than generic catalog inference." | "are explicit owner-behavior policy, not generic catalog inference." |

REQ-01-690 owns the fact behind these: "The baseline creates owner
definitions directly without replaying superseded cutovers or backfills."

### Text that moves to Appendix J on adoption

Three replaced passages report a finished change and would be quoted after
the adoption record:

- AC-533, the two sentences from "During expand compatibility" to "mirror
  foreign keys".
- AC-562, "The replay cutover removes exactly deterministically identified
  Party rows, preserves every unrelated row byte-for-byte".
- REQ-01-669, the paragraph that begins "The clean cutover removes only".

### Look at these before approving

- **AC-533 drops "legacy indexes".** The draft could not say which indexes
  those were, so the proposed sentence names mirrors and mirror foreign
  keys only.
- **AC-533 keeps the malformed case without "legacy".** "malformed legacy
  upgrade" becomes "upgrade of malformed rows". A database of an earlier
  lineage is refused whole under REQ-01-690.
- **REQ-01-669 loses "Pre-cutover Party transactions are not replayable
  after cutover".** The requirement's first sentence makes version 1 the
  sole algorithm. Not checked: how a replay row records its algorithm.
- **Five limits have no owner sentence.** The "changes no" clauses of
  AC-553, AC-559, AC-565, AC-568 and AC-596 keep each guard and name its
  subject. The specification does not state the shapes they guard in one
  place. Q-12 offers removal instead.
- **Not checked:** that each shape those five clauses name has a criterion
  of its own.

### Not drafted: rejection at migration time (Q-11)

Three adopted requirements and three criteria state that invalid or
competing values are rejected when a database is migrated:

- REQ-02-271: "Migration preflight MUST reject invalid normalized values
  and competing active claims without choosing, merging, deleting, or
  editing a winner."
- REQ-02-061: "Competing authoritative values are an upgrade, Incident
  Bundle import, or recovery/readiness failure and MUST be rejected before
  serving or publication;"
- REQ-01-653: "A duplicate active identity, ambiguous envelope drift, or
  malformed source row blocks backfill or rebuild rather than selecting a
  winner."
- AC-533 ("blocks the applicable migration or write atomically"), AC-559
  ("Invalid source rows or duplicate active claims block migration, import,
  or recovery") and AC-561 ("invalid or competing existing values block
  migration"; "Competing active source or claim state blocks migration,").

No migration on the current line, and no code under the migration owner,
reads Party values or claims. The claim validity functions are called from
Recovery only. The migrations that made the check belonged to the earlier
lineage. Whether these sentences are current requirements or records is
the maintainer's decision, so none is reworded here.

## Left as it is

- "requires an owner amendment", "requires an adopted owner amendment" and
  similar (Core 01 lines 1084, 1760, 11806; Core 02 lines 464, 3301; Core 03
  lines 4257, 4263; Core 04 lines 319, 435, 662). These are standing
  change-control rules.
- "previously committed", "previously issued", "no longer visible" and
  similar where they describe system state at run time.
- Status values that happen to be history words: `superseded`, `retired`,
  `proposed`.
- `## Reference Pack configuration revision 2` (Core 04 line 5862). Whether
  "revision 2" names the configuration contract version or an editing round
  has not been checked. See Q-5.

## Questions

- **Q-1. Proposed text (P-7).** Answered on 2026-12-13 by the adoption of
  P-7 in form A. The question read: recommended, and drafted as form A: adopt
  the two Reporting blocks where they are, because the adoption they waited
  on took place on 2026-10-28, adopted predicates depend on them, and the
  surface is built. The alternatives are to move them to a handoff draft
  (form B) or to leave them (form C). The proposed-block convention stays
  for units that are days old.
- **Q-2. Member meanings (P-4).** Answered on 2026-12-13 by the adoption of
  P-4 as drafted: the rows taken from the typed projection and the code are
  the specification.
- **Q-3. AC-516.** Whether the criterion covers every test-support helper or
  only those that were under Records test support, and if the second, how to
  name that set without "formerly".
- **Q-4. Removed keys (P-6).** Answered on 2026-12-13 by the adoption of P-6
  as drafted: form B.
- **Q-5. `## Reference Pack configuration revision 2`.** Keep or rename.
- **Q-6. Replacing server and client together (P-5).** Answered on 2026-12-13
  by the adoption of P-5 as drafted: no new rule.
- **Q-7. Criteria that test a change (P-8c, P-9c).** Nine criteria test an
  upgrade or cutover that happened once, or say a thing "remains unchanged"
  without the state to compare with. Each either becomes a standing
  criterion that cites the owner of the shape, or moves to Appendix J as the
  record of a finished check. The check was made on 2026-12-13; "Check for
  Q-7" at the end holds its result. P-10 drafts the rewordings.
- **Q-8. AC-619 after P-6 (P-8c).** Answered on 2026-12-13 by the adoption
  of P-8c as drafted: "No alias for a key is emitted."
- **Q-9. "Companion adoption is recorded by human owner review."** The
  sentence opens Core 01 §21, Core 03 §21 and Core 04 §13. Recommended:
  state it once in Core 00 and remove the three copies, as a unit of its
  own.
- **Q-10. REQ-01-620b cites an adoption record (P-8d).** Its rule that a
  fresh database is required rests on "the adopted fresh-environment
  boundary in Core 00 §1.5", which is now a record in Appendix J.
  Recommended: state the rule in the requirement and drop the citation. Not
  drafted, because the sentence after it names "prior" databases and
  "predecessor" plans that the draft could not identify.
- **Q-11. Rejection at migration time (P-10).** REQ-02-271, REQ-02-061,
  REQ-01-653, AC-533, AC-559 and AC-561 require invalid or competing values
  to be rejected when a database is migrated. No migration and no migration
  code on the current line makes that check; Recovery does. Either the
  sentences are current requirements and the implementation lacks the
  check, or they record the earlier lineage's migrations and become
  Recovery and readiness rules. No recommendation: the first is a product
  decision outside a documentation change.
- **Q-12. The five "changes no" limits (P-10).** AC-553, AC-559, AC-565,
  AC-568 and AC-596 each said a set of shapes "remain unchanged" across a
  finished change. Answered on 2026-12-13 by the adoption of P-10 as
  drafted: each is kept as a limit with a subject.
- **Q-13. Four reason codes no producer raises (P-4).** Answered on
  2026-12-13 by the adoption of P-4 as drafted: sixteen codes. The typed
  projection's closed set holds `source_filename_invalid`,
  `source_duplicate_version`, `source_marker_missing` and
  `source_version_gap`. Source construction rejects those conditions before
  evidence is collected. The draft keeps the sixteen codes and says so. The
  other choice is a set of twelve, which changes the typed contract and is
  outside a documentation change.
- **Q-14. Naming the evidence command (P-4).** Answered on 2026-12-13 by
  the adoption of P-4 as drafted: the command is named, and no
  authorization boundary is stated. The specification did not
  name `operator migration-evidence capture`. The draft names it and states
  its output framing and exit statuses from the code. Recommended: confirm
  or correct each, and say what "authorization boundary" was meant to
  cover.
- **Q-15. Design §16.5 after form A (P-7).** `docs/design.md` §16.5,
  "Proposed Reporting job-control companion", calls itself a candidate that
  accompanies REQ-03-287b. Design adopts a candidate by moving it into §12
  under its own version. Not drafted: that is the design document's own
  process.

## Applying and checking

Each adopted unit is applied by a script that asserts the current text of
every line it changes, and is then checked by a separate comparison of the
changed files against the commit.

For every unit:

- `make lint-markdown` passes.
- The `spec-trace` line is the same before and after the unit. For P-1 to
  P-3 it was: requirements 1630 (block 1571, matrix 59); criteria 679 (AC
  673, PC 6), Claim lines 679; pairs 11573; findings 0. Other work has since
  added a criterion, so take the line from a run made just before the unit.
- Appendix F changes only where the unit says it does (P-1: five owner
  cells).
- A `git grep` for each replaced wording finds no other maintained document
  that states it.

Each adopted unit is recorded in Appendix J: one paragraph in §J.1 quoting
the approval and any removed passage that carries a reason, one row in §J.2,
and a later-records entry on each row whose scope holds a changed line.

## Adoption record for P-1, P-2 and P-3

Adopted on 2026-12-13 at the maintainer's "Adopt P-1 to P-3" and applied the
same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted the commit's text of every line
it changed:

- Core 01: 8 changes. Core 02: 1. Core 03: 2. Core 04: 7.
- Core 01 ends at REQ-01-689 and Core 02 at REQ-02-232. These units made
  Core 01 24 lines shorter, Core 02 16 and Core 04 18.

Recorded in Appendix J:

- §J.1 has the "Adopt P-1 to P-3" paragraph, followed by the removed
  Reference Pack paragraph and the removed passages of REQ-01-690 and
  REQ-04-157, each quoted.
- §J.2 has the row "Core amendment sections and history sentences".
- Five rows name it in their "Later records" cell: §1.1, §1.4, "Generic
  reference packs and independence", "Complete incident portability" and the
  2026-12-08 editorial patch "Recovery generation reference".
- §J.3 ends with the paragraph that opened the Core 01 section.

No ledger row names REQ-01-690, REQ-01-675's adapter sentence, REQ-01-620d,
REQ-01-477, REQ-04-157 or REQ-04-069, so those changes have no later-records
entry.

Exit checks, all met:

- Against the commit, Core 01 to Core 04 differed in the 18 places the units
  name and nowhere else when the units were applied. Seconds later another
  session inserted its own proposed blocks (units RC-1 and RC-2) in Core 02
  and Core 04, as separate changes that touch none of these 18 places.
- `make lint-markdown` passed on 138 files with the P-1 to P-3 `spec-trace`
  line quoted under "Applying and checking".
- Appendix F changed in one place: the owner cell of the five rows
  REQ-01-685 to REQ-01-689 now reads "Core 01 §22 Committed sources and
  complete incident portability".
- No maintained document outside Appendix J and the handoff files states a
  replaced heading or sentence.
- Core 01 has no duplicate section number.

## Adoption record for P-5, P-6, P-8a and P-9a

Adopted on 2026-12-13 at the maintainer's "Adopt all four" and applied the
same day to the working tree; the change is not committed.

Applied as drafted, by a script that took each replacement text from this
file and asserted the current text of every passage first:

- Core 01: the P-5 paragraph is 10 lines where it was 17, and the 30 lines of
  the P-6 passages are gone. The paragraph "For `create_related.assessment`,
  submission MUST use" is now followed by the heading "Record-context entry
  registry".
- Core 02: 15 places changed, the 14 sites of P-8a and the one of P-9a.

One count in the draft was wrong and is corrected above: the 14 sites of
P-8a are in 7 requirements, not 8. Seven of them are in REQ-02-265.

Recorded in Appendix J:

- §J.1 has the "Adopt all four" paragraph, followed by the replaced P-5
  paragraph, the removed P-6 text with its table, and the two sentences P-8a
  removed, each quoted. It follows another session's record of units RC-1 and
  RC-2, which was added the same day.
- §J.2 has the row "Core 01 runbook and removed-key passages; Core 02 history
  wording".
- The row "Inspector connection amendments" (2026-12-02) names it in its
  "Later records" cell. No ledger row names the P-5 paragraph, the two older
  P-6 passages or the Core 02 requirements, so those changes have no
  later-records entry.

Exit checks, all met:

- Against their state just before the units, Core 01 differs in the two
  places and Core 02 in the 15 places the units name, and nowhere else.
- Every proposed text of P-8a and P-9a is in Core 02 and every replaced text
  is gone. The Core 01 paragraph equals the P-5 draft. No part of the P-6
  passages is left.
- `make lint-markdown` passes on 138 files. The `spec-trace` line is the same
  as in the run before the units: requirements 1630; criteria 680; pairs
  11574; findings 0.
- No heading or trailer changed, so Appendix F did not change.

Still open from these units: REQ-02-169's "remain unchanged" sentence (P-9a),
the three gaps listed under P-8a, and the two outcomes REQ-01-635 gives for a
job admitted earlier (P-5).

## Adoption record for P-8b, P-9b, P-8c and P-9c

Adopted on 2026-12-13 at the maintainer's second "Adopt all four" and
applied the same day to the working tree; the change is not committed.

Applied as drafted, by a script that took each current and proposed text
from the tables of this file and asserted that the current text occurred
exactly once:

- Core 03: 24 sentences and clauses in 15 requirements, in 22 places.
- Core 04: 26 sentences and clauses of requirement and section text and 14
  clauses in 13 acceptance criteria, in 39 places.

Twenty rewordings changed one line in place. The other 44 rewrapped the
lines their sentence spans, at 80 columns with the indentation those lines
had.

Recorded in Appendix J:

- §J.1 has a second "Adopt all four" paragraph, which names P-8b. Five
  replaced passages that reported a change are quoted after it: REQ-03-306,
  REQ-04-113 (codec registry), REQ-04-158 (single-criterion shape), the v4
  lineage sentence of "Complete incident transfer security", and the second
  AC-506 sentence. The tables of this file hold all 64 pairs.
- §J.2 has the row "Core 03 and Core 04 history and difference wording".
- Eight rows name it in their "Later records" cell, each for the sentences
  it covers: §1.1, §1.5.2, "Complete incident portability", "Inspector
  connection amendments", "Inspector connection closure", "Inspector
  connection closure, Units G and H", "Core amendment sections and history
  sentences", and "Core 01 runbook and removed-key passages; Core 02 history
  wording". Fourteen other rows name REQ-04-113, REQ-04-158, REQ-04-163,
  REQ-04-167, REQ-03-256, AC-619 or AC-657 for other text and are unchanged.
- The earlier row for P-5, P-6, P-8a and P-9a now says its record is the
  paragraph "that names P-5", because two paragraphs quote the same answer.

Exit checks, all met:

- Undoing the 64 rewordings in each file gives back its text from just
  before the units, word for word. No other text changed.
- No heading, requirement declaration, `Profiles` line, `Verified by` line
  or `Claim` line is among the changed lines, and each file declares the
  same identifiers as before.
- `make lint-markdown` passes on 138 files. The `spec-trace` line is the
  same as in the run before the units: requirements 1630; criteria 680;
  pairs 11574; findings 0.
- Appendix F did not change.
- No file outside `docs/spec` and `docs/handoffs` holds a copy of a
  replaced sentence.

Still open from these units: the items each sweep lists under "Not
drafted", Q-7 and Q-9.

## Adoption record for P-8d and P-9d

Adopted on 2026-12-13 at the maintainer's "Adopt both" and applied the same
day to the working tree; the change is not committed.

Applied as drafted, by a script that took each current and proposed text
from the tables of this file and asserted that the current text occurred
exactly once:

- Core 01: 70 sentences and clauses in 49 requirements and sections, the
  §10.4 record paragraph removed, and the §10.4 sentence "The current source
  v2 framing remains unchanged." removed. The file differs from its earlier
  state in 65 places.

Twenty-four rewordings changed one line in place. The others rewrapped the
lines their sentence spans at 80 columns. In REQ-01-635 one of those lines
was 407 characters long and is now eight lines; its words are the same.

Recorded in Appendix J:

- §J.1 has an "Adopt both" paragraph that names P-8d. Six passages are
  quoted after it: the two removed passages, and the replaced text of
  REQ-01-665, REQ-01-675, REQ-01-634 and §10.5. Other records in §J.1 also
  quote an "Adopt both", so this one is found by the units it names.
- §J.2 has the row "Core 01 history and difference wording".
- Six rows name it in their "Later records" cell: §1.2, §1.7, "Complete
  incident portability", "Inspector connection closure", "Inspector
  connection closure, Units G and H" and "Inspector connection
  clarifications". Other rows that name REQ-01-070, REQ-01-648, REQ-01-674,
  REQ-01-677 or REQ-01-685 were judged from their scope text to cover other
  sentences; they were not compared sentence by sentence.

Exit checks, all met:

- Undoing the 70 rewordings gives back Core 01's text from just before the
  units, minus the two removed passages, word for word.
- No heading, requirement declaration, `Profiles` line or `Verified by` line
  is among the changed lines, and the file has the same headings and
  declares the same identifiers as before.
- `make lint-markdown` passes on 138 files. The `spec-trace` line is the
  same as in the run before the units: requirements 1630; criteria 680;
  pairs 11574; findings 0.
- Appendix F did not change.
- No file outside `docs/spec` and `docs/handoffs` holds a copy of a
  replaced sentence (four distinctive ones were searched).

Still open from these units: the items under "Not drafted" in P-8d and
P-9d, and Q-10.

## Check for Q-7: the nine criteria and the migration line

Made on 2026-12-13 at the maintainer's "Check them". No adopted document
was changed. The check read the files under `db/migrations`, the migration
tests, the tests of Indicators, Entities and Parties, the Recovery callers
and repository history. It ran no test.

### The migration line

- The line is `cartulary.prod_ddl_rebaseline.v5` and holds 46 migrations.
  Versions 1 to 29 are the baseline (Core 01 REQ-01-690).
- REQ-01-690 refuses a database of lineage v1 to v4, of another lineage, or
  with unmarked history, with `historical_migration_lineage`, before any
  DDL runs. The only upgrade source is a v5 database behind head.
- The baseline creates each claim table in the migration that creates its
  source table: `party_active_key_claims` in 9, `entity_active_identifier_claims`
  in 11 and `indicator_active_identities` in 12. A source row cannot exist
  before its claim table does.
- In migrations 9, 11, 12, 44, 45 and 46 no statement outside a function
  body inserts, updates or deletes a row. No migration after 29 names
  Indicators.
- No migration calls a claim validity function. Their only callers outside
  tests are in Recovery (`postgres_integrity.go`, `postgres_rebuild.go`).

### Criteria that test an upgrade or cutover

| Criterion | The step it tests | The migration that did it | On the current line |
| --- | --- | --- | --- |
| AC-533 | Upgrade with existing Indicator rows, backfill, expand compatibility, old-writer drain gate, mirror removal, malformed legacy upgrade | `00056_indicator_active_identities_expand.sql`, added 2026-08-03, folded into the v2 baseline on 2026-08-11 | No such step. The `indicators` table has no envelope column |
| AC-559 | Valid upgrade and backfill of Host and Identity claims; invalid rows block migration | `00037_entities_active_identifier_claims.sql`, added 2026-08-22, folded into the v3 baseline on 2026-10-28 | No backfill step. Migrations 44 and 46 replace the claim functions and triggers and touch no claim row |
| AC-561 | Valid upgrade and backfill of Party claims; invalid or competing values block migration | `00039_parties_active_key_claims.sql`, added 2026-08-24, folded on 2026-10-28 | No backfill step. Migration 45 replaces the claim functions and touches no claim row |
| AC-562 | The replay cutover removes Party replay rows | `00040_parties_mutation_request_hash_v1.sql`, added 2026-08-24, folded on 2026-10-28; it deleted rows from `route_idempotency` | No such step. Code and contracts name one hash algorithm, version 1 |
| AC-565 | Unchanged shapes across the catalog cutover | None found. AC-565 entered Core 04 on 2026-08-25 with the Tasks/Decisions remediation | The catalog is in place. Nothing in the tree holds the earlier state |

What follows from the table:

- **The backfill cannot be run.** For all three claim tables the step these
  criteria test belonged to an earlier lineage, and a database of that
  lineage is refused. The clauses are records of a finished change.
- **"Blocks migration" has no case to run.** AC-533 ("malformed legacy
  upgrade"), AC-559 ("Invalid source rows or duplicate active claims block
  migration") and AC-561 ("invalid or competing existing values block
  migration") name a migration-time check. No migration on this line checks
  source rows or claims. Recovery makes that check.
- **"Upgrade" keeps one meaning on this line.** A v5 database behind head
  that holds Host, Identity or Party rows is upgraded by migrations 44 to
  46. Those migrations leave the claim rows as they are. No registered test
  starts from such a database: the one test that applies a migration to a
  database holding rows is `TestTimelineTagLabelRepair_Integration`, for
  migration 30. Not checked: whether the version 2 claim functions compute
  the same expected claims as the functions they replace.
- **"Down/Up reconstruction" (AC-533) runs on an empty database.**
  `TestCatalogRollbackAndForwardTraversal_Integration` rolls back from 29
  to 0 and applies to head. It inserts no source row.
- **The REQ-01-669 paragraph is the same record as AC-562's sentence.**
  "The clean cutover removes only deterministically identified Party …
  replay rows" describes migration 40 of the earlier lineage.

### Criteria that say a thing remains unchanged

The migration line does not bear on these. What was checked:

- **AC-568.** Its state clauses are current: the Network Flow NLSpec and
  `internal/modules/networkflow/api.go` give contract major 11 and state 7.
  Only "Exact current Network Flow default and temporal identities remain
  unchanged." compares with an earlier state.
- **AC-480B.** "Saved-view authority and revocation remain unchanged."
  follows "Layout actions issue no record writes." and can state the same
  kind of behavior.
- **AC-553, AC-596 and the last sentence of AC-559.** Each compares with
  the state before a change. The specification holds no such state, and no
  ledger row of Appendix J names AC-553 or AC-559. The §1.1 row of
  2026-10-06 names AC-596.

### Recommendation for each criterion

Not drafted. Each line is a proposal for a later unit.

| Criterion | Recommendation |
| --- | --- |
| AC-533 | State the upgrade clause as the state after an upgrade. Move the expand-compatibility and drain-gate sentences to Appendix J and keep "every source read obtains envelope state from Records" |
| AC-559 | State the upgrade clause as the state after an upgrade. Leave the "block migration" clause for Q-11. Reword the last sentence as a limit |
| AC-561 | The same as AC-559 for its first sentence. Leave both "blocks migration" clauses for Q-11 |
| AC-562 | Move "The replay cutover removes exactly … byte-for-byte" to Appendix J with the REQ-01-669 paragraph. Keep the rule that no caller-supplied hash, second hasher, fallback or dual comparison exists |
| AC-565 | Move the last sentence to Appendix J, or reword it to cite the owners of the shapes |
| AC-553 | Remove the closing clause or cite the owners of the shapes |
| AC-568 | Remove the one comparing sentence. Leave the state clauses |
| AC-596 | Remove the closing sentence or cite the owners of the boundaries |
| AC-480B | Reword as behavior: layout actions change neither Saved-view authority nor revocation |

If the upgrade clause of AC-559 and AC-561 is kept for a v5 database behind
head, no registered test covers it. That is a product-verification
question outside a documentation change.

Corrected on 2026-12-13 while drafting P-10. This table first recommended
that the "block migration" clauses of AC-559 and AC-561 go to Recovery or
drop "migration". That was written before the owner requirements were
read. REQ-02-271, REQ-02-061 and REQ-01-653 state the migration-time
rejection as a requirement, so the clauses are left for Q-11. P-10 also
keeps the upgrade clause of AC-533, which this table would have moved to
Appendix J, in the same form as AC-559 and AC-561.

## Adoption record for P-10

Adopted on 2026-12-13 at the maintainer's "Adopt P-10" and applied the same
day to the working tree; the change is not committed.

Applied as drafted, by a script that took each current and proposed text
from the tables of this file and asserted that the current text occurred
exactly once:

- Core 04: 13 clauses in AC-480B, AC-533, AC-553, AC-559, AC-561, AC-562,
  AC-565, AC-568 and AC-596. The file differs from its earlier state in 10
  places.
- Core 01: REQ-01-653, REQ-01-669 and REQ-01-671, one sentence or paragraph
  each. The file differs in 4 places, because one rewrapped sentence left a
  line between two changed lines as it was.

Recorded in Appendix J:

- §J.1 has an "Adopt P-10" paragraph. Three replaced passages are quoted
  after it: the expand and drain-gate sentences of AC-533, the cutover
  sentence of AC-562 and the cutover paragraph of REQ-01-669.
- §J.2 has the row "Criteria that tested a one-time change".
- Two rows name it in their "Later records" cell: §1.1, for AC-596, and
  "Closure follow-on Network Flow major 11", for AC-568. No other ledger
  row names a changed criterion or requirement.

Exit checks, all met:

- Undoing the 16 rewordings gives back the text of Core 04 and of Core 01
  from just before the unit, word for word.
- No heading, requirement declaration, `Profiles`, `Verified by` or `Claim`
  line is among the changed lines, and both files have the same headings
  and declare the same identifiers as before.
- `make lint-markdown` passes on 139 files. The `spec-trace` line is the
  same as in the run before the unit: requirements 1631; criteria 681;
  pairs 11601; findings 0.
- Appendix F did not change.
- No file outside `docs/spec` and `docs/handoffs` holds a copy of a
  replaced sentence (four distinctive ones were searched).

Still open from this unit: Q-11, and the two checks the draft did not make
(how a Party replay row records its algorithm; whether each shape the five
limit clauses name has a criterion of its own).

## Adoption record for P-7

Adopted in form A on 2026-12-13 at the maintainer's "Adopt form A" and
applied the same day to the working tree; the change is not committed.

Applied as drafted, by a script that asserted each site's current text:

- Core 03: the declaration of REQ-03-287b is `**REQ-03-287b**`, and
  "Existing server role" is "Server role". The file differs from its
  earlier state in 2 places.
- Core 04: the heading `### Reporting job-progress workload — proposed
  coordinated companion` is removed. Its four paragraphs are in REQ-04-158,
  between the table and the paragraph that begins "The Evidence
  verification contract". "Use the existing" is "Use the".
- Appendix F, rewritten by `make lint-markdown` and not by hand: a row for
  REQ-03-287b; REQ-03-287b added to the rows of AC-030 and AC-046; and two
  rows whose ranges changed, AC-424 and AC-233. AC-233 is the Snapshot and
  Reporting aggregate gate, which lists every requirement of that profile.

Recorded in Appendix J:

- §J.1 has an "Adopt form A" paragraph.
- §J.2 has the row "Reporting job-control companion".
- The §1.2 row names it in its "Later records" cell.

Exit checks, all met:

- Core 03: undoing the two changes gives back the earlier text, word for
  word. The file has the same headings as before and declares one more
  identifier, REQ-03-287b.
- Core 04: its paragraphs equal the earlier text with the block moved and
  one word removed. One heading is gone, none is added, and the file
  declares the same identifiers as before.
- `make lint-markdown` passes on 139 files: requirements 1632, one more
  than before; criteria 681; pairs 11603, two more; findings 0.
- No declaration or heading of Core 00 to Core 05 is marked "proposed" any
  longer. The two "Proposed, not adopted: unit HI-1" blockquotes of Core 01
  are not declarations and are untouched.

Still open from this unit: Q-15, the design candidate in `docs/design.md`
§16.5, and Q-5, the name of `## Reference Pack configuration revision 2`.

## Adoption record for P-4

Adopted on 2026-12-13 at the maintainer's "Adopt P-4" and applied the same
day to the working tree; the change is not committed.

Applied as drafted, by a script that took the proposed text from between
the two markers of the P-4 section:

- Core 01 REQ-01-657: the 13-line paragraph that began "The current
  migration-history evidence schema is" is replaced by 101 lines: five
  paragraphs, Table 2.1A-A with 37 member rows and Table 2.1A-B with 12
  finding rows. The requirement's `Profiles` and `Verified by` lines are
  unchanged.
- Core 01 REQ-01-661: "remains" is "is" twice in the sentence that names
  the evidence and remediation contracts.

One correction on applying. The draft's table named REQ-01-657 for the
reworded sentence. The script asserted the requirement, stopped before it
wrote anything, and was rerun with REQ-01-661. The adopted wording is the
approved one.

What the adoption settles: the closed reason-code set has sixteen codes
(Q-13); the specification names `operator migration-evidence capture` with
exit statuses 0, 1 and 2 (Q-14); and the "authorization boundary" that the
replaced sentence listed is no longer stated.

Recorded in Appendix J:

- §J.1 has an "Adopt P-4" paragraph, and the replaced paragraph is quoted
  after it.
- §J.2 has the row "Migration-history evidence stated in full".
- No earlier ledger row names REQ-01-657, REQ-01-661's sentence or the
  evidence schema, so no "Later records" cell changed.

Exit checks, all met:

- Core 01 equals its earlier text with that paragraph replaced by the
  proposed text and that sentence reworded. The file differs in 2 places.
- The file has the same headings and declares the same identifiers as
  before.
- Read back from Core 01, the member table has every member of the typed
  projection with the same presence, and the twelve finding rows with the
  four named codes equal the projection's sixteen.
- `make lint-markdown` passes on 139 files with the same `spec-trace` line
  as before the unit: requirements 1632; criteria 681; pairs 11603;
  findings 0.
- Appendix F did not change.

Not verified by this unit: that the producer, the command and their tests
conform to the adopted text beyond the comparisons made while drafting. No
product check was run, because the change is to documentation only.
