# Change-set ceiling and JSON body bound remediation tracker

Status, 2026-12-13: workstream A is done. Decision D-1 is approved, units RC-1
and RC-2 are adopted, the rollback exemption is removed, and its tests pass
(§2.7). In workstream B, decisions D-2 to D-6 are approved, units JB-1, JB-2
and JB-3 are adopted, and every JSON operation carries a byte bound with one
answer to its excess (§3.7). The `ci`-only rows and a final `make check` pass
(§3.7, V1 and V2). Both workstreams were committed to `main` on 2026-12-14
in one commit, together with the Core wording work then in the tree.

This plan closes the two gaps left open by the review of commit `0f44dc697`
(Revisions iteration 3):

- **G-A**: Incident Bundle import exempts a change set from the reversible
  ceiling because its `source` says `rollback`.
- **G-B**: a JSON request body with no declared byte bound is read into memory
  whole.

Both need a specification decision before code. Neither needs a schema
migration under the recommended designs.

## 1. Decisions needed

| ID | Decision | Recommendation |
| --- | --- | --- |
| D-1 | How the ceiling treats rollback change sets (G-A) | Option A-1 (§2.3): the ceiling has no exception. Remove the rollback exemption and the "retained from before this requirement" allowance from Core 02 REQ-02-277. **Approved 2026-12-13 ("Approve D-1").** |
| D-2 | What a JSON body over its bound answers (G-B) | One platform answer for every JSON operation: `413 request_body_too_large` with `error.details.limit_bytes`. Reference Data and Evidence lose their own answers. **Approved 2026-12-13 ("Approve D-2 to D-4").** |
| D-3 | Where bounds come from (G-B) | Every JSON operation declares a bound from a short table of size classes in Core 01. No default and no unbounded value. **Approved 2026-12-13.** |
| D-4 | Network Flow's 13 body routes (G-B) | Same rule and same answer, through a Network Flow NLSpec companion and a version change. **Approved 2026-12-13.** |
| D-5 | The size-class values (G-B) | Four classes after phase B1 (§3.4): Command 65,536, Record 1,048,576, Document 8,388,608, Clipboard 17,825,792. **Approved 2026-12-13 ("Confirm and adopt").** |
| D-6 | The Network Flow version action for JB-3 (G-B) | Minor version `11.3.0`, through a new Table 1-A change class for a Core-owned admission rule (§3.5). The alternative is contract major 12. **Approved 2026-12-13 ("Confirm and adopt").** |

## 2. G-A: the rollback exemption

### 2.1 Facts

Read in the code at `0f44dc697` plus the working tree. Nothing in this section
was run.

- `changeSetCount.exempt` is set in two places:
  - `changeSetTx.openChangeSet` (`change_set_transaction.go`), from the source
    a local writer passes.
  - Bundle preparation (`incident_bundle_parse_prepare.go`), from the bundle
    row's `source`.
- A bundle is input from another deployment. The label is its only evidence
  that a change set is a rollback. `change_sets` and the bundle hold no link
  from a rollback change set to the one it reversed.
- A whole-change-set rollback writes one mutation for each mutation it
  reverses:
  - `wholeSetApplyOrder` makes one plan step per reversed mutation.
  - `applyRowBackedRollbackRoundTx` and `insertRollbackMutationsTx` append one
    mutation per step.
- The coordinator refuses the rollback with `stale_target` when a target's
  current description names records other than its stored
  `history_record_ids`.
- A rollback change set is itself reversible: its row mutations hold before
  values. Nothing refuses a rollback of a rollback.
- Not verified: that every provider's rollback mutation names only records
  inside the reversed set's affected records. It should hold, because an
  inverse swaps the before and after values. Phase A1 proves it.
- Three tests pin the exemption:
  - `change_set_transaction_test.go`, "rollback is exempt".
  - `change_set_ceiling_integration_test.go`, case "a rollback".
  - `incident_bundle_change_set_ceiling_test.go`, case "a rollback above the
    ceiling".
- The exemption was adopted with REQ-02-277 on 2026-12-12 (decision 29-F in the
  Revisions tracker). It was part of the drafted block, not a separate decision.

### 2.2 What the exemption is for

It covers one case: rolling back a reversible change set that is itself above
the ceiling. Such a set can only come from before the ceiling existed, because
every writer and every bundle import now refuses one. The product is
pre-production. No deployment holds retained history that must keep rolling
back, and older backups need not stay restorable (decision of 2026-12-06).

For every change set within the ceiling the exemption does nothing: the
rollback is within the ceiling too.

### 2.3 Options

- **A-1, recommended: the ceiling has no exception.**
  - Every reversible change set is within the ceiling, whatever its source.
    Local commit and bundle verification apply the same count.
  - The `exempt` field, the `rollbacks` map in bundle preparation and the
    source test in `openChangeSet` are deleted.
  - REQ-02-277 loses the exemption sentence and gains the property that makes
    it unnecessary: a rollback holds as many mutations as the set it reverses
    and names no other record.
- **A-2: record what a rollback reverses.**
  - Add `change_sets.reverses_change_set_id`, carry it in the bundle, and
    exempt a bundle change set only when the set it reverses is present and at
    least as large.
  - Needs a schema migration, a bundle format change, cross-row verification
    and a backfill rule. It keeps a special case in the count for data that
    does not exist.
- **A-3: make the ceiling part of reversibility.**
  - A change set above the ceiling is not reversible as a whole, so nothing
    needs refusing at import.
  - History availability would have to count each change set's mutations and
    records on every read, or the counts would have to be stored, which
    REQ-02-275 rules out ("no class is stored"). A commit that silently loses
    its rollback is also harder to explain than a refusal.

### 2.4 Remediation (A-1)

| Field | Content |
| --- | --- |
| Remediation | Remove the rollback exemption. One rule for every reversible change set, at commit and at bundle import. |
| Areas | Specification (Core 02 REQ-02-277, Core 04 AC-669 and AC-670, one new criterion), implementation (Revisions), tests, module README. |
| Rationale | The exemption protects data that cannot exist in a deployment built from this release, and in a bundle it trusts a label the importer cannot check. Removing it removes the hazard, not just the trust. |
| Long-term benefit | The ceiling becomes an invariant of stored history: any later reader of a change set (rollback, export, a future job-based rollback) can rely on it without asking where the set came from. Less code and one fewer concept. |
| Compatibility | A development database that holds a reversible change set above the ceiling can no longer roll it back as a whole; the rollback fails as an internal error with no effect, under the "any other producer" clause. A bundle exported from such a database is refused if it carries the oversized set or its rollback. No production data is affected. No schema or bundle format change. |
| Risk if left | A bundle with one change set labelled `rollback` and any number of patch mutations imports. Its whole-change-set rollback then runs with no bound on records locked, memory or time. Every later consumer of the count must also remember the exception. |
| Validation | See phases A1 to A4. |

### 2.5 Proposed specification text

The text below is what was adopted on 2026-12-13 (§2.7); the new criterion is
AC-672. It differs from the first draft in two ways: it also covers
rollbacks narrower than a whole change set, and the new criterion sits with
the Base criteria after AC-669, not after AC-670.

Unit **RC-1**, Core 02 REQ-02-277. On adoption, the first paragraph is replaced
by:

> A write MUST NOT commit a reversible change set of more than 5,000 affected
> records or 20,000 mutations, and the rule has no exception by source. A
> whole-change-set rollback appends exactly one mutation for each mutation it
> reverses and names no record outside the affected records of the change set
> it reverses; a rollback of one history entry or of one row is no larger. The
> rollback of a change set within the ceiling is therefore within it. This
> safety ceiling is a product constant, the same in every deployment, because
> Incident Bundles carry retained change sets between deployments. A later
> revision MAY raise either number and MUST NOT lower it. A producer whose
> work would exceed the ceiling MUST fail with no committed mutation,
> projection, history, idempotency or collaboration effect:

The sentence that begins "Rollback is exempt" goes. The other bullets stay.
The last bullet becomes "Any other producer keeps its reversible change sets
within the ceiling through its own admission limits, and rollback keeps within
it by the property above; a write that would still exceed it fails as an
internal error with no committed effect."

Unit **RC-2**, Core 04:

- AC-670 gains ", whatever `source` the change set carries," after "safety
  ceiling".
- A new Base criterion after AC-669, numbered at adoption:

  > A whole-change-set rollback's change set holds one mutation for each
  > mutation reversed and names no affected record outside the reversed
  > change set's, in each shape AC-668 names, and rolling back a reversible
  > change set at the Core 02 REQ-02-277 safety ceiling commits.
- REQ-02-277's trailer gains the new criterion.

The Core 01 reason rows for `reversible_change_set_limit_exceeded` need no
change: none of them mentions rollback.

### 2.6 Workstream A phases

| Phase | Work | Depends on | Exit criteria |
| --- | --- | --- | --- |
| A0 | Decision D-1. On approval, insert RC-1 and RC-2 as proposed blocks, then adopt on the owner's word. Record in Appendix J (§J.1 paragraph, §J.2 row). | None | `make lint-markdown` passes; requirement and criterion counts move only by the new criterion. |
| A1 | Prove the property before relying on it. In the registered whole-change-set rollback tests, assert that the rollback change set's mutation count equals the reversed set's and that its affected records are a subset. Shapes: Timeline paste with tags and mentions, Host paste with an alias, entity merge, a replaced link, a delete and restore. | None | Assertions pass for every rollback provider. A failure is a rollback defect and is fixed before A2. |
| A2 | Remove `exempt` from `changeSetCount`, the source test from `openChangeSet`, and the `rollbacks` map from bundle preparation. Update the doc comments and the Revisions README. | A0, A1 | `git grep -n exempt -- internal/modules/revisions` finds nothing about the ceiling. |
| A3 | Tests. "rollback is exempt" becomes "a rollback change set is held to the ceiling". The integration case "a rollback" expects `ErrReversibleChangeSetLimitExceeded`. The bundle case "a rollback above the ceiling" expects `reversible_change_set_limit_exceeded`. Add the at-the-ceiling rollback case for the new criterion. | A2 | Each changed case fails against the unchanged code (overlay run) and passes with it. |
| A4 | Targeted checks: the `module.revisions` rows for the ceiling (`unit.change_set_ceiling`, `store.change_set_ceiling_refuses_the_commit`, `portability.change_set_ceiling`) and for whole-change-set rollback; `make lint CHECK=go`. | A3 | All pass. |

Risks:

- A provider whose rollback names a record the original did not. A1 finds it;
  the fix belongs in that provider's inverse, because such a rollback also
  breaks the redo bound today.
- The at-the-ceiling rollback is slow (about 10 s by the Revisions tracker's
  estimate). Keep that case in a `standard` row, not a `fast` one.

### 2.7 Workstream A record

**D-1 (2026-12-13).** The owner answered "Approve D-1" to "Do you approve
decision D-1, removing the rollback exemption, so workstream A can start?".
That approves option A-1. It does not adopt RC-1 or RC-2; phase A0 asks for
that separately.

**A1, done 2026-12-13.**

- `requireRollbackWithinReversed` (`rollback_test.go`) reads a successful
  rollback response and compares the two change sets in the database:
  - the rollback holds no more mutations than the change set it reverses, and
    exactly as many when the target kind is `change_set`;
  - it names no record outside the reversed change set's
    `history_record_ids`.
- It runs inside the `rollbackRecord` test helper, so every rollback the
  Revisions HTTP tests perform through it is checked. It is also called in the
  pasted-mention test and the envelope measurement test, which post without
  the helper.
- Results:
  - All 71 non-measurement Go rows of `module.revisions` pass, in two slices:
    `20261214T022129Z-p97783` (55 rows) and `20261214T022333Z-p563` (16).
  - `module.revisions.measurement.change_set_envelope_rollback` passes
    (`20261214T022412Z-p1888`). It covers the three AC-668 shapes at the
    envelope limits: Timeline paste with a tag and mentions, Host paste with
    an alias, entity merge.
  - Mutation run `20261214T022346Z-p1041`: with the whole-set equality
    inverted, the four selected rows fail at six call sites, which shows the
    check runs on real whole-change-set rollbacks. Counts seen: 4 mutations
    against 4 for the pasted mention, 13 against 13 for the merge, and 1
    against 1 or 2 against 2 in the other cases. No rollback named a record
    outside the reversed set. The file was restored and its digest checked.
- Not covered:
  - Rollbacks that tests call through the service, not the route (task
    association, task references, row-target currentness, participants).
  - Rollback tests in other packages (Links, Entities, Evidence, Incident
    Bundles), which have their own helpers.
  - Hand-seeded change sets whose `history_record_ids` a real writer would not
    produce.

**A0, done 2026-12-13.** The owner answered "Adopt RC-1, RC-2".

- Core 02 REQ-02-277: the opening paragraph and the last list item read as in
  §2.5, and the trailer is `AC-669..AC-670, AC-672`.
- Core 04: AC-672 follows AC-669 with a Base claim; AC-670 says "whatever
  `source` the change set carries".
- Core 01 §3.3.6.1: the `reversible_change_set_limit_exceeded` row repeats the
  new trailer.
- Appendix J: one §J.1 paragraph, one §J.2 row ("Reversible ceiling without a
  rollback exemption"), and a later-records entry on the row "Reversible
  change sets and JSON request bodies".
- `make lint-markdown` passes: requirements 1,630, criteria 680 (one new),
  pairs 11,574 (one new), findings 0. It rewrote the Appendix F rows.
- No typed contract cites AC-669 or AC-670, so none changed.
- Another session is editing Core 01 to 04 in the same checkout
  (`core-present-tense-freestanding-tracker.md`). After this adoption Core 04
  is two lines longer from AC-672 on (after line 2579), and Core 02 keeps its
  line count.

**A2, done 2026-12-13.**

- `changeSetCount` has no `exempt` field, and `exceedsCeiling` tests no source.
- `openChangeSet` takes no source.
- Bundle preparation no longer collects rollback change sets.
- The doc comments state the rule without the exemption. The Revisions README
  never mentioned it.

**A3, done 2026-12-13.**

- Unit test: the "rollback is exempt" case is removed, because the count no
  longer sees a source.
- `change_set_ceiling_integration_test.go`: "a rollback above the mutation
  ceiling" is refused through the production Appender.
- `incident_bundle_change_set_ceiling_test.go`: one mutation above the ceiling
  is refused, and one at the ceiling imports, under both the
  `workbook.bulk_mutations` and the `rollback` source.
- `merge_change_set_ceiling_integration_test.go` (Entities), new case "at the
  ceiling" for AC-672: a merge whose loser 4,998 records reference names
  exactly 5,000 records, commits, and rolls back through the route. The
  rollback change set holds the same number of mutations, names 5,000 records
  and none outside the merge's.
- Mutation run `20261214T023936Z-p24733`, with the three production files and
  the unit test file put back to commit `0f44dc697`: exactly the two new
  refusal cases fail ("commit = nil", "import = nil"). The files were restored
  and their digests checked. The at-the-ceiling merge case does not
  distinguish old from new code, since the old code let that rollback commit
  too.

**A4, done 2026-12-13.** All pass:

- The 71 non-measurement Go rows of `module.revisions`:
  `20261214T023251Z-p14842` and `20261214T023556Z-p20352`.
- `module.entities.integration.merge_change_set_ceiling`:
  `20261214T023604Z-p20658` (135 s with the new case).
- `module.timeline.store.batch_change_set_ceiling_refuses_the_batch`:
  `20261214T023819Z-p22913`.
- Incident Bundles import round trip and closed reason sets:
  `20261214T023855Z-p23758`.

Not run: `make check`, the browser rows, and release-only rows. §5 keeps one
`make check` for the end of both workstreams.

## 3. G-B: JSON bodies without a byte bound

### 3.1 Facts

- `httpapi.AdmitJSONBody` is the only reader of a public JSON body. Route
  resolution withholds the body from handlers, and the backend-boundary lint
  allows six other files, none of which reads a JSON body of a public
  operation (Revisions tracker, stage (d), 2026-12-13).
- It limits the read only when the declaration's `MaxBytes` is above zero.
  78 of 92 JSON operations declare none: 65 of the 79 OpenAPI operations and
  all 13 Network Flow routes.
- The unbounded ones include `loginLocalUser` and `beginEnterpriseAuth`, which
  run before any session exists.
- Body admission otherwise runs after authentication and role admission,
  except where the body names the resource being admitted.
- `strictjson.DecodeObject` buffered the whole body before commit `0f44dc697`
  too. The commit did not make this worse.
- Three different answers exist today for a body over its bound:

  | Operations | Bound | Answer |
  | --- | --- | --- |
  | Incidents (7) | 262,144 | `413 request_body_too_large`, `limit_bytes` (REQ-01-166b) |
  | Reference Data (5) | 65,536 | `400 invalid_reference_pack_request`, reason `request_too_large` |
  | Evidence (2) | 65,536 and 16,384 | `400` with the operation's malformed-body code |

- `request_body_too_large` is already in the Core 01 §3.3.6.1 registry ("A
  request body exceeds its byte ceiling") and in the OTel class registry.
- The largest body the product means to admit is a clipboard paste: Core 04
  REQ-04-053 bounds clipboard text at 8 MiB of UTF-8. JSON string encoding
  writes a tab, a newline, a quote or a backslash as two bytes, so a canonical
  client sends at most about twice that. The server checks the 8 MiB bound
  only after the whole body is in memory.
- Not examined: whether anything bounds how long a body may take to arrive.
  The server sets a header read timeout only. That is a separate question and
  is outside this plan.

### 3.2 Options

- **B-1, recommended: the bound is part of every declaration, with one
  answer.**
  - `max_bytes` is required in `x-cartulary-json-body` and in the Network Flow
    family declaration. The generator refuses a declaration without one.
  - `over_bound` leaves the declaration vocabulary. The platform answers every
    over-bound body the same way.
  - Values come from a short class table in Core 01 (§3.4).
- **B-2: a platform default with optional overrides.**
  - Small to build. A default that is too low refuses a legitimate body with
    no declaration to point at, and the three answers stay.
- **B-3: parse the body as a stream.**
  - Stops early on malformed input. A valid large object is still held in
    full, so it bounds nothing by itself.

### 3.3 Remediation (B-1)

| Field | Content |
| --- | --- |
| Remediation | Every JSON operation declares an encoded byte bound. The platform reads at most that many bytes plus one and answers an over-bound body with `413 request_body_too_large` and `limit_bytes`. An unbounded JSON operation cannot be declared. |
| Areas | Specification (Core 01 REQ-01-715 companion requirement, REQ-01-166b, the reference-pack reason list, Core 04 REQ-04-053 and one new criterion, Network Flow NLSpec companion), contracts (OpenAPI source, Network Flow policy, errors index, declaration schema), implementation (`internal/platform/httpapi`, the two catalog generators, web client), tests, documentation. |
| Rationale | The read is unbounded because the contract lets a declaration say nothing. Making the bound a required part of the declaration removes the unbounded case at the source: the generator, the registry check and the reader all lose their zero branch. One answer replaces three, and the registry already defines it. |
| Long-term benefit | A new operation cannot ship without a bound. The bound is visible in the public contract. The platform owns one rule and one error, so owners hold no over-bound code. |
| Compatibility | Public contract change. Every JSON operation gains a `413` response. Reference Data's and Evidence's over-bound answers change status and code. A body above its operation's new bound, admitted today, is refused. The reference-pack reason `request_too_large` is removed if phase B1 finds no other use. OpenAPI change-set entries record all of it. No schema migration. |
| Risk if left | Any client that can reach the login route can make the server hold an arbitrarily large body. A few concurrent requests exhaust the memory of the one application process and take every incident down with it. |
| Validation | See phases B1 to B7. |

### 3.4 Sizing and size classes (phase B1)

**Method.** For each operation, the largest body its field rules admit in the
shortest JSON encoding: no optional whitespace, raw UTF-8 and only the escapes
JSON requires. That is at most four bytes for a Unicode scalar and two bytes
for a byte of clipboard text.

- Where the OpenAPI schema states a limit, the schema's value is used. Only 5
  of the 79 schemas are bounded this way.
- Otherwise the value is the limit the owner's code enforces. Three read-only
  lookups collected these across the owners. I re-read the code only for the
  values that decide a class: the Timeline text limit, the patch, action and
  target counts, the clipboard bound, the view cursor's contents, the import
  unit limit and Reporting's render limits. The other values are the lookups'
  reports.
- A member with no enforced limit is sized at a stated value (second table
  below), or the operation is marked open when the member can be large.

**What the sizing changed.**

- `patchRecord` and `createViewRow` cannot be in a 262,144-byte class. A
  Timeline row has ten text cells of up to 32,768 scalars each
  (Core 01 REQ-01-614), so one admissible create or patch is about 1.48 MB.
- `queryWorkbookView` cannot be either. Its continuation token holds the last
  row's sort cell values in full (`querypage.PositionForRow`), so the server
  itself can issue a token of about 2.45 MB. A smaller bound would break
  paging on such a view.
- `applyWorkbookBulkMutation` is small: at most 179,545 bytes. Only
  `pasteWorkbookClipboard` needs the largest class.
- Report compositions, view filter value lists, import mappings and release
  references have no count limit of their own. For these the body bound
  becomes the first size limit they have.
- `client_txn_id` has a length limit only on incident routes and note
  associations (128 bytes) and on Network Flow indicator links (160 scalars).
  Everywhere else the body bound is now its only limit.
- The reason `request_too_large` is raised only through the five Reference
  Data body declarations. No Go code raises it, so it goes when `over_bound`
  goes.

**Recommended classes (decision D-5).**

| Class | Bound (bytes) | Operations |
| --- | ---: | --- |
| Command | 65,536 | Every JSON operation not named in another class: 58 OpenAPI operations today. Largest sized body 21,298, or 34,212 with 256 pack keys. |
| Record | 1,048,576 | `createIncident`, `patchIncident`, `createRecordLinkedNote`, `resolveRecordSameFieldConflict`, `applyWorkbookBulkMutation`, `appendIndicatorStateInterval`, `applyImportSession`, `createIncidentSavedView`, `patchIncidentSavedView`, `locateWorkbookViewRecord`, `createRelease`, `previewReportComposition`. |
| Document | 8,388,608 | `createViewRow`, `patchRecord`, `queryWorkbookView`, `putImportUnitMapping`, `previewImportUnitExtensionMapping`, `createReportComposition`, `updateReportCompositionDraft`, `validateReportComposition`, and the 13 Network Flow routes. |
| Clipboard | 17,825,792 | `pasteWorkbookClipboard`. |

How an operation gets its class:

- Where the field rules give a finite largest body, the class bound is at
  least three times that body. A client that writes every non-ASCII character
  as a `\u` escape sends up to three times the shortest encoding, and is
  admitted too.
- Where they give none (marked open below), the class is chosen by what the
  body carries, and its bound is the size limit.
- The Clipboard bound is twice the 8,388,608-byte clipboard text bound
  (Core 04 REQ-04-053) plus 1,048,576 for the rest of the body. The largest
  sized body is 16,837,381. This is the one class without the factor of
  three: a client that escapes all non-ASCII text has room for about 5.6 MiB
  of two-byte-script text instead of 8 MiB. The web client does not escape
  that way.

Differences from the provisional table of the first plan:

- Four classes remain, but the middle two moved up: 262,144 and 1,048,576
  became 1,048,576 and 8,388,608.
- The top class holds one operation and is 17,825,792, not 16,842,752. The
  first value left 5,371 bytes of room over the sized body.
- Command is the class of any operation the table does not name. A new
  operation therefore starts in the smallest class until the specification
  names it in a larger one. Its contract still states the number; nothing
  is left to a platform default.

Effect on the 14 operations bounded today:

| Operations | Today | Proposed |
| --- | ---: | ---: |
| `createIncident`, `patchIncident` | 262,144 | 1,048,576 |
| `closeIncident`, `reopenIncident`, `createIncidentMembership`, `patchIncidentMembership`, `deleteIncidentMembership` | 262,144 | 65,536 (largest sized body 17,102) |
| `queryEvidenceMetadata` | 16,384 | 65,536 |
| `createObjectBlobSlot` and the five Reference Data operations | 65,536 | 65,536 |

Things the bound interacts with:

- `applyImportSession`: at the default `max_units_per_session` of 1,000 the
  body is 39,684 bytes. The Record class admits about 26,800 selected units
  in one request. A deployment that configures a higher unit limit cannot
  select more than that at once.
- Host and Identity scalar fields are bound to string contracts of 256 and
  320 scalars, but the lookup found no length check in
  `entities/hostidentity`. Until that is fixed (§6), the Document bound is
  their only limit.

Values used for members with no enforced limit:

| Member | Sized at | Why |
| --- | --- | --- |
| `client_txn_id` | 160 scalars | The largest limit any owner enforces. |
| `reason` on `cancelJob` | 4,096 scalars | The `reason_note_v1` limit every other owner applies. |
| Login and current passwords | 1,024 scalars | A longer one cannot verify. |
| `return_to` | 2,048 scalars | A relative path. |
| `provider_subject`, `new_provider_subject` | 1,024 scalars | An identity provider's subject identifier. |
| `filename_hint`, `content_type_hint` | 1,024 scalars, 255 bytes | Metadata only. |
| Field keys, schema and profile identifiers | 64 or 128 bytes | They must match a registered name. |
| `history_entry_ref` | 256 bytes | A server-issued reference. |
| `pack_keys` | 256 items of 128 bytes | The count has no limit; a key has. |

Per-operation table, OpenAPI operations. "Largest body" is in the shortest
encoding with the values above; "open" means a member that can be large has no
limit.

| Operation | Largest body (bytes) | Today | Class | Basis |
| --- | ---: | ---: | --- | --- |
| `issueEvidenceDownloadHandle` | 2 | none | Command |  |
| `issueEvidencePreviewHandle` | 2 | none | Command |  |
| `deleteIncidentMembership` | 49 | 262,144 | Command |  |
| `patchIncidentMembership` | 67 | 262,144 | Command |  |
| `inspectImportUnitExtensionSource` | 173 | none | Command |  |
| `putCurrentUserWorkbookPreferences` | 224 | none | Command |  |
| `putIncidentDefaultWorkbookPreferences` | 227 | none | Command |  |
| `selectImportUnit` | 661 | none | Command |  |
| `verifyObjectBlob` | 661 | none | Command |  |
| `dismissIndicatorObservation` | 701 | none | Command |  |
| `restoreIndicatorObservation` | 701 | none | Command |  |
| `freezeReportCompositionVersion` | 703 | none | Command |  |
| `retireReportComposition` | 703 | none | Command |  |
| `completeTOTPEnrollment` | 732 | none | Command |  |
| `putCurrentAccountPreferences` | 738 | none | Command |  |
| `attachBlobToEvidenceRecord` | 757 | none | Command |  |
| `resolveIndicatorObservation` | 771 | none | Command |  |
| `createImportUnitRegion` | 812 | none | Command |  |
| `createSnapshot` | 880 | none | Command |  |
| `createManualIndicatorObservation` | 972 | none | Command |  |
| `patchCurrentAccountProfile` | 1,744 | none | Command |  |
| `createIncidentMembership` | 1,970 | 262,144 | Command |  |
| `putTimelineTimeConversionProfile` | 2,171 | none | Command |  |
| `patchDeploymentUser` | 2,443 | none | Command |  |
| `exportIncidentBundle` | 2,930 | none | Command |  |
| `queryEvidenceMetadata` | 3,918 | 16,384 | Command |  |
| `beginTOTPEnrollment` | 4,843 | none | Command |  |
| `createObjectBlobSlot` | 5,220 | 65,536 | Command |  |
| `loginLocalUser` | 5,470 | none | Command |  |
| `createDeploymentUser` | 7,181 | none | Command |  |
| `mutateNoteAssociations` | 8,096 | none | Command |  |
| `beginEnterpriseAuth` | 8,209 | none | Command |  |
| `changeCurrentPassword` | 8,957 | none | Command |  |
| `activateReferencePackVersion` | 17,057 | 65,536 | Command |  |
| `approveRelease` | 17,057 | none | Command |  |
| `cancelJob` | 17,057 | none | Command |  |
| `disableReferencePackVersion` | 17,057 | 65,536 | Command |  |
| `invalidateRelease` | 17,057 | none | Command |  |
| `publishRelease` | 17,057 | none | Command |  |
| `removeReferencePackVersion` | 17,057 | 65,536 | Command |  |
| `reverifyReferencePackVersion` | 17,057 | 65,536 | Command |  |
| `revokeAllDeploymentUserSessions` | 17,057 | none | Command |  |
| `skipImportUnit` | 17,057 | none | Command |  |
| `deleteRecord` | 17,097 | none | Command |  |
| `markTimelineRecordReviewed` | 17,097 | none | Command |  |
| `restoreRecord` | 17,097 | none | Command |  |
| `resetDeploymentUserTOTP` | 17,098 | none | Command |  |
| `retireEnterpriseAuthBinding` | 17,098 | none | Command |  |
| `closeIncident` | 17,102 | 262,144 | Command |  |
| `reopenIncident` | 17,102 | 262,144 | Command |  |
| `supersedeRecord` | 17,160 | none | Command |  |
| `resolveEntityMention` | 17,197 | none | Command |  |
| `mergeEntityRecord` | 17,209 | none | Command |  |
| `rollbackRecord` | 17,411 | none | Command |  |
| `resetDeploymentUserPassword` | 21,212 | none | Command |  |
| `rotateEnterpriseAuthBinding` | 21,220 | none | Command |  |
| `createEnterpriseAuthBinding` | 21,298 | none | Command |  |
| `refreshReferencePacks` | 34,212 | 65,536 | Command | Sized at 256 pack keys; the count has no limit of its own. |
| `applyImportSession` | 39,684 | none | Record | 1,000 selected units, the default `max_units_per_session`. The class admits about 26,800. |
| `patchIncident` | 67,225 | 262,144 | Record | 16,384-scalar description and metadata. |
| `appendIndicatorStateInterval` | 69,973 | none | Record | `rationale` and `assessor` have no enforced limit; sized at 16,384 and 256 scalars. |
| `createIncident` | 70,044 | 262,144 | Record | Title, 16,384-scalar description and metadata. |
| `resolveRecordSameFieldConflict` | 138,634 | none | Record | One 32,768-scalar Timeline value and the 4,096-byte conflict token. |
| `applyWorkbookBulkMutation` | 179,545 | none | Record | 500 targets and one 32,768-scalar value. |
| `createRecordLinkedNote` | 202,095 | none | Record | Title, 16,384-scalar body and 64 tag actions. |
| `createIncidentSavedView` | open | none | Record | Filter value lists in `query_json`. Name and layout (24 fields) are about 6,000 bytes. |
| `createRelease` | open | none | Record | `graph_projection_refs` and `recipient_partition_refs` have no count limit; one reference is about 700 bytes. |
| `locateWorkbookViewRecord` | open | none | Record | Filter value lists have no count or length limit. The rest is under 2,000 bytes. |
| `patchIncidentSavedView` | open | none | Record | As `createIncidentSavedView`. |
| `previewReportComposition` | open | none | Record | `graph_projection_refs` has no count limit. |
| `previewImportUnitExtensionMapping` | open | none | Document | `owner_mapping` carries the same mapping. |
| `createReportComposition` | open | none | Document | No array of a composition has a count limit. A deck at Reporting's hard limits (240 slides, 5,000-scalar texts and notes) is about 2.4 MB in one-byte text. |
| `createViewRow` | about 1,480,000 | none | Document | A Timeline row: ten cells of 32,768 scalars (1,310,740) and four collections of 64 actions. Open: Host and Identity scalar fields, Assessment `rationale`, Indicator `defanged_value` and `stix_pattern`. |
| `patchRecord` | about 1,480,000 | none | Document | The same Timeline row as one patch of 14 changes. Open: Host and Identity scalar fields. |
| `putImportUnitMapping` | open | none | Document | Up to 256 mapped columns at the default limit; the per-column strings have no length limit. |
| `queryWorkbookView` | about 2,450,000 | none | Document | The continuation token the server issues when the sort is eight Timeline text fields at full length. Open: filter value lists. |
| `updateReportCompositionDraft` | open | none | Document | As `createReportComposition`. |
| `validateReportComposition` | open | none | Document | As `createReportComposition`, for the inline variant. |
| `pasteWorkbookClipboard` | 16,837,381 | none | Clipboard | Twice the 8,388,608-byte text bound, 500 targets and 64 columns. |

Network Flow routes. The family has one body declaration, so the 13 routes
share one bound. None has a bound today.

| Routes | Largest body | Basis |
| --- | --- | --- |
| `nf.tables.query`, `nf.rows.query`, `nf.rejected_rows.query`, `nf.graphs.query`, `nf.graphs.contributors.query`, `nf.graph_views.contributors.query` | Up to about 4,200,000 | 16 filters, each an `in` list of 256 text values of 256 scalars. About 190,000 when the lists hold addresses. A 4,096-byte cursor on continuation. |
| `nf.graph_views.create`, `nf.indicator_links.create` | As a query, plus about 80,000 | They carry a graph query; an indicator link adds up to 1,000 row references. |
| `nf.tables.patch`, `nf.tables.delete`, `nf.graph_views.patch`, `nf.graph_views.delete`, `nf.graph_views.refresh` | Under 2,000 | A `client_txn_id` and a 64-scalar name. |

The 4.2 MB figure assumes one field may be filtered more than once and that
all 16 filters take text values. I did not check either, so the true largest
query may be smaller. It decides nothing: the family is in the Document
class either way, because the routes share one declaration.

Not done in B1:

- No request sizes were captured from a browser run. The plan's cross-check
  against the e2e fixtures is replaced by the derivation above, and phase B7
  runs the paste and bulk-mutation browser rows against the new bounds.
- What the view cursor's `scope` member adds to the token was not sized.
- The lookups reported several places where the code does not enforce a field
  limit the specification states. They are listed in §6 and were not
  confirmed.

### 3.5 Proposed specification text

Revised after B1. JB-1 and JB-2 are in the Core as proposed blocks (§3.7).
JB-3 stays in this file until adopted, because the Network Flow NLSpec is an
adopted subsystem document.

Unit **JB-1**, Core 01, a new requirement after REQ-01-715 (REQ-01-716 at the
time of writing), verified by the new criterion of JB-2:

> Every public operation whose request body is declared as JSON declares one
> encoded byte bound in its contract: the bound of its class in
> Table 3.3.6-C. The bound counts the bytes of the body as sent, including
> insignificant whitespace and escape sequences. A body longer than the bound
> MUST fail with `413`, `error.code = request_body_too_large` and
> `error.details` holding only `limit_bytes`, equal to the bound. The server
> MUST decide this from no more than the bound plus one body bytes, or from
> `Content-Length` alone when the request declares a greater length, and MUST
> NOT parse the body. The failure takes the place of body admission under
> REQ-01-715: it precedes every malformed-body failure class, stays where
> that admission is relative to session, CSRF, path-parameter and role
> admission, and has the same absence of effects. No operation declares
> another answer for a body over its bound, and no operation is without a
> bound.
>
> **Table 3.3.6-C. JSON request body size classes**
>
> | Class | Bound (encoded bytes) | Operations |
> | --- | ---: | --- |
> | Command | 65,536 | Every operation with a JSON request body that this table does not name. |
> | Record | 1,048,576 | The twelve operations of §3.4. |
> | Document | 8,388,608 | The eight operations of §3.4, and every Network Flow route that takes a JSON body. |
> | Clipboard | 17,825,792 | `pasteWorkbookClipboard`. |
>
> Each assignment admits every body the operation's field rules admit in the
> shortest JSON encoding, and every continuation token the server issues for
> the operation. Where the field rules set no finite size, the bound is the
> operation's size limit.

The block in the Core lists the operations by name; the table here refers to
§3.4 to avoid a third copy.

Unit **JB-2**, consequential Core edits:

- Core 01 REQ-01-166b. The first sentence becomes "Incident create, metadata
  patch, lifecycle, and membership-write JSON bodies are bounded under
  REQ-01-716." The sentence "After the route's authentication and visibility
  checks, an oversized body MUST fail before mutation with `413`, ..." is
  removed. The Unicode and `client_txn_id` rules stay.
- Core 01 §3.3.6.1, the `request_body_too_large` row. Its condition becomes
  "A request body exceeds its byte ceiling. For a JSON request body, the
  bound of REQ-01-716 applies and details contain only `limit_bytes`; for an
  object upload, the contracted `byte_size` applies and details are those of
  REQ-01-246." It cites REQ-01-166b, REQ-01-246 and REQ-01-716, and its
  trailer cell gains the new criterion.
- Core 01 reference-pack administration (the paragraph that begins "Action
  routes require an exact path version"). "Administrative JSON bodies and
  upload metadata are each bounded to 65536 bytes inclusive before decoding"
  becomes "Administrative JSON bodies are bounded under REQ-01-716, and upload
  metadata to 65536 bytes inclusive before decoding".
- Core 01 reference-pack error paragraph. `request_too_large` leaves the
  reason list, which then ends "`invalid_reason`, and `reason_too_long`".
- Core 04 REQ-04-053, clipboard item. One added sentence: "The request body
  is bounded first under Core 01 REQ-01-716; the clipboard text bound then
  applies to the decoded text of an admitted body."
- Core 04, a new criterion after AC-671 (AC-673 at the time of writing), with
  a Base claim:

  > For each public operation with a JSON request body, a body one byte longer
  > than the operation's Core 01 REQ-01-716 bound fails with `413`,
  > `error.code = request_body_too_large` and `error.details.limit_bytes`
  > equal to the bound, whether or not the request declares its length, and
  > leaves no mutation, projection, history, idempotency, lock or
  > collaboration effect; a valid body padded with whitespace to exactly the
  > bound is not refused for its size.

Unit **JB-3**, Network Flow NLSpec companion (document version `11.2.0`
today):

- Table 20-B, fixed non-configurable protocol bounds, gains a row: a request
  body is at most 8,388,608 encoded bytes, the Document class of Core 01
  REQ-01-716.
- Table 21-C, precedence 4, becomes: "Undeclared query parameters, body
  presence, the Core 01 REQ-01-716 byte bound, then strict JSON framing." and
  gains the sentence "A body over the bound uses the Core
  `413 request_body_too_large` envelope with `limit_bytes`."
- NF-REQ-020 gains a first step: a body longer than the Table 20-B bound is
  refused under Core 01 REQ-01-716 before any byte of it is decoded.
- `contracts/network-flow/operation-policy.v3.json`: the family `json_body`
  declaration gains `"max_bytes": 8388608`.
- Version. Table 1-A as written classes any changed limit, ordering or error
  selection as a contract-major change, which would move the profile to
  contract major 12 with new schema, identity and fixture identifiers. The
  bound adds no Network Flow route, member, schema, token or error code: the
  rule and the error are Core's. JB-3 therefore adds a Table 1-A row, "A Core
  platform admission rule that applies to every public JSON operation and
  adds no Network Flow route, wire member, schema, state, error code or
  closed token: increment minor version", and moves the document to
  `11.3.0`. This is decision D-6.
- The version moves in five places: the front matter, the §1 status
  paragraph, NF-REQ-181, the Extensions NLSpec pin under EXT-REQ-170, and the
  profile table of Core 00 §4.2. The draft first said four; the `11.2.0`
  adoption showed the Core 00 row. No contract file or Go constant repeats the
  version string.

The Report Composition, Reporting and Reference Pack NLSpecs state no body
size and no `413`, so JB-1 needs no companion in them. B2 confirms that none
of them closes its routes' error sets in a way a Core `413` would contradict.

### 3.6 Workstream B phases

| Phase | Work | Depends on | Exit criteria |
| --- | --- | --- | --- |
| B0 | Decisions D-2, D-3, D-4. Done 2026-12-13. | None | Recorded here. |
| B1 | Sizing. Done 2026-12-13 (§3.4). For each of the 92 operations, derive the largest body its field rules admit (schema limits where the OpenAPI schema is closed, owner rules otherwise) and assign a class. Confirm where `request_too_large` is raised. | B0 | A per-operation table in this file; every finite derived maximum is at most a third of its class bound, or the exception is explained. Decision D-5 asked with the table. |
| B2 | Specification. Done 2026-12-13 (§3.7). JB-1, JB-2 and JB-3 adopted on the owner's word, with the Appendix J record and the Network Flow version change (D-6). Confirm that the Report Composition, Reporting and Reference Pack NLSpecs need no companion. | B1 | `make lint-markdown` passes; counts move by one requirement and one criterion. |
| B3 | Contracts. Done 2026-12-13 (§3.7). Set `max_bytes` on all 79 OpenAPI declarations (58 at 65,536, 12 at 1,048,576, 8 at 8,388,608, 1 at 17,825,792) and on the Network Flow family declaration (8,388,608). Remove `over_bound` from the 12 that carry it and from the declaration schema. Declare `413 request_body_too_large` on every JSON operation. Add the OpenAPI change-set entries. Update `contracts/errors/index.json` if the reference-pack reason goes. | B2 | `make generate` passes; `make source-check CHECK=schema` and `CHECK=generated` pass. |
| B4 | Generators and platform. Done 2026-12-13 (§3.7). Both catalog generators refuse a JSON body declaration without a positive `max_bytes` and refuse `over_bound`. `JSONBodyDeclaration` loses `OverBound` and its type; `validateJSONBody` requires a positive bound; `AdmitJSONBody` always limits the read, checks `Content-Length` first and returns the one platform error. | B3 | No `MaxBytes > 0` branch and no `OverBound` identifier remain in `internal/platform/httpapi`. A planted declaration without `max_bytes` fails generation. |
| B5 | Owners and client. Done 2026-12-13 (§3.7). Remove any owner code or test that expects the old Reference Data or Evidence answers. The web client maps `413 request_body_too_large` to the existing request-failure feedback for paste and bulk mutation. | B4 | `git grep request_too_large` finds only what B1 said stays. Client guard tests on unhandled error keys pass. |
| B6 | Tests. Done 2026-12-13 (§3.7). Platform: over-bound by one byte, at the bound, `Content-Length` over the bound with no body read, and a counting reader that proves the read stops at bound plus one. Conformance: extend the AC-671 matrix in `internal/app/serverprocess/json_body_conformance_test.go` to send the new criterion's two bodies to every JSON operation, inside its registered test. | B4 | Each new check fails against the unchanged platform code (overlay run) and passes with it. |
| B7 | Targeted checks. Done 2026-12-13 (§3.7): `platform.openapi` and `platform.httpruntime` rows, the `app.server` body conformance row, the Reference Data, Evidence, Incidents, Auth and Network Flow route admission rows, the browser rows for paste and bulk mutation, `make lint CHECK=go`, `CHECK=backend-boundary`, `CHECK=types`, and `OPERATION=harness.otel_conformance`. | B5, B6 | All pass. |

Risks:

- A bound set too low refuses real work. B1's derivation and the factor of
  three guard against it, and the paste and bulk rows in B7 exercise the
  largest bodies.
- B1's values for the smaller members come from lookups that were not
  re-read. A wrong one could put an operation in too small a class. B6 sends
  each operation a body at its bound, which does not prove the bound is large
  enough; a wrong class shows only when a real request is refused.
- The platform files re-key most cached units, so B7's rows run cold and the
  final check of §5 is close to a full run.
- Network Flow and Extensions pin each other's document versions. JB-3 moves
  both, in one adoption.
- If workstream B cannot start soon, the pre-session exposure can be narrowed
  with today's vocabulary by declaring 65,536 on `loginLocalUser` and
  `beginEnterpriseAuth`. This is a stopgap and is not part of the plan.

### 3.7 Workstream B record

**B0, 2026-12-13.** The owner answered "Approve D-2 to D-4".

**B1, done 2026-12-13.** §3.4 holds the method, the findings and the tables.

- 79 OpenAPI operations and 13 Network Flow routes are sized or marked open.
- The provisional classes of the first plan were wrong for three operations
  (`patchRecord`, `createViewRow`, `queryWorkbookView`), which is what the
  phase was for.
- Decision D-5 has a revised recommendation. Decision D-6 is new: it was
  found when JB-3 was drafted against the Network Flow NLSpec's Table 1-A.

**B2, done 2026-12-13.** The owner answered "Confirm and adopt" to the
question that named D-5, D-6 and the adoption of JB-1, JB-2 and JB-3.

- Core 01 gains REQ-01-716 with Table 3.3.6-C after REQ-01-715. REQ-01-166b,
  the `request_body_too_large` registry row, and the two reference-pack
  paragraphs point at it; the reference-pack reason `request_too_large` is
  gone from the Core.
- Core 04 gains AC-673 after AC-671, and REQ-04-053's clipboard item says the
  body bound applies before the clipboard text bound.
- The Network Flow NLSpec is `11.3.0`: Table 1-A row, Table 20-B row,
  Table 21-C precedence 4, NF-REQ-020 and NF-REQ-181. The Extensions pin
  (EXT-REQ-170) and the Core 00 §4.2 profile table follow.
- Appendix J holds the record: a §J.1 paragraph and the ledger row "JSON
  request body size classes".
- `make lint-markdown` passes with 1,631 requirements, 681 criteria, 11,601
  pairs and 0 findings: one requirement and one criterion more.
- The Report Composition, Reporting and Reference Pack NLSpecs were not
  re-read for a closed error set that a Core `413` would contradict. Their
  operations pass the conformance row of B6 with the answer declared.

**B3, done 2026-12-13.**

- All 79 OpenAPI declarations carry `max_bytes`: 58 at 65,536, 12 at
  1,048,576, 8 at 8,388,608 and 1 at 17,825,792. The 12 `over_bound` members
  are removed. 70 operations gain an inline `413` response and 9 existing
  `413` responses gain or keep `request_body_too_large`.
- The Network Flow family declaration carries `max_bytes` 8,388,608, and its
  policy schema requires that value.
- `contracts/errors/index.json`: the `request_body_too_large` summary names
  any JSON body, and the reference-pack reason `request_too_large` is removed.
- The 2.0.0 OpenAPI change set replaces 86 entries whose fingerprints moved
  and adds 59 for the new `413` responses: 1,359 entries. The compatibility
  tool passes.
- `make generate` passes (`20261214T031339Z-p88675`), then `make source-check
  CHECK=schema` and `CHECK=generated`.

**B4, done 2026-12-13.**

- Both catalog generators require `max_bytes` to be one of the four class
  bounds and refuse `over_bound` as an unknown member. An OpenAPI operation
  with a JSON body must declare `request_body_too_large` at `413`.
- `JSONBodyDeclaration` has no `OverBound`. `AdmitJSONBody` refuses a declared
  length over the bound without reading, otherwise reads at most the bound
  plus one bytes, and answers `413 request_body_too_large` with only
  `limit_bytes`. `validateJSONBody` refuses a declaration without a bound, and
  one without the `413` declaration where REQ-01-702 governs the codes.
- Network Flow routes are governed by their own error registry, so they
  answer the Core `413` without declaring it. That is JB-3's rule.

**B5, done 2026-12-13.**

- Owner code needed no change: no Go code raised `request_too_large`, and no
  owner reads a JSON body itself.
- Five tests held the old contract and changed. The Incidents body-limit
  cases send 1,048,576 padding bytes, since create and patch are now in the
  Record class. The Reference Data contract test no longer lists
  `request_too_large`. The Auth contract test lists `413` on its 15 JSON
  operations, and the protocol package test lists it on
  `activateReferencePackVersion`. The Incidents bound assertion compared every
  incident operation with the escaped maximum description; it now compares
  create and patch with that body, and close and reopen with the escaped
  maximum reason, which is what each operation can carry.
- The web client needed no change. It decodes any declared code, and a `413`
  falls to the existing terminal request failure. The client already holds
  clipboard text to 8,388,608 bytes before sending.

**B6, done 2026-12-13.**

- Platform (`TestAdmitJSONBody`): one byte over and exactly at the bound; the
  excess precedes every malformed class; a declared length over the bound is
  refused with no byte read; an undeclared length is read to the bound plus
  one; a read that fails one byte over the bound is the excess.
- Projection (`TestGeneratedContractOperationCatalogIsClosed`): every public
  JSON operation carries the bound of its Table 3.3.6-C class, and every named
  operation exists.
- Conformance (`TestJSONBodyAdmissionConformance`, AC-673): for each of the 92
  operations, the valid body padded to one byte over the bound fails with
  `413` and `limit_bytes`, with the length declared and undeclared, and
  leaves no effect; a duplicate-member body at exactly the bound fails as a
  duplicate, not for its size. The valid body at exactly the bound is sent in
  the retry phase for idempotent operations and in a last phase for the rest,
  and is not refused for its size.
- Proof that the checks detect defects: seven planted defects in the reader
  each fail `TestAdmitJSONBody`; three wrong bounds in the generated catalogs
  each fail the projection check; a planted extra detail fails the
  conformance row on the over-bound variants (`20261214T032642Z-p66733`). All
  were overlay or restored runs; the platform file's digest matched after.
- The passing conformance run's error-code coverage artifact shows
  `request_body_too_large` exercised at `413` on all 79 OpenAPI JSON
  operations. Network Flow routes are outside that artifact.

**B7, 2026-12-13.** All pass:

- `platform.openapi` rows for the two generator tests and the catalog test
  (`20261214T032249Z-p59249`); `platform.httpruntime` body admission
  (`20261214T032505Z-p65494`).
- `app.server` body conformance (`20261214T032508Z-p65663`, 78 s).
- Incidents create row (`20261214T032839Z-p69146`); Reference Data contract
  row (`20261214T032850Z-p69693`).
- `make lint CHECK=go`, `CHECK=backend-boundary`, `CHECK=types`
  (`20261214T032855Z-p69948`, `20261214T032859Z-p71050`,
  `20261214T032950Z-p83937`).
- `make test-slice OPERATION=harness.otel_conformance`
  (`20261214T033021Z-p84475`).
- Not run as separate rows: the Evidence, Auth and Network Flow admission
  rows and the browser rows for paste and bulk mutation. The check of §5 V2
  covers them.

**V2, 2026-12-13.** One `make check` ran after both workstreams
(`20261214T033040Z-p85283`, 442 s): 391 of 397 units and 1,974 of 1,980 rows
passed. The six failed rows:

- Three held the old contract and are repaired (B5): the Auth contract row
  (`20261214T034142Z-p38930`), the Incidents admission row
  (`20261214T034147Z-p39254`) and the protocol package bindings row
  (`20261214T034153Z-p39585`) pass on their own. The check was not repeated.
- Two failed on one static finding from commit `0f44dc697`:
  `apps/web/e2e/measurement/envelope-rollback.spec.ts:778` branched on an
  attribute snapshot (`web-e2e-snapshot-conditional-boundary`). The rows are
  the frontend import boundary row and the protocol package browser-bundle
  row. Repaired on request, 2026-12-13: History opens on that page load and
  the disclosure is uncontrolled, so the step now waits for the collapsed
  state and opens it. Both rows pass (`20261214T034750Z-p55839`,
  `20261214T034751Z-p55952`), as do `make lint CHECK=frontend-boundary` and
  `CHECK=protocol` (`20261214T034652Z-p52468`, `20261214T034701Z-p52982`).
  The three browser measurement rows that execute the spec pass with the
  edit (`20261214T034807Z-p56346`).
- One failed on a count from commit `0f44dc697`:
  `TestMappingSelectApplyCreatesTimelineRows_Integration` expected four
  mutations in a Timeline import's change set and found eight. That commit
  added `insertMentionCreateMutationEntriesTx`
  (`internal/modules/timeline/mentions_collections_store.go`), which records
  a create mutation for each Mention a row creates; the import creates four.
  Repaired on request, 2026-12-13: the test now counts each kind (two
  `timeline_record`, four `entity_mention`, two `record_tag`) and the total
  of eight. The row passes, executed and not from cache
  (`20261214T034641Z-p51707`).

After the repairs, `make lint CHECK=go`, `CHECK=types` and `CHECK=frontend`
pass (`20261214T034202Z-p40047`, `20261214T034213Z-p43107`,
`20261214T034239Z-p43866`).

**V1, 2026-12-13.** After the repairs, `make test-slice SUITE=beyond-check`
ran the rows that only `ci` runs: 754 of 754 pass
(`20261214T035240Z-p68461`, 1,001 s). It ran as the whole suite, not as an
affected selection, because the generated operation catalog and the JSON
reader key most units.

**V2 repeated, 2026-12-13.** A second `make check` passes with all 1,980 rows
(`20261214T040939Z-p62584`, 159 s; 326 units from the exact cache, 40
executed).

**H2, 2026-12-14.** At the owner's request both workstreams went to `main`
in one commit, together with the Core wording work then in the tree, not as
the two commits planned in §5.

Not done: V3 (release rows).

## 4. Sequencing

- A and B are independent in code. A touches only Revisions; B touches the
  platform, the generators, contracts and the web client.
- They share the specification files (Core 04 criteria, Appendix J). Do the two
  adoptions in one documentation pass, or A first, so criterion numbers are
  assigned once.
- Order: A0 and B0 together; A1 while B1 runs; A2 to A4; then B2 to B7. A is
  small and removes a trust decision; B is larger and waits on B1.
- Core 00 and Appendix J hold another session's uncommitted edits. Append
  after them, and commit only this plan's lines.
- No source edits while a harness run is in flight.

## 5. Final validation and handoff

| Step | Work | Exit criteria |
| --- | --- | --- |
| V1 | `make test-affected` with a `CHANGES` file of each workstream's paths, to find `ci`-only rows the targeted rows missed; run those rows. | Every affected row has a passing run. |
| V2 | One `make check` after both workstreams, because B changes files most units read. | Pass. A failure is investigated on its own row before any rerun. |
| V3 | Release-only rows are outside both affected sets. Run the Incident Bundle and browser release rows that exercise import and paste only if the owner asks for release acceptance. | Recorded as run or as not requested. |
| H1 | Update this tracker: decisions with dates and the owner's words, each phase's run roots, and what was not verified. Add a pointer from the Revisions tracker's open items. | Both trackers agree. |
| H2 | Two commits, one per workstream, each with its specification, contract, code and test changes together. | The tree holds no part of either workstream uncommitted, and no other session's lines are included. |
| H3 | Report: changes, commands and results, checks skipped and why, and the effect on development databases that hold an oversized change set. | Delivered with the last commit. |

## 6. Out of scope

- A link from a rollback change set to the one it reversed. Under A-1 nothing
  needs it. It may be worth having for History display, as its own proposal.
- A time bound on request bodies (§3.1, not examined).
- The three test-route body readers already recorded as harness defects in the
  Revisions tracker (40-A).
- The Evidence case of review finding 1 (two row restores that contend for one
  Blob).
- Places where, by the B1 lookups, the code does not enforce a field limit the
  specification states. None was confirmed by a second reading:
  - Host and Identity scalar fields have no length check
    (`entities/hostidentity/patch_api.go`). Proposed unit HI-1 in Core 01
    already addresses their string contracts.
  - Assessment `rationale` is bound to `multiline_body_v1` and has no length
    check (`assessments/admission/create.go`).
  - `client_txn_id` has no length limit outside incident routes, note
    associations and Network Flow indicator links.
  - `cancelJob` `reason`, the indicator interval's `assessor` and `rationale`,
    and view filter value lists have no limit.
  - Report Composition checks speaker notes against 5,000 scalars where its
    NLSpec points to Reporting's 10,000 and 25,000; identifiers typed as at
    most 128 scalars are not length-checked; the OpenAPI `selection_rule`
    shape differs from the one the code admits.
  - Network Flow admits up to 1,000 `row_refs` on an indicator link where its
    NLSpec says the configured `max_binding_source_row_refs` (default 16).
  - An over-length fill-down `value` in `applyWorkbookBulkMutation` may answer
    500 instead of 400.
  - Contracts that trim before counting admit unlimited surrounding
    whitespace. The body bound now caps it.
