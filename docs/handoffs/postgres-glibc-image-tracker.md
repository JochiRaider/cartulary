# PostgreSQL glibc image and builtin collation

Status: implemented on 2026-12-10 (commit `c062e106e`). Section 6 holds the
validation record. The specification units in section 4 were adopted on
2026-12-10.

## 1. Decision

On 2026-12-10 the maintainer instructed: "Switch everything over to a glibc
PostgreSQL image and create the cluster with a byte-order collation and move
data in through a logical restore".

- Every pinned PostgreSQL image changes from
  `docker.io/library/postgres:18.6-alpine@sha256:d3e1620b…` (musl) to
  `docker.io/library/postgres:18.6@sha256:e3d24f69…` (Debian 13, glibc 2.41).
  The server stays exact PostgreSQL 18.6.
- Every cluster is created with
  `--locale-provider=builtin --locale=C.UTF-8`. The database default collation
  is PostgreSQL's own `C.UTF-8` locale: text orders by Unicode code point,
  which is UTF-8 byte order, whatever C library the image carries.
- A data directory created before the switch is never opened by the new image.
  Its data moves into a freshly created cluster by a logical dump and restore.

## 2. Why

**The image.** PostgreSQL frees its per-row memory after every row. musl's
allocator returns each freed block to the kernel, so a wide `COPY` maps and
faults fresh pages for every row. Measured on 2026-12-10 with the 400,000-row
Network Flow import (NF-REQ-171a, 30 s default budget):

| Measurement | Alpine (musl) | Debian (glibc) |
| --- | --- | --- |
| Server-side load of the 400,000 rows, standalone | 16.7 s | 10.6 s |
| Page faults during that load | 1.8 million | under 10 |
| Capacity row, source pass (`pg-image-trial-*-20261210a`, `b`) | 21.5 to 21.7 s | 18.3 to 18.4 s |
| Capacity row, whole row | 34.7 to 35.7 s | 29.1 s |

**The collation.** Both images name the default database collation
`en_US.utf8`. musl orders it by bytes and records no collation version. glibc
orders it linguistically. Three consequences follow:

- 205 of the schema's 632 indexes have a key under the database default
  collation. A glibc server that opens a musl-created directory starts without
  a warning and then misreads those indexes. On a 20,000-row probe, primary-key
  lookups found 7,197 keys and re-inserting every key stored 13,750 duplicates.
- Core 01 requires code-point order for served keys ("never by locale
  collation"). Under musl a default-collation sort met that rule by accident.
  Under glibc's `en_US.utf8` it would not.
- A database's locale provider cannot be changed in place, so no in-place
  conversion exists. The only route is a new cluster and a logical move.

The builtin `C.UTF-8` locale keeps the order musl gave, makes it independent
of the C library, and records the provider in the catalog
(`pg_database.datlocprovider = 'b'`), so a connection can verify it.

## 3. What changed

| Area | Change |
| --- | --- |
| Harness cluster (`internal/testutil/pgcontract/cluster.go`) | Image and `initdb_arguments`. The provisioning digest covers both, so every seed is rebuilt. |
| Harness verification (`pgcontract/steps.go`, `pgservice`, `pgtest`) | `server_facts` reads the collation. `VerifyServer` refuses any other with `ErrDatabaseCollationMismatch`. |
| Production admission (`internal/platform/postgres/postgres.go`) | Each new connection also verifies the collation. Failure reason `postgres_database_collation_mismatch`, after the `lz4` fact and before `postgres_admission_failed`. |
| Deployment and development stacks (`deploy/mvp/docker-compose.yml`, `docker-compose.dev.yml`) | Image, `POSTGRES_INITDB_ARGS`, and the data volume keys: `cartulary-postgres-data-v18-cutf8` and `postgres-data-v18-cutf8`. |
| `make postgres-baseline-reset` | The `-v18` keys join the PostgreSQL 16 keys as retired. The fact check reads the collation. Its local login now matches the cluster's peer rule: it named a role the cluster does not have, so a real reset failed at the fact check. |
| Release smoke (`tools/release-evidence/check-standup-package-smoke.sh`) | The engine fact check reads the collation. |
| Startup diagnostic (`pgservice/endpoint_diagnostic.go`) | The listener probe no longer names `/bin/busybox`, which the Debian image lacks. |

Two mechanisms keep an old data directory away from the new image. The volume
key differs, so neither stack attaches a pre-switch volume. Admission refuses a
database whose collation is not the builtin `C.UTF-8` locale, so a cluster that
is attached by hand, or provisioned outside these stacks, fails at startup
before any statement runs.

Not changed: the schema, `PGDATA`, the parent mount, the fixed roles, the
`pgcrypto` and `citext` prerequisites, and the claim benchmark profile, which
already names a glibc host.

## 4. Specification units

Adopted on 2026-12-10 by the maintainer's answer "Adopt all three". Core 04
REQ-04-153 and the Testing Harness NLSpec hold the adopted text, and Core 00
section 1 holds the record. The blocks below are kept as drafted. PG-1 and
PG-2 hold together: the admission reason refers to the creation rule. PG-3
depends on both.

### PG-1. Core 04 REQ-04-153: cluster creation

> **Adopted 2026-12-10: unit PG-1.** In the paragraph that begins "Every
> environment's administrator or harness provisioning MUST create a fresh
> exact PostgreSQL 18.6 cluster", after the `lz4` clause, add: "a database
> default collation of PostgreSQL's builtin `C.UTF-8` locale (locale provider
> `builtin`), so that text orders by Unicode code point independently of the
> server's C library,".
>
> On adoption, replace "Existing PostgreSQL 16 data directories are
> unsupported and MUST NOT be attached, translated, or retained as rollback
> state." with: "Existing PostgreSQL 16 data directories, and PostgreSQL 18.6
> data directories whose database default collation is not the builtin
> `C.UTF-8` locale, are unsupported and MUST NOT be attached, translated, or
> retained as rollback state."

### PG-2. Core 04 REQ-04-153: admission

> **Adopted 2026-12-10: unit PG-2.** In the closed resolver failure
> precedence list, insert after item 10: "11. the connected database's default
> collation is not PostgreSQL's builtin `C.UTF-8` locale:
> `postgres_database_collation_mismatch`;" and renumber
> `postgres_admission_failed` to 12.
>
> On adoption, in the sentence on newly created or recycled physical
> connections, replace "`data_checksums=on`, and `lz4` TOAST compression
> support" with "`data_checksums=on`, `lz4` TOAST compression support, and
> the builtin `C.UTF-8` database default collation".

### PG-3. Testing Harness NLSpec

> **Adopted 2026-12-10: unit PG-3.** In the paragraph that begins "The
> disposable PostgreSQL migration capability MUST use", after "with data
> checksums enabled", add: ", the builtin `C.UTF-8` database default
> collation".
>
> In section 13.2.1, replace "legacy/current PostgreSQL volume labels" with
> "retired and current PostgreSQL volume labels". In the
> `postgres-baseline-reset` row of the section 4.3 public target registry,
> replace "legacy/current PostgreSQL volumes" with "retired and current
> PostgreSQL volumes".
>
> In TH-HARNESS-AC-095, replace "incompatible engine, checksums-off, stale
> PostgreSQL 16 state" with "incompatible engine, checksums-off,
> other-collation, stale PostgreSQL 16 state".

## 5. Existing data

No release has shipped and no deployment retains backups, so no product
conversion path is added. The deployment guide's rule stands: a previous
database remains an artifact of its release.

The one existing data directory is the development stack's volume on the
maintainer's host, `cartulary_postgres-data-v18` (created 2026-09-04, last
used 2026-11-22, migration version 29). Its `cartulary` database moves by
`pg_dump` from the old image and `pg_restore` into the new cluster. The old
volume is left in place. Record: section 6.

## 6. Record

Validated on 2026-12-10 in a session worktree at `4c92ea8f8` plus this change.
Each run had its own run id, and no other checkout's harness run overlapped
any of them.

| Run id | Command | Result |
| --- | --- | --- |
| `pgswitch-v-lint-markdown-20261210a`, `b` | `make lint-markdown`, before and after this record | Pass |
| `pgswitch-v-lint-go-20261210a` | `make lint CHECK=go` | Pass, from the exact-key cache |
| `pgswitch-v-lint-shell-20261210a` | `make lint CHECK=shell` | Pass |
| `pgswitch-v-generated-20261210a` | `make source-check CHECK=generated` | Pass |
| `pgswitch-v-lint-boundary-20261210a` | `make lint CHECK=backend-boundary` | Pass |
| `pgswitch-v-platform-postgres-20261210a` | `make test-slice OWNER=platform.postgres` | Pass, 7 rows, from the exact-key cache |
| `pgswitch-v-platform-postgres-fresh-20261210a` | The same with `CARTULARY_HARNESS_CACHE_MODE=off` | Pass, 7 rows executed |
| `pgswitch-v-harness-browser-pg-20261210a` | `make test-slice OWNER=harness.browser` with the PostgreSQL contract, template preparation and published transport rows | Pass, 3 rows |
| `pgswitch-v-standup-package-20261210a` | `make test-slice OWNER=harness.release ROWS=harness.release.behavior.standup_package` | Pass |
| `pgswitch-v-check-20261210a` | `make check` | Exit 2. All 1,966 rows passed and 393 of 394 units passed. The failed unit is `harness.go_vulncheck`: see below. |
| `pgswitch-v-beyond-check-20261210a` | `make test-slice SUITE=beyond-check` | Pass, 754 rows |
| `pgswitch-v-reset-dryrun-dev-20261210d`, `e` | `make postgres-baseline-reset CARTULARY_CLEANUP_DRY_RUN=1 POSTGRES_BASELINE_PROFILE=dev`, in the worktree's own Compose project and under the project name `cartulary` | Pass. Under `cartulary` the preview lists `cartulary_postgres-data-v18` for removal. |

**The `make check` failure.** `govulncheck` reads the live Go vulnerability
database. The copy it fetched was last modified at 2026-12-10T21:46:02Z and
holds ten blocking advisories against versions this change does not touch:
the Go 1.27.4 standard library (fixed in 1.27.5), `go-jose` v4.1.4, `etree`
v1.7.0 and `golang.org/x/net` v0.62.0. No advisory trace passes through a
changed line, and `go.mod`, `go.sum` and the pin registry are unchanged. A
check in the main checkout at 18:04Z the same day ran the scanner against the
2026-12-04 database and passed. The pins need their own change.

**Negative proofs.** Two temporary mutations, each reverted. `git diff` hashed
the same before and after each one.

- Harness refusal (`pgswitch-v-mutation-libc-20261210a`): the builtin-locale
  arguments were removed from `initdb_arguments` and
  `platform.postgres.integration.fresh_fixture_admission` was run. It failed
  as required. The cluster started, then readiness refused it at the
  `security_capability` stage with `capability_rejected`, on the first attempt
  and without a retry. The readiness diagnostic never publishes the reason
  text. A cluster created by hand with the same arguments reports `f` for the
  collation in `server_facts` and passes the other three facts, so the
  collation is the one fact refused.
- Production admission (`pgswitch-v-mutation-admission-20261210a`): the same
  mutation, with `VerifyServer`'s collation refusal also removed, and
  `platform.postgres.integration.purpose_identity_roles_and_acl` run. It
  failed as required, with the production reason: "open postgres template:
  postgres_database_collation_mismatch".

**Measurement of the committed configuration.** The table in section 2
compares the images alone. With the builtin `C.UTF-8` collation as well, the
capacity row's source pass took 17.8 to 17.9 s and the whole row 28.2 to
28.5 s (`pg-image-trial-glibc-cutf8-20261210a`, `b`). Inside `make check`,
beside the rest of the suite, the pass took 21.4 s.

**Existing data.** Moved on 2026-12-10, after the commit. The old volume was
copied and the copy started with the Alpine image, `pg_dump` wrote the
`cartulary` database in custom format, and `pg_restore` loaded it in one
transaction into the development stack's own `postgres` service on the new
image. The new volume is `cartulary_postgres-data-v18-cutf8`.

- All 165 tables (126 rows) have the same per-table content digest as the
  source.
- Roles, memberships, grants, default privileges, sequence values and the
  definitions of indexes, triggers, functions and columns are identical.
- One of 2,449 constraints deparses differently and means the same:
  `extension_staged_objects_operation_ck` was written as `(a AND b) AND c` and
  reads `a AND b AND c` after the restore.
- `bt_index_check` with the heap check passed on all 624 B-tree indexes.
- The developer runtime and migration certificates log in over TLS.

`cartulary_postgres-data-v18` is left in place and was never opened by the new
image. `make postgres-baseline-reset` with the `dev` profile removes it, as the
preview above shows.

**Locale-dependent SQL.** Text classes and case mapping come from the database
locale, so they were compared over every code point between the old cluster
(musl `en_US.utf8`) and the new one (builtin `C.UTF-8`). `[[:cntrl:]]`, which
27 CHECK constraints use, is identical. `[[:space:]]` gains U+00A0, U+1680,
U+2007 and U+202F; no current migration uses it. `lower()` differs on 96 code
points and `upper()` on 97, none of them ASCII: `upper('ß')` now stays `ß`.
