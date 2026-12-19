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
