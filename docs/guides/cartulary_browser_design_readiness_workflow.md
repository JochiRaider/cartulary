# Cartulary Browser Design Readiness Workflow

**Status**: Implementation-support guide. Reviewed against the September 2026
application and harness owners.

**Authority**: Adopted subsystem NLSpecs and Core 00–04 own product behavior.
[Design direction](../design.md) owns presentation within its stated boundary;
[domain vocabulary](../domain.md) owns vocabulary and owner navigation.
The [Testing Harness NLSpec](../testing-harness-nlspec.md) owns execution and
artifact mechanics. This guide supports human design review; it does not establish
Base/extension conformance, release readiness, or Core 05 publication claims.

## Prepare and start a review

### Agent-facing private review

The UI-review interface uses the pinned Playwright API, Sharp and axe. Run
`make doctor` to inspect readiness and `make bootstrap` to install missing pinned
dependencies. Review commands never install tools. The supported qualification is
Linux x64 on WSL2, Node 24.15.0, Playwright 1.63.0 / Chromium 1243,
Sharp 0.35.4 and axe 4.13.0. Optional OCR, Python, video and hosted analysis are
outside this workflow.

Seeded review validates the installed pins and installation proof, builds the
sealed frontend and current backend helpers, then starts isolated services. It
does not require a prior smoke run. Empty reuse caches trigger validation and
source builds; they do not imply a missing installation. Ordinary review never
installs packages, downloads tools/browsers, or pulls service images. Use the
closed recovery guidance printed with the failure's phase, subject, and condition.
A missing or stale frontend installation proof requires `make bootstrap PART=frontend`.

Command results and receipts use v2; browser action requests and bundles use v5.
The action contract takes `zoom` with `percent` of 100, 125 or 200, `text_spacing`
and `diagnostic_snapshot`, and adds `hover` and `hold_writes`. `hover` rests the
pointer on a target, so a capture shows its hover state. `hold_writes` withholds
write responses from the page, so a capture shows the state while a write is in
flight. Each capture records the pointer state and whether writes were held.
Capture and analysis requests and locators retain their existing versions.
Before upgrading or rolling back, stop each active session
through its exact locator using the currently running implementation and confirm
complete cleanup. Upgrade producers and consumers together, run explicit setup
when requested by readiness, then start fresh sessions. Never translate historical
receipts or remove unresolved ownership proof to complete a cutover.

Start one foreground session and keep its terminal open:

```bash
make ui-review
```

The default `seeded` mode shares preparation and teardown with the interactive
design-review helper below. It owns fresh services and a sealed frontend. Its
profile defaults to `network_flow_claimed`; `REVIEW_PROFILE=default` selects the
comparison profile. Use the exact printed `UI_SESSION` path in a second terminal.
Do not locate sessions or artifacts by choosing the newest directory.

The other modes are explicit:

```bash
make ui-review UI_MODE=dev UI_ORIGIN=http://127.0.0.1:5173
make ui-review UI_MODE=artifacts
```

Dev mode borrows only that reachable loopback origin. It creates an isolated
browser context, leaves service/data lifecycle with the developer, and labels
captures `live_unattested`. Browser-free artifacts mode needs neither Docker nor
an installed browser. It imports exact selected PNGs or current canonical visual
evidence. `REVIEW_PROFILE` is invalid in both modes. Stop does not modify borrowed
inputs or development services.

Create request files outside documentation paths, with directories 0700 and files
0600. Treat request text and returned paths as private. For example, a snapshot
request is:

```json
{"schema_id":"cartulary.ui_review_action.v5","expected_epoch":0,"action":"snapshot","parameters":{}}
```

Submit it using `make ui-browser UI_SESSION=<exact-session.json>
UI_REQUEST=<private-request.json>`. For finite commands,
`CARTULARY_OUTPUT_MODE=machine` emits exactly one result object. Use its current
epoch in the next action/capture request. Element references come only from a
snapshot and expire after action admission, navigation or another snapshot.
Targets may also be exact test IDs or exact role/name pairs. Zero or multiple
matches fail; the interface never selects a first match. After an action timeout,
take a fresh snapshot before deciding what to do next; never blindly replay an
action with uncertain effects.

For a bundled-CLI accessibility snapshot of the current page, submit the same
`ui-browser` command with a request containing `action: "diagnostic_snapshot"`
and `parameters: {}`. It preserves the epoch, existing actionable references,
focus, scroll and viewport. Read its text through the returned observations link.
CLI reference labels in that text are diagnostic only: obtain actionable
Cartulary element references with the ordinary `snapshot` operation. Artifact
mode rejects browser diagnostics. A diagnostic failure is an explicit failure.

The private adapter binds the owned browser, attaches, snapshots and detaches for
one operation. It does not expose upstream commands, profiles, endpoints or
configuration. No global package or upstream agent skill is needed. Do not invoke
the bundled CLI directly against review or canonical-renderer endpoints. All CLI
output expires with session detail; stop and recovery use the same exact locator.
A failed diagnostic may leave one bounded private troubleshooting record until
session stop. Keep that detail out of retained logs and shared findings.

For an intentional future dependency upgrade, amend the owner and renderer
profile first, then use `make frontend-lockfile-update` and `make bootstrap PART=frontend`.
The ordinary install stays frozen. `make bootstrap PART=browser` installs the matching
browser and renderer image. Stop live sessions before replacing their toolchain;
never carry browser state through a cutover. Use `make help ALL=1` for current setup
and qualification routing.

The page capture request below defaults to the viewport and includes advisory axe
analysis. It observes rendered nodes without moving focus or scrolling. Reveal
virtualized content with an explicit browser action first.

```json
{"schema_id":"cartulary.ui_review_capture_request.v1","source":"page","expected_epoch":0}
```

Use `make ui-capture UI_SESSION=<exact-session.json>
UI_REQUEST=<private-capture.json>`. For imports, use either
`{"schema_id":"cartulary.ui_review_capture_request.v1","source":"image","path":"/private/reference.png"}`
or the canonical variant with `source="canonical_visual"`, exact `run_root` and
`capture_id`. Imports accept the current reconciliation v4 and exact declared
capture/test-result association, including structurally valid failed diagnostics.
Expected-only evidence remains `no_actual`; it supports reports, not analysis
requiring a primary image. No old schema translation or filename guessing occurs.

Capture and analysis return a `kind: "bundle"` private reference to the exact
manifest. Read it before opening an image: select a non-null component (actual or
original, or expected for expected-only evidence) or a `derived[].ref`, resolve
its `path` relative to the manifest directory, and verify its byte length and
SHA-256. These references, not directory order or guessed filenames, identify the
image. Inspect relevant native-resolution pixels and observation fields before
recording findings. A command pass alone is not evidence consumption.

Analyze a returned bundle with `make ui-analyze UI_SESSION=<exact-session.json>
UI_REQUEST=<private-analysis.json>`:

```json
{"schema_id":"cartulary.ui_review_analysis_request.v1","bundle_id":"bundle-1","operations":["contact_sheet"]}
```

Crops, overlays and exact RGBA comparisons produce new immutable bundles. They
never replace originals or goldens. Matched comparisons need complete canonical
scope/mask metadata; otherwise explicitly select a reference comparison, which
requires equal dimensions and carries no semantic-equivalence claim. See the
adopted [Testing Harness NLSpec](../testing-harness-nlspec.md) and the versioned
schemas under `tools/schemas/` for the closed request variants and limits.

Render the exact bundle with `make ui-review-report UI_SESSION=<exact-session.json>
UI_BUNDLE=bundle-1`. Open its returned local HTML while the session is live. It
contains native-resolution originals, zoom, eligible comparisons and explicit
unavailable/disabled channels. No server, remote viewer or upload is started.
Its copy of the manifest resolves to the same exact component bytes. Tab reaches
zoom and comparison sliders; arrows and Home/End operate them. Inspect the images
and controls while the session lives, coordinate any human review, then stop.
Axe violations/incomplete findings and nonzero image differences are diagnostics;
command success does not assert accessibility, golden, product, release or
publication success. Keyboard, focus and canonical contrast checks remain
independently required.

Use `make ui-review-status UI_SESSION=<exact-session.json>` to inspect state and
`make ui-review-stop UI_SESSION=<exact-session.json>` to finish, or interrupt the
foreground terminal. Stop interrupts busy work. Repeated stop preserves the exact
terminal receipt and failure. All screenshots, reports, observations and private
links expire on stop, failure or eight-hour expiry; only structural receipts and
the locator remain. Request files stay caller-owned and must be removed by their
owner. Do not copy private results into retained logs, telemetry or findings.

Invalid inputs and stale identities fail before action; unsafe/unsupported
artifacts fail without a partial bundle. Read the structured failure class,
reason and diagnostic code rather than the generic Make exit. Cleanup failure is
visible and retains ownership evidence for recovery; do not delete arbitrary
runtime directories to conceal it.

The installed harness binary owns review admission, cancellation, recovery and
terminal publication through `internal/testutil/harnessreview`. It calls
`harnessfixtures` directly and shares private state and scanning through
`harnesssession`. Node handles input compilation, preparation recipes, browser
operations, capture and report adaptation; it owns no parallel session registry,
recovery policy or fixture-session transport. Graph final scanning and review
terminal publication retain their distinct ordering contracts.

Status and stop use minimal control readiness and remain available when analysis
engine packages are missing or damaged. Status never performs recovery. Exact
stop can recover proven-dead nonterminal ownership after supervisor loss, with
bounded independent releases. It removes safe private detail while retaining only
unresolved proof. A later cleanup retry preserves any valid failed terminal receipt;
missing or invalid terminal evidence is an artifact failure. Age is never enough
to delete live resources or unresolved proof. Drain owned sessions before private
layout changes and restart them afterward; preserve borrowed inputs and unrelated
work. Do not delete proof to make rollback or cleanup appear successful.

Browser acquisition now has a private v1 ownership record published before
startup, separate from the ready attachment lease. An absent ready lease does
not prove resource clearance. Exact process and port records bind the attempt
to its runtime and managed suite. Stop settles browser resources before closing
that suite; failed settlement preserves the required suite proof even when the
runtime directory is borrowed. Unrelated controller records do not create a
suite dependency. Each process has a launch ticket before spawn, creator-side
identity proof and child-side registration before dependent work. An interrupted
launch without identity or positive creator settlement remains unresolved; keep
its suite dependency. Stopping prevents new launches, and late launchers record
their identity and exit without starting payloads. Managed browser services use
this owner protocol directly, without detached PID-only parent monitors.

Drain sessions using their running version before upgrading or rolling back
this acquisition protocol. Replace producer, provider and recovery reader
together, then start fresh sessions. There is no legacy reader or translation.
For damaged older records, use their exact owner proofs to establish clearance.
If those proofs are insufficient, preserve them and block cutover for that
environment; never fabricate a lease or infer ownership from age or a name.

Read the first structural failure as the primary preparation or action cause.
Additional failures describe cleanup, recovery or publication separately. The
private preparation IPC carries bounded failure records; a later successful
recovery releases resources without rewriting the earlier terminal failure.
Normal fixture retirement writes to the run bound by the managed-suite proof.
Each explicit recovery attempt writes disposable lifecycle detail to a separate
private directory, never to the original retained run or an ambient caller's run.

Raster and report operations use bounded worker processes with shared host
admission. Raster claims are 1 CPU, 1 process, 1,024 MiB and 1 IO token; reports
claim 1 CPU, 1 process, 512 MiB and 1 IO token. Parallel sessions share those
capacities and quiet-work priority. Admission waits at most five seconds or the
remaining operation deadline; insufficient capacity reports resource conflict.

### Interactive preparation

Run from the repository root on the supported Linux/WSL2 environment with Docker
available. Use `make doctor` to diagnose prerequisites and `make bootstrap` when
the pinned toolchain and dependencies need installation. Discover current commands
with `make help` and `make help ALL=1`.

```bash
make browser-design-review
```

This helper prepares the production frontend and server harness, obtains an
isolated service suite, creates a private database and object namespace, validates
the current browser attachment, and seeds synthetic review data. It prints the
actual loopback URL, a scenario index, sample-file directory, private login
instructions, and retained diagnostics. Use that URL, including its allocated
port. The helper stays running until Ctrl-C.

The default is `REVIEW_PROFILE=network_flow_claimed`. It claims Import, Incident
Portability, Reference Pack, Snapshot/Reporting, and Network Flow Activity. The
comparison session leaves Network Flow unclaimed:

```bash
make browser-design-review REVIEW_PROFILE=default
```

`default` retains the other four claims; it is not a Base-only deployment.
Enterprise Authentication is unclaimed in both review sessions. A profile claim,
packaged client support, visible entry point, and user authorization are separate
facts. Do not infer availability from a configuration flag alone.

Each invocation starts fresh. It does not use or reset the Compose development
database. Ctrl-C closes owned processes and services and removes private runtime
material, including credentials. Retained diagnostics and synthetic sample files
remain under the reported `.cartulary/test-results/design-review-...` directory.
Startup and seed failure also trigger cleanup. Restart after changing source to
review a new build: a running session continues serving its own sealed artifact.

For explicitly selected maintenance of the review tooling, these presets verify
its lifecycle and seeded editor/viewer workflows. They are not prerequisites for
using the skill or standard product, refactoring, CI or release acceptance:

```bash
make harness-contract SUITE=lifecycle
make harness-contract SUITE=ui-review
```

The UI review preset retains both `default` and `network_flow_claimed` seeded
contexts, artifact workflows and private cleanup checks. Harness assurance does
not replace the selected product verification rows or a human design decision.

### Sign in and choose a scenario

Open the printed private `access.json` locally. It contains the bootstrap admin's
session-generated authenticator setup key and dedicated review-user credentials.
Add that key to a TOTP authenticator; use its current code at sign-in. There is no
committed review TOTP secret and no required `oathtool` installation. Do not copy
credentials or the private access file into findings, screenshots, or commits.

Use separate browser profiles or private contexts to compare roles:

| Account | Starting context |
| --- | --- |
| Bootstrap admin | Deployment administration and admin access to populated/empty review incidents. |
| Review editor | Two visible incidents, writable workbook, no deployment administration. |
| Review viewer | One visible incident, read-only workbook. |
| Review empty | Zero visible incidents; successful empty directory and ordinary creation entry. |

All cardinalities remain in the incident directory until explicit Open. The
populated incident includes Timeline rows, revision history, coordination records,
Evidence, and a shared saved view. The claimed profile also contains a Network
Analysis table imported through its production workflow. Follow the scenario index
for URLs and use the application's navigation for Account settings, Incident
controls, and inspector sections.

Sample files include a Timeline CSV, an XLSX with partial-import cases, the
owner-maintained minimal Network Flow CSV, a verified-format reference pack,
a current-format incident bundle, and a text Evidence file. The bundle contains
an independent synthetic incident; importing it changes the admin's visible
incident count. Repeated imports or mutations may intentionally change review
state. Restart the session to recover the initial scenario.

### Existing development environments

For iterative development with persistent data, use `make services-up`,
`make db-migrate`, and `make dev`; they retain their separate meanings.
Migration uses the selected migration DSN; the server uses the selected runtime
DSN. Use the same configuration and managed-service binding for both. Follow
their current task contracts instead of copying a credential-bearing example into
this guide.

An existing database must meet the current migration-lineage contract. Reset is
an explicit destructive operation, not a routine readiness prerequisite. The
isolated review helper avoids that decision entirely. A dev server is not a valid
attachment for canonical browser evidence.

## Review the current application

Start at `1440x900`, 100% browser zoom, `dark_graphite`, and a cleared account
density override. Timeline's resolved default is compact. Review `1280x720`,
`1024x720`, and `768x640`, then short-window and below-minimum-width cases that
exercise focused editors and recovery controls. Repeat relevant states at 200%
zoom, supported text spacing, and reduced motion. Keep browser zoom distinct from
a fixture's explicitly declared CSS zoom.

Select compact, default, and comfortable through Account settings; also test
clearing the override. There is one exposed theme, not a theme-selection workflow.
Use exact fixture profiles for retained captures rather than assuming every
scenario shares the initial viewport or density.

| Review area | Observe and exercise |
| --- | --- |
| Authentication and root | Local sign-in, authenticator setup, validation, focus, provider-discovery failure, zero/one/many incidents, editable search during refresh, previous results, continuation, and creation recovery. |
| Account and administration | Profile, Appearance, Security, modal containment, Users, dirty departure, Reference packs, Incident import, and Administrative audit. Keep deployment and incident authorization distinct. |
| Incident controls | Metadata, workbook preferences, membership/audit, lifecycle, import entry, retained operations, and permission loss. |
| First viewport | Grid prominence; compact view bar; navigation; selected/focused cell; closed inspector with reachable opener; status and presence without competing control-card stacks. |
| Grid and working set | Single-click and keyboard entry, range selection, Find/match navigation, copy/paste, clearing, fill-down, correction access, row creation, batch outcomes, and exact History navigation. |
| Layout and views | Column resizing, frozen columns, saved layouts, saved-view discovery/actions, sorting/filtering/grouping, query replacement/continuation, empty results, scroll continuity, and retained authorized rows during refresh. |
| Inspector | Persistent Sections navigation, one body scrollport, complete saved values, narrative expansion, attached editing, explicit Update/Close editor, retained work after detachment, and row retargeting. |
| Relationships and Evidence | Stable source identity, candidate discovery, collection overflow, mentions, local attachment feedback, accepted information versus access, upload/preview/download states, and recovery. |
| History and Workflow | Readable attribution and UTC times, continuation, rollback/restore, canonical action order, contextual creation, explicit operation scope, acknowledgement, and refresh failure after accepted writes. |
| System views | Indicators, Compromise Assessments, Task Requests, Decisions, Parties, Communications Log, Handoff, Status Review, and Lesson; include supported create paths and read-only roles. |
| Collaboration and lifecycle | Presence accuracy, save/conflict states, uncertain replay, duplicate activation, detached operation completion, incident access loss, account-session loss, and clearing protected content before root navigation. |
| Accessibility | Keyboard-only use, Escape priority, visible focus, focus return, accessible names, non-color cues, one announcement per event, native modal containment, reachable correction actions, zoom, spacing, and motion. |

For every asynchronous flow distinguish initial loading, successful empty,
filtered empty, retained stale results, failed initial load, accepted mutation with
failed refresh, uncertain mutation, and authorization loss. Refresh recovery must
not resend an accepted write. Existing fixtures are the repeatable route to states
that cannot safely or reliably be created during ordinary manual interaction.

## Cover all seven current extension profiles

Core 00 §4.2 recognizes exactly seven profiles. The following is review navigation,
not a replacement profile or test-row registry. Use current owner catalogs to
select evidence; source modules and verification owner IDs can differ.

| Profile and owner | Prerequisites and browser entry | Review and evidence route | Limitations |
| --- | --- | --- | --- |
| Import — Core 01 import owner | Claimed, supported client, writable incident; Incident controls → Import assistant. | CSV/XLSX upload, discovery, mapping/preview/approval, selected units, apply, partial outcomes, cancel and exact recovery. Navigate with `module.imports` and its current browser rows. | Workbook import is distinct from whole-incident portability and analytical import targets. |
| Incident Portability — Core 01 portability owner | Claimed; deployment-admin import from Deployment administration → Incident import. | Real bundle admission, queued/running/terminal jobs, cancellation, observation recovery, access confirmation and Open. Use `module.incidentbundles` and incident-import browser rows. | Backend export and descriptor coverage do not imply an export browser UI or permission to access every incident. |
| Reference Pack — Core 01 reference-data owner | Claimed; Deployment administration → Reference packs. | Catalog/search/filtering, staged import, activate/disable/reverify, exact-scope refresh, retained jobs and recovery. Use `module.reference_data`. | The subsystem NLSpec remains draft. Its proposed formats and workflows are not current setup requirements. |
| Network Flow Activity — adopted Network Flow and Graph Projection NLSpecs | Claimed with Import dependency and distinct generated key material; Network Analysis tab. | Import/mapping, tables, query pages, temporal graphs, contributors, saved graphs, explicit indicator linking, local selection/focus and stale recovery. Use `module.networkflow`, `web.networkflow`, and applicable graph owner evidence. | The `default` comparison omits this workspace. Graph labels and coordinates do not replace semantic identities. |
| Outbound Messaging — adopted Outbound Messaging NLSpec | Claimed with a destination manifest; a saved Communications Log row → Send to an outside channel. | None yet. The NLSpec's section 15 names the checks. | Adopted on 2027-01-01 and not built yet. |
| Enterprise Authentication — Core 01/Core 04 | Presentation fixtures, or a separately configured claimed deployment with valid OIDC/SAML provider manifest. Anonymous sign-in and existing Account/Users controls. | Provider discovery/begin, local fallback, session/root convergence, accessible errors and recovery. Use `module.auth` and its enterprise browser selectors. | Existing presentation fixtures simulate provider responses. They do not exercise a real IdP or prove OIDC/SAML verification. |
| Snapshot/Reporting — adopted Reporting and Report Composition NLSpecs | Claimed, valid template/source inputs, and authorized incident access. | Use `module.reporting` and `module.reportcomposition` owner evidence for snapshots, compositions, immutable versions, render/release and outputs. Record applicable output inspection separately. | The current frontend has no report-composition workspace. A passing backend slice or an API resource is not browser design coverage; record this product-surface gap. |

### Optional real enterprise authentication

Use a separate development/deployment configuration and the current Enterprise
Authentication sections of Core 01/Core 04. Set the claim and provider-manifest
path together, provide provider secret references through the configured secret
mechanism, and configure the IdP's registered redirect/ACS origins to match that
deployment's public origin. Migrate with its migration binding, then start with
its runtime binding. Preserve local bootstrap recovery.

The isolated helper deliberately provides neither an IdP nor provider secrets.
Record provider type, non-secret provider identity, origin, and which round-trip
was exercised. Never describe simulated discovery/begin fixtures as successful
real-provider login. Keep external-provider credentials out of retained artifacts.

## Reproduce states and retain evidence

Discover selection and ownership before running broad suites:

```bash
make task-guide OWNER=web.design
make target-plan TARGET=browser-e2e INPUTS=<visual-selection.json> DETAIL=rows
make task-guide DETAIL=coverage OWNER=module.auth
```

The selection file contains `{"SUITE":"visual"}` and no undeclared inputs.

The current graph runner launches `node` by name. If the pinned runtime is installed
but `node` is absent from the shell's PATH, prefix these verification commands with
`PATH="$PWD/.cache/cartulary/node-runtime/bin:$PATH"`. The review helper itself uses the pinned
runtime directly. Record this environment adjustment with the run.

Choose exact current row IDs from that output and use
`make test-slice SCOPE=services OWNER=<owner> ROWS=<row-id,...>` for browser rows.
Use `make test-slice` for applicable non-service owner checks. Historical title
fragments and screenshot filenames do not define row ownership. Do not add a
parallel list of catalog IDs to this guide.

Canonical retained visual/accessibility runs remain:

```bash
make browser-e2e SUITE=visual
make browser-e2e SUITE=accessibility
```

Their work graphs own builds, service sessions, profile separation and cleanup;
there is no need to precede each run with a copied build-target list. Playwright
workers validate the v7 stack, runtime identities, live process proofs, and the
sealed frontend receipt before assertions. Raw Playwright test/UI/IDE launchers
and an already-running dev server cannot substitute for that attachment.

Inspect the printed run root with `make explain-run RESULTS_DIR=<run-root>`.
Follow summary artifact references to actual/diff PNGs, traces, session startup
diagnostics, grid/render diagnostics, font digest, row accounting and accessibility
summary. Preparation failures precede screenshot interpretation. The review
helper's screenshots and scenario index are manual inspection support; they are
not catalog-row success records.

Use the [golden maintenance guide](cartulary_visual_golden_maintenance.md) for the
pinned renderer, capture intent v3, registry v6, reconciliation v4, golden manifest,
and accepted refresh procedure. Catalog visual rows are the capture inventory;
the design registry names only its declared semantic fixtures. An unregistered
capture is not automatically an orphan. Do not update goldens during discovery.
Reviewed goldens remain regression inputs, not design authority.

An owner evidence audit is optional for discovery. When needed, discover its
current inputs with `make help ALL=1 JSON=1`
and supply the required successful retained roots for the chosen owner. Report
missing roots and skipped audits explicitly; do not create release claims from
an incomplete evidence packet.

## Record findings and accept the review

Keep a review record alongside the work's handoff. Record the source revision and
working-tree status, run root, runtime profile and observed claims, actor role,
exact viewport, browser/zoom, density override and resolved density, motion/spacing
settings, surface identity, reproduction steps, observation, owner reference,
evidence location, classification, disposition, and responsible follow-up.

Classify findings as `design issue`, `product bug`, `fixture issue`, `golden stale`,
`guide/setup issue`, `coverage gap`, or `accepted intentional state`. Distinguish a
confirmed defect from a hypothesis. Identify evidence as live application,
simulated presentation, canonical visual, accessibility, or service/API evidence.
Choose `accept`, `change before readiness acceptance`, or `defer` with rationale.
The earlier phrase “before MVP” is a review milestone, not a universal gate.

The review is complete when every applicable checklist/profile entry has evidence
or an explicit limitation; actionable findings have a disposition; the first
viewport preserves the grid-first contract; visual differences and accessibility
failures are classified; and skipped checks are explained. A missing browser
surface remains a coverage gap even when its backend passes. Actual readiness
acceptance is a human decision. Neither a successful helper nor a golden refresh
establishes that decision automatically.

The archived overhaul record (`browser-design-readiness-overhaul.md` in
[ui-ux-arch.tar](../archive/ui-ux-arch.tar)) records this workflow's
implementation, verification and known limits. Consult it for setup validation,
not as a permanent product-readiness certificate.
