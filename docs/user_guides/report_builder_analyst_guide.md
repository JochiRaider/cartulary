# Report Builder Analyst Guide

This guide is non-normative and analyst-facing. It describes how to lay out a
presentation for an incident in the report builder, present it and export it
as a PDF. It defines no behavior. If it conflicts with the Report Composition
NLSpec or the Cartulary normative core, they win.

- Status: Non-normative.
- Audience: Analysts on an incident whose deployment claims the
  `snapshot_reporting` profile.
- Sources: Section 11 lists the documents this guide restates.

## 1. What the builder is for

A deck is a set of slides an analyst lays out from the incident's evidence
screenshots, Mermaid diagrams and text, for a briefing or a handoff. The
builder checks a draft's structure and size limits when saving. It never
requires a section, a source or a marker. Only incident members can see a
deck. Its exports are internal.

Open the builder from **More views**, under **Extensions**, as **Report
builder**. Closing the incident still allows you to create decks and to
edit and export active decks if you have editing rights.

## 2. Decks

The list shows active decks first, followed by decks marked **Retired**.
Within each group the most recently changed decks appear first. Choose
**Show more** to see additional rows.

Everyone with access to the incident can **Open** a deck. Viewers always
open it read-only. Incident editors, reviewers and admins can also create
decks and work on active decks.

- **Create deck** starts from an empty deck, a starter deck or a single starter
  slide, and opens the new deck.
- **Rename** edits the title in its row.
- **Copy** makes a new deck from the deck as it stands, and moves focus to the
  copy's **Open**.
- **Retire** asks for confirmation and moves the deck below the active
  decks. An export already in progress can finish.

A retired row offers only **Open**. The deck is read-only for everyone.
You can still **Present** it and use **Past exports** to open or download
a retained PDF. You cannot edit the deck or start another export.

The list refreshes by itself when other analysts change decks.

## 3. Building slides

An open deck keeps the slide as large as the window allows. Around it are a
header band and a ribbon row at the top, the slide rail on the left, the
speaker notes under the slide, and a drawer on the right that opens only when
needed.

- **Header band** lets you return to the list and **Present** the deck.
  On an editable deck, you can edit the title, check the save state, **Undo**,
  **Redo** and **Export PDF**. Read-only decks offer **Past exports**.
  Ctrl+Z undoes a change and Ctrl+Shift+Z or Ctrl+Y redoes it (Cmd on a Mac).
  In a text field the shortcuts act on the text instead.
- **Ribbon:** **New slide** adds a blank slide after the selected one, and
  **Starter slide** adds one of the starter slides. The **Slide** menu
  duplicates, moves or deletes the selected slide, or copies it with the rest
  dimmed (see [Steps and dimming](#steps-and-dimming)). **Text**, **Diagram** and
  **Image** add a block right after the selected block, or at the end of the
  chosen column when no block is selected. The **Block**, **Column** and
  **Row** menus move, size, add and delete them, and the height choice sizes
  the selected block, or the row when no block is selected. **Edit block**
  opens the selected block's controls in the drawer. **Step** and **Dim** set
  when the selected block appears and whether it is faded. Slides with steps
  show the step controls here too. A change the deck refuses is explained at
  the ribbon's end.
- **Slide rail:** a numbered thumbnail of every slide in presentation order.
  Click one to show it; Up and Down move between slides. Drag a thumbnail, or
  press Ctrl+Up or Ctrl+Down, to reorder. Right-click a thumbnail, or press
  Shift+F10 or the menu key, for the same actions as the **Slide** menu.
- **Slide:** the slide as it will look. Edit the title and text blocks in
  place. A slide has up to three rows of up to four columns. Click a block to
  select it, and drag it or its row and column edges to rearrange the slide;
  Escape cancels a drag. Clicking a selected diagram or image opens its
  controls in the drawer.
- **Speaker notes:** under the slide, two lines tall until you type in them.
- **Drawer:** one thing at a time: the selected block's controls, the
  Incident panel or the export panel. Escape closes it and returns focus to
  where you were.

Every drag has a keyboard path through the ribbon's menus and the drawer's
fields. Menus open with Enter, Space or Down, move with the arrows, and close
with Escape.

### Steps and dimming

Steps let a slide build up while you present it. **Step** in the ribbon sets
the step a selected block appears on: **Always shown**, or a step from 1 to
one past the slide's last step, up to 20. The current choice has a check
mark. While you edit, a small number beside a block, box or arrow shows its
step; it is not part of the slide, so thumbnails, presenting and exports never
show it. The step controls show the slide at any step as presenting will:
**Start** is the slide before any step, then **Step 1 of 3** and so on. Content
hidden at the step shown can still be selected. Choosing a step for something
shows the slide at the step where it appears.

**Dim** fades the selected block, and pressing it again brings it back. Faded
content stays editable and keeps its place.

**Copy slide and dim the rest**, in the **Slide** menu and a thumbnail's
menu, puts a copy of the slide right after it with every block faded except
the selected one. When you are editing a flowchart as a drawing, the boxes
you have not selected are faded too, so the copy points the audience at part
of the drawing. The original slide stays as it was.

### Text on a slide

Click a text block, or press Enter on it, and edit the text where it stands
on the slide. Opening a block moves nothing. While you edit, the ribbon shows
the text tools, with the block's **Step** and **Dim** beside them. Escape,
**Done** or a click elsewhere ends the edit and keeps the text. After Escape
the block is still selected, and the ribbon shows the rest of its tools.

**What you type is what the slide shows.** `**`, a backtick or `- ` stays the
characters you typed. A tool in the ribbon gives text its form, and pressing
it again takes the form away:

| Tool | What it does |
| --- | --- |
| **Bold**, **Italic**, **Code** | Forms the selected characters, or what you type next. Ctrl+B and Ctrl+I (Cmd on a Mac) do the first two. |
| **Bulleted list**, **Numbered list** | Makes the selected lines items of a list. |
| **Code block** | Draws the selected lines as code (see [Code in a text block](#code-in-a-text-block)). |
| **Strip** | Makes each selected line a segment of one coloured band. |
| **Table** | Makes a table with a row for each selected line (see [Tables in a text block](#tables-in-a-text-block)). |
| **Badge** | Puts the selected characters on a coloured label, such as a number that points at a place in a diagram. |
| **Swatch** | Puts a small sample of a colour before the selected characters, as in a key. |

- **Color** shows while the caret is in a badge, a swatch or a strip segment,
  and sets its colour.
- **Enter** starts a new paragraph, or the next item or segment. Shift+Enter
  starts a new line of the same paragraph. In a code block Enter is a line of
  the code, and Ctrl+Enter goes on below the block.
- **Numbers** follow the list. When you add, remove or move an item, the list
  is numbered again from its first number. **Start at** shows while the caret
  is in a numbered list: type a number and press Enter, for example to go on
  from the slide before.
- **Pasted text** arrives as plain characters, whatever it looked like in the
  program it came from. Text you copy inside the builder keeps its forms, and
  copied cells become a table (see
  [Pasting cells](#pasting-cells-from-the-workbook-or-a-spreadsheet)).
- **Undo** (Ctrl+Z) and **Redo** act on the text while you edit it, one step
  for each use of a tool. After the edit they act on the deck.
- **From the keyboard,** Shift+Tab goes from the text to the tools, and Escape
  goes back. Alt+F10 goes to the tools too, also from inside a table. Tab
  leaves the text for the next thing on the slide.
- **Text longer than the slide** scrolls with the caret while you edit. The
  slide then shows what fits.

### Code in a text block

**Code block** draws a query, a command or a log excerpt in the code font on
a background of its own. **Language** shows while the caret is in a code
block. Choose one, and the block's comments, strings, numbers, keywords,
names and commands are each drawn in a colour of their own.

| Language | For |
| --- | --- |
| **No language** | Any text, in one colour |
| **PowerShell** | PowerShell |
| **Shell** | Bash and other Unix shells |
| **KQL** | Kusto queries |
| **SPL** | Splunk searches |
| **Log** | Log lines: times, levels, addresses and `key=value` pairs |
| **JSON** | JSON |
| **SQL** | SQL |

- **A colour says what kind of word it is, and nothing more.** The builder
  does not check the code. Nothing is marked as wrong, and a part it cannot
  place is drawn in the plain text colour.
- **Colouring changes no character.** Every character stays where it is in
  the block without a language, so choosing a language never moves a line.
- **Print and screen agree.** The builder, **Present** and an exported PDF
  draw the same colours, and each is dark enough to read on the code
  background.

### Tables in a text block

**Table** makes a table of the selected lines: a row for each line, with the
line in the first cell, and a second column to fill. Press it again anywhere
in the table to take the table away. Each cell that holds text then becomes a
paragraph, row by row.

A cell holds lines of text with bold, italic, code, badges and swatches. It
holds no list, code block, strip or other table. An empty cell keeps its
place.

While the caret is in a table, the ribbon also shows:

- **Rows and columns.** Add a row above or below, or a column to the left or
  right, and remove the rows or columns you are in. With several cells
  selected, removing takes all their rows or columns. **Header row** makes
  the first row headings, in bold on a grey ground.
- **Column width.** How much of the table the caret's column takes, in
  percent. Type a number and press Enter. The other columns share the rest as
  they did before. You can also drag the edge between two columns, which moves
  width from one to the other. Escape cancels the drag.

The table is always as wide as its block, and text never widens a column.
Long words wrap, a badge wider than its cell is cut at the edge, and a row is
as high as its highest cell.

| Key in a table | What it does |
| --- | --- |
| **Tab**, **Shift+Tab** | Goes to the next cell or the one before, row by row. In the last cell Tab adds a row. In the first cell Shift+Tab goes to the tools. |
| **Arrow keys** | Move in the text, and at its edge to the next cell or out of the table. |
| **Enter** | Starts a new line in the same cell. |
| **Shift** with an arrow key | Selects text, and at the edge of the text whole cells. |
| **Delete**, **Backspace** | With whole cells selected, empties them and keeps them. |

You can also drag from one cell to another to select whole cells. Selected
cells have an outline while you edit. **Bold**, **Italic** and **Code** act on
all of them.

#### Pasting cells from the workbook or a spreadsheet

Copy two or more cells in the workbook, a spreadsheet, a document or a web
page and paste them into a paragraph, and they arrive as a table.

- **Only the characters arrive.** Colours, fonts and number formats stay
  behind, and the table has no headings until you turn on **Header row**.
- **Into a table,** the copied cells fill the cells from the caret's to the
  right and down. The table gains the rows and columns it needs.
- **Merged cells** are taken apart. The text goes into the first of them and
  the others stay empty.
- **One cell** arrives as text at the caret.
- **As text instead:** paste with Ctrl+Shift+V, or into a code block.
- **Too large:** a table past 40 rows or 12 columns is not pasted at all, and
  a message names the limit.

The workbook adds an apostrophe before copied values that start with `=`,
`+`, `-` or `@`, so that a spreadsheet does not run them as formulas. The
builder takes that apostrophe off again, so `-enc` stays `-enc`.

### Symbols and emoji

Check marks, crosses, arrows, warning signs, mathematical signs and emoji can
go anywhere a slide takes text: the title, text blocks, captions, labels and
diagrams. A slide shows them the same way in the builder, in **Present** and
in an exported PDF, because all three draw from the deck's own fonts and
never from the fonts of your computer.

- **Emoji are one colour.** An emoji is drawn as an outline in the colour of
  the text around it, not as a colour picture.
- **Emoji from a picker.** A picker usually adds an invisible mark after a
  sign such as ⚠ to ask for its colour picture. The deck keeps the mark in
  your text and draws the plain sign.
- **A crossed box** stands for a character the deck has no shape for. Latin,
  Greek, Cyrillic and Hebrew letters print. Chinese, Japanese, Korean,
  Arabic, Thai and Devanagari text does not: each character shows as a
  crossed box, on the slide and in the PDF alike.
- **Bold, slanted and code text.** A symbol keeps its one shape in each.
  Only an emoji is drawn heavier in bold text.

## 4. Diagrams

A diagram block holds Mermaid text of one of these types: flowchart, sequence,
Gantt, timeline, state, bar and line chart (Mermaid's `xychart`), pie chart,
quadrant chart, Sankey and fishbone (Mermaid's `ishikawa`). The drawer holds
the text, and the diagram on the slide redraws shortly after you stop typing.

Text that does not draw is still saved, and the builder says why, at the
foot of the block on the canvas and in the drawer: a parse error with its
line, another diagram type, or a construct the builder never draws. Those constructs are configuration directives and front matter, links
and click actions, a box's image, an icon outside the deck icon list (see
*Icons on flowchart boxes*) or on a sequence participant, `url(` in styles, a Gantt chart's
`excludes` (working days), and diagrams larger than 80 boxes or 160 arrows (24
participants or 160 messages in a sequence; 160 tasks, events or states; 400
plotted values in a bar and line chart; 160 slices in a pie chart; 160 points
in a quadrant chart; 160 links in a Sankey; 160 causes in a fishbone). An
export of a deck with such a diagram fails and names the slide.

While the text does not parse, the slide keeps the last drawing so you can
finish typing. **Diagram not drawn. The diagram could not be laid out.** means
the text parsed but the drawing engine could not arrange it. Drawing tools
close and the block stays empty. Undo the last edit or simplify the connections
in the drawer. Wait for the drawing to return before exporting.

A label in a box or state is drawn on one line unless you break it with
`<br>`, so an address or host name is never split. A long label makes its box
wider. An arrow label wraps at about 17 characters, a fixed width in Mermaid;
an IPv4 address fits, but put a longer host name in a box.

When a diagram's smallest text would fall below 10 px on the slide, the
drawer cautions you and offers to move the diagram to a new slide of its own.
It is a caution only; the deck still saves and exports.

### Typing Mermaid text

The text field in the drawer numbers its lines. When the builder names a
line, for a parse error or for a statement it never draws, the field marks
that line with a dot beside its number and an underline. A flowchart line the
drawing editor cannot read is marked the same way in grey; that diagram is
still drawn. Click a line's number, or the dot beside it, to put the caret at
the start of that line.

As you type, the field may offer a short list under the caret:

- For the first word of the text, the words that begin a diagram:
  `flowchart`, `sequenceDiagram`, `gantt`, `timeline`, `stateDiagram-v2`,
  `xychart`, `pie`, `quadrantChart`, `sankey` and `ishikawa`.
- In a flowchart, a sequence or a state diagram, the names of the boxes,
  participants and states that other lines already hold.
- After `icon:` in a flowchart box's form, the names of the deck icon list.
  The chosen name is written in full, as in `icon: "deck:server"`.

The list opens by itself while you type a word that begins one of its
entries, and when you press Ctrl+Space. Nothing in it is chosen until you
press the Down or Up Arrow. Enter then inserts the chosen entry; until then
Enter ends the line as usual, and you can keep typing with the list open.
Escape closes the list and nothing else. With no list open, Escape closes the
drawer.

Tab and Shift+Tab move to the next and the previous control and insert
nothing. A new line starts with the indentation of the line before it. Ctrl+Z
in the field (Cmd+Z on a Mac) takes back your typing there. The text shows
each character as you typed it, so `-->` is three characters and not an arrow
sign.

### Charts

A bar and line chart starts with `xychart`. Each `bar` or `line` statement is
one series; a name before its values puts it in the legend:

```text
xychart
  title "Failures and lockouts"
  x-axis "Day" ["3 Nov", "4 Nov", "5 Nov"]
  y-axis "Count" 0 --> 500
  bar "Failed" [42, 61, 480]
  line "Locked out" [2, 5, 120]
```

- Give each statement a value for every category on the x-axis. With fewer,
  the chart has nothing to place for the rest and the builder shows
  **Diagram not drawn. The diagram could not be laid out.** Values past the
  last category are left out.
- A numeric x-axis (`x-axis "Minute" 0 --> 60`) spreads a statement's values
  evenly over the range.
- A chart needs at least one `bar` or `line` statement. Until it has one, the
  builder shows the same message.
- `xychart horizontal` draws the bars sideways.
- Give the y-axis a range that starts at 0 when the chart has bars
  (`y-axis "Count" 0 --> 500`). Without a range the axis starts at the
  smallest value, and that bar is drawn with no length. A range that starts
  above a bar's value leaves the bar no place, and the chart is not drawn,
  with the same message. A line may run outside the range.
- Several `bar` statements are drawn one over another, not side by side, in
  the order typed. Put the largest first, or keep one `bar` and use `line`
  for the rest.
- The 400-value limit counts every statement: one value for each category, or
  each value given when the axis has no categories.

A pie chart starts with `pie`. `showData` adds each value to the legend:

```text
pie showData
  title Alerts by source
  "EDR" : 31
  "Mail gateway" : 22
  "Proxy" : 14
```

Each slice shows its share as a whole percentage. A slice under 1% is left
out of the circle and stays in the legend. The percentages of thin slices
that sit side by side can overlap; add small values together into one slice.

Series and slices take six colors in a fixed order, starting with the deck's
blue and red. A seventh series or slice repeats a color, so keep to six where
the audience must tell them apart, and name each series so the legend carries
it. Text and axes are always the slide's own colors.

### Quadrant charts, Sankeys and fishbones

A quadrant chart places named points on two axes over four named fields. Each
point's place is two numbers from 0 to 1, across and then up:

```text
quadrantChart
  title Findings by effort and risk
  x-axis Low effort --> High effort
  y-axis Low risk --> High risk
  quadrant-1 Plan
  quadrant-2 Fix now
  quadrant-3 Accept
  quadrant-4 Watch
  VPN without MFA: [0.2, 0.9]
  Flat network: [0.85, 0.8]
```

- `quadrant-1` is the top right field, `quadrant-2` the top left,
  `quadrant-3` the bottom left and `quadrant-4` the bottom right.
- A point with a number below 0 or above 1 does not parse.
- Put an axis, field or point name that holds brackets, a colon, `@` or `<`
  in double quotes: `"DC-01 (primary)": [0.4, 0.9]`. Leave the title
  unquoted; its quotes would be drawn.
- A point may set its own size and color after its place:
  `WS-014: [0.9, 0.3] radius: 9, color: #b3261e`. A color is a `#` code. A
  large point is drawn over its own name, so keep `radius` near its usual 5.
- A name is drawn under its point and can run over a field's name or the
  line between two fields. Shorten the name or move the point.

A Sankey shows how much moved from one place to another. After the `sankey`
line, each row is one link: where it starts, where it ends, and how much:

```text
sankey

WS-014,FS-02,12
WS-020,FS-02,7
FS-02,Staging,18
Staging,203.0.113.7,14
```

- Each name is drawn once, with the total that passes through it in brackets.
- Names take the six chart colors in the order the text first gives them, and
  a link takes the color of the name it leaves. A seventh name repeats the
  first color.
- A name holds unaccented Latin letters, digits and punctuation only; one
  with `ü` or `é` does not parse. Put a name that holds a comma in double
  quotes.
- A value is a plain number, zero or more. `12k` is read as 12. A value below
  zero, a word in place of a number, or rows whose values are all zero cannot
  be placed, and the builder shows **Diagram not drawn. The diagram could not
  be laid out.** Links that run in a circle, from A to B and from B back to
  A, show the same message.
- Many names in one column make the drawing taller, so everything in it is
  drawn smaller on the slide. The drawer's caution about small text tells you
  when to split it over two slides.

A fishbone sets out the causes of one effect. After the `ishikawa` line, the
first line is the effect. Every further line is a cause, and a line indented
under another is a cause of that cause:

```text
ishikawa
  Data left the network
    People
      Shared admin password
    Technology
      Flat network
      No DLP
```

The effect and the causes under a first cause wrap onto further lines. A
first cause is drawn on one line in a box as wide as its words, so keep it
short. Keep the effect short too: a long one widens the head, which can then
cover the cause drawn nearest to it.

`<br>` breaks a line in a fishbone. In a Sankey it breaks none and is drawn
as typed. A quadrant chart draws it as typed too, in the title and in a name
in double quotes.

### Icons on flowchart boxes

A flowchart box can show one icon from the deck icon list, drawn above the
box's label in place of its outline. The list holds forty icons:

| Group | Icons |
| --- | --- |
| Hosts and devices | `server`, `workstation`, `laptop`, `phone`, `printer`, `camera`, `container`, `controller`, `storage`, `usb` |
| Networks | `internet`, `cloud`, `firewall`, `router`, `switch`, `wifi`, `vpn` |
| People and accounts | `user`, `group`, `admin`, `service-account`, `attacker` |
| Data and services | `mail`, `database`, `file`, `folder`, `backup`, `web`, `api`, `chat` |
| Security | `key`, `lock`, `certificate`, `shield`, `alert` |
| Code and tools | `script`, `terminal`, `malware`, `command-and-control` |
| Places | `building` |

In drawing editing, **Shape** lists each icon by its picture and its name
after the shapes, and **No icon** takes the icon away. In the text, write
`deck:` and the icon's name in a form directly after the box, on one line:

```text
flowchart LR
  atk@{ icon: "deck:attacker", label: "Attacker" } -->|phish| ws[WS-207]@{ icon: "deck:workstation" }
  ws --> dc@{ icon: "deck:server", label: "DC-01" }
```

- The label is the text in the box's brackets, or the form's `label`. A box
  with neither shows its icon and no text: Mermaid drops the label that would
  repeat the box's name. The Shape tool keeps the label the box showed.
- Put a space after each colon and none between the box and `@{`. Mermaid
  reads `icon:"deck:server"` as no icon, and does not parse `ws @{`.
- The icon is drawn in the box's line color: grey, or the color you gave the
  box. Mermaid's `form`, `pos`, `h` and `w` members work as it documents
  them; the icon is 48 units tall unless `h` says otherwise.
- Setting a shape on a box with an icon removes the icon, since an icon box
  has no outline to shape.
- Every icon ships with the builder and the PDF renderer, so a deck draws the
  same picture in both and asks nothing of the network. An icon outside the
  list, an icon of another Mermaid icon pack, or an icon on a sequence
  participant is not drawn, and the builder says **Diagram not drawn. A box
  uses an icon outside the deck icon list, or a participant uses an icon.**

### Editing a flowchart as a drawing

Click a selected flowchart again, or choose **Edit drawing** in the ribbon, to
edit it as a drawing on the slide. Each box, group and arrow gets a control
over the drawing, Tab moves between them, and the ribbon shows the drawing
tools:

- **Drag a box**, or press an arrow key (Shift for a larger step), to place it
  by hand. No other box moves. A group grows or shrinks around its boxes,
  and arrows find a new way where the box stands in theirs. **Arrange
  automatically** removes every hand placement and restores the automatic
  layout.
- An arrow runs around every box it does not connect, also where you placed
  one. Leave some room between boxes, and the arrows run between them rather
  than around them all.
- **A large drawing** is made smaller until it fits its column and the slide's
  height, so all of it is on the slide. When its text will print small, the
  drawer says so, and offers to split a slide that holds more than the
  drawing.
- **Drag from a box's connector**, the dot on its right edge, to another box
  to add an arrow. **Connect** does the same from the keyboard: with two boxes
  selected it first offers an arrow from the first to the second, then lists
  the other boxes.
- **Double-click**, Enter or F2 edits the focused part's label in place;
  Enter, Escape or clicking elsewhere keeps what you typed.
- **Add box**, **Add group**, **Shape**, **Color**, **Line** and **Delete**
  act on the focused part. **Shape** also gives a box an icon of the deck
  icon list. Deleting a group keeps its boxes. **Line** sets the
  line and its arrowheads: at the end, at the start, at both ends or none.
  An arrowhead at the start turns the arrow around, since Mermaid draws a
  single arrowhead only at an arrow's end.
- A click selects a box, group or arrow; Shift-click or Space adds another or
  takes it out. Selecting an arrow selects its two ends too.
- **Step** sets the step the selected boxes and arrows appear on, and **Dim**
  fades the selected boxes; a selected group counts as its boxes. An arrow
  appears only once both its ends do, and a group once any of its boxes does.

Each action is one change for Undo, and the Mermaid text in the drawer changes
only on the lines the action touches. When you edit the text yourself and leave
it, a box you took out of the text loses its hand placement; while you are still
typing, every placement stays. **Done** or Escape leaves drawing
editing. A flowchart with a line the drawing editor cannot read is edited as
text only, and the drawer names that line.

## 5. Incident records and screenshots

**Incident** in the ribbon opens the Incident panel in the drawer. Choose what
to find, events, hosts, accounts, findings (when the incident has findings),
notes or screenshots, and type in the search box. The list narrows after a
short pause, or at once on Enter. A search matches whole words of the record's
text, so `sprayed ws` finds "Password sprayed on WS-207" and `spray` does not.
Each result shows the record's main text, and an event its time.

Open a result's **Insert** menu, or drag the result onto the slide, which
opens the same menu where you drop it. **Add as text** adds a text block in the
chosen column, or at the drop point. While a flowchart is edited as a drawing,
**Add as box in the drawing** adds the record's name as a box, placed where
you dropped it. For an event, **Add as numbered arrow** and **Add as arrow
with its text** add an arrow labelled with the next arrow number or with the
event's synopsis: with two boxes selected it runs from the first to the
second; otherwise it starts at the box you dropped the event on, or the box
that has focus, and a second menu lists the boxes it can end at. An event
becomes its time in bold
followed by its synopsis, a note its title in bold over its body, and any
other record its name or statement. The text is ordinary deck text that you
can edit; the builder notes which record and field each copied part came from
and never marks the slide. Record text is copied as its characters: a `*` or a
backtick in it is drawn as it stands in the record, and stays so when you edit
the block.

### When a copied record changes

Copied text stays as it was when you copied it, even when the record changes.
When you open a deck, the builder reads each record the deck copied from, in
the background, and marks a block whose record has changed since the copy, or
has left the incident, with **!** at its corner and beside its slide's
thumbnail. Nothing on the slide changes until you choose. The marks are for
editors only: thumbnails, presenting and exports never show them.

Activate the mark, or select the block and open **Changed in the incident** in
the ribbon. The menu names each changed record with its text now:

- **Compare** opens the block's controls in the drawer and changes nothing.
  For each record that offers **Update**, the drawer shows the whole text on
  the slide now, with the words **Update** would remove struck through, and
  the whole text after it, with the added words underlined. **Update** and
  **Keep mine** are there too.
- **Update to "…"** puts the text now where the builder put the copy: a text
  block that holds only that record's copy is replaced by the copy as **Add as
  text** would insert it now, and a box or arrow takes the new text as its
  label. A numbered line in a drafted map keeps its number, and the map's key,
  which holds many events, is not rewritten; for those, and for a record that
  has left the incident, the menu offers only **Keep mine**.
- **Keep mine** keeps your text. The block is offered again only when the
  record changes again. For a record that has left the incident, the block
  stops naming it.

A host name, an address or a path counts as one word, so a changed character
marks the whole name. A screen reader announces each marked run as
**Removed** or **Added**.

**Update** and **Keep mine** are ordinary edits that **Undo** reverses. The
check covers what the deck held when you opened it; text you copy afterwards
is current already. If the builder cannot read a record, that record is not
offered.

### Drafting a map from events

In the Events view each result has a checkbox. Tick the events to map, in any
search, or use **Select all shown** for every listed result; the ticks stay
while you search again or look at other kinds. A map holds up to 50 events,
and past that the other checkboxes say they are unavailable. **Draft map**
reads the events, and the hosts and accounts they name, as the incident holds
them now, and adds a slide titled "Event map" after the selected slide:

- Each host and account an event names becomes a box, once, labelled as the
  event names it.
- Events are numbered by their time, events without a time last.
- An event naming exactly two hosts or accounts becomes a line between them,
  labelled with its number. The line has no arrowheads: an event records
  which records it involved, not which way it went. Use **Line** to add a
  direction.
- Any other event becomes a numbered circle joined to each host and account
  it names.
- The key beside the map lists each event on its own numbered line, as
  **Add as text** would insert it, in small text.

The draft holds only links the incident records, and the same events give the
same draft whatever order you ticked them in. It is ordinary deck content:
edit, rearrange or delete any of it. A map with more than 150 boxes, counting
the circles, is refused, and the builder says why. An event that has left the
incident since you ticked it is left out, and the builder says so.

### Screenshots

The Screenshots view lists the incident's image evidence with small previews,
and **Image** in the ribbon opens it. When the slide holds text from events,
the screenshots attached to those events come first, under "Attached to this
slide's events". Search narrows the other results. If the attached group
fails to load, choose **Retry attached screenshots**. You can keep browsing
the rest of the list while the builder retries. If the list fails, you can
still use the attached group. For a temporarily unavailable screenshot,
choose **Retry preview** beside the item or **Retry image** on the canvas
or in the drawer. If the screenshot is visible but the pixel grid is
temporarily unavailable, choose **Retry crop controls** where you are
editing. The picture and your edits stay in place.

Items Evidence will not preview show Evidence's reason and cannot be inserted.
Choosing an available screenshot adds it to the slide. **Replace** in the
drawer swaps the evidence record behind an image block and clears its
crop, covers and marks. Closing the picker cancels a pending choice.
If you choose twice, only the last choice can take effect.

The drawer also holds the image's alt text, caption, badge, crop and covers.
Drag the crop handles on the canvas, or type the crop in the drawer's fields
for exact numbers. Covers are solid boxes over parts of the image, up to 50.
Both are measured in the image's stored pixels, so the builder and the PDF
agree.

The builder reuses a verified copy of the picture while you edit. It still
checks preview access with Evidence for each change. During that check you
can keep adjusting the crop. New covers apply immediately, including in
thumbnails. Newly exposed areas wait for confirmation. If access is withdrawn,
the picture disappears.

### Marks and covers on the canvas

With an image selected, the ribbon adds **Highlight**, **Arrow**, **Label**
and **Cover**. Click one, then drag across the picture to draw it, or click
the picture to add one of a quarter of its size there; an arrow points the
way you drag. Pressing the tool with the keyboard adds one in the middle of
the picture right away. A new label opens for its words: type them and press
Enter. An image holds up to 50 marks and 50 covers.

Click a mark or cover to select it, then drag it to move it, or drag the
square handle at its corner (an arrow's end) to resize it. Double-click a
label, or press Enter or F2 on it, to change its words. With the keyboard,
Tab reaches each part: the arrow keys move it by about a hundredth of the
image, ten times as far with Shift, and Alt with an arrow key resizes it.
Delete removes it, and Escape returns to the image. Escape during a drag
puts the part back.

**Color** gives the selected mark red, blue, navy, grey or a dashed line, and
**Step** sets the step it appears on, as for blocks. While you edit, a mark
that appears at a later step than the one shown has a dashed outline. Marks
and covers are measured in the image's stored pixels, like the crop.

Covers are applied to the exported pixels: nothing under a cover reaches the
PDF. The original evidence file never changes. An image is shown or exported
only while Evidence would preview it; if Evidence stops, the block shows why
and an export fails naming the slide.

The crop, covers and marks belong to the file they were set on. When someone
attaches a new file to the screenshot's evidence record, the block shows the
image as withheld, because a cover set on the old file could miss what it
should hide on the new one, and an export fails naming the slide. **Use the
new file**, on the block or in the drawer, checks that Evidence still offers
that file. If it changes again, review the latest replacement and choose
again. The builder keeps the crop, covers and marks when it switches files.
Check that they still cover the intended areas before exporting.

## 6. Saving, reloading and working together

The deck saves as you work. The header shows **Deck Saved**, **Deck Syncing**
while work waits or is sent, or **Deck Conflict**. The label at the bottom of
the window is the workbook's own and does not change with the deck.

- **Leaving a deck:** you need not wait for **Deck Saved**. Your last change
  is sent as you go back to the decks, open another view or leave the
  incident, and it is sent again if the connection drops. A few changes wait in
  the browser tab until you open the deck there again: a slide another analyst
  also changed, and a change that could not be sent before you opened a
  different incident.
- **Closing the tab:** the browser asks before the tab closes or reloads while
  any deck edit in it is unsaved. Stay on the page until the deck is saved:
  closing the tab loses those edits. A reload keeps them.
- **Losing the connection or reloading:** unsaved work stays in the browser
  tab and is sent when the deck can save again. Signing out, or another
  account signing in, removes it from the tab. A session that merely expires
  keeps it, so you get it back after signing in again.
- **Two analysts on different slides:** both keep their work.
- **Two analysts on the same slide:** the slide list marks it, and the canvas
  shows both versions side by side with **Keep mine** and **Keep theirs**.
  Under them, **What differs** lists the title, the speaker notes and each
  block that differs. For text it shows both texts and underlines the words
  one version alone holds; for a diagram it underlines whole Mermaid lines.
  A block that differs in another way, such as its size or a mark on an
  image, is named without marks, and so is a block only one version holds.
  A change of layout alone is not listed; the two drawings show it. When
  two long texts have very little in common, the builder underlines the
  whole differing stretch.
- **Two analysts renaming the deck:** the header shows the saved title, and
  both titles are offered with **Keep my title** and **Keep the saved title**.
  The deck cannot be renamed again until one is picked.

While the workbook confirms your access to the incident, the deck stops
saving and resumes under your confirmed role. If a service is temporarily
unavailable, keep the deck open. Use **Retry**, **Retry read**, **Retry save**
or **Retry record checks** where the problem appears. Retrying a write with
an unconfirmed outcome checks the same change.

## 7. Presenting

**Present** covers the screen from the selected slide at its first step.
ArrowRight, Space and PageDown move forward one step; ArrowLeft and PageUp
move back. Escape leaves presenting and returns focus to **Present**. A slide
as presented carries no builder notice: an image Evidence withholds is an
empty space of its size, and the reason shows only while you edit.

## 8. Exporting a PDF

On an editable deck, **Export PDF** opens the export panel. Choose **One page
per slide**, with every step shown, or **One page per step**. The export waits for the deck to
save, then shows its progress with **Cancel**. When it is ready, **Open** or
**Download** the PDF. The export keeps going while the drawer shows something
else, and announces when it ends. If the service is temporarily unavailable,
the builder retries progress checks automatically. Choose **Retry** or
**Show more** to retry a history page. If cancellation fails, check the
progress and choose **Cancel** again while the job allows it.

If the server may have started an export but the builder cannot confirm
it, choose **Recover export**. This checks the original saved version and
page choice, even if you have edited the deck since then. If you lose edit
access, wait until it returns. You can leave the builder and return, or
sign back in as the same account after a session expires. Keep this tab
open. Reloading, closing the tab or signing out clears the pending request.
Check **Past exports** for the PDF before starting another export.

A failed export names the slide and the reason, for example a diagram that
does not draw, an image Evidence no longer previews, or a screenshot whose
file was replaced.

**Past exports** keeps the newest 20 PDFs per deck. All readers can **Open**
or **Download** a retained file. Incident editors, reviewers and admins can
also **Delete** it, even after the deck is retired. When a file is deleted or
falls out of the newest 20, its actions disappear once the builder confirms
the change.
If the browser cannot download a file, reopen **Past exports** to check
whether it is still available.

An incident runs up to four exports at once, and the server draws them one
after another. Once the incident's stored exports hold 5 GiB of PDF in all, a
new export is refused until older exports are deleted, from any of the
incident's decks.

## 9. Generated reports

Reports that Reporting generates are separate from decks. The reporting drawer
lists the incident's generated reports, each with **Open** and **Download**
for its rendered PDF or SVG. Internal drafts are labelled **Internal draft**,
never approved. A report rendered without a PDF or SVG shows **No file to
open.** You can refresh the list while a file is opening. For a temporary
outage, retry the affected operation. If a snapshot, report or cancellation
is unconfirmed, recover that same request.

## 10. Limits

| What | Limit |
| --- | --- |
| Slides in a deck | 120 |
| Rows on a slide; columns in a row | 3; 4 |
| Blocks on a slide | 30 |
| Steps on a slide | 20 |
| Slide title; speaker notes; text block | 200; 10,000; 5,000 characters |
| Lines, list items, table cells and runs of text in a text block | 2,000 together |
| Rows in a table; columns | 40; 12 |
| Mermaid text in a diagram | 64 KiB |
| Covers on an image | 50 |
| Events in a drafted map; boxes in it | 50; 150 |
| Source screenshot | 40 million pixels, or 20 million for a 16-bit PNG; a progressive JPEG 30 million samples (about 20 million pixels with the usual colour subsampling, 10 million without it) |
| Images in one export | 250, and 100 MiB together |
| Exports running per incident | 4 |
| Exports kept per deck | The newest 20 |
| Stored exports per incident | A new export starts only below 5 GiB of PDF |

## 11. Sources

- Report Composition NLSpec 2.6.1, §§5 to 7 and 9 to 14 (deck lifecycle,
  access, document, diagrams, images, exports, builder, limits and fixed rules),
  2.7.0 for the bar and line chart and the pie chart, 2.8.0 for the deck
  icon list, 2.9.0 for the quadrant chart, the Sankey and the fishbone,
  2.10.0 for the invisible marks an emoji picker adds, 2.12.0 for the
  language of a code block, 2.13.0 for editing slide text in place, and
  2.14.0 for tables.
- Core 04 REQ-04-046d to REQ-04-046h (deck security rules).
- Core 01 REQ-01-478b and REQ-01-479, and Reporting REQ-RPT-107b (generated
  report list and files).
- Design §13.2 (the report builder screen).
