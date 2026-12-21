package importassembly

import (
	"fmt"
	"github.com/JochiRaider/cartulary/internal/app/tasksdecisionassembly"

	"github.com/JochiRaider/cartulary/internal/gen/importtargetregistry"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entityports "github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/imports"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	taskdecisionprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type OwnerRegistryDependencies struct {
	Postgres                dbport.DB
	RevisionAppender        *revisions.Appender
	Collaboration           collaboration.RecordChangedAppender
	Timeline                ownerfacade.ImportOwnerCreateTx
	EntityProjections       entityports.MutationRows
	AssessmentProjections   assessmentprojection.Rows
	ArtifactProjections     artifactprojection.Rows
	Evidence                ownerfacade.ImportOwnerCreateFacade
	PartyProjections        partyprojection.Rows
	TaskDecisionProjections taskdecisionprojection.MutationRows
	Indicators              *indicators.Application
	ConflictFields          conflicts.FieldResolver
}

func NewOwnerCreateRegistry(
	dependencies OwnerRegistryDependencies,
) (*ownerfacade.ImportOwnerCreateRegistry, error) {
	if isNilDependency(dependencies.Postgres) {
		return nil, fmt.Errorf("compose import owner-create registry: Postgres is required")
	}
	if isNilDependency(dependencies.RevisionAppender) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Revisions appender is required",
		)
	}
	if isNilDependency(dependencies.Collaboration) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Collaboration intents are required",
		)
	}
	if isNilDependency(dependencies.Timeline) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Timeline owner is required",
		)
	}
	if isNilDependency(dependencies.EntityProjections) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Entities projection writer is required",
		)
	}
	if isNilDependency(dependencies.AssessmentProjections) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Assessments projection rows are required",
		)
	}
	if isNilDependency(dependencies.ArtifactProjections) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Artifacts projection rows are required",
		)
	}
	if isNilDependency(dependencies.Evidence) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Evidence owner facade is required",
		)
	}
	if isNilDependency(dependencies.PartyProjections) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Parties projection rows are required",
		)
	}
	if isNilDependency(dependencies.TaskDecisionProjections) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Tasks/Decisions projection rows are required",
		)
	}
	if isNilDependency(dependencies.Indicators) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: Indicators owner is required",
		)
	}
	if isNilDependency(dependencies.ConflictFields) {
		return nil, fmt.Errorf(
			"compose import owner-create registry: conflict fields are required",
		)
	}

	taskDecisionLinks, err := links.NewStore(hostidentity.NewSourceFacts())
	if err != nil {
		return nil, fmt.Errorf("compose import owner-create registry: %w", err)
	}
	taskDecisionImportDependencies := tasksdecisions.ImportDependencies{
		ReferenceTargets: tasksdecisionassembly.NewReferenceTargetCapability(),
		RecordEnvelopes:  records.NewStore(),
		Links:            taskDecisionLinks,
		Projections:      dependencies.TaskDecisionProjections,
		Revisions:        dependencies.RevisionAppender,
		Collaboration:    dependencies.Collaboration,
		ConflictFields:   dependencies.ConflictFields,
	}
	artifactImportDependencies := artifacts.ImportDependencies{
		RecordEnvelopes: artifactRecordInserter{store: records.NewStore()},
		ActiveUsers:     artifactActiveUserLookup{},
		Projections:     artifactProjectionAdapter{rows: dependencies.ArtifactProjections},
		Revisions:       dependencies.RevisionAppender,
		Collaboration:   dependencies.Collaboration,
		ConflictFields:  dependencies.ConflictFields,
	}

	facades := make([]ownerfacade.ImportOwnerCreateFacade, 0)
	for _, target := range importtargetregistry.Targets {
		if target.TargetKind != imports.ImportTargetKindViewSchema ||
			target.AvailabilityKind != "enabled" {
			continue
		}
		if target.TargetViewSchemaID == nil || target.FacadeID == nil {
			return nil, fmt.Errorf(
				"compose import owner-create registry: generated target %s has no binding",
				target.TargetID,
			)
		}
		facade, err := newOwnerCreateFacade(
			target.OwnerContractRef,
			*target.TargetViewSchemaID,
			*target.FacadeID,
			dependencies,
			artifactImportDependencies,
			taskDecisionImportDependencies,
		)
		if err != nil {
			return nil, fmt.Errorf(
				"compose import owner-create registry target %s: %w",
				target.TargetID,
				err,
			)
		}
		facades = append(facades, facade)
	}
	registry, err := imports.NewOwnerCreateRegistry(facades...)
	if err != nil {
		return nil, fmt.Errorf("compose import owner-create registry: %w", err)
	}
	return registry, nil
}

func newOwnerCreateFacade(
	ownerContractRef string,
	targetViewSchemaID string,
	facadeID string,
	dependencies OwnerRegistryDependencies,
	artifactImportDependencies artifacts.ImportDependencies,
	taskDecisionImportDependencies tasksdecisions.ImportDependencies,
) (ownerfacade.ImportOwnerCreateFacade, error) {
	switch ownerContractRef {
	case "module.artifacts@1":
		return artifacts.NewImportContribution(
			targetViewSchemaID,
			facadeID,
			artifactImportDependencies,
		)
	case "module.assessments@1":
		return newAssessmentImportCreateFacade(
			targetViewSchemaID,
			facadeID,
			dependencies.Postgres,
			dependencies.AssessmentProjections,
			dependencies.RevisionAppender,
			dependencies.Collaboration,
			dependencies.ConflictFields,
		)
	case "module.entities@1":
		return hostidentity.NewImportCreateFacade(
			targetViewSchemaID,
			facadeID,
			hostidentity.ImportDependencies{
				Revisions:              dependencies.RevisionAppender,
				ProjectionMutationRows: dependencies.EntityProjections,
				Collaboration:          dependencies.Collaboration,
				ConflictFields:         dependencies.ConflictFields,
			},
		)
	case "module.evidence@1":
		binding := dependencies.Evidence.ImportOwnerCreateBinding()
		if binding.TargetViewSchemaID != targetViewSchemaID || binding.FacadeID != facadeID {
			return nil, fmt.Errorf(
				"evidence owner facade binding = %s/%s, want %s/%s",
				binding.TargetViewSchemaID,
				binding.FacadeID,
				targetViewSchemaID,
				facadeID,
			)
		}
		return dependencies.Evidence, nil
	case "module.indicators@1":
		contribution, err := indicators.NewImportContribution(dependencies.Indicators)
		if err != nil {
			return nil, err
		}
		binding := contribution.ImportOwnerCreateBinding()
		if binding.TargetViewSchemaID != targetViewSchemaID || binding.FacadeID != facadeID {
			return nil, fmt.Errorf(
				"indicator owner contribution binding = %s/%s, generated catalog requires %s/%s",
				binding.TargetViewSchemaID,
				binding.FacadeID,
				targetViewSchemaID,
				facadeID,
			)
		}
		return contribution, nil
	case "module.parties@1":
		return parties.NewImportContribution(
			targetViewSchemaID,
			facadeID,
			parties.ImportDependencies{
				RecordEnvelopes: records.NewStore(),
				Projections:     dependencies.PartyProjections,
				Revisions:       dependencies.RevisionAppender,
				Collaboration:   dependencies.Collaboration,
				ConflictFields:  dependencies.ConflictFields,
			},
		)
	case "module.tasksdecisions@1":
		return tasksdecisions.NewImportContribution(
			targetViewSchemaID,
			facadeID,
			taskDecisionImportDependencies,
		)
	case "module.timeline@2":
		return timeline.NewImportCreateFacade(
			targetViewSchemaID,
			facadeID,
			dependencies.Timeline,
		)
	default:
		return nil, fmt.Errorf("unsupported source owner %s", ownerContractRef)
	}
}
