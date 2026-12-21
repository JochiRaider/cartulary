# Artifact analysis and reports

Read only the section needed for the next import, image operation, or report.
Analysis and reports can use an existing live-review session. For an entirely
offline review, start `make ui-review UI_MODE=artifacts`, keep it running, and use
the exact printed session locator. This mode needs no browser installation or
Docker; pinned image dependencies still apply.

In command examples, bind `review_session` to that exact locator,
`review_request` to your private request file, and `review_bundle` to a returned
bundle ID. Do not derive IDs from directory order.

## Import an exact source

Read the selected source variant in the
[capture schema](../../../../tools/schemas/cartulary.ui_review_capture_request.v1.schema.json).
For an explicit PNG reference, replace the example path with the selected file:

```json
{"schema_id":"cartulary.ui_review_capture_request.v1","source":"image","path":"/private/selected-reference.png"}
```

For canonical diagnostics, supply the exact selected run root and capture ID:

```json
{"schema_id":"cartulary.ui_review_capture_request.v1","source":"canonical_visual","run_root":"/exact/selected/run","capture_id":"selected-capture-id"}
```

```bash
CARTULARY_OUTPUT_MODE=machine make ui-capture UI_SESSION="$review_session" UI_REQUEST="$review_request"
```

Obtain selection from the user's inputs or identified execution evidence. If
selection is missing or ambiguous, resolve it before importing. The harness owns
capture/test-result joins; do not select attachments by filename similarity,
rewrite unsupported metadata, or choose the newest run. Structurally valid failed
diagnostic runs can be useful inputs. Expected-only imports remain `no_actual`:
they can be reported, but cannot support operations requiring an actual/original
image. A standalone PNG supplies no DOM or accessibility observations.

Read the exact `private_refs` entry whose `kind` is `bundle`. This points to
`bundle.json`, not a PNG. Select `components.actual` or `components.original` when
present; use `components.expected` for expected-only diagnostic inspection. Each
component carries its relative `path`, `bytes`, media type and `sha256`. Resolve
that path against this manifest's directory, verify bytes and digest, then open
the resulting exact file with the local image viewer. Derived images use
`derived[].ref` with the same resolution rule. Inspect source and limitations
before interpreting pixels; a null channel has no image to inspect.
Only load relevant fields of the
[bundle schema](../../../../tools/schemas/cartulary.ui_review_bundle.v4.schema.json)
when interpreting provenance or components.

## Derive only useful images

Read the [analysis schema](../../../../tools/schemas/cartulary.ui_review_analysis_request.v1.schema.json)
for the selected operation. Replace the example bundle ID with a returned one:

```json
{"schema_id":"cartulary.ui_review_analysis_request.v1","bundle_id":"bundle-1","operations":["contact_sheet"]}
```

```bash
CARTULARY_OUTPUT_MODE=machine make ui-analyze UI_SESSION="$review_session" UI_REQUEST="$review_request"
```

Choose operations by the review question:

| Operation | Useful for | Interpretation |
| --- | --- | --- |
| `contact_sheet` | Triaging available image channels and crops. | Inspect relevant originals/crops at native detail before concluding. |
| `crop` | Examining a specific region. | Use the prescribed source-pixel coordinates; no guessed CSS-to-image scaling. |
| `overlay` | Inspecting recorded element geometry. | Requires available observations and rectangles. |
| `exact_diff` | Locating exact RGBA changes between selected bundles. | Requires explicit comparison and equal dimensions; numerical difference is not a product assertion. |

For multiple operations, use the contract's sorted, unique operation list and
include only the associated fields. Analysis creates a new immutable bundle;
inspect its returned ID and image references while retaining parent provenance.

Use `matched_capture` only for compatible canonical capture metadata, including
scope and masks. Use an explicitly intended `reference` comparison for a visual
reference question; it carries a cross-source limitation. A failed matched
comparison is not permission to silently weaken it to a reference comparison.
Do not resize, align, introduce a tolerance, or refresh goldens to make a diff pass.

## Render a report when useful

```bash
CARTULARY_OUTPUT_MODE=machine make ui-review-report UI_SESSION="$review_session" UI_BUNDLE="$review_bundle"
```

Open the returned local HTML with an available local viewer while the session is
alive. The report is offline and private; do not start a hosted viewer or upload
it. Its bundled manifest resolves to the same digest-checked component bytes.
Use Tab to reach zoom/reveal sliders, then arrows or Home/End to operate them.
Inspect native-resolution images, relevant observations and unavailable-channel
labels. A successful command or existing HTML file is not consumption evidence.
If the available viewer cannot open local HTML, inspect returned images and
observations directly and state that the interactive report was not inspected.
Unavailable channels and expected-only evidence must remain visible in findings.

Finish through `SKILL.md` cleanup after all intended consumers have inspected the
temporary results. Report structural receipt evidence and concise conclusions;
do not export private bundle contents or promise durable report links.

Canonical visual imports use capture intent v3, reconciliation v4, golden manifest v2,
and bundle v4. For [retained run analysis](../../cartulary-test-ops/references/result-analysis.md),
identify reconciliation by the browser target's `frontend_visual_reconciliation`
artifact role. Imports verify the selected catalog row and scenario, exact report
file/title/project, actual spec and capture-helper source hashes, and the authored
normalization binding.
Predecessor formats remain historical diagnostics and are not translated.
