package reportcomposition

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

// TestCompositionDocumentRules_Unit holds the structure of §7 (REQ-RC-037,
// REQ-RC-038) and RC-FIX-103: each defect fails with its §15 code and the
// path of the member that holds it, and nothing about diagram text is
// checked (REQ-RC-111).
func TestCompositionDocumentRules_Unit(t *testing.T) {
	if _, err := admitted(testFullDeck(t)); err != nil {
		t.Fatalf("the full deck is refused: %v (%#v)", err, answerOf(err))
	}
	const (
		diagramBlock = "slides.0.rows.0.columns.0.blocks.0"
		textBlock    = "slides.0.rows.0.columns.1.blocks.0"
		imageBlock   = "slides.0.rows.1.columns.0.blocks.0"
		diagram      = diagramBlock + ".diagram"
		image        = imageBlock + ".image"
	)
	// The text block's nodes, a table's cell and four of the inline items.
	const (
		paragraph = textBlock + ".text.content.0"
		code      = textBlock + ".text.content.1"
		numbered  = textBlock + ".text.content.2"
		bulleted  = textBlock + ".text.content.3"
		strip     = textBlock + ".text.content.4"
		table     = textBlock + ".text.content.5"
		cell      = table + ".rows.1.0"
		cellBadge = cell + ".lines.0.1"
		run       = paragraph + ".lines.0.0"
		swatch    = paragraph + ".lines.1.2"
		badge     = numbered + ".items.0.content.0"
	)
	set := func(path, member string, value any) func(*testing.T, map[string]any) {
		return func(t *testing.T, document map[string]any) { objectAt(t, document, path)[member] = value }
	}
	unset := func(path, member string) func(*testing.T, map[string]any) {
		return func(t *testing.T, document map[string]any) { delete(objectAt(t, document, path), member) }
	}
	put := func(path string, index int, value any) func(*testing.T, map[string]any) {
		return func(t *testing.T, document map[string]any) { nodeAt(t, document, path).([]any)[index] = value }
	}
	mark := func(path string, kind string, w, h int64, text string) func(*testing.T, map[string]any) {
		return func(t *testing.T, document map[string]any) {
			object := objectAt(t, document, path)
			object["kind"], object["w"], object["h"], object["text"] = kind, number(w), number(h), text
		}
	}
	cases := []struct {
		name  string
		edit  func(*testing.T, map[string]any)
		code  ValidationCode
		field string
	}{
		// RC-FIX-103: duplicate IDs anywhere in the document.
		{"duplicate slide_id", func(t *testing.T, document map[string]any) {
			objectAt(t, document, "slides.1")["slide_id"] = "s1"
		}, CodeDuplicateID, fieldOf("slides.1", "slide_id")},
		{"duplicate block_id in another column", set(textBlock, "block_id", "map"), CodeDuplicateID, fieldOf(textBlock, "block_id")},
		{"duplicate block_id on another slide", func(t *testing.T, document map[string]any) {
			column := objectAt(t, document, "slides.1.rows.0.columns.0")
			column["blocks"] = []any{decoded(t, textBlockJSON("shot", 0, ""))}
		}, CodeDuplicateID, fieldOf("slides.1.rows.0.columns.0.blocks.0", "block_id")},
		// RC-FIX-103: unknown members.
		{"unknown document member", set("", "theme", "dark"), CodeSchemaInvalid, fieldOf("", "theme")},
		{"unknown block member", set(textBlock, "style", "x"), CodeSchemaInvalid, fieldOf(textBlock, "style")},
		{"unknown members name the first in byte order", func(t *testing.T, document map[string]any) {
			object := objectAt(t, document, imageBlock)
			object["zz"], object["Zz"], object["aa"] = 1, 1, 1
		}, CodeSchemaInvalid, fieldOf(imageBlock, "Zz")},
		{"an unknown member before a missing one", func(t *testing.T, document map[string]any) {
			object := objectAt(t, document, textBlock)
			delete(object, "block_id")
			object["zz"] = 1
		}, CodeSchemaInvalid, fieldOf(textBlock, "zz")},
		// RC-FIX-103: explicit nulls where a member is not nullable.
		{"null schema_id", set("", "schema_id", nil), CodeSchemaInvalid, fieldOf("", "schema_id")},
		{"null slides", set("", "slides", nil), CodeSchemaInvalid, fieldOf("", "slides")},
		{"null slide title", set("slides.0", "title", nil), CodeSchemaInvalid, fieldOf("slides.0", "title")},
		{"null notes", set("slides.0", "notes", nil), CodeSchemaInvalid, fieldOf("slides.0", "notes")},
		{"null width", set("slides.0.rows.0.columns.0", "width", nil), CodeSchemaInvalid, fieldOf("slides.0.rows.0.columns.0", "width")},
		{"null blocks", set("slides.1.rows.0.columns.0", "blocks", nil), CodeSchemaInvalid, fieldOf("slides.1.rows.0.columns.0", "blocks")},
		{"null step", set(textBlock, "step", nil), CodeSchemaInvalid, fieldOf(textBlock, "step")},
		{"null sources", set(textBlock, "sources", nil), CodeSchemaInvalid, fieldOf(textBlock, "sources")},
		{"null positions", set(diagram, "positions", nil), CodeSchemaInvalid, fieldOf(diagram, "positions")},
		{"null dimmed", set(textBlock, "dimmed", nil), CodeSchemaInvalid, fieldOf(textBlock, "dimmed")},
		{"dimmed as a number", set(textBlock, "dimmed", number(1)), CodeSchemaInvalid, fieldOf(textBlock, "dimmed")},
		{"dimmed boxes out of order", set(diagram, "dimmed_boxes", []any{"WS207", "ATT"}), CodeSchemaInvalid, fieldOf(diagram, "dimmed_boxes[1]")},
		{"a dimmed box named twice", set(diagram, "dimmed_boxes", []any{"ATT", "ATT"}), CodeSchemaInvalid, fieldOf(diagram, "dimmed_boxes[1]")},
		{"null file digest", set(image, "file_sha256", nil), CodeSchemaInvalid, fieldOf(image, "file_sha256")},
		{"an uppercase file digest", set(image, "file_sha256", strings.Repeat("A", 64)), CodeSchemaInvalid, fieldOf(image, "file_sha256")},
		{"null mark text", set(diagram+".marks.0", "text", nil), CodeSchemaInvalid, fieldOf(diagram+".marks.0", "text")},
		{"null covers", set(image, "covers", nil), CodeSchemaInvalid, fieldOf(image, "covers")},
		{"null alt", set(image, "alt", nil), CodeSchemaInvalid, fieldOf(image, "alt")},
		// RC-FIX-103: widths that do not add up to 12.
		{"widths add up to 11", set("slides.0.rows.0.columns.0", "width", number(7)), CodeSchemaInvalid, fieldOf("slides.0.rows.0", "columns")},
		{"widths add up to 13", set("slides.0.rows.0.columns.1", "width", number(5)), CodeSchemaInvalid, fieldOf("slides.0.rows.0", "columns")},
		{"width 0", set("slides.1.rows.0.columns.0", "width", number(0)), CodeSchemaInvalid, fieldOf("slides.1.rows.0.columns.0", "width")},
		{"width 13", set("slides.1.rows.0.columns.0", "width", number(13)), CodeSchemaInvalid, fieldOf("slides.1.rows.0.columns.0", "width")},
		// Table 4-C and §7 member rules.
		{"document without members", func(t *testing.T, document map[string]any) {
			clear(document)
		}, CodeSchemaInvalid, fieldOf("", "schema_id")},
		{"another schema", set("", "schema_id", "cartulary.report_composition.v1"), CodeSchemaInvalid, fieldOf("", "schema_id")},
		{"slide without rows", set("slides.1", "rows", []any{}), CodeSchemaInvalid, fieldOf("slides.1", "rows")},
		{"row without columns", set("slides.1.rows.0", "columns", []any{}), CodeSchemaInvalid, fieldOf("slides.1.rows.0", "columns")},
		{"slide is not an object", func(t *testing.T, document map[string]any) {
			document["slides"].([]any)[1] = "s2"
		}, CodeSchemaInvalid, fieldOf("slides.1", "")},
		{"slide_id with a space", set("slides.0", "slide_id", "s 1"), CodeSchemaInvalid, fieldOf("slides.0", "slide_id")},
		{"slide_id of 65 characters", set("slides.0", "slide_id", strings.Repeat("s", 65)), CodeSchemaInvalid, fieldOf("slides.0", "slide_id")},
		{"empty block_id", set(textBlock, "block_id", ""), CodeSchemaInvalid, fieldOf(textBlock, "block_id")},
		{"title with a C1 control", set("slides.0", "title", "Attack\u0085path"), CodeSchemaInvalid, fieldOf("slides.0", "title")},
		{"title with a line feed", set("slides.0", "title", "Attack\npath"), CodeSchemaInvalid, fieldOf("slides.0", "title")},
		{"notes with a carriage return", set("slides.0", "notes", "one\r\ntwo"), CodeSchemaInvalid, fieldOf("slides.0", "notes")},
		// The text tree (Tables 7-F1a to 7-F1h): a node and an inline item are
		// the table their kind names, and every text holds characters only.
		{"run with DEL", set(run, "text", "one\u007f"), CodeSchemaInvalid, fieldOf(run, "text")},
		{"run with a line feed", set(run, "text", "one\ntwo"), CodeSchemaInvalid, fieldOf(run, "text")},
		{"empty run", set(run, "text", ""), CodeSchemaInvalid, fieldOf(run, "text")},
		{"run with a color", set(run, "color", "red"), CodeSchemaInvalid, fieldOf(run, "color")},
		{"another inline kind", set(run, "kind", "link"), CodeSchemaInvalid, fieldOf(run, "kind")},
		{"inline item without a kind", unset(run, "kind"), CodeSchemaInvalid, fieldOf(run, "kind")},
		{"inline item that is no object", put(paragraph+".lines.0", 0, "First"), CodeSchemaInvalid, fieldOf(run, "")},
		{"swatch without a color", unset(swatch, "color"), CodeSchemaInvalid, fieldOf(swatch, "color")},
		{"swatch of another color", set(swatch, "color", "green"), CodeSchemaInvalid, fieldOf(swatch, "color")},
		{"badge of 201 scalar values", set(badge, "text", strings.Repeat("\U0001F4DD", 201)), CodeSchemaInvalid, fieldOf(badge, "text")},
		{"empty badge", set(badge, "text", ""), CodeSchemaInvalid, fieldOf(badge, "text")},
		{"another text node kind", set(paragraph, "kind", "quote"), CodeSchemaInvalid, fieldOf(paragraph, "kind")},
		{"text node of another kind's members", set(paragraph, "kind", "code"), CodeSchemaInvalid, fieldOf(paragraph, "lines")},
		{"text node without a kind", unset(paragraph, "kind"), CodeSchemaInvalid, fieldOf(paragraph, "kind")},
		{"text node that is no object", put(textBlock+".text.content", 0, "First step"), CodeSchemaInvalid, fieldOf(paragraph, "")},
		{"content that is no array", set(textBlock+".text", "content", "First step"), CodeSchemaInvalid, fieldOf(textBlock+".text", "content")},
		{"paragraph without a line", set(paragraph, "lines", []any{}), CodeSchemaInvalid, fieldOf(paragraph, "lines")},
		{"empty line", put(paragraph+".lines", 1, []any{}), CodeSchemaInvalid, fieldOf(paragraph+".lines.1", "")},
		{"line that is no array", put(paragraph+".lines", 1, "then"), CodeSchemaInvalid, fieldOf(paragraph+".lines.1", "")},
		{"code text with a carriage return", set(code, "text", "one\r\ntwo"), CodeSchemaInvalid, fieldOf(code, "text")},
		// A code block's language is one of Table 4-C's code_language or
		// null, and the member is required (REQ-RC-100a, RC-FIX-130).
		{"code block without a language", unset(code, "language"), CodeSchemaInvalid, fieldOf(code, "language")},
		{"code block in another language", set(code, "language", "python"), CodeSchemaInvalid, fieldOf(code, "language")},
		{"code language in another letter case", set(code, "language", "KQL"), CodeSchemaInvalid, fieldOf(code, "language")},
		{"empty code language", set(code, "language", ""), CodeSchemaInvalid, fieldOf(code, "language")},
		{"code language that is no string", set(code, "language", number(1)), CodeSchemaInvalid, fieldOf(code, "language")},
		{"list without an item", set(numbered, "items", []any{}), CodeSchemaInvalid, fieldOf(numbered, "items")},
		{"ordered that is no boolean", set(numbered, "ordered", "yes"), CodeSchemaInvalid, fieldOf(numbered, "ordered")},
		{"numbered item without a marker", set(numbered+".items.0", "marker", ""), CodeSchemaInvalid, fieldOf(numbered+".items.0", "marker")},
		{"marker of 17 scalar values", set(numbered+".items.1", "marker", strings.Repeat("1", 16)+"."), CodeSchemaInvalid, fieldOf(numbered+".items.1", "marker")},
		{"marker with a line feed", set(numbered+".items.1", "marker", "1\n."), CodeSchemaInvalid, fieldOf(numbered+".items.1", "marker")},
		{"bulleted item with a marker", set(bulleted+".items.0", "marker", "-"), CodeSchemaInvalid, fieldOf(bulleted+".items.0", "marker")},
		{"list item content that is no array", set(bulleted+".items.0", "content", nil), CodeSchemaInvalid, fieldOf(bulleted+".items.0", "content")},
		{"strip without a segment", set(strip, "segments", []any{}), CodeSchemaInvalid, fieldOf(strip, "segments")},
		{"empty segment", set(strip+".segments.0", "text", ""), CodeSchemaInvalid, fieldOf(strip+".segments.0", "text")},
		{"segment of another color", set(strip+".segments.0", "color", "green"), CodeSchemaInvalid, fieldOf(strip+".segments.0", "color")},
		// A table's rows each hold one cell for each column, and a column's
		// entry is a whole number from 1 to 100 (Table 7-F1i, RC-FIX-129).
		{"header that is no boolean", set(table, "header", "yes"), CodeSchemaInvalid, fieldOf(table, "header")},
		{"table without a column", set(table, "widths", []any{}), CodeSchemaInvalid, fieldOf(table, "widths")},
		{"widths that is no array", set(table, "widths", number(3)), CodeSchemaInvalid, fieldOf(table, "widths")},
		{"column width 0", put(table+".widths", 1, number(0)), CodeSchemaInvalid, fieldOf(table, "widths") + "[1]"},
		{"column width 101", put(table+".widths", 1, number(101)), CodeSchemaInvalid, fieldOf(table, "widths") + "[1]"},
		{"column width with a fraction", put(table+".widths", 1, json.Number("1.5")), CodeSchemaInvalid, fieldOf(table, "widths") + "[1]"},
		{"column width as text", put(table+".widths", 1, "30"), CodeSchemaInvalid, fieldOf(table, "widths") + "[1]"},
		{"table without a row", set(table, "rows", []any{}), CodeSchemaInvalid, fieldOf(table, "rows")},
		{"row that is no array", put(table+".rows", 1, map[string]any{}), CodeSchemaInvalid, fieldOf(table, "rows") + "[1]"},
		{"row of fewer cells than columns", func(t *testing.T, document map[string]any) {
			rows := nodeAt(t, document, table+".rows").([]any)
			rows[1] = rows[1].([]any)[:2]
		}, CodeSchemaInvalid, fieldOf(table, "rows") + "[1]"},
		{"row of more cells than columns", func(t *testing.T, document map[string]any) {
			rows := nodeAt(t, document, table+".rows").([]any)
			rows[0] = append(rows[0].([]any), map[string]any{"lines": []any{}})
		}, CodeSchemaInvalid, fieldOf(table, "rows") + "[0]"},
		{"cell that is no object", put(table+".rows.1", 0, "WS207"), CodeSchemaInvalid, fieldOf(cell, "")},
		{"cell lines that is no array", set(cell, "lines", nil), CodeSchemaInvalid, fieldOf(cell, "lines")},
		{"empty line in a cell", put(cell+".lines", 1, []any{}), CodeSchemaInvalid, fieldOf(cell+".lines.1", "")},
		{"text node in a cell", put(cell+".lines.0", 0, map[string]any{"kind": "paragraph", "lines": []any{}}), CodeSchemaInvalid, fieldOf(cell+".lines.0.0", "kind")},
		{"cell badge of another color", set(cellBadge, "color", "green"), CodeSchemaInvalid, fieldOf(cellBadge, "color")},
		{"another block kind", set(textBlock, "kind", "chart"), CodeSchemaInvalid, fieldOf(textBlock, "kind")},
		{"another text size", set(textBlock+".text", "size", "huge"), CodeSchemaInvalid, fieldOf(textBlock+".text", "size")},
		{"share 0", set("slides.0.rows.0", "height", number(0)), CodeSchemaInvalid, fieldOf("slides.0.rows.0", "height")},
		{"share 13", set(textBlock, "height", number(13)), CodeSchemaInvalid, fieldOf(textBlock, "height")},
		{"share as text", set(textBlock, "height", "1"), CodeSchemaInvalid, fieldOf(textBlock, "height")},
		{"negative step", set(textBlock, "step", number(-1)), CodeSchemaInvalid, fieldOf(textBlock, "step")},
		{"step with a fraction", set(textBlock, "step", json.Number("1.0")), CodeSchemaInvalid, fieldOf(textBlock, "step")},
		{"step with an exponent", set(textBlock, "step", json.Number("1e1")), CodeSchemaInvalid, fieldOf(textBlock, "step")},
		{"step -0", set(textBlock, "step", json.Number("-0")), CodeSchemaInvalid, fieldOf(textBlock, "step")},
		{"position beyond 2^53-1", set(diagram+".positions.0", "x", json.Number("9007199254740992")), CodeSchemaInvalid, fieldOf(diagram+".positions.0", "x")},
		// Each body is non-null exactly when the kind names it.
		{"text block without its body", set(textBlock, "text", nil), CodeSchemaInvalid, fieldOf(textBlock, "text")},
		{"text block with a diagram", set(textBlock, "diagram", map[string]any{}), CodeSchemaInvalid, fieldOf(textBlock, "diagram")},
		{"image block with a text body", set(imageBlock, "text", map[string]any{"content": []any{}, "size": "normal"}), CodeSchemaInvalid, fieldOf(imageBlock, "text")},
		{"diagram block of kind image", set(diagramBlock, "kind", "image"), CodeSchemaInvalid, fieldOf(diagramBlock, "diagram")},
		// Positions and reveals.
		{"positions out of order", func(t *testing.T, document map[string]any) {
			positions := objectAt(t, document, diagram)["positions"].([]any)
			positions[0], positions[1] = positions[1], positions[0]
		}, CodeSchemaInvalid, fieldOf(diagram+".positions.1", "box")},
		{"a box positioned twice", set(diagram+".positions.1", "box", "ATT"), CodeSchemaInvalid, fieldOf(diagram+".positions.1", "box")},
		{"box with whitespace", set(diagram+".positions.0", "box", "A TT"), CodeSchemaInvalid, fieldOf(diagram+".positions.0", "box")},
		{"box of 129 scalar values", set(diagram+".positions.1", "box", "W"+strings.Repeat("é", 128)), CodeSchemaInvalid, fieldOf(diagram+".positions.1", "box")},
		{"reveal step 0", set(diagram+".reveals.0", "step", number(0)), CodeSchemaInvalid, fieldOf(diagram+".reveals.0", "step")},
		{"reveals out of order", set(diagram+".reveals.1", "step", number(1)), CodeSchemaInvalid, fieldOf(diagram+".reveals.1", "step")},
		{"reveal arrow with a space", set(diagram+".reveals.0", "arrows", []any{"e 1"}), CodeSchemaInvalid, fieldOf(diagram+".reveals.0", "arrows") + "[0]"},
		{"reveal box that is not text", set(diagram+".reveals.0", "boxes", []any{number(1)}), CodeSchemaInvalid, fieldOf(diagram+".reveals.0", "boxes") + "[0]"},
		// Marks (Table 7-G).
		{"box mark without width", mark(diagram+".marks.0", "box", 0, 10, ""), CodeSchemaInvalid, fieldOf(diagram+".marks.0", "w")},
		{"box mark without height", mark(diagram+".marks.0", "box", 10, 0, ""), CodeSchemaInvalid, fieldOf(diagram+".marks.0", "h")},
		{"box mark with text", mark(diagram+".marks.0", "box", 10, 10, "x"), CodeSchemaInvalid, fieldOf(diagram+".marks.0", "text")},
		{"label without width", mark(image+".marks.0", "label", 0, 0, "Here"), CodeSchemaInvalid, fieldOf(image+".marks.0", "w")},
		{"label with negative height", mark(image+".marks.0", "label", 10, -1, "Here"), CodeSchemaInvalid, fieldOf(image+".marks.0", "h")},
		{"label without text", mark(image+".marks.0", "label", 10, 0, ""), CodeSchemaInvalid, fieldOf(image+".marks.0", "text")},
		{"label of 301 scalar values", mark(image+".marks.0", "label", 10, 0, strings.Repeat("é", 301)), CodeSchemaInvalid, fieldOf(image+".marks.0", "text")},
		{"arrow ending at its start", mark(image+".marks.1", "arrow", 0, 0, ""), CodeSchemaInvalid, fieldOf(image+".marks.1", "w")},
		{"arrow with text", mark(image+".marks.1", "arrow", 0, 5, "x"), CodeSchemaInvalid, fieldOf(image+".marks.1", "text")},
		{"another mark kind", set(image+".marks.1", "kind", "circle"), CodeSchemaInvalid, fieldOf(image+".marks.1", "kind")},
		{"another color", set(image+".marks.1", "color", "green"), CodeSchemaInvalid, fieldOf(image+".marks.1", "color")},
		{"negative mark step", set(image+".marks.1", "step", number(-1)), CodeSchemaInvalid, fieldOf(image+".marks.1", "step")},
		// Images (Table 7-F3).
		{"evidence record with a slash", set(image, "evidence_record_id", "a/b"), CodeSchemaInvalid, fieldOf(image, "evidence_record_id")},
		{"crop without width", set(image+".crop", "w", number(0)), CodeSchemaInvalid, fieldOf(image+".crop", "w")},
		{"crop with negative height", set(image+".crop", "h", number(-4)), CodeSchemaInvalid, fieldOf(image+".crop", "h")},
		{"cover with a fraction", set(image+".covers.0", "y", json.Number("0.5")), CodeSchemaInvalid, fieldOf(image+".covers.0", "y")},
		{"empty badge label", set(image+".badge", "label", ""), CodeSchemaInvalid, fieldOf(image+".badge", "label")},
		{"badge label of 17 scalar values", set(image+".badge", "label", strings.Repeat("é", 17)), CodeSchemaInvalid, fieldOf(image+".badge", "label")},
		{"alt of 501 scalar values", set(image, "alt", strings.Repeat("é", 501)), CodeSchemaInvalid, fieldOf(image, "alt")},
		{"caption of 301 scalar values", set(image, "caption", strings.Repeat("é", 301)), CodeSchemaInvalid, fieldOf(image, "caption")},
		// Sources (Table 7-H).
		{"source record with a leading space", set(diagramBlock+".sources.0", "record_id", " rec"), CodeSchemaInvalid, fieldOf(diagramBlock+".sources.0", "record_id")},
		{"empty source field", set(diagramBlock+".sources.0", "field", ""), CodeSchemaInvalid, fieldOf(diagramBlock+".sources.0", "field")},
		{"source field of 129 scalar values", set(diagramBlock+".sources.0", "field", strings.Repeat("é", 129)), CodeSchemaInvalid, fieldOf(diagramBlock+".sources.0", "field")},
		{"uppercase text digest", set(diagramBlock+".sources.0", "text_sha256", strings.Repeat("A", 64)), CodeSchemaInvalid, fieldOf(diagramBlock+".sources.0", "text_sha256")},
		{"source target with a space", set(diagramBlock+".sources.0", "target", "W S"), CodeSchemaInvalid, fieldOf(diagramBlock+".sources.0", "target")},
	}
	for _, tc := range cases {
		document := testFullDeck(t)
		tc.edit(t, document)
		_, err := admitted(document)
		expectRejection(t, tc.name, err, tc.code, tc.field)
	}

	// The document member itself may hold any value; one that is not an
	// object is refused at the member.
	for _, value := range []any{nil, "deck", []any{}, number(1)} {
		_, err := admitted(value)
		expectRejection(t, "document "+string(mustJSON(t, value)), err, CodeSchemaInvalid, "document")
	}

	// The first failure in document order is reported: a defect on the
	// first slide hides one on the second.
	document := testFullDeck(t)
	objectAt(t, document, "slides.1")["title"] = nil
	objectAt(t, document, "slides.0")["notes"] = nil
	_, err := admitted(document)
	expectRejection(t, "first failure", err, CodeSchemaInvalid, fieldOf("slides.0", "notes"))

	// REQ-RC-111 and BR-3.3: diagram text is saved as typed, whether it
	// parses, is another type or uses a construct that is never drawn. A
	// chart or diagram one past its Table 9-A bound is such a text
	// (RC-FIX-125, RC-FIX-127).
	slices161 := "pie"
	points161 := "quadrantChart"
	links161 := "sankey\n"
	causes161 := "ishikawa\n  Data left the network"
	for at := range 161 {
		slices161 += fmt.Sprintf("\n  \"s%d\" : 1", at)
		points161 += fmt.Sprintf("\n  Host %d: [0.5, 0.5]", at)
		links161 += fmt.Sprintf("\nHost %d,Staging,1", at)
		causes161 += fmt.Sprintf("\n    Cause %d", at)
	}
	for _, mermaid := range []string{
		"", "not a diagram", "flowchart LR\n  A -->", "classDiagram\n  class A",
		"xychart\n  x-axis \"Minute\" 0 --> 400\n  line [" + strings.TrimSuffix(strings.Repeat("1, ", 401), ", ") + "]",
		slices161, points161, links161, causes161,
		"%%{init: {\"securityLevel\": \"loose\"}}%%\nflowchart LR\n  A --> B\n  click A href \"javascript:alert(1)\"",
		"flowchart LR\n  A@{ img: \"https://example.invalid/a.png\" }\n  classDef x fill:url(#p)",
	} {
		document := testFullDeck(t)
		objectAt(t, document, diagram)["mermaid"] = mermaid
		if _, err := admitted(document); err != nil {
			t.Errorf("diagram text %q is refused: %v", mermaid, err)
		}
	}
	// RC-FIX-130: a code block saves in each language of Table 4-C and with
	// null, and the stored bytes hold the member as sent.
	for _, language := range []any{"powershell", "shell", "kql", "spl", "log", "json", "sql", nil} {
		document := testFullDeck(t)
		objectAt(t, document, code)["language"] = language
		stored, err := admitted(document)
		if err != nil {
			t.Errorf("code block with language %v is refused: %v", language, err)
			continue
		}
		member := append([]byte(`"kind":"code","language":`), mustJSON(t, language)...)
		if !bytes.Contains(stored.canonical, member) {
			t.Errorf("stored bytes of a code block with language %v do not hold %s", language, member)
		}
	}
	// Positions and reveals that name nothing in the drawing are kept
	// (REQ-RC-115, REQ-RC-116); so are an empty reveal and a reveal of an
	// unknown arrow.
	document = testFullDeck(t)
	objectAt(t, document, diagram+".positions.0")["box"] = "NOT_IN_DRAWING"
	objectAt(t, document, diagram+".reveals.1")["arrows"] = []any{"e99"}
	if _, err := admitted(document); err != nil {
		t.Fatalf("names outside the drawing are refused: %v", err)
	}
}

// TestCompositionClosedObjectsNameOmittedMembers_Unit holds every object of
// §7 closed (REQ-RC-037): each member is required, a missing one is named
// with its path, and an unknown one is named before any missing member.
func TestCompositionClosedObjectsNameOmittedMembers_Unit(t *testing.T) {
	area := []string{"x", "y", "w", "h"}
	markMembers := []string{"kind", "step", "color", "x", "y", "w", "h", "text"}
	block := []string{"block_id", "kind", "height", "step", "dimmed", "sources", "text", "diagram", "image"}
	const content = "slides.0.rows.0.columns.1.blocks.0.text.content"
	objects := []struct {
		path    string
		members []string
		// byKind marks an object whose kind names its table: the kind is
		// read first, so it is named before an unknown member.
		byKind bool
	}{
		{content + ".0", []string{"kind", "lines"}, true},
		{content + ".0.lines.0.0", []string{"kind", "text"}, true},
		{content + ".0.lines.1.2", []string{"kind", "text", "color"}, true},
		{content + ".1", []string{"kind", "text", "language"}, true},
		{content + ".2", []string{"kind", "ordered", "items"}, true},
		{content + ".2.items.0", []string{"marker", "content"}, false},
		{content + ".2.items.0.content.0", []string{"kind", "text", "color"}, true},
		{content + ".4", []string{"kind", "segments"}, true},
		{content + ".4.segments.0", []string{"text", "color"}, false},
		{content + ".5", []string{"kind", "header", "widths", "rows"}, true},
		{content + ".5.rows.1.0", []string{"lines"}, false},
		{content + ".5.rows.1.0.lines.0.1", []string{"kind", "text", "color"}, true},
		{"", []string{"schema_id", "slides"}, false},
		{"slides.0", []string{"slide_id", "title", "notes", "rows"}, false},
		{"slides.0.rows.0", []string{"height", "columns"}, false},
		{"slides.0.rows.0.columns.0", []string{"width", "blocks"}, false},
		{"slides.0.rows.0.columns.0.blocks.0", block, false},
		{"slides.0.rows.0.columns.0.blocks.0.sources.0", []string{"record_id", "field", "text_sha256", "target"}, false},
		{"slides.0.rows.0.columns.0.blocks.0.diagram", []string{"mermaid", "positions", "reveals", "dimmed_boxes", "marks"}, false},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.positions.0", []string{"box", "x", "y"}, false},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.reveals.0", []string{"step", "boxes", "arrows"}, false},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.marks.0", markMembers, false},
		{"slides.0.rows.0.columns.1.blocks.0", block, false},
		{"slides.0.rows.0.columns.1.blocks.0.text", []string{"content", "size"}, false},
		{"slides.0.rows.1.columns.0.blocks.0", block, false},
		{"slides.0.rows.1.columns.0.blocks.0.image", []string{"evidence_record_id", "file_sha256", "crop", "covers", "badge", "alt", "caption", "marks"}, false},
		{"slides.0.rows.1.columns.0.blocks.0.image.crop", area, false},
		{"slides.0.rows.1.columns.0.blocks.0.image.covers.0", area, false},
		{"slides.0.rows.1.columns.0.blocks.0.image.badge", []string{"label", "color"}, false},
		{"slides.0.rows.1.columns.0.blocks.0.image.marks.0", markMembers, false},
		{"slides.0.rows.1.columns.0.blocks.0.image.marks.1", markMembers, false},
	}
	for _, object := range objects {
		if got := len(objectAt(t, testFullDeck(t), object.path)); got != len(object.members) {
			t.Fatalf("%q has %d members in the fixture, the table names %d", object.path, got, len(object.members))
		}
		for index, member := range object.members {
			document := testFullDeck(t)
			delete(objectAt(t, document, object.path), member)
			_, err := admitted(document)
			expectRejection(t, "omitted "+fieldOf(object.path, member), err, CodeSchemaInvalid, fieldOf(object.path, member))
			// Omitting every later member as well still names this one: the
			// table order decides.
			document = testFullDeck(t)
			for _, later := range object.members[index:] {
				delete(objectAt(t, document, object.path), later)
			}
			_, err = admitted(document)
			expectRejection(t, "omitted from "+fieldOf(object.path, member), err, CodeSchemaInvalid, fieldOf(object.path, member))
		}
		// An unknown member is named before a missing one. Where the kind
		// names the table it stays, and the last member is the missing one.
		missing := object.members[0]
		if object.byKind {
			missing = object.members[len(object.members)-1]
		}
		document := testFullDeck(t)
		target := objectAt(t, document, object.path)
		delete(target, missing)
		target["unknown"] = true
		_, err := admitted(document)
		expectRejection(t, "unknown in "+fieldOf(object.path, ""), err, CodeSchemaInvalid, fieldOf(object.path, "unknown"))
	}
}

func mustJSON(t *testing.T, value any) []byte {
	t.Helper()
	encoded, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return encoded
}
