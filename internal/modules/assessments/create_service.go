package assessments

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

// CreateDependencies are the participants of every assessment create,
// whichever path creates it.
type CreateDependencies struct {
	References  ReferenceAdmission
	Assessors   AssessorValidator
	Records     RecordEnvelopeCreator
	Projections AssessmentProjectionPort
	History     CreateHistoryAppender
	Publisher   CreatePublisher
}

// missing names the first participant that is absent, or returns "".
func (dependencies CreateDependencies) missing() string {
	switch {
	case isNilDependency(dependencies.References):
		return "reference admission"
	case isNilDependency(dependencies.Assessors):
		return "assessor validator"
	case isNilDependency(dependencies.Records):
		return "record-envelope creator"
	case isNilDependency(dependencies.Projections):
		return "projection port"
	case isNilDependency(dependencies.History):
		return "history appender"
	case isNilDependency(dependencies.Publisher):
		return "publisher"
	default:
		return ""
	}
}

// assessmentCreateService holds the steps every create path shares, in their
// one order: it writes the source of a create, loads the row the create
// serves and records the create's effects. A path adds only its own steps
// around them.
type assessmentCreateService struct {
	references  ReferenceAdmission
	assessors   AssessorValidator
	records     RecordEnvelopeCreator
	projections AssessmentProjectionPort
	effects     assessmentCreateEffects
}

// assessmentCreateContext is what one create writes, for whom and when.
type assessmentCreateContext struct {
	IncidentID  uuid.UUID
	ActorUserID uuid.UUID
	Input       CreateInput
	// SupportRefs are the distinct support references of Input, in input
	// order: the ones a create admits and the ones it links.
	SupportRefs []uuid.UUID
	Now         time.Time
}

func newCreateContext(incidentID, actorUserID uuid.UUID, input CreateInput, now time.Time) assessmentCreateContext {
	return assessmentCreateContext{
		IncidentID:  incidentID,
		ActorUserID: actorUserID,
		Input:       input,
		SupportRefs: uniqueUUIDs(input.SupportRefs),
		Now:         now,
	}
}

func newAssessmentCreateService(dependencies CreateDependencies) assessmentCreateService {
	return assessmentCreateService{
		references:  dependencies.References,
		assessors:   dependencies.Assessors,
		records:     dependencies.Records,
		projections: dependencies.Projections,
		effects:     assessmentCreateEffects{history: dependencies.History, publisher: dependencies.Publisher},
	}
}

// writeSourceTx admits the references and the assessor of a create, then
// writes its record envelope and its source row, and returns the new record.
func (service assessmentCreateService) writeSourceTx(
	ctx context.Context,
	tx pgx.Tx,
	create assessmentCreateContext,
) (uuid.UUID, error) {
	if err := service.admitReferencesTx(ctx, tx, create); err != nil {
		return uuid.Nil, err
	}
	assessorID, err := service.resolveAssessorTx(ctx, tx, create)
	if err != nil {
		return uuid.Nil, err
	}
	return service.insertTx(ctx, tx, create, assessorID)
}

// servedRowTx refreshes the projection of a created assessment and returns
// the row it serves with that row's version.
func (service assessmentCreateService) servedRowTx(
	ctx context.Context,
	tx pgx.Tx,
	recordID uuid.UUID,
) (map[string]any, int64, error) {
	row, err := service.projections.RefreshAndLoadAssessmentRowTx(ctx, tx, recordID)
	if err != nil {
		return nil, 0, fmt.Errorf("refresh assessment projection: %w", err)
	}
	rowVersion, err := canonicalRowVersion(row)
	if err != nil {
		return nil, 0, err
	}
	return row, rowVersion, nil
}

func (service assessmentCreateService) admitReferencesTx(
	ctx context.Context,
	tx pgx.Tx,
	create assessmentCreateContext,
) error {
	result, err := service.references.AdmitAssessmentReferencesTx(ctx, tx, create.IncidentID, CreateReferences{
		SubjectRef:  create.Input.SubjectRef,
		SubjectType: create.Input.SubjectType,
		SupportRefs: create.SupportRefs,
	})
	if err != nil {
		return fmt.Errorf("admit assessment references: %w", err)
	}
	if !result.SubjectValid {
		return &CreateValidationError{Field: "assessment.subject_ref", ReasonCode: mutationreason.InvalidValue}
	}
	if !result.SupportValid {
		return &CreateValidationError{Field: "assessment.support_refs", ReasonCode: mutationreason.InvalidValue}
	}
	return nil
}

func (service assessmentCreateService) resolveAssessorTx(
	ctx context.Context,
	tx pgx.Tx,
	create assessmentCreateContext,
) (uuid.UUID, error) {
	assessorID := create.ActorUserID
	if create.Input.Assessor != nil {
		assessorID = *create.Input.Assessor
	}
	valid, err := service.assessors.ValidateAssessmentAssessorTx(
		ctx,
		tx,
		create.IncidentID,
		assessorID,
	)
	if err != nil {
		return uuid.Nil, fmt.Errorf("validate assessment assessor: %w", err)
	}
	if !valid {
		return uuid.Nil, &CreateValidationError{
			Field:      "assessment.assessor",
			ReasonCode: mutationreason.InvalidValue,
		}
	}
	return assessorID, nil
}

func (service assessmentCreateService) insertTx(
	ctx context.Context,
	tx pgx.Tx,
	create assessmentCreateContext,
	assessorID uuid.UUID,
) (uuid.UUID, error) {
	now := create.Now.UTC()
	assessedAt := now
	if create.Input.AssessedAt != nil {
		assessedAt = create.Input.AssessedAt.UTC()
	}
	recordID, err := service.records.CreateAssessmentEnvelopeTx(ctx, tx, RecordEnvelopeCreate{
		IncidentID: create.IncidentID,
		ActorID:    create.ActorUserID,
		Now:        now,
	})
	if err != nil {
		return uuid.Nil, fmt.Errorf("create assessment record envelope: %w", err)
	}
	if err := insertAssessmentSourceTx(ctx, tx, assessmentSourceCreate{
		RecordID:        recordID,
		IncidentID:      create.IncidentID,
		SubjectRef:      create.Input.SubjectRef,
		SubjectType:     create.Input.SubjectType,
		AssessmentState: create.Input.AssessmentState,
		ConfidenceScore: create.Input.ConfidenceScore,
		Rationale:       create.Input.Rationale,
		Assessor:        assessorID,
		AssessedAt:      assessedAt,
		Now:             now,
	}); err != nil {
		return uuid.Nil, err
	}
	return recordID, nil
}

func canonicalRowVersion(row map[string]any) (int64, error) {
	value, ok := row["row_version"]
	if !ok {
		return 0, errors.New("load assessment canonical row: row_version is required")
	}
	switch typed := value.(type) {
	case int64:
		if typed > 0 {
			return typed, nil
		}
	}
	return 0, fmt.Errorf("load assessment canonical row: invalid row_version %#v", value)
}
