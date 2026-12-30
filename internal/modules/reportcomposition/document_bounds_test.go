package reportcomposition

import (
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// TestCompositionDocumentBounds_Unit is RC-FIX-104: every Table 13-A limit a
// saved document holds to saves at its bound, and one past it fails with
// composition_limit_exceeded naming the member that holds the excess and the
// bound (REQ-RC-150). Text bounds count scalar values and the diagram bound
// counts UTF-8 bytes, so the fixtures use multibyte text.
func TestCompositionDocumentBounds_Unit(t *testing.T) {
	const firstBlock = "document.slides[0].rows[0].columns[0].blocks[0]"
	// The bounds are Table 13-A's, transcribed here.
	limits := []struct {
		name  string
		deck  func(n int) Deck
		bound int
		field string
	}{
		{"slides", func(n int) Deck {
			slides := make([]Slide, n)
			for i := range slides {
				slides[i] = boundSlide(fmt.Sprintf("s%d", i))
			}
			return boundDeck(slides...)
		}, 120, "document.slides"},
		{"rows", func(n int) Deck {
			slide := boundSlide("s")
			for len(slide.Rows) < n {
				slide.Rows = append(slide.Rows, boundRow())
			}
			return boundDeck(slide)
		}, 3, "document.slides[0].rows"},
		{"columns", func(n int) Deck {
			// Widths still add up to 12, so only the count is past its bound.
			columns := make([]Column, n)
			for i := range columns {
				columns[i] = Column{Width: 12 / int64(n), Blocks: []Block{}}
			}
			columns[0].Width += 12 % int64(n)
			slide := boundSlide("s")
			slide.Rows[0].Columns = columns
			return boundDeck(slide)
		}, 4, "document.slides[0].rows[0].columns"},
		{"blocks per slide", func(n int) Deck {
			// Counted across the slide's rows and columns.
			slide := boundSlide("s")
			slide.Rows = []Row{boundRow(), boundRow(), boundRow()}
			for i := range n {
				row := &slide.Rows[i%3]
				row.Columns[0].Blocks = append(row.Columns[0].Blocks, boundText(fmt.Sprintf("b%d", i), ""))
			}
			return boundDeck(slide)
		}, 30, "document.slides[0]"},
		{"block step", func(n int) Deck {
			block := boundText("b", "")
			block.Step = int64(n)
			return boundDeck(boundSlide("s", block))
		}, 20, firstBlock + ".step"},
		{"reveal step", func(n int) Deck {
			block := boundDiagram("b", "")
			block.Diagram.Reveals = []Reveal{{Step: 1, Boxes: []string{}, Arrows: []string{}}, {Step: int64(n), Boxes: []string{"A"}, Arrows: []string{}}}
			return boundDeck(boundSlide("s", block))
		}, 20, firstBlock + ".diagram.reveals[1].step"},
		{"diagram mark step", func(n int) Deck {
			block := boundDiagram("b", "")
			block.Diagram.Marks = []Mark{boundMark(0), boundMark(int64(n))}
			return boundDeck(boundSlide("s", block))
		}, 20, firstBlock + ".diagram.marks[1].step"},
		{"image mark step", func(n int) Deck {
			block := boundImage("b")
			block.Image.Marks = []Mark{boundMark(int64(n))}
			return boundDeck(boundSlide("s", block))
		}, 20, firstBlock + ".image.marks[0].step"},
		{"slide title", func(n int) Deck {
			slide := boundSlide("s")
			slide.Title = strings.Repeat("é", n)
			return boundDeck(slide)
		}, 200, "document.slides[0].title"},
		{"notes", func(n int) Deck {
			slide := boundSlide("s")
			slide.Notes = strings.Repeat("\U0001F4DD", n)
			return boundDeck(slide)
		}, 10000, "document.slides[0].notes"},
		{"text characters in one run", func(n int) Deck {
			return boundDeck(boundSlide("s", boundText("b", strings.Repeat("ß", n))))
		}, 5000, firstBlock + ".text.content"},
		{"text characters across every text and marker", func(n int) Deck {
			// A marker, a badge, a code block, a segment and a table cell's
			// text count like a run.
			block := boundText("b", "")
			block.Text.Content = []TextNode{
				List{Kind: TextNodeList, Ordered: true, Items: []ListItem{{Marker: "12.", Content: []InlineItem{
					ColoredItem{Kind: InlineBadge, Text: "ab", Color: "red"},
				}}}},
				CodeBlock{Kind: TextNodeCode, Text: "\U0001F4DD\n"},
				Strip{Kind: TextNodeStrip, Segments: []StripSegment{{Text: "abc", Color: "grey"}}},
				boundTable(1, 1, []InlineItem{Run{Kind: InlinePlain, Text: "é"}, ColoredItem{Kind: InlineSwatch, Text: "ab", Color: "red"}}),
				Paragraph{Kind: TextNodeParagraph, Lines: [][]InlineItem{{Run{Kind: InlinePlain, Text: strings.Repeat("a", n-13)}}}},
			}
			return boundDeck(boundSlide("s", block))
		}, 5000, firstBlock + ".text.content"},
		{"text parts", func(n int) Deck {
			// A list is one part and each of its items another; a paragraph
			// is one part, its line a second and the line's run a third. A
			// table is one, each of its two rows and six cells another, and
			// the one line and its run two more.
			block := boundText("b", "")
			items := make([]ListItem, n-15)
			for i := range items {
				items[i] = ListItem{Content: []InlineItem{}}
			}
			block.Text.Content = []TextNode{
				List{Kind: TextNodeList, Items: items},
				Paragraph{Kind: TextNodeParagraph, Lines: [][]InlineItem{{Run{Kind: InlinePlain, Text: "a"}}}},
				boundTable(2, 3, []InlineItem{Run{Kind: InlinePlain, Text: "a"}}),
			}
			return boundDeck(boundSlide("s", block))
		}, 2000, firstBlock + ".text.content"},
		{"table columns", func(n int) Deck {
			// The second table is past its bound, so its place is named.
			block := boundText("b", "")
			block.Text.Content = []TextNode{boundTable(1, 1, nil), boundTable(40, n, nil)}
			return boundDeck(boundSlide("s", block))
		}, 12, firstBlock + ".text.content[1].widths"},
		{"table rows", func(n int) Deck {
			block := boundText("b", "")
			block.Text.Content = []TextNode{boundTable(n, 12, nil)}
			return boundDeck(boundSlide("s", block))
		}, 40, firstBlock + ".text.content[0].rows"},
		{"diagram text in bytes", func(n int) Deck {
			// 65,536 bytes are 32,768 two-byte scalar values.
			mermaid := strings.Repeat("é", n/2) + strings.Repeat("a", n%2)
			return boundDeck(boundSlide("s", boundDiagram("b", mermaid)))
		}, 64 * 1024, firstBlock + ".diagram.mermaid"},
		{"positions", func(n int) Deck {
			block := boundDiagram("b", "")
			for i := range n {
				block.Diagram.Positions = append(block.Diagram.Positions, Position{Box: fmt.Sprintf("box%04d", i), X: int64(i), Y: -int64(i)})
			}
			return boundDeck(boundSlide("s", block))
		}, 500, firstBlock + ".diagram.positions"},
		{"diagram marks", func(n int) Deck {
			block := boundDiagram("b", "")
			for range n {
				block.Diagram.Marks = append(block.Diagram.Marks, boundMark(0))
			}
			return boundDeck(boundSlide("s", block))
		}, 50, firstBlock + ".diagram.marks"},
		{"image marks", func(n int) Deck {
			block := boundImage("b")
			for range n {
				block.Image.Marks = append(block.Image.Marks, boundMark(0))
			}
			return boundDeck(boundSlide("s", block))
		}, 50, firstBlock + ".image.marks"},
		{"covers", func(n int) Deck {
			block := boundImage("b")
			for i := range n {
				block.Image.Covers = append(block.Image.Covers, Area{X: int64(i), Y: 0, W: 1, H: 1})
			}
			return boundDeck(boundSlide("s", block))
		}, 50, firstBlock + ".image.covers"},
		{"sources", func(n int) Deck {
			block := boundText("b", "")
			for i := range n {
				block.Sources = append(block.Sources, Source{RecordID: fmt.Sprintf("rec-%d", i), Field: "summary", TextSHA256: strings.Repeat("0", 64)})
			}
			return boundDeck(boundSlide("s", block))
		}, 200, firstBlock + ".sources"},
		{"dimmed boxes", func(n int) Deck {
			block := boundDiagram("b", "")
			for i := range n {
				block.Diagram.DimmedBoxes = append(block.Diagram.DimmedBoxes, fmt.Sprintf("box%04d", i))
			}
			return boundDeck(boundSlide("s", block))
		}, 500, firstBlock + ".diagram.dimmed_boxes"},
		{"canonical document", canonicalBoundDeck(t), 4 * 1024 * 1024, ""},
	}
	for _, limit := range limits {
		if _, err := admitted(boundDecoded(t, limit.deck(limit.bound))); err != nil {
			t.Errorf("%s: the bound %d is refused: %v (%#v)", limit.name, limit.bound, err, answerOf(err))
		}
		_, err := admitted(boundDecoded(t, limit.deck(limit.bound+1)))
		rejected := expectRejection(t, limit.name+" one past", err, CodeLimitExceeded, limit.field)
		if rejected == nil {
			continue
		}
		if rejected.limit != limit.bound || rejected.apiError().Details["limit"] != limit.bound {
			t.Errorf("%s: limit = %d, details %v; want %d", limit.name, rejected.limit, rejected.apiError().Details["limit"], limit.bound)
		}
	}

	// A save checks structure before limits (REQ-RC-170): a malformed member
	// after an excess is reported, not the excess.
	deck := boundDeck(boundSlide("s", boundText("b", strings.Repeat("a", maxTextCharacters+1))))
	document := boundDecoded(t, deck).(map[string]any)
	objectAt(t, document, "slides.0")["notes"] = nil
	_, err := admitted(document)
	expectRejection(t, "structure before limits", err, CodeSchemaInvalid, "document.slides[0].notes")
}

// boundTable is a table of empty cells, or with the one line of items in its
// first cell.
func boundTable(rows, columns int, line []InlineItem) Table {
	table := Table{Kind: TextNodeTable, Widths: make([]int64, columns), Rows: make([][]TableCell, rows)}
	for i := range table.Widths {
		table.Widths[i] = 1
	}
	for i := range table.Rows {
		table.Rows[i] = make([]TableCell, columns)
		for j := range table.Rows[i] {
			table.Rows[i][j].Lines = [][]InlineItem{}
		}
	}
	if line != nil {
		table.Rows[0][0].Lines = [][]InlineItem{line}
	}
	return table
}

// canonicalBoundDeck returns a deck of n canonical bytes, for n a little
// either side of 4 MiB: 64 full diagram texts, which with the rest of the
// deck pass 4 MiB, the last one shortened to land on n. Every other limit
// holds.
func canonicalBoundDeck(t *testing.T) func(n int) Deck {
	return func(n int) Deck {
		full := strings.Repeat("a", maxMermaidBytes)
		var blocks []Block
		for i := range maxDocumentBytes / maxMermaidBytes {
			blocks = append(blocks, boundDiagram(fmt.Sprintf("b%d", i), full))
		}
		var slides []Slide
		for start := 0; start < len(blocks); start += maxBlocksPerSlide {
			slides = append(slides, boundSlide(fmt.Sprintf("s%d", start), blocks[start:min(start+maxBlocksPerSlide, len(blocks))]...))
		}
		deck := boundDeck(slides...)
		canonical, err := canonicalDocument(deck)
		if err != nil {
			t.Fatal(err)
		}
		last := &slides[len(slides)-1].Rows[0].Columns[0].Blocks
		mermaid := &(*last)[len(*last)-1].Diagram.Mermaid
		*mermaid = (*mermaid)[:len(*mermaid)-(len(canonical)-n)]
		if canonical, err = canonicalDocument(deck); err != nil || len(canonical) != n {
			t.Fatalf("canonical deck is %d bytes, want %d (%v)", len(canonical), n, err)
		}
		return deck
	}
}

// boundDecoded is a typed deck as a request carries it.
func boundDecoded(t *testing.T, deck Deck) any {
	t.Helper()
	encoded, err := json.Marshal(deck)
	if err != nil {
		t.Fatal(err)
	}
	value, err := canonicaljson.DecodeStrict(encoded)
	if err != nil {
		t.Fatal(err)
	}
	return value
}

func boundDeck(slides ...Slide) Deck {
	return Deck{SchemaID: DocumentSchemaID, Slides: append([]Slide{}, slides...)}
}

// boundSlide is a slide of one row whose one column holds the blocks.
func boundSlide(id string, blocks ...Block) Slide {
	row := boundRow()
	row.Columns[0].Blocks = append(row.Columns[0].Blocks, blocks...)
	return Slide{SlideID: id, Rows: []Row{row}}
}

func boundRow() Row {
	return Row{Columns: []Column{{Width: 12, Blocks: []Block{}}}}
}

// boundText is a text block of one line of text, or of no text.
func boundText(id string, line string) Block {
	content := []TextNode{}
	if line != "" {
		content = append(content, Paragraph{Kind: TextNodeParagraph, Lines: [][]InlineItem{{Run{Kind: InlinePlain, Text: line}}}})
	}
	return Block{BlockID: id, Kind: BlockKindText, Sources: []Source{}, Text: &TextBody{Content: content, Size: "normal"}}
}

func boundDiagram(id string, mermaid string) Block {
	return Block{BlockID: id, Kind: BlockKindDiagram, Sources: []Source{}, Diagram: &DiagramBody{
		Mermaid: mermaid, Positions: []Position{}, Reveals: []Reveal{}, DimmedBoxes: []string{}, Marks: []Mark{},
	}}
}

func boundImage(id string) Block {
	return Block{BlockID: id, Kind: BlockKindImage, Sources: []Source{}, Image: &ImageBody{
		EvidenceRecordID: "evidence-1", FileSHA256: strings.Repeat("0", 64), Covers: []Area{}, Marks: []Mark{},
	}}
}

func boundMark(step int64) Mark {
	return Mark{Kind: MarkKindBox, Step: step, Color: "red", W: 1, H: 1}
}
