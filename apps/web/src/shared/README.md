# shared/

[Source overview / parent](../README.md)

Cross-feature validation, public errors, semantic contracts, and interaction helpers.

These helpers serve multiple features. Workbook-specific coordination stays
in [workbook](../workbook/README.md). The recovery boundary is shared with
Network Analysis and imports no concrete feature owner. Registered overlay-menu
navigation uses semantic element refs without timers.

## Files

| File | Responsibility |
| --- | --- |
| [auditReadValues.ts](auditReadValues.ts) | Shared audit filter fields, timestamp normalization, validation, and JSON display formatting. |
| [listTimestamp.tsx](listTimestamp.tsx) | The one form of a timestamp in a list: UTC to the second, with the complete value as the element's time and tooltip. The directory, the audit tables, Reporting and the Report builder use it; History uses the `utc_offset` form, which adds the numeric offset Design requires there. An inspected record shows the complete value. |
| [controls/controls.tsx](controls/controls.tsx) | The control layer's components: `Button`, `IconButton`, `Tab`, `MenuItem`, `Chip`, `ButtonLink` and `DisclosureSummary`, and `InformationChip` for a chip that is read and not pressed. Each names its family and tone; the stylesheet in `@cartulary/ui-contracts` paints it. Their `style` is typed as layout only. |
| [controls/icons.tsx](controls/icons.tsx) | The semantic icon map and its `Icon` component. It is the only importer of the icon package: a site names an icon by its meaning. |
| [displayName.ts](displayName.ts) | Shared display-name validation. |
| [incidentResource.ts](incidentResource.ts) | Incident-resource validation and ordering of authoritative observations. |
| [publicError.ts](publicError.ts) | Shared public-error normalization helpers and the closed client-local error-code set. |
| [publicErrorPresentation.ts](publicErrorPresentation.ts) | Maps structured public errors and operation families to safe presentation. |
| [sheetRef.ts](sheetRef.ts) | Workbook sheet-reference validation, stable keys, and semantic equality. |
| [useRegisteredOverlayNavigation.ts](useRegisteredOverlayNavigation.ts) | Overlay keyboard navigation and focus restoration through registered semantic element refs; arrow keys reach `aria-disabled` items only when the consumer asks. |
| [useTransientMessageController.ts](useTransientMessageController.ts) | Transient-message visibility timer with interaction pauses and explicit dismissal. |
| [workbookShellContracts.ts](workbookShellContracts.ts) | Shared app/workbook shell contracts for account identity, application menu handoff, incident-controls renderer props, and the authorization-recovery capability and outcomes. |

## Tests

| File | Responsibility |
| --- | --- |
| [controls/controls.test.tsx](controls/controls.test.tsx) | Tests that each component names its family and tone, defaults to a plain button, keeps the caller's layout and cannot have its family or tone replaced, and that an information chip names its tone without becoming a control. |
| [controls/icons.test.tsx](controls/icons.test.tsx) | Tests that every meaning draws as hidden decoration naming its meaning, and that two registered meanings of one context have different glyphs. |
| [publicError.node.test.ts](publicError.node.test.ts) | Direct tests for allowlisted public detail projection, unsafe-message sanitization, and client code disjointness from registered server codes. |
| [publicErrorPresentation.node.test.ts](publicErrorPresentation.node.test.ts) | Tests structured error presentation by operation context without inspecting human messages. |
| [useRegisteredOverlayNavigation.test.tsx](useRegisteredOverlayNavigation.test.tsx) | Tests registered overlay focus reconciliation, restoration cancellation, and removed items. |
| [useTransientMessageController.test.tsx](useTransientMessageController.test.tsx) | Tests visible-time dismissal, hover/focus pausing, and transient-message lifetime. |

## Control layer

Every button, tab, menu item and chip of the client is a component of
[controls/controls.tsx](controls/controls.tsx). The component puts a family and
a tone on a native element, and one stylesheet,
`cartularyControlLayerCssText` in `@cartulary/ui-contracts`, paints the control
at rest and when hovered, pressed, selected, loading or disabled. The
application mounts that stylesheet once, beside the theme's variables.

- **Choosing a component:** a command is a `Button` (`primary`, `secondary`,
  `quiet`, `ghost` or `danger`); an icon-only command is an `IconButton`; an
  entry of a menu or list is a `MenuItem`; a tab, a mode switch or a
  place-marking button is a `Tab`; a pressable chip is a `Chip`, whose tone is
  `neutral` or the state of its mention. A chip that is only read is an
  `InformationChip`: it has its tone's rest paint and no state.
- **Icon buttons on a line of text:** an `IconButton` has the baseline of a
  labelled button, from an empty label the stylesheet adds. Place it beside
  text or labelled buttons with baseline alignment and it sits on their line;
  it needs no offset of its own.
- **Selection:** a control is the chosen one by the attribute its role calls
  for (`aria-selected`, `aria-checked`, `aria-pressed` or `aria-current`). The
  layer paints it; a component adds no selected style of its own. A chosen
  control that is disabled takes the disabled fill and ink and keeps the cue
  that does not depend on colour: a tab its indicator, a menu item its weight.
- **Menus:** a menu item draws no surface of its own at rest, so the element
  that holds the items paints it. A menu or a list box that floats over the
  page paints `--ct-colors-surface-1`.
- **Style is layout only:** a control's `style` is typed `ControlLayoutStyle`,
  which has no background, text colour, border, shadow, outline, opacity or
  cursor. Setting one is a type error, because an inline value would hide the
  layer's states. A class left on a control holds layout only as well.
- **Native buttons:** the frontend lint rejects a native `button` outside this
  folder. A button that is not a command, such as a part of a slide's picture
  or a cell's conflict mark, carries a suppression that says why. A `summary`
  that keeps the browser's marker stays native.
- **Icons:** [controls/icons.tsx](controls/icons.tsx) names each icon by its
  meaning, with the meanings of the design's icon registry under their
  registry ID. The import-boundary lint rejects the icon package anywhere
  else. An icon is decoration: its control or the text beside it carries the
  name.

The theme's colour scheme and the accent of native controls come with the
theme's variables in `cartularyDesignThemeCssText`; a feature stylesheet
declares neither.

## Recovery presentation boundary

| File | Responsibility |
| --- | --- |
| [workbookRecoveryNavigation.ts](workbookRecoveryNavigation.ts) | Instance-scoped metadata registration, logical-work counts, semantic parent routing, selected attachment and disposal; a selection whose source conceals its item while the runtime is suspended stays selected until that source's next update settles it. No execution state. |
| [WorkbookRecoveryBoundary.tsx](WorkbookRecoveryBoundary.tsx) | Owner adapters, detail portals and inspector/dialog attachment coordination. |
| [workbookRecoveryNavigation.node.test.ts](workbookRecoveryNavigation.node.test.ts) | Identity continuity, deduplication, ordering, stale registration/activation, withdrawal, selections held through suspension, and disposal. |

Publish safe metadata only while the owner authorizes it. Preserve the owner's
logical identity through capture and refresh, with child conflicts and covered
surface reads attributed to their parent. Each owner subscribes independently;
registration tokens fence retired publishers. The Workbook shell owns one list
and detail host; features own their forms, requests, receipts and detach policy.

Workbook layout owns the single auxiliary dock host for Record, Work and
Recovery. Its adjacent and responsive overlay geometry keeps navigation and
status outside the panel; feature owners retain operation state.

Overlay consumers may supply `onRestoreFocus` to `useRegisteredOverlayNavigation`
when return focus belongs to a semantic owner. Without it, the registered DOM
trigger/fallback behavior is unchanged. Consumers wire item focus and overlay
blur; focus exit closes without restoration and Tab remains native by default.
