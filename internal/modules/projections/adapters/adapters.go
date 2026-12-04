package adapters

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
	entityports "github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	evidencecontract "github.com/JochiRaider/cartulary/internal/modules/evidence/projectioncontract"
	evidenceports "github.com/JochiRaider/cartulary/internal/modules/evidence/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	projectionruntime "github.com/JochiRaider/cartulary/internal/modules/projections/internal/runtime"
	projectionstorage "github.com/JochiRaider/cartulary/internal/modules/projections/internal/storage"
	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/restorecontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	taskdecisioncontract "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectioncontract"
	taskdecisionports "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectionports"
	timelineprojection "github.com/JochiRaider/cartulary/internal/modules/timeline/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	workbookrestoreprobe "github.com/JochiRaider/cartulary/internal/modules/workbook/restoreprobe"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
)

type Dependencies struct {
	Postgres            dbport.DB
	LockRecordEndpoints providercontract.LockRecordEndpoints
	Timeline            timelineprojection.Contribution
	Entities            entitycontract.Contribution
	Indicators          indicatorprojection.Contribution
	Assessments         assessmentprojection.Contribution
	Artifacts           artifactprojection.Contribution
	Evidence            evidencecontract.Contribution
	Parties             partyprojection.Contribution
	TasksDecisions      taskdecisioncontract.Contribution
}

type MaintenanceRebuilder interface {
	RebuildIncident(context.Context, uuid.UUID) error
}

// Ports is the fail-closed projection composition result. It exposes only
// immutable descriptor facts, consumer-owned interfaces, and typed owner
// facades; concrete runtime, storage, and query implementations remain private.
type Ports struct {
	catalog                     *projectionruntime.Catalog
	store                       *projectionruntime.Store
	restore                     *projectionruntime.RestoreRebuilder
	maintenance                 MaintenanceRebuilder
	workbookQueries             map[string]workbook.QueryProvider
	timeline                    timelineprojection.Ports
	entityMutationRows          entityports.MutationRows
	entityQueryReader           entityports.QueryReader
	entityReportingReader       entityports.ReportingReader
	indicators                  indicatorprojection.Ports
	assessments                 assessmentprojection.Ports
	artifacts                   artifactprojection.Ports
	evidenceMutationRows        evidenceports.MutationRows
	evidenceAssociationEffects  evidenceports.AssociationEffects
	parties                     partyprojection.Ports
	taskDecisionMutationRows    taskdecisionports.MutationRows
	taskDecisionReportingReader taskdecisionports.ReportingReader
}

func New(dependencies Dependencies) (Ports, error) {
	if dependencies.Postgres == nil {
		return Ports{}, fmt.Errorf("compose Projections: Postgres is required")
	}
	if dependencies.LockRecordEndpoints == nil {
		return Ports{}, fmt.Errorf("compose Projections: record endpoint locker is required")
	}
	contributions := []struct {
		name     string
		contract providercontract.Contribution
	}{
		{name: "Timeline", contract: dependencies.Timeline.ProjectionContribution()},
		{name: "Entities", contract: dependencies.Entities.ProjectionContribution()},
		{name: "Indicators", contract: dependencies.Indicators.ProjectionContribution()},
		{name: "Assessments", contract: dependencies.Assessments.ProjectionContribution()},
		{name: "Artifacts", contract: dependencies.Artifacts.ProjectionContribution()},
		{name: "Evidence", contract: dependencies.Evidence.ProjectionContribution()},
		{name: "Parties", contract: dependencies.Parties.ProjectionContribution()},
		{name: "TasksDecisions", contract: dependencies.TasksDecisions.ProjectionContribution()},
	}
	contracts := make([]providercontract.Contribution, 0, len(contributions))
	for _, contribution := range contributions {
		if contribution.contract.IsZero() {
			return Ports{}, fmt.Errorf("compose Projections: %s contribution is required", contribution.name)
		}
		contracts = append(contracts, contribution.contract)
	}

	catalog, err := projectionruntime.NewCatalog(
		contracts,
		projectionruntime.ProviderSources{
			Timeline:     dependencies.Timeline.Source(),
			Entities:     dependencies.Entities.Source(),
			Indicators:   dependencies.Indicators.Source(),
			Assessments:  dependencies.Assessments.Source(),
			Artifacts:    dependencies.Artifacts.Source(),
			Evidence:     dependencies.Evidence.Source(),
			Parties:      dependencies.Parties.Source(),
			TaskRequests: dependencies.TasksDecisions.TaskRequestSource(),
			Decisions:    dependencies.TasksDecisions.DecisionSource(),
		},
	)
	if err != nil {
		return Ports{}, fmt.Errorf("compose Projections catalog: %w", err)
	}
	physical, err := projectionstorage.New(dependencies.Postgres)
	if err != nil {
		return Ports{}, fmt.Errorf("compose Projections storage: %w", err)
	}
	store, err := projectionruntime.NewStore(dependencies.Postgres, catalog, physical, dependencies.LockRecordEndpoints)
	if err != nil {
		return Ports{}, fmt.Errorf("compose Projections store: %w", err)
	}
	workbookQueries, err := newWorkbookQueryProviders(catalog.DescriptorSet(), store)
	if err != nil {
		return Ports{}, fmt.Errorf("compose Projections Workbook query providers: %w", err)
	}
	restoreRebuilder := projectionruntime.NewRestoreRebuilderFromStore(store)
	entityMutationRows, entityQueryReader, entityReportingReader :=
		projectionruntime.NewEntityPortViewsFromStore(store, dependencies.Entities.Source())
	artifactRows := projectionruntime.NewArtifactRowsFromStore(store, dependencies.Artifacts.Source())
	taskDecisionMutationRows := projectionruntime.NewTaskDecisionMutationRowsFromStore(
		store,
		dependencies.TasksDecisions.TaskRequestSource(),
		dependencies.TasksDecisions.DecisionSource(),
	)
	taskDecisionReportingReader := projectionruntime.NewTaskDecisionReportingReader()
	evidenceRows := projectionruntime.NewEvidenceRowsFromStore(store, dependencies.Evidence.Source())
	ports := Ports{
		catalog:         catalog,
		store:           store,
		restore:         restoreRebuilder,
		maintenance:     store,
		workbookQueries: workbookQueries,
		timeline: timelineprojection.Ports{
			Writer: projectionruntime.NewTimelineRowsFromStore(store),
		},
		entityMutationRows:    entityMutationRows,
		entityQueryReader:     entityQueryReader,
		entityReportingReader: entityReportingReader,
		indicators: indicatorprojection.Ports{
			Rows: projectionruntime.NewIndicatorRowsFromStore(
				store,
				dependencies.Indicators.Source(),
			),
		},
		assessments: assessmentprojection.Ports{
			Rows: projectionruntime.NewAssessmentRowsFromStore(
				store,
				dependencies.Assessments.Source(),
			),
		},
		artifacts: artifactprojection.Ports{
			Rows:   artifactRows,
			Reader: artifactRows,
		},
		evidenceMutationRows:       evidenceRows,
		evidenceAssociationEffects: projectionruntime.NewEvidenceAssociationEffectsFromStore(store),
		parties: partyprojection.Ports{
			Rows: projectionruntime.NewPartyRowsFromStore(store, dependencies.Parties.Source()),
		},
		taskDecisionMutationRows:    taskDecisionMutationRows,
		taskDecisionReportingReader: taskDecisionReportingReader,
	}
	if err := ports.validate(); err != nil {
		return Ports{}, fmt.Errorf("compose Projections ports: %w", err)
	}
	return ports, nil
}

func (ports Ports) DescriptorSet() providercontract.DescriptorSet {
	if ports.catalog == nil {
		return providercontract.DescriptorSet{}
	}
	return ports.catalog.DescriptorSet()
}

func (ports Ports) WorkbookQueryProvider(viewSchemaID string) (workbook.QueryProvider, bool) {
	provider, ok := ports.workbookQueries[viewSchemaID]
	return provider, ok
}

func (ports Ports) RecoveryPorts() restorecontract.ProjectionPorts {
	if ports.restore == nil {
		return restorecontract.ProjectionPorts{}
	}
	return restorecontract.ProjectionPorts{
		Rebuilder:         ports.restore,
		StateContribution: providercontract.RecoveryStateContribution(),
	}
}

func (ports Ports) MaintenanceRebuilder() MaintenanceRebuilder {
	return ports.maintenance
}

func (ports Ports) RestoreProbeQuery() workbookrestoreprobe.ProjectionQuery {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

func (ports Ports) RevisionRows() revisions.ProjectionRefresher {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

func (ports Ports) RevisionLiveRecords() revisions.LiveRecordReader {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

type SourceTextRows interface {
	RefreshRowTx(context.Context, pgx.Tx, string, uuid.UUID) error
	LoadRowTx(context.Context, pgx.Tx, string, uuid.UUID) (map[string]any, error)
}

func (ports Ports) SourceTextRows() SourceTextRows {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

// RecordSummaryLabels reads REQ-01-333a linked record summary labels for live
// records in one incident. Absent, deleted and foreign records are omitted.
type RecordSummaryLabels interface {
	RecordSummaryLabelsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]string, error)
}

func (ports Ports) RecordSummaryLabels() RecordSummaryLabels {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

// RecordReferenceCounterparts describes the counterparts of the
// record-reference read (Core 01 REQ-01-712) by their REQ-01-333a labels and
// REQ-01-615a base surfaces. Absent, deleted and foreign records are omitted.
func (ports Ports) RecordReferenceCounterparts() links.RecordReferenceCounterparts {
	if ports.store == nil {
		return nil
	}
	return recordReferenceCounterparts{store: ports.store}
}

type recordReferenceCounterparts struct{ store *projectionruntime.Store }

func (c recordReferenceCounterparts) DescribeTx(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, recordIDs []uuid.UUID) (map[uuid.UUID]links.RecordReferenceCounterpart, error) {
	summaries, err := c.store.RecordSummariesTx(ctx, tx, incidentID, recordIDs)
	if err != nil {
		return nil, err
	}
	described := make(map[uuid.UUID]links.RecordReferenceCounterpart, len(summaries))
	for recordID, summary := range summaries {
		described[recordID] = links.RecordReferenceCounterpart{DisplayText: summary.DisplayText, ViewSchemaID: summary.ViewSchemaID}
	}
	return described, nil
}

func (ports Ports) ImportRebuilder() incidentbundles.ImportProjectionRebuilder {
	if ports.store == nil {
		return nil
	}
	return ports.store
}

func (ports Ports) Timeline() timelineprojection.Ports { return ports.timeline }

func (ports Ports) EntityMutationRows() entityports.MutationRows {
	return ports.entityMutationRows
}

func (ports Ports) EntityQueryReader() entityports.QueryReader {
	return ports.entityQueryReader
}

func (ports Ports) EntityReportingReader() entityports.ReportingReader {
	return ports.entityReportingReader
}

func (ports Ports) Indicators() indicatorprojection.Ports { return ports.indicators }

func (ports Ports) Assessments() assessmentprojection.Ports { return ports.assessments }

func (ports Ports) Artifacts() artifactprojection.Ports { return ports.artifacts }

func (ports Ports) EvidenceMutationRows() evidenceports.MutationRows {
	return ports.evidenceMutationRows
}

func (ports Ports) EvidenceAssociationEffects() evidenceports.AssociationEffects {
	return ports.evidenceAssociationEffects
}

func (ports Ports) Parties() partyprojection.Ports { return ports.parties }

func (ports Ports) TaskDecisionMutationRows() taskdecisionports.MutationRows {
	return ports.taskDecisionMutationRows
}

func (ports Ports) TaskDecisionReportingReader() taskdecisionports.ReportingReader {
	return ports.taskDecisionReportingReader
}

func (ports Ports) validate() error {
	if ports.catalog == nil || ports.DescriptorSet().Len() == 0 {
		return fmt.Errorf("descriptor catalog is required")
	}
	if ports.store == nil {
		return fmt.Errorf("runtime store is required")
	}
	if ports.restore == nil {
		return fmt.Errorf("restore rebuilder is required")
	}
	if ports.maintenance == nil {
		return fmt.Errorf("maintenance rebuilder is required")
	}
	if len(ports.workbookQueries) == 0 {
		return fmt.Errorf("workbook query providers are required")
	}
	ownerPorts := []struct {
		name  string
		ready bool
	}{
		{name: "Timeline", ready: ports.timeline.Writer != nil},
		{name: "Entities", ready: ports.entityMutationRows != nil && ports.entityQueryReader != nil && ports.entityReportingReader != nil},
		{name: "Indicators", ready: ports.indicators.Rows != nil},
		{name: "Assessments", ready: ports.assessments.Rows != nil},
		{name: "Artifacts", ready: ports.artifacts.Rows != nil && ports.artifacts.Reader != nil},
		{name: "Evidence", ready: ports.evidenceMutationRows != nil && ports.evidenceAssociationEffects != nil},
		{name: "Parties", ready: ports.parties.Rows != nil},
		{name: "Tasks/Decisions", ready: ports.taskDecisionMutationRows != nil && ports.taskDecisionReportingReader != nil},
	}
	for _, owner := range ownerPorts {
		if !owner.ready {
			return fmt.Errorf("%s ports are incomplete", owner.name)
		}
	}
	return nil
}

func newWorkbookQueryProviders(
	descriptors providercontract.DescriptorSet,
	store *projectionruntime.Store,
) (map[string]workbook.QueryProvider, error) {
	providers := make(map[string]workbook.QueryProvider)
	for _, descriptor := range descriptors.All() {
		if descriptor.Status != providercontract.ProviderStatusActive {
			continue
		}
		for _, candidate := range descriptor.ViewSchemaIDs {
			if !store.Supports(candidate) {
				continue
			}
			viewSchemaID := candidate
			provider, err := workbook.NewQueryProvider(
				func(ctx context.Context, command workbook.QueryCommand) (querypage.Result, error) {
					if command.ViewSchemaID != viewSchemaID {
						return querypage.Result{}, fmt.Errorf(
							"projection query contribution %q received view schema %q",
							viewSchemaID,
							command.ViewSchemaID,
						)
					}
					return store.QueryRowsPage(
						ctx,
						command.IncidentID,
						viewSchemaID,
						command.Query,
						command.Window,
					)
				},
				func(ctx context.Context, command workbook.LocateCommand) (querypage.Location, error) {
					if command.ViewSchemaID != viewSchemaID {
						return querypage.Location{}, fmt.Errorf("wrong locator surface")
					}
					return store.LocateRows(ctx, command.IncidentID, viewSchemaID, command.RecordID, command.Query)
				},
			)
			if err != nil {
				return nil, fmt.Errorf("construct query provider %q: %w", viewSchemaID, err)
			}
			providers[viewSchemaID] = provider
		}
	}
	return providers, nil
}

func (ports Ports) LinkRows() links.ProjectionRows {
	if ports.store == nil {
		return nil
	}
	return ports.store
}
