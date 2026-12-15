package telemetry

import (
	"slices"
	"strings"
	"testing"
)

func TestSpanRegistryClosed(t *testing.T) {
	rows := SpanRegistry()
	wantFamilies := []string{
		"http_server",
		"workbook_query",
		"workbook_mutation",
		"workbook_projection",
		"websocket_lifecycle",
		"websocket_event_send",
		"job_enqueue",
		"job_run",
		"network_flow_graph_phase",
		"network_flow_cleanup",
		"reference_pack_operation",
		"incident_bundles_reconciliation",
		"recovery_operation",
		"recovery_phase",
		"postgres_dependency",
		"objectstore_dependency",
	}
	if len(rows) != len(wantFamilies) {
		t.Fatalf("span registry row count = %d want %d", len(rows), len(wantFamilies))
	}
	seenFamilies := map[string]bool{}
	seenNames := map[string]bool{}
	for i, row := range rows {
		if row.Family != wantFamilies[i] {
			t.Fatalf("span family %d = %q want %q", i, row.Family, wantFamilies[i])
		}
		if seenFamilies[row.Family] || row.Name == "" || row.Kind == "" || !RegisteredScope(row.Scope) {
			t.Fatalf("invalid span registry row: %#v", row)
		}
		seenFamilies[row.Family] = true
		if row.Name != "<HTTP_METHOD> <route_template>" {
			if seenNames[row.Name] {
				t.Fatalf("duplicate span name %q", row.Name)
			}
			seenNames[row.Name] = true
		}
		if row.ParentRule == "" || row.LinkRule != "none" || row.StatusRule == "" || row.LifecycleBoundary == "" {
			t.Fatalf("span lifecycle/status/causality metadata incomplete: %#v", row)
		}
		for _, attr := range row.RequiredAttributes {
			if strings.Contains(attr, "id") && attr != "cartulary.view_schema_id" {
				t.Fatalf("span required attribute contains forbidden identity shape: %#v", row)
			}
		}
	}
	// The Recovery family carries only closed tokens (OpenTelemetry NLSpec
	// OTEL-REQ-060): a span that ends with an error result adds its code, the
	// code's class and error.type, and each phase span is a child of its
	// operation span.
	for _, want := range []SpanRegistryRow{
		{Family: "recovery_operation", Name: "recovery.<operation>", RequiredAttributes: []string{"cartulary.operation", "cartulary.result"}, OptionalAttributes: []string{"cartulary.error_code", "cartulary.error_class", "error.type"}, ParentRule: "current_context"},
		{Family: "recovery_phase", Name: "recovery.phase", RequiredAttributes: []string{"cartulary.operation", "cartulary.phase", "cartulary.result"}, OptionalAttributes: []string{"cartulary.error_code", "cartulary.error_class", "error.type"}, ParentRule: "recovery_operation_span"},
	} {
		index := slices.IndexFunc(rows, func(row SpanRegistryRow) bool { return row.Family == want.Family })
		row := rows[index]
		if row.Name != want.Name || row.Kind != "internal" || row.Scope != ScopeRecovery || row.ParentRule != want.ParentRule ||
			!slices.Equal(row.RequiredAttributes, want.RequiredAttributes) || !slices.Equal(row.OptionalAttributes, want.OptionalAttributes) {
			t.Fatalf("Recovery span row mismatch: %#v", row)
		}
	}
}

func TestMetricRegistryClosed(t *testing.T) {
	rows := MetricRegistry()
	wantNames := []string{
		"cartulary.http.server.request.duration",
		"cartulary.workbook.query.duration",
		"cartulary.workbook.mutation.duration",
		"cartulary.workbook.rows.returned",
		"cartulary.collaboration.connections.active",
		"cartulary.collaboration.events.sent",
		EvidenceCleanupOperationsMetricName,
		EvidenceCleanupSweepDurationMetricName,
		EvidenceCleanupOverdueMetricName,
		EvidenceCleanupOldestAgeMetricName,
		"cartulary.jobs.active",
		JobsQueuedMetricName,
		JobsQueueWaitDurationMetricName,
		"cartulary.jobs.duration",
		"cartulary.jobs.attempts",
		"cartulary.jobs.expired",
		"cartulary.jobs.lease_renewal.failures",
		NetworkFlowGraphPhaseDurationMetricName,
		NetworkFlowGraphRowsMetricName,
		NetworkFlowGraphObjectsMetricName,
		NetworkFlowCleanupOperationsMetricName,
		NetworkFlowCleanupDurationMetricName,
		NetworkFlowCleanupDeletedMetricName,
		NetworkFlowCleanupExaminedMetricName,
		NetworkFlowCleanupContinuationMetricName,
		NetworkFlowCleanupLastSuccessAgeMetricName,
		ReferencePackOperationDurationMetricName,
		ReferencePackCollectionAgeMetricName,
		ReferencePackIntegrityScanAgeMetricName,
		IncidentBundlesOperationDurationMetricName,
		IncidentBundlesReconciliationAgeMetricName,
		RecoveryOperationDurationMetricName,
		"cartulary.postgres.operation.duration",
		"cartulary.objectstore.operation.duration",
		"cartulary.objectstore.transfer.bytes",
		TelemetryExportFailureMetricName,
		TelemetryItemDroppedMetricName,
		TelemetryQueueDepthMetricName,
	}
	if len(rows) != len(wantNames) {
		t.Fatalf("metric registry row count = %d want %d", len(rows), len(wantNames))
	}
	seen := map[string]MetricRegistryRow{}
	for i, row := range rows {
		if row.Name != wantNames[i] {
			t.Fatalf("metric %d = %q want %q", i, row.Name, wantNames[i])
		}
		folded := strings.ToLower(row.Name)
		if folded != row.Name {
			t.Fatalf("metric name must be lowercase ASCII: %q", row.Name)
		}
		if previous, exists := seen[folded]; exists {
			t.Fatalf("case-insensitive duplicate metric %q conflicts with %#v", row.Name, previous)
		}
		seen[folded] = row
		if row.InstrumentKind == "" || row.Unit == "" || row.Description == "" || row.Aggregation == "" || row.Temporality == "" {
			t.Fatalf("metric identity incomplete: %#v", row)
		}
		if row.OverflowBehavior != "drop_metric_overflow" {
			t.Fatalf("metric overflow behavior mismatch: %#v", row)
		}
		for _, attr := range append(row.AllowedAttributes, row.OptionalAttributes...) {
			if strings.Contains(attr, "id") && attr != "cartulary.view_schema_id" {
				t.Fatalf("metric attribute contains forbidden identity shape: %#v", row)
			}
		}
	}
	if !slices.Equal(MetricRegistry()[3].Buckets, []float64{0, 1, 5, 10, 25, 50, 100, 250, 500}) {
		t.Fatalf("workbook rows histogram buckets mismatch: %#v", MetricRegistry()[3].Buckets)
	}
	if row := seen[IncidentBundlesOperationDurationMetricName]; row.InstrumentKind != "Histogram" || row.Unit != "s" || row.Aggregation != "explicit_bucket_histogram" ||
		!slices.Equal(row.AllowedAttributes, []string{"cartulary.operation", "cartulary.result"}) || len(row.OptionalAttributes) != 0 ||
		!slices.Equal(row.Buckets, seen[ReferencePackOperationDurationMetricName].Buckets) {
		t.Fatalf("Incident Bundles operation duration metric row mismatch: %#v", row)
	}
	if row := seen[RecoveryOperationDurationMetricName]; row.InstrumentKind != "Histogram" || row.Unit != "s" || row.Aggregation != "explicit_bucket_histogram" ||
		!slices.Equal(row.AllowedAttributes, []string{"cartulary.operation", "cartulary.result"}) || len(row.OptionalAttributes) != 0 ||
		!slices.Equal(row.Buckets, seen[ReferencePackOperationDurationMetricName].Buckets) {
		t.Fatalf("Recovery operation duration metric row mismatch: %#v", row)
	}
	if row := seen["cartulary.jobs.active"]; row.InstrumentKind != "ObservableGauge" || row.Unit != "{job}" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind"}) {
		t.Fatalf("jobs active metric row mismatch: %#v", row)
	}
	if row := seen[JobsQueuedMetricName]; row.InstrumentKind != "ObservableGauge" || row.Unit != "{job}" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind"}) {
		t.Fatalf("jobs queued metric row mismatch: %#v", row)
	}
	if row := seen[JobsQueueWaitDurationMetricName]; row.InstrumentKind != "Histogram" || row.Unit != "s" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind"}) {
		t.Fatalf("jobs queue-wait metric row mismatch: %#v", row)
	}
	if row := seen["cartulary.jobs.attempts"]; row.InstrumentKind != "Counter" || row.Unit != "{attempt}" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind", "cartulary.result"}) {
		t.Fatalf("jobs attempts metric row mismatch: %#v", row)
	}
	if row := seen["cartulary.jobs.lease_renewal.failures"]; row.InstrumentKind != "Counter" || row.Unit != "{failure}" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind", "cartulary.result"}) {
		t.Fatalf("jobs lease-renewal metric row mismatch: %#v", row)
	}
	if row := seen["cartulary.jobs.expired"]; row.InstrumentKind != "Counter" || row.Unit != "{job}" || !slices.Equal(row.AllowedAttributes, []string{"cartulary.job_kind"}) {
		t.Fatalf("jobs expired metric row mismatch: %#v", row)
	}
	if row := seen[EvidenceCleanupOperationsMetricName]; row.InstrumentKind != "Counter" ||
		!slices.Equal(row.AllowedAttributes, []string{"cartulary.operation", "cartulary.result"}) ||
		!slices.Equal(row.OptionalAttributes, []string{"cartulary.error_class"}) {
		t.Fatalf("Evidence cleanup operations metric row mismatch: %#v", row)
	}
	for _, name := range []string{EvidenceCleanupOverdueMetricName, EvidenceCleanupOldestAgeMetricName} {
		if row := seen[name]; row.InstrumentKind != "ObservableGauge" || len(row.AllowedAttributes) != 0 || len(row.OptionalAttributes) != 0 {
			t.Fatalf("Evidence cleanup gauge row mismatch for %s: %#v", name, row)
		}
	}
	for _, name := range []string{NetworkFlowCleanupContinuationMetricName, NetworkFlowCleanupLastSuccessAgeMetricName} {
		if row := seen[name]; row.InstrumentKind != "ObservableGauge" || len(row.AllowedAttributes) != 0 || len(row.OptionalAttributes) != 0 {
			t.Fatalf("Network Flow cleanup gauge row mismatch for %s: %#v", name, row)
		}
	}
	for _, name := range []string{ReferencePackCollectionAgeMetricName, ReferencePackIntegrityScanAgeMetricName, IncidentBundlesReconciliationAgeMetricName} {
		if row := seen[name]; row.InstrumentKind != "ObservableGauge" || row.Unit != "s" || len(row.AllowedAttributes) != 0 || len(row.OptionalAttributes) != 0 {
			t.Fatalf("Reference Pack maintenance gauge row mismatch for %s: %#v", name, row)
		}
	}
	if row := seen[NetworkFlowGraphPhaseDurationMetricName]; row.InstrumentKind != "Histogram" ||
		!slices.Equal(row.AllowedAttributes, []string{"cartulary.phase", "cartulary.graph_mode", "cartulary.result"}) ||
		!slices.Equal(row.OptionalAttributes, []string{"cartulary.error_class"}) {
		t.Fatalf("Network Flow graph phase metric row mismatch: %#v", row)
	}
	if row := seen[NetworkFlowCleanupDeletedMetricName]; row.InstrumentKind != "Counter" ||
		!slices.Equal(row.AllowedAttributes, []string{"cartulary.graph_object_kind", "cartulary.result"}) {
		t.Fatalf("Network Flow cleanup deleted metric row mismatch: %#v", row)
	}
}
