package reportcomposition

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strconv"

	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
)

// The deck stage protocol between the export Job and the installed renderer:
// one request on standard input, one result on standard output, and the PDF
// as the optional output file (BW-5.4).
const (
	deckStageRequestSchemaID = "cartulary.report_composition_deck_stage_request.v1"
	deckStageResultSchemaID  = "cartulary.report_composition_deck_stage_result.v1"
	deckStageImagesSchemaID  = "cartulary.report_composition_deck_stage_images.v1"
	deckStageOperation       = "deck_pdf"
	deckStageOutput          = "deck.pdf"

	// REQ-RC-133's bounds.
	maxExportImages     = 250
	maxExportImageBytes = 100 << 20
	maxExportPDFBytes   = 262144000
	// maxDeckStageRequestBytes bounds the request: a 4 MiB document as JSON
	// text, and the images' bytes in base64.
	maxDeckStageRequestBytes = 256 << 20
)

// DeckRenderRuntime is the narrow rendering port of REQ-RC-076a: the
// installed renderer under the render sandbox, which Reporting also uses.
type DeckRenderRuntime interface {
	Run(context.Context, []byte, []renderprocess.Output) (renderprocess.Result, error)
}

type deckStageImage struct {
	BlockID string `json:"block_id"`
	Bytes   []byte `json:"bytes"`
	SHA256  string `json:"sha256"`
}

type deckStageRequest struct {
	Document       string           `json:"document"`
	DocumentSHA256 string           `json:"document_sha256"`
	ExpectedPages  int              `json:"expected_pages"`
	Images         []deckStageImage `json:"images"`
	Operation      string           `json:"operation"`
	Pages          string           `json:"pages"`
	SchemaID       string           `json:"schema_id"`
}

type deckStageRefusal struct {
	BlockID    *string `json:"block_id"`
	Construct  *string `json:"construct"`
	ReasonCode string  `json:"reason_code"`
	SlideID    *string `json:"slide_id"`
}

type deckStageResult struct {
	DocumentSHA256 string            `json:"document_sha256"`
	ImagesSHA256   string            `json:"images_sha256"`
	Operation      string            `json:"operation"`
	Outcome        string            `json:"outcome"`
	PageCount      *int              `json:"page_count"`
	PDFSHA256      *string           `json:"pdf_sha256"`
	Refusal        *deckStageRefusal `json:"refusal"`
	SchemaID       string            `json:"schema_id"`
}

// rendererRefusals are the Table 11-B reasons the renderer may give. Every
// one but export_too_large names the diagram block at fault.
var rendererRefusals = []string{
	"diagram_unparsable", "diagram_layout_failed", "diagram_type_unsupported", "diagram_construct_refused",
	"diagram_conversion_refused", "export_too_large",
}

// diagramConstructs are the Table 9-A construct names a
// diagram_construct_refused refusal carries, and no other value.
var diagramConstructs = []string{
	"directive", "front_matter", "click", "href", "call", "link", "links", "img", "icon", "url",
	"excludes", "flowchart_boxes", "flowchart_arrows", "sequence_participants", "sequence_messages",
	"gantt_tasks", "timeline_events", "state_states", "xychart_values", "pie_slices",
	"quadrant_points", "sankey_links", "fishbone_causes",
}

// errDeckStageProtocol is a renderer answer that breaks the protocol; the
// export fails with render_failed.
var errDeckStageProtocol = errors.New("reportcomposition: deck stage result breaks the protocol")

// imagesDigest is the images_sha256 both sides compute: SHA-256 over the
// schema name and a NUL, then each image's block_id and bytes, each as its
// decimal byte length, a colon and the bytes.
func imagesDigest(images []deckStageImage) string {
	digest := sha256.New()
	digest.Write([]byte(deckStageImagesSchemaID + "\x00"))
	for _, image := range images {
		digest.Write([]byte(strconv.Itoa(len(image.BlockID)) + ":" + image.BlockID))
		digest.Write([]byte(strconv.Itoa(len(image.Bytes)) + ":"))
		digest.Write(image.Bytes)
	}
	return hex.EncodeToString(digest.Sum(nil))
}

// newDeckStageRequest is the request for a frozen document whose images are
// made: one entry per image block, sorted by block_id.
func newDeckStageRequest(document storedDocument, pages string, expectedPages int, images []deckStageImage) ([]byte, error) {
	// A deck without images sends an empty array, never null.
	sorted := append([]deckStageImage{}, images...)
	slices.SortFunc(sorted, func(a, b deckStageImage) int { return bytes.Compare([]byte(a.BlockID), []byte(b.BlockID)) })
	encoded, err := json.Marshal(deckStageRequest{
		Document:       string(document.canonical),
		DocumentSHA256: document.sha256,
		ExpectedPages:  expectedPages,
		Images:         sorted,
		Operation:      deckStageOperation,
		Pages:          pages,
		SchemaID:       deckStageRequestSchemaID,
	})
	if err != nil {
		return nil, err
	}
	if len(encoded) > maxDeckStageRequestBytes {
		return nil, errExportTooLarge
	}
	return encoded, nil
}

// decodeDeckStageResult reads the renderer's answer: a closed object whose
// echoes match the request, and whose outcome agrees with the output file.
func decodeDeckStageResult(protocol []byte, document storedDocument, images []deckStageImage, pdfPresent bool) (deckStageResult, error) {
	var members map[string]json.RawMessage
	if err := json.Unmarshal(protocol, &members); err != nil || !exactMembers(members, "document_sha256", "images_sha256", "operation", "outcome", "page_count", "pdf_sha256", "refusal", "schema_id") {
		return deckStageResult{}, errDeckStageProtocol
	}
	decoder := json.NewDecoder(bytes.NewReader(protocol))
	decoder.DisallowUnknownFields()
	var result deckStageResult
	if err := decoder.Decode(&result); err != nil {
		return deckStageResult{}, errDeckStageProtocol
	}
	sorted := slices.Clone(images)
	slices.SortFunc(sorted, func(a, b deckStageImage) int { return bytes.Compare([]byte(a.BlockID), []byte(b.BlockID)) })
	if result.SchemaID != deckStageResultSchemaID || result.Operation != deckStageOperation ||
		result.DocumentSHA256 != document.sha256 || result.ImagesSHA256 != imagesDigest(sorted) {
		return deckStageResult{}, errDeckStageProtocol
	}
	switch result.Outcome {
	case "rendered":
		if !pdfPresent || result.Refusal != nil || result.PageCount == nil || result.PDFSHA256 == nil {
			return deckStageResult{}, errDeckStageProtocol
		}
	case "refused":
		if pdfPresent || result.Refusal == nil || result.PageCount != nil || result.PDFSHA256 != nil {
			return deckStageResult{}, errDeckStageProtocol
		}
		var refusal map[string]json.RawMessage
		if err := json.Unmarshal(members["refusal"], &refusal); err != nil || !exactMembers(refusal, "block_id", "construct", "reason_code", "slide_id") {
			return deckStageResult{}, errDeckStageProtocol
		}
		if !wellFormedRefusal(*result.Refusal) {
			return deckStageResult{}, errDeckStageProtocol
		}
	default:
		return deckStageResult{}, errDeckStageProtocol
	}
	return result, nil
}

// wellFormedRefusal holds for export_too_large naming nothing, and for a
// diagram reason naming a slide and a block, with a Table 9-A construct
// exactly when the reason is diagram_construct_refused.
func wellFormedRefusal(refusal deckStageRefusal) bool {
	if !slices.Contains(rendererRefusals, refusal.ReasonCode) {
		return false
	}
	if refusal.ReasonCode == "export_too_large" {
		return refusal.SlideID == nil && refusal.BlockID == nil && refusal.Construct == nil
	}
	if refusal.SlideID == nil || refusal.BlockID == nil {
		return false
	}
	if refusal.ReasonCode != "diagram_construct_refused" {
		return refusal.Construct == nil
	}
	return refusal.Construct != nil && slices.Contains(diagramConstructs, *refusal.Construct)
}

func exactMembers(members map[string]json.RawMessage, names ...string) bool {
	if len(members) != len(names) {
		return false
	}
	for _, name := range names {
		if _, present := members[name]; !present {
			return false
		}
	}
	return true
}

// refusalFailure turns a well-formed renderer refusal into the export's
// failure. A refusal that names a slide must name one of the deck, and its
// block a diagram of that slide; the slide number is counted here, from the
// document.
func refusalFailure(deck Deck, refusal deckStageRefusal) (exportFailure, error) {
	failure := exportFailure{ReasonCode: refusal.ReasonCode, Construct: refusal.Construct}
	if refusal.SlideID == nil && refusal.BlockID == nil {
		return failure, nil
	}
	if refusal.SlideID == nil || refusal.BlockID == nil {
		return exportFailure{}, errDeckStageProtocol
	}
	index := slices.IndexFunc(deck.Slides, func(slide Slide) bool { return slide.SlideID == *refusal.SlideID })
	if index < 0 || !slideHasDiagram(deck.Slides[index], *refusal.BlockID) {
		return exportFailure{}, errDeckStageProtocol
	}
	failure.at(index, deck.Slides[index], *refusal.BlockID)
	return failure, nil
}

func slideHasDiagram(slide Slide, blockID string) bool {
	for _, row := range slide.Rows {
		for _, column := range row.Columns {
			for _, block := range column.Blocks {
				if block.BlockID == blockID {
					return block.Kind == BlockKindDiagram
				}
			}
		}
	}
	return false
}

// expectedPages is REQ-RC-133's page count: one page per slide, or per step
// of each slide, where a slide's steps are its highest step plus one
// (REQ-RC-104).
func expectedPages(deck Deck, pages string) int {
	if pages != exportPagesSteps {
		return len(deck.Slides)
	}
	total := 0
	for _, slide := range deck.Slides {
		total += slideSteps(slide)
	}
	return total
}

func slideSteps(slide Slide) int {
	var highest int64
	note := func(step int64) { highest = max(highest, step) }
	for _, row := range slide.Rows {
		for _, column := range row.Columns {
			for _, block := range column.Blocks {
				note(block.Step)
				if block.Diagram != nil {
					for _, mark := range block.Diagram.Marks {
						note(mark.Step)
					}
					for _, reveal := range block.Diagram.Reveals {
						note(reveal.Step)
					}
				}
				if block.Image != nil {
					for _, mark := range block.Image.Marks {
						note(mark.Step)
					}
				}
			}
		}
	}
	return int(highest) + 1
}

// stageImage is one made image as the request carries it.
func stageImage(blockID string, png []byte) deckStageImage {
	sum := sha256.Sum256(png)
	return deckStageImage{BlockID: blockID, Bytes: png, SHA256: hex.EncodeToString(sum[:])}
}
