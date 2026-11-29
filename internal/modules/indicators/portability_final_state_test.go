package indicators_test

import (
	"context"
	"encoding/json"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	"github.com/JochiRaider/cartulary/internal/modules/indicators/internal/identity"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// countingIndicatorRegistry is the registry-locked assignment: it reports set
// as the current pack set (the fixture's set when empty) and counts value
// evaluations made under the lock.
type countingIndicatorRegistry struct {
	referencefixture.IndicatorRegistry
	set         string
	evaluations atomic.Int64
}

func (r *countingIndicatorRegistry) BeginTx(context.Context, pgx.Tx) (reference_data.RegistryAssignment, error) {
	return r, nil
}

func (r *countingIndicatorRegistry) ResolveCurrentPackSet(ctx context.Context) reference_data.ConsumerResult[reference_data.PackSet] {
	if r.set == "" {
		return r.IndicatorRegistry.ResolveCurrentPackSet(ctx)
	}
	return reference_data.ConsumerResult[reference_data.PackSet]{Value: &reference_data.PackSet{ID: r.set}}
}

func (r *countingIndicatorRegistry) EvaluateIndicatorValue(ctx context.Context, request reference_data.EvaluateIndicatorRequest) reference_data.ConsumerResult[reference_data.IndicatorEvaluation] {
	r.evaluations.Add(1)
	return r.IndicatorRegistry.EvaluateIndicatorValue(ctx, request)
}

func TestIndicatorPortableFinalStateInvariants_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "indicator-portability-final-state")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "indicator-portability-invariants@example.test", DisplayName: "Indicator Portability Invariants"})
	incident := storesupport.CreateIncidentInStore(
		t, harness.DB, actor, "txn-indicator-portability-invariants", "IR-IND-PORT-INV",
		"Indicator portability invariants",
	)
	foreignIncident := storesupport.CreateIncidentInStore(
		t, harness.DB, actor, "txn-indicator-portability-foreign", "IR-IND-PORT-FOR",
		"Indicator portability foreign incident",
	)

	testCases := []struct {
		name      string
		invariant string
		duplicate bool
		// actorMismatch publishes another historical creator for the record.
		actorMismatch bool
		// lockedSet is the current pack set the registry lock reports; empty
		// keeps the set preparation evaluated under.
		lockedSet string
		arrange   func(testing.TB, pgx.Tx, *portableIntegrationScenario)
		mutate    func(testing.TB, pgx.Tx, portableIntegrationScenario)
	}{
		{name: "valid"},
		{name: "identity_unique", invariant: "indicators.identity_unique", duplicate: true},
		// Core 01 REQ-01-641: the indicator's historical envelope actors are
		// proven against the records family's published attribution while
		// preparing; a disagreement keeps its original rank before writes.
		{name: "envelope_attribution_mismatch", invariant: "indicators.representation_legal", actorMismatch: true},
		// The registry locks stay. Under a different locked pack set the import
		// re-evaluates the staged rows; under the prepared set it reuses them.
		{name: "changed_pack_set_reevaluates", lockedSet: "rpset_" + strings.Repeat("1", 64)},
		{
			name: "observation_same_incident", invariant: "indicators.observation_same_incident",
			arrange: func(_ testing.TB, _ pgx.Tx, scenario *portableIntegrationScenario) {
				scenario.sourceIncidentID = foreignIncident.ID
			},
		},
		{
			name: "interval_same_incident", invariant: "indicators.interval_same_incident",
			arrange: func(t testing.TB, tx pgx.Tx, scenario *portableIntegrationScenario) {
				scenario.intervalIndicatorID = uuid.MustParse("00000000-0000-4000-8000-000000000030")
				seedPortableIndicatorEnvelopeAndRow(
					t, tx, foreignIncident.ID, scenario.intervalIndicatorID, actor.ID, scenario.timestamp,
				)
			},
		},
		{
			name: "repeated_observations_preserved", invariant: "indicators.repeated_observations_preserved",
			mutate: func(t testing.TB, tx pgx.Tx, scenario portableIntegrationScenario) {
				if _, err := tx.Exec(
					ctx, `DELETE FROM indicator_observations WHERE indicator_observation_id = $1`,
					scenario.observationID,
				); err != nil {
					t.Fatalf("delete admitted observation: %v", err)
				}
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
			if err != nil {
				t.Fatalf("begin portability transaction: %v", err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			scenario := newPortableIntegrationScenario(incident.ID, actor.ID)
			if testCase.arrange != nil {
				testCase.arrange(t, tx, &scenario)
			}
			seedPortableRecordEnvelope(
				t, tx, scenario.incidentID, scenario.indicatorID, "indicator",
				scenario.actorID, scenario.timestamp,
			)
			seedPortableRecordEnvelope(
				t, tx, scenario.sourceIncidentID, scenario.sourceRecordID, "timeline_event",
				scenario.actorID, scenario.timestamp,
			)
			recorder := &indicatorPortableAttributionRecorder{}
			creator := scenario.actorID
			if testCase.actorMismatch {
				creator = uuid.MustParse("00000000-0000-4000-8000-0000000000ac")
			}
			published := []string{
				sourceport.RecordAttributionKey(scenario.indicatorID, "created_by_user_id", creator),
				sourceport.RecordAttributionKey(scenario.indicatorID, "updated_by_user_id", scenario.actorID),
			}
			locked := &countingIndicatorRegistry{set: testCase.lockedSet}
			contribution, err := indicators.NewIncidentBundleContribution(referencefixture.IndicatorRegistry{}, locked)
			if err != nil {
				t.Fatalf("construct Indicator incident-bundle contribution: %v", err)
			}
			port := contribution.SourcePort
			source := scenario.bundle(t)
			bundle := &portabilitysupport.CountingBundle{MemberReader: source}
			if testCase.duplicate {
				id := uuid.MustParse("00000000-0000-4000-8000-000000000002")
				seedPortableRecordEnvelope(t, tx, scenario.incidentID, id, "indicator", scenario.actorID, scenario.timestamp)
				for _, column := range []string{"created_by_user_id", "updated_by_user_id"} {
					published = append(published, sourceport.RecordAttributionKey(id, column, scenario.actorID))
				}
				rows, err := incidentportability.DecodeNDJSON(source["data/indicators.ndjson"])
				if err != nil {
					t.Fatal(err)
				}
				duplicate := map[string]any{}
				for key, value := range rows[0] {
					duplicate[key] = value
				}
				duplicate["record_id"] = id.String()
				source["data/indicators.ndjson"] = marshalPortableRows(t, rows[0], duplicate)
			}
			importContext := scenario.importContext(t, recorder, "indicator-final-state-"+testCase.name, published)
			beforeAttributions := len(recorder.rows)
			prepared, err := port.PrepareImport(ctx, bundle, importContext)
			if err != nil {
				t.Fatalf("prepare portable scenario: %v", err)
			}
			// Core 01 REQ-01-641: once preparation returns, no bundle member reopens.
			bundle.Freeze()
			defer func() {
				if late := bundle.Late(); late != 0 {
					t.Errorf("Indicators Apply and Validate opened %d bundle members after preparation", late)
				}
			}()
			if err := port.ApplyImportTx(ctx, tx, prepared, importContext); err != nil {
				if testCase.invariant == "indicators.identity_unique" || testCase.invariant == "indicators.observation_same_incident" ||
					testCase.invariant == "indicators.interval_same_incident" || testCase.invariant == "indicators.representation_legal" {
					assertPortableIndicatorInvariant(t, err, testCase.invariant)
					var rows int
					if err := tx.QueryRow(ctx, `SELECT (SELECT count(*) FROM indicators WHERE incident_id=$1)+(SELECT count(*) FROM indicator_observations WHERE incident_id=$1)+(SELECT count(*) FROM indicator_state_intervals WHERE incident_id=$1)`, scenario.incidentID).Scan(&rows); err != nil {
						t.Fatal(err)
					}
					if rows != 0 || len(recorder.rows) != beforeAttributions {
						t.Fatalf("rejection wrote rows=%d attributions=%d", rows, len(recorder.rows)-beforeAttributions)
					}
					return
				}
				t.Fatalf("apply portable scenario: %v", err)
			}
			if testCase.mutate != nil {
				testCase.mutate(t, tx, scenario)
			}
			err = port.ValidateImportTx(ctx, tx, prepared, importContext)
			if testCase.invariant == "" {
				if err != nil {
					t.Fatalf("validate portable scenario: %v", err)
				}
				evaluations := locked.evaluations.Load()
				if testCase.lockedSet == "" && evaluations != 0 {
					t.Fatalf("re-evaluated %d values under the prepared pack set", evaluations)
				}
				if testCase.lockedSet != "" && evaluations == 0 {
					t.Fatal("a changed locked pack set was not re-evaluated")
				}
				return
			}
			assertPortableIndicatorInvariant(t, err, testCase.invariant)
		})
	}
}

type portableIntegrationScenario struct {
	incidentID          uuid.UUID
	actorID             uuid.UUID
	indicatorID         uuid.UUID
	observationID       uuid.UUID
	intervalID          uuid.UUID
	sourceRecordID      uuid.UUID
	sourceIncidentID    uuid.UUID
	intervalIndicatorID uuid.UUID
	timestamp           time.Time
}

func newPortableIntegrationScenario(incidentID, actorID uuid.UUID) portableIntegrationScenario {
	indicatorID := uuid.MustParse("00000000-0000-4000-8000-000000000001")
	return portableIntegrationScenario{
		incidentID: incidentID, actorID: actorID, indicatorID: indicatorID,
		observationID:    uuid.MustParse("00000000-0000-4000-8000-000000000010"),
		intervalID:       uuid.MustParse("00000000-0000-4000-8000-000000000020"),
		sourceRecordID:   uuid.MustParse("00000000-0000-4000-8000-000000000102"),
		sourceIncidentID: incidentID, intervalIndicatorID: indicatorID,
		timestamp: time.Date(2025, 1, 2, 3, 4, 5, 1000, time.UTC),
	}
}

func (scenario portableIntegrationScenario) importContext(
	t testing.TB,
	recorder incidentportability.AttributionRecorder,
	operationID string,
	recordAttribution []string,
) sourceport.ImportContext {
	t.Helper()
	actors, err := sourceport.NewActorCatalog([]sourceport.ActorDescriptor{{
		SourceActorID: scenario.actorID.String(),
	}})
	if err != nil {
		t.Fatalf("actor catalog: %v", err)
	}
	input, err := portabilitysupport.PublishFact(context.Background(), sourceport.ImportContext{
		IncidentID: scenario.incidentID, ActorUserID: scenario.actorID,
		BundleVersion: 8, OperationID: operationID, Attributions: recorder, Actors: actors,
		Preparation: portabilitysupport.NewPreparationStore(),
	}, []string{sourceport.RecordsFamilyID, "indicators"}, sourceport.RecordsFamilyID, sourceport.RecordAttributionFact, recordAttribution)
	if err != nil {
		t.Fatalf("publish records fact: %v", err)
	}
	return input
}

func (scenario portableIntegrationScenario) bundle(t testing.TB) portabilitysupport.MapBundle {
	t.Helper()
	canonical, err := identity.Canonicalize(referencefixture.EvaluateIndicator, identity.Input{
		IndicatorType: "domain_name", ValueKind: "atomic", DisplayValue: "example.test",
	})
	if err != nil {
		t.Fatalf("canonicalize integration fixture: %v", err)
	}
	createdAt := formatPortableScenarioTimestamp(scenario.timestamp)
	indicatorRow := map[string]any{
		"record_id": scenario.indicatorID.String(), "incident_id": scenario.incidentID.String(),
		"indicator_type": canonical.IndicatorType, "value_kind": canonical.ValueKind,
		"display_value": canonical.DisplayValue, "normalized_value": canonical.NormalizedValue,
		"dedupe_key": canonical.DedupeKey, "defanged_value": nil,
		"hash_algorithm": nil, "hash_value": nil, "stix_pattern": nil, "row_version": 1,
		"created_at": createdAt, "updated_at": createdAt,
		"created_by_user_id": scenario.actorID.String(), "updated_by_user_id": scenario.actorID.String(),
		"deleted_at": nil, "deleted_by_user_id": nil,
	}
	observationRow := map[string]any{
		"indicator_observation_id": scenario.observationID.String(),
		"incident_id":              scenario.incidentID.String(), "source_record_id": scenario.sourceRecordID.String(),
		"source_field_key": "source_text", "origin_kind": "manual_entry",
		"origin_locator": "portable-fixture", "observed_text": "not parsed",
		"parsed_indicator_type": nil, "normalized_candidate": nil,
		"resolution_status": "unresolved", "resolved_indicator_record_id": nil,
		"row_version": 1, "created_by_user_id": scenario.actorID.String(), "created_at": createdAt,
		"resolved_by_user_id": nil, "resolved_at": nil, "resolution_method": nil,
		"deleted_at": nil, "deleted_by_user_id": nil,
	}
	intervalRow := map[string]any{
		"indicator_state_interval_id": scenario.intervalID.String(),
		"incident_id":                 scenario.incidentID.String(),
		"indicator_record_id":         scenario.intervalIndicatorID.String(),
		"lifecycle_state":             "active", "valid_from": createdAt, "valid_to": nil,
		"confidence": nil, "rationale": nil, "support_refs": []any{}, "assessor": nil,
		"assessed_at": createdAt, "row_version": 1,
		"created_by_user_id": scenario.actorID.String(), "created_at": createdAt,
		"deleted_at": nil, "deleted_by_user_id": nil,
	}
	return portabilitysupport.MapBundle{
		"data/indicators.ndjson":                marshalPortableRows(t, indicatorRow),
		"data/indicator_observations.ndjson":    marshalPortableRows(t, observationRow),
		"data/indicator_state_intervals.ndjson": marshalPortableRows(t, intervalRow),
	}
}

func seedPortableRecordEnvelope(
	t testing.TB,
	tx pgx.Tx,
	incidentID, recordID uuid.UUID,
	recordType string,
	actorID uuid.UUID,
	timestamp time.Time,
) {
	t.Helper()
	if _, err := tx.Exec(context.Background(), `
INSERT INTO records (
    record_id, incident_id, record_type, created_at, created_by_user_id,
    updated_at, updated_by_user_id, row_version
)
VALUES ($1, $2, $3, $4, $5, $4, $5, 1)
`, recordID, incidentID, recordType, timestamp, actorID); err != nil {
		t.Fatalf("seed portable record envelope: %v", err)
	}
}

func seedPortableIndicatorEnvelopeAndRow(
	t testing.TB,
	tx pgx.Tx,
	incidentID, recordID, actorID uuid.UUID,
	timestamp time.Time,
) {
	t.Helper()
	seedPortableRecordEnvelope(t, tx, incidentID, recordID, "indicator", actorID, timestamp)
	canonical, err := identity.Canonicalize(referencefixture.EvaluateIndicator, identity.Input{
		IndicatorType: "domain_name", ValueKind: "atomic", DisplayValue: "foreign.example.test",
	})
	if err != nil {
		t.Fatalf("canonicalize foreign indicator: %v", err)
	}
	if _, err := tx.Exec(context.Background(), `
INSERT INTO indicators (
    record_id, incident_id, indicator_type, value_kind, display_value,
    normalized_value, dedupe_key
)
VALUES ($1, $2, $3, $4, $5, $6, $7)
`, recordID, incidentID, canonical.IndicatorType, canonical.ValueKind,
		canonical.DisplayValue, canonical.NormalizedValue, canonical.DedupeKey); err != nil {
		t.Fatalf("seed foreign indicator: %v", err)
	}
}

func marshalPortableRows(t testing.TB, rows ...map[string]any) []byte {
	t.Helper()
	payload := make([]byte, 0, len(rows)*256)
	for _, row := range rows {
		encoded, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("marshal portable row: %v", err)
		}
		payload = append(payload, encoded...)
		payload = append(payload, '\n')
	}
	return payload
}

func formatPortableScenarioTimestamp(value time.Time) string {
	return value.UTC().Format("2006-01-02T15:04:05.999999+00:00")
}

func assertPortableIndicatorInvariant(t testing.TB, err error, invariantID string) {
	t.Helper()
	want := "incident bundle source family indicators failed invariant " + invariantID
	if err == nil || err.Error() != want {
		t.Fatalf("failure = %#v, want indicators/%s", err, invariantID)
	}
}

type indicatorPortableAttributionRecorder struct {
	portabilitysupport.AttributionCapability
	rows []incidentportability.ImportedAttribution
}

func (recorder *indicatorPortableAttributionRecorder) ImportedAttributions() []incidentportability.ImportedAttribution {
	if recorder == nil {
		return nil
	}
	return append([]incidentportability.ImportedAttribution(nil), recorder.rows...)
}
