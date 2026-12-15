package indicators_test

import (
	"bytes"
	"context"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	indicatortest "github.com/JochiRaider/cartulary/internal/modules/indicators/testsupport"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestIndicatorPortableRowsCharacterization_Integration(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "indicator-portable-rows-characterization")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "indicator-portability@example.test", DisplayName: "Indicator Portability"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-indicator-portability-incident", "IR-IND-PORT", "Indicator portability characterization")
	application := newIndicatorTestApplication(t, harness.DB, revisionsupport.MustAppender(t))

	created, err := application.CreateIndicatorRow(ctx, actor.ID, incident.ID, indicators.CreateCommand{
		ClientTxnID:   "txn-indicator-portability-create",
		IndicatorType: "domain_name",
		ValueKind:     "atomic",
		DisplayValue:  "PORTABLE.EXAMPLE.TEST",
	}, "req-indicator-portability-create")
	if err != nil {
		t.Fatalf("create indicator: %v", err)
	}
	timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, timelinetest.RecordID)
	if _, err := application.CreateIndicatorObservation(ctx, actor.ID, manualObservationParams(
		incident.ID, timelinetest.RecordID, timelinetest.FieldSourceText, &created.RecordID, "txn-indicator-portability-observation",
	)); err != nil {
		t.Fatalf("create observation: %v", err)
	}
	if _, err := application.AppendIndicatorLifecycleInterval(ctx, actor.ID, lifecycleAppendParams(
		incident.ID, created.RecordID, 2, indicatortest.PastTime(), "txn-indicator-portability-lifecycle",
	)); err != nil {
		t.Fatalf("append interval: %v", err)
	}

	contribution, err := indicators.NewIncidentBundleContribution(referencefixture.IndicatorRegistry{}, referencefixture.IndicatorRegistry{})
	if err != nil {
		t.Fatalf("construct Indicator incident-bundle contribution: %v", err)
	}
	first, err := portabilitysupport.Export(contribution.SourcePort, ctx, sourceport.ExportContext{Query: harness.DB, IncidentID: incident.ID})
	if err != nil {
		t.Fatalf("first export: %v", err)
	}
	second, err := portabilitysupport.Export(contribution.SourcePort, ctx, sourceport.ExportContext{Query: harness.DB, IncidentID: incident.ID})
	if err != nil {
		t.Fatalf("second export: %v", err)
	}
	if len(first) != 3 || len(second) != len(first) {
		t.Fatalf("portable files = %d/%d, want 3", len(first), len(second))
	}
	for index := range first {
		if first[index].Path != second[index].Path || !bytes.Equal(first[index].Payload, second[index].Payload) {
			t.Fatalf("export %q is not deterministic", first[index].Path)
		}
	}

	wantKeys := map[string][]string{
		"data/indicators.ndjson": {
			"created_at", "created_by_user_id", "dedupe_key", "defanged_value", "deleted_at", "deleted_by_user_id",
			"display_value", "hash_algorithm", "hash_value", "incident_id", "indicator_type", "normalized_value",
			"record_id", "row_version", "stix_pattern", "updated_at", "updated_by_user_id", "value_kind",
		},
		"data/indicator_observations.ndjson": {
			"created_at", "created_by_user_id", "deleted_at", "deleted_by_user_id", "incident_id", "indicator_observation_id",
			"normalized_candidate", "observed_text", "origin_kind", "origin_locator", "parsed_indicator_type", "resolution_method",
			"resolution_status", "resolved_at", "resolved_by_user_id", "resolved_indicator_record_id", "row_version", "source_field_key", "source_record_id",
		},
		"data/indicator_state_intervals.ndjson": {
			"assessed_at", "assessor", "confidence", "created_at", "created_by_user_id", "deleted_at", "deleted_by_user_id",
			"incident_id", "indicator_record_id", "indicator_state_interval_id", "lifecycle_state", "rationale", "row_version",
			"support_refs", "valid_from", "valid_to",
		},
	}
	for _, file := range first {
		rows, err := incidentportability.DecodeNDJSON(file.Payload)
		if err != nil || len(rows) != 1 {
			t.Fatalf("decode %s: rows=%d err=%v payload=%s", file.Path, len(rows), err, file.Payload)
		}
		keys := make([]string, 0, len(rows[0]))
		for key := range rows[0] {
			keys = append(keys, key)
		}
		slices.Sort(keys)
		expected := append([]string(nil), wantKeys[file.Path]...)
		slices.Sort(expected)
		if !slices.Equal(keys, expected) {
			t.Fatalf("%s keys = %v, want %v", file.Path, keys, expected)
		}
		if rows[0]["deleted_at"] != nil || rows[0]["deleted_by_user_id"] != nil {
			t.Fatalf("%s nullable tombstone fields were not explicit nulls: %#v", file.Path, rows[0])
		}
		if file.Path == "data/indicator_observations.ndjson" && rows[0]["origin_kind"] != "manual_entry" {
			t.Fatalf("%s origin_kind = %#v, want manual_entry", file.Path, rows[0]["origin_kind"])
		}
		createdAt, ok := rows[0]["created_at"].(string)
		if !ok {
			t.Fatalf("%s created_at = %#v", file.Path, rows[0]["created_at"])
		}
		if _, err := time.Parse(time.RFC3339Nano, createdAt); err != nil {
			t.Fatalf("%s created_at is not RFC3339: %q: %v", file.Path, createdAt, err)
		}
		if !strings.HasSuffix(createdAt, "+00:00") {
			t.Fatalf("%s created_at = %q, want canonical +00:00", file.Path, createdAt)
		}
	}

	// Core 01 REQ-01-443: attribution a bundle import preserved is what export
	// writes for each attributed column; the runtime actor stays elsewhere.
	imported := uuid.New()
	attributed, err := portabilitysupport.Export(contribution.SourcePort, ctx, sourceport.ExportContext{
		Query: harness.DB, IncidentID: incident.ID,
		PortableAttributions: portabilitysupport.ImportedActors{
			{Table: "records", Column: "created_by_user_id"}:                   imported,
			{Table: "indicator_observations", Column: "created_by_user_id"}:    imported,
			{Table: "indicator_state_intervals", Column: "created_by_user_id"}: imported,
		},
	})
	if err != nil {
		t.Fatalf("export imported attribution: %v", err)
	}
	for index, file := range attributed {
		got, err := incidentportability.DecodeNDJSON(file.Payload)
		if err != nil || len(got) != 1 {
			t.Fatalf("decode attributed %s: rows=%d err=%v", file.Path, len(got), err)
		}
		expected, err := incidentportability.DecodeNDJSON(first[index].Payload)
		if err != nil || len(expected) != 1 {
			t.Fatalf("decode %s: rows=%d err=%v", first[index].Path, len(expected), err)
		}
		if expected[0]["created_by_user_id"] != actor.ID.String() {
			t.Fatalf("%s runtime attribution = %#v; want %s", file.Path, expected[0]["created_by_user_id"], actor.ID)
		}
		expected[0]["created_by_user_id"] = imported.String()
		if file.Path != first[index].Path || !reflect.DeepEqual(got[0], expected[0]) {
			t.Fatalf("attributed %s row = %#v; want %#v", file.Path, got[0], expected[0])
		}
	}

	descriptor := contribution.SourcePort.Descriptor()
	if len(descriptor.Paths) != 3 {
		t.Fatalf("source-port paths = %#v", descriptor.Paths)
	}
	for _, path := range descriptor.Paths {
		if !slices.Equal(path.Versions, []int{8}) {
			t.Fatalf("%s versions = %v, want [3 4]", path.LogicalPath, path.Versions)
		}
	}
}
