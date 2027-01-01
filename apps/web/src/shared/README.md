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
| [listTimestamp.tsx](listTimestamp.tsx) | The one form of a timestamp in a list: UTC to the second, with the complete value as the element's time and tooltip. The directory, the audit tables, Reporting and the Report builder use it; History uses the `utc_offset` form, which adds the numeric offset Design requires there. An inspected record shows the complete value through `RecordTimestamp`. The boundary lint fails on a stored timestamp rendered as text. |
| [ListAppend.tsx](ListAppend.tsx) | The one command of a list that appends (Design §12.8): the owner names it (`Load more`, `Show more`, `Load older entries`) and says whether a later page exists and whether its page is being read. The command is drawn while a later page exists, is marked busy and keeps keyboard focus while its page is read, and after the last page stays, unavailable, only while it holds focus. No row that arrives takes focus. A failed read the owner passes in is stated before the command, and the same command becomes its `Retry`, so a failure moves no focus either; an owner with a wider recovery command keeps that command and passes no failure. |
| [ListPaging.tsx](ListPaging.tsx) | The one paging control of a list read in pages (Design §12.8): `Previous`, the page position and `Next`, drawn only while the result has another page, with the list's own commands beside them. A command with no page in its direction stays, unavailable, and a command whose read is in flight is marked busy and does nothing. When a focused command of the navigation is no longer drawn, focus moves to the list; that holds for the list's own commands too, such as a Retry that leaves once its read succeeds. `indexPaging` derives the same from a page index and a page count. |
| [countNoun.ts](countNoun.ts) | A count with its noun in the right number (`1 table`, `2 tables`), from a singular and a plural. |
| [dataTable.ts](dataTable.ts) | The one presentation of a table built from `table` elements: the class a table takes, the class of a cell that holds a technical value, and the rules, which the application mounts once. Cell text and a command in the same row share a baseline. A table adds layout only, such as a least width or fixed columns. |
| [FileSubmission.tsx](FileSubmission.tsx) | Choosing a file for a form whose command sends it (Design §12.5). `useFileSubmission` holds whether a submission was refused for want of a file and returns the file or moves focus to the chooser; `FileChooser` draws the label, the native file input the control layer paints, the chosen file's name and the message. A form that opens the chooser and acts on the choice does not use it. |
| [PanelHeader.tsx](PanelHeader.tsx) | The header of a panel that closes: the line that says what the panel belongs to, its title, and its one close control, an icon button named for the panel it closes (`Close incident controls`, `Close account settings`). The Controls drawer, the Account settings dialog, the two deployment-user dialogs and the New incident dialog take their header from it; its side inset is the body's. |
| [controls/controls.tsx](controls/controls.tsx) | The control layer's components: `Button`, `IconButton`, `Tab`, `MenuItem`, `Chip`, `ButtonLink` and `DisclosureSummary`, and `InformationChip` for a chip that is read and not pressed, with `FieldGroup`, `FieldLabel` and `FieldLabelText` for a group of fields and a field's label, `TextField`, `TextArea` and `Select` for a field, `Checkbox` and `Radio` for a choice, `FileInput` for the native file input, and the menu parts: `Menu` for a menu whose items lie on its own surface, and `MenuPanel` with `MenuItems` for a surface that holds menus beside text that is no item. No other production file sets `role="menu"`. A menu's owner places the surface, opens and closes it and moves focus in it; the surface paints, scrolls its items alone, bands an edge that cuts them and takes the room its owner names in `room` or gives as `style.maxBlockSize`. Each control names its family and tone; the stylesheet in `@cartulary/ui-contracts` paints it. Their `style` is typed as layout only. A `Tab` is chosen by `aria-selected` or `aria-current` and takes no `aria-pressed`; `tabListKeyTarget` gives the tab a tablist key moves to. |
| [controls/MenuButton.tsx](controls/MenuButton.tsx) | A quiet button that opens a menu under itself, `MenuButton`, and the same entries as a context menu at a point, `useContextMenu`, on the shell's overlay navigation. An entry that cannot act stays listed and unavailable; a menu whose entries all are takes focus itself, so its keys and a press outside still close it. `hideLabel` shows the mark alone, as wide as the least dense target, with the label as name and tooltip; `renderTrigger` draws a trigger that is no command of a bar. |
| [controls/menuRoom.ts](controls/menuRoom.ts) | What the layer's menu surface measures (Design §12.6): the room on the side of the control a menu opens from, up to the window's edge or the nearest ancestor that clips; which edges of the surface cut its items; and the scroll of the surface alone that brings the focused item inside it. Only `controls.tsx` imports it. |
| [controls/icons.tsx](controls/icons.tsx) | The semantic icon map and its `Icon` component. It is the only importer of the icon package: a site names an icon by its meaning. |
| [displayName.ts](displayName.ts) | Shared display-name validation. |
| [incidentResource.ts](incidentResource.ts) | Incident-resource validation and ordering of authoritative observations. |
| [publicError.ts](publicError.ts) | Shared public-error normalization helpers and the closed client-local error-code set. `safePublicText` is the one filter for server text that is shown. |
| [publicErrorPresentation.ts](publicErrorPresentation.ts) | Maps structured public errors and operation families to safe presentation. |
| [sheetRef.ts](sheetRef.ts) | Workbook sheet-reference validation, stable keys, and semantic equality. |
| [useRegisteredOverlayNavigation.ts](useRegisteredOverlayNavigation.ts) | Overlay keyboard navigation and focus restoration through registered semantic element refs. It moves focus for an item that has left the page and never for one that became unavailable; arrow keys reach `aria-disabled` items only when the consumer asks. |
| [useTransientMessageController.ts](useTransientMessageController.ts) | Counts a transient message's visible time and ends it. It returns one ref for the message's element: the message is counted while that element is attached, and held while the pointer or the focus is in it, by the browser's own `mouseenter`, `mouseleave`, `focusin` and `focusout`. React's `onMouseEnter` is not used: it is not delivered when the element the pointer came from was removed. The status line of a workspace and the membership panel are its consumers. |
| [WorkspaceStatusLine.tsx](WorkspaceStatusLine.tsx) | What an extension workspace reports on the status strip, as typed items (a state, a confirmation, an error), and the one line that joins them, gives them their live regions and ends a confirmation on its clock. The workbook's status strip renders it; a workspace passes items and no markup. |
| [workbookFocusLandmarks.ts](workbookFocusLandmarks.ts) | Element IDs of the shell controls that end the focus fallback ladder (surfaces menu, More views, incident identity) and their lookup from any surface. |
| [workbookShellContracts.ts](workbookShellContracts.ts) | Shared app/workbook shell contracts for account identity, application menu handoff, incident-controls renderer props, and the authorization-recovery capability and outcomes. |

## Tests

| File | Responsibility |
| --- | --- |
| [controls/controls.test.tsx](controls/controls.test.tsx) | Tests that each component names its family and tone, defaults to a plain button, keeps the caller's layout and cannot have its family or tone replaced, that an information chip names its tone without becoming a control, and that a picture part names its kind and no family. Also tests that a field group is a named `fieldset` with its frame and that a label names its row. |
| [controls/icons.test.tsx](controls/icons.test.tsx) | Tests that every meaning draws as hidden decoration naming its meaning, and that two registered meanings of one context have different glyphs. |
| [publicError.node.test.ts](publicError.node.test.ts) | Direct tests for allowlisted public detail projection, unsafe-message sanitization, and client code disjointness from registered server codes. |
| [publicErrorPresentation.node.test.ts](publicErrorPresentation.node.test.ts) | Tests structured error presentation by operation context without inspecting human messages. |
| [ListAppend.test.tsx](ListAppend.test.tsx) | Tests that the command is drawn while a later page exists, is busy, inert and focused while its page is read, stays unavailable after the last page only while it holds focus, becomes the retry of a failed read beside the owner's statement, and is unavailable for the owner's other reason. |
| [ListPaging.test.tsx](ListPaging.test.tsx) | Tests that paging is drawn only while the result has another page, that an unavailable or busy command stays and does nothing, and that focus moves to the list when a focused paging command or one of the list's own commands is no longer drawn. |
| [FileSubmission.test.tsx](FileSubmission.test.tsx) | Tests that a submission with no file sends nothing, marks the chooser, describes it with the message and moves focus to it; that a choice clears the message; that the name beside the chooser is the owner's file; and that the input is emptied when the owner drops the file. |
| [PanelHeader.test.tsx](PanelHeader.test.tsx) | Tests that the header titles the panel and closes it by one icon button that is named and tipped by its label. |
| [countNoun.node.test.ts](countNoun.node.test.ts) | Tests zero, one and two. |
| [useRegisteredOverlayNavigation.test.tsx](useRegisteredOverlayNavigation.test.tsx) | Tests registered overlay focus reconciliation, restoration cancellation, removed items, and an unavailable item that a press on a blank place leaves. |
| [useTransientMessageController.test.tsx](useTransientMessageController.test.tsx) | Tests visible-time dismissal, hover/focus pausing, a pointer that arrives with no `mouseout` before it, that a message is counted only while its element is attached, and transient-message lifetime. |
| [WorkspaceStatusLine.test.tsx](WorkspaceStatusLine.test.tsx) | Tests that states and confirmations share one polite line, that an error is an alert apart from it, and that a confirmation leaves after its visible time, held by the pointer, while states and errors stay. |
| [typeRole.node.test.ts](typeRole.node.test.ts) | Checks that no source of the client names one member of the compact metadata role by itself: a text takes a role whole, from `cartularyTypeRoleStyle` or `cartularyTypeRoleCssText` of `@cartulary/ui-contracts`. |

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
  place-marking button is a `Tab`; a toggle, which arms a tool or switches a
  property on and off, is a `Button` with `aria-pressed` and never a `Tab`; a
  pressable chip is a `Chip`, whose tone is
  `neutral`, the state of its mention, or `conflict` for a cell's conflict
  mark. A chip that is only read is an
  `InformationChip`: it has its tone's rest paint and no state.
- **Focus ring:** the layer draws the one ring, on `:focus-visible`, for its
  controls and for any other focused place: a link, a disclosure, a region
  that scrolls. A surface adds a rule only to draw the ring inside an edge
  that would clip it, or for a place the program focuses.
- **Text roles:** a text takes a role of Design §6.2 whole, from
  `cartularyTypeRoleStyle` in a style object or `cartularyTypeRoleCssText` in
  a stylesheet.
- **Icon buttons on a line of text:** an `IconButton` has the baseline of a
  labelled button, from an empty label the stylesheet adds. Place it beside
  text or labelled buttons with baseline alignment and it sits on their line;
  it needs no offset of its own.
- **Selection:** a control is the chosen one by the attribute its role calls
  for (`aria-selected`, `aria-checked`, `aria-pressed` or `aria-current`). The
  layer paints it; a component adds no selected style of its own. A chosen
  control that is disabled takes the disabled fill and ink and keeps the cue
  that does not depend on colour: a tab its indicator, a menu item its weight.
- **A command that waits:** a `Button` or an `IconButton` whose own request
  is running says `pending`. The layer marks it busy and unavailable, draws
  it as loading and not as unavailable (Design §12.3), ignores a press and
  keeps it a tab stop. A browser takes keyboard focus from a
  button that is natively disabled, so `pending` never disables one, whatever
  `disabled` says.
- **A command that is unavailable:** `disabled` means unavailable for any
  other reason. The layer disables the command natively, so it is no tab
  stop, with one exception from Design §12.2: a command that becomes
  unavailable while it holds keyboard focus keeps it, marked
  `aria-disabled` with a press ignored, until focus departs. A pressed
  command therefore keeps focus, and no caller hands focus to a neighbour
  because the pressed command became unavailable. Code that returns focus
  to a command first reads its `disabled` property, which is true only
  when the command cannot take focus. No caller writes `aria-busy` or
  `aria-disabled` on a button of the layer; the components' types reject
  both.
- **A command drawn only while it is of use:** a part that stops drawing a
  command once it has nothing to do reads `useHoldsFocus` from the layer,
  the same focus tracking the hold uses, and keeps the command drawn while
  it holds keyboard focus. [ListAppend.tsx](ListAppend.tsx) is that part
  for a list that appends; a site draws no `Load more` of its own.
- **Field groups and labels:** a group of fields is a `FieldGroup`, a
  `fieldset` with none of the browser's frame. `frame="bounded"` gives it the
  hairline boundary; its `legend` takes the label type, the compact metadata
  role in the muted ink. A group that a section's title names has no
  `legend`: the title is a heading in the section heading type, and the
  group takes its name from it by `aria-labelledby`. A frame of another kind
  is drawn by a part inside the group. A field's label is a `FieldLabel`
  when the `label` holds only its text. A `label` that also holds its field
  stays a native element, for its layout, and wraps the text that names the
  field in `FieldLabelText`, so the field and a message inside the label do
  not take the label's type. In a row of commands either takes
  `row="command"`, the commands' type. A class or style on these parts holds
  layout only. A `label` around a checkbox or a radio is not a field's label
  and stays as it is. `disabled` on a group makes every part of the layer
  inside it unavailable, at any depth. The `fieldset` says `aria-disabled`
  and is not natively disabled: a natively disabled one would disable the
  part that holds keyboard focus too, and the browser would drop focus.
- **Fields:** a single-line text field is a `TextField`, a multiline one a
  `TextArea` and a native select a `Select`. The layer sets a field's box,
  padding, radius and type and paints it from the `text_input` rows of
  Design §12.2: at rest, read-only (`readOnly`), dirty (the `dirty` prop),
  focused, invalid (`aria-invalid`) and disabled. Where two states hold at
  once, the later one in that list paints. The two-pixel border of the
  focused and the invalid row is a one-pixel border with a one-pixel ring
  inside it, so no state moves the field's text. A field's `style` is layout
  only; `fieldFillStyle` is the layout of a field that fills its row. A
  caller says `disabled` and the layer writes `aria-disabled`: a field that
  becomes unavailable while it holds keyboard focus stays focusable and
  takes no change until focus departs.
- **The default control's height:** the layer names one block size, 32 px,
  the default control height of Design §8.3A. A `TextField` and a `Select`
  that shows one value have it exactly, in every state, so the two are level
  whichever element draws them (Design §12.5). A primary, secondary, ghost
  or danger `Button` and the file chooser's button have it at least and grow
  with a label that wraps (Design §12.4). A compact or quiet command keeps
  the quiet command's least size, and a `TextArea` and a `Select` that lists
  its options grow with their rows; a select lists its options when it has
  `multiple` or a `size` above one. The rule has no specificity: a component
  that states a size of its own replaces it. The sign-in pages state 44 px
  for a field and for a primary or secondary button (Design §4.5), and a
  grid cell sizes the commands inside it. The browser tests' page-wide
  control check holds a page to those heights (`D-AC-116`): a shown field of
  one line is 32 px, or 44 px inside the sign-in pages' shell; a shown
  select that lists its options shows the rows its size names; and a shown
  button that keeps the layer's padded box is at least 32 px.
- **Editors that are not fields:** an editor that takes its box from what it
  edits, a grid cell's editor or an editor on the slide canvas (Design
  §12.1), says `box="content"`. The layer names it and paints nothing, so
  its class and style are its owner's.
- **A field another library draws:** the element that holds it spreads
  `cartularyFieldHostAttributes`, and the layer frames that element as a
  field at rest, with focus inside it and with an invalid control inside
  it. The host has a pixel of padding, so what it holds does not cover the
  ring. The Report builder's Mermaid text field is the one host.
- **Choices:** a checkbox is a `Checkbox` and a radio button a `Radio`. The
  browser draws both. The layer adds the focus indicator and the same hold,
  and their style is their owner's.
- **File choosers:** the native file input is `FileInput`. Shown, its button
  is painted as a secondary button in every state and it draws no text of
  its own; use `FileChooser` of [FileSubmission.tsx](FileSubmission.tsx),
  which shows the chosen file's name beside it. With `hidden` it draws
  nothing, and a command of its owner opens it.
- **Menus:** a menu item draws no surface of its own at rest, so the element
  that holds the items paints it. For a menu that element is the layer's:
  `Menu` is a surface that is the menu, `MenuPanel` a surface that holds more
  than one menu, and `MenuItems` a menu on a surface another part draws. The
  surface owns its paint, its scrolling, the band at an edge that cuts items
  and the room beside its control (Design §12.6); an owner gives it a place,
  a size and the layout of its items, through `MenuSurfaceStyle`. A list box
  that floats over the page paints `--ct-colors-surface-1` itself.
- **Style is layout only:** a control's `style` is typed `ControlLayoutStyle`,
  which has no background, text colour, border, shadow, outline, opacity or
  cursor. Setting one is a type error, because an inline value would hide the
  layer's states. A class left on a control holds layout only as well.
- **Native buttons:** the frontend lint rejects a native `button` outside this
  folder. A button that is a part of a picture and not a command, such as a
  slide's thumbnail or a region of the slide on its canvas, is a
  `PicturePart` of a declared kind. The layer paints each kind at rest and
  under the pointer, so pointer states are declared once; the surface that
  draws the picture lays the part out and shows which is chosen or focused,
  by rules that name the part's class. A kind is added in
  `cartularyPicturePartKinds` with its reason and its pointer cue. A cell's
  conflict mark carries a suppression that says why.
- **Native field sets:** the same rule rejects a native `fieldset`. Every
  group is a `FieldGroup`, whatever it groups. The browser tests'
  page-wide control check (`expectAllInteractiveControlsNamed`) also fails
  on a `label` of a text field or a select whose text is outside the layer,
  and on a legend that does not take the layer's type.
- **Native form elements:** the same rule rejects a native `input`, `select`
  and `textarea`. A stylesheet written in source does not paint a field or
  draw its focus indicator; a rule that lays fields out names them by
  `[data-ct-field]` or by a class of its owner. The browser tests'
  page-wide control check also fails on a shown `input`, `select` or
  `textarea` the layer does not name, and on a field at rest that does not
  paint the default row.
- **Native summaries:** the same rule rejects a native `summary`. The command
  of a disclosure is `DisclosureSummary`: a button of the layer, quiet unless
  it stands in a bar of secondary commands, that keeps the browser's marker
  before its label as its only cue of open and closed.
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
