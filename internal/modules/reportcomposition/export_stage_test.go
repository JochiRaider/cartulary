package reportcomposition

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
)

// stageDeck is a deck of two slides: the first with a text block on step 2
// and a diagram whose reveal and mark reach step 3, the second with an image
// whose mark is on step 1.
func stageDeck() Deck {
	return Deck{SchemaID: "cartulary.report_composition.v3", Slides: []Slide{
		{SlideID: "first", Rows: []Row{{Columns: []Column{{Blocks: []Block{
			{BlockID: "words", Kind: BlockKindText, Step: 2, Text: &TextBody{Content: []TextNode{}}},
			{BlockID: "map", Kind: BlockKindDiagram, Diagram: &DiagramBody{
				Reveals: []Reveal{{Step: 1}}, Marks: []Mark{{Kind: MarkKindBox, Step: 3}},
			}},
		}}}}}},
		{SlideID: "second", Rows: []Row{{Columns: []Column{{Blocks: []Block{
			{BlockID: "shot", Kind: BlockKindImage, Image: &ImageBody{Marks: []Mark{{Kind: MarkKindArrow, Step: 1}}}},
		}}}}}},
	}}
}

// TestExportPageCounts_Unit checks REQ-RC-133's expected pages: one per
// slide, or one per step, where a slide's steps are its highest step over
// blocks, marks and reveals, plus one (REQ-RC-104).
func TestExportPageCounts_Unit(t *testing.T) {
	deck := stageDeck()
	if got := expectedPages(deck, exportPagesSlides); got != 2 {
		t.Fatalf("slides pages = %d, want 2", got)
	}
	if got := expectedPages(deck, exportPagesSteps); got != 4+2 {
		t.Fatalf("steps pages = %d, want 6", got)
	}
	if got := slideSteps(Slide{SlideID: "empty"}); got != 1 {
		t.Fatalf("an empty slide has %d steps, want 1", got)
	}
}

// TestExportFilename_Unit checks REQ-RC-136's file name.
func TestExportFilename_Unit(t *testing.T) {
	for title, want := range map[string]string{
		"":                           "deck.pdf",
		"Intrusion review 2026-12.1": "Intrusion review 2026-12.1.pdf",
		`a/b\c:"d"<e>`:               "a_b_c__d__e_.pdf",
		"Überprüfung_Ω":              "Überprüfung_Ω.pdf",
		"tab\there\nline":            "tab_here_line.pdf",
		strings.Repeat("é", 120):     strings.Repeat("é", 100) + ".pdf",
		"🙂":                          "_.pdf",
	} {
		if got := exportFilename(title); got != want {
			t.Errorf("exportFilename(%q) = %q, want %q", title, got, want)
		}
	}
}

// TestDeckStageImagesDigest_Unit pins images_sha256 to vectors computed
// independently of this code: the schema name and a NUL, then each image's
// block_id and bytes as decimal length, colon and bytes.
func TestDeckStageImagesDigest_Unit(t *testing.T) {
	if got := imagesDigest(nil); got != "ec8053f4829ac6adc2431681347ba9141439aac4dc441ba0965812af412e4b6c" {
		t.Fatalf("empty images digest = %s", got)
	}
	images := []deckStageImage{{BlockID: "a", Bytes: []byte("\x89PNG")}, {BlockID: "b1", Bytes: []byte("xyz")}}
	if got := imagesDigest(images); got != "4ee41fa6be7bf49023526a6b1fe1a9b3e99418f2b84c0a3d76402d0a8b8cef6f" {
		t.Fatalf("images digest = %s", got)
	}
	request, err := newDeckStageRequest(storedDocument{canonical: []byte(`{"slides":[]}`), sha256: "d"}, exportPagesSteps, 3,
		[]deckStageImage{stageImage("z", []byte("1")), stageImage("a", []byte("2"))})
	if err != nil {
		t.Fatal(err)
	}
	var decoded map[string]any
	if err := json.Unmarshal(request, &decoded); err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for key := range maps.Keys(decoded) {
		keys = append(keys, key)
	}
	if len(keys) != 7 || decoded["schema_id"] != deckStageRequestSchemaID || decoded["operation"] != "deck_pdf" ||
		decoded["document"] != `{"slides":[]}` || decoded["expected_pages"] != float64(3) || decoded["pages"] != "steps" {
		t.Fatalf("request = %s", request)
	}
	sent := decoded["images"].([]any)
	if sent[0].(map[string]any)["block_id"] != "a" || sent[1].(map[string]any)["block_id"] != "z" ||
		sent[0].(map[string]any)["bytes"] != "Mg==" ||
		sent[0].(map[string]any)["sha256"] != "d4735e3a265e16eee03f59718b9b5d03019c07d8b6c51f90da3a666eec13ab35" {
		t.Fatalf("images are not sorted by block_id with padded base64 and digests: %s", request)
	}
}

// TestDeckStageResultIsStrict_Unit checks that only a closed result whose
// echoes match the request and whose outcome agrees with the output file is
// read, and that a refusal names a slide and block of the deck.
func TestDeckStageResultIsStrict_Unit(t *testing.T) {
	document := storedDocument{canonical: []byte(`{}`), sha256: strings.Repeat("d", 64)}
	images := []deckStageImage{stageImage("shot", []byte("png"))}
	rendered := func() map[string]any {
		return map[string]any{
			"schema_id": deckStageResultSchemaID, "operation": "deck_pdf", "outcome": "rendered",
			"document_sha256": document.sha256, "images_sha256": imagesDigest(images),
			"page_count": 2, "pdf_sha256": strings.Repeat("a", 64), "refusal": nil,
		}
	}
	refused := func(refusal map[string]any) map[string]any {
		result := rendered()
		result["outcome"], result["page_count"], result["pdf_sha256"], result["refusal"] = "refused", nil, nil, refusal
		return result
	}
	encode := func(value map[string]any) []byte {
		encoded, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return encoded
	}
	if _, err := decodeDeckStageResult(encode(rendered()), document, images, true); err != nil {
		t.Fatalf("a well-formed rendered result was refused: %v", err)
	}
	construct := "click"
	refusal := map[string]any{"reason_code": "diagram_construct_refused", "slide_id": "first", "block_id": "map", "construct": construct}
	result, err := decodeDeckStageResult(encode(refused(refusal)), document, images, false)
	if err != nil {
		t.Fatalf("a well-formed refusal was refused: %v", err)
	}
	failure, err := refusalFailure(stageDeck(), *result.Refusal)
	if err != nil || failure.SlideNumber != 1 || failure.SlideID != "first" || failure.BlockID != "map" {
		t.Fatalf("refusal = %+v, %v", failure, err)
	}
	details := failure.details()
	if want := map[string]any{"reason_code": "diagram_construct_refused", "slide_number": 1, "slide_id": "first", "block_id": "map", "construct": "click"}; !maps.Equal(details, want) {
		t.Fatalf("details = %#v, want %#v", details, want)
	}
	// Every Table 9-A construct the renderer names is one the export reports;
	// an unknown name would fail the export as render_failed.
	for _, name := range []string{
		"directive", "front_matter", "click", "href", "call", "link", "links", "img", "icon", "url", "excludes",
		"flowchart_boxes", "flowchart_arrows", "sequence_participants", "sequence_messages", "gantt_tasks",
		"timeline_events", "state_states", "xychart_values", "pie_slices",
		"quadrant_points", "sankey_links", "fishbone_causes",
	} {
		named := map[string]any{"reason_code": "diagram_construct_refused", "slide_id": "first", "block_id": "map", "construct": name}
		decoded, err := decodeDeckStageResult(encode(refused(named)), document, images, false)
		if err != nil {
			t.Fatalf("%s: a well-formed refusal was refused: %v", name, err)
		}
		if failure, err := refusalFailure(stageDeck(), *decoded.Refusal); err != nil || failure.details()["construct"] != name {
			t.Fatalf("%s: refusal = %#v, %v", name, failure.details(), err)
		}
	}

	broken := map[string]func() ([]byte, bool){
		"unknown member": func() ([]byte, bool) { r := rendered(); r["log"] = "x"; return encode(r), true },
		"missing member": func() ([]byte, bool) { r := rendered(); delete(r, "refusal"); return encode(r), true },
		"other schema":   func() ([]byte, bool) { r := rendered(); r["schema_id"] = "x"; return encode(r), true },
		"other document": func() ([]byte, bool) {
			r := rendered()
			r["document_sha256"] = strings.Repeat("e", 64)
			return encode(r), true
		},
		"other images":          func() ([]byte, bool) { r := rendered(); r["images_sha256"] = imagesDigest(nil); return encode(r), true },
		"rendered without file": func() ([]byte, bool) { return encode(rendered()), false },
		"refused with file":     func() ([]byte, bool) { return encode(refused(refusal)), true },
		"rendered with refusal": func() ([]byte, bool) { r := rendered(); r["refusal"] = refusal; return encode(r), true },
		"unknown outcome":       func() ([]byte, bool) { r := rendered(); r["outcome"] = "partial"; return encode(r), true },
		"not an object":         func() ([]byte, bool) { return []byte(`[]`), true },
		"trailing value":        func() ([]byte, bool) { return append(encode(rendered()), []byte(` {}`)...), true },
		"unknown refusal reason": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "access_lost", "slide_id": nil, "block_id": nil, "construct": nil})), false
		},
		"construct without its reason": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_unparsable", "slide_id": "first", "block_id": "map", "construct": "click"})), false
		},
		"construct reason without a construct": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_construct_refused", "slide_id": "first", "block_id": "map", "construct": nil})), false
		},
		"unknown construct": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_construct_refused", "slide_id": "first", "block_id": "map", "construct": "script"})), false
		},
		"diagram reason naming no block": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_unparsable", "slide_id": "first", "block_id": nil, "construct": nil})), false
		},
		"diagram reason naming nothing": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_unparsable", "slide_id": nil, "block_id": nil, "construct": nil})), false
		},
		"export too large naming a slide": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "export_too_large", "slide_id": "first", "block_id": "map", "construct": nil})), false
		},
		"refusal member missing": func() ([]byte, bool) {
			return encode(refused(map[string]any{"reason_code": "diagram_unparsable", "slide_id": nil, "block_id": nil})), false
		},
	}
	for name, input := range broken {
		protocol, present := input()
		if _, err := decodeDeckStageResult(protocol, document, images, present); !errors.Is(err, errDeckStageProtocol) {
			t.Errorf("%s: err = %v, want a protocol error", name, err)
		}
	}
	tooLarge, err := decodeDeckStageResult(encode(refused(map[string]any{"reason_code": "export_too_large", "slide_id": nil, "block_id": nil, "construct": nil})), document, images, false)
	if err != nil {
		t.Fatalf("export_too_large naming nothing was refused: %v", err)
	}
	if failure, err := refusalFailure(stageDeck(), *tooLarge.Refusal); err != nil || !maps.Equal(failure.details(), map[string]any{"reason_code": "export_too_large"}) {
		t.Fatalf("export_too_large = %#v, %v", failure.details(), err)
	}
	for name, refusal := range map[string]deckStageRefusal{
		"unknown slide":           {ReasonCode: "diagram_unparsable", SlideID: ptr("third"), BlockID: ptr("map")},
		"block of another slide":  {ReasonCode: "diagram_unparsable", SlideID: ptr("second"), BlockID: ptr("map")},
		"block without its slide": {ReasonCode: "diagram_unparsable", BlockID: ptr("map")},
		"slide without its block": {ReasonCode: "diagram_unparsable", SlideID: ptr("first")},
		"not a diagram":           {ReasonCode: "diagram_unparsable", SlideID: ptr("first"), BlockID: ptr("words")},
	} {
		if _, err := refusalFailure(stageDeck(), refusal); !errors.Is(err, errDeckStageProtocol) {
			t.Errorf("%s: err = %v, want a protocol error", name, err)
		}
	}
}

func ptr(value string) *string { return &value }

// answeringRuntime answers every deck stage request with one result.
type answeringRuntime struct {
	result func(request deckStageRequest) (renderprocess.Result, error)
}

func (r answeringRuntime) Run(_ context.Context, input []byte, outputs []renderprocess.Output) (renderprocess.Result, error) {
	if len(outputs) != 1 || outputs[0].Path != "deck.pdf" || !outputs[0].Optional || outputs[0].MaxBytes != maxExportPDFBytes {
		return renderprocess.Result{}, errors.New("unexpected outputs")
	}
	var request deckStageRequest
	if err := json.Unmarshal(input, &request); err != nil {
		return renderprocess.Result{}, err
	}
	return r.result(request)
}

// testPDF is a PDF of pages empty pages, with extra in the first page's
// dictionary.
func testPDF(pages int, extra string) []byte {
	var b strings.Builder
	b.WriteString("%PDF-1.7\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n2 0 obj\n<< /Type /Pages /Count " + strconv.Itoa(pages) + " >>\nendobj\n")
	for page := range pages {
		fmt.Fprintf(&b, "%d 0 obj\n<< /Type /Page /Parent 2 0 R ", page+3)
		if page == 0 {
			b.WriteString(extra)
		}
		b.WriteString(">>\nendobj\n")
	}
	b.WriteString("trailer\n<< /Root 1 0 R >>\n%%EOF\n")
	return []byte(b.String())
}

// TestExportRenderReadsRendererAnswers_Unit checks what the Job makes of
// each renderer answer (REQ-RC-133, REQ-RC-134): a well-formed PDF is kept;
// a refusal names its slide; an answer outside the protocol, a second
// network observation, a page count other than expected or active content
// is render_failed; and a PDF over its bound is export_too_large.
func TestExportRenderReadsRendererAnswers_Unit(t *testing.T) {
	deck := stageDeck()
	deck.Slides[1].Rows = nil
	canonical, err := json.Marshal(deck)
	if err != nil {
		t.Fatal(err)
	}
	input := exportInput{Pages: exportPagesSlides, Document: storedDocument{canonical: canonical, sha256: documentDigest(canonical)}}
	loopback := []renderprocess.NetworkObservation{{Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, Count: 1}}
	answer := func(request deckStageRequest, pdf []byte, mutate func(map[string]any)) (renderprocess.Result, error) {
		sum := sha256.Sum256(pdf)
		result := map[string]any{
			"schema_id": deckStageResultSchemaID, "operation": "deck_pdf", "outcome": "rendered",
			"document_sha256": request.DocumentSHA256, "images_sha256": imagesDigest(nil),
			"page_count": request.ExpectedPages, "pdf_sha256": hex.EncodeToString(sum[:]), "refusal": nil,
		}
		files := map[string][]byte{"deck.pdf": pdf}
		if mutate != nil {
			mutate(result)
		}
		if result["outcome"] == "refused" {
			files = map[string][]byte{}
		}
		protocol, err := json.Marshal(result)
		return renderprocess.Result{Protocol: protocol, Files: files, NetworkObservations: loopback}, err
	}
	render := func(result func(request deckStageRequest) (renderprocess.Result, error)) (storedExport, error) {
		w := &exportWorker{renderer: answeringRuntime{result: result}}
		return w.render(context.Background(), input, deck)
	}

	stored, err := render(func(request deckStageRequest) (renderprocess.Result, error) {
		if request.ExpectedPages != 2 || request.Pages != exportPagesSlides || request.Document != string(canonical) || request.Images == nil {
			return renderprocess.Result{}, fmt.Errorf("request = %+v", request)
		}
		return answer(request, testPDF(2, ""), nil)
	})
	if err != nil || stored.PageCount != 2 || !strings.HasPrefix(string(stored.PDF), "%PDF-1.7") {
		t.Fatalf("rendered = %+v, %v", stored.PageCount, err)
	}

	for name, test := range map[string]struct {
		result func(request deckStageRequest) (renderprocess.Result, error)
		want   map[string]any
	}{
		"refusal": {func(request deckStageRequest) (renderprocess.Result, error) {
			return answer(request, nil, func(result map[string]any) {
				result["outcome"], result["page_count"], result["pdf_sha256"] = "refused", nil, nil
				result["refusal"] = map[string]any{"reason_code": "diagram_unparsable", "slide_id": "first", "block_id": "map", "construct": nil}
			})
		}, map[string]any{"reason_code": "diagram_unparsable", "slide_number": 1, "slide_id": "first", "block_id": "map"}},
		"other page count": {func(request deckStageRequest) (renderprocess.Result, error) {
			return answer(request, testPDF(3, ""), func(result map[string]any) { result["page_count"] = 3 })
		}, map[string]any{"reason_code": "render_failed"}},
		"pages the answer misstates": {func(request deckStageRequest) (renderprocess.Result, error) {
			return answer(request, testPDF(3, ""), nil)
		}, map[string]any{"reason_code": "render_failed"}},
		"active content": {func(request deckStageRequest) (renderprocess.Result, error) {
			return answer(request, testPDF(2, "/AA << /O << /S /JavaScript /JS (x) >> >> "), nil)
		}, map[string]any{"reason_code": "render_failed"}},
		"other PDF digest": {func(request deckStageRequest) (renderprocess.Result, error) {
			return answer(request, testPDF(2, ""), func(result map[string]any) { result["pdf_sha256"] = strings.Repeat("0", 64) })
		}, map[string]any{"reason_code": "render_failed"}},
		"second observation": {func(request deckStageRequest) (renderprocess.Result, error) {
			result, err := answer(request, testPDF(2, ""), nil)
			result.NetworkObservations = append(result.NetworkObservations, loopback...)
			return result, err
		}, map[string]any{"reason_code": "render_failed"}},
		"PDF over its bound": {func(deckStageRequest) (renderprocess.Result, error) {
			return renderprocess.Result{}, fmt.Errorf("deck.pdf: %w", renderprocess.ErrOutputLimit)
		}, map[string]any{"reason_code": "export_too_large"}},
		"renderer failure": {func(deckStageRequest) (renderprocess.Result, error) {
			return renderprocess.Result{}, errors.New("browser exited")
		}, map[string]any{"reason_code": "render_failed"}},
	} {
		_, err := render(test.result)
		var failure *exportFailure
		if !errors.As(err, &failure) || !maps.Equal(failure.details(), test.want) {
			t.Errorf("%s: err = %v, want details %v", name, err, test.want)
		}
	}
}
