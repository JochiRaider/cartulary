package reportcomposition

import (
	"bytes"
	"encoding/json"
)

// validateDraft is the local summary of draft arrays. It names no
// composition; a caller that has one adds it.
func validateDraft(deckOps json.RawMessage, diagramDecls json.RawMessage, authoredTexts json.RawMessage) validationSummary {
	issues, stage := publicCompositionFindings(draftFindings(deckOps, diagramDecls, authoredTexts))
	return validationSummary{Issues: issues, Stage: stage, Valid: len(issues) == 0, ValidationScope: validationScopeLocalAuthoring}
}

// draftFindings lists a draft's findings in Table 12-D1 order.
func draftFindings(deckOps json.RawMessage, diagramDecls json.RawMessage, authoredTexts json.RawMessage) []compositionFinding {
	authoredRoles := map[string]string{}
	diagramIDs := map[string]struct{}{}
	findings := validateAuthoredTexts(authoredTexts, authoredRoles)
	findings = append(findings, validateDiagramDecls(diagramDecls, diagramIDs)...)
	findings = append(findings, validateCompositionOps(deckOps, authoredRoles, diagramIDs)...)
	sortCompositionFindings(findings)
	return findings
}

func duplicateIDIssuesFromItems(items []map[string]any, idField string, detailKey string, sourceArray int) []compositionFinding {
	seen := map[string]struct{}{}
	for index, item := range items {
		issue := compositionIssueAt(sourceArray, index)
		id, ok := item[idField].(string)
		if !ok || id == "" {
			return []compositionFinding{issue(CodeSchemaInvalid, map[string]any{"field": idField})}
		}
		if _, ok := seen[id]; ok {
			return []compositionFinding{issue(CodeDuplicateID, map[string]any{detailKey: id})}
		}
		seen[id] = struct{}{}
	}
	return nil
}

func decodeObjectArray(raw json.RawMessage, field string) ([]map[string]any, []compositionFinding) {
	var items []map[string]any
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	if err := decoder.Decode(&items); err != nil {
		return nil, []compositionFinding{issue(CodeSchemaInvalid, map[string]any{"field": field})}
	}
	return items, nil
}

func objectHasOnly(value map[string]any, keys ...string) bool {
	allowed := map[string]struct{}{}
	for _, key := range keys {
		allowed[key] = struct{}{}
	}
	for key := range value {
		if _, ok := allowed[key]; !ok {
			return false
		}
	}
	return true
}

func objectHasRequired(value map[string]any, keys ...string) bool {
	for _, key := range keys {
		if _, ok := value[key]; !ok || value[key] == nil {
			return false
		}
	}
	return true
}
