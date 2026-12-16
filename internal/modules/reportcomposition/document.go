package reportcomposition

import (
	"github.com/JochiRaider/cartulary/internal/modules/reporting/diagramcontract"
)

// Document is the body every composition source carries: a draft, an
// immutable version (§7) and a preview source (Table 6-J) hold the same three
// arrays. decodeDocument builds it once, strictly, and reports every finding;
// the rules of §§9 to 11 read these values, canonical bytes are encoded from
// them, and Reporting reads the same types. Composition owns these schemas
// (Table 1-A), so it owns the types.
//
// Each item carries every member (REQ-RC-019b). A Document that decodeDocument
// returned without findings encodes to its canonical form: every slice is
// non-nil, and every nullable member is a pointer that encodes as null.
type Document struct {
	DeckOps       []Operation    `json:"deck_ops"`
	DiagramDecls  []DiagramDecl  `json:"diagram_decls"`
	AuthoredTexts []AuthoredText `json:"authored_texts"`
}

// Operation is composition_op.v1 (Table 11-A).
type Operation struct {
	OpID         string           `json:"op_id"`
	OpKind       string           `json:"op_kind"`
	OnUnresolved string           `json:"on_unresolved"`
	Payload      OperationPayload `json:"payload"`
}

// OperationPayload holds the payload members of Table 11-B. An operation
// holds exactly the members its op_kind lists in operationPayloadMembers, and
// each of them is non-empty, so omitempty encodes exactly that set.
type OperationPayload struct {
	SectionAnchor   *SectionAnchor  `json:"section_anchor,omitempty"`
	SectionAnchors  []SectionAnchor `json:"section_anchors,omitempty"`
	BlockAnchor     *BlockAnchor    `json:"block_anchor,omitempty"`
	DiagramAnchor   *DiagramAnchor  `json:"diagram_anchor,omitempty"`
	LayoutID        string          `json:"layout_id,omitempty"`
	AuthoredTextRef string          `json:"authored_text_ref,omitempty"`
	Position        string          `json:"position,omitempty"`
	ClickProfile    string          `json:"click_profile,omitempty"`
	LabelOverrides  []LabelOverride `json:"label_overrides,omitempty"`
}

// operationPayloadMembers is Table 11-B: each op_kind and its payload
// members, all required and the only ones its payload admits.
var operationPayloadMembers = map[string][]string{
	"exclude_section":         {"section_anchor"},
	"reorder_sections":        {"section_anchors"},
	"override_slide_layout":   {"section_anchor", "layout_id"},
	"override_title":          {"section_anchor", "authored_text_ref"},
	"set_speaker_notes":       {"section_anchor", "authored_text_ref"},
	"insert_authored_block":   {"block_anchor", "position", "authored_text_ref"},
	"exclude_block":           {"block_anchor"},
	"override_click_profile":  {"section_anchor", "click_profile"},
	"insert_diagram_slide":    {"diagram_anchor", "section_anchor", "position"},
	"exclude_diagram":         {"diagram_anchor"},
	"override_diagram_labels": {"diagram_anchor", "label_overrides"},
}

// operationTextRoles is the text role each text-bearing op_kind references
// (Table 11-B).
var operationTextRoles = map[string]string{
	"override_title":        textRoleTitle,
	"set_speaker_notes":     textRoleSpeakerNotes,
	"insert_authored_block": textRoleAuthored,
}

// SectionAnchor, RecordAnchor, BlockAnchor and DiagramAnchor are the anchors
// of Table 8-A.
type SectionAnchor struct {
	AnchorKind    string  `json:"anchor_kind"`
	DeclarationID string  `json:"template_section_decl_id"`
	ExpansionKey  *string `json:"expansion_key"`
}

type RecordAnchor struct {
	AnchorKind string `json:"anchor_kind"`
	RecordID   string `json:"record_id"`
}

type BlockAnchor struct {
	AnchorKind    string        `json:"anchor_kind"`
	SectionAnchor SectionAnchor `json:"section_anchor"`
	BlockKind     string        `json:"block_kind"`
	RecordAnchor  *RecordAnchor `json:"record_anchor"`
}

type DiagramAnchor struct {
	AnchorKind    string `json:"anchor_kind"`
	DeclarationID string `json:"decl_id"`
}

// DiagramDecl is composition_diagram_decl.v1 (Table 10-A).
type DiagramDecl struct {
	DeclID            string                        `json:"decl_id"`
	ReplacesDeclID    *string                       `json:"replaces_decl_id"`
	DiagramKind       string                        `json:"diagram_kind"`
	DiagramSourceKind string                        `json:"diagram_source_kind"`
	SourceGraphViewID *string                       `json:"source_graph_view_id"`
	SelectionRule     diagramcontract.SelectionRule `json:"selection_rule"`
	LabelOverrides    []LabelOverride               `json:"label_overrides"`
	LayoutMode        string                        `json:"layout_mode"`
	Layout            *Layout                       `json:"layout"`
}

// LabelOverride is Table 10-B; its target is Table 10-C.
type LabelOverride struct {
	Target LabelTarget `json:"target"`
	Label  string      `json:"label"`
}

type LabelTarget struct {
	Kind string `json:"target_kind"`
	Ref  string `json:"ref"`
}

// Layout is composition_diagram_layout.v1 (Tables 10-D to 10-G).
type Layout struct {
	SchemaID        string          `json:"schema_id"`
	CoordinateSpace CoordinateSpace `json:"coordinate_space"`
	NodePositions   []NodePosition  `json:"node_positions"`
	EdgeRoutes      []EdgeRoute     `json:"edge_routes"`
}

type CoordinateSpace struct {
	Unit   string `json:"unit"`
	Origin string `json:"origin"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type NodePosition struct {
	TargetRef string `json:"target_ref"`
	X         int    `json:"x"`
	Y         int    `json:"y"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
}

type EdgeRoute struct {
	TargetRef string  `json:"target_ref"`
	RouteKind string  `json:"route_kind"`
	Waypoints []Point `json:"waypoints"`
}

type Point struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// AuthoredText is authored_text.v1 (Table 9-A).
type AuthoredText struct {
	AuthoredTextID         string `json:"authored_text_id"`
	TextRole               string `json:"text_role"`
	Body                   string `json:"body"`
	DisclosurePartitionRef string `json:"disclosure_partition_ref"`
}

// Closed tokens of Tables 9-A, 10-A, 10-D to 10-G and 11-A.
const (
	textRoleTitle        = "title_override"
	textRoleSpeakerNotes = "speaker_notes"
	textRoleAuthored     = "authored_text"

	diagramKindFlowchart  = "flowchart"
	diagramKindSequence   = "sequence"
	diagramSourceGraph    = "graph"
	diagramSourceTimeline = "timeline"
	layoutModeAuto        = "auto"
	layoutModeManual      = "manual"

	layoutSchemaID      = "composition_diagram_layout.v1"
	layoutUnit          = "css_px"
	layoutOrigin        = "top_left"
	layoutRouteKind     = "polyline"
	layoutMaxCoordinate = 10000
	layoutMaxWaypoints  = 32
)
