package incidentportabilityassembly_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"

	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry/testsupport"
)

// refusingGaugeMeter refuses its first gauge registrations.
type refusingGaugeMeter struct {
	noop.Meter
	failures, calls int
}

func (m *refusingGaugeMeter) Float64ObservableGauge(name string, options ...metric.Float64ObservableGaugeOption) (metric.Float64ObservableGauge, error) {
	m.calls++
	if m.calls <= m.failures {
		return nil, errors.New("registration refused")
	}
	return m.Meter.Float64ObservableGauge(name, options...)
}

// TestReconciliationObserverEmitsOnlyClosedTokens_Unit holds OTEL-AC-026E:
// one span and one duration point per sweep carrying only the operation and
// a closed result, Error status for failed and timed-out sweeps, and a
// freshness gauge that appears at the first success, ages through failures
// and resets on success.
func TestReconciliationObserverEmitsOnlyClosedTokens_Unit(t *testing.T) {
	const operation = "incident_bundles.reconciliation"

	t.Run("one span and one duration point per sweep with closed tokens", func(t *testing.T) {
		ctx := context.Background()
		capture := testsupport.StartCapture()
		defer capture.Close(ctx)
		observer := incidentportabilityassembly.NewReconciliationObserver("1.2.3")
		results := append(incidentbundles.ReconciliationResults(), "https://user:secret@example.invalid/incident-bundles/exports/x.zip")
		for _, result := range results {
			_, end := observer.BeginReconciliation(ctx)
			end(result)
			end(incidentbundles.ReconciliationSucceeded)
		}
		spans := capture.EndedSpans()
		if len(spans) != len(results) {
			t.Fatalf("%d spans for %d sweeps", len(spans), len(results))
		}
		wantResults := []string{"success", "failed", "timeout", "canceled", "failed"}
		for i, span := range spans {
			if span.Name != operation || span.Scope != string(telemetry.ScopeIncidentBundles) || span.Kind != "internal" || len(span.Attributes) != 2 ||
				span.Attributes["cartulary.operation"] != operation || span.Attributes["cartulary.result"] != wantResults[i] {
				t.Fatalf("span %d = %+v, want result %s", i, span, wantResults[i])
			}
			if wantError := wantResults[i] == "failed" || wantResults[i] == "timeout"; span.StatusError != wantError || span.Description != "" || span.Links != 0 || span.Events != 0 {
				t.Fatalf("span %d = %+v, want status error %v with no description, links or events", i, span, wantError)
			}
		}
		points, err := capture.MetricPoints(ctx)
		if err != nil {
			t.Fatal(err)
		}
		var durations []string
		for _, point := range points {
			switch point.Name {
			case telemetry.IncidentBundlesOperationDurationMetricName:
				durations = append(durations, point.Attributes["cartulary.result"])
				if len(point.Attributes) != 2 || point.Attributes["cartulary.operation"] != operation || !point.IsFloat || point.FloatValue < 0 {
					t.Fatalf("unsafe duration point %+v", point)
				}
			case telemetry.IncidentBundlesReconciliationAgeMetricName:
				if len(point.Attributes) != 0 || !point.IsFloat || point.FloatValue < 0 {
					t.Fatalf("unsafe gauge point %+v", point)
				}
			default:
				t.Fatalf("unregistered metric %q", point.Name)
			}
		}
		// One histogram point per attribute set: the unsafe result joined failed.
		slices.Sort(durations)
		if want := []string{"canceled", "failed", "success", "timeout"}; !slices.Equal(durations, want) {
			t.Fatalf("duration points by result = %v, want %v", durations, want)
		}
	})

	t.Run("the freshness gauge appears at the first success, ages through failures and resets", func(t *testing.T) {
		ctx := context.Background()
		capture := testsupport.StartCapture()
		defer capture.Close(ctx)
		clock := time.Unix(1_800_000_000, 0)
		observer := incidentportabilityassembly.NewReconciliationObserverAt("1.2.3", func() time.Time { return clock })
		sweep := func(result incidentbundles.ReconciliationResult) {
			_, end := observer.BeginReconciliation(ctx)
			end(result)
		}
		age := func(step string) (float64, bool) {
			t.Helper()
			points, err := capture.MetricPoints(ctx)
			if err != nil {
				t.Fatal(err)
			}
			for _, point := range points {
				if point.Name == telemetry.IncidentBundlesReconciliationAgeMetricName {
					return point.FloatValue, true
				}
			}
			return 0, false
		}
		sweep(incidentbundles.ReconciliationFailed)
		sweep(incidentbundles.ReconciliationTimedOut)
		sweep(incidentbundles.ReconciliationCanceled)
		if _, present := age("before any success"); present {
			t.Fatal("the gauge exists before the first successful sweep")
		}
		sweep(incidentbundles.ReconciliationSucceeded)
		clock = clock.Add(90 * time.Second)
		sweep(incidentbundles.ReconciliationFailed)
		if got, present := age("aging"); !present || got != 90 {
			t.Fatalf("age after a failed sweep = %v (present %v), want 90", got, present)
		}
		sweep(incidentbundles.ReconciliationSucceeded)
		if got, present := age("reset"); !present || got != 0 {
			t.Fatalf("age after a success = %v (present %v), want 0", got, present)
		}
	})

	t.Run("a refused gauge registration is retried at the next success", func(t *testing.T) {
		meter := &refusingGaugeMeter{failures: 2}
		got := incidentportabilityassembly.ReconciliationFreshnessRegistered(meter, 5)
		if want := []bool{false, false, true, true, true}; !slices.Equal(got, want) || meter.calls != 3 {
			t.Fatalf("registered = %v after %d registrations, want %v after 3", got, meter.calls, want)
		}
	})
}
