# Identity comparison follow-on

Recorded on 2026-12-18 for the Identity, Entities and Parties owners, with
rollback and database owners consulted. This is O-1 from the [report builder
follow-on](report-builder-follow-on-remediation-tracker.md#59-outside-this-plan).
Q-6 keeps it separate. No change to identity semantics or stored keys has
been authorized here.

## Decision needed

Decide which differences in spelling identify the same user, email address
or alias for each operation. Start with [Core 01](../spec/01_architecture_storage_and_view_contracts.md)
REQ-01-504 and the [Parties tracker](parties-module-refactor-tracker.md).
Review SP-1 against the current adopted contracts. Workbook matching uses
`fold.v1` for discovery. A match there grants no authority to merge identities.

## State on 2026-12-29

The owner was asked again while unit SC-1 of the
[cross-owner tracker](cross-owner-residual-gaps-tracker.md) was adopted, and
answered "Keep it separate (Recommended)". The registry of string contracts
therefore states how text is normalized and checked, and not how two values are
compared. The rules in use, and what each treats as equal, measured over every
Unicode scalar after NFC with Go's tables and PostgreSQL 18.6 under the
product's `C.UTF-8` locale:

| Rule | Used by | Scalars it treats as equal |
| --- | --- | --- |
| `A` to `Z` only | Party email claims, in Go and SQL | 26 pairs |
| Database `lower()`, through `citext` | `users.email`, `entity_aliases.normalized_text`; Go's `strings.ToLower` beside it for membership by email | 1,444 groups in the database, among them `İ` with `i` and `I` |
| Full case folding of REQ-01-488 | Tag label keys, in Go and SQL; Workbook sorts, filters and auto-resolution | 1,473 groups, among them `ß` with `ss`, `ſ` with `s` and `ﬁ` with `fi` |

- Go's `strings.ToLower` and the database's `lower()` differ for 28 capitals
  that Unicode 17 added (`U+A7CE`, `U+A7D2`, `U+A7D4`, `U+16EA0` to
  `U+16EB8`). By reading, adding a member by an email address with one of them
  finds the account and then fails its second comparison; not run.
- `Ä` and `ä` in an address are one account and two Parties.
- The first Unicode merge that reaches an ASCII letter under `lower()` is `İ`;
  under full folding it is `ſ` and the seven Latin ligatures.
- No stored key changed. A proposal for each contract, not adopted: `A` to `Z`
  only for `email_address_v1`, as unit SP-1 of the
  [Parties tracker](parties-module-refactor-tracker.md) drafts it, and full
  folding for `tag_label_v1` and `alias_text_v1`. The first conflicts with the
  words "or letter case" of AC-311 for letters outside ASCII. Either change
  needs a migration for the unique indexes of `users` and `entity_aliases`.

## Work and acceptance

1. Inventory reads, writes, uniqueness constraints and replay. Include
   `users.email`, `identities.email`, `entity_aliases.normalized_text`, Party
   email claims and the rollback provider's alias lookup. Compare `citext`,
   explicit lowercasing and ASCII-only comparison on the pinned database.
2. Record candidate equivalence classes and counts in a read-only audit.
   Include ASCII case, dotted I, sharp s, Cherokee, normalization variants
   and existing aliases. Keep raw addresses out of shared diagnostics.
   Stop on collisions. Obtain an owner decision for each ambiguous class
   and for the treatment of the email local part and domain.
3. Adopt the selected rules before implementation. If keys change, plan
   versioned keys and indexes, backfill, conflict handling, rollback and
   separately authorized migrations. Preserve stable identifiers and
   historical references.
4. Verify sign-in and account recovery resolve the same principal, alias
   lookup agrees with uniqueness, and Party claims, merge, inverse history
   and restore round-trip. Show that collisions fail without linking accounts
   or granting access. Hand off audit counts, decisions and rollback evidence.
