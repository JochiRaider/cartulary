package reportcomposition

import (
	"maps"
	"slices"
	"strconv"
)

// decodeDeck reads a decoded deck document into its typed form, checking the
// structure of §7 (REQ-RC-037, REQ-RC-038) and nothing else: no limit of §13,
// no diagram text and no evidence. It walks the document in order, each
// object's unknown members first and then its members in table order, and
// returns the first failure with the member path at which it found it
// (REQ-RC-170). path is the document's own path in the request.
func decodeDeck(value any, path string) (Deck, *rejection) {
	walk := deckWalk{slideIDs: map[string]bool{}, blockIDs: map[string]bool{}}
	return walk.deck(value, path)
}

// deckWalk holds what the walk has seen so far: the slide and block IDs,
// each of which must be unique in the document.
type deckWalk struct {
	slideIDs map[string]bool
	blockIDs map[string]bool
}

func (w *deckWalk) deck(value any, path string) (Deck, *rejection) {
	object, rejected := readObject(value, path, "schema_id", "slides")
	if rejected != nil {
		return Deck{}, rejected
	}
	schemaID, rejected := object.string("schema_id", func(value string) bool { return value == DocumentSchemaID })
	if rejected != nil {
		return Deck{}, rejected
	}
	items, rejected := object.array("slides")
	if rejected != nil {
		return Deck{}, rejected
	}
	deck := Deck{SchemaID: schemaID, Slides: make([]Slide, 0, len(items))}
	for index, item := range items {
		slide, rejected := w.slide(item, indexPath(object.field("slides"), index))
		if rejected != nil {
			return Deck{}, rejected
		}
		deck.Slides = append(deck.Slides, slide)
	}
	return deck, nil
}

func (w *deckWalk) slide(value any, path string) (Slide, *rejection) {
	object, rejected := readObject(value, path, "slide_id", "title", "notes", "rows")
	if rejected != nil {
		return Slide{}, rejected
	}
	var slide Slide
	if slide.SlideID, rejected = object.string("slide_id", validLocalID); rejected != nil {
		return Slide{}, rejected
	}
	if w.slideIDs[slide.SlideID] {
		return Slide{}, duplicateRejection(object.field("slide_id"))
	}
	w.slideIDs[slide.SlideID] = true
	if slide.Title, rejected = object.string("title", validLineText); rejected != nil {
		return Slide{}, rejected
	}
	if slide.Notes, rejected = object.string("notes", validBlockText); rejected != nil {
		return Slide{}, rejected
	}
	items, rejected := object.nonEmptyArray("rows")
	if rejected != nil {
		return Slide{}, rejected
	}
	slide.Rows = make([]Row, 0, len(items))
	for index, item := range items {
		row, rejected := w.row(item, indexPath(object.field("rows"), index))
		if rejected != nil {
			return Slide{}, rejected
		}
		slide.Rows = append(slide.Rows, row)
	}
	return slide, nil
}

func (w *deckWalk) row(value any, path string) (Row, *rejection) {
	object, rejected := readObject(value, path, "height", "columns")
	if rejected != nil {
		return Row{}, rejected
	}
	var row Row
	if row.Height, rejected = object.share("height"); rejected != nil {
		return Row{}, rejected
	}
	items, rejected := object.nonEmptyArray("columns")
	if rejected != nil {
		return Row{}, rejected
	}
	row.Columns = make([]Column, 0, len(items))
	var widths int64
	for index, item := range items {
		column, rejected := w.column(item, indexPath(object.field("columns"), index))
		if rejected != nil {
			return Row{}, rejected
		}
		widths += column.Width
		row.Columns = append(row.Columns, column)
	}
	// Table 7-C: the widths of a row's columns add up to 12.
	if widths != 12 {
		return Row{}, schemaRejection(object.field("columns"))
	}
	return row, nil
}

func (w *deckWalk) column(value any, path string) (Column, *rejection) {
	object, rejected := readObject(value, path, "width", "blocks")
	if rejected != nil {
		return Column{}, rejected
	}
	var column Column
	if column.Width, rejected = object.integer("width", 1, 12); rejected != nil {
		return Column{}, rejected
	}
	items, rejected := object.array("blocks")
	if rejected != nil {
		return Column{}, rejected
	}
	column.Blocks = make([]Block, 0, len(items))
	for index, item := range items {
		block, rejected := w.block(item, indexPath(object.field("blocks"), index))
		if rejected != nil {
			return Column{}, rejected
		}
		column.Blocks = append(column.Blocks, block)
	}
	return column, nil
}

func (w *deckWalk) block(value any, path string) (Block, *rejection) {
	object, rejected := readObject(value, path, "block_id", "kind", "height", "step", "dimmed", "sources", "text", "diagram", "image")
	if rejected != nil {
		return Block{}, rejected
	}
	var block Block
	if block.BlockID, rejected = object.string("block_id", validLocalID); rejected != nil {
		return Block{}, rejected
	}
	if w.blockIDs[block.BlockID] {
		return Block{}, duplicateRejection(object.field("block_id"))
	}
	w.blockIDs[block.BlockID] = true
	if block.Kind, rejected = object.token("kind", blockKinds); rejected != nil {
		return Block{}, rejected
	}
	if block.Height, rejected = object.share("height"); rejected != nil {
		return Block{}, rejected
	}
	// The step's upper bound is a §13 limit; a negative step is malformed.
	if block.Step, rejected = object.integer("step", 0, maxFiniteInteger); rejected != nil {
		return Block{}, rejected
	}
	if block.Dimmed, rejected = object.boolean("dimmed"); rejected != nil {
		return Block{}, rejected
	}
	items, rejected := object.array("sources")
	if rejected != nil {
		return Block{}, rejected
	}
	block.Sources = make([]Source, 0, len(items))
	for index, item := range items {
		source, rejected := sourceEntry(item, indexPath(object.field("sources"), index))
		if rejected != nil {
			return Block{}, rejected
		}
		block.Sources = append(block.Sources, source)
	}
	// Each body is non-null exactly when the block's kind names it.
	text, rejected := object.body("text", block.Kind == BlockKindText)
	if rejected != nil {
		return Block{}, rejected
	}
	if text != nil {
		body, rejected := textBody(text, object.field("text"))
		if rejected != nil {
			return Block{}, rejected
		}
		block.Text = &body
	}
	diagram, rejected := object.body("diagram", block.Kind == BlockKindDiagram)
	if rejected != nil {
		return Block{}, rejected
	}
	if diagram != nil {
		body, rejected := diagramBody(diagram, object.field("diagram"))
		if rejected != nil {
			return Block{}, rejected
		}
		block.Diagram = &body
	}
	image, rejected := object.body("image", block.Kind == BlockKindImage)
	if rejected != nil {
		return Block{}, rejected
	}
	if image != nil {
		body, rejected := imageBody(image, object.field("image"))
		if rejected != nil {
			return Block{}, rejected
		}
		block.Image = &body
	}
	return block, nil
}

func textBody(value any, path string) (TextBody, *rejection) {
	object, rejected := readObject(value, path, "content", "size")
	if rejected != nil {
		return TextBody{}, rejected
	}
	var body TextBody
	nodes, rejected := object.array("content")
	if rejected != nil {
		return TextBody{}, rejected
	}
	body.Content = make([]TextNode, 0, len(nodes))
	for index, item := range nodes {
		node, rejected := textNode(item, indexPath(object.field("content"), index))
		if rejected != nil {
			return TextBody{}, rejected
		}
		body.Content = append(body.Content, node)
	}
	if body.Size, rejected = object.token("size", textSizes); rejected != nil {
		return TextBody{}, rejected
	}
	return body, nil
}

// kindOf reads the kind of an object whose kind names its table. It is read
// first, because it decides which members the object holds.
func kindOf(value any, path string, kinds ...[]string) (string, *rejection) {
	members, isObject := value.(map[string]any)
	if !isObject {
		return "", schemaRejection(path)
	}
	kind, isString := members["kind"].(string)
	if isString {
		for _, set := range kinds {
			if slices.Contains(set, kind) {
				return kind, nil
			}
		}
	}
	return "", schemaRejection(objectReader{path: path}.field("kind"))
}

// textNode is one of Tables 7-F1a, 7-F1b, 7-F1c, 7-F1e and 7-F1i.
func textNode(value any, path string) (TextNode, *rejection) {
	kind, rejected := kindOf(value, path, textNodes)
	if rejected != nil {
		return nil, rejected
	}
	switch kind {
	case TextNodeParagraph:
		return paragraph(value, path)
	case TextNodeCode:
		object, rejected := readObject(value, path, "kind", "text", "language")
		if rejected != nil {
			return nil, rejected
		}
		text, rejected := object.string("text", validBlockText)
		if rejected != nil {
			return nil, rejected
		}
		block := CodeBlock{Kind: kind, Text: text}
		if _, isNull := object.nullable("language"); !isNull {
			language, rejected := object.token("language", codeLanguages)
			if rejected != nil {
				return nil, rejected
			}
			block.Language = &language
		}
		return block, nil
	case TextNodeList:
		return list(value, path)
	case TextNodeTable:
		return table(value, path)
	default:
		return strip(value, path)
	}
}

func paragraph(value any, path string) (TextNode, *rejection) {
	object, rejected := readObject(value, path, "kind", "lines")
	if rejected != nil {
		return nil, rejected
	}
	lines, rejected := object.nonEmptyArray("lines")
	if rejected != nil {
		return nil, rejected
	}
	node := Paragraph{Kind: TextNodeParagraph}
	if node.Lines, rejected = textLines(lines, object.field("lines")); rejected != nil {
		return nil, rejected
	}
	return node, nil
}

// textLines reads the lines of a paragraph or a table cell, each of one or
// more inline items.
func textLines(values []any, path string) ([][]InlineItem, *rejection) {
	lines := make([][]InlineItem, 0, len(values))
	for index, value := range values {
		linePath := indexPath(path, index)
		items, isArray := value.([]any)
		if !isArray || len(items) == 0 {
			return nil, schemaRejection(linePath)
		}
		line, rejected := inlineItems(items, linePath)
		if rejected != nil {
			return nil, rejected
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func list(value any, path string) (TextNode, *rejection) {
	object, rejected := readObject(value, path, "kind", "ordered", "items")
	if rejected != nil {
		return nil, rejected
	}
	node := List{Kind: TextNodeList}
	if node.Ordered, rejected = object.boolean("ordered"); rejected != nil {
		return nil, rejected
	}
	items, rejected := object.nonEmptyArray("items")
	if rejected != nil {
		return nil, rejected
	}
	node.Items = make([]ListItem, 0, len(items))
	// A numbered item is drawn with its marker; a bulleted one has none.
	validMarker := func(marker string) bool { return marker == "" }
	if node.Ordered {
		validMarker = func(marker string) bool {
			return validInlineText(marker) && scalarCount(marker) <= maxListMarker
		}
	}
	for index, item := range items {
		entry, rejected := readObject(item, indexPath(object.field("items"), index), "marker", "content")
		if rejected != nil {
			return nil, rejected
		}
		var listItem ListItem
		if listItem.Marker, rejected = entry.string("marker", validMarker); rejected != nil {
			return nil, rejected
		}
		content, rejected := entry.array("content")
		if rejected != nil {
			return nil, rejected
		}
		if listItem.Content, rejected = inlineItems(content, entry.field("content")); rejected != nil {
			return nil, rejected
		}
		node.Items = append(node.Items, listItem)
	}
	return node, nil
}

func strip(value any, path string) (TextNode, *rejection) {
	object, rejected := readObject(value, path, "kind", "segments")
	if rejected != nil {
		return nil, rejected
	}
	segments, rejected := object.nonEmptyArray("segments")
	if rejected != nil {
		return nil, rejected
	}
	node := Strip{Kind: TextNodeStrip, Segments: make([]StripSegment, 0, len(segments))}
	for index, item := range segments {
		entry, rejected := readObject(item, indexPath(object.field("segments"), index), "text", "color")
		if rejected != nil {
			return nil, rejected
		}
		var segment StripSegment
		if segment.Text, rejected = entry.string("text", validItemText); rejected != nil {
			return nil, rejected
		}
		if segment.Color, rejected = entry.token("color", colors); rejected != nil {
			return nil, rejected
		}
		node.Segments = append(node.Segments, segment)
	}
	return node, nil
}

func table(value any, path string) (TextNode, *rejection) {
	object, rejected := readObject(value, path, "kind", "header", "widths", "rows")
	if rejected != nil {
		return nil, rejected
	}
	node := Table{Kind: TextNodeTable}
	if node.Header, rejected = object.boolean("header"); rejected != nil {
		return nil, rejected
	}
	widths, rejected := object.nonEmptyArray("widths")
	if rejected != nil {
		return nil, rejected
	}
	node.Widths = make([]int64, 0, len(widths))
	for index, item := range widths {
		width, ok := finiteInteger(item)
		if !ok || width < 1 || width > 100 {
			return nil, schemaRejection(indexPath(object.field("widths"), index))
		}
		node.Widths = append(node.Widths, width)
	}
	rows, rejected := object.nonEmptyArray("rows")
	if rejected != nil {
		return nil, rejected
	}
	node.Rows = make([][]TableCell, 0, len(rows))
	for index, item := range rows {
		rowPath := indexPath(object.field("rows"), index)
		cells, isArray := item.([]any)
		if !isArray || len(cells) != len(widths) {
			return nil, schemaRejection(rowPath)
		}
		row := make([]TableCell, 0, len(cells))
		for column, value := range cells {
			cell, rejected := tableCell(value, indexPath(rowPath, column))
			if rejected != nil {
				return nil, rejected
			}
			row = append(row, cell)
		}
		node.Rows = append(node.Rows, row)
	}
	return node, nil
}

func tableCell(value any, path string) (TableCell, *rejection) {
	object, rejected := readObject(value, path, "lines")
	if rejected != nil {
		return TableCell{}, rejected
	}
	lines, rejected := object.array("lines")
	if rejected != nil {
		return TableCell{}, rejected
	}
	var cell TableCell
	cell.Lines, rejected = textLines(lines, object.field("lines"))
	return cell, rejected
}

// inlineItems reads the inline items of a line or a list item: each is
// Table 7-F1g or 7-F1h, as its kind names.
func inlineItems(values []any, path string) ([]InlineItem, *rejection) {
	items := make([]InlineItem, 0, len(values))
	for index, value := range values {
		itemPath := indexPath(path, index)
		kind, rejected := kindOf(value, itemPath, runKinds, itemKinds)
		if rejected != nil {
			return nil, rejected
		}
		if slices.Contains(itemKinds, kind) {
			object, rejected := readObject(value, itemPath, "kind", "text", "color")
			if rejected != nil {
				return nil, rejected
			}
			item := ColoredItem{Kind: kind}
			if item.Text, rejected = object.string("text", validItemText); rejected != nil {
				return nil, rejected
			}
			if item.Color, rejected = object.token("color", colors); rejected != nil {
				return nil, rejected
			}
			items = append(items, item)
			continue
		}
		object, rejected := readObject(value, itemPath, "kind", "text")
		if rejected != nil {
			return nil, rejected
		}
		run := Run{Kind: kind}
		if run.Text, rejected = object.string("text", validInlineText); rejected != nil {
			return nil, rejected
		}
		items = append(items, run)
	}
	return items, nil
}

func diagramBody(value any, path string) (DiagramBody, *rejection) {
	object, rejected := readObject(value, path, "mermaid", "positions", "reveals", "dimmed_boxes", "marks")
	if rejected != nil {
		return DiagramBody{}, rejected
	}
	var body DiagramBody
	if body.Mermaid, rejected = object.string("mermaid", validBlockText); rejected != nil {
		return DiagramBody{}, rejected
	}
	items, rejected := object.array("positions")
	if rejected != nil {
		return DiagramBody{}, rejected
	}
	body.Positions = make([]Position, 0, len(items))
	for index, item := range items {
		entryPath := indexPath(object.field("positions"), index)
		entry, rejected := readObject(item, entryPath, "box", "x", "y")
		if rejected != nil {
			return DiagramBody{}, rejected
		}
		var position Position
		if position.Box, rejected = entry.string("box", validDiagramRef); rejected != nil {
			return DiagramBody{}, rejected
		}
		// Ordered by box, one entry per box.
		if index > 0 && position.Box <= body.Positions[index-1].Box {
			return DiagramBody{}, schemaRejection(entry.field("box"))
		}
		if position.X, rejected = entry.integer("x", -maxFiniteInteger, maxFiniteInteger); rejected != nil {
			return DiagramBody{}, rejected
		}
		if position.Y, rejected = entry.integer("y", -maxFiniteInteger, maxFiniteInteger); rejected != nil {
			return DiagramBody{}, rejected
		}
		body.Positions = append(body.Positions, position)
	}
	if items, rejected = object.array("reveals"); rejected != nil {
		return DiagramBody{}, rejected
	}
	body.Reveals = make([]Reveal, 0, len(items))
	for index, item := range items {
		entryPath := indexPath(object.field("reveals"), index)
		entry, rejected := readObject(item, entryPath, "step", "boxes", "arrows")
		if rejected != nil {
			return DiagramBody{}, rejected
		}
		var reveal Reveal
		// A reveal's step is a positive_integer; its upper bound is a §13
		// limit. Ordered by step, one entry per step.
		if reveal.Step, rejected = entry.integer("step", 1, maxFiniteInteger); rejected != nil {
			return DiagramBody{}, rejected
		}
		if index > 0 && reveal.Step <= body.Reveals[index-1].Step {
			return DiagramBody{}, schemaRejection(entry.field("step"))
		}
		if reveal.Boxes, rejected = entry.diagramRefs("boxes"); rejected != nil {
			return DiagramBody{}, rejected
		}
		if reveal.Arrows, rejected = entry.diagramRefs("arrows"); rejected != nil {
			return DiagramBody{}, rejected
		}
		body.Reveals = append(body.Reveals, reveal)
	}
	// Dimmed boxes: ordered by bytes, each once; the count is a §13 limit.
	if body.DimmedBoxes, rejected = object.diagramRefs("dimmed_boxes"); rejected != nil {
		return DiagramBody{}, rejected
	}
	for index := 1; index < len(body.DimmedBoxes); index++ {
		if body.DimmedBoxes[index] <= body.DimmedBoxes[index-1] {
			return DiagramBody{}, schemaRejection(indexPath(object.field("dimmed_boxes"), index))
		}
	}
	if body.Marks, rejected = object.marks("marks"); rejected != nil {
		return DiagramBody{}, rejected
	}
	return body, nil
}

func imageBody(value any, path string) (ImageBody, *rejection) {
	object, rejected := readObject(value, path, "evidence_record_id", "file_sha256", "crop", "covers", "badge", "alt", "caption", "marks")
	if rejected != nil {
		return ImageBody{}, rejected
	}
	var body ImageBody
	if body.EvidenceRecordID, rejected = object.string("evidence_record_id", validIdentifier); rejected != nil {
		return ImageBody{}, rejected
	}
	if body.FileSHA256, rejected = object.string("file_sha256", validSHA256Hex); rejected != nil {
		return ImageBody{}, rejected
	}
	if crop, isNull := object.nullable("crop"); !isNull {
		area, rejected := imageArea(crop, object.field("crop"))
		if rejected != nil {
			return ImageBody{}, rejected
		}
		// A crop keeps a positive area.
		if area.W <= 0 {
			return ImageBody{}, schemaRejection(object.field("crop") + ".w")
		}
		if area.H <= 0 {
			return ImageBody{}, schemaRejection(object.field("crop") + ".h")
		}
		body.Crop = &area
	}
	items, rejected := object.array("covers")
	if rejected != nil {
		return ImageBody{}, rejected
	}
	body.Covers = make([]Area, 0, len(items))
	for index, item := range items {
		area, rejected := imageArea(item, indexPath(object.field("covers"), index))
		if rejected != nil {
			return ImageBody{}, rejected
		}
		body.Covers = append(body.Covers, area)
	}
	if badge, isNull := object.nullable("badge"); !isNull {
		entry, rejected := readObject(badge, object.field("badge"), "label", "color")
		if rejected != nil {
			return ImageBody{}, rejected
		}
		var value Badge
		if value.Label, rejected = entry.string("label", func(label string) bool {
			return validLineText(label) && scalarCount(label) >= 1 && scalarCount(label) <= 16
		}); rejected != nil {
			return ImageBody{}, rejected
		}
		if value.Color, rejected = entry.token("color", colors); rejected != nil {
			return ImageBody{}, rejected
		}
		body.Badge = &value
	}
	if body.Alt, rejected = object.string("alt", func(alt string) bool { return validLineText(alt) && scalarCount(alt) <= 500 }); rejected != nil {
		return ImageBody{}, rejected
	}
	if body.Caption, rejected = object.string("caption", func(caption string) bool { return validLineText(caption) && scalarCount(caption) <= 300 }); rejected != nil {
		return ImageBody{}, rejected
	}
	if body.Marks, rejected = object.marks("marks"); rejected != nil {
		return ImageBody{}, rejected
	}
	return body, nil
}

func imageArea(value any, path string) (Area, *rejection) {
	object, rejected := readObject(value, path, "x", "y", "w", "h")
	if rejected != nil {
		return Area{}, rejected
	}
	var area Area
	for _, member := range []struct {
		name   string
		target *int64
	}{{"x", &area.X}, {"y", &area.Y}, {"w", &area.W}, {"h", &area.H}} {
		if *member.target, rejected = object.integer(member.name, -maxFiniteInteger, maxFiniteInteger); rejected != nil {
			return Area{}, rejected
		}
	}
	return area, nil
}

func mark(value any, path string) (Mark, *rejection) {
	object, rejected := readObject(value, path, "kind", "step", "color", "x", "y", "w", "h", "text")
	if rejected != nil {
		return Mark{}, rejected
	}
	var m Mark
	if m.Kind, rejected = object.token("kind", markKinds); rejected != nil {
		return Mark{}, rejected
	}
	if m.Step, rejected = object.integer("step", 0, maxFiniteInteger); rejected != nil {
		return Mark{}, rejected
	}
	if m.Color, rejected = object.token("color", colors); rejected != nil {
		return Mark{}, rejected
	}
	for _, member := range []struct {
		name   string
		target *int64
	}{{"x", &m.X}, {"y", &m.Y}, {"w", &m.W}, {"h", &m.H}} {
		if *member.target, rejected = object.integer(member.name, -maxFiniteInteger, maxFiniteInteger); rejected != nil {
			return Mark{}, rejected
		}
	}
	if m.Text, rejected = object.string("text", validLineText); rejected != nil {
		return Mark{}, rejected
	}
	// Table 7-G: a box has a positive size; a label a positive width, a
	// height of 0 or more and 1 to 300 scalar values of text; an arrow ends
	// somewhere other than its start. A box or an arrow has no text.
	switch m.Kind {
	case MarkKindBox:
		if m.W <= 0 {
			return Mark{}, schemaRejection(object.field("w"))
		}
		if m.H <= 0 {
			return Mark{}, schemaRejection(object.field("h"))
		}
	case MarkKindLabel:
		if m.W <= 0 {
			return Mark{}, schemaRejection(object.field("w"))
		}
		if m.H < 0 {
			return Mark{}, schemaRejection(object.field("h"))
		}
	case MarkKindArrow:
		if m.W == 0 && m.H == 0 {
			return Mark{}, schemaRejection(object.field("w"))
		}
	}
	if count := scalarCount(m.Text); m.Kind == MarkKindLabel && (count < 1 || count > 300) || m.Kind != MarkKindLabel && count != 0 {
		return Mark{}, schemaRejection(object.field("text"))
	}
	return m, nil
}

func sourceEntry(value any, path string) (Source, *rejection) {
	object, rejected := readObject(value, path, "record_id", "field", "text_sha256", "target")
	if rejected != nil {
		return Source{}, rejected
	}
	var source Source
	if source.RecordID, rejected = object.string("record_id", validIdentifier); rejected != nil {
		return Source{}, rejected
	}
	if source.Field, rejected = object.string("field", func(field string) bool {
		return validLineText(field) && scalarCount(field) >= 1 && scalarCount(field) <= 128
	}); rejected != nil {
		return Source{}, rejected
	}
	if source.TextSHA256, rejected = object.string("text_sha256", validSHA256Hex); rejected != nil {
		return Source{}, rejected
	}
	if target, isNull := object.nullable("target"); !isNull {
		ref, isString := target.(string)
		if !isString || !validDiagramRef(ref) {
			return Source{}, schemaRejection(object.field("target"))
		}
		source.Target = &ref
	}
	return source, nil
}

// objectReader reads one closed object of the document: a decoded JSON
// object whose members are exactly the ones its table names, at path.
type objectReader struct {
	path    string
	members map[string]any
}

// readObject admits value as a closed object with exactly the named
// members: an unknown member, in byte order, fails first, then the first
// missing member in table order.
func readObject(value any, path string, names ...string) (objectReader, *rejection) {
	members, isObject := value.(map[string]any)
	if !isObject {
		return objectReader{}, schemaRejection(path)
	}
	object := objectReader{path: path, members: members}
	for _, name := range slices.Sorted(maps.Keys(members)) {
		if !slices.Contains(names, name) {
			return objectReader{}, schemaRejection(object.field(name))
		}
	}
	for _, name := range names {
		if _, present := members[name]; !present {
			return objectReader{}, schemaRejection(object.field(name))
		}
	}
	return object, nil
}

// field is the path of the named member.
func (object objectReader) field(name string) string {
	if object.path == "" {
		return name
	}
	return object.path + "." + name
}

// nullable is a member that may be null: its value, and whether it is null.
func (object objectReader) nullable(name string) (any, bool) {
	value := object.members[name]
	return value, value == nil
}

// string is a non-null string member that valid accepts.
func (object objectReader) string(name string, valid func(string) bool) (string, *rejection) {
	value, isString := object.members[name].(string)
	if !isString || !valid(value) {
		return "", schemaRejection(object.field(name))
	}
	return value, nil
}

// token is a non-null string member from a closed set.
func (object objectReader) token(name string, set []string) (string, *rejection) {
	return object.string(name, func(value string) bool { return slices.Contains(set, value) })
}

// integer is a non-null finite_integer member in [low, high].
func (object objectReader) integer(name string, low, high int64) (int64, *rejection) {
	value, ok := finiteInteger(object.members[name])
	if !ok || value < low || value > high {
		return 0, schemaRejection(object.field(name))
	}
	return value, nil
}

// boolean is a JSON true or false member.
func (object objectReader) boolean(name string) (bool, *rejection) {
	value, ok := object.members[name].(bool)
	if !ok {
		return false, schemaRejection(object.field(name))
	}
	return value, nil
}

// share is a Table 4-C share member: 1 to 12, or null for automatic.
func (object objectReader) share(name string) (*int64, *rejection) {
	if object.members[name] == nil {
		return nil, nil
	}
	value, rejected := object.integer(name, 1, 12)
	if rejected != nil {
		return nil, rejected
	}
	return &value, nil
}

// array is a non-null array member.
func (object objectReader) array(name string) ([]any, *rejection) {
	items, isArray := object.members[name].([]any)
	if !isArray {
		return nil, schemaRejection(object.field(name))
	}
	return items, nil
}

// nonEmptyArray is an array member that holds at least one item.
func (object objectReader) nonEmptyArray(name string) ([]any, *rejection) {
	items, rejected := object.array(name)
	if rejected == nil && len(items) == 0 {
		rejected = schemaRejection(object.field(name))
	}
	return items, rejected
}

// body is a block body member: a non-null value when named is true, which
// the caller reads, and null otherwise.
func (object objectReader) body(name string, named bool) (any, *rejection) {
	value := object.members[name]
	if (value != nil) != named {
		return nil, schemaRejection(object.field(name))
	}
	return value, nil
}

// diagramRefs is an array member of diagram_ref strings.
func (object objectReader) diagramRefs(name string) ([]string, *rejection) {
	items, rejected := object.array(name)
	if rejected != nil {
		return nil, rejected
	}
	refs := make([]string, 0, len(items))
	for index, item := range items {
		ref, isString := item.(string)
		if !isString || !validDiagramRef(ref) {
			return nil, schemaRejection(indexPath(object.field(name), index))
		}
		refs = append(refs, ref)
	}
	return refs, nil
}

// marks is an array member of Table 7-G marks.
func (object objectReader) marks(name string) ([]Mark, *rejection) {
	items, rejected := object.array(name)
	if rejected != nil {
		return nil, rejected
	}
	marks := make([]Mark, 0, len(items))
	for index, item := range items {
		m, rejected := mark(item, indexPath(object.field(name), index))
		if rejected != nil {
			return nil, rejected
		}
		marks = append(marks, m)
	}
	return marks, nil
}

// indexPath is the path of an array item.
func indexPath(path string, index int) string {
	return path + "[" + strconv.Itoa(index) + "]"
}
