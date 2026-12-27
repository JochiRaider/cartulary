package assessmentassembly

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// NewCreateDependencies composes the participants every assessment create
// path of the application shares. The caller builds history, because the
// interactive path also opens its change set through it.
func NewCreateDependencies(
	pool dbport.DB,
	entities *hostidentity.SourceFacts,
	projectionRows assessmentprojection.Rows,
	history *RevisionHistory,
	publications collaboration.RecordChangedAppender,
) (assessments.CreateDependencies, error) {
	if history == nil {
		return assessments.CreateDependencies{}, errors.New("compose assessment create dependencies: revision history is required")
	}
	references, err := NewReferenceAdmission(pool, entities)
	if err != nil {
		return assessments.CreateDependencies{}, err
	}
	assessors, err := NewAssessorValidator(pool)
	if err != nil {
		return assessments.CreateDependencies{}, err
	}
	records, err := NewRecordEnvelopeCreator(pool)
	if err != nil {
		return assessments.CreateDependencies{}, err
	}
	projections, err := NewProjectionPort(projectionRows)
	if err != nil {
		return assessments.CreateDependencies{}, err
	}
	publisher, err := NewCreatePublisher(publications)
	if err != nil {
		return assessments.CreateDependencies{}, err
	}
	return assessments.CreateDependencies{
		References:  references,
		Assessors:   assessors,
		Records:     records,
		Projections: projections,
		History:     history,
		Publisher:   publisher,
	}, nil
}
