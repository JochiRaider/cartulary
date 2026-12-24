# Workbook interaction feedback specification drafts tracker

Status, 2026-12-21: units IF-1 to IF-14 are **adopted and applied** on the
maintainer's answer "Adopt all fourteen". The record is the Appendix J ledger
row "Workbook interaction feedback IF-1 to IF-14" and the paragraphs of §J.1
that it names. This file is now the record of what was approved. The text each
unit quotes as the text to find is the text as it stood before adoption.

State on 2026-12-22:

- **The held sentence of IF-6 is applied.** WS-D took the measurement and
  applied the Design §8.3 freeze sentence with an Appendix J entry. Its
  wording differs from the draft in this file, which did not have the
  measurement.
- **The typed projections are unchanged.** `contracts/design/tokens.v1.json`
  and `contracts/design/presentation.v2.json` change in the implementation
  workstream that first needs them.
- **Two units are implemented.** The client meets IF-6 (WS-D) and IF-7
  (WS-E); the remediation tracker records both. It does not yet meet the other
  units, and the
  [design readiness guide](../guides/cartulary_browser_design_readiness_workflow.md)
  still shows an action request at v4, which is what the harness reads until
  WS-J lands.

The drafts were rechecked against the documents before they were applied, and
three corrections were made to this file first:

- Core 03, Core 04 and Design carry no dated amendment marks. The marks the
  drafts held for those documents were removed. IF-14 keeps its marks, as the
  Testing Harness NLSpec uses them.
- One Design sentence of IF-4 said the primary input "can hover". Design §2.1
  excludes that word from normative text, so it reads "supports hover".
- IF-14 gained two replacements, for three sentences of the Testing Harness
  NLSpec that restate the action and bundle versions.

This file is step B-1 and B-2 of the
[remediation tracker](workbook-interaction-feedback-remediation-tracker.md).
The tracker holds the gaps, the decisions and the workstreams. This file holds
the exact text of units IF-1 to IF-14 and what the checks found for each.

## How to read a unit

- Each unit names its decision, the units it depends on, and its locations.
- A replacement is given as the adopted text to find, quoted, and the text
  that takes its place in a block quote. Text not quoted is unchanged.
- Apply a unit by quoted text, never by line number, because other sessions
  edit the same documents. Compare against a fresh read just before applying.
- Core 03, Core 04 and Design carry no dated amendment marks, so their units
  have none; the date and the approval go in the Appendix J record. The
  Testing Harness NLSpec does carry them, and IF-14 has one per passage.
- Identifiers for new criteria (`AC-702`, `D-AC-087`, `TH-HARNESS-AC-230`)
  were the next free numbers on 2026-12-21, and adoption took them.
- On adoption each unit gets an Appendix J record (§J.1 paragraph, §J.2 row).
  A unit that changes Design adds a version sentence. `make lint-markdown`
  regenerates Appendix F.

## Choices made inside the drafts

The thirteen decisions did not settle these six points. Each draft takes the
option named here, and each was adopted as drafted.

| Unit | Point | Draft takes | Alternative |
| --- | --- | --- | --- |
| IF-1 | Do Timeline collection cells (tags, host and identity references) follow the new departure rule? | Yes. Core 03 REQ-03-219 already ties their departure to REQ-03-218, so they inherit it. | One sentence in REQ-03-219 keeps collection departure on acceptance. |
| IF-3 | What a cell shows after its write is rejected and the analyst has left | The rejected value, marked as not saved, with the message in the cell's description | The saved value with the marker, and the draft only in the editor |
| IF-3 | Name of the error family for a late rejection | `terminal_replay_failure`, which the status-priority list already uses | A new name |
| IF-4 | Pressed state of a destructive button | Filled `{colors.semantic-destructive}` with `{colors.on-accent}` text | A lighter destructive text token, which is a new colour |
| IF-5 | Accent of native checkboxes and radios | `{colors.accent}` | A neutral ink token, which keeps the accent scarcer |
| IF-10 | Width of the saved-view group | Exactly the existing band token, so shared controls never move | A larger base token, which shows longer view names |

## IF-1. Core 03: leaving a cell editor waits for admission

Adopted and applied on 2026-12-21.

Decisions D-1 and D-2. Depends on no other unit. Location:
[Core 03](../spec/03_workbook_interaction_collaboration_and_workflows.md).

**REQ-03-300, third paragraph.** Replace from "Moving from an active editor"
through "and focusable original editor." with:

> Moving from an active editor to another cell or outside focus MUST use one
> deduplicated commit transition. Departure is gated on local admission, not
> on authoritative acceptance. The destination MAY open as soon as the commit
> resolves locally: the value is valid for a local commit and either the local
> pending queue has admitted its write under REQ-03-099 or the commit needs no
> write. That decision MUST NOT wait for a server response, a retry or a
> refresh. A commit refused before admission, whether for local validation, an
> existing same-field conflict, a stale or missing target, lost write
> authority, a record blocked by another operation, or queue refusal, MUST
> retain the exact local draft, semantic target, and focusable original
> editor, and MUST NOT open the destination.
>
> An admitted write's outcome belongs to its semantic cell, identified by
> `view_schema_id`, `record_id` and `field_key`, and not to a mounted editor.
> From admission until authoritative acceptance the cell MUST present the
> submitted value as pending and MUST NOT present it as saved. A validation,
> same-field conflict, stale-target, authorization, or other rejection that
> arrives after departure MUST retain the exact submitted draft against that
> cell under REQ-03-298 and MUST mark the cell. It MUST NOT move focus, reopen
> an editor, change selection, or scroll. Explicit activation of the marked
> cell restores the draft inline for correction or discard. A rejection that
> arrives while the original editor is still attached retains that editor and
> its exact draft. REQ-03-099 and REQ-03-100 continue to govern queue order,
> replay and blocking; while replay is halted, later departures remain gated
> on admission and their cells stay pending.

The paragraph continues unchanged from "`Escape` MUST cancel the draft".

**REQ-03-218.** Three replacements:

- "In edit mode, these keys MUST commit once and perform the same movement
  only after acceptance. Rejection MUST retain the exact draft and original
  focusable editor." becomes:

  > In edit mode, these keys MUST commit once and perform the same movement on
  > admission under REQ-03-300. A commit refused before admission MUST retain
  > the exact draft and original focusable editor.

- "for grid navigation and accepted editor departure" becomes "for grid
  navigation and admitted editor departure".
- "explicit Commit controls depart through the existing acceptance gate"
  becomes "explicit Commit controls depart under the same admission rule".

**REQ-03-099.** Replace "Local queue admission is not authoritative
acceptance. Ordinary editor-to-cell navigation under REQ-03-300 and REQ-03-218
MUST wait for authoritative acceptance." with:

> Local queue admission is not authoritative acceptance: an admitted write
> MUST NOT be presented as saved. Ordinary editor-to-cell navigation under
> REQ-03-300 and REQ-03-218 proceeds on admission and MUST NOT wait for
> authoritative acceptance.

In the same paragraph, replace "Completion after detachment MUST NOT reopen
the old editor or restore its obsolete focus or navigation destination." with:

> Completion after detachment or departure MUST NOT reopen the old editor,
> move focus, or restore an obsolete focus or navigation destination.

**REQ-03-295.** Replace "outside-focus acceptance rules in REQ-03-218/300"
with "outside-focus departure rules in REQ-03-218/300".

**REQ-03-314.** Replace "or bypass ordinary cell acceptance gates" with "or
bypass the ordinary cell departure rule of REQ-03-300".

**§13.4, the paragraph that begins "Tentative gesture, completed selection".**
Replace from "Leaving an editor uses the existing deduplicated acceptance
gate." through "captured membership remain valid." with:

> Leaving an editor uses the departure rule of REQ-03-300. A departure refused
> before admission MUST cancel the gesture, retain editor focus and the exact
> draft, and publish no range. An admitted departure completes only the latest
> still-current gesture whose semantic destination and captured membership
> remain valid.

The last sentence of that paragraph is unchanged.

**§13.4, the paragraph that begins "Editor departure MUST capture".** Replace
its first two sentences with:

> Editor departure MUST capture its semantic destination and selection
> disposition against the accepted presentation before it commits under
> REQ-03-300. Only the latest still-current intent may move on admission; a
> repeated key during one commit transition replaces that destination rather
> than accumulating skipped cells or submitting again.

In the same paragraph, replace "Rejection keeps the exact draft, original
eligible focusable editor and still-valid range." with:

> A commit refused before admission keeps the exact draft, original eligible
> focusable editor and still-valid range.

**§13.5.** Replace "Explicit movement to a match MUST pass the existing
deduplicated editor-departure acceptance gate under REQ-03-099/218/300.
Pending acceptance retains the original accessible editor; rejection preserves
its exact draft." with:

> Explicit movement to a match MUST use the editor-departure rule of
> REQ-03-099/218/300. A commit refused before admission retains the original
> accessible editor and its exact draft.

Replace "Only an active Grid Adapter editor uses its existing departure
acceptance gate on Hosts and Identities." with "Only an active Grid Adapter
editor uses that departure rule on Hosts and Identities."

**§14.9.** Replace "Ordinary cell navigation still follows REQ-03-218/300's
acceptance gates." with "Ordinary cell navigation still follows
REQ-03-218/300's departure rule."

What the checks found:

- **Restatements.** Twelve places in Core 03 state the wait, all listed
  above. Core 04 has one (AC-485, unit IF-2). Design has eight (unit IF-3). No
  NLSpec, guide or user guide restates it.
- **REQ-03-298 needs no change.** It already retains a draft by semantic
  identity "until accepted, canceled, or explicitly discarded" and restores it
  on activation of the original cell. The new rule relies on it.
- **A second edit to the same record needs no new rule.** REQ-03-298's
  baseline preparation and the dependent-write rule already make it wait for
  the first edit's accepted row version. Pasted batches rely on this today.
- **A rejected edit no longer holds the analyst at its cell.** REQ-03-100
  stops replay at the first rejection that needs the analyst. Today the editor
  keeps the analyst there. Under this unit the analyst can go on, and up to 63
  more edits are admitted behind the rejected one and stay pending until it is
  handled. The 65th is refused at admission and keeps its editor. The save
  state, the blocking notice and the cell marks of IF-3 show this. It is what
  already happens after a sheet switch or a paste. The draft states it and
  changes no queue rule.
- **Collection cells.** REQ-03-219 ties collection Enter and Tab departure to
  REQ-03-218, so they inherit the rule. Their write path was not traced; WS-F
  step F-1 traces it before any edit.
- **Timeline already breaks the adopted rule in one case.** It reports a 401
  or 403 as accepted, so the destination opens with nothing saved. The new
  rule removes that path: the cell stays pending.
- **AC-043's timed predicate** verifies REQ-03-218. Commit and move becomes a
  local path, and D-13 adds no predicate.

## IF-2. Core 04: criteria for admission-gated departure

Adopted and applied on 2026-12-21.

Depends on IF-1. Location:
[Core 04](../spec/04_security_deployment_and_conformance.md).

**AC-485.** Replace "Moving to another cell dispatches at most one commit and
opens the destination only after acceptance; validation, conflict,
stale-target, authorization, and other rejection outcomes retain the exact
draft and original focusable editor." with:

> Moving to another cell dispatches at most one commit and opens the
> destination on local admission, without waiting for the server; a commit
> refused before admission retains the exact draft and original focusable
> editor.

**New criterion after AC-485:**

> - **AC-702**: On Timeline, Hosts and Identities, with the record write held unanswered, `Enter`, `Tab` and a pointer move from an active grid editor each open their destination before any response arrives, and the departed cell presents the submitted value as pending and not as saved until the response is released. A validation, same-field conflict or stale-target rejection released after departure moves no focus, opens no editor, changes no selection and scrolls nothing; it marks the departed cell, announces once, retains the exact submitted draft, sets the save state and adds a Recovery entry, and activating the cell restores the draft inline. A write paused for reauthentication stays pending and is never presented as saved. A commit refused before admission, including the sixty-fifth queued unit, keeps its editor, draft and focus and opens no destination. A write whose response never arrives leaves every other cell reachable and editable.
>   - Claim: `base`

**Trailers in Core 03.** REQ-03-300 becomes `Verified by: AC-485, AC-569,
AC-702`. REQ-03-218 becomes `Verified by: AC-005, AC-043, AC-702`.

What the checks found: AC-485 is the only criterion in Core 04 that states the
wait. The criterion names reauthentication separately because an authorization
failure pauses the queue under the existing rules and is not a rejection of
the edit.

## IF-3. Design: state of a cell the analyst has left

Adopted and applied on 2026-12-21.

Depends on IF-1. Location: [Design](../design.md).

**§8.2.** Add after the paragraph on `invalidate_or_refresh_required`:

> Design contract. Cell state follows the write and not a mounted editor.
> `dirty_or_pending` applies from local admission until authoritative
> acceptance, with or without an attached editor, and the cell shows the
> submitted value with its pending marker. A write rejected after its editor
> closed puts the cell in `conflicted` for a same-field conflict and in
> `invalid` otherwise. An `invalid` cell keeps showing the rejected value,
> marked as not saved; its accessible description gives the rejection message,
> and activation restores the draft in the editor with that message. A
> rejected draft whose cell is not rendered appears in its surface's
> retained-draft list. A row-level pattern MUST NOT stand in for a cell
> marker. A row whose creation is in flight carries one pending marker in its
> gutter.

**§8.6.** Add before the mode table:

> Core restatement. Leaving a grid editor is gated on local admission, not on
> the server's acceptance, and a rejection that arrives later moves no focus.
> Owner: `03_workbook_interaction_collaboration_and_workflows.md` REQ-03-300
> and REQ-03-218.

Then five replacements:

- Mode table, `grid_range_selection`, Focus target: "original editor while
  acceptance is pending" becomes "original editor when its commit is refused".
- Key row for Timeline `grid_edit`, Preconditions: "Editor owns departure;
  value accepted; captured destination remains current." becomes "Editor owns
  departure; value valid for a local commit and its write admitted; captured
  destination remains current." Required result: "Commit once, then perform
  the corresponding Timeline navigation; rejection keeps exact draft, original
  eligible editor and valid range." becomes "Commit once and perform the
  corresponding Timeline navigation on admission; refusal keeps exact draft,
  original eligible editor and valid range."
- Key row for native select `grid_edit`: "explicit Commit departs through
  acceptance" becomes "explicit Commit departs under the admission rule".
- "Pending editor acceptance suspends scrolling." becomes "A refused editor
  departure cancels the gesture and its scrolling."
- "The existing editor keeps visible focus while departure awaits acceptance."
  becomes "An editor whose departure is refused keeps visible focus."

**§10.8.** Add a row after `client_txn_conflict`:

> | `terminal_replay_failure` | Affected cell marker, status secondary and Recovery. | Retain committed value, exact submitted draft and later FIFO units. | Correct from the cell; `Discard blocked edit`. | No automatic move; activating the cell or its Recovery entry moves focus. | Assertive, once per rejection. |

Add after the table:

> Design contract. A rejection that arrives after its editor closed uses the
> row of its family with the cell as locus: `same_field_conflict` for a
> conflict, and `terminal_replay_failure` for validation, stale-target and
> other terminal rejection. `local_validation` remains the family of a commit
> refused before admission, whose editor is still attached. None of the three
> moves focus when it arrives.

**§12.5, last paragraph.** Replace "explicit Commit departs through
acceptance" with "explicit Commit departs under the admission rule of Core 03
REQ-03-300". Add at the end of the paragraph:

> A draft rejected after its editor closed is retained against its cell under
> the same rule.

**§14.2.** Replace two rows and add one after "Save state changes to
`Conflict`":

- "| Cell range awaits editor acceptance or is canceled | Polite, once per
  transition. | Waiting for the edit to save, or selection canceled. |"
  becomes:

  > | Cell range gesture is canceled by a refused edit | Polite, once per transition. | Selection canceled. |

- "| Find awaits editor acceptance or loses its target | Polite, once per
  transition. | Waiting for the edit to save, or matching cell no longer
  available. |" becomes:

  > | Find cannot leave a refused edit or loses its target | Polite, once per transition. | The edit needs attention, or matching cell no longer available. |

- New row:

  > | Write rejected after its editor closed | Assertive, once per rejection; replaces the save-state announcement that the same rejection would cause. | Field label, row label and that the edit was not saved; no raw identifier or server detail. |

What the checks found:

- **§10.8 calls its mapping exhaustive** and has no row for a server
  rejection. Today that outcome is shown in the waiting editor, so the gap
  never surfaced. The status-priority list in the typed projection already
  names `terminal_replay_failure`; the draft reuses the name.
- **§8.2 already requires the pending marker** for a "queued mutation". The
  added paragraph says when the state starts and ends and what a rejected
  cell shows. It changes no row.
- **§12.5's rule that a background outcome never pulls focus off newer work
  stays.** D-2 is stricter: a late rejection moves no focus even when the
  analyst has done nothing since.
- **Adoption also changes** `contracts/design/presentation.v2.json`, which
  gains the error-family row, and the two announcement strings in
  `gridInteractionController.ts` and `WorkbookFindController.ts`.

## IF-4. Design: hover and pressed states, tabs and the control layer

Adopted and applied on 2026-12-21.

Decisions D-5 and D-6. Depends on no other unit. Location:
[Design](../design.md). Design moves to 0.11.0.

**Front matter, `components`.** Add these keys; existing keys are unchanged:

```yaml
components:
  button-primary:
    hoverBackgroundColor: "{colors.accent-hover}"
    pressedBackgroundColor: "{colors.accent-active}"
  button-secondary:
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
  button-quiet:
    hoverTextColor: "{colors.ink}"
    pressedBackgroundColor: "{colors.surface-4}"
  button-danger:
    hoverBackgroundColor: "{colors.surface-2}"
    pressedBackgroundColor: "{colors.semantic-destructive}"
    pressedTextColor: "{colors.on-accent}"
  tab:
    textColor: "{colors.ink-muted}"
    selectedTextColor: "{colors.ink}"
    selectedIndicator: "2px solid {colors.accent}"
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
  menu-item:
    hoverBackgroundColor: "{colors.surface-3}"
    pressedBackgroundColor: "{colors.surface-4}"
```

**§12.1.** Add a row after `Icon button`, and a sentence after the table:

> | Tab | `default`, `selected`, `disabled`. |
>
> Design contract. Hover and pressed are pointer states of a variant, not
> variants. §12.2 gives them.

**§12.2, matrix.** Add four rows:

> | `button.quiet` | `{components.button-quiet.backgroundColor}` | `{components.button-quiet.textColor}` | `none` | `{components.focus-ring.border}` | Label text | Accessible name from label | Activates routine command | `tabbable` | `{motion.duration-fast}` | 50 |
> | `tab.default` | `transparent` | `{components.tab.textColor}` | `none` | `{components.focus-ring.border}` | Label text | `aria-selected=false` in a tablist; otherwise none | Selects the surface or section | `tabbable` through the group's roving focus | `{motion.duration-fast}` | 50 |
> | `tab.selected` | `transparent` | `{components.tab.selectedTextColor}` | Block-end `{components.tab.selectedIndicator}` | `{components.focus-ring.border}` | Selected indicator rule | `aria-selected=true` in a tablist; `aria-current` for a location button | No change on activation | `tabbable` through the group's roving focus | `{motion.duration-fast}` | 40 |
> | `tab.disabled` | `transparent` | `{colors.ink-tertiary}` | `none` | `none` | Disabled state and reason | `aria-disabled=true` | Blocked | `not_focusable` | `none` | 10 |

**§12.2, after "Component states not listed in the matrix are invalid".** Add:

> Design contract. Hover and pressed are pointer states of the rows above.
> Every enabled button, icon button, tab, menu item and action-bearing chip
> MUST change its background or foreground on hover and on press, from the
> table below. Every other property is inherited from the base row. A selected
> control whose resting background is `{colors.surface-3}` uses
> `{colors.surface-4}` for both states. Pressed applies while a pointer button
> or an activating key is held.
>
> | Base rows | Hover background | Hover foreground | Pressed background | Pressed foreground |
> | --- | --- | --- | --- | --- |
> | `button.primary` | `{components.button-primary.hoverBackgroundColor}` | Inherited | `{components.button-primary.pressedBackgroundColor}` | Inherited |
> | `button.secondary`; action-bearing `chip.*` | `{components.button-secondary.hoverBackgroundColor}` | `{colors.ink}` | `{components.button-secondary.pressedBackgroundColor}` | `{colors.ink}` |
> | `button.quiet`; `button.ghost`; `icon_button.default` | `{components.button-quiet.hoverBackgroundColor}` | `{components.button-quiet.hoverTextColor}` | `{components.button-quiet.pressedBackgroundColor}` | `{components.button-quiet.hoverTextColor}` |
> | `button.danger`; `icon_button.danger`; `menu_item.destructive` | `{components.button-danger.hoverBackgroundColor}` | Inherited | `{components.button-danger.pressedBackgroundColor}` | `{components.button-danger.pressedTextColor}` |
> | `tab.default`; `tab.selected` | `{components.tab.hoverBackgroundColor}` | `{components.tab.selectedTextColor}` | `{components.tab.pressedBackgroundColor}` | `{components.tab.selectedTextColor}` |
> | `menu_item.default` | `{components.menu-item.hoverBackgroundColor}` | Inherited | `{components.menu-item.pressedBackgroundColor}` | Inherited |
>
> Design contract. Pointer states MUST be declared once, in the shared control
> layer, as rules keyed by family, tone and state. A component MUST NOT set a
> resting background, foreground or border on an interactive control in a way
> that a state rule cannot override. Hover styling applies only where the
> primary input supports hover. Disabled and loading controls show neither
> state.
>
> Design contract. The transitioned properties are background color, border
> color and text color, with `{motion.duration-fast}` and
> `{motion.easing-standard}`. Focus indicators appear without a transition.
> Reduced-motion mode follows §6.3.

**§12.3.** Add four rows, and a sentence after the table:

> | `hover + focus_visible` | Both | Focus ring co-displays with the hover fill. |
> | `pressed + hover` | `pressed` | Hover fill replaced. |
> | `loading + hover` | `loading` | No hover visual. |
> | `selected + hover` | `selected` primary | Hover fill from §12.2; the selected cue remains. |
>
> Design contract. `active` in this table is the pressed state of §12.2.

**§14.3.** Add six rows:

> | `cp.accent-hover.onaccent` | `{colors.on-accent}` | `{colors.accent-hover}` | Hover | 4.5:1 | Normal | None | Primary button text on hover | None; computed from tokens under `D-AC-087` |
> | `cp.accent-active.onaccent` | `{colors.on-accent}` | `{colors.accent-active}` | Pressed | 4.5:1 | Normal | None | Primary button text when pressed | None; computed from tokens under `D-AC-087` |
> | `cp.body.surface3` | `{colors.ink}` | `{colors.surface-3}` | Hover | 4.5:1 | Normal | None | Neutral control text on hover | None; computed from tokens under `D-AC-087` |
> | `cp.body.surface4` | `{colors.ink}` | `{colors.surface-4}` | Pressed | 4.5:1 | Normal | None | Neutral control text when pressed | None; computed from tokens under `D-AC-087` |
> | `cp.destructive.surface2` | `{colors.semantic-destructive}` | `{colors.surface-2}` | Hover | 4.5:1 | Normal | None | Destructive action label on hover | None; computed from tokens under `D-AC-087` |
> | `cp.destructive.pressed` | `{colors.on-accent}` | `{colors.semantic-destructive}` | Pressed | 4.5:1 | Normal | None | Destructive action label when pressed | None; computed from tokens under `D-AC-087` |

**§18.5.** Add a criterion:

> | `D-AC-087` | §12.2 and §14.3 | Component interaction test | Every enabled button, icon button, tab, menu item and action-bearing chip resolves a hover and a pressed state from the declared tokens that differs from its resting state, with the declared transition; disabled and loading controls show neither; each pointer-state pair of §14.3 meets its ratio. | A control with no pointer state, a state set outside the control layer, a hover on a disabled control, or a pair below its ratio. |

What the checks found:

- **Contrast, computed from the tokens.** Primary text is 13.46:1 on the
  hover fill and 9.25:1 on the pressed fill. `{colors.ink}` is 15.29:1 on
  `{colors.surface-3}` and 13.60:1 on `{colors.surface-4}`.
- **Destructive text cannot use the neutral hover fill.** It is 4.36:1 on
  `{colors.surface-3}`, under 4.5:1. On `{colors.surface-2}` it is 4.76:1,
  which the draft uses for hover. No darker surface remains for pressed, so
  pressed inverts to a destructive fill with `{colors.on-accent}` text, at
  4.83:1.
- **The fill steps are small by design.** `{colors.surface-3}` on
  `{colors.surface-1}` is 1.16:1 and `{colors.surface-4}` is 1.31:1. Quiet
  controls, tabs and chips also change text to `{colors.ink}`, so the state
  never rests on the fill alone.
- **§12.1 lists a `quiet` button variant that §12.2 has no row for.** The
  draft adds the row. `button.ghost` and the quiet command look the same at
  rest; the draft gives both the same pointer states and merges nothing.
- **A selected control has one state, not two.** Its resting fill is already
  `{colors.surface-3}`, so hover and pressed share `{colors.surface-4}`.
- **Hover cannot be a golden.** The harness parks the pointer before every
  visual capture (TH-HARNESS-REQ-255). `D-AC-087` is therefore a computed-style
  test, and the new contrast pairs name it in place of a fixture.
- **`{colors.accent-hover}` and `{colors.accent-active}` already exist.** Five
  source files read one or the other; nothing in Design assigns either.
- **Adoption also changes** `contracts/design/tokens.v1.json`, then
  `make generate`.

## IF-5. Design: a colour scheme per theme

Adopted and applied on 2026-12-21.

Depends on no other unit. Location: [Design](../design.md) §3.8.

Add after the theme table:

> Design contract. Each theme declares one CSS color scheme, and the shell
> root MUST set it so that native controls, scrollbars and form widgets render
> for that theme. `dark_graphite` declares `dark`. Native checked, selected
> and progress indicators take their accent from `{colors.accent}` under §6.1.
> A subtree that presents foreign content with its own scheme, such as the
> evidence preview frame, MAY declare that scheme. Omission behavior: a
> subtree that declares none inherits the root's.

What the checks found:

- Only Network Analysis and Report builder set a scheme today, each for its
  own subtree. The workbook shell sets none, so native checkboxes render for a
  light page.
- The review tool's browser reports a light preference (Testing Harness
  NLSpec, "browser color scheme `light`"). A declared scheme does not depend
  on that preference, so review captures and analysts' browsers will agree.
- No token is added.

## IF-6. Design: cell geometry, boundaries and patterns

Adopted and applied on 2026-12-21, except the §8.3 freeze sentence at the
end of this unit, which waits for the WS-D measurement.

Decision D-7. Depends on no other unit. Location: [Design](../design.md).

**§3.9.** Add after the paragraph that begins "Grid-mode cell editors MUST
fill the whole grid cell":

> Design contract. Single-line cell content MUST be centred on the block axis
> of its row in every density mode: the space above the text's line box equals
> the space below it within 1 CSS px. Data cells, row-gutter content,
> read-only anchors and grid-mode editors share that position. Entering or
> leaving edit mode MUST NOT move the cell's text: its first glyph keeps its
> inline and block position within 0.5 CSS px. `cellPadding` gives the inline
> inset and the minimum block inset. It MUST NOT be applied as a top offset
> that leaves the text above centre.
>
> Design contract. The active-cell and grid-editor focus indicators are drawn
> inside the cell's border box and MUST NOT cover a neighbouring cell or row.
> Single-line cell text that overflows its cell MUST end in an ellipsis on
> every surface and cell kind. The complete value stays available through
> Inspect value.

**§6.1.** Add after the table:

> Design contract. A color from a third-party component's default theme MUST
> NOT reach a rendered surface. Grid body cells paint
> `{components.grid-cell.backgroundColor}` over `{colors.surface-1}`. Row
> hover uses `{colors.surface-2}`. A selected row uses `{colors.surface-3}`
> with the §8.2 selection marker. Column boundaries and the header's lower
> boundary use `{border.strong}`; row boundaries use `{border.hairline}`. The
> frozen-column boundary of §8.3 stays distinguishable from an ordinary column
> boundary by width.

**§8.2.** Add after the paragraph that IF-3 adds, or after the paragraph on
`invalidate_or_refresh_required` if IF-3 is not adopted:

> Design contract. Grid patterns are closed to one: a diagonal hatch marks a
> completed range selection. Pending, stale, read-only, derived and
> creation-draft cells and rows MUST NOT use a diagonal or other repeating
> pattern. They use the cues of the table above, the stale marker of this
> section and the draft-row cues of §8.3.

**§8.3, freeze paragraph.** Replace "a 220px editor with a 2px outline and 2px
offset on both sides; the budget exceeds its 228px focused extent" with "a
220px editor whose focus indicator is drawn inside its box; the budget exceeds
its 220px focused extent". This sentence reports a measurement. Apply it with
the measurement WS-D takes, and leave it as it is if the correction control
keeps an outside indicator.

What the checks found:

- **The cause of the off-centre text is exact.** Data cells are top-aligned by
  `cellPadding` while the gutter is centred. From the density tokens the text
  sits 2.8, 4.9 and 5.6 CSS px above centre in compact, default and
  comfortable. The existing §3.9 text allows this, which is why the rule has
  to be stated.
- **Corrected by the rendered baseline of 2026-12-21.** This check first said
  that body cells paint the grid library's grey and that today's borders are
  1.23:1 against it. Both came from the stylesheets and are wrong. Rendered,
  body cells are transparent over `{colors.surface-1}`, no cell boundary is
  painted, and a selected Timeline row keeps the body colour. The adopted
  §6.1 text states targets and needs no change: its body-background sentence
  is already met, and its boundary and selected-row sentences are not. Row
  hover was not observable.
- **Boundary contrast after the change.** On `{colors.surface-1}`,
  `{border.strong}` is 1.87:1 and `{border.hairline}` is 1.42:1. The draft
  sets no minimum ratio for boundaries: none of the registry's hairlines
  reaches 3:1, and a higher floor would be a token change that this plan does
  not propose.
- **§8.2 gives read-only cells no resting decoration,** only an accessible
  state or a marker on focus. Removing the read-only hatch therefore needs no
  replacement, and Hosts stops looking disabled.
- **§6.1 already assigns both hairline tokens to grid lines.** Only the
  sentence above is new.

## IF-7. Design: the creation draft row

Adopted and applied on 2026-12-21.

Depends on IF-9 for the `add_row` icon row. Location: [Design](../design.md).

**§8.3.** Add after the control table:

> Design contract. Activating the create action MUST move focus to the first
> writable cell of the creation draft row and reveal that row. The draft row
> follows the last loaded committed row directly while committed rows do not
> fill the grid viewport, and stays at the viewport's lower edge once they do.
> Crossing that threshold MUST NOT change focus, draft text, caret or
> selection. The row is identifiable without the caret: its gutter shows the
> `add_row` icon with accessible name `New row`, each empty writable cell
> shows its field label as placeholder text in `{colors.ink-subtle}`, and the
> focused cell shows the active-cell focus indicator of §8.2. A draft row adds
> no filler rows and no second row-height mode.

**§3.9.** Replace "The recordless Timeline insertion cell defined by Core 03
REQ-03-147 MUST show the shared focus ring when focused and announce its
table-paste and Enter-to-edit actions." with:

> A recordless insertion cell, including the Timeline cell defined by Core 03
> REQ-03-147, MUST show the shared focus ring whenever it or its native editor
> holds focus. The Timeline cell also announces its table-paste and
> Enter-to-edit actions.

What the checks found:

- §3.9 already requires the focus ring on the Timeline insertion cell. The
  adapter's rule matches the cell only, not the native input inside it, so
  the ring never shows while typing. The replacement closes that reading and
  extends it to Hosts and Identities.
- Core 03 §14.9 says the trailing draft "remains after loaded committed rows".
  Both placements keep that order.
- §7.1 forbids filler rows and row-count sizing. The draft row is positioned,
  not padded.
- Placeholder text at `{colors.ink-subtle}` on `{colors.surface-1}` is 7.25:1.

## IF-8. Core 03 and Design: inspector field editing in place

Adopted and applied on 2026-12-21.

Decision D-3. Depends on IF-9 for the icon actions. Locations:
[Core 03](../spec/03_workbook_interaction_collaboration_and_workflows.md)
§2.3A, [Core 04](../spec/04_security_deployment_and_conformance.md) AC-456,
and [Design](../design.md).

**Core 03 §2.3A, the paragraph that begins "Ordinary Details MUST open".**
Replace its first four sentences, through "nested picker commands precede
submission.", with:

> Ordinary Details MUST open with saved values and explicit field-level
> editing. Its attached ordinary editor is submitted only by `Update`, by
> `Ctrl/Cmd+Enter`, or by `Enter` in a control that uses the field's
> grid-editor key contract under REQ-03-218, where `Shift+Enter` inserts a
> newline in a field that admits one. A control presented for narrative
> reading keeps native Enter. Blur, Tab, field switching, closing, and
> navigation MUST NOT submit an ordinary editor. IME composition and nested
> picker commands precede submission in every control.

The paragraph continues unchanged from "Escape first detaches".

**Core 04 AC-456.** Replace "dispatches only through Update or
Ctrl/Cmd+Enter" with "dispatches only through Update, Ctrl/Cmd+Enter, or Enter
in a control that uses the grid-editor key contract".

**Design §12.7.** Replace "Design contract. An ordinary `Unsaved change`
region MUST keep the accepted value visible and group primary `Update` with
`Close editor`. `Discard draft` is a quiet local command." with:

> Design contract. An attached ordinary editor replaces the value in its own
> row. The label stays in place, the control takes the value's position and
> inline size, and rows below move only by the control's growth beyond the
> row's reading height. A compact property row attaches the control the grid
> uses for the same field under §12.5, where Enter submits. A narrative row
> attaches a multiline control, where Enter is native. The editor attaches
> without an `Unsaved change` title. The title, the dirty cue and the accepted
> value appear once the draft differs from the accepted value, and stay until
> it is submitted or discarded. Primary `Update` and `Close editor` follow the
> control in the same row group. `Discard draft` is a quiet local command
> shown only while a draft exists.

In the same paragraph, replace "Only Update or the Core-owned Ctrl/Cmd+Enter
submission submits" with "Only Update, Ctrl/Cmd+Enter and Enter in a compact
row submit, as Core 03 §2.3A defines".

**Design §12.5, last paragraph.** Add after "never by display labels.":

> The inspector's compact property rows attach the control this chooser
> selects for the same field.

**Design §8.4, row "Inspector tab/section", Commit.** Replace "Ordinary
Details: Update or Ctrl/Cmd+Enter" with "Ordinary Details: Update,
Ctrl/Cmd+Enter, or Enter in a compact row".

What the checks found:

- **The draft lifetime is untouched.** One attached editor at a time, Escape
  detaches and retains, Discard retires, and blur, Tab and navigation never
  submit. Those sentences are unchanged.
- **Compact Timeline values can hold line breaks,** and §12.7 requires line
  endings to stay exact. The grid's one-row editor already keeps them, with
  Shift+Enter for a newline, so the same control is correct in a compact row.
  Corrected on 2026-12-22: the grid uses that editor for two of the ten
  fields and a single-line input for the other eight. See §2.14 of the
  [remediation tracker](workbook-interaction-feedback-remediation-tracker.md).
- **The three-line textarea is a client choice, not a requirement.** No
  adopted text asks for it.
- **AC-456 restates the submission rule,** which the plan had not listed.
- **"One click and Enter"** is one activation of the Edit action, typing, then
  Enter. Clicking the value itself stays text selection, which §8.3A's
  "selectable text" needs.

## IF-9. Design: icon field actions and registry rows

Adopted and applied on 2026-12-21.

Decision D-4. Depends on no other unit. Location: [Design](../design.md).

**§12.4, first paragraph.** Replace "with targets at least 28×28 CSS px and
enough width for the complete label" with:

> with targets at least 28×28 CSS px. Copy and Edit are icon buttons with
> their §3.11 accessible names and a tooltip under §8.3A, and reserve no label
> column. Every other field action keeps enough width for its complete label

**§3.11.** Add nine rows and one sentence after the table:

> | `copy_value` | Inspector field, value reader | `icon_only_allowed` | `Copy <field label>` | Text `Copy` | Label omission conformant with accessible name and tooltip. | `D-VFIX-002` |
> | `edit_field` | Inspector field | `icon_only_allowed` | `Edit <field label>` | Text `Edit` | Label omission conformant with accessible name and tooltip. | `D-VFIX-002` |
> | `close_editor` | Inspector field editor | `label_optional` | `Close editor for <field label>` | Text `Close editor` | Icon omission conformant. | `D-VFIX-002` |
> | `return` | View bar | `label_optional` | `Return` | Text `Return` | Icon omission conformant. | `D-VFIX-001` |
> | `columns` | View bar | `label_optional` | `Columns` | Text `Columns` | Icon omission conformant. | `D-VFIX-001` |
> | `find` | View bar | `label_optional` | `Find in loaded rows` | Text `Find` | Icon omission conformant. | `D-VFIX-001` |
> | `clear_contents` | View bar | `label_optional` | `Clear contents` | Text `Clear` | Icon omission conformant. | `D-VFIX-001` |
> | `inspect_value` | View bar | `label_optional` | `Inspect value` | Text `Inspect value` | Icon omission conformant. | `D-VFIX-001` |
> | `add_row` | View bar, draft-row gutter | `label_optional` | The surface's create label in the View bar; `New row` in the gutter | Text of the create label | Icon omission conformant. | `D-VFIX-001` |
>
> Design contract. Two registry rows rendered in one region MUST NOT resolve
> to the same glyph.

What the checks found:

- §3.10 lists the actions an icon may not replace a label for. Copy and Edit
  are not on it, and neither is destructive.
- §12.7 already requires field actions to stay visible at rest with complete
  contextual accessible names. That is unchanged.
- The view bar takes its icons from the icon package directly. Find, Clear
  contents and Add row have no registry row. Filters and Inspect share one
  glyph, which the new sentence forbids, and the Filters icon is 15 px, off
  the two sizes §3.10 admits.

## IF-10. Design: view-bar order and allocation

Adopted and applied on 2026-12-21. Amended on 2026-12-23 by the maintainer's
answer "Widen to 15rem": Design 0.11.1 gives the group one size token,
`layout.viewBarSavedViewInlineSize` of 15rem, for every band (Appendix J,
view-bar group size). The text below is the unit as adopted on 2026-12-21.

Decision D-8. Depends on IF-9 for the icon rows. Location:
[Design](../design.md).

**§8.3, first paragraph.** Replace its first sentence, through "and Inspect.",
with:

> Design contract. Saved-view and query controls apply to the active surface
> only and MUST render in this exact View-bar order: Return, current
> surface/view selector and actions, Sort, Filter, Group, Columns, one
> flexible gap, Timeline Clear contents when applicable, Workbook Find on its
> adopted surfaces, Inspect value, Inspect, and Add row when allowed. The
> controls before the gap are the leading group and those after it the
> trailing group. A control that only some surfaces have sits next to the gap,
> so the controls every surface shares keep their positions. In base width
> every command shows its §3.11 icon and its label.

**§8.3, control table, Ordering column.** Return becomes 1; saved-view
selector and actions 2; Sort 3; Filters 4; Group 5; Columns 6; Timeline Clear
contents 7; Workbook Find 8; Inspector opener 10; Create action 11. Add a row
before the Inspector opener:

> | Inspect value | Closed state. | Opens Details on the active cell's complete saved value under §8.3A. | Disabled with an explanation when no active cell exists. | Closes with the inspector. | 9 |

**§7.1.** Replace the paragraph that begins "Design contract. The View bar's
flexible surface/view group MUST retain" with:

> Design contract. The View bar's surface/view group MUST take exactly
> `{layout.viewBarSavedViewBaseMinInlineSize}` in base,
> `{layout.viewBarSavedViewNarrowMinInlineSize}` in narrow and
> `{layout.viewBarSavedViewCompactMinInlineSize}` in compact desktop. Its
> label truncates inside that allocation and keeps the complete name in its
> accessible name and tooltip. Spare inline size goes to the one flexible gap
> of §8.3, so a control that two surfaces share has the same inline offset on
> both. Modified is subordinate configuration metadata. Routine actions use
> quiet controls; Add row remains the affirmative accent. In the incident bar,
> lifecycle state and presence are information in `{typography.metadata}`
> without control chrome; Work, Recovery and Commands are quiet controls of
> one tone, and Recovery's count takes emphasis only above zero.

**§8.4, the paragraph after the keyboard matrix.** Replace "view-bar action
after Find and before Inspector" with "view-bar action at the start of the
trailing group, before Find".

**§18.4, `D-AC-035`, Pass condition.** Replace with:

> The whole View-bar order of §8.3 holds on every adopted surface; controls
> that two surfaces share keep their inline offsets within 1 CSS px at one
> width; chip order and saved-view dirty state are deterministic.

What the checks found:

- **Neither the adopted order nor the rendered one is the proposed order.**
  Adopted: selector first, then Sort to Columns, Find, Clear contents, Return,
  Add row, Inspect. Rendered: Return, selector, Sort to Columns, then Find,
  Clear, Inspect value, Inspect, Add row. The draft keeps the rendered order
  and moves only Clear contents ahead of Find, because Clear exists on
  Timeline alone.
- **The §8.3 table has no row for Inspect value,** although §8.3A requires the
  control. The draft adds one.
- **The saved-view group is the cause of the 80 px shift.** It grows with the
  surface or view name. A fixed allocation stops the shift and truncates a
  long name sooner, at 15rem in base.
- **§7.5's responsive table lists the same controls by band** and needs no
  change.
- **The default label `Base surface` is already adopted.** Replacing "Unsaved
  view" is implementation only.

## IF-11. Design: Commands paging

Adopted and applied on 2026-12-21.

Decision D-9. Depends on no other unit. Location: [Design](../design.md)
§8.3A.

Replace "captured-target context, explicit Previous/Next result paging and
Close." with:

> captured-target context and Close. Previous/Next result paging and its
> position label render only when results exceed one page.

What the checks found: Core 03 §2.5.2 requires that explicit pages hold at most
twenty results and that no result is hidden solely below the first page. It
does not require a paging control for a single page.

## IF-12. Design: wording rule

Adopted and applied on 2026-12-21.

Decision D-10. Depends on no other unit. Location: [Design](../design.md)
§12.8.

Add after the paragraph that begins "Design contract. Toasts MUST NOT carry":

> Design contract. Interface text describes the analyst's task, not the
> system's state. Visible and accessible text MUST name the object and the
> action in the workbook's own nouns, such as row, cell, view, record and
> edit, and MUST NOT expose a storage, transport or lifecycle term, such as
> materialized, durable, confirmed or queue unit, or a raw identifier, except
> where Core or this document fixes the exact string. A status or count states
> what the analyst sees or is able to do next, and names a scope limit such as
> loaded rows only where it changes the result of the action it labels. A
> validation message appears only after the analyst has entered or submitted a
> value in that control, and a timestamp in a list shows seconds at most, with
> the complete value where the record is inspected.

What the checks found:

- **"Loaded" cannot be banned outright.** Design fixes `Find in loaded rows`
  and `No matches in loaded rows.`, where the limit changes the result. The
  rule keeps that use and excludes the row-count status.
- **None of the review's three example strings is fixed by adopted text.**
  "Durable investigative intent" is a heading in Appendix H, not a required
  label.
- **Fixed strings the rule exempts** include `Retry with a new request ID`,
  `Discard blocked edit` and `Closed, read-only`.
- **§6.2 already forbids a record identifier as a primary label.** The rule
  extends that to accessible names.

## IF-13. Design: dock width in the narrow band

Adopted and applied on 2026-12-21.

Decision D-11. Depends on no other unit. Location: [Design](../design.md).

**§7.4, `narrow_desktop` row, Dock.** Replace "Right work-area overlay, width
`min(560px, viewport width)`." with "Right work-area overlay, width
`{layout.inspectorMaxWidth}`."

**§3.6, literal registry.** Remove the row `literal.workbench.overlay.maximum`.

What the checks found: the 560 px literal is used only in that row, and
neither typed projection carries it. `{layout.inspectorMaxWidth}` resolves to
about 461 px at 1024 and reaches 560 px from 1245 px wide. The grid behind an
overlay is inert either way.

## IF-14. Testing Harness NLSpec: review interface v5

Adopted and applied on 2026-12-21. Amended on 2026-12-24 by the maintainer's
answer "Narrow the sentence": the paragraph added to TH-HARNESS-REQ-417 no
longer promises a withheld count or an expiry report, which no field of the
exact lists below could carry (Appendix J, review hold reporting). The text
below is the unit as adopted on 2026-12-21.

Decision D-12. Depends on no other unit. Location:
[Testing Harness NLSpec](../testing-harness-nlspec.md) TH-HARNESS-REQ-417 and
§8.5. Implementation is harness development under the tooling instructions.

**TH-HARNESS-REQ-417, first paragraph.** Replace
`schema_id="cartulary.ui_review_action.v4"` with
`schema_id="cartulary.ui_review_action.v5"`.

**Action table.** Add two rows after `click`:

> | `hover` | `target: Target` | Move the pointer to the centre of the uniquely resolved target after Playwright actionability checks, pressing nothing. The pointer stays there until the next pointer action, navigation or resize. |
> | `hold_writes` | `held: boolean` | While `true`, withhold the response of every same-origin request whose method is not `GET`, `HEAD` or `OPTIONS`; `false` delivers the withheld responses in arrival order. |

**After the paragraph that begins "The v4 action request".** Add:

> The v5 action request (amended 2026-12-21, IF-14) adds `hover` and
> `hold_writes`. `hover` changes no focus and sends no button event, and a
> capture taken afterwards shows the hovered state. `hold_writes` delays
> delivery only: the adapter never fabricates, alters, drops or reorders a
> request or response, takes no URL or pattern from the caller, and holds at
> most 64 responses for at most 120 seconds, after which it delivers them and
> the next observation reports the expiry. A hold ends at `authenticate`, at a
> main-frame navigation and at session stop. Observations report whether
> writes are held, how many responses are withheld and whether the pointer
> rests on a target. Each action advances the epoch as other page mutations
> do.

**The paragraph that begins "The v3 request added".** Replace its first
sentence with:

> The v3 request added `diagnostic_snapshot`; v4 added `text_spacing`, zoom
> 200 and further keys; v5 adds `hover` and `hold_writes`.

**The sentence that begins "Uploads, downloads, new tabs".** Replace "network
mocking" with "network mocking other than `hold_writes`".

**§8.5.** In the schema table, `cartulary.ui_review_action.v4` becomes `v5`
and `cartulary.ui_review_bundle.v4` becomes `v5`. In the observation context
paragraph, add `pointer` and `writes_held` after `text_spacing`, and add:

> Pointer (amended 2026-12-21, IF-14) is `hovering` when the last pointer
> action was `hover` and nothing has moved it since, and `parked` otherwise.
> `writes_held` is true while a hold is in force. Both are null for an
> imported capture.

**Two more sentences state the versions.** In the §8 visual capture paragraph
that begins "Capture intent v3", replace "UI-review bundle v4" with "UI-review
bundle v5". In the §8.5 result and receipt paragraph, replace from "The action
request uses v4" through "Bundle v3 has no compatibility reader;" with:

> The action request uses v5, which keeps bounded diagnostics, text spacing,
> zoom 200 and the documented workbook keys and adds hover and held writes;
> there is no action-v1, v2, v3 or v4 compatibility reader. Bundle v4 has no
> compatibility reader;

**New criterion after TH-HARNESS-AC-229:**

> | TH-HARNESS-AC-230 | TH-HARNESS-REQ-417 | `hover` on a button, then a capture; `hold_writes` true, a cell edit, a snapshot, then `hold_writes` false; a hold left for 120 seconds; a hold followed by `authenticate`; a v4 request | The capture's context reports `hovering` and the button's computed style is its hover state; no write response reaches the page while held and each arrives unchanged and in order on release; the expired hold delivers and is reported; `authenticate` ends the hold; focus is unchanged by `hover`. | The v4 request fails `invalid_request` before admission; no page mutation. |

Add `TH-HARNESS-AC-230` to the requirement's `Verified by` trailer.

What the checks found:

- **Pointer parking applies to golden captures only** (TH-HARNESS-REQ-255).
  Review captures do not park, so a capture after `hover` shows the state.
- **The requirement forbids network mocking.** A hold changes no bytes and
  takes no endpoint from the caller, and the draft says so in the rule that
  forbids mocking.
- **A capture must say that a state was forced.** Without `pointer` and
  `writes_held` in the bundle context, a hovered or held capture would look
  like an ordinary one. That is the reason for bundle v5.
- **No retained record uses v4.** Requests, observations and bundles are
  removed when a session stops, so v5 needs no reader for v4, as v4 needed
  none for v3.
- **Referring schemas keep their versions** under the rule the previous
  revision adopted.

## Adoption order

All fourteen units were adopted together on 2026-12-21, so the orders below
were met. They are kept for the reasoning.

Units can be adopted one at a time. These orders matter:

1. IF-1, IF-2 and IF-3 together. Each restates the others.
2. IF-9 before IF-7, IF-8 and IF-10, which use its icon rows.
3. IF-4 before the first control-layer change in WS-C. It carries the Design
   version move to 0.11.0.
4. IF-5, IF-6, IF-11, IF-12, IF-13 and IF-14 in any order.

Each adoption changes only the passages its unit quotes, then adds the
Appendix J record, then runs `make lint-markdown`. The typed projections
(`contracts/design/tokens.v1.json` and `contracts/design/presentation.v2.json`)
change in the implementation workstream that first needs them, not at
adoption.
