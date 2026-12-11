package evidence

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// SourceRuntime composes transaction-bound Evidence capabilities independently
// of HTTP, object-store and background-worker lifetimes.
type SourceRuntime struct {
	workbook     MutationContribution
	attachments  TimelineAttachmentContribution
	importCreate ownerfacade.ImportOwnerCreateFacade
}

type SourceRuntimeDependencies struct {
	Postgres       dbport.DB
	ConflictTokens *conflicttokens.ConflictTokenCodec
	Revisions      *revisions.Appender
	Collaboration  collaboration.RecordChangedAppender
	Mutation       MutationDependencies
}

func NewSourceRuntime(dependencies SourceRuntimeDependencies) (*SourceRuntime, error) {
	if isNilCapability(dependencies.Postgres) || dependencies.ConflictTokens == nil || dependencies.Revisions == nil || isNilCapability(dependencies.Collaboration) {
		return nil, fmt.Errorf("compose Evidence source runtime: source dependencies are required")
	}
	if err := dependencies.Mutation.validate(); err != nil {
		return nil, err
	}
	mutations, err := newSourceMutationService(dependencies.Postgres, dependencies.Mutation.ProjectionRows, dependencies.Revisions, dependencies.Collaboration, dependencies.Mutation.IncidentState, dependencies.Mutation.RecordEnvelopes, dependencies.Mutation.ConflictFields)
	if err != nil {
		return nil, err
	}
	workbook, err := newMutationFacade(dependencies.Postgres, *dependencies.ConflictTokens, mutations, dependencies.Mutation)
	if err != nil {
		return nil, err
	}
	imports, err := newImportCreateFacade("evidence.import_create", mutations)
	if err != nil {
		return nil, err
	}
	return &SourceRuntime{workbook: workbook, attachments: NewTimelineAttachmentContribution(dependencies.Mutation.ProjectionRows), importCreate: imports}, nil
}

// NewTimelineAttachmentContribution serves Timeline's attached-Evidence
// validation, projection refresh and labels over Evidence projection rows. It
// holds no mutation state, so Timeline can be composed before the Evidence
// owner whose anchored create calls back into Timeline.
func NewTimelineAttachmentContribution(projections evidenceprojection.MutationRows) TimelineAttachmentContribution {
	return timelineAttachmentReader{projections: projections}
}

func (runtime *SourceRuntime) MutationContribution() MutationContribution { return runtime.workbook }
func (runtime *SourceRuntime) TimelineAttachmentContribution() TimelineAttachmentContribution {
	return runtime.attachments
}
func (runtime *SourceRuntime) ImportCreateFacade() ownerfacade.ImportOwnerCreateFacade {
	return runtime.importCreate
}
