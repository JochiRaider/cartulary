# UI review interface v4 tracker

Status, 2026-12-20: units RT-1, RT-2 and RT-3 were adopted and applied on the
maintainer's "Adopt all three". They amend the [Testing Harness
NLSpec](../testing-harness-nlspec.md) §11.11 and §8.5, and Appendix J holds the
record. Phase 4 implemented all three on 2026-12-20; the work list below is
done, and the remediation plan records its verification.

This is Phase 4 of the workbook inspector remediation plan (gap G12). The
rendered review tool could not exercise interactions that Core and Design
require: the row action and History shortcuts, 200% zoom and the text-spacing
check. Stage 11 also reported that no seeded account could open a reversal
confirmation.

## Findings that shaped the units

- **Reversal needs no new account.** The client lets the incident `admin`
  and `reviewer` roles reverse a History entry. The seeded `admin` account is
  an incident admin. In a seeded review on 2026-12-20 the admin account
  expanded a "Record updated" event, focused "Reverse history entry", opened
  the "Reverse history entry confirmation" with the keyboard, and closed it
  with Escape. Focus returned to "Reverse history entry", the inspector stayed
  open and the session sent no write. Stage 11 had tried only the editor and
  viewer accounts. The plan's reviewer account is dropped.
- **Keys and zoom need a new interface revision.** TH-HARNESS-REQ-417 admits
  exactly the v3 request, whose keys stop at `Control+A/C/V` and whose zoom is
  100 or 125, and says other keys require a later interface revision.
- **The key set should follow the documented keys, not one stage's needs.**
  Core 03, Core 04 and Design assign these keys that v3 lacks: `F2`,
  `Shift+Enter`, `Shift+Arrow*`, `Shift+F10` and the menu key (Timeline row
  actions), `Alt+ArrowDown`, `Alt+H` (History), `Ctrl/Cmd+Enter`, `Ctrl/Cmd+K`,
  `Ctrl/Cmd+F`, `Ctrl/Cmd+D`, `Ctrl/Cmd+Home`, `Ctrl/Cmd+End` and
  `Ctrl/Cmd+Left/Right` (column resize on a header). The Linux reference
  profile uses Control for Ctrl/Cmd.
- **Zoom 200 and text spacing are Design requirements.** Design §14.1 says
  inspector checks MUST cover 200% text enlargement and simultaneous line
  height 1.5, paragraph spacing 2, letter spacing 0.12 and word spacing 0.16
  font-size multiples. The browser tests already apply that stylesheet; the
  review tool has no way to.
- **A capture must say whether spacing was applied.** The bundle observation
  context records CSS zoom, theme and density but has no place for text
  spacing, so a spaced capture would be indistinguishable from an ordinary
  one. Recording it needs bundle v4.
- **No retained record uses the old versions.** A closed session keeps only
  its session locator and receipts. Bundles, observations and requests are
  session-private and removed at stop, so v4 needs no reader for v3.
- **Letter chords are ambiguous in v3.** The adapter passes `Control+A` to
  Playwright as written, which sends the key `A`; a real keyboard sends `a`.
  RT-1 fixes the dispatch rule.

## RT-1. Action request v4 (TH-HARNESS-REQ-417)

Adopted and applied on 2026-12-20.

In the first paragraph of TH-HARNESS-REQ-417, replace
`schema_id="cartulary.ui_review_action.v3"` with
`schema_id="cartulary.ui_review_action.v4"`.

In the action table, replace the `zoom` row and add a `text_spacing` row after
it:

> | `zoom` | `percent: 100, 125 or 200` | Set only the document root CSS zoom; retain focus ownership and normal epoch invalidation. |
> | `text_spacing` | `spacing: "default" or "wcag"` | Add or remove the adapter's one text-spacing stylesheet on the current document; retain focus ownership and normal epoch invalidation. |

Replace the paragraph that begins "The v3 action request retains `zoom`" with:

> The v4 action request (amended 2026-12-20, RT-1) sets CSS zoom with exactly
> `{percent: 100}`, `{percent: 125}` or `{percent: 200}`, and text spacing with
> exactly `{spacing: "default"}` or `{spacing: "wcag"}`. Zoom sets only the
> document root's CSS zoom. `wcag` adds one adapter-owned stylesheet that sets
> line height 1.5, paragraph spacing 2, letter spacing 0.12 and word spacing
> 0.16 font-size multiples on every element; `default` removes it. Each advances
> the action epoch and invalidates element references as other page mutations
> do. Neither changes device scale, browser zoom, focus, or page content other
> than that stylesheet. Both apply to the current document, so a main-frame
> navigation returns to 100% zoom and default spacing. Observations report CSS
> zoom, text spacing and viewport and device scales separately. Other values,
> unknown fields and arbitrary script input are rejected before page mutation.
> This supports the workbook's required responsive focus qualification and its
> text-enlargement and text-spacing checks.

Replace "The v3 request adds only `diagnostic_snapshot`. Superseded action
requests have no compatibility reader." with:

> The v3 request added `diagnostic_snapshot`; v4 adds `text_spacing`, zoom 200
> and the keys below. Superseded action requests have no compatibility reader.

Replace the paragraph that begins "`Key` is one of" up to "Other keys require a
later interface revision." with:

> `Key` is one of `Tab`, `Shift+Tab`, `Enter`, `Shift+Enter`, `Escape`,
> `Space`, `F2`, `Shift+F10`, `ContextMenu`, `ArrowUp`, `ArrowDown`,
> `ArrowLeft`, `ArrowRight`, `Shift+ArrowUp`, `Shift+ArrowDown`,
> `Shift+ArrowLeft`, `Shift+ArrowRight`, `Alt+ArrowDown`, `Alt+H`, `Home`,
> `End`, `PageUp`, `PageDown`, `Backspace`, `Delete`, `Control+A`,
> `Control+C`, `Control+D`, `Control+F`, `Control+K`, `Control+V`,
> `Control+Enter`, `Control+Home`, `Control+End`, `Control+ArrowLeft`, or
> `Control+ArrowRight`. A chord holds exactly its named modifiers, and its
> letter is sent as the unshifted lowercase key of the US layout. Clipboard
> content remains private. The set covers the keys Core and Design assign to
> workbook interaction; a key newly assigned there takes a later interface
> revision.

The sentence that follows ("Uploads, downloads, new tabs, …") is unchanged.

In the §8.5 schema table, replace `cartulary.ui_review_action.v3` with
`cartulary.ui_review_action.v4`. In the result and receipt paragraph, replace
"The action request uses v3 for bounded diagnostics and retains the fixed CSS
zoom action; there is no action-v1 or action-v2 compatibility reader." with:

> The action request uses v4, which keeps bounded diagnostics and adds text
> spacing, zoom 200 and the documented workbook keys; there is no action-v1,
> v2 or v3 compatibility reader.

Add acceptance criterion TH-HARNESS-AC-229 after TH-HARNESS-AC-228:

> | TH-HARNESS-AC-229 | TH-HARNESS-REQ-417 | Each v4 key on a focused control; zoom 200; text spacing `wcag`, then `default`; `wcag` followed by a main-frame navigation; a v3 request | Each key reaches the focused control with exactly its named modifiers and a lowercase letter; zoom 200 is observed as CSS zoom 2; observed text spacing follows each action and returns to `default` after navigation; focus is unchanged by zoom and spacing. | The v3 request fails `invalid_request` before admission; no page mutation. |

## RT-2. Text spacing in the bundle observation context (bundle v4)

Adopted and applied on 2026-12-20. Depends on RT-1.

In the §8.5 observation context paragraph, replace "`css_zoom`, `theme`, `density`"
with "`css_zoom`, `text_spacing`, `theme`, `density`" and add after the
sentence on CSS zoom:

> Text spacing (amended 2026-12-20, RT-2) is `wcag` when the adapter's
> text-spacing stylesheet is present in the observed document and `default`
> otherwise. It is null for an imported capture and is never inferred from
> rendered text.

In the schema table, replace `cartulary.ui_review_bundle.v3` with
`cartulary.ui_review_bundle.v4`. In the §8 visual capture paragraph that begins
"Capture intent v3, reconciliation v4, golden manifest v2, UI-review bundle
v3", replace "UI-review bundle v3" with "UI-review bundle v4". Bundle v3 has no
compatibility reader; drain active sessions before an upgrade or rollback, as
for result and receipt v2.

## RT-3. Schemas that only refer to the action or bundle

Adopted and applied on 2026-12-20. Depends on RT-1 and RT-2.

Capture request v1, observations v1, review adapter v2, review channel v1 and
review command v1 refer to the action request or to bundle definitions
(`target`, rectangles) without changing their own fields. They keep their
versions and refer to action v4 and bundle v4. None is retained after its
session stops, and both ends of the adapter, channel and command envelopes
ship in one build.

Add to the paragraph after the schema table:

> A schema that refers to another review schema keeps its own version when only
> the referenced version changes and its own fields do not (amended 2026-12-20,
> RT-3).

## Work after adoption

1. Schemas: add `cartulary.ui_review_action.v4` and
   `cartulary.ui_review_bundle.v4`, remove the v3 files, update the five
   referring schemas and the schema-attachment registry, then `make generate`.
2. Adapter (`tools/harness/browser/ui-review`): the schema version map in
   `contract.mjs`; zoom 200 and `text_spacing` in `browser.mjs`; key dispatch
   with lowercase letters; `text_spacing` observed in `browser-observation.mjs`
   and null for imports.
3. Go: `internal/testutil/harnessreview` uses the generated action ID; its
   session test request moves with it.
4. Tests: the contract test (v4 accepted, v3 and zoom 124 rejected, every key
   and spacing value accepted) and the execution test for TH-HARNESS-AC-229.
5. Skill: `references/live-review.md` (v4 examples, text spacing, zoom 200,
   reversal as admin) and the two bundle v3 references in
   `references/artifact-analysis.md`.
6. Verification: `make source-check CHECK=schema`, the `ui_review_*` rows of
   `harness.browser`, and one seeded review that presses `Shift+F10` and
   `Alt+H`, sets zoom 200 and text spacing, and captures a spaced view.
