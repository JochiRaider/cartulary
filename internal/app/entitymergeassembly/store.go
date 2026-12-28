package entitymergeassembly

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	entitymerge "github.com/JochiRaider/cartulary/internal/modules/entities/merge"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// Dependencies are what the merge takes from outside Assessments and Links,
// whose merge effects this package adapts. RecordEffects comes from the
// Revisions command service, so the merge store is composed after it.
type Dependencies struct {
	Postgres       dbport.DB
	Revisions      *revisions.Appender
	RecordEffects  *revisions.OperationEffects
	ConflictFields conflicts.FieldResolver
	Mentions       entitymerge.MentionEffectsPort
	Collaboration  collaboration.RecordChangedAppender
}

// NewStore composes the entity merge over its three source owners' merge
// effects and Revisions' record bookkeeping.
func NewStore(dependencies Dependencies) (*entitymerge.Store, error) {
	assessmentEffects, err := NewAssessmentEffects(assessments.NewMergeEffects())
	if err != nil {
		return nil, err
	}
	store, err := entitymerge.NewStore(entitymerge.StoreDependencies{
		Postgres:       dependencies.Postgres,
		Revisions:      dependencies.Revisions,
		RecordEffects:  dependencies.RecordEffects,
		ConflictFields: dependencies.ConflictFields,
		Assessments:    assessmentEffects,
		Mentions:       dependencies.Mentions,
		Links:          NewLinkEffects(),
		Collaboration:  dependencies.Collaboration,
	})
	if err != nil {
		return nil, fmt.Errorf("compose entity merge: %w", err)
	}
	return store, nil
}
