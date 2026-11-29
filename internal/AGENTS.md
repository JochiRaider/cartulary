# Backend Instructions

Supplement the [root procedure](../AGENTS.md) for backend work. Paths below are repository-relative.

- Keep `cmd/*` composition-only and `internal/app/*` responsible for application assembly. `internal/modules/*` owns domain, application, and owner-specific supporting-subsystem logic. `internal/platform/*` owns transport and runtime plumbing, including configuration, storage adapters, auth primitives, and job shells.
- `internal/app/server`, `internal/app/migrate`, and `internal/app/operator` are the exact facades for matching `cmd/*` roots. The `internal/app` root is not a Go package.
- `internal/app/rendersandbox` is the isolated launch facade for `cmd/render-sandbox`; it assembles only the platform renderer confinement primitive and must not load application configuration or credentials.
- `internal/app/revisionassembly` aggregates source-owner revision contributions and injects platform dependencies. Source owners construct providers; Revisions validates the complete catalog and owns generic coordination.
- `internal/app/serverprocess` is process-level test evidence, not production assembly. Reusable application test composition belongs in `internal/testutil/appsupport`; reusable backend harnesses and fixtures belong in `internal/testutil/*`.
- Non-nil `server.Options.Postgres` and `server.Options.ObjectStore` are borrowed. The server closes only resources it creates, in reverse acquisition order; `Runtime.Close` is idempotent.
- `internal/platform/postgres/dbport` owns the narrow `DB` port independently of connection implementation. `internal/platform/postgres` owns settings/binding resolution, connectivity, and PostgreSQL telemetry—not a generic transaction lifecycle facade. Network Flow owns its private transaction helper over `dbport.DB`.
- `internal/modules/database_migrations` owns migration lifecycle mechanics over already-opened handles, not connectivity, secrets, generic query/transaction ports, source-owner schema meaning, or authored SQL. `db/migrations` and `db/queries` contain authored SQL inputs.
- A Go test or test-support package names repository files through `internal/testutil/checkout` (`checkout.Path(t, "contracts/...")`), not through `runtime.Caller`, a `go.mod` walk, or a path that climbs from the package directory. A repository file read at run time outside the package's own directory is also declared beside the read with a `//cartulary:reads <repository path>` line comment. Runtime Go files hold no such directive: code that reads repository files at build or test time lives in a tool or in test support.
- Harness development under `internal/testutil` also uses the [tooling instructions](../tools/AGENTS.md).
