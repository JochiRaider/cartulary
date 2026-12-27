package reportcomposition

import (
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
	set := func(path, member string, value any) func(*testing.T, map[string]any) {
		return func(t *testing.T, document map[string]any) { objectAt(t, document, path)[member] = value }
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
		{"markdown with DEL", set(textBlock+".text", "markdown", "one\u007f"), CodeSchemaInvalid, fieldOf(textBlock+".text", "markdown")},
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
		{"image block with a text body", set(imageBlock, "text", map[string]any{"markdown": "", "size": "normal"}), CodeSchemaInvalid, fieldOf(imageBlock, "text")},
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
	objects := []struct {
		path    string
		members []string
	}{
		{"", []string{"schema_id", "slides"}},
		{"slides.0", []string{"slide_id", "title", "notes", "rows"}},
		{"slides.0.rows.0", []string{"height", "columns"}},
		{"slides.0.rows.0.columns.0", []string{"width", "blocks"}},
		{"slides.0.rows.0.columns.0.blocks.0", block},
		{"slides.0.rows.0.columns.0.blocks.0.sources.0", []string{"record_id", "field", "text_sha256", "target"}},
		{"slides.0.rows.0.columns.0.blocks.0.diagram", []string{"mermaid", "positions", "reveals", "dimmed_boxes", "marks"}},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.positions.0", []string{"box", "x", "y"}},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.reveals.0", []string{"step", "boxes", "arrows"}},
		{"slides.0.rows.0.columns.0.blocks.0.diagram.marks.0", markMembers},
		{"slides.0.rows.0.columns.1.blocks.0", block},
		{"slides.0.rows.0.columns.1.blocks.0.text", []string{"markdown", "size"}},
		{"slides.0.rows.1.columns.0.blocks.0", block},
		{"slides.0.rows.1.columns.0.blocks.0.image", []string{"evidence_record_id", "file_sha256", "crop", "covers", "badge", "alt", "caption", "marks"}},
		{"slides.0.rows.1.columns.0.blocks.0.image.crop", area},
		{"slides.0.rows.1.columns.0.blocks.0.image.covers.0", area},
		{"slides.0.rows.1.columns.0.blocks.0.image.badge", []string{"label", "color"}},
		{"slides.0.rows.1.columns.0.blocks.0.image.marks.0", markMembers},
		{"slides.0.rows.1.columns.0.blocks.0.image.marks.1", markMembers},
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
		document := testFullDeck(t)
		target := objectAt(t, document, object.path)
		delete(target, object.members[0])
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
