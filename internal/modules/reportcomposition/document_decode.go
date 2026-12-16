package reportcomposition

import (
	"encoding/json"
	"strconv"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/diagramcontract"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
	strictjson "github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// decodeDocument is the one reader of composition content. It reads the
// three arrays of a document, given as values strictjson.DecodeStrict
// produced, into a Document and applies the local rules of §§9 to 11. It
// returns every finding in Table 12-D1 order; the Document is usable only
// when there are none. Requests, stored drafts and retained sources all pass
// through it.
//
// An item whose own members are malformed gets one schema finding and is not
// read further. Rules then report at most one finding per item member, so the
// number of findings is bounded by the size of the document.
func decodeDocument(deckOps, diagramDecls, authoredTexts any) (Document, []compositionFinding) {
	d := documentDecoder{roles: map[string]string{}, declIDs: map[string]struct{}{}}
	document := Document{
		AuthoredTexts: d.authoredTexts(authoredTexts),
		DiagramDecls:  d.diagramDecls(diagramDecls),
	}
	document.DeckOps = d.operations(deckOps)
	sortCompositionFindings(d.findings)
	return document, d.findings
}

// storedDraftArrays reads a stored draft's three arrays for the document
// reader. A draft that is not an object of exactly those members yields at
// least one nil array, which the reader reports as malformed.
func storedDraftArrays(draft json.RawMessage) (deckOps, diagramDecls, authoredTexts any) {
	value, err := strictjson.DecodeStrict(draft)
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
	findings []compositionFinding
	roles    map[string]string   // text_role of each admitted authored text, by id
	declIDs  map[string]struct{} // every declaration id that is a valid identifier
}

// report records a finding at a source array position; index -1 is the
// array itself.
func (d *documentDecoder) report(array sourceArray, index int, code ValidationCode, details map[string]any) {
	d.findings = append(d.findings, compositionIssueAt(array, index)(code, details))
}

// items reads one of the document's arrays.
func (d *documentDecoder) items(value any, array sourceArray, field string) []any {
	items, ok := value.([]any)
	if !ok {
		d.report(array, -1, CodeSchemaInvalid, map[string]any{"field": field})
	}
	return items
}

// Authored texts (§9).

var authoredTextMembers = []string{"authored_text_id", "text_role", "body", "disclosure_partition_ref"}

func (d *documentDecoder) authoredTexts(value any) []AuthoredText {
	items := d.items(value, sourceAuthoredTexts, "authored_texts")
	texts := make([]AuthoredText, 0, len(items))
	for index, item := range items {
		object, _ := item.(map[string]any)
		id, idOK := identifier(object["authored_text_id"])
		report := func(code ValidationCode, details map[string]any) {
			details["authored_text_id"] = id
			d.report(sourceAuthoredTexts, index, code, details)
		}
		if !hasMembers(object, authoredTextMembers...) {
			report(CodeSchemaInvalid, map[string]any{"field": "authored_texts"})
			continue
		}
		role, _ := object["text_role"].(string)
		body, bodyOK := object["body"].(string)
		partition, _ := object["disclosure_partition_ref"].(string)
		if !idOK || !validTextRole(role) || !bodyOK || !norm.NFC.IsNormalString(body) || !textcontract.ValidAuthoredPartitionRef(partition) {
			report(CodeSchemaInvalid, map[string]any{})
			continue
		}
		if _, repeated := d.roles[id]; repeated {
			report(CodeDuplicateID, map[string]any{})
		} else {
			d.roles[id] = role
		}
		if code := authoredBodyCode(role, body); code != codeNone {
			report(code, map[string]any{})
		}
		texts = append(texts, AuthoredText{AuthoredTextID: id, TextRole: role, Body: body, DisclosurePartitionRef: partition})
	}
	return texts
}

func validTextRole(role string) bool {
	return role == textRoleTitle || role == textRoleSpeakerNotes || role == textRoleAuthored
}

// authoredBodyCode applies §9 to an NFC body: it is not blank, holds no
// control character but LF (and none in a title), stays within Reporting's
// hard limit for its role, and every subject placeholder is well formed
// (REQ-RC-057). Reporting applies the operative limit its template declares.
func authoredBodyCode(role string, body string) ValidationCode {
	code, limit := CodeAuthoredTextLimitExceeded, textcontract.AuthoredTextHardLimit
	switch role {
	case textRoleTitle:
		code, limit = CodeAuthoredTitleLimitExceeded, textcontract.AuthoredTitleHardLimit
	case textRoleSpeakerNotes:
		limit = textcontract.SpeakerNotesHardLimit
	}
	if strings.TrimSpace(body) == "" || utf8.RuneCountInString(body) > limit {
		return code
	}
	for _, r := range body {
		if r < 0x20 && (r != '\n' || role == textRoleTitle) || r >= 0x7f && r <= 0x9f {
			return code
		}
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
	object, _ := item.(map[string]any)
	id, idOK := identifier(object["decl_id"])
	owner := map[string]any{"diagram_id": id}
	report := func(code ValidationCode, field string) {
		details := map[string]any{"diagram_id": id}
		if field != "" {
			details["field"] = field
		}
		d.report(sourceDiagramDecls, index, code, details)
	}
	if idOK {
		if _, repeated := d.declIDs[id]; repeated {
			report(CodeDuplicateID, "")
		}
		d.declIDs[id] = struct{}{}
	}
	if hasRawSourceMember(object) {
		report(CodeRawGeneratedSourceInvalid, "")
		return DiagramDecl{}, false
	}
	if !hasMembers(object, diagramDeclMembers...) {
		report(CodeSchemaInvalid, "diagram_decls")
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
	switch {
	case !idOK:
		report(CodeSchemaInvalid, "decl_id")
	case decl.DiagramKind != diagramKindFlowchart && decl.DiagramKind != diagramKindSequence:
		report(CodeSchemaInvalid, "diagram_kind")
	case decl.DiagramSourceKind != diagramSourceGraph && decl.DiagramSourceKind != diagramSourceTimeline:
		report(CodeSchemaInvalid, "diagram_source_kind")
	case !graphViewOK || (decl.DiagramSourceKind == diagramSourceGraph) != (graphView != nil) || graphView != nil && !textcontract.ValidIdentifier(*graphView):
		report(CodeSchemaInvalid, "source_graph_view_id")
	case !replacesOK:
		report(CodeSchemaInvalid, "replaces_decl_id")
	case ruleErr != nil || !rule.CompatibleSource(decl.DiagramSourceKind):
		report(CodeSchemaInvalid, "selection_rule")
	case decl.LayoutMode != layoutModeAuto && decl.LayoutMode != layoutModeManual:
		report(CodeSchemaInvalid, "layout_mode")
	default:
		decl.LabelOverrides = d.labelOverrides(object["label_overrides"], sourceDiagramDecls, index, owner)
		// REQ-RC-061: a declaration replaces only the template declaration
		// of its own id.
		if replaces != nil && *replaces != id {
			report(CodeReplacementTargetMissing, "")
		}
		decl.Layout = d.layout(index, id, decl, object["layout"])
		return decl, true
	}
	return DiagramDecl{}, false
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

// labelOverrides reads the label overrides of a declaration or of an
// override_diagram_labels operation (Tables 10-B and 10-C).
func (d *documentDecoder) labelOverrides(value any, array sourceArray, index int, owner map[string]any) []LabelOverride {
	report := func(code ValidationCode, extra ...string) {
		details := map[string]any{}
		for key, value := range owner {
			details[key] = value
		}
		for i := 0; i+1 < len(extra); i += 2 {
			details[extra[i]] = extra[i+1]
		}
		d.report(array, index, code, details)
	}
	items, ok := value.([]any)
	if !ok {
		report(CodeSchemaInvalid, "field", "label_overrides")
		return nil
	}
	overrides := make([]LabelOverride, 0, len(items))
	seen := map[LabelTarget]struct{}{}
	for _, item := range items {
		object, _ := item.(map[string]any)
		if !hasMembers(object, "target", "label") {
			report(CodeSchemaInvalid, "field", "label_overrides")
			continue
		}
		// The target's shape and closed tokens are schema (Table 6-A2's first
		// row); the label's own constraints are the override's.
		target, _ := object["target"].(map[string]any)
		kind, _ := target["target_kind"].(string)
		ref, refOK := target["ref"].(string)
		label, labelOK := object["label"].(string)
		if !hasMembers(target, "target_kind", "ref") || (kind != "vertex" && kind != "edge") || !refOK || !labelOK {
			report(CodeSchemaInvalid, "field", "label_overrides")
			continue
		}
		if !validOverrideLabel(label) {
			report(CodeDiagramLabelOverrideInvalid)
			continue
		}
		override := LabelOverride{Target: LabelTarget{Kind: kind, Ref: ref}, Label: label}
		_, repeated := seen[override.Target]
		switch {
		case ref == "":
			report(CodeDiagramSelectionMissingRef)
		case repeated:
			report(CodeDiagramLabelOverrideInvalid, "target_ref", ref)
		}
		seen[override.Target] = struct{}{}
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
// coordinate space.
func (d *documentDecoder) layout(index int, id string, decl DiagramDecl, value any) *Layout {
	invalid := func(details map[string]any) {
		details["diagram_id"] = id
		d.report(sourceDiagramDecls, index, CodeDiagramLayoutInvalid, details)
	}
	if decl.LayoutMode == layoutModeAuto {
		if value != nil {
			invalid(map[string]any{"layout_mode": layoutModeAuto})
		}
		return nil
	}
	if decl.DiagramKind != diagramKindFlowchart {
		invalid(map[string]any{"layout_mode": layoutModeManual})
		return nil
	}
	object, _ := value.(map[string]any)
	if !hasMembers(object, "schema_id", "coordinate_space", "node_positions", "edge_routes") || object["schema_id"] != layoutSchemaID {
		invalid(map[string]any{"layout_mode": layoutModeManual})
		return nil
	}
	space, ok := coordinateSpace(object["coordinate_space"])
	if !ok {
		invalid(map[string]any{"field": "coordinate_space"})
		return nil
	}
	return &Layout{
		SchemaID:        layoutSchemaID,
		CoordinateSpace: space,
		NodePositions:   d.nodePositions(id, space, object["node_positions"]),
		EdgeRoutes:      d.edgeRoutes(id, space, object["edge_routes"]),
	}
}

func coordinateSpace(value any) (CoordinateSpace, bool) {
	object, _ := value.(map[string]any)
	width, widthOK := integer(object["width"])
	height, heightOK := integer(object["height"])
	space := CoordinateSpace{Unit: layoutUnit, Origin: layoutOrigin, Width: width, Height: height}
	return space, hasMembers(object, "unit", "origin", "width", "height") && object["unit"] == layoutUnit && object["origin"] == layoutOrigin &&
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

func (d *documentDecoder) nodePositions(id string, space CoordinateSpace, value any) []NodePosition {
	items, ok := value.([]any)
	if !ok {
		d.report(sourceNodePositions, -1, CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "field": "node_positions"})
		return nil
	}
	positions := make([]NodePosition, 0, len(items))
	targets := layoutTargets{seen: map[string]struct{}{}}
	for index, item := range items {
		object, _ := item.(map[string]any)
		target, targetOK := object["target_ref"].(string)
		x, xOK := integer(object["x"])
		y, yOK := integer(object["y"])
		width, widthOK := integer(object["width"])
		height, heightOK := integer(object["height"])
		if !hasMembers(object, "target_ref", "x", "y", "width", "height") || !targetOK || !xOK || !yOK || !widthOK || !heightOK {
			d.report(sourceNodePositions, index, CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "field": "node_positions"})
			continue
		}
		position := NodePosition{TargetRef: target, X: x, Y: y, Width: width, Height: height}
		code := targets.check(target)
		if code == codeNone && !position.within(space) {
			code = CodeDiagramLayoutInvalid
		}
		if code != codeNone {
			d.report(sourceNodePositions, index, code, map[string]any{"diagram_id": id, "target_ref": target})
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

func (d *documentDecoder) edgeRoutes(id string, space CoordinateSpace, value any) []EdgeRoute {
	items, ok := value.([]any)
	if !ok {
		d.report(sourceEdgeRoutes, -1, CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "field": "edge_routes"})
		return nil
	}
	routes := make([]EdgeRoute, 0, len(items))
	targets := layoutTargets{seen: map[string]struct{}{}}
	for index, item := range items {
		object, _ := item.(map[string]any)
		target, targetOK := object["target_ref"].(string)
		waypoints, waypointsOK := points(object["waypoints"])
		if !hasMembers(object, "target_ref", "route_kind", "waypoints") || !targetOK || object["route_kind"] != layoutRouteKind || !waypointsOK {
			d.report(sourceEdgeRoutes, index, CodeDiagramLayoutInvalid, map[string]any{"diagram_id": id, "field": "edge_routes"})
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
			d.report(sourceEdgeRoutes, index, code, map[string]any{"diagram_id": id, "target_ref": target})
		}
		routes = append(routes, EdgeRoute{TargetRef: target, RouteKind: layoutRouteKind, Waypoints: waypoints})
	}
	return routes
}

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
		if !hasMembers(object, "x", "y") || !xOK || !yOK {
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
	object, _ := item.(map[string]any)
	id, idOK := identifier(object["op_id"])
	owner := map[string]any{"composition_op_id": id}
	report := func(code ValidationCode, key, value string) {
		details := map[string]any{"composition_op_id": id}
		if key != "" {
			details[key] = value
		}
		d.report(sourceDeckOps, index, code, details)
	}
	if !hasMembers(object, operationMembers...) {
		report(CodeSchemaInvalid, "field", "deck_ops")
		return Operation{}, false
	}
	op := Operation{OpID: id}
	op.OpKind, _ = object["op_kind"].(string)
	op.OnUnresolved, _ = object["on_unresolved"].(string)
	members, known := operationPayloadMembers[op.OpKind]
	payload, _ := object["payload"].(map[string]any)
	switch {
	case !idOK:
		report(CodeSchemaInvalid, "field", "op_id")
		return Operation{}, false
	case !known:
		report(CodeSchemaInvalid, "field", "op_kind")
		return Operation{}, false
	case op.OnUnresolved != "fail" && op.OnUnresolved != "drop":
		report(CodeSchemaInvalid, "field", "on_unresolved")
		return Operation{}, false
	case !hasMembers(payload, members...):
		report(CodeSchemaInvalid, "field", "payload")
		return Operation{}, false
	}
	if _, repeated := ids[id]; repeated {
		report(CodeDuplicateID, "", "")
	}
	ids[id] = struct{}{}
	for _, member := range members {
		value := payload[member]
		ok := true
		switch member {
		case "section_anchor":
			anchor, valid := sectionAnchor(value)
			op.Payload.SectionAnchor, ok = &anchor, valid
		case "block_anchor":
			anchor, valid := blockAnchor(value)
			op.Payload.BlockAnchor, ok = &anchor, valid
		case "diagram_anchor":
			var anchor DiagramAnchor
			if anchor, ok = diagramAnchor(value); ok {
				op.Payload.DiagramAnchor = &anchor
			}
		case "section_anchors":
			op.Payload.SectionAnchors, ok = sectionAnchors(value)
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
				report(CodeSchemaInvalid, "authored_text_id", ref)
			}
		case "label_overrides":
			// Table 11-C: an override operation overrides at least one label.
			if items, isArray := value.([]any); isArray && len(items) == 0 {
				ok = false
				break
			}
			op.Payload.LabelOverrides = d.labelOverrides(value, sourceDeckOps, index, owner)
		}
		if !ok {
			report(CodeSchemaInvalid, "field", member)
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
			report(CodeSchemaInvalid, "diagram_id", anchor.DeclarationID)
		case op.OpKind == "insert_diagram_slide" && repeated:
			report(CodeDuplicateDiagramInsert, "diagram_id", anchor.DeclarationID)
		}
		if op.OpKind == "insert_diagram_slide" {
			inserted[anchor.DeclarationID] = struct{}{}
		}
	}
	return op, true
}

// Anchors (Table 8-A). Each anchor field holds its own anchor kind.

func sectionAnchor(value any) (SectionAnchor, bool) {
	object, _ := value.(map[string]any)
	decl, declOK := identifier(object["template_section_decl_id"])
	key, keyOK := nullableString(object["expansion_key"])
	anchor := SectionAnchor{AnchorKind: "section_anchor", DeclarationID: decl, ExpansionKey: key}
	return anchor, hasMembers(object, "anchor_kind", "template_section_decl_id", "expansion_key") && object["anchor_kind"] == "section_anchor" &&
		declOK && keyOK && (key == nil || *key != "")
}

// sectionAnchors reads reorder_sections' non-empty list of distinct anchors.
func sectionAnchors(value any) ([]SectionAnchor, bool) {
	items, ok := value.([]any)
	if !ok || len(items) == 0 {
		return nil, false
	}
	type identity struct {
		decl  string
		keyed bool
		key   string
	}
	anchors := make([]SectionAnchor, 0, len(items))
	seen := map[identity]struct{}{}
	for _, item := range items {
		anchor, valid := sectionAnchor(item)
		key := identity{decl: anchor.DeclarationID, keyed: anchor.ExpansionKey != nil}
		if anchor.ExpansionKey != nil {
			key.key = *anchor.ExpansionKey
		}
		if _, repeated := seen[key]; !valid || repeated {
			return nil, false
		}
		seen[key] = struct{}{}
		anchors = append(anchors, anchor)
	}
	return anchors, true
}

func recordAnchor(value any) (RecordAnchor, bool) {
	object, _ := value.(map[string]any)
	record, recordOK := identifier(object["record_id"])
	return RecordAnchor{AnchorKind: "record_anchor", RecordID: record},
		hasMembers(object, "anchor_kind", "record_id") && object["anchor_kind"] == "record_anchor" && recordOK
}

func blockAnchor(value any) (BlockAnchor, bool) {
	object, _ := value.(map[string]any)
	section, sectionOK := sectionAnchor(object["section_anchor"])
	kind, kindOK := identifier(object["block_kind"])
	anchor := BlockAnchor{AnchorKind: "block_anchor", SectionAnchor: section, BlockKind: kind}
	recordOK := true
	if object["record_anchor"] != nil {
		record, valid := recordAnchor(object["record_anchor"])
		anchor.RecordAnchor, recordOK = &record, valid
	}
	return anchor, hasMembers(object, "anchor_kind", "section_anchor", "block_kind", "record_anchor") && object["anchor_kind"] == "block_anchor" &&
		sectionOK && kindOK && recordOK
}

func diagramAnchor(value any) (DiagramAnchor, bool) {
	object, _ := value.(map[string]any)
	decl, declOK := identifier(object["decl_id"])
	return DiagramAnchor{AnchorKind: "diagram_anchor", DeclarationID: decl},
		hasMembers(object, "anchor_kind", "decl_id") && object["anchor_kind"] == "diagram_anchor" && declOK
}

// Member readers.

// hasMembers reports whether object holds exactly the named members.
func hasMembers(object map[string]any, names ...string) bool {
	if object == nil || len(object) != len(names) {
		return false
	}
	for _, name := range names {
		if _, ok := object[name]; !ok {
			return false
		}
	}
	return true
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
