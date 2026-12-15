package incidentbundles

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/importfinalizerport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
)

// ModuleDependencies is the complete Incident Bundles production composition
// boundary. NewModule rejects every missing reference dependency before any
// worker or route can be published.
type ModuleDependencies struct {
	Staging            stagedobjects.StreamAllocator
	ArtifactReferences ArtifactReferenceSource
	Postgres           *pgxpool.Pool
	JobTransactions    JobTransactions
	JobOperations      JobOperations
	JobRunner          JobRunner
	Storage            BundleStorage
	Limits             Limits
	// AttemptOperationTimeout is the Jobs runtime policy's attempt-operation
	// timeout. It bounds the detached work the module runs outside an attempt.
	AttemptOperationTimeout time.Duration
	ImportFinalizer         importfinalizerport.Finalizer
	JobFinalizer            JobSuccessFinalizer
	Portability             *PortabilityOrchestrator
	IncidentPublicationLock IncidentPublicationLock
	ProjectionRebuilder     ImportProjectionRebuilder
	SourceCatalog           *sourceport.Catalog
	BlobPortability         BlobPortability
	ReferencePacks          reference_data.IncidentReferences
	Now                     func() time.Time
	// MemberReads is test evidence only; production composition passes nil.
	MemberReads MemberReadObserver
	// Reconciliation reports each storage reconciliation sweep.
	Reconciliation ReconciliationObserver
}

// Module is the sole production construction facade for Incident Bundles.
// Application composition completes its explicit lifecycle before routes are
// admitted: install the coordinator, register the worker, then bind routes.
type Module struct {
	mu sync.Mutex

	pool             *pgxpool.Pool
	store            *store
	worker           *incidentBundleWorker
	importer         importer
	jobs             JobTransactions
	storage          BundleStorage
	now              func() time.Time
	transactions     *crossownertransaction.Coordinator
	reconciler       *storageReconciler
	workerRegistered bool
}

// NewModule validates the complete dependency graph and constructs quiescent
// owner state. It does not publish a worker or routes.
func NewModule(dependencies ModuleDependencies) (*Module, error) {
	switch {
	case dependencies.Postgres == nil:
		return nil, errors.New("incident bundle PostgreSQL dependency is required")
	case dependencies.JobTransactions == nil:
		return nil, errors.New("incident bundle Jobs transaction dependency is required")
	case dependencies.JobOperations == nil:
		return nil, errors.New("incident bundle Jobs operations dependency is required")
	case dependencies.JobRunner == nil:
		return nil, errors.New("incident bundle Jobs runner dependency is required")
	case dependencies.Staging == nil:
		return nil, errors.New("incident bundle streamed staging dependency is required")
	case dependencies.Storage == nil:
		return nil, errors.New("incident bundle storage dependency is required")
	case dependencies.ImportFinalizer == nil:
		return nil, errors.New("incident bundle import finalizer dependency is required")
	case dependencies.JobFinalizer == nil:
		return nil, errors.New("incident bundle job finalizer dependency is required")
	case dependencies.Portability == nil:
		return nil, errors.New("incident bundle portability dependency is required")
	case dependencies.IncidentPublicationLock == nil:
		return nil, errors.New("incident bundle publication lock dependency is required")
	case dependencies.ProjectionRebuilder == nil:
		return nil, errors.New("incident bundle projection rebuilder dependency is required")
	case dependencies.SourceCatalog == nil:
		return nil, errors.New("incident bundle source catalog dependency is required")
	case dependencies.BlobPortability == nil:
		return nil, errors.New("incident bundle blob portability dependency is required")
	case dependencies.ArtifactReferences == nil:
		return nil, errors.New("incident bundle artifact reference source is required")
	case dependencies.ReferencePacks == nil:
		return nil, errors.New("incident bundle Reference Pack retention dependency is required")
	case dependencies.Now == nil:
		return nil, errors.New("incident bundle clock is required")
	case dependencies.Reconciliation == nil:
		return nil, errors.New("incident bundle reconciliation observer is required")
	case dependencies.AttemptOperationTimeout <= 0:
		return nil, errors.New("incident bundle attempt-operation timeout must be positive")
	}
	if err := dependencies.Limits.validate(); err != nil {
		return nil, err
	}
	if err := requireIncidentFirst(dependencies.SourceCatalog); err != nil {
		return nil, err
	}
	now := dependencies.Now
	store := newStore(dependencies.Postgres, dependencies.JobTransactions, dependencies.AttemptOperationTimeout)
	// The importer and exporter are assembled once. Import jobs prepare with the
	// same importer that TransactionCapabilities hands the final writer.
	importer := importer{
		artifactReferences: dependencies.ArtifactReferences,
		pool:               dependencies.Postgres,
		blobPort:           dependencies.BlobPortability,
		finalizer:          dependencies.ImportFinalizer,
		projectionRebuild:  dependencies.ProjectionRebuilder,
		sourceCatalog:      dependencies.SourceCatalog,
		referencePacks:     dependencies.ReferencePacks,
	}
	exporter := bundleBuilder{
		staging:            dependencies.Staging,
		limits:             dependencies.Limits,
		artifactReferences: dependencies.ArtifactReferences,
		pool:               dependencies.Postgres,
		blobPort:           dependencies.BlobPortability,
		portability:        dependencies.Portability,
		sourceCatalog:      dependencies.SourceCatalog,
		referencePacks:     dependencies.ReferencePacks,
	}
	worker := newIncidentBundleWorker(workerDependencies{
		exporter:         exporter,
		importer:         importer,
		store:            store,
		jobManager:       dependencies.JobOperations,
		jobRunner:        dependencies.JobRunner,
		storage:          dependencies.Storage,
		staging:          dependencies.Staging,
		jobFinalizer:     dependencies.JobFinalizer,
		portability:      dependencies.Portability,
		publicationLock:  dependencies.IncidentPublicationLock,
		referencePacks:   dependencies.ReferencePacks,
		limits:           dependencies.Limits,
		operationTimeout: dependencies.AttemptOperationTimeout,
		now:              now,
		memberReads:      dependencies.MemberReads,
	})
	return &Module{
		pool:     dependencies.Postgres,
		store:    store,
		worker:   worker,
		importer: importer,
		jobs:     dependencies.JobTransactions,
		storage:  dependencies.Storage,
		now:      now,
		reconciler: &storageReconciler{
			store: store, storage: dependencies.Storage, jobs: dependencies.JobOperations,
			passTimeout: reconciliationTimeout, observer: dependencies.Reconciliation,
		},
	}, nil
}

// requireIncidentFirst admits a source catalog whose first family is the
// incident: the final transaction applies it before every other family.
func requireIncidentFirst(catalog *sourceport.Catalog) error {
	ports := catalog.Ports()
	if len(ports) == 0 || ports[0].Descriptor().FamilyID != incidentSourceFamily {
		return errors.New("incident bundle source catalog must begin with the incident family")
	}
	return nil
}

// TransactionCapabilities exposes the Incident Bundles logical capability
// over an application-owned physical transaction.
func (m *Module) TransactionCapabilities(participantID string, tx pgx.Tx) (crossownertransaction.ReadCapability, crossownertransaction.WriteCapability, error) {
	if participantID != ImportTransactionParticipantID {
		return nil, nil, fmt.Errorf("%w: %s", crossownertransaction.ErrParticipantSet, participantID)
	}
	return &importTransactionReader{tx: tx, jobs: m.jobs},
		&importTransactionWriter{tx: tx, importer: m.importer, jobs: m.jobs}, nil
}

// InstallCrossOwnerCoordinator completes the application-owned transaction
// edge exactly once while the module remains unpublished.
func (m *Module) InstallCrossOwnerCoordinator(coordinator *crossownertransaction.Coordinator) error {
	if coordinator == nil {
		return errors.New("incident bundle cross-owner transaction coordinator is required")
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.transactions != nil {
		return errors.New("incident bundle cross-owner transaction coordinator already installed")
	}
	if m.workerRegistered {
		return errors.New("incident bundle worker was registered before coordinator installation")
	}
	m.transactions = coordinator
	m.worker.transactions = coordinator
	return nil
}

// RegisterBundleWorker publishes the named worker exactly once and only after
// the coordinator has been installed.
func (m *Module) RegisterBundleWorker() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.transactions == nil {
		return errors.New("incident bundle cross-owner transaction coordinator is not installed")
	}
	if m.workerRegistered {
		return errors.New("incident bundle worker is already registered")
	}
	if err := m.worker.registerJobHandler(); err != nil {
		return fmt.Errorf("register incident bundle worker: %w", err)
	}
	m.workerRegistered = true
	return nil
}

func (m *Module) routeDependenciesReady() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if m.transactions == nil {
		return errors.New("incident bundle cross-owner transaction coordinator is not installed")
	}
	if !m.workerRegistered {
		return errors.New("incident bundle worker is not registered")
	}
	return nil
}
