# Slide kit

The live builder and PDF renderer use the same deck document, layout and
drawing code. The host supplies fonts, approved images and the isolated
Mermaid renderer. A pending image can carry an already masked overlap.
Raw Evidence files never belong in the slide document.

[The deck's fonts](src/fonts.ts) are two families, Liberation Sans and
Liberation Mono. Each style of a family is several files under one name:
Liberation first, then Noto Sans Symbols 2, Noto Sans Math, Noto Sans
Symbols and Noto Emoji, and last Adobe NotDef, which draws a crossed box for
every character. A character no other file holds is therefore drawn the
same in every host and never from a font of the machine. The mono family
looks in Liberation Sans before it goes on. Noto Sans Math is kept from the
Arabic block, whose letters it holds and cannot join. A host declares the
faces once with `installDeckFonts`: the renderer by installed name, and the
builder page and its diagram frame from the files' bytes. The page reads
each file from the web build's fonts directory once and sends the frame,
which can fetch nothing, the files of the sans family. A host is asked for
a file only by a page that has font faces to declare. Every face is loaded
before any text is measured.
A file added to the list must also be listed for the report deck in
`apps/web/public/assets/fonts/FONT_MANIFEST.json`; the renderer's runtime
build copies the manifest's files into its font set.

A text block stores its [content](src/document.ts) as paragraphs, code
blocks, lists, strips and tables, whose runs, badges and swatches hold
characters only. The kit [draws](src/text.ts) that content and reads no mark out of a
character, so text copied from a record cannot become formatting. A line
without characters, such as an empty list item, has the room of a line. The
builder's text editor draws with the same elements, class names and style
sheet, so a change to how text is drawn here is a change there too:
`apps/web/src/reportBuilder/editor/slideText` holds that side.

A table is as wide as its block, and each column takes the part of it that
its number is of the sum of `widths`. The columns are grid tracks without a
least width, so nothing a cell holds changes them: text wraps, and what
cannot wrap is cut at the cell's edge. Laid out so, some browsers take the
elements for no table, and each therefore names its role.

A code block that names a language is drawn with each token in the ink of
its kind. [The code readers](src/code-readers.ts) hold one table for each
language and one pass that reads them all. Two rules keep the work in
proportion to the text, whatever it holds: a step that reads ahead consumes
what it read, and a step that consumes nothing reads a bounded number of
characters. A reader names kinds from a closed set of six and hands each
token on as it finds it; it keeps nothing, changes no character and judges
no code. The six inks are in [colors.ts](src/colors.ts) with the code fill
they are read on, each at 4.5:1 or more against it, and the slide's style
sheet is the only place that gives a kind its ink. A language is added as
a table, a name in the document's closed list, and its samples in
[test-support/code-samples.ts](test-support/code-samples.ts).

[Drawn text](src/drawn-text.ts) leaves out variation selectors: a deck's
fonts hold one form of a character, and a browser that honours a selector
would take another form from a font of the machine. The stored text keeps
them. Slide text and the text handed to Mermaid both pass through it, and
the flowchart reader compares labels as drawn and names as stored.

[One layout](src/layout.ts) arranges every flowchart and state diagram, in
decks and in generated reports. It uses the dagre layout that Mermaid is
published with, in three steps:

1. Arrange. dagre arranges each group on its own, in its own direction, and the
   group then stands among its neighbors as one box. dagre puts boxes in ranks
   and labels in ranks between them, so a line that crosses each rank straight,
   at dagre's bend there, and turns only between two ranks meets no box and no
   label. The kit sets dagre's distances here and nowhere else. The hand
   placements are not read, so placing a box moves no other.
2. Place. Each box the analyst placed goes to its place, and the groups around
   it grow or shrink to hold it.
3. Lead the rest. dagre knows nothing of a placed box, or of what stands inside
   a group that an arrow enters. [Only those lines](src/layout-lines.ts) are led
   around the boxes they do not connect; every line that is clear stays as
   dagre led it. [The search for a way](src/arrow-routes.ts) adds only the boxes
   a line runs into.

A diagram of automatic height is drawn at its own size, narrowed to its column,
and never higher than the slide's body, so none is cut at the foot of a slide.

The deck and the release [profile](src/mermaid-profile.ts) both name this
layout. Mermaid draws with its plain dagre layout and only logs a warning when
a layout it is given by name is not registered, so a page that draws must
register it; the renderer's pages do so in one module. ELK is not used:
`elkjs` is under EPL-2.0, and this project ships permissive licenses only. The
lockfile leaves it out, the Mermaid patch removes the layouts that load it, and
the renderer's build removes the copies inside Mermaid's package and fails when
one is left.

[The flowchart reader](src/flowchart-text.ts) preserves the analyst's text.
[Label decoding](src/flowchart-label.ts) uses the HTML named references
generated by `make generate` from the pinned `entities` dependency. On an
upgrade, compare decoding with the bundled sanitizer and check both deck
and release drawings. A parse failure, layout failure and SVG refusal have
separate reasons. Only a drawing that passes SVG admission can be shown.

A chart that Mermaid cannot place is refused before it is drawn, as a layout
failure: a statement that gives fewer values than the axis lists categories,
and a bar whose value lies before the start of its value axis. Mermaid would
write `NaN` or a negative length for each, which a browser reports as an
error and does not draw. The [model check](src/diagram-checks.ts) holds both,
and the drawing test fails on any error the browser reports.

The [same module](src/diagram-checks.ts) lists the words that begin a diagram
of each type (`diagramHeaders`) and finds the line of a refused statement
(`refusedStatementLine`), for the builder's text field. The pinned Mermaid
decides what is drawn or refused; these read the text only. The drawing test
checks every listed word against Mermaid's own reading, so a Mermaid upgrade
that renames one fails there.

A chart's series and slices take the six colors of `chartSeries` in the
[profile](src/mermaid-profile.ts), in order. Before changing one, check every
pair for separation under color vision deficiency and each color for 4.5:1
on the slide; the drawing test holds the contrast.

A Sankey is sized and colored for what it holds. Mermaid draws every Sankey
600 by 400, colors its nodes from a scale of its own and draws each link as a
gradient, which the deck's SVG list refuses. The [plan](src/sankey-layout.ts)
works out the columns Mermaid's layout will put the nodes in. From it the
profile gives each node of the fullest column 40 px of height and each column
120 px of width, each node a series color in the order the text first names
it, and each link the color of the node it leaves. Mermaid's own height
leaves the nodes of a column of sixteen or more no height at all.

Mermaid paints a Sankey's half-transparent links over its names. The kit
moves the names after the links, so each stands on its white halo.

Mermaid leaves the arrowhead of a timeline drawn from top to bottom
(`timeline TD`) under a wrong name, and lets a heading or a period cover the
events above it. The kit names the arrowhead, moves each down until it stands
clear, and makes the axis and the drawing longer by as much.

Mermaid puts a Gantt marker's name, and the end of its line, past the lower
edge of a chart with the deck's bars. The kit ends the line at the axis and
puts the name under the dates. A long name at a side of the chart is held at
that side. A name that would meet another goes one line lower, and the chart
grows by the lines it needs.

Some flowchart shapes that only typed text gives lose their label. Mermaid
starts the label of a `cloud` and of a `bang` outside the shape, and the
comment shapes (`brace`, `brace-r`, `braces`) have no fill behind the white
text of a dark class. The kit moves the label into its shape, and gives white
text without a dark fill the slide's text color. A `console` with a white
label has a white prompt.

The drawing test reads the color behind every text of each diagram type from
the drawn picture and holds 4.5:1. It also holds that no text is cut off at
an edge of its drawing. Give a new type, or a new way to color or place text,
a sample there.

The plan also refuses, as a layout failure and before Mermaid draws, a Sankey
that Mermaid cannot lay out or color: a value that is no number, is below
zero or lies beyond 1e-290 to 1e290, no value above zero, links that run in a
circle, and a node named `__proto__`, for which Mermaid's settings keep no
color. For the first three Mermaid would write `NaN`.

The plan's columns are those of d3-sankey's `justify` alignment and its
height allows for the node padding, both of which the profile names. Change
either there and in the plan together; the drawing test holds the plan's
columns and every node's height against what Mermaid draws.

A flowchart box may name one icon of the [deck icon list](src/deck-icons.ts):
forty names, written `deck:<name>`. The drawer registers the list with
Mermaid as inline data, so both hosts draw the same glyph and fetch nothing;
the model check refuses any other icon before Mermaid draws, since Mermaid
draws an unknown icon as a `?` in a font the deck does not ship. The
[glyphs](src/deck-icon-glyphs.ts) are deck content copied from one release
of the Lucide icon family, with the family's license text in the file. Keep
the text with the glyphs; the reporting runtime's notice points to it. A
glyph changes what decks print, so the checks test holds the table to a
digest: change a glyph and the digest together, and look at the drawing.

Mermaid applies a box's `@{ }` form late inside an `&` list: after it has read
the next box, and the last box's at the list's end. The reader applies each
form at that point, and the writer puts a form on a line of its own when
rewriting a list would move it. The flowchart comparison test reads generated
charts with forms as Mermaid reads them; run it before changing either.
