package revisionassembly

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
)

type revisionsCompositionTestDB struct{}

func (revisionsCompositionTestDB) Exec(context.Context, string, ...any) (pgconn.CommandTag, error) {
	return pgconn.NewCommandTag("SELECT 0"), nil
}

func (revisionsCompositionTestDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, nil
}

func (revisionsCompositionTestDB) QueryRow(context.Context, string, ...any) pgx.Row {
	return nil
}

func (revisionsCompositionTestDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return nil, nil
}

type revisionsCompositionTestAttribution struct{}

func (revisionsCompositionTestAttribution) ResolvePortableSourceActors(context.Context, incidentportability.Queryer, uuid.UUID, string, string, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

// revisionsCompositionTestProjection serves every view except unserved.
type revisionsCompositionTestProjection struct {
	unserved string
}

type revisionsCompositionTestPublications struct{}

func (revisionsCompositionTestPublications) AppendRecordChangedTx(context.Context, pgx.Tx, collaboration.RecordChangeIntentInput) error {
	return nil
}

func (revisionsCompositionTestPublications) AppendRecordChangesTx(context.Context, pgx.Tx, []collaboration.RecordChangeIntentInput) error {
	return nil
}

func (revisionsCompositionTestProjection) RefreshRowsTx(context.Context, pgx.Tx, string, []uuid.UUID) error {
	return nil
}

func (projection revisionsCompositionTestProjection) Supports(viewSchemaID string) bool {
	return viewSchemaID != projection.unserved
}

func (revisionsCompositionTestProjection) LoadRowsTx(context.Context, pgx.Tx, string, []uuid.UUID) (map[uuid.UUID]map[string]any, error) {
	return map[uuid.UUID]map[string]any{}, nil
}

func TestCurrentProviderContributionsDeclareExactAdmittedRecordViewRoutes(t *testing.T) {
	t.Parallel()
	contributions := mustCurrentProviderContributions(t)
	if err := validateRecordViewRoutes(contributions); err != nil {
		t.Fatalf("admit record/view routes: %v", err)
	}

	type route struct {
		recordType   string
		variant      string
		viewSchemaID string
	}
	want := []route{
		{recordType: "artifact", variant: "comm_log", viewSchemaID: "cartulary.view.comm_log.v1"},
		{recordType: "artifact", variant: "finding", viewSchemaID: "cartulary.view.findings.v1"},
		{recordType: "artifact", variant: "forensic_keyword", viewSchemaID: "cartulary.view.forensic_keywords.v1"},
		{recordType: "artifact", variant: "handoff", viewSchemaID: "cartulary.view.handoff.v1"},
		{recordType: "artifact", variant: "investigative_query", viewSchemaID: "cartulary.view.investigative_queries.v1"},
		{recordType: "artifact", variant: "lesson", viewSchemaID: "cartulary.view.lesson.v1"},
		{recordType: "artifact", variant: "note", viewSchemaID: "cartulary.view.notes.v1"},
		{recordType: "artifact", variant: "status_review", viewSchemaID: "cartulary.view.status_review.v1"},
		{recordType: "assessment", viewSchemaID: "cartulary.view.assessments.v1"},
		{recordType: "decision", viewSchemaID: "cartulary.view.decisions.v1"},
		{recordType: "evidence", viewSchemaID: "cartulary.view.evidence.v1"},
		{recordType: "host", viewSchemaID: "cartulary.view.hosts.v1"},
		{recordType: "identity", viewSchemaID: "cartulary.view.identities.v1"},
		{recordType: "indicator", viewSchemaID: "cartulary.view.indicators.v1"},
		{recordType: "party", viewSchemaID: "cartulary.view.parties.v1"},
		{recordType: "task_request", viewSchemaID: "cartulary.view.task_requests.v1"},
		{recordType: "timeline_event", viewSchemaID: "cartulary.view.timeline.v2"},
	}
	got := make([]route, 0, len(want))
	for _, contribution := range contributions {
		for _, record := range contribution.Records {
			for _, declared := range record.RecordViewRoutes {
				variant := ""
				if declared.Variant != nil {
					if declared.Variant.Kind != "artifact_type" {
						t.Fatalf("unexpected variant kind in %#v", declared)
					}
					variant = declared.Variant.Value
				}
				if len(declared.ViewSchemaIDs) != 1 {
					t.Fatalf("route must identify exactly one view: %#v", declared)
				}
				got = append(got, route{
					recordType:   record.RecordType,
					variant:      variant,
					viewSchemaID: declared.ViewSchemaIDs[0],
				})
			}
		}
	}
	sort.Slice(got, func(left int, right int) bool {
		if got[left].recordType != got[right].recordType {
			return got[left].recordType < got[right].recordType
		}
		return got[left].variant < got[right].variant
	})
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("record/view routes = %#v, want %#v", got, want)
	}
}

func TestCurrentProviderContributionsCloseSnapshotAndTargetSets(t *testing.T) {
	t.Parallel()
	contributions := mustCurrentProviderContributions(t)
	snapshots, err := revisions.NewRecordSnapshotCaptureCatalog(contributions, records.ValidateSnapshotEnvelope)
	if err != nil {
		t.Fatalf("build current snapshot catalog: %v", err)
	}
	wantRecordTypes := []string{
		"artifact", "assessment", "decision", "evidence", "host", "identity",
		"indicator", "party", "task_request", "timeline_event",
	}
	if snapshots == nil {
		t.Fatal("current snapshot catalog is nil")
	}
	targets, err := revisions.NewTargetSemanticsCatalog(contributions)
	if err != nil {
		t.Fatalf("build current target-semantics catalog: %v", err)
	}
	if targets == nil {
		t.Fatal("current target-semantics catalog is nil")
	}
	gotRecordTypes := make([]string, 0, len(wantRecordTypes))
	for _, contribution := range contributions {
		for _, record := range contribution.Records {
			gotRecordTypes = append(gotRecordTypes, record.RecordType)
		}
	}
	slices.Sort(gotRecordTypes)
	if !slices.Equal(gotRecordTypes, wantRecordTypes) {
		t.Fatalf("declared snapshot record types = %v, want %v", gotRecordTypes, wantRecordTypes)
	}

	targetSet := map[string]struct{}{"record": {}}
	for _, contribution := range contributions {
		for _, record := range contribution.Records {
			for _, targetKind := range record.HistoryTargetKinds {
				targetSet[targetKind] = struct{}{}
			}
		}
		for _, target := range contribution.NonRowTargets {
			targetSet[target.TargetKind] = struct{}{}
		}
	}
	gotTargetKinds := make([]string, 0, len(targetSet))
	for targetKind := range targetSet {
		gotTargetKinds = append(gotTargetKinds, targetKind)
	}
	slices.Sort(gotTargetKinds)
	wantTargetKinds := []string{
		"assessment", "entity_alias", "entity_mention", "entity_preserved_identifier",
		"evidence", "host", "identity", "indicator", "indicator_observation",
		"indicator_state_interval", "record", "record_link", "record_tag", "timeline_record",
	}
	if !slices.Equal(gotTargetKinds, wantTargetKinds) {
		t.Fatalf("target kinds = %v, want %v", gotTargetKinds, wantTargetKinds)
	}
}

func TestRevisionsRuntimeRejectsIncompleteOrAmbiguousRecordViewCatalogs(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		mutate func([]revisions.ProviderContribution) []revisions.ProviderContribution
		want   error
	}{
		{
			name: "missing route",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				values[0].Records[0].RecordViewRoutes = values[0].Records[0].RecordViewRoutes[1:]
				return values
			},
			want: revisions.ErrMissingRecordViewRoute,
		},
		{
			name: "duplicate contribution id",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				duplicate := values[0].Records[0].RecordViewRoutes[0]
				duplicate.Variant = &revisions.RecordVariant{Kind: "artifact_type", Value: "new_type"}
				values[0].Records[0].RecordViewRoutes = append(values[0].Records[0].RecordViewRoutes, duplicate)
				return values
			},
			want: revisions.ErrDuplicateRecordViewRoute,
		},
		{
			name: "duplicate view",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				duplicate := values[0].Records[0].RecordViewRoutes[0]
				duplicate.ContributionID = "artifacts.duplicate_view"
				duplicate.Variant = &revisions.RecordVariant{Kind: "artifact_type", Value: "new_type"}
				values[0].Records[0].RecordViewRoutes = append(values[0].Records[0].RecordViewRoutes, duplicate)
				return values
			},
			want: revisions.ErrDuplicateRecordViewRoute,
		},
		{
			name: "unexpected view for record",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				values[1].Records[0].RecordViewRoutes[0].ViewSchemaIDs[0] = "cartulary.view.parties.v1"
				return values
			},
			want: revisions.ErrUnexpectedRecordViewRoute,
		},
		{
			name: "unknown view",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				values[1].Records[0].RecordViewRoutes[0].ViewSchemaIDs[0] = "cartulary.view.unknown.v1"
				return values
			},
			want: revisions.ErrUnknownRecordViewSchema,
		},
		{
			name: "unsupported variant",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				values[1].Records[0].RecordViewRoutes[0].Variant = &revisions.RecordVariant{
					Kind:  "artifact_type",
					Value: "assessment",
				}
				return values
			},
			want: revisions.ErrUnsupportedRecordVariant,
		},
		{
			name: "ambiguous selector",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				duplicate := values[0].Records[0].RecordViewRoutes[0]
				duplicate.ContributionID = "artifacts.ambiguous"
				values[0].Records[0].RecordViewRoutes = append(values[0].Records[0].RecordViewRoutes, duplicate)
				return values
			},
			want: revisions.ErrAmbiguousRecordViewRoute,
		},
		{
			name: "required policy without routes",
			mutate: func(values []revisions.ProviderContribution) []revisions.ProviderContribution {
				values[1].Records[0].RecordViewRoutes = nil
				return values
			},
			want: revisions.ErrMissingRecordViewRoute,
		},
	}
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			_, err := Build(test.mutate(cloneProviderContributions(mustCurrentProviderContributions(t)))...)
			if !errors.Is(err, test.want) {
				t.Fatalf("build error = %v, want %v", err, test.want)
			}
		})
	}
}

func TestRevisionsRuntimeReusesAppenderForCommandService(t *testing.T) {
	t.Parallel()
	runtime, err := Build(mustCurrentProviderContributions(t)...)
	if err != nil {
		t.Fatalf("build Revisions runtime: %v", err)
	}
	service, err := runtime.NewCommandService(
		revisionsCompositionTestDB{},
		revisionsCompositionTestDB{},
		revisionsCompositionTestAttribution{},
		revisionsCompositionTestProjection{},
		revisionsCompositionTestProjection{},
		func() time.Time { return time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC) },
		revisionsCompositionTestPublications{},
	)
	if err != nil {
		t.Fatalf("compose Revisions command service: %v", err)
	}
	if service == nil || runtime.Appender() == nil || runtime.IncidentBundleSourcePort() == nil {
		t.Fatal("composition returned a nil service, appender, or Incident Bundle source port")
	}
	// Destructive outputs come from served rows, so an admitted record view
	// without a live reader fails composition instead of reporting no change.
	unserved, err := runtime.NewCommandService(
		revisionsCompositionTestDB{},
		revisionsCompositionTestDB{},
		revisionsCompositionTestAttribution{},
		revisionsCompositionTestProjection{},
		revisionsCompositionTestProjection{unserved: "cartulary.view.hosts.v1"},
		func() time.Time { return time.Date(2026, 5, 10, 12, 0, 0, 0, time.UTC) },
		revisionsCompositionTestPublications{},
	)
	if unserved != nil || err == nil || !strings.Contains(err.Error(), `does not serve admitted record view "cartulary.view.hosts.v1"`) {
		t.Fatalf("unserved admitted record view = %v, %v; want a composition error", unserved, err)
	}
	var nilRuntime *Runtime
	if nilRuntime.IncidentBundleSourcePort() != nil {
		t.Fatal("nil runtime returned an Incident Bundle source port")
	}
}

func TestRevisionsRuntimeBuildsCapabilitiesFromOneClonedContributionSet(t *testing.T) {
	t.Parallel()
	contributions := mustCurrentProviderContributions(t)
	runtime, err := Build(contributions...)
	if err != nil {
		t.Fatalf("build Revisions runtime: %v", err)
	}
	for contributionIndex := range contributions {
		for recordIndex := range contributions[contributionIndex].Records {
			record := &contributions[contributionIndex].Records[recordIndex]
			record.RecordType = "mutated-after-build"
			record.SnapshotSchemaID = "mutated-after-build"
			record.HistoryTargetKinds = []string{"mutated-after-build"}
			record.DeleteRestoreSource = nil
			for routeIndex := range record.RecordViewRoutes {
				record.RecordViewRoutes[routeIndex].ViewSchemaIDs = []string{"mutated-after-build"}
			}
		}
		contributions[contributionIndex].NonRowTargets = nil
	}

	if _, ok := runtime.deleteRestore.Source("host"); !ok {
		t.Fatal("caller mutation escaped the retained delete/restore catalog")
	}
	recordID := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	if _, err := runtime.targetSemantics.DescribeValues("host", recordID.String(), "create", nil, nil); err != nil {
		t.Fatalf("caller mutation escaped the retained target-semantics catalog: %v", err)
	}
	if _, err := runtime.fieldResolver.ResolveViewSchema("cartulary.view.hosts.v1"); err != nil {
		t.Fatalf("caller mutation escaped the retained conflict-field catalog: %v", err)
	}
	validator, ok := runtime.IncidentBundleSourcePort().(interface{ ValidateSourcePortContract() error })
	if !ok || validator.ValidateSourcePortContract() != nil {
		t.Fatal("caller mutation escaped the retained Incident Bundle source port")
	}
}

func TestRevisionsRuntimeBuildsOwnerComposedConflictFieldResolver(t *testing.T) {
	t.Parallel()
	runtime, err := Build(mustCurrentProviderContributions(t)...)
	if err != nil {
		t.Fatalf("build Revisions runtime: %v", err)
	}
	resolver := runtime.ConflictFieldResolver()
	field, err := resolver.ResolveWritableField("cartulary.view.notes.v1", "note.body")
	if err != nil {
		t.Fatalf("resolve Notes body field: %v", err)
	}
	if field.FieldKey != "note.body" || field.ValueKind != "direct_value" || field.ConflictResolutionClass != "text_compare_merge" {
		t.Fatalf("Notes body field = %#v", field)
	}
	if _, err := resolver.ResolveViewSchema("cartulary.view.unknown.v1"); err == nil {
		t.Fatal("unknown view schema resolved")
	}
}

func mustCurrentProviderContributions(t testing.TB) []revisions.ProviderContribution {
	t.Helper()
	contributions, err := CurrentProviderContributions(referencefixture.IndicatorRegistry{})
	if err != nil {
		t.Fatalf("compose current Revisions provider contributions: %v", err)
	}
	return contributions
}

func (revisionsCompositionTestAttribution) ResolveImportedHistoryActorsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, []string) (map[string]string, error) {
	return nil, nil
}
