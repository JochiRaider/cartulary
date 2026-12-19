# Entity candidate discovery

This package owns the non-mutating source read for `listEntityCandidates`.
Core 01 REQ-01-676 defines eligibility, matching, ordering and pagination. Routes
own authenticated incident admission, list-query parsing and opaque cursors;
the application composition root injects this narrow reader. No workbook
projection, mutation store or inspector presentation dependency is required.

Each page starts at the entity-view keyset boundary. Browsing uses a single
limited read. Search orders eligible entities once and fetches up to 100 rows
at a time from a forward-only PostgreSQL cursor. The outer projection loads
active aliases and eligible preserved identifiers after ordering. A read-only
transaction holds one connection during the scan and closes the cursor before
the route rechecks access. No database state persists between page requests.

Search stops after one lookahead match, exhaustion or cancellation. A sparse
search may still read every eligible row. It never resolves, reuses, creates,
merges or emits revisions. Existing indexes suffice without a migration.

The typed discovery projection is `contracts/entities/candidate-discovery.v1.json`.
API and integration coverage routes through `module.entities`; use the current
repository task guide. Ship the additive endpoint before the frontend consumer;
roll back the frontend before removing the endpoint.
