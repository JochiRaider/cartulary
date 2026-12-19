package reportcomposition

// DocumentSchemaID identifies the deck document (REQ-RC-036).
const DocumentSchemaID = "cartulary.report_composition.v2"

// The deck document of §7: Tables 7-A to 7-H. Every member is required, and a
// nullable member is a pointer. Members are declared in byte order of their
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

// TextBody is Table 7-F1.
type TextBody struct {
	Markdown string `json:"markdown"`
	Size     string `json:"size"`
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
	markKinds  = []string{MarkKindBox, MarkKindArrow, MarkKindLabel}
	colors     = []string{"red", "blue", "navy", "grey", "dashed"}
)

// emptyDeck is the create default (Table 6-B): a deck without slides.
func emptyDeck() Deck {
	return Deck{SchemaID: DocumentSchemaID, Slides: []Slide{}}
}
