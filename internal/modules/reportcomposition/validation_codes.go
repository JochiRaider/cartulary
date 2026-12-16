package reportcomposition

// ValidationCode is a Table 12-E validation code that Report Composition
// emits. The set is closed: a validator, render-source error, release-tuple
// error, store error or error envelope names one of the constants below, never
// a free string, and each constant carries the token and stage Table 12-E
// assigns it. Reporting switches on these constants, not on their tokens.
// Table 12-E also lists codes that only Reporting emits, at render time,
// under its own reason-code registry; they are not declared here.
type ValidationCode uint8

const (
	codeNone ValidationCode = iota // no defect; never emitted
	CodeSchemaInvalid
	CodeDuplicateID
	CodeSourceInvalid
	CodeLimitExceeded
	CodeIncidentMismatch
	CodePreviewInputInvalid
	CodePreviewLimitExceeded
	CodeTemplateMismatch
	CodeIDMismatch
	CodeNotFound
	CodeVersionNotFound
	CodeDraftVersionConflict
	CodeVersionBound
	CodeValidationContextInvalid
	CodeResourceRetired
	CodeDigestMismatch
	CodeAuthoredTitleLimitExceeded
	CodeAuthoredTextLimitExceeded
	CodeAuthoredSubjectRefUnresolved
	CodeRawGeneratedSourceInvalid
	CodeDiagramLabelOverrideInvalid
	CodeDiagramSelectionMissingRef
	CodeReplacementTargetMissing
	CodeDiagramLayoutInvalid
	CodeDiagramLayoutDuplicateTarget
	CodeDiagramLayoutUnknownTarget
	CodeDuplicateDiagramInsert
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
	CodeSchemaInvalid:                {"composition_schema_invalid", stageSchema},
	CodeDuplicateID:                  {"composition_duplicate_id", stageSchema},
	CodeSourceInvalid:                {"composition_source_invalid", stageSchema},
	CodeLimitExceeded:                {"composition_limit_exceeded", stageSchema},
	CodeIncidentMismatch:             {"composition_incident_mismatch", stageResourceBinding},
	CodePreviewInputInvalid:          {"composition_preview_input_invalid", stageResourceBinding},
	CodePreviewLimitExceeded:         {"composition_preview_limit_exceeded", stageResourceBinding},
	CodeTemplateMismatch:             {"composition_template_mismatch", stageResourceBinding},
	CodeIDMismatch:                   {"composition_id_mismatch", stageResourceBinding},
	CodeNotFound:                     {"composition_not_found", stageResourceBinding},
	CodeVersionNotFound:              {"composition_version_not_found", stageResourceBinding},
	CodeDraftVersionConflict:         {"composition_draft_version_conflict", stageResourceBinding},
	CodeVersionBound:                 {"composition_version_bound", stageResourceBinding},
	CodeValidationContextInvalid:     {"composition_validation_context_invalid", stageResourceBinding},
	CodeResourceRetired:              {"composition_resource_retired", stageResourceBinding},
	CodeDigestMismatch:               {"composition_digest_mismatch", stageCanonicalDigest},
	CodeAuthoredTitleLimitExceeded:   {"authored_title_limit_exceeded", stageAuthoredText},
	CodeAuthoredTextLimitExceeded:    {"authored_text_limit_exceeded", stageAuthoredText},
	CodeAuthoredSubjectRefUnresolved: {"authored_subject_ref_unresolved", stageAuthoredText},
	CodeRawGeneratedSourceInvalid:    {"raw_generated_source_invalid", stageDiagram},
	CodeDiagramLabelOverrideInvalid:  {"diagram_label_override_invalid", stageDiagram},
	CodeDiagramSelectionMissingRef:   {"diagram_selection_missing_ref", stageDiagram},
	CodeReplacementTargetMissing:     {"composition_replacement_target_missing", stageDiagram},
	CodeDiagramLayoutInvalid:         {"diagram_layout_invalid", stageDiagram},
	CodeDiagramLayoutDuplicateTarget: {"diagram_layout_duplicate_target", stageDiagram},
	CodeDiagramLayoutUnknownTarget:   {"diagram_layout_unknown_target", stageDiagram},
	CodeDuplicateDiagramInsert:       {"composition_duplicate_diagram_insert", stageOperation},
}

// String is the code's exact Table 12-E token.
func (code ValidationCode) String() string { return validationCodes[code].token }

func (code ValidationCode) stage() validationStage { return validationCodes[code].stage }
