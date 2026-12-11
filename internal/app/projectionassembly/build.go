package projectionassembly

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/app/timelinefactassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	entityprovider "github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/projectionprovider"
	entitycontract "github.com/JochiRaider/cartulary/internal/modules/entities/projectioncontract"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	indicatorowner "github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	projectionadapters "github.com/JochiRaider/cartulary/internal/modules/projections/adapters"
	"github.com/JochiRaider/cartulary/internal/modules/projections/providercontract"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	"github.com/JochiRaider/cartulary/internal/modules/recovery/restorecontract"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	timelineprovider "github.com/JochiRaider/cartulary/internal/modules/timeline/projectionprovider"
	timelineprojection "github.com/JochiRaider/cartulary/internal/modules/timeline/workbookprojection"
	workbookrestoreprobe "github.com/JochiRaider/cartulary/internal/modules/workbook/restoreprobe"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/workbookprobe"
)

// Build is the sole global application constructor for the Projections
// subsystem. It constructs source-owner contributions and delegates the
// executable module graph to adapters.New.
func Build(db dbport.DB) (*Runtime, error) {
	if isNilDependency(db) {
		return nil, fmt.Errorf("assemble projections: postgres is required")
	}
	timelineContribution, err := timelineprojection.NewContribution(timelineprovider.NewSource(timelinefactassembly.NewLinkReader()))
	if err != nil {
		return nil, fmt.Errorf("assemble Timeline projection contribution: %w", err)
	}
	entitiesContribution, err := entitycontract.NewContribution(entityprovider.NewSource())
	if err != nil {
		return nil, fmt.Errorf("assemble Entities projection contribution: %w", err)
	}
	indicatorsContribution, err := indicatorowner.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Indicators projection contribution: %w", err)
	}
	assessmentsContribution, err := assessmentassembly.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Assessments projection contribution: %w", err)
	}
	artifactsContribution, err := artifacts.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Artifacts projection contribution: %w", err)
	}
	evidenceContribution, err := evidence.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Evidence projection contribution: %w", err)
	}
	partiesContribution, err := parties.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Parties projection contribution: %w", err)
	}
	taskDecisionContribution, err := tasksdecisions.NewProjectionContribution()
	if err != nil {
		return nil, fmt.Errorf("assemble Tasks/Decisions projection contribution: %w", err)
	}
	ports, err := projectionadapters.New(projectionadapters.Dependencies{
		Postgres:            db,
		LockRecordEndpoints: lockRecordEndpoints,
		Timeline:            timelineContribution,
		Entities:            entitiesContribution,
		Indicators:          indicatorsContribution,
		Assessments:         assessmentsContribution,
		Artifacts:           artifactsContribution,
		Evidence:            evidenceContribution,
		Parties:             partiesContribution,
		TasksDecisions:      taskDecisionContribution,
	})
	if err != nil {
		return nil, fmt.Errorf("assemble Projections runtime: %w", err)
	}
	entityLiveRows, err := hostidentity.NewLiveRowReader(ports.EntityQueryReader())
	if err != nil {
		return nil, fmt.Errorf("assemble Revisions live rows: %w", err)
	}
	liveRecords, err := newRevisionLiveRecords(ports.RevisionLiveRecords(), entityLiveRows)
	if err != nil {
		return nil, fmt.Errorf("assemble Revisions live rows: %w", err)
	}
	return &Runtime{ports: ports, liveRecords: liveRecords}, nil
}

func NewRecoveryServices(db dbport.DB) (
	restorecontract.ProjectionRebuilder,
	workbookprobe.Executor,
	error,
) {
	runtime, err := Build(db)
	if err != nil {
		return nil, nil, err
	}
	recovery := runtime.RecoveryPorts()
	registry, err := workbookrestoreprobe.NewRegistry(
		runtime.RestoreProbeQuery(),
		timeline.RestoreWorkbookProbeRegistration(),
	)
	if err != nil {
		return nil, nil, fmt.Errorf("assemble restore workbook probe registry: %w", err)
	}
	return recovery.Rebuilder, registry, nil
}

func lockRecordEndpoints(ctx context.Context, tx pgx.Tx, incidentID uuid.UUID, ids []uuid.UUID) ([]providercontract.RecordEndpoint, error) {
	envelopes, err := records.LockIncidentEnvelopeIdentitiesTx(ctx, tx, incidentID, ids)
	if err != nil {
		return nil, err
	}
	endpoints := make([]providercontract.RecordEndpoint, len(envelopes))
	for i, envelope := range envelopes {
		endpoints[i] = providercontract.RecordEndpoint{RecordID: envelope.RecordID, RecordType: envelope.RecordType}
	}
	return endpoints, nil
}
