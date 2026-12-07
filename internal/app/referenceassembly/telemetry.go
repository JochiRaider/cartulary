package referenceassembly

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"
)

// operationObserver validates every token against the module's closed
// vocabularies. Like its tracer, its duration histogram is resolved from the
// current global provider for each operation; when the instrument cannot be
// created, only the span is emitted.
//
// The two maintenance operations also feed a freshness gauge each: the time
// since that operation last succeeded in this process.
type operationObserver struct {
	serviceVersion string
	operations     []string
	results        []string
	now            func() time.Time
	freshness      map[string]*maintenanceFreshness
}

func NewOperationObserver(serviceVersion string) reference_data.OperationObserver {
	return newOperationObserver(serviceVersion, time.Now)
}

func newOperationObserver(serviceVersion string, now func() time.Time) operationObserver {
	return operationObserver{
		serviceVersion: serviceVersion, operations: reference_data.ReferenceOperationNames(), results: reference_data.ReferenceOperationResults(), now: now,
		freshness: map[string]*maintenanceFreshness{
			reference_data.CollectionOperation:    {metric: telemetry.ReferencePackCollectionAgeMetricName, description: "Elapsed seconds since the last successful Reference Pack collection sweep."},
			reference_data.IntegrityScanOperation: {metric: telemetry.ReferencePackIntegrityScanAgeMetricName, description: "Elapsed seconds since the last successful Reference Pack integrity-scan pass."},
		},
	}
}

func (o operationObserver) BeginReferenceOperation(ctx context.Context, operation string) (context.Context, func(string)) {
	if !slices.Contains(o.operations, operation) {
		return ctx, func(string) {}
	}
	start := time.Now()
	ctx, span := telemetry.Tracer(telemetry.ScopeReferencePack, o.serviceVersion).Start(ctx, operation, trace.WithSpanKind(trace.SpanKindInternal), trace.WithAttributes(telemetry.SafeAttributes(attribute.String("cartulary.operation", operation))...))
	meter := telemetry.Meter(telemetry.ScopeReferencePack, o.serviceVersion)
	duration, instrumentErr := meter.Float64Histogram(telemetry.ReferencePackOperationDurationMetricName, metric.WithUnit("s"), metric.WithDescription("Reference Pack owner operation duration."))
	var once sync.Once
	return ctx, func(result string) {
		once.Do(func() {
			if !slices.Contains(o.results, result) {
				result = "failed"
			}
			attrs := telemetry.SafeAttributes(attribute.String("cartulary.operation", operation), attribute.String("cartulary.result", result))
			span.SetAttributes(attrs...)
			if result != "success" && result != "canceled" {
				span.SetStatus(codes.Error, "")
			}
			span.End()
			if instrumentErr == nil {
				duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attrs...))
			}
			if freshness := o.freshness[operation]; freshness != nil && result == "success" {
				freshness.succeeded(meter, o.now)
			}
		})
	}
}

// maintenanceFreshness is the last success of one maintenance operation. Its
// gauge is registered at the first success, so it is absent until then; after
// that it ages through failed runs and resets at the next success. Observing
// it reads only this value. A gauge that cannot be registered is not emitted
// and changes nothing else; the next success tries again.
type maintenanceFreshness struct {
	metric      string
	description string

	mu         sync.Mutex
	last       time.Time
	registered bool
}

func (f *maintenanceFreshness) succeeded(meter metric.Meter, now func() time.Time) {
	f.mu.Lock()
	f.last = now()
	// The claim keeps two concurrent successes from registering twice.
	register := !f.registered
	f.registered = true
	f.mu.Unlock()
	if !register {
		return
	}
	_, err := meter.Float64ObservableGauge(f.metric, metric.WithUnit("s"), metric.WithDescription(f.description),
		metric.WithFloat64Callback(func(_ context.Context, observer metric.Float64Observer) error {
			f.mu.Lock()
			last := f.last
			f.mu.Unlock()
			observer.Observe(max(now().Sub(last).Seconds(), 0))
			return nil
		}))
	if err != nil {
		f.mu.Lock()
		f.registered = false
		f.mu.Unlock()
	}
}
