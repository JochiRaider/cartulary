package reportcomposition

import (
	"encoding/json"
)

// operationPayloadMembers is Table 11-B: each op_kind and its required
// payload members, which are also the only members its payload admits.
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

func validateCompositionOps(raw json.RawMessage, authoredRoles map[string]string, diagramIDs map[string]struct{}) []compositionFinding {
	items, issues := decodeObjectArray(raw, "deck_ops")
	if len(issues) > 0 {
		return attributeCompositionFindings(issues, 0, -1)
	}
	issues = append(issues, duplicateIDIssuesFromItems(items, "op_id", "composition_op_id", 0)...)
	textRoles := map[string]string{
		"override_title":        "title_override",
		"set_speaker_notes":     "speaker_notes",
		"insert_authored_block": "authored_text",
	}
	inserted := map[string]struct{}{}
	for index, item := range items {
		issue := compositionIssueAt(0, index)
		if !objectHasOnly(item, "op_id", "op_kind", "on_unresolved", "payload") {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"field": "deck_ops"}))
			continue
		}
		opID, _ := item["op_id"].(string)
		opKind, ok := item["op_kind"].(string)
		if !validCompositionIdentifier(opID) || !ok || opKind == "" {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID}))
			continue
		}
		if onUnresolved, ok := item["on_unresolved"]; ok && onUnresolved != "fail" && onUnresolved != "drop" {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": "on_unresolved"}))
		}
		required, ok := operationPayloadMembers[opKind]
		if !ok {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": "op_kind"}))
			continue
		}
		payload, ok := item["payload"].(map[string]any)
		if !ok || !objectHasOnly(payload, required...) || !objectHasRequired(payload, required...) {
			issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": "payload"}))
			continue
		}
		for key, value := range payload {
			switch key {
			case "section_anchor", "block_anchor", "diagram_anchor":
				// Each anchor field holds its own anchor kind (Table 11-B).
				if code := validateAnchorObject(value, key); code != codeNone {
					issues = append(issues, issue(code, map[string]any{"composition_op_id": opID, "field": key}))
				}
			case "section_anchors":
				anchors, ok := value.([]any)
				if !ok || len(anchors) == 0 {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
					continue
				}
				seen := map[string]struct{}{}
				for _, anchor := range anchors {
					if code := validateAnchorObject(anchor, "section_anchor"); code != codeNone {
						issues = append(issues, issue(code, map[string]any{"composition_op_id": opID, "field": key}))
					}
					canonical, _ := canonicalJSON(anchor)
					if _, ok := seen[string(canonical)]; ok {
						issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
					}
					seen[string(canonical)] = struct{}{}
				}
			case "authored_text_ref":
				ref, ok := value.(string)
				wantRole := textRoles[opKind]
				if !ok || ref == "" || authoredRoles[ref] != wantRole {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "authored_text_id": ref}))
				}
			case "position":
				if value != "before" && value != "after" {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
				}
			case "click_profile":
				if value != "none" && value != "reveal_blocks" && value != "reveal_list_items" {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
				}
			case "label_overrides":
				// Table 11-C: an override operation overrides at least one label.
				if overrides, ok := value.([]any); ok && len(overrides) == 0 {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
					continue
				}
				if labelIssues := validateLabelOverrides(value, opID); len(labelIssues) > 0 {
					issues = append(issues, attributeCompositionFindings(labelIssues, 0, index)...)
				}
			case "layout_id":
				if !validCompositionIdentifier(value) {
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "field": key}))
				}
			}
		}
		// REQ-RC-071a and Table 11-D: insert_diagram_slide names a
		// composition-owned declaration, at most once; exclude_diagram names
		// a template-owned one.
		if anchor, ok := payload["diagram_anchor"].(map[string]any); ok && (opKind == "insert_diagram_slide" || opKind == "exclude_diagram") {
			if declID, _ := anchor["decl_id"].(string); validCompositionIdentifier(declID) {
				_, owned := diagramIDs[declID]
				switch {
				case opKind == "insert_diagram_slide" && !owned, opKind == "exclude_diagram" && owned:
					issues = append(issues, issue(CodeSchemaInvalid, map[string]any{"composition_op_id": opID, "diagram_id": declID}))
				case opKind == "insert_diagram_slide":
					if _, repeated := inserted[declID]; repeated {
						issues = append(issues, issue(CodeDuplicateDiagramInsert, map[string]any{"composition_op_id": opID, "diagram_id": declID}))
					}
					inserted[declID] = struct{}{}
				}
			}
		}
	}
	return issues
}

// validateAnchorObject checks an anchor of the kind its field names.
func validateAnchorObject(value any, kind string) ValidationCode {
	anchor, ok := value.(map[string]any)
	if !ok || anchor["anchor_kind"] != kind {
		return CodeSchemaInvalid
	}
	switch kind {
	case "section_anchor":
		if !objectHasOnly(anchor, "anchor_kind", "template_section_decl_id", "expansion_key") || !objectHasRequired(anchor, "anchor_kind", "template_section_decl_id") {
			return CodeSchemaInvalid
		}
		if !validCompositionIdentifier(anchor["template_section_decl_id"]) {
			return CodeSchemaInvalid
		}
		key, present := anchor["expansion_key"]
		if !present {
			return CodeSchemaInvalid
		}
		if key != nil {
			if value, ok := key.(string); !ok || value == "" {
				return CodeSchemaInvalid
			}
		}
	case "record_anchor":
		if !objectHasOnly(anchor, "anchor_kind", "record_id") || !objectHasRequired(anchor, "anchor_kind", "record_id") {
			return CodeSchemaInvalid
		}
		if !validCompositionIdentifier(anchor["record_id"]) {
			return CodeSchemaInvalid
		}
	case "block_anchor":
		// record_anchor is required and nullable.
		if _, present := anchor["record_anchor"]; !present || !objectHasOnly(anchor, "anchor_kind", "section_anchor", "block_kind", "record_anchor") || !objectHasRequired(anchor, "anchor_kind", "section_anchor", "block_kind") {
			return CodeSchemaInvalid
		}
		if !validCompositionIdentifier(anchor["block_kind"]) {
			return CodeSchemaInvalid
		}
		if code := validateAnchorObject(anchor["section_anchor"], "section_anchor"); code != codeNone {
			return code
		}
		if record := anchor["record_anchor"]; record != nil {
			if code := validateAnchorObject(record, "record_anchor"); code != codeNone {
				return code
			}
		}
	case "diagram_anchor":
		if !objectHasOnly(anchor, "anchor_kind", "decl_id") || !objectHasRequired(anchor, "anchor_kind", "decl_id") {
			return CodeSchemaInvalid
		}
		if !validCompositionIdentifier(anchor["decl_id"]) {
			return CodeSchemaInvalid
		}
	default:
		return CodeSchemaInvalid
	}
	return codeNone
}
