package reportcomposition

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// TestCompositionExportInstalledSandbox_Integration is Phase 5's installed
// sandbox exit (REQ-RC-132, REQ-RC-133): the export Job's own drawing path,
// run in the renderer installation under the native sandbox, exports each
// shared deck in both page modes with the expected pages, a PDF that passes
// the export's safety check, and the same bytes on a second run; and a broken
// diagram on slide 7 fails the export naming slide 7 and its block.
func TestCompositionExportInstalledSandbox_Integration(t *testing.T) {
	//cartulary:reads packages/report-renderer packages/slide-kit tools/report-renderer pnpm-lock.yaml package.json
	installation, err := renderprocess.OpenInstallation(checkout.Path(t, "build/report-renderer"))
	if err != nil {
		t.Fatalf("required build-report-renderer installation: %v", err)
	}
	runtime := installation.Runtime(t.TempDir(), 32125)

	for _, shared := range readSharedDecks(t) {
		document := mustAdmitDocument(t, string(shared.file))
		deck, err := decodeStoredDeck(document)
		if err != nil {
			t.Fatal(err)
		}
		images := sandboxImages(t, deck)
		for _, pages := range []string{exportPagesSlides, exportPagesSteps} {
			t.Run(strings.TrimSuffix(shared.name, ".v3.json")+"/"+pages, func(t *testing.T) {
				first, err := renderDeck(t.Context(), runtime, document, deck, pages, images)
				if err != nil {
					t.Fatalf("export: %v", err)
				}
				if first.PageCount != expectedPages(deck, pages) {
					t.Fatalf("pages = %d, want %d", first.PageCount, expectedPages(deck, pages))
				}
				if pages == exportPagesSteps && shared.name != "text-only.v3.json" {
					return
				}
				second, err := renderDeck(t.Context(), runtime, document, deck, pages, images)
				if err != nil {
					t.Fatalf("second export: %v", err)
				}
				if !bytes.Equal(first.PDF, second.PDF) {
					t.Fatal("two exports of one document and mode differ")
				}
			})
		}
	}

	t.Run("broken diagram on slide 7", func(t *testing.T) {
		document := mustAdmitDocument(t, sevenSlideDeck(`flowchart LR\n  A --> B\n  click A href \"https://example.test\"`))
		deck, err := decodeStoredDeck(document)
		if err != nil {
			t.Fatal(err)
		}
		_, err = renderDeck(t.Context(), runtime, document, deck, exportPagesSlides, nil)
		var failure *exportFailure
		if !errors.As(err, &failure) {
			t.Fatalf("export of a deck with a link on slide 7 = %v, want a failure", err)
		}
		if want := map[string]any{"reason_code": "diagram_construct_refused", "slide_number": 7, "slide_id": "slide7", "block_id": "flow7", "construct": "href"}; !maps.Equal(failure.details(), want) {
			t.Fatalf("failure = %#v, want %#v", failure.details(), want)
		}
	})
	if err := installation.Verify(); err != nil {
		t.Fatal("the renderer changed its installation")
	}
}

// sevenSlideDeck is a deck of seven text slides whose seventh also holds the
// diagram flow7 with the given Mermaid text, JSON-escaped.
func sevenSlideDeck(mermaid string) string {
	slides := make([]string, 0, 7)
	for number := 1; number <= 7; number++ {
		blocks := fmt.Sprintf(`{"block_id":"words%d","kind":"text","height":null,"step":0,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":"Slide %d"}]]}],"size":"normal"}}`, number, number)
		if number == 7 {
			blocks += `,{"block_id":"flow7","kind":"diagram","height":1,"step":0,"dimmed":false,"sources":[],"text":null,"image":null,"diagram":{"mermaid":"` + mermaid + `","dimmed_boxes":[],"positions":[],"reveals":[],"marks":[]}}`
		}
		slides = append(slides, fmt.Sprintf(`{"slide_id":"slide%d","title":"Slide %d","notes":"Not printed.","rows":[{"height":null,"columns":[{"width":12,"blocks":[%s]}]}]}`, number, number, blocks))
	}
	return `{"schema_id":"cartulary.report_composition.v3","slides":[` + strings.Join(slides, ",") + `]}`
}

// sandboxImages stands in for REQ-RC-124's pixels: one deterministic PNG per
// image block, sized by its crop when it has one.
func sandboxImages(t *testing.T, deck Deck) []deckStageImage {
	t.Helper()
	var images []deckStageImage
	for _, slide := range deck.Slides {
		for _, row := range slide.Rows {
			for _, column := range row.Columns {
				for _, block := range column.Blocks {
					if block.Kind != BlockKindImage {
						continue
					}
					width, height := 800, 450
					if crop := block.Image.Crop; crop != nil {
						width, height = int(crop.W), int(crop.H)
					}
					picture := image.NewNRGBA(image.Rect(0, 0, width, height))
					for y := range height {
						for x := range width {
							picture.Set(x, y, color.NRGBA{R: uint8(x * 255 / width), G: uint8(y * 255 / height), B: 160, A: 255})
						}
					}
					var encoded bytes.Buffer
					if err := png.Encode(&encoded, picture); err != nil {
						t.Fatal(err)
					}
					images = append(images, stageImage(block.BlockID, encoded.Bytes()))
				}
			}
		}
	}
	slices.SortFunc(images, func(a, b deckStageImage) int { return strings.Compare(a.BlockID, b.BlockID) })
	return images
}
