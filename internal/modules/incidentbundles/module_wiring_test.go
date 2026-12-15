package incidentbundles

import (
	"context"
	"errors"
	"io"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/JochiRaider/cartulary/internal/modules/crossownertransaction"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/artifactport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/importfinalizerport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/httpapiextensions"
)

func TestModuleLifecycleAndComposition_Unit(t *testing.T) {
	projections := httpapiextensions.New(t, []httpapi.ExtensionProfile{{ProfileID: ProfileID, Claimed: true}})
	// The routes bind for central admission (Core 01 REQ-01-707), which needs
	// the injected authenticator.
	deps := projections.Dependencies(httpapi.DependencySet{Authenticator: httpauth.NewAuthenticator(httpauth.Options{Now: time.Now})})
	dependencies := moduleTestDependencies()
	runner := dependencies.JobRunner.(*registrationRunnerStub)
	module, err := NewModule(dependencies)
	if err != nil {
		t.Fatalf("construct complete module: %v", err)
	}
	mux := http.NewServeMux()
	registrar := module.RegisterRoutes()
	if err := registrar(mux, deps); err == nil || !strings.Contains(err.Error(), "coordinator is not installed") {
		t.Fatalf("routes before coordinator error = %v", err)
	}
	request := httptest.NewRequest(http.MethodGet, "/api/v1/incident-bundles/11111111-1111-1111-1111-111111111111", nil)
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusNotFound {
		t.Fatalf("failed lifecycle published a partial route: status=%d", response.Code)
	}

	coordinator := &crossownertransaction.Coordinator{}
	if err := module.InstallCrossOwnerCoordinator(nil); err == nil || !strings.Contains(err.Error(), "coordinator is required") {
		t.Fatalf("nil coordinator error = %v", err)
	}
	if err := module.InstallCrossOwnerCoordinator(coordinator); err != nil {
		t.Fatalf("install coordinator: %v", err)
	}
	if err := module.InstallCrossOwnerCoordinator(coordinator); err == nil || !strings.Contains(err.Error(), "already installed") {
		t.Fatalf("duplicate coordinator error = %v", err)
	}
	if err := registrar(mux, deps); err == nil || !strings.Contains(err.Error(), "worker is not registered") {
		t.Fatalf("routes before worker error = %v", err)
	}
	if err := module.RegisterBundleWorker(); err != nil {
		t.Fatalf("register worker: %v", err)
	}
	// The handler registered under the worker's name is the worker's attempt
	// entry: it observes the execution before anything else.
	observeErr := errors.New("execution observation failed")
	module.worker.jobManager = &recordingJobOperations{observeErr: observeErr}
	if runner.name != bundleWorkerKind || runner.handler == nil {
		t.Fatalf("registered handler %q (present %t); want %q", runner.name, runner.handler != nil, bundleWorkerKind)
	}
	if err := runner.handler(t.Context(), jobs.Execution{}); !errors.Is(err, observeErr) {
		t.Fatalf("registered handler returned %v; want the worker's observation failure", err)
	}
	if err := module.RegisterBundleWorker(); err == nil || !strings.Contains(err.Error(), "already registered") {
		t.Fatalf("duplicate worker registration error = %v", err)
	}
	if err := registrar(mux, deps); err != nil {
		t.Fatalf("bind routes after lifecycle completion: %v", err)
	}

	unordered, err := NewModule(moduleTestDependencies())
	if err != nil {
		t.Fatalf("construct unordered module: %v", err)
	}
	if err := unordered.RegisterBundleWorker(); err == nil || !strings.Contains(err.Error(), "coordinator is not installed") {
		t.Fatalf("worker before coordinator error = %v", err)
	}

	t.Run("worker preparation and the final writer share one importer", func(t *testing.T) {
		dependencies := assemblyParityDependencies()
		module, err := NewModule(dependencies)
		if err != nil {
			t.Fatal(err)
		}
		_, write, err := module.TransactionCapabilities(ImportTransactionParticipantID, importerParityTx{})
		if err != nil {
			t.Fatal(err)
		}
		writer, ok := write.(*importTransactionWriter)
		if !ok {
			t.Fatalf("import write capability = %T", write)
		}
		want := importer{
			artifactReferences: dependencies.ArtifactReferences,
			pool:               dependencies.Postgres,
			blobPort:           dependencies.BlobPortability,
			finalizer:          dependencies.ImportFinalizer,
			projectionRebuild:  dependencies.ProjectionRebuilder,
			sourceCatalog:      dependencies.SourceCatalog,
			referencePacks:     dependencies.ReferencePacks,
		}
		if writer.importer != want {
			t.Fatalf("final writer importer = %#v, want the module dependencies %#v", writer.importer, want)
		}
		if prepared := workerImporter(module.worker); prepared != want {
			t.Fatalf("worker preparation importer = %#v, want the module dependencies %#v", prepared, want)
		}
	})

	t.Run("export jobs build through the module's one exporter", func(t *testing.T) {
		dependencies := assemblyParityDependencies()
		module, err := NewModule(dependencies)
		if err != nil {
			t.Fatal(err)
		}
		want := bundleBuilder{
			limits:             dependencies.Limits,
			artifactReferences: dependencies.ArtifactReferences,
			pool:               dependencies.Postgres,
			blobPort:           dependencies.BlobPortability,
			portability:        dependencies.Portability,
			sourceCatalog:      dependencies.SourceCatalog,
			referencePacks:     dependencies.ReferencePacks,
		}
		if module.worker.exporter != want {
			t.Fatalf("worker exporter = %#v, want the module dependencies %#v", module.worker.exporter, want)
		}
	})
}

func TestNewModuleRejectsEachMissingDependency_Unit(t *testing.T) {
	baseline := moduleTestDependencies()
	tests := []struct {
		name   string
		want   string
		mutate func(*ModuleDependencies)
	}{
		{name: "PostgreSQL", want: "PostgreSQL", mutate: func(dependencies *ModuleDependencies) { dependencies.Postgres = nil }},
		{name: "Jobs transactions", want: "Jobs transaction", mutate: func(dependencies *ModuleDependencies) { dependencies.JobTransactions = nil }},
		{name: "Jobs operations", want: "Jobs operations", mutate: func(dependencies *ModuleDependencies) { dependencies.JobOperations = nil }},
		{name: "Jobs runner", want: "Jobs runner", mutate: func(dependencies *ModuleDependencies) { dependencies.JobRunner = nil }},
		{name: "streamed staging", want: "streamed staging", mutate: func(dependencies *ModuleDependencies) { dependencies.Staging = nil }},
		{name: "storage", want: "storage", mutate: func(dependencies *ModuleDependencies) { dependencies.Storage = nil }},
		{name: "import finalizer", want: "import finalizer", mutate: func(dependencies *ModuleDependencies) { dependencies.ImportFinalizer = nil }},
		{name: "job finalizer", want: "job finalizer", mutate: func(dependencies *ModuleDependencies) { dependencies.JobFinalizer = nil }},
		{name: "portability", want: "portability", mutate: func(dependencies *ModuleDependencies) { dependencies.Portability = nil }},
		{name: "publication lock", want: "publication lock", mutate: func(dependencies *ModuleDependencies) { dependencies.IncidentPublicationLock = nil }},
		{name: "projection rebuild", want: "projection rebuilder", mutate: func(dependencies *ModuleDependencies) { dependencies.ProjectionRebuilder = nil }},
		{name: "source catalog", want: "source catalog", mutate: func(dependencies *ModuleDependencies) { dependencies.SourceCatalog = nil }},
		{name: "blob portability", want: "blob portability", mutate: func(dependencies *ModuleDependencies) { dependencies.BlobPortability = nil }},
		{name: "artifact reference source", want: "artifact reference source", mutate: func(dependencies *ModuleDependencies) { dependencies.ArtifactReferences = nil }},
		{name: "Reference Pack retention", want: "Reference Pack retention", mutate: func(dependencies *ModuleDependencies) { dependencies.ReferencePacks = nil }},
		{name: "clock", want: "clock is required", mutate: func(dependencies *ModuleDependencies) { dependencies.Now = nil }},
		// The import applies the incident family before every family that
		// depends on it, so the catalog order is admitted once here.
		{name: "catalog not led by incident", want: "must begin with the incident family", mutate: func(dependencies *ModuleDependencies) {
			dependencies.SourceCatalog = testSourceCatalog("fixture")
		}},
		// Construction admits the configured limits and the Jobs timeout once;
		// no reader substitutes a default for a non-positive value.
		{name: "no reconciliation observer", want: "reconciliation observer is required", mutate: func(dependencies *ModuleDependencies) { dependencies.Reconciliation = nil }},
		{name: "zero attempt-operation timeout", want: "attempt-operation timeout", mutate: func(dependencies *ModuleDependencies) { dependencies.AttemptOperationTimeout = 0 }},
		{name: "negative attempt-operation timeout", want: "attempt-operation timeout", mutate: func(dependencies *ModuleDependencies) { dependencies.AttemptOperationTimeout = -time.Second }},
		{name: "zero member limit", want: "limits must be positive", mutate: func(dependencies *ModuleDependencies) { dependencies.Limits.Archives.MaxMembers = 0 }},
		{name: "zero compression ratio", want: "limits must be positive", mutate: func(dependencies *ModuleDependencies) { dependencies.Limits.Archives.MaxCompressionRatio = 0 }},
		{name: "zero extracted bytes", want: "limits must be positive", mutate: func(dependencies *ModuleDependencies) { dependencies.Limits.IncidentBundles.MaxExtractedBytes = 0 }},
		{name: "negative extracted bytes", want: "limits must be positive", mutate: func(dependencies *ModuleDependencies) { dependencies.Limits.IncidentBundles.MaxExtractedBytes = -1 }},
		{name: "extracted bytes whose stored ceiling overflows", want: "leaves no room for the", mutate: func(dependencies *ModuleDependencies) {
			dependencies.Limits.IncidentBundles.MaxExtractedBytes = math.MaxInt64 - archiveOverheadBytes + 1
		}},
		{name: "members whose TAR framing bound overflows", want: "overflow the TAR framing bound", mutate: func(dependencies *ModuleDependencies) {
			dependencies.Limits.Archives.MaxMembers = math.MaxInt64 / tarMemberFramingBytes
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := baseline
			test.mutate(&dependencies)
			_, err := NewModule(dependencies)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("missing %s error = %v; want %q", test.name, err, test.want)
			}
		})
	}
}

func moduleTestDependencies() ModuleDependencies {
	return ModuleDependencies{
		Staging:                 moduleStagingStub{},
		Postgres:                &pgxpool.Pool{},
		JobTransactions:         jobAdmissionStub{},
		JobOperations:           &recordingJobOperations{},
		JobRunner:               &registrationRunnerStub{},
		Storage:                 &recordingBundleStorage{},
		ImportFinalizer:         importFinalizerStub{},
		JobFinalizer:            jobFinalizerStub{},
		Portability:             &PortabilityOrchestrator{},
		IncidentPublicationLock: publicationLockStub{},
		ProjectionRebuilder:     projectionRebuilderStub{},
		SourceCatalog:           testSourceCatalog(incidentSourceFamily),
		BlobPortability:         &recordingBlobPortability{},
		ReferencePacks:          referenceRetentionStub{},
		ArtifactReferences:      referenceRetentionStub{},
		Limits:                  testLimits(),
		AttemptOperationTimeout: testAttemptOperationTimeout,
		Now:                     time.Now,
		Reconciliation:          discardReconciliation{},
	}
}

// testSourceCatalog admits one inert source family.
func testSourceCatalog(family string) *sourceport.Catalog {
	path := "data/" + family + ".ndjson"
	catalog, err := sourceport.NewCatalog(sourceport.CatalogOptions{
		Ports: []sourceport.Port{sourceport.NewAdapter(sourceport.AdapterOptions{
			Descriptor: sourceport.Descriptor{
				FamilyID: family, ContractMajor: sourceport.ContractMajor, OwnerID: "module." + family,
				OwnerRelationIDs: []string{"owner"},
				Paths:            []sourceport.Path{{LogicalPath: path, ContentRole: "source_rows", Versions: []int{8}, StableIdentity: []string{"id"}, StableIdentityInvariantID: family + ".source_identity_admitted"}},
				InvariantIDs:     []string{family + ".source_identity_admitted"},
			},
			Export: func(context.Context, sourceport.ExportContext) error { return nil },
			Prepare: func(context.Context, incidentportability.MemberReader, sourceport.ImportContext) (any, error) {
				return nil, nil
			},
			Apply:    func(context.Context, pgx.Tx, any, sourceport.ImportContext) error { return nil },
			Validate: func(context.Context, pgx.Tx, any, sourceport.ImportContext) error { return nil },
		})},
		RequiredPathsByVersion: map[int][]string{8: {path}},
		AllowedRelationIDs:     map[string]struct{}{"owner": {}},
	})
	if err != nil {
		panic(err)
	}
	return catalog
}

type referenceRetentionStub struct{}

func (referenceRetentionStub) ReferenceBindingsTx(context.Context, pgx.Tx, uuid.UUID) ([]reference_data.SetBinding, error) {
	return nil, nil
}

func (referenceRetentionStub) RunImportExecution(context.Context, jobs.Execution, time.Time, func(context.Context, *reference_data.IncidentReferenceExecution) error) error {
	return errors.New("unexpected worker execution in registration stub")
}
func (referenceRetentionStub) PrepareImport(context.Context, reference_data.IncidentReferenceImportRequest) (*reference_data.PreparedReferenceImport, error) {
	return nil, nil
}
func (referenceRetentionStub) ApplyImportTx(context.Context, pgx.Tx, *reference_data.PreparedReferenceImport) error {
	return nil
}
func (referenceRetentionStub) ExportContentTx(context.Context, pgx.Tx, reference_data.IncidentReferenceExportRequest) ([]byte, error) {
	return nil, nil
}
func (referenceRetentionStub) ExportTx(context.Context, pgx.Tx, uuid.UUID, []reference_data.SetBinding) ([]byte, error) {
	return referencefixture.EmptyPortableReferences()
}

type importFinalizerStub struct{}

func (importFinalizerStub) FinalizeIncidentBundleImportTx(
	context.Context,
	pgx.Tx,
	importfinalizerport.Params,
) error {
	return nil
}

type jobFinalizerStub struct{}

func (jobFinalizerStub) FinalizeIncidentBundleJobSuccess(context.Context, JobSuccessFinalization) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

func (jobFinalizerStub) FinalizeIncidentBundleJobSuccessTx(context.Context, crossownertransaction.FinalizationCapability, JobSuccessFinalization) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

func (jobFinalizerStub) FinalizeIncidentBundleJobFailure(context.Context, JobFailureFinalization) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

func (jobFinalizerStub) FinalizeIncidentBundleJobTimeout(context.Context, JobFailureFinalization) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}
func (jobFinalizerStub) FinalizeIncidentBundleJobCancellation(context.Context, JobCancellationFinalization) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

type publicationLockStub struct{}

func (publicationLockStub) LockIncidentTx(context.Context, pgx.Tx, uuid.UUID) (bool, error) {
	return true, nil
}

type jobAdmissionStub struct{}

func (jobAdmissionStub) CreateQueuedTx(context.Context, pgx.Tx, jobs.EnqueueParams, time.Time) (jobs.Resource, error) {
	return jobs.Resource{}, nil
}

func (jobAdmissionStub) ValidateExecutionTx(context.Context, pgx.Tx, jobs.Execution) error {
	return nil
}

func (jobAdmissionStub) ExtensionFinalizationContextTx(context.Context, pgx.Tx, jobs.Execution) (jobs.ExtensionFinalizationContext, error) {
	return jobs.ExtensionFinalizationContext{}, nil
}

type projectionRebuilderStub struct{}

func (projectionRebuilderStub) RebuildImportedIncidentTx(context.Context, pgx.Tx, uuid.UUID) error {
	return nil
}

// registrationRunnerStub records the handler the module registers.
type registrationRunnerStub struct {
	name    string
	handler jobs.HandlerFunc
}

func (runner *registrationRunnerStub) RegisterHandler(name string, handler jobs.HandlerFunc) error {
	runner.name, runner.handler = name, handler
	return nil
}

func (*registrationRunnerStub) Notify(uuid.UUID) {}

func (referenceRetentionStub) ExportArtifactsTx(context.Context, pgx.Tx, uuid.UUID, []byte, artifactport.WriteFile) error {
	return nil
}
func (referenceRetentionStub) PrepareArtifactImport(context.Context, artifactport.ImportRequest) (artifactport.Prepared, error) {
	return emptyArtifactPreparation{}, nil
}

type emptyArtifactPreparation struct{}

func (emptyArtifactPreparation) ApplyTx(context.Context, pgx.Tx) error { return nil }

type moduleStagingStub struct{}

func (moduleStagingStub) Allocate(context.Context, string, string, []byte) (stagedobjects.Reference, error) {
	panic("unexpected module staging")
}
func (moduleStagingStub) Abandon(context.Context, stagedobjects.Reference) error {
	panic("unexpected module staging")
}
func (moduleStagingStub) AllocateStream(context.Context, string, string, io.Reader, int64) (stagedobjects.SealedReference, error) {
	panic("unexpected module stream")
}
func (moduleStagingStub) OpenSealed(context.Context, string, string, stagedobjects.SealedReference) (io.ReadCloser, error) {
	panic("unexpected module stream")
}

// assemblyParityDependencies gives each exporter and importer dependency a
// value equal only to itself, so a swapped, missing or second instance fails
// the comparison. The shared stubs are zero-size and would compare equal to
// one another, and every test shares testLimits.
func assemblyParityDependencies() ModuleDependencies {
	dependencies := moduleTestDependencies()
	dependencies.Limits = Limits{Archives: ArchiveLimits{MaxMembers: 4096, MaxCompressionRatio: 4096}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 4096}}
	dependencies.ArtifactReferences = parityReferences{role: "artifact references"}
	dependencies.ReferencePacks = parityReferences{role: "reference packs"}
	dependencies.ImportFinalizer = parityImportFinalizer{role: "import finalizer"}
	dependencies.ProjectionRebuilder = parityProjectionRebuilder{role: "projection rebuilder"}
	dependencies.BlobPortability = parityBlobPortability{role: "blob portability"}
	return dependencies
}

type parityReferences struct {
	referenceRetentionStub
	role string
}

type parityImportFinalizer struct {
	importFinalizerStub
	role string
}

type parityProjectionRebuilder struct {
	projectionRebuilderStub
	role string
}

type parityBlobPortability struct {
	*recordingBlobPortability
	role string
}

// importerParityTx is a non-nil transaction for capability construction only.
type importerParityTx struct{ pgx.Tx }

// workerImporter returns the importer a worker's import jobs prepare with.
func workerImporter(w *incidentBundleWorker) importer {
	return w.importer
}
