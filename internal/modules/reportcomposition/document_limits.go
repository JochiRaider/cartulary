package reportcomposition

// The limits of Table 13-A that a saved document holds to. The export limits
// of the same table bound an export, not a save.
const (
	maxSlides         = 120
	maxRowsPerSlide   = 3
	maxColumnsPerRow  = 4
	maxBlocksPerSlide = 30
	maxStep           = 20
	maxSlideTitle     = 200   // scalar values
	maxNotes          = 10000 // scalar values
	maxTextCharacters = 5000  // scalar values of a text block's text and markers
	maxTextParts      = 2000  // text nodes, lines, list items, segments, table rows and cells, and inline items
	maxItemText       = 200   // scalar values of a badge, a swatch or a strip segment
	maxListMarker     = 16    // scalar values
	maxTableRows      = 40
	maxTableColumns   = 12
	maxMermaidBytes   = 64 * 1024
	maxPositions      = 500
	maxMarks          = 50
	maxCovers         = 50
	maxSources        = 200
	maxDimmedBoxes    = 500
	maxDocumentBytes  = 4 * 1024 * 1024 // canonical bytes
)

// maxDeckTitle bounds a deck's title in scalar values (REQ-RC-022a). It is a
// rule of the resource, not a Table 13-A limit.
const maxDeckTitle = 200

// checkLimits checks a structurally valid deck against Table 13-A in
// document order and returns the first limit it exceeds, naming the member
// that holds the excess (REQ-RC-150). The canonical document bound is the
// caller's, which holds the canonical bytes.
func checkLimits(deck Deck, path string) *rejection {
	slidesPath := path + ".slides"
	if len(deck.Slides) > maxSlides {
		return limitRejection(slidesPath, maxSlides)
	}
	for slideIndex, slide := range deck.Slides {
		slidePath := indexPath(slidesPath, slideIndex)
		if scalarCount(slide.Title) > maxSlideTitle {
			return limitRejection(slidePath+".title", maxSlideTitle)
		}
		if scalarCount(slide.Notes) > maxNotes {
			return limitRejection(slidePath+".notes", maxNotes)
		}
		if len(slide.Rows) > maxRowsPerSlide {
			return limitRejection(slidePath+".rows", maxRowsPerSlide)
		}
		blocks := 0
		for _, row := range slide.Rows {
			for _, column := range row.Columns {
				blocks += len(column.Blocks)
			}
		}
		// A slide's blocks are counted across its rows and columns, so the
		// slide holds the excess.
		if blocks > maxBlocksPerSlide {
			return limitRejection(slidePath, maxBlocksPerSlide)
		}
		for rowIndex, row := range slide.Rows {
			rowPath := indexPath(slidePath+".rows", rowIndex)
			if len(row.Columns) > maxColumnsPerRow {
				return limitRejection(rowPath+".columns", maxColumnsPerRow)
			}
			for columnIndex, column := range row.Columns {
				columnPath := indexPath(rowPath+".columns", columnIndex)
				for blockIndex, block := range column.Blocks {
					if rejected := blockLimits(block, indexPath(columnPath+".blocks", blockIndex)); rejected != nil {
						return rejected
					}
				}
			}
		}
	}
	return nil
}

func blockLimits(block Block, path string) *rejection {
	if block.Step > maxStep {
		return limitRejection(path+".step", maxStep)
	}
	if len(block.Sources) > maxSources {
		return limitRejection(path+".sources", maxSources)
	}
	switch {
	case block.Text != nil:
		var count textCount
		for _, node := range block.Text.Content {
			node.size(&count)
		}
		if count.characters > maxTextCharacters {
			return limitRejection(path+".text.content", maxTextCharacters)
		}
		if count.parts > maxTextParts {
			return limitRejection(path+".text.content", maxTextParts)
		}
		for index, node := range block.Text.Content {
			table, isTable := node.(Table)
			if !isTable {
				continue
			}
			nodePath := indexPath(path+".text.content", index)
			if len(table.Widths) > maxTableColumns {
				return limitRejection(nodePath+".widths", maxTableColumns)
			}
			if len(table.Rows) > maxTableRows {
				return limitRejection(nodePath+".rows", maxTableRows)
			}
		}
	case block.Diagram != nil:
		diagramPath := path + ".diagram"
		if len(block.Diagram.Mermaid) > maxMermaidBytes {
			return limitRejection(diagramPath+".mermaid", maxMermaidBytes)
		}
		if len(block.Diagram.Positions) > maxPositions {
			return limitRejection(diagramPath+".positions", maxPositions)
		}
		if len(block.Diagram.DimmedBoxes) > maxDimmedBoxes {
			return limitRejection(diagramPath+".dimmed_boxes", maxDimmedBoxes)
		}
		for index, reveal := range block.Diagram.Reveals {
			if reveal.Step > maxStep {
				return limitRejection(indexPath(diagramPath+".reveals", index)+".step", maxStep)
			}
		}
		return markLimits(block.Diagram.Marks, diagramPath+".marks")
	case block.Image != nil:
		imagePath := path + ".image"
		if len(block.Image.Covers) > maxCovers {
			return limitRejection(imagePath+".covers", maxCovers)
		}
		return markLimits(block.Image.Marks, imagePath+".marks")
	}
	return nil
}

func markLimits(marks []Mark, path string) *rejection {
	if len(marks) > maxMarks {
		return limitRejection(path, maxMarks)
	}
	for index, m := range marks {
		if m.Step > maxStep {
			return limitRejection(indexPath(path, index)+".step", maxStep)
		}
	}
	return nil
}

// textCount is what Table 13-A counts in a text block.
type textCount struct {
	characters int
	parts      int
}

func (count *textCount) inline(items []InlineItem) {
	count.parts += len(items)
	for _, item := range items {
		count.characters += item.characters()
	}
}

func (count *textCount) lines(lines [][]InlineItem) {
	count.parts += len(lines)
	for _, line := range lines {
		count.inline(line)
	}
}

func (node Paragraph) size(count *textCount) {
	count.parts++
	count.lines(node.Lines)
}

func (node CodeBlock) size(count *textCount) {
	count.parts++
	count.characters += scalarCount(node.Text)
}

func (node List) size(count *textCount) {
	count.parts += 1 + len(node.Items)
	for _, item := range node.Items {
		count.characters += scalarCount(item.Marker)
		count.inline(item.Content)
	}
}

func (node Strip) size(count *textCount) {
	count.parts += 1 + len(node.Segments)
	for _, segment := range node.Segments {
		count.characters += scalarCount(segment.Text)
	}
}

func (node Table) size(count *textCount) {
	count.parts += 1 + len(node.Rows)
	for _, row := range node.Rows {
		count.parts += len(row)
		for _, cell := range row {
			count.lines(cell.Lines)
		}
	}
}

func (item Run) characters() int         { return scalarCount(item.Text) }
func (item ColoredItem) characters() int { return scalarCount(item.Text) }
