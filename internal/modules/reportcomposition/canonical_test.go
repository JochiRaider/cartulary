package reportcomposition

import (
	"bytes"
	"encoding/json"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// TestCompositionCanonicalDigests_Unit holds REQ-RC-040 and REQ-RC-041 and
// RC-FIX-102: a document's stored bytes are its canonical serialization, its
// digest is their SHA-256, and the same document written with members in
// another order or with other spacing has the same bytes and digest.
func TestCompositionCanonicalDigests_Unit(t *testing.T) {
	empty, err := storeDeck(emptyDeck())
	if err != nil {
		t.Fatal(err)
	}
	if string(empty.canonical) != `{"schema_id":"cartulary.report_composition.v2","slides":[]}` ||
		empty.sha256 != "e7eb97d2caff76936e33aaf113749314493685f2cd9b7898e403ad7709a3d2da" {
		t.Fatalf("empty deck = %s %s", empty.canonical, empty.sha256)
	}

	stored := mustAdmitDocument(t, testFullDeckJSON)
	// The typed walk keeps every member: its bytes are the generic canonical
	// form of the document as sent.
	generic, err := canonicaljson.CanonicalizeExtension([]byte(testFullDeckJSON))
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(stored.canonical, bytes.TrimSuffix(generic, []byte("\n"))) {
		t.Fatalf("stored bytes differ from the document's canonical form:\n%s\n%s", stored.canonical, generic)
	}
	if stored.sha256 != documentDigest(stored.canonical) || len(stored.sha256) != 64 {
		t.Fatalf("digest %s does not match the stored bytes", stored.sha256)
	}
	// RC-FIX-102: members in reverse order, indented.
	reordered, err := json.MarshalIndent(reversedMembers{testFullDeck(t)}, "", "\t")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(reordered, stored.canonical) || bytes.Index(reordered, []byte(`"slides"`)) > bytes.Index(reordered, []byte(`"schema_id"`)) {
		t.Fatal("the reordered fixture is not reordered")
	}
	again := mustAdmitDocument(t, string(reordered))
	if !bytes.Equal(again.canonical, stored.canonical) || again.sha256 != stored.sha256 {
		t.Fatalf("reordered document stored as %s (%s), want %s", again.canonical, again.sha256, stored.sha256)
	}
	// The stored bytes, read back and saved again, are the same bytes.
	if readBack := mustAdmitDocument(t, string(stored.canonical)); !bytes.Equal(readBack.canonical, stored.canonical) {
		t.Fatalf("stored bytes do not save unchanged:\n%s\n%s", stored.canonical, readBack.canonical)
	}
}

// TestCompositionCanonicalVectors_Unit pins the canonical bytes of one deck:
// members in UTF-8 byte order, no insignificant whitespace, integers as
// written, and only the escapes reporting_canonical_json_v1 makes.
func TestCompositionCanonicalVectors_Unit(t *testing.T) {
	const sent = `{"schema_id": "cartulary.report_composition.v2", "slides": [{"slide_id": "s-1",
	  "title": "Say \"hi\" \\ <b> & é \/", "notes": "one\ttwo\nthree",
	  "rows": [{"height": null, "columns": [{"width": 12, "blocks": [{"block_id": "B_1", "kind": "diagram", "height": 3,
	  "step": 0, "dimmed": false, "sources": [], "text": null, "diagram": {"mermaid": "flowchart LR\n  A --> B",
	  "dimmed_boxes": [], "positions": [{"box": "A", "x": -12, "y": 0}], "reveals": [], "marks": []}, "image": null}]}]}]}]}`
	const want = "{\"schema_id\":\"cartulary.report_composition.v2\",\"slides\":[{\"notes\":\"one\\ttwo\\nthree\"," +
		"\"rows\":[{\"columns\":[{\"blocks\":[{\"block_id\":\"B_1\",\"diagram\":{\"dimmed_boxes\":[],\"marks\":[],\"mermaid\":\"flowchart LR\\n  A --> B\"," +
		"\"positions\":[{\"box\":\"A\",\"x\":-12,\"y\":0}],\"reveals\":[]},\"dimmed\":false,\"height\":3,\"image\":null,\"kind\":\"diagram\"," +
		"\"sources\":[],\"step\":0,\"text\":null}],\"width\":12}],\"height\":null}],\"slide_id\":\"s-1\"," +
		"\"title\":\"Say \\\"hi\\\" \\\\ <b> & é /\"}]}"
	stored := mustAdmitDocument(t, sent)
	if string(stored.canonical) != want {
		t.Fatalf("canonical bytes:\n%s\nwant\n%s", stored.canonical, want)
	}
	if stored.sha256 != "4d4ef8739a26812539f85b8173bc2f9b7d7bd5e182f9a6c8560ef9066b8a4053" {
		t.Fatalf("digest = %s", stored.sha256)
	}
}

// reversedMembers writes a decoded value with every object's members in
// reverse byte order.
type reversedMembers struct{ value any }

func (r reversedMembers) MarshalJSON() ([]byte, error) {
	switch value := r.value.(type) {
	case map[string]any:
		names := make([]string, 0, len(value))
		for name := range value {
			names = append(names, name)
		}
		slices.Sort(names)
		slices.Reverse(names)
		var out bytes.Buffer
		out.WriteByte('{')
		for i, name := range names {
			if i > 0 {
				out.WriteByte(',')
			}
			key, err := json.Marshal(name)
			if err != nil {
				return nil, err
			}
			member, err := json.Marshal(reversedMembers{value[name]})
			if err != nil {
				return nil, err
			}
			out.Write(key)
			out.WriteByte(':')
			out.Write(member)
		}
		out.WriteByte('}')
		return out.Bytes(), nil
	case []any:
		items := make([]reversedMembers, len(value))
		for i, item := range value {
			items[i] = reversedMembers{item}
		}
		return json.Marshal(items)
	default:
		return json.Marshal(value)
	}
}
