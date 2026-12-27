package assessments

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
)

type importCreateFacade struct {
	creator assessmentCreateService
}

func NewImportCreateFacade(
	targetViewSchemaID string,
	facadeID string,
	dependencies CreateDependencies,
) (ownerfacade.ImportOwnerCreateFacade, error) {
	if targetViewSchemaID != AssessmentsViewSchemaID {
		return nil, fmt.Errorf("assessment import surface %q not mapped", targetViewSchemaID)
	}
	if absent := dependencies.missing(); absent != "" {
		return nil, fmt.Errorf("construct assessment import facade: %s is required", absent)
	}
	owner := &importCreateFacade{creator: newAssessmentCreateService(dependencies)}
	return ownerfacade.NewImportOwnerCreateFacade(
		ownerfacade.ImportOwnerCreateBinding{
			TargetViewSchemaID: targetViewSchemaID,
			FacadeID:           facadeID,
		},
		owner.createImportRowTx,
	)
}

func (f *importCreateFacade) createImportRowTx(
	ctx context.Context,
	tx pgx.Tx,
	command ownerfacade.ImportOwnerCreateCommand,
) (ownerfacade.ImportOwnerCreateResponse, error) {
	request := command.Request
	if request.TargetViewSchemaID != AssessmentsViewSchemaID {
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf(
			"assessment import surface %q not mapped",
			request.TargetViewSchemaID,
		)
	}
	input, err := assessmentCreateInputFromImport(request)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	if err := validateCreateInputShape(input); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	// An imported row carries no support references (see the field mapping
	// below), so nothing is linked between the two shared steps.
	create := newCreateContext(request.IncidentID, request.ActorUserID, input, command.Now.UTC())
	recordID, err := f.creator.writeSourceTx(ctx, tx, create)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	row, rowVersion, err := f.creator.servedRowTx(ctx, tx, recordID)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	// The row is one member of the import's change set, which Imports owns.
	sequenceNo, err := command.AllocateMutationSequence(1)
	if err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, fmt.Errorf("allocate assessment import mutation sequence: %w", err)
	}
	if err := f.creator.effects.recordTx(ctx, tx, createdAssessment{
		IncidentID:  request.IncidentID,
		ActorUserID: request.ActorUserID,
		ClientTxnID: request.ClientTxnID,
		ChangeSetID: command.ChangeSetID,
		SequenceNo:  sequenceNo,
		RecordID:    recordID,
		RowVersion:  rowVersion,
		ServedRow:   row,
		CreatedAt:   command.Now,
	}); err != nil {
		return ownerfacade.ImportOwnerCreateResponse{}, err
	}
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:             recordID,
		RowVersion:           rowVersion,
		ChangeSetMutationRef: fmt.Sprintf("change_set_mutation:%s:%d", command.ChangeSetID, sequenceNo),
		CreatedOrReused:      "created",
		OwnerResultCode:      "created",
		RowRefresh:           row,
	}, nil
}

func assessmentCreateInputFromImport(
	request ownerfacade.ImportOwnerCreateRequest,
) (CreateInput, error) {
	if _, err := ownerfacade.IndexImportFieldValues(request.FieldValues); err != nil {
		return CreateInput{}, err
	}
	result := CreateInput{ClientTxnID: request.ClientTxnID}
	for _, field := range request.FieldValues {
		value := field.NormalizedValue
		expected, ok := assessmentImportFieldKinds[field.FieldKey]
		if !ok {
			if field.FieldKey == "assessment.support_refs" {
				return CreateInput{}, ownerfacade.NewImportOwnerCreateValidationError(
					"collection_owner_support_required",
					field.FieldKey,
					"collection_review",
					nil,
				)
			}
			return CreateInput{}, ownerfacade.NewImportOwnerCreateValidationError(
				"field_not_import_writable",
				field.FieldKey,
				"create_writable",
				nil,
			)
		}
		if value.Kind() == ownerfacade.ImportScalarNull {
			return CreateInput{}, ownerfacade.NewImportOwnerCreateValidationError(
				"field_not_nullable",
				field.FieldKey,
				"clearable",
				nil,
			)
		}
		if value.Kind() != expected.kind {
			return CreateInput{}, ownerfacade.NewImportOwnerCreateValidationError(
				expected.reasonCode,
				field.FieldKey,
				expected.guard,
				nil,
			)
		}
		switch field.FieldKey {
		case "assessment.subject_ref":
			result.SubjectRef, _ = value.UUID()
		case "assessment.subject_type":
			result.SubjectType, _ = value.Text()
		case "assessment.assessment_state":
			result.AssessmentState, _ = value.Text()
		case "assessment.confidence_score":
			if number, present := value.Number(); present {
				score := int(number)
				result.ConfidenceScore = &score
			}
		case "assessment.rationale":
			result.Rationale, _ = value.Text()
		case "assessment.assessor":
			if id, present := value.UUID(); present {
				result.Assessor = &id
			}
		case "assessment.assessed_at":
			if timestamp, present := value.Timestamp(); present {
				result.AssessedAt = &timestamp
			}
		}
	}
	return result, nil
}

type assessmentImportFieldKind struct {
	kind       ownerfacade.ImportScalarKind
	reasonCode string
	guard      string
}

var assessmentImportFieldKinds = map[string]assessmentImportFieldKind{
	"assessment.subject_ref": {
		kind: ownerfacade.ImportScalarUUID, reasonCode: "invalid_uuid", guard: "uuid",
	},
	"assessment.subject_type": {
		kind: ownerfacade.ImportScalarText, reasonCode: "invalid_text", guard: "line_v1",
	},
	"assessment.assessment_state": {
		kind: ownerfacade.ImportScalarText, reasonCode: "invalid_text", guard: "line_v1",
	},
	"assessment.confidence_score": {
		kind: ownerfacade.ImportScalarNumber, reasonCode: "invalid_integer", guard: "number",
	},
	"assessment.rationale": {
		kind: ownerfacade.ImportScalarText, reasonCode: "invalid_text", guard: "multiline_body_v1",
	},
	"assessment.assessor": {
		kind: ownerfacade.ImportScalarUUID, reasonCode: "invalid_uuid", guard: "uuid",
	},
	"assessment.assessed_at": {
		kind: ownerfacade.ImportScalarTimestamp, reasonCode: "invalid_timestamp", guard: "timestamp_instant_v1",
	},
}
