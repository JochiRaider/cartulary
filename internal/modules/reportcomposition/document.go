package reportcomposition

// DocumentSchemaID identifies the deck document (REQ-RC-036).
const DocumentSchemaID = "cartulary.report_composition.v3"

// The deck document of §7: Tables 7-A to 7-H, with a text block's nodes in
// Tables 7-F1a to 7-F1h. Every member is required, and a nullable member is a
// pointer. Members are declared in byte order of their
// JSON names, so encoding/json writes them in canonical order; the canonical
// bytes come from the canonical encoder all the same (canonicalDocument).

// Deck is Table 7-A.
type Deck struct {
	SchemaID string  `json:"schema_id"`
	Slides   []Slide `json:"slides"`
}

// Slide is Table 7-B.
type Slide struct {
	Notes   string `json:"notes"`
	Rows    []Row  `json:"rows"`
	SlideID string `json:"slide_id"`
	Title   string `json:"title"`
}

// Row is Table 7-C.
type Row struct {
	Columns []Column `json:"columns"`
	Height  *int64   `json:"height"`
}

// Column is Table 7-D.
type Column struct {
	Blocks []Block `json:"blocks"`
	Width  int64   `json:"width"`
}

// Block kinds (Table 7-E).
const (
	BlockKindText    = "text"
	BlockKindDiagram = "diagram"
	BlockKindImage   = "image"
)

// Block is Table 7-E. Exactly the body its kind names is non-null.
type Block struct {
	BlockID string       `json:"block_id"`
	Diagram *DiagramBody `json:"diagram"`
	Dimmed  bool         `json:"dimmed"`
	Height  *int64       `json:"height"`
	Image   *ImageBody   `json:"image"`
	Kind    string       `json:"kind"`
	Sources []Source     `json:"sources"`
	Step    int64        `json:"step"`
	Text    *TextBody    `json:"text"`
}

// TextBody is Table 7-F1. Its content is a small tree whose text and marker
// members hold characters only: no stored character is a mark (REQ-RC-100).
type TextBody struct {
	Content []TextNode `json:"content"`
	Size    string     `json:"size"`
}

// Text node kinds (Tables 7-F1a to 7-F1i).
const (
	TextNodeParagraph = "paragraph"
	TextNodeCode      = "code"
	TextNodeList      = "list"
	TextNodeStrip     = "strip"
	TextNodeTable     = "table"
)

// Inline item kinds (Tables 7-F1g and 7-F1h).
const (
	InlinePlain  = "plain"
	InlineBold   = "bold"
	InlineItalic = "italic"
	InlineCode   = "code"
	InlineBadge  = "badge"
	InlineSwatch = "swatch"
)

// TextNode is one of Paragraph, CodeBlock, List, Strip and Table: the
// document table its kind names. Each holds exactly that table's members.
type TextNode interface {
	// size adds what Table 13-A counts in the node: the scalar values of its
	// text and marker members, and its parts.
	size(count *textCount)
}

// Paragraph is Table 7-F1a: one or more lines, each of one or more inline
// items.
type Paragraph struct {
	Kind  string         `json:"kind"`
	Lines [][]InlineItem `json:"lines"`
}

// CodeBlock is Table 7-F1b. Language is the code_language the text is
// colored as (REQ-RC-100a), and nil for a block drawn in one color.
type CodeBlock struct {
	Kind     string  `json:"kind"`
	Language *string `json:"language"`
	Text     string  `json:"text"`
}

// List is Table 7-F1c.
type List struct {
	Items   []ListItem `json:"items"`
	Kind    string     `json:"kind"`
	Ordered bool       `json:"ordered"`
}

// ListItem is Table 7-F1d. Marker is the number as it is drawn in a numbered
// list and empty in a bulleted one.
type ListItem struct {
	Content []InlineItem `json:"content"`
	Marker  string       `json:"marker"`
}

// Strip is Table 7-F1e.
type Strip struct {
	Kind     string         `json:"kind"`
	Segments []StripSegment `json:"segments"`
}

// StripSegment is Table 7-F1f.
type StripSegment struct {
	Color string `json:"color"`
	Text  string `json:"text"`
}

// Table is Table 7-F1i. A column takes the part of the table's width that
// its entry in Widths is of their sum (REQ-RC-100b), and each row holds one
// cell for each column. With Header set the first row holds the headings.
type Table struct {
	Header bool          `json:"header"`
	Kind   string        `json:"kind"`
	Rows   [][]TableCell `json:"rows"`
	Widths []int64       `json:"widths"`
}

// TableCell is Table 7-F1j: lines as in a paragraph, or none.
type TableCell struct {
	Lines [][]InlineItem `json:"lines"`
}

// InlineItem is one of Run and ColoredItem: the table its kind names.
type InlineItem interface {
	characters() int
}

// Run is Table 7-F1g: characters, set plain, bold, italic or as code.
type Run struct {
	Kind string `json:"kind"`
	Text string `json:"text"`
}

// ColoredItem is Table 7-F1h: a badge or a swatch.
type ColoredItem struct {
	Color string `json:"color"`
	Kind  string `json:"kind"`
	Text  string `json:"text"`
}

// DiagramBody is Table 7-F2.
type DiagramBody struct {
	// DimmedBoxes are the boxes drawn faded (REQ-RC-107), in byte order.
	DimmedBoxes []string   `json:"dimmed_boxes"`
	Marks       []Mark     `json:"marks"`
	Mermaid     string     `json:"mermaid"`
	Positions   []Position `json:"positions"`
	Reveals     []Reveal   `json:"reveals"`
}

// Position is a Table 7-F2 positions entry: the centre of one box moved by
// hand, in drawing units.
type Position struct {
	Box string `json:"box"`
	X   int64  `json:"x"`
	Y   int64  `json:"y"`
}

// Reveal is a Table 7-F2 reveals entry: the boxes and arrows that appear on
// one step.
type Reveal struct {
	Arrows []string `json:"arrows"`
	Boxes  []string `json:"boxes"`
	Step   int64    `json:"step"`
}

// ImageBody is Table 7-F3.
type ImageBody struct {
	Alt              string `json:"alt"`
	Badge            *Badge `json:"badge"`
	Caption          string `json:"caption"`
	Covers           []Area `json:"covers"`
	Crop             *Area  `json:"crop"`
	EvidenceRecordID string `json:"evidence_record_id"`
	// FileSHA256 is the file the crop, covers and marks were set on
	// (REQ-RC-120, REQ-RC-123).
	FileSHA256 string `json:"file_sha256"`
	Marks      []Mark `json:"marks"`
}

// Area is a Table 7-F3 crop or cover: an area of the original image, in its
// pixels.
type Area struct {
	H int64 `json:"h"`
	W int64 `json:"w"`
	X int64 `json:"x"`
	Y int64 `json:"y"`
}

// Badge is a Table 7-F3 badge.
type Badge struct {
	Color string `json:"color"`
	Label string `json:"label"`
}

// Mark kinds (Table 7-G).
const (
	MarkKindBox   = "box"
	MarkKindArrow = "arrow"
	MarkKindLabel = "label"
)

// Mark is Table 7-G.
type Mark struct {
	Color string `json:"color"`
	H     int64  `json:"h"`
	Kind  string `json:"kind"`
	Step  int64  `json:"step"`
	Text  string `json:"text"`
	W     int64  `json:"w"`
	X     int64  `json:"x"`
	Y     int64  `json:"y"`
}

// Source is Table 7-H: where copied content came from (REQ-RC-106).
type Source struct {
	Field      string  `json:"field"`
	RecordID   string  `json:"record_id"`
	Target     *string `json:"target"`
	TextSHA256 string  `json:"text_sha256"`
}

// The closed token sets of §7 and Table 4-C.
var (
	blockKinds = []string{BlockKindText, BlockKindDiagram, BlockKindImage}
	textSizes  = []string{"small", "normal", "large"}
	textNodes  = []string{TextNodeParagraph, TextNodeCode, TextNodeList, TextNodeStrip, TextNodeTable}
	runKinds   = []string{InlinePlain, InlineBold, InlineItalic, InlineCode}
	// codeLanguages is Table 4-C's code_language.
	codeLanguages = []string{"powershell", "shell", "kql", "spl", "log", "json", "sql"}
	itemKinds     = []string{InlineBadge, InlineSwatch}
	markKinds     = []string{MarkKindBox, MarkKindArrow, MarkKindLabel}
	colors        = []string{"red", "blue", "navy", "grey", "dashed"}
)

// emptyDeck is the create default (Table 6-B): a deck without slides.
func emptyDeck() Deck {
	return Deck{SchemaID: DocumentSchemaID, Slides: []Slide{}}
}
