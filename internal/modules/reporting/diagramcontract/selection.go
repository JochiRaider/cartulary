// Package diagramcontract owns the closed Reporting selection-rule wire contract
// shared with the Composition authoring boundary. It does not resolve live data.
package diagramcontract

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"strconv"

	reportingjson "github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
)

type SelectionRule struct {
	SchemaID          string   `json:"schema_id"`
	RuleID            string   `json:"rule_id"`
	VertexRefs        []string `json:"vertex_refs"`
	EdgeRefs          []string `json:"edge_refs"`
	SeedVertexRefs    []string `json:"seed_vertex_refs"`
	Depth             *int     `json:"depth"`
	EdgeKindFilter    []string `json:"edge_kind_filter"`
	TimelineRecordIDs []string `json:"timeline_record_ids"`
	OverflowPolicy    string   `json:"overflow_policy"`
}

// UnmarshalJSON admits a selection rule from canonical-admissible JSON.
func (rule *SelectionRule) UnmarshalJSON(data []byte) error {
	canonical, err := reportingjson.Canonicalize(data)
	if err != nil {
		return err
	}
	decoder := json.NewDecoder(bytes.NewReader(canonical))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return err
	}
	decoded, err := DecodeSelectionRule(value)
	if err != nil {
		return err
	}
	*rule = decoded
	return nil
}

var selectionRuleRefMembers = [...]string{"vertex_refs", "edge_refs", "seed_vertex_refs", "edge_kind_filter", "timeline_record_ids"}

// DecodeSelectionRule admits a selection rule from a decoded JSON value whose
// numbers are json.Number: the closed member set, each member's type, and the
// rules of its rule_id. Every reference list decodes non-nil.
func DecodeSelectionRule(value any) (SelectionRule, error) {
	var rule SelectionRule
	members, ok := value.(map[string]any)
	if !ok || len(members) != 4+len(selectionRuleRefMembers) {
		return rule, fmt.Errorf("selection_rule must contain the closed member set")
	}
	texts := map[string]*string{"schema_id": &rule.SchemaID, "rule_id": &rule.RuleID, "overflow_policy": &rule.OverflowPolicy}
	for key, target := range texts {
		text, ok := members[key].(string)
		if !ok {
			return rule, fmt.Errorf("selection_rule member %q must be a string", key)
		}
		*target = text
	}
	lists := [...]*[]string{&rule.VertexRefs, &rule.EdgeRefs, &rule.SeedVertexRefs, &rule.EdgeKindFilter, &rule.TimelineRecordIDs}
	for i, key := range selectionRuleRefMembers {
		items, ok := members[key].([]any)
		if !ok {
			return rule, fmt.Errorf("selection_rule member %q must be an array", key)
		}
		refs := make([]string, 0, len(items))
		for _, item := range items {
			ref, ok := item.(string)
			if !ok || ref == "" {
				return rule, fmt.Errorf("selection_rule has an invalid reference")
			}
			refs = append(refs, ref)
		}
		*lists[i] = refs
	}
	depth, present := members["depth"]
	if !present {
		return rule, fmt.Errorf("selection_rule must contain the closed member set")
	}
	if depth != nil {
		number, ok := depth.(json.Number)
		parsed, err := strconv.Atoi(number.String())
		if !ok || err != nil {
			return rule, fmt.Errorf("selection_rule depth must be an integer")
		}
		rule.Depth = &parsed
	}
	if rule.SchemaID != "diagram_selection_rule.v1" ||
		(rule.OverflowPolicy != "fail" && rule.OverflowPolicy != "summarize") ||
		hasDuplicateStrings(rule.EdgeKindFilter) || !sort.StringsAreSorted(rule.EdgeKindFilter) {
		return rule, fmt.Errorf("selection_rule has invalid common members")
	}
	if hasDuplicateStrings(rule.TimelineRecordIDs) {
		return rule, fmt.Errorf("selection_rule has duplicate timeline refs")
	}
	switch rule.RuleID {
	case "explicit_refs":
		if rule.Depth != nil || len(rule.SeedVertexRefs) != 0 || len(rule.EdgeKindFilter) != 0 || len(rule.TimelineRecordIDs) != 0 || len(rule.VertexRefs)+len(rule.EdgeRefs) == 0 || hasDuplicateStrings(rule.VertexRefs) || hasDuplicateStrings(rule.EdgeRefs) {
			return rule, fmt.Errorf("selection_rule explicit_refs members are invalid")
		}
	case "neighborhood":
		if rule.Depth == nil || (*rule.Depth != 1 && *rule.Depth != 2) || len(rule.SeedVertexRefs) == 0 || hasDuplicateStrings(rule.SeedVertexRefs) || len(rule.VertexRefs) != 0 || len(rule.EdgeRefs) != 0 || len(rule.TimelineRecordIDs) != 0 {
			return rule, fmt.Errorf("selection_rule neighborhood members are invalid")
		}
	case "timeline_sequence":
		if rule.Depth != nil || len(rule.TimelineRecordIDs) == 0 || len(rule.VertexRefs) != 0 || len(rule.EdgeRefs) != 0 || len(rule.SeedVertexRefs) != 0 || len(rule.EdgeKindFilter) != 0 {
			return rule, fmt.Errorf("selection_rule timeline_sequence members are invalid")
		}
	case "all_with_bounds":
		if rule.Depth != nil || len(rule.VertexRefs) != 0 || len(rule.EdgeRefs) != 0 || len(rule.SeedVertexRefs) != 0 || len(rule.EdgeKindFilter) != 0 || len(rule.TimelineRecordIDs) != 0 {
			return rule, fmt.Errorf("selection_rule all_with_bounds members are invalid")
		}
	default:
		return rule, fmt.Errorf("selection_rule rule_id is invalid")
	}
	return rule, nil
}

func (rule SelectionRule) CompatibleSource(kind string) bool {
	switch kind {
	case "graph":
		return rule.RuleID == "explicit_refs" || rule.RuleID == "neighborhood" || rule.RuleID == "all_with_bounds"
	case "timeline":
		return rule.RuleID == "timeline_sequence"
	default:
		return false
	}
}

func hasDuplicateStrings(values []string) bool {
	seen := make(map[string]struct{}, len(values))
	for _, value := range values {
		if _, exists := seen[value]; exists {
			return true
		}
		seen[value] = struct{}{}
	}
	return false
}
