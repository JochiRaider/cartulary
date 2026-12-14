package revisions

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

type commandServiceTestDB struct{}

func (commandServiceTestDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("SELECT 0"), nil
}

func (commandServiceTestDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (commandServiceTestDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (commandServiceTestDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, nil
}

type commandServiceTestProjection struct{}

func (commandServiceTestProjection) RefreshRowsTx(context.Context, pgx.Tx, string, []uuid.UUID) error {
	return nil
}

func (commandServiceTestProjection) ProjectionDependentsTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) ([]uuid.UUID, error) {
	return nil, nil
}

func (commandServiceTestProjection) Supports(string) bool {
	return false
}

func (commandServiceTestProjection) LoadRowsTx(context.Context, pgx.Tx, string, []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return map[uuid.UUID]map[string]any{}, nil
}

type commandServiceTestPublications struct{}

func (commandServiceTestPublications) AppendRecordChangesTx(context.Context, pgx.Tx, []RecordPublicationEffect) error {
	return nil
}

type commandServiceTestAuthorizer struct{}

func (commandServiceTestAuthorizer) AuthorizeCommandTx(context.Context, pgx.Tx, uuid.UUID, ActorID, CommandKind) error {
	return nil
}

type commandServiceTestIdempotency struct{}

func (commandServiceTestIdempotency) Get(context.Context, IdempotencyKey) (IdempotencyRecord, error) {
	return IdempotencyRecord{}, ErrIdempotencyNotFound
}

func (commandServiceTestIdempotency) PutSuccessTx(context.Context, pgx.Tx, IdempotencyKey, []byte, []byte) error {
	return nil
}

type commandServiceTestEnvelopes struct{}

func (commandServiceTestEnvelopes) LoadEnvelope(context.Context, uuid.UUID) (RecordEnvelope, error) {
	return RecordEnvelope{}, ErrEnvelopeNotFound
}

func (commandServiceTestEnvelopes) LoadEnvelopeTx(context.Context, pgx.Tx, uuid.UUID, bool) (RecordEnvelope, error) {
	return RecordEnvelope{}, ErrEnvelopeNotFound
}

func (commandServiceTestEnvelopes) LoadEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID, bool) (map[uuid.UUID]RecordEnvelope, error) {
	return map[uuid.UUID]RecordEnvelope{}, nil
}

func (commandServiceTestEnvelopes) AdvanceVersionsTx(context.Context, pgx.Tx, []uuid.UUID, uuid.UUID, time.Time) (map[uuid.UUID]int64, error) {
	return map[uuid.UUID]int64{}, nil
}

func (commandServiceTestEnvelopes) SetDeleteStateTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time, bool) (int64, error) {
	return 0, nil
}

func (commandServiceTestEnvelopes) LockDestructiveRecordsNowaitTx(context.Context, pgx.Tx, []uuid.UUID) error {
	return nil
}

type incidentBundleEnvelopeReaderStub struct{}

func (incidentBundleEnvelopeReaderStub) VisitIncidentRecordIDsTx(context.Context, pgx.Tx, uuid.UUID, func(uuid.UUID) error) error {
	return nil
}

type commandServiceTestAttributionResolver struct{}

func (commandServiceTestAttributionResolver) ResolvePortableSourceActors(
	context.Context,
	incidentportability.Queryer,
	uuid.UUID,
	string,
	string,
	[]string,
) (map[string]string, error) {
	return map[string]string{}, nil
}

func (incidentBundleEnvelopeReaderStub) RecordTypesTx(
	_ context.Context,
	_ pgx.Tx,
	_ uuid.UUID,
	recordIDs []uuid.UUID,
) (map[uuid.UUID]string, error) {
	types := make(map[uuid.UUID]string, len(recordIDs))
	for _, recordID := range recordIDs {
		types[recordID] = "host"
	}
	return types, nil
}

func TestCommandServiceRequiresEveryExplicitDependency(t *testing.T) {
	t.Parallel()
	dependencies := validCommandServiceDependencies(t)
	if _, err := NewCommandService(dependencies); err != nil {
		t.Fatalf("complete command service dependencies rejected: %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*CommandServiceDependencies)
	}{
		{name: "transactions", mutate: func(value *CommandServiceDependencies) { value.Transactions = nil }},
		{name: "authorization", mutate: func(value *CommandServiceDependencies) { value.Authorization = nil }},
		{name: "idempotency", mutate: func(value *CommandServiceDependencies) { value.Idempotency = nil }},
		{name: "attribution", mutate: func(value *CommandServiceDependencies) { value.ImportedAttributionResolver = nil }},
		{name: "projection", mutate: func(value *CommandServiceDependencies) { value.Projections = nil }},
		{name: "projection dependency roster", mutate: func(value *CommandServiceDependencies) { value.ProjectionDependencies = nil }},
		{name: "nil projection dependency", mutate: func(value *CommandServiceDependencies) {
			value.ProjectionDependencies = []ProjectionDependencyReader{nil}
		}},
		{name: "live records", mutate: func(value *CommandServiceDependencies) { value.LiveRecords = nil }},
		{name: "conflict fields", mutate: func(value *CommandServiceDependencies) { value.ConflictFields = nil }},
		{name: "typed-nil conflict fields", mutate: func(value *CommandServiceDependencies) {
			value.ConflictFields = (*conflicts.FieldResolverCatalog)(nil)
		}},
		{name: "delete restore sources", mutate: func(value *CommandServiceDependencies) { value.DeleteRestoreSources = nil }},
		{name: "target semantics", mutate: func(value *CommandServiceDependencies) { value.TargetSemantics = nil }},
		{name: "appender", mutate: func(value *CommandServiceDependencies) { value.Appender = nil }},
		{name: "record envelopes", mutate: func(value *CommandServiceDependencies) { value.RecordEnvelopes = nil }},
		{name: "record publications", mutate: func(value *CommandServiceDependencies) { value.RecordPublications = nil }},
		{name: "clock", mutate: func(value *CommandServiceDependencies) { value.Clock = nil }},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			invalid := dependencies
			test.mutate(&invalid)
			if _, err := NewCommandService(invalid); !errors.Is(err, errInvalidCommandServiceDependency) {
				t.Fatalf("dependency error = %v", err)
			}
		})
	}
}

func validCommandServiceDependencies(t testing.TB) CommandServiceDependencies {
	t.Helper()
	database := commandServiceTestDB{}
	contributions := validProviderContributions()
	deleteRestoreSources, err := buildDeleteRestoreSourceCatalog(contributions)
	if err != nil {
		t.Fatalf("build delete/restore sources: %v", err)
	}
	targetSemantics := validTargetSemanticsCatalog(t, contributions)
	conflictFields, err := conflicts.NewFieldResolverCatalog(nil)
	if err != nil {
		t.Fatalf("build conflict field resolver: %v", err)
	}
	return CommandServiceDependencies{
		Transactions:                database,
		Authorization:               commandServiceTestAuthorizer{},
		Idempotency:                 commandServiceTestIdempotency{},
		ImportedAttributionResolver: commandServiceTestAttributionResolver{},
		Projections:                 commandServiceTestProjection{},
		ProjectionDependencies:      []ProjectionDependencyReader{commandServiceTestProjection{}},
		LiveRecords:                 commandServiceTestProjection{},
		ConflictFields:              conflictFields,
		DeleteRestoreSources:        deleteRestoreSources,
		TargetSemantics:             targetSemantics,
		Appender:                    &Appender{},
		RecordEnvelopes:             commandServiceTestEnvelopes{},
		RecordPublications:          commandServiceTestPublications{},
		Clock:                       func() time.Time { return time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC) },
	}
}

func validProviderContributions() []ProviderContribution {
	record := func(owner SourceOwnerModule, recordType string, historyTargetKinds ...string) RecordProviderContribution {
		schemaID := "cartulary.revisions.snapshot." + recordType + ".v1"
		if recordType == "party" {
			schemaID = "cartulary.revisions.snapshot.party.v2"
		}
		if recordType == "artifact" {
			schemaID = "cartulary.revisions.snapshot.artifact.v2"
		}
		if recordType == "evidence" {
			schemaID = "cartulary.revisions.snapshot.evidence.v2"
		}
		return RecordProviderContribution{
			SourceOwnerModule:      owner,
			RecordType:             recordType,
			SnapshotSchemaID:       schemaID,
			ValidateSnapshotSource: catalogAdmissionSourceValidator,
			HistoryProjector:       catalogTestHistoryProjector,
			HistoryTargetKinds:     append([]string(nil), historyTargetKinds...),
			DeleteRestoreSource:    testDeleteRestoreSource{},
			RowRollbackProvider:    catalogRowProvider{},
		}
	}
	nonRow := func(owner SourceOwnerModule, targetKind string) NonRowProviderContribution {
		fields := map[string][]string{
			"entity_alias":                {"record_id"},
			"entity_mention":              {"source_record_id"},
			"entity_preserved_identifier": {"record_id"},
			"indicator_observation":       {"source_record_id", "resolved_indicator_record_id"},
			"indicator_state_interval":    {"indicator_record_id"},
			"record_link":                 {"src_record_id", "dst_record_id"},
			"record_tag":                  {"record_id"},
		}
		addressability := HistorySingleEntry
		if targetKind == "entity_alias" || targetKind == "entity_preserved_identifier" {
			addressability = HistoryNotIndividuallyAddressable
		}
		return NonRowProviderContribution{
			SourceOwnerModule: owner,
			TargetKind:        targetKind,
			HistoryReferences: catalogTestHistoryReferences,
			HistoryFacet:      NewFieldAssociationHistoryFacet(fields[targetKind], addressability),
			HistoryProjector:  catalogTestHistoryProjector,
			HistoryValidator:  catalogTestHistoryValidator{},
			RollbackProvider:  stubNonRowProvider{},
		}
	}
	return []ProviderContribution{
		{SourceOwnerModule: SourceOwnerArtifacts, Records: []RecordProviderContribution{record(SourceOwnerArtifacts, "artifact")}},
		{SourceOwnerModule: SourceOwnerAssessments, Records: []RecordProviderContribution{record(SourceOwnerAssessments, "assessment", "assessment")}},
		{SourceOwnerModule: SourceOwnerEntities, Records: []RecordProviderContribution{record(SourceOwnerEntities, "host", "host"), record(SourceOwnerEntities, "identity", "identity")}, NonRowTargets: []NonRowProviderContribution{nonRow(SourceOwnerEntities, "entity_alias"), nonRow(SourceOwnerEntities, "entity_mention"), nonRow(SourceOwnerEntities, "entity_preserved_identifier")}},
		{SourceOwnerModule: SourceOwnerEvidence, Records: []RecordProviderContribution{record(SourceOwnerEvidence, "evidence", "evidence")}},
		{SourceOwnerModule: SourceOwnerIndicators, Records: []RecordProviderContribution{record(SourceOwnerIndicators, "indicator", "indicator")}, NonRowTargets: []NonRowProviderContribution{nonRow(SourceOwnerIndicators, "indicator_observation"), nonRow(SourceOwnerIndicators, "indicator_state_interval")}},
		{SourceOwnerModule: SourceOwnerLinks, NonRowTargets: []NonRowProviderContribution{nonRow(SourceOwnerLinks, "record_link"), nonRow(SourceOwnerLinks, "record_tag")}},
		{SourceOwnerModule: SourceOwnerParties, Records: []RecordProviderContribution{record(SourceOwnerParties, "party")}},
		{SourceOwnerModule: SourceOwnerTasksDecisions, Records: []RecordProviderContribution{record(SourceOwnerTasksDecisions, "task_request"), record(SourceOwnerTasksDecisions, "decision")}},
		{SourceOwnerModule: SourceOwnerTimeline, Records: []RecordProviderContribution{record(SourceOwnerTimeline, "timeline_event", "timeline_record")}},
	}
}

func validTargetSemanticsRequirements() []targetSemanticsRequirement {
	return []targetSemanticsRequirement{
		{TargetKind: "assessment", SourceOwnerID: "assessments", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"assessment"}, Addressability: HistorySingleEntry},
		{TargetKind: "entity_alias", SourceOwnerID: "entities", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"record_id"}, Addressability: HistoryNotIndividuallyAddressable},
		{TargetKind: "entity_mention", SourceOwnerID: "entities", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"source_record_id"}, Addressability: HistorySingleEntry},
		{TargetKind: "entity_preserved_identifier", SourceOwnerID: "entities", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"record_id"}, Addressability: HistoryNotIndividuallyAddressable},
		{TargetKind: "evidence", SourceOwnerID: "evidence", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"evidence"}, Addressability: HistorySingleEntry},
		{TargetKind: "host", SourceOwnerID: "entities", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"host"}, Addressability: HistorySingleEntry},
		{TargetKind: "identity", SourceOwnerID: "entities", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"identity"}, Addressability: HistorySingleEntry},
		{TargetKind: "indicator", SourceOwnerID: "indicators", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"indicator"}, Addressability: HistorySingleEntry},
		{TargetKind: "indicator_observation", SourceOwnerID: "indicators", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"source_record_id", "resolved_indicator_record_id"}, Addressability: HistorySingleEntry},
		{TargetKind: "indicator_state_interval", SourceOwnerID: "indicators", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"indicator_record_id"}, Addressability: HistorySingleEntry},
		{TargetKind: "record", SourceOwnerID: "record_source_owner", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"artifact", "assessment", "decision", "evidence", "host", "identity", "indicator", "party", "task_request", "timeline_event"}, Addressability: HistorySingleEntry},
		{TargetKind: "record_link", SourceOwnerID: "links", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"dst_record_id", "src_record_id"}, Addressability: HistorySingleEntry},
		{TargetKind: "record_tag", SourceOwnerID: "links", DispatchClass: rollbackcontract.DispatchNonRow, HistoryRecordIDFields: []string{"record_id"}, Addressability: HistorySingleEntry},
		{TargetKind: "timeline_record", SourceOwnerID: "timeline", DispatchClass: rollbackcontract.DispatchRow, AdmittedRecordTypes: []string{"timeline_event"}, Addressability: HistorySingleEntry},
	}
}

func validTargetSemanticsCatalog(t testing.TB, contributions []ProviderContribution) *TargetSemanticsCatalog {
	t.Helper()
	catalog, err := compileTargetSemanticsCatalog(validTargetSemanticsRequirements(), contributions)
	if err != nil {
		t.Fatalf("build target-semantics catalog: %v", err)
	}
	return catalog
}

func TestCommandServiceRejectsInvalidProviderContributionSets(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		mutate func([]ProviderContribution) []ProviderContribution
		want   error
	}{
		{name: "missing owner", mutate: func(values []ProviderContribution) []ProviderContribution { return values[1:] }, want: ErrMissingProviderContribution},
		{name: "duplicate owner", mutate: func(values []ProviderContribution) []ProviderContribution { return append(values, values[0]) }, want: errDuplicateProviderContribution},
		{name: "unexpected owner", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[0].SourceOwnerModule = "unknown"
			return values
		}, want: errUnexpectedProviderContribution},
		{name: "wrong owner", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[0].Records[0].RecordType = "party"
			return values
		}, want: errUnexpectedProviderContribution},
		{name: "mismatched record owner declaration", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[0].Records[0].SourceOwnerModule = SourceOwnerParties
			return values
		}, want: errUnexpectedProviderContribution},
		{name: "mismatched non-row owner declaration", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[2].NonRowTargets[0].SourceOwnerModule = SourceOwnerLinks
			return values
		}, want: errUnexpectedProviderContribution},
		{name: "nil delete restore", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[0].Records[0].DeleteRestoreSource = nil
			return values
		}, want: errMissingDeleteRestoreSource},
		{name: "nil row rollback", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[0].Records[0].RowRollbackProvider = nil
			return values
		}, want: ErrInvalidTargetSemantics},
		{name: "nil non-row rollback", mutate: func(values []ProviderContribution) []ProviderContribution {
			values[2].NonRowTargets[0].RollbackProvider = nil
			return values
		}, want: ErrInvalidTargetSemantics},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			contributions := test.mutate(validProviderContributions())
			var err error
			if errors.Is(test.want, ErrInvalidTargetSemantics) {
				_, err = NewTargetSemanticsCatalog(contributions)
			} else {
				_, err = NewDeleteRestoreSourceCatalogFromContributions(contributions)
			}
			if !errors.Is(err, test.want) {
				t.Fatalf("provider contribution error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestIncidentBundleSourcePortFailsClosed(t *testing.T) {
	t.Parallel()
	t.Run("retired owner-less Evidence schema", func(t *testing.T) {
		retired := validProviderContributions()
		for i := range retired {
			for j := range retired[i].Records {
				if retired[i].Records[j].RecordType == "evidence" {
					retired[i].Records[j].SnapshotSchemaID = "cartulary.revisions.snapshot.evidence.v1"
				}
			}
		}
		if _, err := NewRecordSnapshotCaptureCatalog(retired, catalogAdmissionEnvelopeValidator); !errors.Is(err, errInvalidRecordSnapshot) {
			t.Fatal("retired owner-less Evidence schema admitted", err)
		}
	})
	t.Run("retired flattened Artifact schema", func(t *testing.T) {
		retired := validProviderContributions()
		for i := range retired {
			for j := range retired[i].Records {
				if retired[i].Records[j].RecordType == "artifact" {
					retired[i].Records[j].SnapshotSchemaID = "cartulary.revisions.snapshot.artifact.v1"
				}
			}
		}
		if _, err := NewRecordSnapshotCaptureCatalog(retired, catalogAdmissionEnvelopeValidator); !errors.Is(err, errInvalidRecordSnapshot) {
			t.Fatal("retired flattened Artifact schema admitted", err)
		}
	})
	t.Run("retired Party source clock schema", func(t *testing.T) {
		retired := validProviderContributions()
		for i := range retired {
			for j := range retired[i].Records {
				if retired[i].Records[j].RecordType == "party" {
					retired[i].Records[j].SnapshotSchemaID = "cartulary.revisions.snapshot.party.v1"
				}
			}
		}
		if _, err := NewRecordSnapshotCaptureCatalog(retired, catalogAdmissionEnvelopeValidator); !errors.Is(err, errInvalidRecordSnapshot) {
			t.Fatal("retired Party clock schema admitted", err)
		}
	})
	contributions := validProviderContributions()
	snapshots, err := NewRecordSnapshotCaptureCatalog(contributions, catalogAdmissionEnvelopeValidator)
	if err != nil {
		t.Fatalf("build valid snapshot catalog: %v", err)
	}
	targets := validTargetSemanticsCatalog(t, contributions)
	catalog, err := newIncidentBundleValidationCatalog(incidentBundleEnvelopeReaderStub{}, snapshots, targets)
	if err != nil {
		t.Fatalf("build valid incident-bundle validation catalog: %v", err)
	}
	port, err := NewIncidentBundleSourcePort(incidentBundleEnvelopeReaderStub{}, snapshots, targets)
	if err != nil || port == nil {
		t.Fatalf("build valid incident-bundle source port: port %v, error %v", port, err)
	}
	for _, requirement := range validTargetSemanticsRequirements() {
		if !catalog.resolvesTargetKind(requirement.TargetKind) {
			t.Fatalf("validation target catalog does not resolve required target kind %q", requirement.TargetKind)
		}
	}
	contributions[0].Records[0].RecordType = "mutated-after-build"
	if catalog.resolvesTargetKind("mutated-after-build") {
		t.Fatal("caller mutation escaped the immutable validation catalog")
	}

	for name, build := range map[string]func() error{
		"envelopes": func() error {
			_, err := NewIncidentBundleSourcePort(nil, snapshots, targets)
			return err
		},
		"snapshots": func() error {
			_, err := NewIncidentBundleSourcePort(incidentBundleEnvelopeReaderStub{}, nil, targets)
			return err
		},
		"targets": func() error {
			_, err := NewIncidentBundleSourcePort(incidentBundleEnvelopeReaderStub{}, snapshots, nil)
			return err
		},
	} {
		if err := build(); !errors.Is(err, errMissingHistoryTargetProvider) {
			t.Fatalf("missing %s error = %v", name, err)
		}
	}
}

func catalogTestHistoryProjector(facts historycontract.Facts) ([]historycontract.Unit, error) {
	return historycontract.Row(facts, historycontract.Fields("host", "text", "name"))
}

func (commandServiceTestAttributionResolver) ResolveImportedHistoryActorsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, []string) (map[string]string, error) {
	return nil, nil
}
