package referenceassembly_test

import (
	"context"
	"errors"
	"maps"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/referenceassembly"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry/testsupport"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"
)

// failingGaugeMeter refuses its first gauge registrations.
type failingGaugeMeter struct {
	noop.Meter
	failures, calls int
}

func (m *failingGaugeMeter) Float64ObservableGauge(name string, options ...metric.Float64ObservableGaugeOption) (metric.Float64ObservableGauge, error) {
	m.calls++
	if m.calls <= m.failures {
		return nil, errors.New("registration refused")
	}
	return m.Meter.Float64ObservableGauge(name, options...)
}

func TestReferencePackObserverEmitsOnlyClosedTokens_Unit(t *testing.T) {
	t.Run("closed tokens", func(t *testing.T) {
		ctx := context.Background()
		capture := testsupport.StartCapture()
		defer capture.Close(ctx)
		observer := referenceassembly.NewOperationObserver("1.2.3")
		names := reference_data.ReferenceOperationNames()
		for _, name := range names {
			_, end := observer.BeginReferenceOperation(ctx, name)
			end("success")
			end("failed")
		}
		_, end := observer.BeginReferenceOperation(ctx, "reference_pack.lookup/password=private")
		end("success")
		_, end = observer.BeginReferenceOperation(ctx, "reference_pack.lookup")
		end("https://user:secret@example.invalid/payload")
		spans := capture.EndedSpans()
		if len(spans) != len(names)+1 {
			t.Fatal("missing, duplicate or unregistered spans", len(spans))
		}
		for _, span := range spans {
			if !slices.Contains(names, span.Name) || len(span.Attributes) != 2 || span.Attributes["cartulary.operation"] != span.Name {
				t.Fatal("unsafe span shape", span)
			}
			if result := span.Attributes["cartulary.result"]; result != "success" && result != "failed" {
				t.Fatal("unsafe result", result)
			}
		}
		points, err := capture.MetricPoints(ctx)
		if err != nil {
			t.Fatal(err)
		}
		durations, gauges := 0, []string{}
		for _, point := range points {
			if point.Name == telemetry.ReferencePackOperationDurationMetricName {
				durations++
				if len(point.Attributes) != 2 || !slices.Contains(names, point.Attributes["cartulary.operation"]) || !point.IsFloat || point.FloatValue < 0 {
					t.Fatal("unsafe metric shape", point)
				}
				continue
			}
			// The only other instruments are the two maintenance gauges, which
			// the successful maintenance operations above registered.
			if len(point.Attributes) != 0 || !point.IsFloat || point.FloatValue < 0 {
				t.Fatal("unsafe gauge shape", point)
			}
			gauges = append(gauges, point.Name)
		}
		slices.Sort(gauges)
		if durations != len(names)+1 || !slices.Equal(gauges, []string{telemetry.ReferencePackCollectionAgeMetricName, telemetry.ReferencePackIntegrityScanAgeMetricName}) {
			t.Fatal("missing or unregistered metrics", durations, gauges)
		}
	})

	// A freshness gauge is absent before the operation first succeeds, ages
	// through failed runs and resets at the next success. Only the operation's
	// own successes move it.
	t.Run("maintenance freshness", func(t *testing.T) {
		ctx := context.Background()
		capture := testsupport.StartCapture()
		defer capture.Close(ctx)
		clock := time.Unix(1_800_000_000, 0)
		observer := referenceassembly.NewOperationObserverAt("1.2.3", func() time.Time { return clock })
		run := func(operation, result string) {
			_, end := observer.BeginReferenceOperation(ctx, operation)
			end(result)
		}
		expect := func(step string, want map[string]float64) {
			t.Helper()
			points, err := capture.MetricPoints(ctx)
			if err != nil {
				t.Fatal(err)
			}
			got := map[string]float64{}
			for _, point := range points {
				if !strings.HasSuffix(point.Name, ".last_success.age") {
					continue
				}
				if len(point.Attributes) != 0 || !point.IsFloat {
					t.Fatal("unsafe gauge shape", point)
				}
				got[point.Name] = point.FloatValue
			}
			if !maps.Equal(got, want) {
				t.Fatalf("%s: ages = %v, want %v", step, got, want)
			}
		}
		collection, scan := telemetry.ReferencePackCollectionAgeMetricName, telemetry.ReferencePackIntegrityScanAgeMetricName

		run("reference_pack.collection", "failed")
		run("reference_pack.integrity_scan", "canceled")
		run("reference_pack.lookup", "success")
		expect("before any maintenance success", map[string]float64{})

		run("reference_pack.collection", "success")
		clock = clock.Add(90 * time.Second)
		run("reference_pack.collection", "failed")
		run("reference_pack.collection", "timeout")
		expect("aging through failures", map[string]float64{collection: 90})

		run("reference_pack.integrity_scan", "success")
		clock = clock.Add(30 * time.Second)
		expect("each operation has its own age", map[string]float64{collection: 120, scan: 30})

		run("reference_pack.collection", "success")
		expect("reset on success", map[string]float64{collection: 0, scan: 30})
	})

	// A registration that fails is tried again at the next success, and a
	// registered gauge is registered once.
	t.Run("freshness registration is retried", func(t *testing.T) {
		meter := &failingGaugeMeter{failures: 2}
		got := referenceassembly.FreshnessRegistered(meter, 5)
		if want := []bool{false, false, true, true, true}; !slices.Equal(got, want) || meter.calls != 3 {
			t.Fatalf("registered = %v after %d registrations, want %v after 3", got, meter.calls, want)
		}
	})
}
