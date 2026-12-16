package reportcomposition

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/diagramcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// decodeDocument is the one reader of composition content. It reads the
// three arrays of a document, given as values canonicaljson.DecodeStrict
// produced, into a Document and applies the local rules of §§9 to 11. It
// returns every distinct finding in Table 12-D1 order; the Document is usable
// only when there are none. Requests, stored drafts and retained sources all
// pass through it.
//
// An item whose own members are malformed gets one schema finding and is not
// read further. Rules then report at most one finding per item member, and a
// repeat of a finding already held is the same issue, so the findings kept
// are bounded by the document's Table 6-G1 bounds, not by repetition.
func decodeDocument(deckOps, diagramDecls, authoredTexts any) (Document, []compositionFinding) {
	d := documentDecoder{roles: map[string]string{}, declIDs: map[string]struct{}{}}
	document := Document{
		AuthoredTexts: d.authoredTexts(authoredTexts),
		DiagramDecls:  d.diagramDecls(diagramDecls),
	}
	document.DeckOps = d.operations(deckOps)
	sortCompositionFindings(d.findings.findings)
	return document, d.findings.findings
}

// storedDraftArrays is the one reader of a stored draft, the canonical bytes
// admitDraft wrote: one object of exactly the three document arrays. A draft
// that is not such an object yields at least one nil array, which the
// document reader reports as malformed and the resource view refuses.
func storedDraftArrays(draft json.RawMessage) (deckOps, diagramDecls, authoredTexts any) {
	value, err := canonicaljson.DecodeStrict(draft)
	object, ok := value.(map[string]any)
	if err != nil || !ok || len(object) != 3 {
		return nil, nil, nil
	}
	return object["deck_ops"], object["diagram_decls"], object["authored_texts"]
}

// normalizeAuthoredBodies puts each authored body in NFC, the one rewrite §9
// applies to a request. Stored and retained bodies must already be NFC.
func normalizeAuthoredBodies(items []any) {
	for _, item := range items {
		if object, ok := item.(map[string]any); ok {
			if body, ok := object["body"].(string); ok {
				object["body"] = norm.NFC.String(body)
			}
		}
	}
}

type documentDecoder struct {
	findings findingSet
	roles    map[string]string   // text_role of each admitted authored text, by id
	declIDs  map[string]struct{} // every declaration id that is a valid identifier
}

// report records a finding at a source array position; index -1 is the
// array itself.
func (d *documentDecoder) report(array sourceArray, index int, code ValidationCode, details safeDetails) {
	d.findings.add(issueAt(array, index, code, details))
}

// items reads one of the document's arrays.
func (d *documentDecoder) items(value any, array sourceArray, field string) []any {
	items, ok := value.([]any)
	if !ok {
		d.report(array, -1, CodeSchemaInvalid, safeDetails{field: field})
	}
	return items
}

// Authored texts (§9).

var authoredTextMembers = []string{"authored_text_id", "text_role", "body", "disclosure_partition_ref"}

func (d *documentDecoder) authoredTexts(value any) []AuthoredText {
	items := d.items(value, sourceAuthoredTexts, "authored_texts")
	texts := make([]AuthoredText, 0, len(items))
	for index, item := range items {
		attributed, _ := item.(map[string]any)
		id, idOK := identifier(attributed["authored_text_id"])
		report := func(code ValidationCode, field string) {
			d.report(sourceAuthoredTexts, index, code, safeDetails{authoredTextID: id, field: field})
		}
		object, violation := closedObject(item, "", authoredTextMembers...)
		if violation != nil {
			report(CodeSchemaInvalid, violation.fieldOr("authored_texts"))
			continue
		}
		role, _ := object["text_role"].(string)
		body, bodyOK := object["body"].(string)
		partition, _ := object["disclosure_partition_ref"].(string)
		if field := firstFailing(
			memberCheck{"authored_text_id", idOK},
			memberCheck{"text_role", validTextRole(role)},
			memberCheck{"body", bodyOK && norm.NFC.IsNormalString(body)},
			memberCheck{"disclosure_partition_ref", textcontract.ValidAuthoredPartitionRef(partition)},
		); field != "" {
			report(CodeSchemaInvalid, field)
			continue
		}
		if _, repeated := d.roles[id]; repeated {
			report(CodeDuplicateID, "")
		} else {
			d.roles[id] = role
		}
		if code := authoredBodyCode(role, body); code != codeNone {
			report(code, "")
		}
		texts = append(texts, AuthoredText{AuthoredTextID: id, TextRole: role, Body: body, DisclosurePartitionRef: partition})
	}
	return texts
}

func validTextRole(role string) bool {
	return role == textRoleTitle || role == textRoleSpeakerNotes || role == textRoleAuthored
}

// ValidAuthoredBody is §9's body grammar for a text role (REQ-RC-053 to 055):
// valid UTF-8 in NFC, not blank, no control character but LF and no LF in a
// title, and at most limit Unicode scalar values. Composition applies it with
// Reporting's hard limit for the role; Reporting applies it with the
// template's operative limit, before and after subject substitution.
func ValidAuthoredBody(role, body string, limit int) bool {
	if !utf8.ValidString(body) || !norm.NFC.IsNormalString(body) || strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > limit {
		return false
	}
	for _, r := range body {
		if r < 0x20 && (r != '\n' || role == textRoleTitle) || r >= 0x7f && r <= 0x9f {
			return false
		}
	}
	return true
}

// authoredBodyCode applies §9 to a body: the body grammar under Reporting's
// hard limit for its role, then the subject placeholder grammar
// (REQ-RC-057). Reporting applies the operative limit its template declares.
func authoredBodyCode(role string, body string) ValidationCode {
	code, limit := CodeAuthoredTextLimitExceeded, textcontract.AuthoredTextHardLimit
	switch role {
	case textRoleTitle:
		code, limit = CodeAuthoredTitleLimitExceeded, textcontract.AuthoredTitleHardLimit
	case textRoleSpeakerNotes:
		limit = textcontract.SpeakerNotesHardLimit
	}
	if !ValidAuthoredBody(role, body, limit) {
		return code
	}
	if textcontract.ScanSubjectPlaceholders(body, nil, nil) != nil {
		return CodeAuthoredSubjectRefUnresolved
	}
	return codeNone
}

// Diagram declarations (§10).

var diagramDeclMembers = []string{"decl_id", "replaces_decl_id", "diagram_kind", "diagram_source_kind", "source_graph_view_id", "selection_rule", "label_overrides", "layout_mode", "layout"}

// rawSourceMembers names the members that would carry raw generated source,
// renderer syntax or ad hoc graph content (REQ-RC-062). None is a member of
// any declaration schema, so one anywhere in a declaration is reported as
// raw_generated_source_invalid rather than as an unknown member.
var rawSourceMembers = map[string]struct{}{
	"raw_mermaid": {}, "mermaid": {}, "mermaid_source": {}, "generated_source": {}, "raw_generated_source": {},
	"raw_graph_query": {}, "renderer_syntax": {}, "mmd": {}, "raw_markdown": {}, "raw_html": {},
	"nodes": {}, "edges": {}, "vertices": {},
}

func (d *documentDecoder) diagramDecls(value any) []DiagramDecl {
	items := d.items(value, sourceDiagramDecls, "diagram_decls")
	decls := make([]DiagramDecl, 0, len(items))
	for index, item := range items {
		if decl, ok := d.diagramDecl(index, item); ok {
			decls = append(decls, decl)
		}
	}
	return decls
}

func (d *documentDecoder) diagramDecl(index int, item any) (DiagramDecl, bool) {
	attributed, _ := item.(map[string]any)
	id, idOK := identifier(attributed["decl_id"])
	owner := safeDetails{diagramID: id}
	report := func(code ValidationCode, field string) {
		d.report(sourceDiagramDecls, index, code, safeDetails{diagramID: id, field: field})
	}
	if idOK {
		if _, repeated := d.declIDs[id]; repeated {
			report(CodeDuplicateID, "")
		}
		d.declIDs[id] = struct{}{}
	}
	if hasRawSourceMember(attributed) {
		report(CodeRawGeneratedSourceInvalid, "")
		return DiagramDecl{}, false
	}
	object, violation := closedObject(item, "", diagramDeclMembers...)
	if violation != nil {
		report(CodeSchemaInvalid, violation.fieldOr("diagram_decls"))
		return DiagramDecl{}, false
	}
	decl := DiagramDecl{DeclID: id}
	decl.DiagramKind, _ = object["diagram_kind"].(string)
	decl.DiagramSourceKind, _ = object["diagram_source_kind"].(string)
	decl.LayoutMode, _ = object["layout_mode"].(string)
	graphView, graphViewOK := nullableString(object["source_graph_view_id"])
	replaces, replacesOK := nullableString(object["replaces_decl_id"])
	rule, ruleErr := diagramcontract.DecodeSelectionRule(object["selection_rule"])
	decl.SourceGraphViewID, decl.ReplacesDeclID, decl.SelectionRule = graphView, replaces, rule
	// Table 10-A, in its member order. A replaced declaration is named by
	// an identifier; whether it exists is REQ-RC-061's question.
	if field := firstFailing(
		memberCheck{"decl_id", idOK},
		memberCheck{"replaces_decl_id", replacesOK && (replaces == nil || textcontract.ValidIdentifier(*replaces))},
		memberCheck{"diagram_kind", decl.DiagramKind == diagramKindFlowchart || decl.DiagramKind == diagramKindSequence},
		memberCheck{"diagram_source_kind", decl.DiagramSourceKind == diagramSourceGraph || decl.DiagramSourceKind == diagramSourceTimeline},
		memberCheck{"source_graph_view_id", graphViewOK && (decl.DiagramSourceKind == diagramSourceGraph) == (graphView != nil) && (graphView == nil || textcontract.ValidIdentifier(*graphView))},
		memberCheck{"selection_rule", ruleErr == nil && rule.CompatibleSource(decl.DiagramSourceKind)},
		memberCheck{"layout_mode", decl.LayoutMode == layoutModeAuto || decl.LayoutMode == layoutModeManual},
	); field != "" {
		report(CodeSchemaInvalid, field)
		return DiagramDecl{}, false
	}
	decl.LabelOverrides = d.labelOverrides(object["label_overrides"], "label_overrides", sourceDiagramDecls, index, owner)
	// REQ-RC-061: a declaration replaces only the template declaration of its
	// own id.
	if replaces != nil && *replaces != id {
		report(CodeReplacementTargetMissing, "")
	}
	decl.Layout = d.layout(index, id, decl, object["layout"])
	return decl, true
}

// hasRawSourceMember reports a raw-source member name at any depth.
func hasRawSourceMember(value any) bool {
	switch typed := value.(type) {
	case map[string]any:
		for key, child := range typed {
			if _, raw := rawSourceMembers[key]; raw || hasRawSourceMember(child) {
				return true
			}
		}
	case []any:
		for _, child := range typed {
			if hasRawSourceMember(child) {
				return true
			}
		}
	}
	return false
}

// labelOverrides reads the label overrides at path in a declaration or an
// override_diagram_labels operation (Tables 10-B and 10-C, REQ-RC-071). The
// closed objects, their tokens and the distinct targets Table 11-C requires
// are schema; the label's own constraints and an empty reference are the
// narrower codes of REQ-RC-063 and REQ-RC-063a.
func (d *documentDecoder) labelOverrides(value any, path string, array sourceArray, index int, owner safeDetails) []LabelOverride {
	report := func(code ValidationCode, field, targetRef string) {
		details := owner
		details.field, details.targetRef = field, targetRef
		d.report(array, index, code, details)
	}
	items, ok := value.([]any)
	if !ok {
		report(CodeSchemaInvalid, path, "")
		return nil
	}
	overrides := make([]LabelOverride, 0, len(items))
	seen := map[LabelTarget]struct{}{}
	for _, item := range items {
		object, violation := closedObject(item, path, "target", "label")
		if violation == nil {
			_, violation = closedObject(object["target"], path+".target", "target_kind", "ref")
		}
		if violation != nil {
			report(CodeSchemaInvalid, violation.field, "")
			continue
		}
		target, _ := object["target"].(map[string]any)
		kind, _ := target["target_kind"].(string)
		ref, refOK := target["ref"].(string)
		label, labelOK := object["label"].(string)
		if field := firstFailing(
			memberCheck{path + ".target.target_kind", kind == "vertex" || kind == "edge"},
			memberCheck{path + ".target.ref", refOK},
			memberCheck{path + ".label", labelOK},
		); field != "" {
			report(CodeSchemaInvalid, field, "")
			continue
		}
		override := LabelOverride{Target: LabelTarget{Kind: kind, Ref: ref}, Label: label}
		_, repeated := seen[override.Target]
		seen[override.Target] = struct{}{}
		switch {
		case repeated:
			report(CodeSchemaInvalid, path, ref)
		case !validOverrideLabel(label):
			report(CodeDiagramLabelOverrideInvalid, "", "")
		case ref == "":
			report(CodeDiagramSelectionMissingRef, "", "")
		}
		overrides = append(overrides, override)
	}
	return overrides
}

// validOverrideLabel is REQ-RC-063: no LF, and a label Reporting's
// normalization admits within its hard limit.
func validOverrideLabel(label string) bool {
	if strings.Contains(label, "\n") {
		return false
	}
	_, err := textcontract.NormalizeDiagramLabel(label, textcontract.DiagramLabelHardLimit)
	return err == nil
}

// layout reads a declaration's layout (Tables 10-D to 10-G): null in auto
// mode, and in manual mode, which only a flowchart has, a layout whose
// positions and routes are each sorted by target, unique, and inside the
// coordinate space. A layout's whole tree passes the closed-object check
// before any rule judges a value in it, the rules on mode and kind included,
// so an omission anywhere in it answers composition_schema_invalid
// (REQ-RC-019b) whatever else is wrong.
func (d *documentDecoder) layout(index int, id string, decl DiagramDecl, value any) *Layout {
	invalid := func(details safeDetails) {
		details.diagramID = id
		d.report(sourceDiagramDecls, index, CodeDiagramLayoutInvalid, details)
	}
	if value == nil {
		if decl.LayoutMode == layoutModeManual {
			invalid(safeDetails{layoutMode: layoutModeManual})
		}
		return nil
	}
	tree, ok := d.layoutShape(index, id, value)
	switch {
	case !ok:
		return nil
	case decl.LayoutMode == layoutModeAuto:
		invalid(safeDetails{layoutMode: layoutModeAuto})
		return nil
	case decl.DiagramKind != diagramKindFlowchart:
		invalid(safeDetails{layoutMode: layoutModeManual})
		return nil
	case tree.layout["schema_id"] != layoutSchemaID:
		invalid(safeDetails{field: "layout.schema_id"})
		return nil
	}
	space, ok := coordinateSpace(tree.space)
	if !ok {
		invalid(safeDetails{field: "layout.coordinate_space"})
		return nil
	}
	return &Layout{
		SchemaID:        layoutSchemaID,
		CoordinateSpace: space,
		NodePositions:   d.nodePositions(id, space, tree.nodes),
		EdgeRoutes:      d.edgeRoutes(id, space, tree.routes),
	}
}

// layoutTree is a layout whose every object passed the closed-object check.
type layoutTree struct {
	layout, space map[string]any
	nodes, routes []map[string]any
}

// layoutShape is the closed-object check of a layout's tree: the layout, its
// coordinate space (Table 10-E), each node position (10-F) and each edge
// route (10-G). It reports every violation in the tree, checking each
// member that is present even when its parent failed, and returns the tree
// only when all of it passed. A member already reported as omitted is not
// reported again.
func (d *documentDecoder) layoutShape(index int, id string, value any) (layoutTree, bool) {
	passed := true
	check := func(array sourceArray, item int, value any, path string, members ...string) map[string]any {
		object, ok := d.layoutObject(array, item, id, value, path, members...)
		passed = passed && ok
		return object
	}
	list := func(array sourceArray, value any, present bool, path string, members ...string) []map[string]any {
		if !present {
			return nil
		}
		items, ok := value.([]any)
		if !ok {
			d.report(array, -1, CodeDiagramLayoutInvalid, safeDetails{diagramID: id, field: path})
			passed = false
			return nil
		}
		objects := make([]map[string]any, len(items))
		for item, value := range items {
			objects[item] = check(array, item, value, path, members...)
		}
		return objects
	}
	var tree layoutTree
	tree.layout = check(sourceDiagramDecls, index, value, "layout", "schema_id", "coordinate_space", "node_positions", "edge_routes")
	object, _ := value.(map[string]any)
	if space, present := object["coordinate_space"]; present {
		tree.space = check(sourceDiagramDecls, index, space, "layout.coordinate_space", "unit", "origin", "width", "height")
	}
	nodes, present := object["node_positions"]
	tree.nodes = list(sourceNodePositions, nodes, present, "layout.node_positions", "target_ref", "x", "y", "width", "height")
	routes, present := object["edge_routes"]
	tree.routes = list(sourceEdgeRoutes, routes, present, "layout.edge_routes", "target_ref", "route_kind", "waypoints")
	// Table 10-H: each waypoint of a route is a closed object too. A
	// waypoints member that is not an array is a value defect the route's
	// rules report.
	for item, route := range tree.routes {
		waypoints, _ := route["waypoints"].([]any)
		for _, waypoint := range waypoints {
			check(sourceEdgeRoutes, item, waypoint, "layout.edge_routes.waypoints", "x", "y")
		}
	}
	return tree, passed
}

// layoutObject applies the closed-object check to a layout object at path.
// An omitted member is a schema failure (REQ-RC-019b); any other defect of
// its shape, an unknown member included, is the layout's own (REQ-RC-063d).
func (d *documentDecoder) layoutObject(array sourceArray, index int, id string, value any, path string, members ...string) (map[string]any, bool) {
	object, violation := closedObject(value, path, members...)
	switch {
	case violation == nil:
		return object, true
	case violation.missing:
		d.report(array, index, CodeSchemaInvalid, safeDetails{diagramID: id, field: violation.field})
	default:
		d.report(array, index, CodeDiagramLayoutInvalid, safeDetails{diagramID: id, field: path})
	}
	return nil, false
}

// coordinateSpace reads a closed Table 10-E object.
func coordinateSpace(object map[string]any) (CoordinateSpace, bool) {
	width, widthOK := integer(object["width"])
	height, heightOK := integer(object["height"])
	space := CoordinateSpace{Unit: layoutUnit, Origin: layoutOrigin, Width: width, Height: height}
	return space, object["unit"] == layoutUnit && object["origin"] == layoutOrigin &&
		widthOK && heightOK && width >= 1 && height >= 1 && width <= layoutMaxCoordinate && height <= layoutMaxCoordinate
}

// layoutTargets checks one layout list's targets: non-empty, unique and in
// ascending byte order. It returns the code of the first defect, if any.
type layoutTargets struct {
	seen     map[string]struct{}
	previous string
}

func (t *layoutTargets) check(target string) ValidationCode {
	_, repeated := t.seen[target]
	previous := t.previous
	t.seen[target], t.previous = struct{}{}, target
	switch {
	case target == "":
		return CodeDiagramLayoutUnknownTarget
	case repeated:
		return CodeDiagramLayoutDuplicateTarget
	case target < previous:
		return CodeDiagramLayoutInvalid
	}
	return codeNone
}

// nodePositions applies the value rules to node positions that passed the
// closed-object check.
func (d *documentDecoder) nodePositions(id string, space CoordinateSpace, objects []map[string]any) []NodePosition {
	const path = "layout.node_positions"
	positions := make([]NodePosition, 0, len(objects))
	targets := layoutTargets{seen: map[string]struct{}{}}
	for index, object := range objects {
		target, targetOK := object["target_ref"].(string)
		x, xOK := integer(object["x"])
		y, yOK := integer(object["y"])
		width, widthOK := integer(object["width"])
		height, heightOK := integer(object["height"])
		if !targetOK || !xOK || !yOK || !widthOK || !heightOK {
			d.report(sourceNodePositions, index, CodeDiagramLayoutInvalid, safeDetails{diagramID: id, field: path})
			continue
		}
		position := NodePosition{TargetRef: target, X: x, Y: y, Width: width, Height: height}
		code := targets.check(target)
		if code == codeNone && !position.within(space) {
			code = CodeDiagramLayoutInvalid
		}
		if code != codeNone {
			d.report(sourceNodePositions, index, code, safeDetails{diagramID: id, targetRef: target})
		}
		positions = append(positions, position)
	}
	return positions
}

func (p NodePosition) within(space CoordinateSpace) bool {
	return p.X >= 0 && p.Y >= 0 && p.Width >= 1 && p.Height >= 1 && p.Width <= space.Width && p.Height <= space.Height &&
		p.X <= space.Width-p.Width && p.Y <= space.Height-p.Height
}

func (p Point) within(space CoordinateSpace) bool {
	return p.X >= 0 && p.Y >= 0 && p.X <= space.Width && p.Y <= space.Height
}

// edgeRoutes applies the value rules to edge routes that passed the
// closed-object check.
func (d *documentDecoder) edgeRoutes(id string, space CoordinateSpace, objects []map[string]any) []EdgeRoute {
	const path = "layout.edge_routes"
	routes := make([]EdgeRoute, 0, len(objects))
	targets := layoutTargets{seen: map[string]struct{}{}}
	for index, object := range objects {
		target, targetOK := object["target_ref"].(string)
		waypoints, waypointsOK := points(object["waypoints"])
		if !targetOK || object["route_kind"] != layoutRouteKind || !waypointsOK {
			d.report(sourceEdgeRoutes, index, CodeDiagramLayoutInvalid, safeDetails{diagramID: id, field: path})
			continue
		}
		code := targets.check(target)
		if code == codeNone && len(waypoints) > layoutMaxWaypoints {
			code = CodeDiagramLayoutInvalid
		}
		for _, point := range waypoints {
			if code == codeNone && !point.within(space) {
				code = CodeDiagramLayoutInvalid
			}
		}
		if code != codeNone {
			d.report(sourceEdgeRoutes, index, code, safeDetails{diagramID: id, targetRef: target})
		}
		routes = append(routes, EdgeRoute{TargetRef: target, RouteKind: layoutRouteKind, Waypoints: waypoints})
	}
	return routes
}

// points reads the waypoints of an edge route whose tree passed the
// closed-object check, so each waypoint holds exactly x and y (Table 10-H).
// A waypoints member that is not an array, or a coordinate that is not an
// integer, is the layout's own defect.
func points(value any) ([]Point, bool) {
	items, ok := value.([]any)
	if !ok {
		return nil, false
	}
	out := make([]Point, 0, len(items))
	for _, item := range items {
		object, _ := item.(map[string]any)
		x, xOK := integer(object["x"])
		y, yOK := integer(object["y"])
		if !xOK || !yOK {
			return nil, false
		}
		out = append(out, Point{X: x, Y: y})
	}
	return out, true
}

// Operations (§11).

var operationMembers = []string{"op_id", "op_kind", "on_unresolved", "payload"}

func (d *documentDecoder) operations(value any) []Operation {
	items := d.items(value, sourceDeckOps, "deck_ops")
	ops := make([]Operation, 0, len(items))
	ids := map[string]struct{}{}
	inserted := map[string]struct{}{}
	for index, item := range items {
		if op, ok := d.operation(index, item, ids, inserted); ok {
			ops = append(ops, op)
		}
	}
	return ops
}

func (d *documentDecoder) operation(index int, item any, ids, inserted map[string]struct{}) (Operation, bool) {
	attributed, _ := item.(map[string]any)
	id, idOK := identifier(attributed["op_id"])
	owner := safeDetails{compositionOpID: id}
	report := func(code ValidationCode, details safeDetails) {
		details.compositionOpID = id
		d.report(sourceDeckOps, index, code, details)
	}
	schema := func(field string) {
		report(CodeSchemaInvalid, safeDetails{field: field})
	}
	object, violation := closedObject(item, "", operationMembers...)
	if violation != nil {
		schema(violation.fieldOr("deck_ops"))
		return Operation{}, false
	}
	op := Operation{OpID: id}
	op.OpKind, _ = object["op_kind"].(string)
	op.OnUnresolved, _ = object["on_unresolved"].(string)
	members, known := operationPayloadMembers[op.OpKind]
	if field := firstFailing(
		memberCheck{"op_id", idOK},
		memberCheck{"op_kind", known},
		memberCheck{"on_unresolved", op.OnUnresolved == "fail" || op.OnUnresolved == "drop"},
	); field != "" {
		schema(field)
		return Operation{}, false
	}
	// Table 11-B: each op_kind's payload is its own closed object.
	payload, violation := closedObject(object["payload"], "payload", members...)
	if violation != nil {
		schema(violation.field)
		return Operation{}, false
	}
	if _, repeated := ids[id]; repeated {
		report(CodeDuplicateID, safeDetails{})
	}
	ids[id] = struct{}{}
	for _, member := range members {
		value := payload[member]
		path := "payload." + member
		ok := true
		field := ""
		switch member {
		case "section_anchor":
			var anchor SectionAnchor
			if anchor, field = sectionAnchor(value, path); field == "" {
				op.Payload.SectionAnchor = &anchor
			}
		case "block_anchor":
			var anchor BlockAnchor
			if anchor, field = blockAnchor(value, path); field == "" {
				op.Payload.BlockAnchor = &anchor
			}
		case "diagram_anchor":
			var anchor DiagramAnchor
			if anchor, field = diagramAnchor(value, path); field == "" {
				op.Payload.DiagramAnchor = &anchor
			}
		case "section_anchors":
			op.Payload.SectionAnchors, field = sectionAnchors(value, path)
		case "layout_id":
			op.Payload.LayoutID, ok = identifier(value)
		case "position":
			op.Payload.Position, _ = value.(string)
			ok = op.Payload.Position == "before" || op.Payload.Position == "after"
		case "click_profile":
			op.Payload.ClickProfile, _ = value.(string)
			ok = op.Payload.ClickProfile == "none" || op.Payload.ClickProfile == "reveal_blocks" || op.Payload.ClickProfile == "reveal_list_items"
		case "authored_text_ref":
			// REQ-RC-055: the reference names an authored text of the role
			// the operation sets.
			ref, _ := value.(string)
			op.Payload.AuthoredTextRef = ref
			if ref == "" || d.roles[ref] != operationTextRoles[op.OpKind] {
				report(CodeSchemaInvalid, safeDetails{authoredTextID: ref, field: "payload.authored_text_ref"})
			}
		case "label_overrides":
			// Table 11-C: an override operation overrides at least one label.
			if items, isArray := value.([]any); isArray && len(items) == 0 {
				ok = false
				break
			}
			op.Payload.LabelOverrides = d.labelOverrides(value, path, sourceDeckOps, index, owner)
		}
		if !ok {
			field = path
		}
		if field != "" {
			schema(field)
		}
	}
	// REQ-RC-071a and Table 11-D: insert_diagram_slide names a
	// composition-owned declaration, at most once; exclude_diagram names a
	// template-owned one.
	if anchor := op.Payload.DiagramAnchor; anchor != nil && (op.OpKind == "insert_diagram_slide" || op.OpKind == "exclude_diagram") {
		_, owned := d.declIDs[anchor.DeclarationID]
		_, repeated := inserted[anchor.DeclarationID]
		switch {
		case op.OpKind == "insert_diagram_slide" && !owned, op.OpKind == "exclude_diagram" && owned:
			report(CodeSchemaInvalid, safeDetails{diagramID: anchor.DeclarationID, field: "payload.diagram_anchor"})
		case op.OpKind == "insert_diagram_slide" && repeated:
			report(CodeDuplicateDiagramInsert, safeDetails{diagramID: anchor.DeclarationID})
		}
		if op.OpKind == "insert_diagram_slide" {
			inserted[anchor.DeclarationID] = struct{}{}
		}
	}
	return op, true
}

// Anchors (Table 8-A). Each anchor field holds its own anchor kind. A reader
// returns the anchor and the path of its first failing member, "" when it
// passed: the closed-object check first, then the members' values in table
// order.

func sectionAnchor(value any, path string) (SectionAnchor, string) {
	object, violation := closedObject(value, path, "anchor_kind", "template_section_decl_id", "expansion_key")
	if violation != nil {
		return SectionAnchor{}, violation.field
	}
	decl, declOK := identifier(object["template_section_decl_id"])
	key, keyOK := nullableString(object["expansion_key"])
	return SectionAnchor{AnchorKind: "section_anchor", DeclarationID: decl, ExpansionKey: key}, firstFailing(
		memberCheck{path + ".anchor_kind", object["anchor_kind"] == "section_anchor"},
		memberCheck{path + ".template_section_decl_id", declOK},
		memberCheck{path + ".expansion_key", keyOK && (key == nil || *key != "")},
	)
}

// sectionAnchors reads reorder_sections' non-empty list of distinct anchors.
// An empty or repeating list is named by its own path.
func sectionAnchors(value any, path string) ([]SectionAnchor, string) {
	items, ok := value.([]any)
	if !ok || len(items) == 0 {
		return nil, path
	}
	type identity struct {
		decl  string
		keyed bool
		key   string
	}
	anchors := make([]SectionAnchor, 0, len(items))
	seen := map[identity]struct{}{}
	for _, item := range items {
		anchor, field := sectionAnchor(item, path)
		if field != "" {
			return nil, field
		}
		key := identity{decl: anchor.DeclarationID, keyed: anchor.ExpansionKey != nil}
		if anchor.ExpansionKey != nil {
			key.key = *anchor.ExpansionKey
		}
		if _, repeated := seen[key]; repeated {
			return nil, path
		}
		seen[key] = struct{}{}
		anchors = append(anchors, anchor)
	}
	return anchors, ""
}

func recordAnchor(value any, path string) (RecordAnchor, string) {
	object, violation := closedObject(value, path, "anchor_kind", "record_id")
	if violation != nil {
		return RecordAnchor{}, violation.field
	}
	record, recordOK := identifier(object["record_id"])
	return RecordAnchor{AnchorKind: "record_anchor", RecordID: record}, firstFailing(
		memberCheck{path + ".anchor_kind", object["anchor_kind"] == "record_anchor"},
		memberCheck{path + ".record_id", recordOK},
	)
}

func blockAnchor(value any, path string) (BlockAnchor, string) {
	object, violation := closedObject(value, path, "anchor_kind", "section_anchor", "block_kind", "record_anchor")
	if violation != nil {
		return BlockAnchor{}, violation.field
	}
	if object["anchor_kind"] != "block_anchor" {
		return BlockAnchor{}, path + ".anchor_kind"
	}
	section, field := sectionAnchor(object["section_anchor"], path+".section_anchor")
	if field != "" {
		return BlockAnchor{}, field
	}
	kind, kindOK := identifier(object["block_kind"])
	if !kindOK {
		return BlockAnchor{}, path + ".block_kind"
	}
	anchor := BlockAnchor{AnchorKind: "block_anchor", SectionAnchor: section, BlockKind: kind}
	if object["record_anchor"] != nil {
		record, field := recordAnchor(object["record_anchor"], path+".record_anchor")
		if field != "" {
			return BlockAnchor{}, field
		}
		anchor.RecordAnchor = &record
	}
	return anchor, ""
}

func diagramAnchor(value any, path string) (DiagramAnchor, string) {
	object, violation := closedObject(value, path, "anchor_kind", "decl_id")
	if violation != nil {
		return DiagramAnchor{}, violation.field
	}
	decl, declOK := identifier(object["decl_id"])
	return DiagramAnchor{AnchorKind: "diagram_anchor", DeclarationID: decl}, firstFailing(
		memberCheck{path + ".anchor_kind", object["anchor_kind"] == "diagram_anchor"},
		memberCheck{path + ".decl_id", declOK},
	)
}

// Member readers.

// memberViolation is a closed-object check failure. field is the member path
// to name: the missing member's, or, for a value that is not an object or
// holds a member outside its table, the value's own. An unknown member's name
// is the client's text, never a schema path, so it is not named.
type memberViolation struct {
	field   string
	missing bool // a required member is absent (REQ-RC-019b)
}

// fieldOr names whole when the violation is the item itself, which has no
// path of its own inside the item.
func (v *memberViolation) fieldOr(whole string) string {
	if v.field == "" {
		return whole
	}
	return v.field
}

// closedObject is the closed-object check of every object in Tables 7-A,
// 8-A, 10-A to 10-H and 11-A and every Table 11-B payload (REQ-RC-019b, 044,
// 060, 064, 065): value is an object holding exactly the named members. path
// is the value's member path inside its item, "" for the item itself. The
// first missing member, in the order given, is named before an unknown one.
// Rules that judge member values run only on an object that passed.
func closedObject(value any, path string, members ...string) (map[string]any, *memberViolation) {
	object, ok := value.(map[string]any)
	if !ok {
		return nil, &memberViolation{field: path}
	}
	for _, member := range members {
		if _, present := object[member]; !present {
			field := member
			if path != "" {
				field = path + "." + member
			}
			return nil, &memberViolation{field: field, missing: true}
		}
	}
	if len(object) != len(members) {
		return nil, &memberViolation{field: path}
	}
	return object, nil
}

// memberCheck is one member's value rule after the closed-object check.
type memberCheck struct {
	field string
	ok    bool
}

// firstFailing names the first member, in table order, whose value fails
// its rule, or "" when every one passes.
func firstFailing(checks ...memberCheck) string {
	for _, check := range checks {
		if !check.ok {
			return check.field
		}
	}
	return ""
}

// identifier reads a string in Reporting's identifier grammar (Table 4-C).
func identifier(value any) (string, bool) {
	text, ok := value.(string)
	return text, ok && textcontract.ValidIdentifier(text)
}

// nullableString reads a member that is a string or null.
func nullableString(value any) (*string, bool) {
	if value == nil {
		return nil, true
	}
	text, ok := value.(string)
	if !ok {
		return nil, false
	}
	return &text, true
}

// integer reads a JSON integer written without a fraction or exponent.
func integer(value any) (int, bool) {
	number, ok := value.(json.Number)
	if !ok {
		return 0, false
	}
	parsed, err := strconv.Atoi(number.String())
	return parsed, err == nil
}
