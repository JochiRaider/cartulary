package evidence

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	evidenceprojection "github.com/JochiRaider/cartulary/internal/modules/evidence/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/records/subtypepresence"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/recoverystate"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
)

func TestModuleEvidenceProviderContributionClosure(t *testing.T) {
	t.Parallel()

	t.Run("projection", func(t *testing.T) {
		t.Parallel()
		contribution, err := NewProjectionContribution()
		if err != nil {
			t.Fatalf("construct Evidence projection contribution: %v", err)
		}
		descriptors := contribution.ProjectionContribution().Descriptors()
		if len(descriptors) != 1 || descriptors[0].ProviderID != "evidence" ||
			!slices.Equal(descriptors[0].FacadePackages, []string{"internal/modules/evidence/projectioncontract"}) ||
			contribution.Source() == nil {
			t.Fatalf("unexpected Evidence projection contribution: %#v", contribution)
		}
	})

	t.Run("incident_bundle", func(t *testing.T) {
		t.Parallel()
		var typedNilStore *constructionObjectStore
		if _, err := NewIncidentBundleBlobPortability(typedNilStore, nil); err == nil {
			t.Fatal("Evidence incident-bundle contribution accepted a typed-nil object store")
		}
		descriptor := NewIncidentBundleSourcePort().Descriptor()
		if descriptor.FamilyID != "evidence" ||
			descriptor.ContractMajor != 3 ||
			descriptor.OwnerID != "module.evidence" {
			t.Fatalf("unexpected Evidence incident-bundle descriptor: %#v", descriptor)
		}
		wantPaths := []string{
			"data/evidence_records.ndjson",
			"data/evidence_custody_events.ndjson",
			"data/object_blobs.ndjson",
		}
		gotPaths := make([]string, 0, len(descriptor.Paths))
		for _, path := range descriptor.Paths {
			gotPaths = append(gotPaths, path.LogicalPath)
		}
		if !slices.Equal(gotPaths, wantPaths) {
			t.Fatalf("Evidence incident-bundle paths = %v, want %v", gotPaths, wantPaths)
		}
	})

	t.Run("recovery", func(t *testing.T) {
		t.Parallel()
		var typedNilDatabase *constructionDB
		if _, err := NewRecoveryProvider(typedNilDatabase).ListRequiredRecoveryObjects(t.Context()); err == nil {
			t.Fatal("Evidence recovery contribution accepted a typed-nil database")
		}
		contribution := RecoveryStateContribution()
		if contribution.SchemaID != recoverystate.ContributionSchemaID ||
			contribution.OwnerID != "module.evidence" {
			t.Fatalf("unexpected Evidence recovery contribution: %#v", contribution)
		}
		wantTables := []string{
			"evidence",
			"evidence_custody_events",
			"object_blobs",
			"evidence_access_handles",
			"evidence_object_upload_leases",
			"evidence_blob_verifications",
			"evidence_blob_cleanup_claims",
		}
		gotTables := make([]string, 0, len(contribution.Tables))
		for _, table := range contribution.Tables {
			gotTables = append(gotTables, table.TableName)
		}
		if !slices.Equal(gotTables, wantTables) {
			t.Fatalf("Evidence recovery tables = %v, want %v", gotTables, wantTables)
		}
		if len(contribution.ObjectFamilies) != 1 ||
			contribution.ObjectFamilies[0].ObjectFamilyID != "evidence.blobs" {
			t.Fatalf("unexpected Evidence recovery object families: %#v", contribution.ObjectFamilies)
		}
	})

	t.Run("revisions", func(t *testing.T) {
		t.Parallel()
		contribution := RevisionProviderContribution()
		if contribution.SourceOwnerModule != revisions.SourceOwnerEvidence ||
			len(contribution.Records) != 1 {
			t.Fatalf("unexpected Evidence revision contribution: %#v", contribution)
		}
		record := contribution.Records[0]
		if record.SourceOwnerModule != revisions.SourceOwnerEvidence ||
			record.RecordType != "evidence" ||
			record.DeleteRestoreSource == nil ||
			record.RowRollbackProvider == nil {
			t.Fatalf("unexpected Evidence revision record contribution: %#v", record)
		}
		if len(record.RecordViewRoutes) != 1 ||
			record.RecordViewRoutes[0].ContributionID != "evidence.evidence" ||
			!slices.Equal(record.RecordViewRoutes[0].ViewSchemaIDs, []string{ViewSchemaID}) {
			t.Fatalf("unexpected Evidence revision routes: %#v", record.RecordViewRoutes)
		}
	})

	t.Run("record subtype presence", func(t *testing.T) {
		t.Parallel()
		contribution := IncidentBundleSubtypeContribution()
		if contribution.FamilyID != "evidence" || contribution.Source == nil ||
			!slices.Equal(contribution.Source.SupportedRecordTypes(), []subtypepresence.RecordType{subtypepresence.RecordTypeEvidence}) {
			t.Fatalf("unexpected Evidence subtype-presence contribution: %#v", contribution)
		}
	})
}

func TestEvidenceServiceConstructionRejectsIncompleteDependencies(t *testing.T) {
	t.Parallel()

	appender := &revisions.Appender{}
	valid := blobLifecycleDependencies{
		Postgres:        constructionDB{},
		Revisions:       newRevisionAppendAdapter(appender),
		Projections:     constructionProjectionRows{},
		SupportEffects:  constructionSupportEffects{},
		Collaboration:   collaborationsupport.NewRecordChangedAppender(),
		IncidentState:   constructionIncidentState{},
		RecordEnvelopes: constructionRecordEnvelopes{},
		Idempotency:     constructionLifecycleIdempotency{},
		ConflictFields:  constructionConflictFields{},
	}
	tests := []struct {
		name   string
		mutate func(*blobLifecycleDependencies)
	}{
		{name: "postgres", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.Postgres = nil }},
		{name: "revisions", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.Revisions = nil }},
		{name: "projections", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.Projections = nil }},
		{name: "support effects", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.SupportEffects = nil }},
		{name: "collaboration", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.Collaboration = nil }},
		{name: "incident state", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.IncidentState = nil }},
		{name: "record envelopes", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.RecordEnvelopes = nil }},
		{name: "idempotency", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.Idempotency = nil }},
		{name: "conflict fields", mutate: func(dependencies *blobLifecycleDependencies) { dependencies.ConflictFields = nil }},
		{name: "typed-nil postgres", mutate: func(d *blobLifecycleDependencies) { d.Postgres = (*constructionDB)(nil) }},
		{name: "typed-nil projections", mutate: func(d *blobLifecycleDependencies) { d.Projections = (*constructionProjectionRows)(nil) }},
		{name: "typed-nil support effects", mutate: func(d *blobLifecycleDependencies) { d.SupportEffects = (*constructionSupportEffects)(nil) }},
		{name: "typed-nil collaboration", mutate: func(d *blobLifecycleDependencies) { d.Collaboration = (*coordinatorCollaboration)(nil) }},
	}
	for _, test := range tests {
		t.Run("blob lifecycle requires "+test.name, func(t *testing.T) {
			dependencies := valid
			test.mutate(&dependencies)
			if _, err := newBlobLifecycleService(dependencies); err == nil {
				t.Fatalf("newBlobLifecycleService() accepted missing %s dependency", test.name)
			}
		})
	}

	if _, err := newAccessHandleService(nil); err == nil {
		t.Fatal("newAccessHandleService() accepted a missing Postgres dependency")
	}
	if _, err := newCleanupService(nil); err == nil {
		t.Fatal("newCleanupService() accepted a missing Postgres dependency")
	}
	if value, err := newAccessHandleService((*constructionDB)(nil)); err == nil || value != nil {
		t.Fatal("access handles accepted typed-nil Postgres")
	}
	if value, err := newCleanupService((*constructionDB)(nil)); err == nil || value != nil {
		t.Fatal("cleanup accepted typed-nil Postgres")
	}
	if value, err := newCleanupService(constructionDB{}); err != nil || value == nil {
		t.Fatal("cleanup rejected valid Postgres", err)
	}
	blobs, err := newBlobLifecycleService(valid)
	if err != nil {
		t.Fatalf("newBlobLifecycleService(valid): %v", err)
	}
	access, err := newAccessHandleService(constructionDB{})
	if err != nil {
		t.Fatalf("newAccessHandleService(valid): %v", err)
	}
	if _, err := newRouteOperations(nil, access); err == nil {
		t.Fatal("newRouteOperations() accepted a missing blob lifecycle capability")
	}
	if _, err := newRouteOperations(blobs, nil); err == nil {
		t.Fatal("newRouteOperations() accepted a missing access-handle capability")
	}
	if _, err := newSourceMutationService(constructionDB{}, nil, appender, valid.Collaboration, constructionIncidentState{}, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted a missing Projections dependency")
	}
	if _, err := newSourceMutationService(constructionDB{}, valid.Projections, nil, valid.Collaboration, constructionIncidentState{}, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted a missing Revisions dependency")
	}
	if _, err := newSourceMutationService(nil, valid.Projections, appender, valid.Collaboration, constructionIncidentState{}, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted a missing Postgres dependency")
	}
	if _, err := newSourceMutationService(constructionDB{}, valid.Projections, appender, nil, constructionIncidentState{}, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted a missing Collaboration dependency")
	}
	if _, err := newSourceMutationService(constructionDB{}, valid.Projections, appender, valid.Collaboration, nil, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted a missing incident-state dependency")
	}
	if _, err := newSourceMutationService(constructionDB{}, valid.Projections, appender, valid.Collaboration, constructionIncidentState{}, nil, constructionConflictFields{}); err == nil {
		t.Fatal("newSourceMutationService() accepted missing record envelopes")
	}
	if _, err := newSourceMutationService(constructionDB{}, valid.Projections, appender, valid.Collaboration, constructionIncidentState{}, constructionRecordEnvelopes{}, nil); err == nil {
		t.Fatal("newSourceMutationService() accepted missing conflict fields")
	}
	for _, sourceDeps := range []blobLifecycleDependencies{
		{Postgres: (*constructionDB)(nil), Projections: valid.Projections, Collaboration: valid.Collaboration},
		{Postgres: valid.Postgres, Projections: (*constructionProjectionRows)(nil), Collaboration: valid.Collaboration},
		{Postgres: valid.Postgres, Projections: valid.Projections, Collaboration: (*coordinatorCollaboration)(nil)},
	} {
		if value, err := newSourceMutationService(sourceDeps.Postgres, sourceDeps.Projections, appender, sourceDeps.Collaboration, constructionIncidentState{}, constructionRecordEnvelopes{}, constructionConflictFields{}); err == nil || value != nil {
			t.Fatal("source mutation accepted a typed-nil capability")
		}
	}
	routes, err := newRouteOperations(blobs, access)
	if err != nil {
		t.Fatal(err)
	}
	validRoutes := routeDependencies{objectStore: constructionObjectStore{}, verification: &blobVerificationService{}, now: time.Now, operations: routes,
		admission: routeAdmission{incidents: admission.NewChecker(constructionDB{}), auth: authn.NewStore(constructionDB{}), now: time.Now}}
	for _, change := range []func(*routeDependencies){
		func(d *routeDependencies) { d.objectStore = (*constructionObjectStore)(nil) },
		func(d *routeDependencies) { d.operations = (*routeOperations)(nil) },
	} {
		d := validRoutes
		change(&d)
		if value, err := newService(nil, Settings{}, d); err == nil || value != nil {
			t.Fatal("route service accepted a typed-nil capability")
		}
	}
	if value, err := newService(nil, Settings{}, validRoutes); err != nil || value == nil {
		t.Fatal("route service rejected valid capabilities", err)
	}
}

func TestEvidenceOwnerRuntimeRejectsIncompleteDependencies(t *testing.T) {
	t.Parallel()

	codec := conflicttokens.ConflictTokenCodec{}
	valid := OwnerRuntimeDependencies{
		JobTransactions: &jobs.TransactionService{}, JobManager: &jobs.Manager{}, JobRunner: constructionVerificationRunner{},
		Postgres:        constructionDB{},
		ConflictTokens:  &codec,
		Revisions:       &revisions.Appender{},
		Collaboration:   collaborationsupport.NewRecordChangedAppender(),
		ObjectStore:     constructionObjectStore{},
		CleanupObserver: &dispatcherTestObserver{},
		Now:             time.Now,
		Mutation: MutationDependencies{
			IncidentState: constructionIncidentState{}, Idempotency: constructionIdempotency{},
			LifecycleIdempotency: constructionLifecycleIdempotency{},
			RecordEnvelopes:      constructionRecordEnvelopes{}, Revisions: constructionRevisions{},
			ProjectionRows: constructionProjectionRows{}, AssociationEffects: constructionSupportEffects{},
			ConflictFields: constructionConflictFields{}, KeepSavedIdempotency: constructionConflictIdempotency{},
			Collaboration: collaborationsupport.NewRecordChangedAppender(),
			AnchorFacts:   constructionAnchorFacts{}, Anchors: constructionAnchors{},
		},
	}
	tests := []struct {
		name   string
		mutate func(*OwnerRuntimeDependencies)
	}{
		{name: "job transactions", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.JobTransactions = nil }},
		{name: "job manager", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.JobManager = nil }},
		{name: "job runner", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.JobRunner = nil }},
		{name: "postgres", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.Postgres = nil }},
		{name: "conflict tokens", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.ConflictTokens = nil }},
		{name: "revisions", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.Revisions = nil }},
		{name: "collaboration", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.Collaboration = nil }},
		{name: "object store", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.ObjectStore = nil }},
		{name: "mutation dependencies", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.Mutation = MutationDependencies{} }},
		{name: "cleanup observer", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.CleanupObserver = nil }},
		{name: "clock", mutate: func(dependencies *OwnerRuntimeDependencies) { dependencies.Now = nil }},
		{name: "typed-nil postgres", mutate: func(d *OwnerRuntimeDependencies) { d.Postgres = (*constructionDB)(nil) }},
		{name: "typed-nil collaboration", mutate: func(d *OwnerRuntimeDependencies) { d.Collaboration = (*coordinatorCollaboration)(nil) }},
		{name: "typed-nil object store", mutate: func(d *OwnerRuntimeDependencies) { d.ObjectStore = (*constructionObjectStore)(nil) }},
		{name: "typed-nil observer", mutate: func(d *OwnerRuntimeDependencies) { d.CleanupObserver = (*dispatcherTestObserver)(nil) }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := valid
			test.mutate(&dependencies)
			if _, err := NewOwnerRuntime(dependencies); err == nil {
				t.Fatalf("NewOwnerRuntime() accepted missing %s dependency", test.name)
			}
		})
	}

	runtime, err := NewOwnerRuntime(valid)
	if err != nil {
		t.Fatalf("NewOwnerRuntime(valid): %v", err)
	}
	if runtime.RouteRegistrar(Settings{}) == nil || runtime.MutationContribution() == nil ||
		runtime.TimelineAttachmentContribution() == nil || runtime.ImportCreateFacade() == nil {
		t.Fatal("NewOwnerRuntime(valid) returned an incomplete capability set")
	}
	if runtime.CleanupDispatcher() == nil {
		t.Fatal("NewOwnerRuntime(valid) omitted the cleanup dispatcher")
	}
	binding := runtime.ImportCreateFacade().ImportOwnerCreateBinding()
	if binding.TargetViewSchemaID != ViewSchemaID || binding.FacadeID != "evidence.import_create" {
		t.Fatalf("Evidence import binding = %#v", binding)
	}
}

func TestEvidenceMutationDependenciesRejectIncompleteAndTypedNilCapabilities(t *testing.T) {
	valid := MutationDependencies{
		IncidentState: constructionIncidentState{}, Idempotency: constructionIdempotency{},
		LifecycleIdempotency: constructionLifecycleIdempotency{},
		RecordEnvelopes:      constructionRecordEnvelopes{}, Revisions: constructionRevisions{},
		ProjectionRows: constructionProjectionRows{}, AssociationEffects: constructionSupportEffects{},
		ConflictFields: constructionConflictFields{}, KeepSavedIdempotency: constructionConflictIdempotency{},
		Collaboration: collaborationsupport.NewRecordChangedAppender(),
		AnchorFacts:   constructionAnchorFacts{}, Anchors: constructionAnchors{},
	}
	tests := []struct {
		name   string
		mutate func(*MutationDependencies)
	}{
		{name: "incident state", mutate: func(value *MutationDependencies) { value.IncidentState = nil }},
		{name: "idempotency", mutate: func(value *MutationDependencies) { value.Idempotency = nil }},
		{name: "lifecycle idempotency", mutate: func(value *MutationDependencies) { value.LifecycleIdempotency = nil }},
		{name: "record envelopes", mutate: func(value *MutationDependencies) { value.RecordEnvelopes = nil }},
		{name: "revisions", mutate: func(value *MutationDependencies) { value.Revisions = nil }},
		{name: "projection rows", mutate: func(value *MutationDependencies) { value.ProjectionRows = nil }},
		{name: "association effects", mutate: func(value *MutationDependencies) { value.AssociationEffects = nil }},
		{name: "conflict fields", mutate: func(value *MutationDependencies) { value.ConflictFields = nil }},
		{name: "keep saved", mutate: func(value *MutationDependencies) { value.KeepSavedIdempotency = nil }},
		{name: "collaboration", mutate: func(value *MutationDependencies) { value.Collaboration = nil }},
		{name: "anchor facts", mutate: func(value *MutationDependencies) { value.AnchorFacts = nil }},
		{name: "anchors", mutate: func(value *MutationDependencies) { value.Anchors = nil }},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dependencies := valid
			test.mutate(&dependencies)
			if err := dependencies.validate(); err == nil {
				t.Fatalf("mutation dependencies accepted missing %s", test.name)
			}
		})
	}
	var typedNilRows *constructionProjectionRows
	dependencies := valid
	dependencies.ProjectionRows = typedNilRows
	if err := dependencies.validate(); err == nil {
		t.Fatal("mutation dependencies accepted typed-nil projection rows")
	}
}

type constructionAnchorFacts struct{}

func (constructionAnchorFacts) MergedRecordIDsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) (map[uuid.UUID]bool, error) {
	return nil, nil
}

type constructionAnchors struct{}

func (constructionAnchors) AttachAnchorTx(context.Context, pgx.Tx, AnchorAttachment) (AnchorAttachmentResult, error) {
	return AnchorAttachmentResult{}, nil
}

type constructionDB struct{}

func (constructionDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.CommandTag{}, nil
}

func (constructionDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (constructionDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (constructionDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, nil
}

type constructionProjectionRows struct{}

func (constructionProjectionRows) RefreshEvidenceTx(context.Context, pgx.Tx, uuid.UUID) error {
	return nil
}

func (constructionProjectionRows) LoadEvidenceTx(context.Context, pgx.Tx, uuid.UUID) (map[string]any, error) {
	return nil, nil
}

type constructionSupportEffects struct{}

func (constructionSupportEffects) RefreshEvidenceAssociationEffects(
	context.Context,
	pgx.Tx,
	evidenceprojection.EvidenceAssociationEffectsInput,
) (evidenceprojection.EvidenceAssociationEffectsResult, error) {
	return evidenceprojection.EvidenceAssociationEffectsResult{}, nil
}

type constructionObjectStore struct {
	objectstore.Store
	objectstore.TypedStore
}

type constructionConflictFields struct {
	conflicttokens.FieldResolver
}

type constructionConflictIdempotency struct {
	conflicttokens.IdempotencyPort
}

type constructionIncidentState struct{ IncidentStateCapability }
type constructionIdempotency struct{ IdempotencyCapability }
type constructionRecordEnvelopes struct{ RecordEnvelopeCapability }

type constructionLifecycleIdempotency struct{ LifecycleIdempotencyCapability }
type constructionRevisions struct{ RevisionCapability }

type constructionVerificationRunner struct{}

func (constructionVerificationRunner) RegisterHandler(string, jobs.HandlerFunc) error { return nil }
func (constructionVerificationRunner) Notify(uuid.UUID)                               {}
