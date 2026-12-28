package incidentportabilityassembly

import (
	"fmt"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/app/tasksdecisionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	"github.com/JochiRaider/cartulary/internal/modules/entities"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/imports"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidents"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/records/subtypepresence"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/savedviews"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
)

func NewCatalog(revisionsPort sourceport.Port, consumer reference_data.Consumer, assignments reference_data.RegistryAssignments) (*sourceport.Catalog, error) {
	if revisionsPort == nil {
		return nil, fmt.Errorf("%w: Revisions source port is required", sourceport.ErrInvalidCatalog)
	}
	revisionsDescriptor := revisionsPort.Descriptor()
	if revisionsDescriptor.FamilyID != "revisions" || revisionsDescriptor.OwnerID != "module.revisions" {
		return nil, fmt.Errorf("%w: invalid Revisions source port", sourceport.ErrInvalidCatalog)
	}
	indicatorContribution, err := indicators.NewIncidentBundleContribution(consumer, assignments)
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Indicators contribution: %w", err)
	}
	recordSubtypeCatalog, err := subtypepresence.NewCatalog([]subtypepresence.Contribution{
		timeline.IncidentBundleSubtypeContribution(),
		entities.IncidentBundleSubtypeContribution(),
		parties.IncidentBundleSubtypeContribution(),
		indicatorContribution.SubtypePresence,
		artifacts.IncidentBundleSubtypeContribution(),
		tasksdecisions.IncidentBundleSubtypeContribution(),
		evidence.IncidentBundleSubtypeContribution(),
		assessments.IncidentBundleSubtypeContribution(),
	})
	if err != nil {
		return nil, err
	}
	artifactsSourcePort, err := artifacts.NewIncidentBundleSourcePort()
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Artifacts source port: %w", err)
	}
	tasksDecisionsSourcePort, err := tasksdecisions.NewIncidentBundleSourcePort(tasksdecisionassembly.NewLinkFactsCapability(), tasksdecisionassembly.NewFieldReferenceReader(), tasksdecisionassembly.NewEnvelopeFactReader())
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Tasks/Decisions source port: %w", err)
	}
	linksSourcePort, err := links.NewIncidentBundleSourcePort()
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Links source port: %w", err)
	}
	assessmentsSourcePort, err := assessments.NewIncidentBundleSourcePort(assessmentassembly.NewRecordScopeReader(), assessmentassembly.NewMergedSubjectReader())
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Assessments source port: %w", err)
	}
	incidentsSourcePort, err := constructIncidentsSourcePort(incidents.NewIncidentBundleSourcePort)
	if err != nil {
		return nil, err
	}
	// Incident Bundles owns the required-path registry; every admitted version
	// has the same two special consumers.
	requiredPaths := incidentbundles.RequiredStructuredPathsByVersion()
	specialConsumers := make(map[int]map[string]string, len(requiredPaths))
	for version := range requiredPaths {
		specialConsumers[version] = map[string]string{
			"data/actors.ndjson":            "actors",
			"data/reference_pack_refs.json": "reference_pack_refs",
		}
	}
	return sourceport.NewCatalog(sourceport.CatalogOptions{
		Ports: []sourceport.Port{
			incidentsSourcePort,
			records.NewIncidentBundleSourcePort(recordSubtypeCatalog),
			imports.NewIncidentBundleSourcePort(),
			timeline.NewIncidentBundleSourcePort(),
			parties.NewIncidentBundleContribution(),
			entities.NewIncidentBundleSourcePort(),
			indicatorContribution.SourcePort,
			artifactsSourcePort,
			tasksDecisionsSourcePort,
			evidence.NewIncidentBundleSourcePort(),
			assessmentsSourcePort,
			linksSourcePort,
			revisionsPort,
			savedviews.NewIncidentBundleSourcePort(),
		},
		RequiredPathsByVersion: requiredPaths,
		AllowedRelationIDs: map[string]struct{}{
			"incident-core": {}, "committed-import-sources": {}, "record-envelope": {}, "record-revisions": {},
			"timeline-source": {},
			"parties":         {}, "entity-source": {}, "indicator-source": {},
			"artifacts-and-optional-surfaces": {}, "tasks-and-decisions": {},
			"evidence-source-and-handles": {}, "assessment-source": {},
			"links-and-tags": {}, "savedviews": {},
		},
		SpecialConsumers: specialConsumers,
	})
}

func constructIncidentsSourcePort(
	constructor func() (sourceport.Port, error),
) (sourceport.Port, error) {
	port, err := constructor()
	if err != nil {
		return nil, fmt.Errorf("incident portability assembly: Incidents source port: %w", err)
	}
	return port, nil
}
