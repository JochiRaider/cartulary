package reportcomposition

// validationCode is a Table 12-E validation code that Report Composition
// emits. The set is closed: a validator, render-source error, store error or
// error envelope names one of the constants below, never a free string, and
// each constant carries the token and stage Table 12-E assigns it. Codes that
// only Reporting emits are not declared here.
type validationCode uint8

const (
	codeNone validationCode = iota // no defect; never emitted
	codeSchemaInvalid
	codeDuplicateID
	codeSourceInvalid
	codeIncidentMismatch
	codePreviewInputInvalid
	codeTemplateMismatch
	codeIDMismatch
	codeNotFound
	codeVersionNotFound
	codeDraftVersionConflict
	codeVersionBound
	codeValidationContextInvalid
	codeResourceRetired
	codeDigestMismatch
	codeAuthoredTitleLimitExceeded
	codeAuthoredTextLimitExceeded
	codeAuthoredSubjectRefUnresolved
	codeRawGeneratedSourceInvalid
	codeDiagramLabelOverrideInvalid
	codeDiagramSelectionMissingRef
	codeReplacementTargetMissing
	codeDiagramLayoutInvalid
	codeDiagramLayoutDuplicateTarget
	codeDiagramLayoutUnknownTarget
)

// validationStage is a Table 12-A stage, declared in stage order.
type validationStage uint8

const (
	stageSchema validationStage = iota
	stageResourceBinding
	stageCanonicalDigest
	stageTemplateVocab
	stageAnchor
	stageAuthoredText
	stageDiagram
	stageOperation
)

var validationStageTokens = [...]string{
	stageSchema:          "schema_validation",
	stageResourceBinding: "resource_binding_validation",
	stageCanonicalDigest: "canonical_digest_validation",
	stageTemplateVocab:   "template_vocab_validation",
	stageAnchor:          "anchor_validation",
	stageAuthoredText:    "authored_text_validation",
	stageDiagram:         "diagram_validation",
	stageOperation:       "operation_validation",
}

func (stage validationStage) String() string { return validationStageTokens[stage] }

var validationCodes = [...]struct {
	token string
	stage validationStage
}{
	codeSchemaInvalid:                {"composition_schema_invalid", stageSchema},
	codeDuplicateID:                  {"composition_duplicate_id", stageSchema},
	codeSourceInvalid:                {"composition_source_invalid", stageSchema},
	codeIncidentMismatch:             {"composition_incident_mismatch", stageResourceBinding},
	codePreviewInputInvalid:          {"composition_preview_input_invalid", stageResourceBinding},
	codeTemplateMismatch:             {"composition_template_mismatch", stageResourceBinding},
	codeIDMismatch:                   {"composition_id_mismatch", stageResourceBinding},
	codeNotFound:                     {"composition_not_found", stageResourceBinding},
	codeVersionNotFound:              {"composition_version_not_found", stageResourceBinding},
	codeDraftVersionConflict:         {"composition_draft_version_conflict", stageResourceBinding},
	codeVersionBound:                 {"composition_version_bound", stageResourceBinding},
	codeValidationContextInvalid:     {"composition_validation_context_invalid", stageResourceBinding},
	codeResourceRetired:              {"composition_resource_retired", stageResourceBinding},
	codeDigestMismatch:               {"composition_digest_mismatch", stageCanonicalDigest},
	codeAuthoredTitleLimitExceeded:   {"authored_title_limit_exceeded", stageAuthoredText},
	codeAuthoredTextLimitExceeded:    {"authored_text_limit_exceeded", stageAuthoredText},
	codeAuthoredSubjectRefUnresolved: {"authored_subject_ref_unresolved", stageAuthoredText},
	codeRawGeneratedSourceInvalid:    {"raw_generated_source_invalid", stageDiagram},
	codeDiagramLabelOverrideInvalid:  {"diagram_label_override_invalid", stageDiagram},
	codeDiagramSelectionMissingRef:   {"diagram_selection_missing_ref", stageDiagram},
	codeReplacementTargetMissing:     {"composition_replacement_target_missing", stageDiagram},
	codeDiagramLayoutInvalid:         {"diagram_layout_invalid", stageDiagram},
	codeDiagramLayoutDuplicateTarget: {"diagram_layout_duplicate_target", stageDiagram},
	codeDiagramLayoutUnknownTarget:   {"diagram_layout_unknown_target", stageDiagram},
}

// String is the code's exact Table 12-E token.
func (code validationCode) String() string { return validationCodes[code].token }

func (code validationCode) stage() validationStage { return validationCodes[code].stage }
