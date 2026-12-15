package imports

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type service struct {
	importedAttributions     sourceport.PortableAttributionResolver
	store                    *store
	applyTransactions        ApplyTransactions
	analyticalTransactions   *crossownertransaction.Coordinator
	incidentAccess           *admission.Checker
	authStore                *authn.Store
	jobManager               importJobOperations
	jobRunner                importJobRunner
	cursorCodec              *pagination.Codec
	limits                   Limits
	archiveLimits            ArchiveLimits
	ownerCreateRegistry      *ownerfacade.ImportOwnerCreateRegistry
	extensionImportFacades   map[analyticalImportTargetKey]ExtensionImportFacade
	extensionProfileAdmitted func(string) bool
	jobSuccessFinalizer      JobSuccessFinalizer
	sourceStaging            SourceStaging
	now                      func() time.Time
}

type importJobTransactions interface {
	CreateQueuedTx(context.Context, pgx.Tx, jobs.EnqueueParams, time.Time) (jobs.Resource, error)
	ValidateExecutionTx(context.Context, pgx.Tx, jobs.Execution) error
	ValidateCancellationExecutionTx(context.Context, pgx.Tx, jobs.Execution) error
}

type importJobOperations interface {
	HandlerPayload(context.Context, jobs.Execution) (json.RawMessage, error)
	ObserveExecution(context.Context, jobs.Execution) (jobs.Resource, error)
	ObserveCancellation(context.Context, jobs.Execution, context.CancelCauseFunc) func()
	UpdateProgress(context.Context, jobs.Execution, jobs.Progress, *string) (jobs.Resource, error)
	CompleteCanceled(context.Context, jobs.Execution, jobs.CancellationCompletion) (jobs.Resource, error)
}

type importJobRunner interface {
	RegisterHandler(string, jobs.HandlerFunc) error
	Notify(uuid.UUID)
}

// SourceStaging spools one upload into private scratch space, so a request
// never holds a whole source in memory. write may emit at most maxBytes. The
// returned reader reads the staged bytes from the start, and closing it
// releases the space.
type SourceStaging interface {
	StageSource(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error)
}

// ApplyTransactions opens a mutation transaction with participating owners'
// shared guards acquired before Imports locks jobs, incidents, or records.
type ApplyTransactions interface {
	BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error)
}

type ModuleDependencies struct {
	ImportedAttributions      sourceport.PortableAttributionResolver
	Postgres                  dbport.DB
	ApplyTransactions         ApplyTransactions
	AnalyticalTransactions    *crossownertransaction.Coordinator
	JobTransactions           importJobTransactions
	JobOperations             importJobOperations
	JobRunner                 importJobRunner
	Limits                    Limits
	ArchiveLimits             ArchiveLimits
	OwnerCreateRegistry       *ownerfacade.ImportOwnerCreateRegistry
	RevisionAppender          *revisions.Appender
	ExtensionProfileAdmission func(string) bool
	JobSuccessFinalizer       JobSuccessFinalizer
	SourceStaging             SourceStaging
	ExtensionImportFacades    []ExtensionImportFacade
	Env                       map[string]string
	CursorCodec               *pagination.Codec
	Now                       func() time.Time
}

type Module struct {
	service *service
}

func NewModule(dependencies ModuleDependencies) (*Module, error) {
	if nilInterface(dependencies.Postgres) {
		return nil, fmt.Errorf("imports module requires PostgreSQL")
	}
	if nilInterface(dependencies.ApplyTransactions) {
		return nil, fmt.Errorf("imports module requires apply transactions")
	}
	if nilInterface(dependencies.JobTransactions) {
		return nil, fmt.Errorf("imports module requires Jobs transactions")
	}
	if nilInterface(dependencies.JobOperations) {
		return nil, fmt.Errorf("imports module requires Jobs operations")
	}
	if nilInterface(dependencies.JobRunner) {
		return nil, fmt.Errorf("imports module requires a Jobs runner")
	}
	if dependencies.OwnerCreateRegistry == nil {
		return nil, fmt.Errorf("imports module requires an owner-create registry")
	}
	if nilInterface(dependencies.ImportedAttributions) {
		return nil, fmt.Errorf("imports module requires historical attribution reads")
	}
	if dependencies.RevisionAppender == nil {
		return nil, fmt.Errorf("imports module requires a Revisions appender")
	}
	if dependencies.ExtensionProfileAdmission == nil {
		return nil, fmt.Errorf("imports module requires extension profile admission")
	}
	if nilInterface(dependencies.JobSuccessFinalizer) {
		return nil, fmt.Errorf("imports module requires a job finalizer")
	}
	if nilInterface(dependencies.SourceStaging) {
		return nil, fmt.Errorf("imports module requires source staging")
	}
	if err := validateModuleLimits(dependencies.Limits, dependencies.ArchiveLimits); err != nil {
		return nil, err
	}
	keys, err := authn.LoadMasterKeys(dependencies.Env)
	if err != nil {
		return nil, fmt.Errorf("load auth master key: %w", err)
	}
	now := dependencies.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	cursorCodec := dependencies.CursorCodec
	if cursorCodec == nil {
		cursorKey, err := authn.DerivePurposeKey(keys, "pagination-cursor-v2")
		if err != nil {
			return nil, err
		}
		cursorCodec = pagination.NewCodec(cursorKey)
	}
	extensionImportFacades, err := validateExtensionImportFacades(
		dependencies.ExtensionImportFacades,
		dependencies.ExtensionProfileAdmission,
	)
	if err != nil {
		return nil, err
	}
	if len(extensionImportFacades) > 0 && dependencies.AnalyticalTransactions == nil {
		return nil, fmt.Errorf("imports module requires analytical transactions")
	}
	service := &service{
		importedAttributions:   dependencies.ImportedAttributions,
		applyTransactions:      dependencies.ApplyTransactions,
		analyticalTransactions: dependencies.AnalyticalTransactions,
		store: newStore(
			dependencies.Postgres,
			dependencies.RevisionAppender,
			dependencies.JobTransactions,
		),
		incidentAccess:           admission.NewChecker(dependencies.Postgres),
		authStore:                authn.NewStore(dependencies.Postgres),
		jobManager:               dependencies.JobOperations,
		jobRunner:                dependencies.JobRunner,
		cursorCodec:              cursorCodec,
		limits:                   dependencies.Limits,
		archiveLimits:            dependencies.ArchiveLimits,
		ownerCreateRegistry:      dependencies.OwnerCreateRegistry,
		extensionImportFacades:   extensionImportFacades,
		extensionProfileAdmitted: dependencies.ExtensionProfileAdmission,
		jobSuccessFinalizer:      dependencies.JobSuccessFinalizer,
		sourceStaging:            dependencies.SourceStaging,
		now:                      now,
	}
	return &Module{service: service}, nil
}

func (m *Module) RegisterRoutes() httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		if m == nil || m.service == nil {
			return fmt.Errorf("imports module unavailable")
		}
		return bindRoutes(mux, deps, m.service)
	}
}

func (m *Module) RegisterWorkers() error {
	if m == nil || m.service == nil {
		return fmt.Errorf("imports module unavailable")
	}
	return m.service.registerJobHandlers()
}

func validateModuleLimits(limits Limits, archiveLimits ArchiveLimits) error {
	checks := []struct {
		name  string
		value int64
	}{
		{name: "MaxCSVSourceBytes", value: limits.MaxCSVSourceBytes},
		{name: "MaxXLSXSourceBytes", value: limits.MaxXLSXSourceBytes},
		{name: "MaxRows", value: limits.MaxRows},
		{name: "MaxColumns", value: limits.MaxColumns},
		{name: "MaxCells", value: limits.MaxCells},
		{name: "MaxUnitsPerSession", value: limits.MaxUnitsPerSession},
		{name: "MaxDiscoveredCellsPerSession", value: limits.MaxDiscoveredCellsPerSession},
		{name: "DefaultMaxExtractedBytes", value: archiveLimits.DefaultMaxExtractedBytes},
		{name: "MaxCompressionRatio", value: archiveLimits.MaxCompressionRatio},
		{name: "MaxMembers", value: archiveLimits.MaxMembers},
	}
	for _, check := range checks {
		if check.value <= 0 {
			return fmt.Errorf("imports module limit %s must be positive", check.name)
		}
	}
	return nil
}
