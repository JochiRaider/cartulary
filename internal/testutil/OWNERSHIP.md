# internal/testutil Ownership

`internal/testutil` is shared test infrastructure, not a product module. New
product-domain helpers should not be added here by default.

Composed Postgres, object-store, and application test-server startup is owned
by `internal/testutil/appsupport`, over the in-process application server in
`internal/testutil/appserver`. Owner-local helpers select dependencies,
privileged route mode, and semantic fixtures while reusing that composition
boundary.

Only these two packages link the application (`internal/app/server`). A helper
that does not need a running application lives in a package that does not
import it, so a test that never starts the application does not link it:
`httptestx` for HTTP requests and envelopes, `storesupport` for store-level
fixtures and platform settings, and `workbooksupport` for owner construction.
`tools/backend_module_boundaries.json` keeps `internal/platform` off the two
application packages and lists the packages that may import the application.

Retained shared helper families:

| Package family | Owner posture |
| --- | --- |
| `appserver` | The in-process application test server: startup, privileged test-route mode, test clock, and the capabilities it exposes to tests. |
| `appsupport` | Shared application composition over PostgreSQL, object-store, and server test infrastructure. |
| `authcookietest` | Shared auth-cookie assertion helper over platform auth cookie names. |
| `checkout` | The one way tests and test support find the repository checkout and name its files; it has no fallback outside a checkout. |
| `configtest`, `diagnosticstest`, `processtest` | Platform/runtime diagnostics and process harness support. |
| `auditassert`, `contractassert`, `securityassert` | Owner-neutral mutation/audit, protocol-contract, and recursive secret-safety assertions. |
| `fixtures`, `golden` | Shared fixture and golden facades for bootstrap, config, HTTP envelope, WebSocket, and adopted OTel evidence; new product-semantic data is not admitted here. |
| `httptestx` | Shared request, HTTP-envelope, poll, and lock-wait support with no application dependency; NT-02 and NT-03 remove implicit privilege and product-semantic assertions. |
| `pgschema`, `pgtest`, `s3test`, `suiteservices`, `testcontainersx` | Platform service, storage, and suite lifecycle infrastructure. |
| `storesupport` | Store-level fixtures (transaction-scoped store, incident and membership seeding, counts) and platform settings, with no application server. |
| `workbooksupport` | Workbook owner construction and store-level owner assertions over the assembly packages, with no application server. |
| `wstest` | Generic WebSocket client/assertion infrastructure. |

Current owner-local support families:

| Owner | Current posture |
| --- | --- |
| Auth | Enterprise-auth, bootstrap, auth-flow, route-inventory, and store helpers under owner-semantic support packages. |
| Incidents | Incident scenario, route-inventory, mutation, fault, and store helpers under owner-semantic support packages. |
| Timeline and Collaboration | Timeline scenario/store assertions and generic incident WebSocket lifecycle support under owner-semantic support packages. |
| Workbook and Records | Workbook scenario/route helpers and record fixture/assertion/store support under owner-semantic support packages. |

Owner-local support packages are private implementation details. Phase labels
remain valid in test IDs and accounting, but they do not establish package or
symbol compatibility. New product-semantic helpers must use an owner and
responsibility name and must be registered in the canonical test-support
inventory introduced by NT-05.

The controlling migration artifact is
`docs/handoffs/test-util-module-refactor-tracker.md`.
