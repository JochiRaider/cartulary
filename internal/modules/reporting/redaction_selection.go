package reporting

import "context"

// renderSelectionInput carries the template and the frozen Graph selection
// that decide which source fields a render may reach.
type renderSelectionInput struct {
	template *TemplateContract
	graphs   graphRedactionSelection
}

// redactRenderInput redacts the admitted model and assembles the retained
// render model from it.
func redactRenderInput(ctx context.Context, input renderInput) (RedactionResult, error) {
	if err := validateTemplateContract(input.TemplateContract, input.OutputKind, input.ReleaseScope); err != nil {
		return RedactionResult{}, classifyBundleFailure(err)
	}
	graphs, err := prepareGraphRedaction(ctx, input)
	if err != nil {
		return RedactionResult{}, err
	}
	result, err := redactExportModel(ctx, input.ExportModel, input.SourceFacts, input.RedactionProfile, input.RedactionProfileSHA256, input.ExportModelSHA256, input.ReleaseScope, input.RecipientPartitionRefs, renderSelectionInput{template: &input.TemplateContract, graphs: graphs})
	if err != nil {
		return RedactionResult{}, err
	}
	return assembleRenderModel(ctx, input, result, graphs.diagrams)
}

// Selection and partition qualification finish before token assignment or
// output serialization. The selected action and trace remain immutable.
type selectedRedactionField struct {
	Field   ExportField
	RuleID  string
	Action  RedactionActionSpec
	Trace   SelectedRuleTrace
	Value   any
	Include bool
	Outcome string
}

func selectRedactionFields(fields []ExportField, modelPaths map[string]string, profile RedactionProfileView, scope string, effective []string) ([]selectedRedactionField, error) {
	if !profileSupportsScope(profile, scope) {
		return nil, newRenderValidationError("redaction_manifest_invalid", "redaction_profile_invalid")
	}
	selected := make([]selectedRedactionField, 0, len(fields))
	seen := map[string]bool{}
	allowed := map[string]bool{}
	declared := map[string]bool{}
	for _, ref := range profile.AllowedDisclosurePartitionRefs {
		declared[ref] = true
	}
	for _, ref := range effective {
		allowed[ref] = declared[ref]
	}
	for _, field := range fields {
		if field.Path == "" || seen[field.Path] {
			return nil, newRenderValidationError("export_model_invalid", "duplicate_export_model_path")
		}
		seen[field.Path] = true
		modelPath := modelPaths[field.Path]
		if modelPath == "" {
			return nil, newRenderValidationError("export_model_invalid", "dangling_source_ref")
		}
		ruleID, action, trace := selectRedactionRule(field, modelPath, profile)
		value, include, outcome, err := applyRedactionAction(field.Value, action)
		if err != nil {
			return nil, err
		}
		if err := validateDisclosurePartitionSet(field.DisclosurePartitionRefs); err != nil {
			return nil, newRenderValidationError("export_model_invalid", "invalid_scalar_value")
		}
		if include && !fieldDisclosureAllowed(allowed, field) {
			return nil, newRenderValidationError("redaction_manifest_invalid", "disclosure_partition_unresolved")
		}
		selected = append(selected, selectedRedactionField{Field: field, RuleID: ruleID, Action: action, Trace: trace, Value: value, Include: include, Outcome: outcome})
	}
	return selected, nil
}
