# Live review

Read this for seeded/dev interaction and page capture. Read the matching section
of the [workflow guide](../../../../docs/guides/cartulary_browser_design_readiness_workflow.md#agent-facing-private-review)
only when additional setup detail is needed.

## Start the selected mode

Use `make doctor` when readiness is unknown or startup identifies a dependency
problem. `make bootstrap` owns dependency installation when setup is within the
user's task. Ordinary review commands never install tools; do not substitute an
ambient browser or raw Playwright script.

For reproducible review after explicit setup, start `make ui-review` directly;
a smoke run is not a prerequisite. Seeded startup validates installed prerequisites
and builds current-source artifacts without installing tools or pulling images.
Failures provide closed phase/subject/condition/recovery fields in v2 results and
receipts. Drain active sessions by exact locator before upgrading or rolling back.

Start `make ui-review`. Select `REVIEW_PROFILE` explicitly
only when the task requires a different profile; consult the guide for current
profile meaning. Source edits require stopping and starting a new seeded session
so the review covers a new sealed build.

For an explicitly selected running development app, use:

```bash
make ui-review UI_MODE=dev UI_ORIGIN=http://127.0.0.1:5173
```

Replace the port with the selected app's actual port. The origin must satisfy the
current loopback contract; do not guess one or fall back to another app. Dev mode
does not accept `REVIEW_PROFILE`. It must not reset, migrate, or stop borrowed
services. UI actions can still change borrowed application data; limit them to
the user's authorized task.

Keep the foreground exec session open. Use a second shell for finite commands.
In the examples below, `review_session` is the exact printed locator and
`review_request` is the absolute path to the private JSON request you wrote.
Shell variables do not automatically persist between separate tool invocations;
carry the resolved paths explicitly.

```bash
CARTULARY_OUTPUT_MODE=machine make ui-review-status UI_SESSION="$review_session"
```

Proceed when the session is ready. Use the returned epoch instead of assuming
that startup or another caller left it at zero.

## Observe, target, act

Read the selected action variant in the
[action schema](../../../../tools/schemas/cartulary.ui_review_action.v5.schema.json).
A snapshot request for a session whose current epoch is zero is:

```json
{"schema_id":"cartulary.ui_review_action.v5","expected_epoch":0,"action":"snapshot","parameters":{}}
```

Replace `expected_epoch` with the actual current value, then submit:

```bash
CARTULARY_OUTPUT_MODE=machine make ui-browser UI_SESSION="$review_session" UI_REQUEST="$review_request"
```

Read the observations through returned `private_refs`. Prefer an observed exact
test ID or role/name pair; use session element references when necessary. Consult
the [target definition](../../../../tools/schemas/cartulary.ui_review_bundle.v5.schema.json#/$defs/target)
for its closed variants. Zero or multiple matches require refining the target;
there is no first-match, force-click, or arbitrary JavaScript escape hatch.
Ordinary snapshots replace references, and admitted mutations invalidate them
even when an action fails. The diagnostic snapshot preserves epoch and references. Use returned epochs and newly observed references, not arithmetic
guesses. Recovery after uncertain effects requires a fresh snapshot.

For private CLI diagnostic text of the same page, use the current epoch with:

```json
{"schema_id":"cartulary.ui_review_action.v5","expected_epoch":0,"action":"diagnostic_snapshot","parameters":{}}
```

Submit through the same `make ui-browser` command. The returned observations
contain CLI accessibility text. CLI labels are not actionable element references;
use an ordinary snapshot before choosing a target from that text. The adapter
attaches lazily and detaches after the operation. A failure is not an API fallback.
Diagnostics cannot run in artifact mode and do not produce canonical visual evidence.

For seeded role review, use the `authenticate` action's actor variant. It is
unavailable in dev mode. Do not extract credentials or manufacture authentication
state. Navigate and interact only as needed to reach the requested state. The
seeded `admin` actor is an incident admin, so it can open History reversal and
restore confirmations that the editor and viewer cannot; dismiss them without
confirming unless the task asks for the change.

The `press` action sends the keys Core and Design assign to workbook interaction,
including `F2`, `Shift+F10`, `ContextMenu`, `Alt+H` and the `Control` chords; the
action schema lists them. For presentation checks, `zoom` takes 100, 125 or 200
percent and `text_spacing` takes `wcag` (line height 1.5, paragraph spacing 2,
letter spacing 0.12 and word spacing 0.16 font-size multiples) or `default`. Both
last until the next full navigation, and each capture records its CSS zoom and
text spacing in the bundle's observation context.

For a pointer state, `hover` moves the pointer onto a target and presses nothing;
focus does not change, and the target may be a disabled control. A click, a
resize and a navigation leave the pointer parked at the viewport origin, so a
capture shows hover paint only after `hover`. Each capture records `pointer` as
`hovering` or `parked`.

For a state that lasts only while a write is in flight, send `hold_writes` with
`held: true`, act, capture, then send it with `held: false`. While held, the page
does not receive the response of any same-origin request other than a `GET`,
`HEAD` or `OPTIONS`; the server has already applied the write. Release delivers
the withheld responses unchanged, in the order they arrived. A hold takes no URL
or pattern. It ends by itself at `authenticate`, at a navigation (a change of
route inside the application counts), after 120 seconds and at the 65th withheld
response, and delivers what it holds. Each
capture records `writes_held`; read a capture as an in-flight state only when it
is true. The application reads rows with `POST` queries, and those wait too, so
show the rows you need before holding. A snapshot lists the first 64 elements;
after a key press, the action's own observations name the focused element.

## Capture and assess

Read the page variant of the
[capture schema](../../../../tools/schemas/cartulary.ui_review_capture_request.v1.schema.json).
The minimal example below assumes current epoch zero; replace that value:

```json
{"schema_id":"cartulary.ui_review_capture_request.v1","source":"page","expected_epoch":0}
```

```bash
CARTULARY_OUTPUT_MODE=machine make ui-capture UI_SESSION="$review_session" UI_REQUEST="$review_request"
```

Capture observes rendered content without changing focus or scrolling. Reveal
virtualized content with an explicit action before capturing. Add only relevant
targets or scope; do not invent canonical bindings. Load detailed geometry from
the [observations schema](../../../../tools/schemas/cartulary.ui_review_observations.v1.schema.json)
only when resolving an actual coordinate question.

Page capture includes axe by default. Use `include_axe: false` only when the task
does not need a fresh accessibility scan and explain any resulting coverage
limitation. Distinguish completed violations/incomplete results from disabled,
unavailable, and execution failure; frames are excluded. Automated scans do not
replace keyboard, focus, or canonical contrast checks.

Resolve an image through the returned bundle manifest's component reference,
verify its bytes/digest, and open it before drawing visual conclusions. Load
[artifact analysis](artifact-analysis.md) only if a crop, comparison, or report
would help. Finish through the cleanup path in `SKILL.md`.
