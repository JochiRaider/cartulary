# reportBuilder/editor/

[Report builder / parent](../README.md)

The open deck's slide canvas and the drawer's block controls (design §13.2;
Report Composition §§7, 9 and 10). Every change goes through the open deck's
`change` as one `DeckEdit` from [model/deckEdits.ts](../model/deckEdits.ts),
or one composed from them, and each region shows the refusal's message where
the change was made.

The canvas draws the slide with the live view scaled to fill the space it
has. Writers edit the title, text blocks and speaker notes in place, select a
block, move and size rows, columns and blocks by dragging or from the ribbon's
menus, delete them, adjust an image's crop with handles, and step through
reveal steps; choosing a selected diagram or image again opens its controls
in the drawer. Viewers see the slide read-only. Pointer drags show the change
while dragging, apply one change on release and are cancelled by Escape; the
ribbon's menus and the drawer's fields are their keyboard paths. The canvas's
tools and refusals render into the open deck's ribbon through a portal.

The block drawer opens only for writers and holds the selected block's
content controls; its place, height and Delete are on the canvas. It shows the
block's kind, then what its kind needs: the text size; the Mermaid text with its drawing, why it
is not drawn and the small-text caution with its move to a new slide; or the
image's evidence record, Replace, alt text, caption, badge, crop and covers.
The drawer draws the block alone on a slide at full width with the live view
([SlideView](../view/SlideView.tsx)), so a diagram redraws shortly after its
text stops changing and an image shows its crop and covers applied. Crop and
covers are numbers in the image's stored pixel grid (REQ-RC-126), read through
Evidence's preview; while the grid is unknown, any whole numbers from 0 are
taken.

A text block is edited where the slide shows it, by an editor drawn with the
slide kit's own elements and stylesheet. The kit goes on drawing the slide;
only the edited block's drawing is hidden under the editor's, and it keeps the
room the text needs, so nothing on the slide moves. A typed or pasted character
is that character; forms come from the ribbon's text tools alone (REQ-RC-109).
The editor library is ProseMirror, imported only under
[slideText/](slideText/SlideTextEditor.tsx), in a chunk of its own beside the
builder's.

## Files

### Block drawer

| File | Responsibility |
| --- | --- |
| [BlockDrawer.tsx](BlockDrawer.tsx) | The selected block's content controls: the comparison of its changed records, its kind, the text size or its kind's editor, and the polite status line for refusals. |
| [ChangedComparison.tsx](ChangedComparison.tsx) | `Changed in the incident` in the drawer: for each changed record that offers `Update`, the whole text now with removed words struck through and the whole text after with added words underlined, with `Update` and `Keep mine`. |
| [BlockPreview.tsx](BlockPreview.tsx) | An image block alone on a slide at full width, drawn by the live view at its last step, for its controls. |
| [ChangedMenu.tsx](ChangedMenu.tsx) | `Changed in the incident`: a block's changed records with their text now, as the corner mark's menu (`ChangedMarker`) and the ribbon's (`ChangedMenu`), offering `Compare`, which opens the block's controls, then `Update` and `Keep mine`. |
| [DiagramEditor.tsx](DiagramEditor.tsx) | Mermaid text in its field, a module of its own whose load starts with the builder's (the drawing is the slide's on the canvas), why it is not drawn, the first line that keeps a flowchart from drawing editing (one the editor cannot read, or reads otherwise than Mermaid drew it), the line each message names marked in the field and the message as the field's description, the small-text caution with its move to a new slide, their announcements, and dropping placements of boxes gone from the text when the analyst leaves it or the drawer closes. |
| [ImageAreaFields.tsx](ImageAreaFields.tsx) | X, Y, width and height of a crop or cover, kept on the image's grid when it is known. |
| [ImageControls.tsx](ImageControls.tsx) | An image block's record, Replace, Evidence's reason when withheld, `Use the new file` for a replaced file, alt text, caption, badge, crop and covers. |
| [blockDrawerStyles.ts](blockDrawerStyles.ts) | The drawer's layout under the builder's root class, from design tokens. |
| [blockEdits.ts](blockEdits.ts) | The move of a block to a new slide of its own, cover edits on the deck as it stands, and the drawer's one-block slide. |
| [diagramFaults.ts](diagramFaults.ts) | Why a diagram is not drawn, in plain words, with the line of a parse error or of a refused statement, and the announcement when its text stops parsing. |
| [diagramText/DiagramTextField.tsx](diagramText/DiagramTextField.tsx) | The Mermaid text field as a component: the one module that brings the editor library, in a chunk of its own beside the builder's. The element that holds the view is a field host of the control layer, which draws the field's frame at rest, focused and invalid. |
| [diagramText/diagramTextView.ts](diagramText/diagramTextView.ts) | The field's CodeMirror view: line numbers, the marker and underline on a marked line, the words set apart, the suggestion list and its keys, the field's own undo, a refused change taken back, the deck's changes shown without moving the caret, and a press outside the text: in the frame's blank part it puts the caret at the text's end, on a line's number or marker at that line's start. Tab is unbound; Escape is bound only while the list is open. |
| [diagramText/diagramTextTokens.ts](diagramText/diagramTextTokens.ts) | Which words of a line are set apart: the word that begins the diagram, the words that open a statement of its type, and comments. No editor library. |
| [diagramText/diagramTextWords.ts](diagramText/diagramTextWords.ts) | What the field suggests at the caret: type words for the text's first word, the names of boxes, participants and states other lines hold, and the deck icon list after `icon:` in a flowchart. No editor library. |
| [imageGrid.ts](imageGrid.ts) | The stored pixel grid of an image block's file, and areas kept on it. |

### Slide canvas

| File | Responsibility |
| --- | --- |
| [SlideEditor.tsx](SlideEditor.tsx) | The slide canvas: the live view scaled to fit, the title and text blocks edited in place, selection, drawing editing of a flowchart Mermaid drew as the editor reads it, the focused box and a drop's box for insertions, reveal steps, changed-record marks, why a diagram is not drawn on its block for every role, `Use the new file` on a replaced image, a selected image's marks and covers, its ribbon tools and refused edits, and compact speaker notes; read-only for viewers. |
| [useTextEditing.tsx](useTextEditing.tsx) | One text block's edit in place: the editor over the block, what the slide draws under it, the text tools, and when the edit ends (Escape, `Done`, or focus leaving both the text and its tools). |
| [textTools.tsx](textTools.tsx) | The ribbon's text tools, shown while text is edited: the forms as toggles, `Language`, `Color` and `Start at` when the caret is in something that has one, the block's Step and Dim, and `Done`. A text tool acts on the text's selection and gives focus back to the text. |
| [textForms.ts](textForms.ts) | What the text tools show and ask for, as types both the ribbon and the editor know. No editor library. |
| [useHeldRibbon.ts](useHeldRibbon.ts) | The ribbon's room kept as it was while text is edited, so tools that come and go with the caret do not move the slide. |
| [typingAcknowledgement.ts](typingAcknowledgement.ts) | The mark for an accepted key, which the typing measurement reads. |
| [slideText/SlideTextEditor.tsx](slideText/SlideTextEditor.tsx) | The editor as a component: the one module that brings the editor library. |
| [slideText/slideTextView.ts](slideText/slideTextView.ts) | The ProseMirror view in a shadow root at the block's place and scale: keys, the text's own undo, a change the deck refuses taken back, the deck's changes shown without moving the caret, and room for text composed with an input method. Tab inserts nothing. |
| [slideText/slideTextDocument.ts](slideText/slideTextDocument.ts) | The editor's document, node for node a text block's stored content and drawn with the kit's elements, and the way between the two. |
| [slideText/slideTextDrawing.ts](slideText/slideTextDrawing.ts) | What the kit derives from the text, as decorations: tags, margin badges, code colors, variation selectors left out, and the room of an empty line. |
| [slideText/slideTextLines.ts](slideText/slideTextLines.ts) | The lines of every block, and turning lines into a list, a code block, a strip or paragraphs, one line for one line. |
| [slideText/slideTextCommands.ts](slideText/slideTextCommands.ts) | The text tools' commands, and which forms a selection has and can be given. |
| [slideText/slideTextTyping.ts](slideText/slideTextTyping.ts) | Typed text, line ends, deleting across lines, and the caret at a badge's or swatch's edge. |
| [slideText/slideTextRows.ts](slideText/slideTextRows.ts) | Home, End and the arrows up and down in a row that holds a badge or a swatch, which the browser takes for a line of its own, and the arrows up and down from, to and between the cells of a table. |
| [slideText/slideTextTables.ts](slideText/slideTextTables.ts) | Tables: making one of lines and taking it away, rows, columns, headings and widths, the keys between cells, whole selected cells, and copied cells put into a table, with the limit a table past one is refused by. |
| [slideText/tableWidths.ts](slideText/tableWidths.ts) | A table's column widths as whole numbers from 1 to 100: a part of the table typed in percent, and an edge moved between two columns. |
| [slideText/slideTextColumnEdges.ts](slideText/slideTextColumnEdges.ts) | Dragging the edge between two columns: drawn while it is held, one change when it is let go, cancelled by Escape. |
| [slideText/copiedCells.ts](slideText/copiedCells.ts) | Reads the places and characters of cells copied outside the builder from the copy's markup, in a document that runs and requests nothing. |
| [slideText/slideTextSelection.ts](slideText/slideTextSelection.ts) | The first and last place of the text for a caret, and all of it selected, where a list's marker would stop the browser. |
| [slideText/slideTextUpkeep.ts](slideText/slideTextUpkeep.ts) | After each change: a list whose items changed is numbered again from its start, and what holds no characters stays only while the caret is in it. |
| [slideText/slideTextClipboard.ts](slideText/slideTextClipboard.ts) | Copying characters for other programs and forms under a type of the builder's own; copied cells pasted as a table where one goes, and anything else as characters. |
| [DeckIconGlyph.tsx](DeckIconGlyph.tsx) | A glyph of the deck icon list as a box with that icon shows it, drawn from the slide kit's glyph data: deck content beside the icon's name in the Shape menu, not an icon of the interface. |
| [DrawingOverlay.tsx](DrawingOverlay.tsx) | Drawing editing's controls over each drawn box, group and arrow: box drags with an outline, arrow-key moves, connector drags that add an arrow, labels edited in place, selection by click, Shift-click or Space, and Escape to cancel a drag or leave. |
| [drawingSelection.ts](drawingSelection.ts) | The drawing selection: parts in the order chosen, an arrow with its two ends, only parts the text still holds, the boxes and arrows the Step and Dim tools act on (a group's boxes included), and each part's step from the reveals. |
| [drawingEdits.ts](drawingEdits.ts) | Each drawing action as one new Mermaid text through the slide kit's flowchart writer, with the placements and sources of removed parts dropped and a new part's copied sources targeted at it; the first line the reader reads otherwise than Mermaid's drawn places. |
| [drawingGeometry.ts](drawingGeometry.ts) | How the kit fits a drawing into its block, where each drawing control and label field sits, a drop point in drawing units, and a box's hand placement after a drag or a key. |
| [drawingTools.tsx](drawingTools.tsx) | The ribbon's drawing tools: add box, add group, Connect (first from the first selected box to the second), label, shape, color, line, delete, Arrange automatically and Done, with the step and dim tools between. Shape lists the box shapes, then each icon of the deck icon list by its glyph and its name, then No icon. |
| [ImagePartsOverlay.tsx](ImagePartsOverlay.tsx) | A selected image's marks and covers on the canvas: one focusable control each, drawn with a tool on by drag or click, moved and resized by pointer and by keys, a label's words edited in place, a dashed outline for a mark of a later step, and Escape to cancel a drag. |
| [imageParts.ts](imageParts.ts) | Image marks and covers on the image's stored grid: slide points to image pixels, new and drawn parts, key steps, moves and resizes kept on the image, their names for announcements, and their edits on the image as it is when they apply. |
| [imageTools.tsx](imageTools.tsx) | The ribbon's image tools: Highlight, Arrow, Label and Cover (a keyboard press adds one in the middle of the picture, a click turns the tool on; unavailable while the image is not drawn), and the selected mark's Color, Step and Delete. |
| [useImageParts.tsx](useImageParts.tsx) | The selected image's part, tool, focus and label editing, its edits through the deck with their announcements, the slide shown at a mark's step, and its tools listed as unavailable while it loads or is withheld. |
| [stepTools.tsx](stepTools.tsx) | The step control that shows the slide at any step, named `Start` and then `Step 1 of 3` and so on, the Step menu (`Always shown`, or a step up to one past the slide's last, at most 20, the current one marked), and the Dim toggle. |
| [stepBadges.ts](stepBadges.ts) | Where the canvas puts a step number beside each block, flowchart box and arrow that has a step; builder controls, never drawn into the slide. |
| [ToolButton.tsx](ToolButton.tsx) | A ribbon button that draws its icon before its label, stays focusable and is announced as unavailable when it cannot act, and the ribbon's toggle button: a button with a pressed state for a tool that is armed and for a property of the selection switched on and off. |
| [canvasDrag.ts](canvasDrag.ts) | Pointer drags of column and row boundaries, blocks and crop handles: the change shown while dragging, applied on release, cancelled by Escape. |
| [canvasGeometry.ts](canvasGeometry.ts) | Where the kit drew the title, rows, columns and blocks, the canvas controls over them, drop places, twelfths, row shares and crops for drags. |
| [canvasPlaces.ts](canvasPlaces.ts) | The column the controls act on, where an added block goes, keyboard move targets, column resize steps and the move announcement. |
| [canvasStyles.ts](canvasStyles.ts) | The canvas region's stylesheet, from design tokens. The title, columns, blocks, drawing parts, image parts and the changed-record mark are picture parts: the control layer paints them at rest and under the pointer, and this sheet keeps their layout, selected and focus rules. |
| [canvasToolbar.tsx](canvasToolbar.tsx) | The canvas's ribbon tools: insert a block, the Block, Column and Row menus and height choice that are every drag's keyboard path, Edit block, Edit drawing, the selected block's Step and Dim, and the steps. |

## Tests

### Block drawer

| File | Responsibility |
| --- | --- |
| [BlockDrawer.test.tsx](BlockDrawer.test.tsx) | Each kind's content controls, text size, no height or Delete, a block that left the slide, refused edits' messages, and the comparison of changed records with its marks, names and two actions. |
| [DiagramEditor.test.tsx](DiagramEditor.test.tsx) | Typing saves through `setDiagramMermaid` with no drawing of the drawer's own, the error's line shown and announced once per new error, the line each message names marked in the field with the message as its description, other reasons, the line keeping a flowchart from drawing editing, placements dropped on leaving the text or closing on Escape, the small-text caution announced once, and the move to a new slide. |
| [diagramText/DiagramTextField.test.tsx](diagramText/DiagramTextField.test.tsx) | The field's name, description and line numbers outside its text, typing, a refused change, the deck's changes and the field's undo, marks by line, a press in the frame's blank part, the suggestion list's keys with focus in the text, and Tab inserting nothing. |
| [diagramText/diagramTextTestSupport.ts](diagramText/diagramTextTestSupport.ts) | How a unit test reaches the field: wait for it, place the caret, type, paste, and read its text and marks. |
| [diagramText/diagramTextTokens.node.test.ts](diagramText/diagramTextTokens.node.test.ts) | The words set apart for each diagram type, whole words only, and comment lines. |
| [diagramText/diagramTextWords.node.test.ts](diagramText/diagramTextWords.node.test.ts) | Type words for the first word, names by diagram type outside labels and messages, and icon names with the value each entry writes. |
| [ImageControls.test.tsx](ImageControls.test.tsx) | Replace, alt text, caption and badge, the crop from the stored grid and without it, Reset, covers up to 50, and a withheld image's reason. |
| [blockDrawerTestSupport.tsx](blockDrawerTestSupport.tsx) | A stand-in open deck that applies the drawer's edits and can close the drawer on Escape, fake builder services and Evidence previews, and live-view reports. |
| [blockEdits.node.test.ts](blockEdits.node.test.ts) | The move to a new slide keeps the block and the title and passes the kit's check; cover edits; the one-block slide. |

### Slide canvas

| File | Responsibility |
| --- | --- |
| [SlideEditor.test.tsx](SlideEditor.test.tsx) | Drawing and reports, in-place title, text and notes editing with Escape, viewers, the text tools with focus given back, a list's start, a table's tools and keys, a pasted table past a limit, the ribbon's held room, when a text edit ends, text the deck refuses, why a diagram is not drawn on its block, selection and opening a chosen block's controls, the row, column and block menus, boundary, block and crop drags with Escape, adding blocks, steps, refusals, the move announcement, drawing editing's start and its refusal for a flowchart drawn otherwise than read, box moves, Arrange automatically and leaving, the drawing selection with its focused box and a drop's box, Step, Dim and step numbers for blocks, boxes and arrows, and image marks and covers by keyboard and pointer. |
| [slideText/slideTextCommands.node.test.ts](slideText/slideTextCommands.node.test.ts) | Each form given and taken away with every character kept, languages, colors and starts, and what each selection offers. |
| [slideText/slideTextTyping.node.test.ts](slideText/slideTextTyping.node.test.ts) | Typed and pasted marks as characters, the builder's own copies, line ends, deleting across lines, label edges, renumbering, and that stored content is always one the deck takes. |
| [slideText/slideTextTables.node.test.ts](slideText/slideTextTables.node.test.ts) | Tables made and taken away with every character kept, rows, columns, headings and widths, cell by cell keys, whole selected cells, and cells copied, pasted and dragged. |
| [slideText/tableWidths.node.test.ts](slideText/tableWidths.node.test.ts) | Widths for a percentage and for a moved edge, at every bound. |
| [slideText/copiedCells.test.ts](slideText/copiedCells.test.ts) | Cells read from a spreadsheet's, a web page's and the workbook's markup, what is no table of cells, markup that would run or request something, and pasting each. |
| [slideText/slideTextTestSupport.ts](slideText/slideTextTestSupport.ts) | Slide text in short form and editor states named by their words, for these. |
| [drawingSelection.node.test.ts](drawingSelection.node.test.ts) | Picking alone and by toggle in order, an arrow's ends, parts the text no longer holds, a group's boxes as targets, and steps read from the reveals. |
| [drawingEdits.node.test.ts](drawingEdits.node.test.ts) | Adding, connecting, relabelling and deleting as line-exact changes, placements and sources kept or dropped with their parts, refused labels and text, the next arrow number, and the first line read otherwise than Mermaid's drawn places. |
| [drawingGeometry.node.test.ts](drawingGeometry.node.test.ts) | The drawing's fit in its block, the controls' places, Tab order and label fields, and box placements after a drag or a key. |
| [imageParts.node.test.ts](imageParts.node.test.ts) | Slide points to image pixels and parts to the slide, drags into parts with an arrow's direction, the keyboard's middle part, moves and resizes kept on the image, part names, and mark and cover edits with the 50-mark limit and a label's words. |
| [canvasGeometry.node.test.ts](canvasGeometry.node.test.ts) | Drop places and lines, column twelfths, row shares, crops after a handle drag, and the title band and control layout. |
| [canvasPlaces.node.test.ts](canvasPlaces.node.test.ts) | Default and added-block places, keyboard move targets and edges, column resize and announcement text. |
