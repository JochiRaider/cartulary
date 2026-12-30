package reportcomposition

import (
	"bytes"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// testFullDeckJSON holds every member of §7 at least once: every block kind,
// every text node and inline item kind, every mark kind, a crop, a cover, a
// badge, positions, reveals, dimming, an image file digest and sources with
// and without a target, and a second slide with an empty column.
const testFullDeckJSON = `{
  "schema_id": "cartulary.report_composition.v3",
  "slides": [
    {"slide_id": "s1", "title": "Attack path", "notes": "Speak\tslowly\nthen stop", "rows": [
      {"height": 2, "columns": [
        {"width": 8, "blocks": [
          {"block_id": "map", "kind": "diagram", "height": null, "step": 0, "dimmed": true,
           "sources": [{"record_id": "rec-1", "field": "summary", "text_sha256": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "target": "WS207"}],
           "text": null,
           "diagram": {"mermaid": "flowchart LR\n  ATT e1@--> WS207",
             "dimmed_boxes": ["ATT"], "positions": [{"box": "ATT", "x": 10, "y": -5}, {"box": "WS207", "x": 200, "y": 40}],
             "reveals": [{"step": 1, "boxes": ["WS207"], "arrows": ["e1"]}, {"step": 3, "boxes": [], "arrows": []}],
             "marks": [{"kind": "box", "step": 1, "color": "red", "x": 0, "y": 0, "w": 10, "h": 10, "text": ""}]},
           "image": null}]},
        {"width": 4, "blocks": [
          {"block_id": "note", "kind": "text", "height": 1, "step": 2, "dimmed": false,
           "sources": [{"record_id": "rec-2", "field": "notes", "text_sha256": "bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb", "target": null}],
           "text": {"content": [
             {"kind": "paragraph", "lines": [
               [{"kind": "bold", "text": "First"}, {"kind": "plain", "text": " step\twith a tab"}],
               [{"kind": "italic", "text": "then"}, {"kind": "code", "text": "*.log"}, {"kind": "swatch", "text": "Compromised", "color": "red"}]]},
             {"kind": "code", "text": "rule beacon:\n\tevery 60 s", "language": "kql"},
             {"kind": "list", "ordered": true, "items": [
               {"marker": "1.", "content": [{"kind": "badge", "text": "A", "color": "navy"}, {"kind": "plain", "text": "Phishing"}]},
               {"marker": "12.", "content": []}]},
             {"kind": "list", "ordered": false, "items": [{"marker": "", "content": [{"kind": "plain", "text": "- **typed** marks stay characters"}]}]},
             {"kind": "strip", "segments": [{"text": "2 Nov", "color": "grey"}]},
             {"kind": "table", "header": true, "widths": [30, 1, 100], "rows": [
               [{"lines": [[{"kind": "plain", "text": "Host"}]]}, {"lines": []}, {"lines": [[{"kind": "plain", "text": "State"}]]}],
               [{"lines": [[{"kind": "code", "text": "WS207"}, {"kind": "badge", "text": "KEY", "color": "red"}], [{"kind": "plain", "text": "10.0.4.207"}]]}, {"lines": []},
                {"lines": [[{"kind": "swatch", "text": "Compromised", "color": "red"}]]}]]}],
             "size": "large"}, "diagram": null, "image": null}]}]},
      {"height": null, "columns": [
        {"width": 12, "blocks": [
          {"block_id": "shot", "kind": "image", "height": null, "step": 0, "dimmed": false, "sources": [], "text": null, "diagram": null,
           "image": {"evidence_record_id": "5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a51", "file_sha256": "21258b31e40b50267b8d5da89ad7e9f0260cf70a7b0f46c5d68f1e603850dab2", "crop": {"x": 0, "y": 0, "w": 800, "h": 600},
             "covers": [{"x": 10, "y": 10, "w": 50, "h": 20}], "badge": {"label": "Fig 1", "color": "navy"},
             "alt": "Console", "caption": "Logon",
             "marks": [{"kind": "label", "step": 0, "color": "blue", "x": 5, "y": 5, "w": 100, "h": 0, "text": "Here"},
                       {"kind": "arrow", "step": 0, "color": "dashed", "x": 5, "y": 5, "w": -20, "h": 0, "text": ""}]}}]}]}]},
    {"slide_id": "s2", "title": "", "notes": "", "rows": [{"height": null, "columns": [{"width": 12, "blocks": []}]}]}
  ]
}`

// decoded is a JSON text as the strict decoder reads a request member.
func decoded(t *testing.T, text string) any {
	t.Helper()
	value, err := canonicaljson.DecodeStrict([]byte(text))
	if err != nil {
		t.Fatalf("fixture does not decode: %v", err)
	}
	return value
}

// testFullDeck is a fresh decoded copy of testFullDeckJSON.
func testFullDeck(t *testing.T) map[string]any {
	t.Helper()
	return decoded(t, testFullDeckJSON).(map[string]any)
}

// nodeAt walks a decoded document along a dotted path of member names and
// array indexes, such as "slides.0.rows.1".
func nodeAt(t *testing.T, document any, path string) any {
	t.Helper()
	node := document
	if path == "" {
		return node
	}
	for _, step := range strings.Split(path, ".") {
		if index, err := strconv.Atoi(step); err == nil {
			node = node.([]any)[index]
			continue
		}
		node = node.(map[string]any)[step]
	}
	return node
}

// objectAt is nodeAt for an object.
func objectAt(t *testing.T, document any, path string) map[string]any {
	t.Helper()
	object, isObject := nodeAt(t, document, path).(map[string]any)
	if !isObject {
		t.Fatalf("%q is not an object", path)
	}
	return object
}

// fieldOf is the field a rejection names for a member of the object at a
// dotted path of the request's document member.
func fieldOf(path string, member string) string {
	field := "document"
	if path != "" {
		for _, step := range strings.Split(path, ".") {
			if _, err := strconv.Atoi(step); err == nil {
				field += "[" + step + "]"
			} else {
				field += "." + step
			}
		}
	}
	if member != "" {
		field += "." + member
	}
	return field
}

func number(value int64) json.Number { return json.Number(strconv.FormatInt(value, 10)) }

// admitted admits a decoded value as a request's document member.
func admitted(value any) (storedDocument, error) {
	return admitDocument(value, "document")
}

func mustAdmitDocument(t *testing.T, text string) storedDocument {
	t.Helper()
	document, err := admitted(decoded(t, text))
	if err != nil {
		t.Fatalf("document refused: %v (%#v)", err, answerOf(err))
	}
	return document
}

// rejectionOf is the rejection an error is, or nil.
func rejectionOf(err error) *rejection {
	var rejected *rejection
	if errors.As(err, &rejected) {
		return rejected
	}
	return nil
}

// expectRejection checks that err is the rejection with code and field, and
// that its response carries them as REQ-RC-171 says.
func expectRejection(t *testing.T, name string, err error, code ValidationCode, field string) *rejection {
	t.Helper()
	rejected := rejectionOf(err)
	if rejected == nil {
		t.Errorf("%s: err = %v, want %s at %q", name, err, code, field)
		return nil
	}
	if rejected.code != code || rejected.field != field {
		t.Errorf("%s: got %s at %q, want %s at %q", name, rejected.code, rejected.field, code, field)
	}
	answer := rejected.apiError()
	if answer.Details["code"] != code.String() {
		t.Errorf("%s: details.code = %v", name, answer.Details["code"])
	}
	if got, present := answer.Details["field"]; field == "" && present || field != "" && got != field {
		t.Errorf("%s: details.field = %v, want %q", name, got, field)
	}
	return rejected
}

// canonicalJSONOf is the canonical bytes of a decoded value.
func canonicalJSONOf(value any) ([]byte, error) {
	encoded, err := canonicaljson.MarshalExtension(value)
	if err != nil {
		return nil, err
	}
	return bytes.TrimSuffix(encoded, []byte("\n")), nil
}

// plainContentJSON is a text block's content for one line of text: one
// paragraph of one plain run, or no node for the empty text.
func plainContentJSON(line string) string {
	if line == "" {
		return `[]`
	}
	encoded, err := json.Marshal(line)
	if err != nil {
		panic(err)
	}
	return `[{"kind":"paragraph","lines":[[{"kind":"plain","text":` + string(encoded) + `}]]}]`
}

// textBlockJSON is a text block with the given step and one line of text.
func textBlockJSON(id string, step int, line string) string {
	return `{"block_id":"` + id + `","kind":"text","height":null,"step":` + strconv.Itoa(step) +
		`,"dimmed":false,"sources":[],"text":{"content":` + plainContentJSON(line) + `,"size":"normal"},"diagram":null,"image":null}`
}

// testDeckWith is a deck of one slide whose one column holds the blocks.
func testDeckWith(blocks ...string) string {
	return `{"schema_id":"cartulary.report_composition.v3","slides":[{"slide_id":"s1","title":"","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[` +
		strings.Join(blocks, ",") + `]}]}]}]}`
}
