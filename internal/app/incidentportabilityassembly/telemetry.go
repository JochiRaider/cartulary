package incidentportabilityassembly

import (
	"context"
	"slices"
	"sync"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/trace"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/platform/telemetry"
)

// reconciliationOperation is the operation and span name of one Incident
// Bundles reconciliation sweep (OpenTelemetry NLSpec OTEL-REQ-060).
const reconciliationOperation = "incident_bundles.reconciliation"

// reconciliationObserver reports each sweep with one span, one duration point
// and the freshness gauge. Like its tracer, the duration histogram is resolved
// from the current global provider for each sweep; when the instrument cannot
// be created, only the span is emitted.
type reconciliationObserver struct {
	serviceVersion string
	now            func() time.Time
	freshness      *reconciliationFreshness
}

// NewReconciliationObserver binds the Incident Bundles reconciliation port to
// the process's telemetry.
func NewReconciliationObserver(serviceVersion string) incidentbundles.ReconciliationObserver {
	return newReconciliationObserver(serviceVersion, time.Now)
}

func newReconciliationObserver(serviceVersion string, now func() time.Time) reconciliationObserver {
	return reconciliationObserver{serviceVersion: serviceVersion, now: now, freshness: &reconciliationFreshness{}}
}

func (o reconciliationObserver) BeginReconciliation(ctx context.Context) (context.Context, func(incidentbundles.ReconciliationResult)) {
	start := time.Now()
	ctx, span := telemetry.Tracer(telemetry.ScopeIncidentBundles, o.serviceVersion).Start(ctx, reconciliationOperation,
		trace.WithSpanKind(trace.SpanKindInternal), trace.WithAttributes(telemetry.SafeAttributes(attribute.String("cartulary.operation", reconciliationOperation))...))
	meter := telemetry.Meter(telemetry.ScopeIncidentBundles, o.serviceVersion)
	duration, instrumentErr := meter.Float64Histogram(telemetry.IncidentBundlesOperationDurationMetricName, metric.WithUnit("s"),
		metric.WithDescription("Incident Bundles storage reconciliation sweep duration by closed outcome."))
	var once sync.Once
	return ctx, func(result incidentbundles.ReconciliationResult) {
		once.Do(func() {
			if !slices.Contains(incidentbundles.ReconciliationResults(), result) {
				result = incidentbundles.ReconciliationFailed
			}
			attrs := telemetry.SafeAttributes(attribute.String("cartulary.operation", reconciliationOperation), attribute.String("cartulary.result", string(result)))
			span.SetAttributes(attrs...)
			if result != incidentbundles.ReconciliationSucceeded && result != incidentbundles.ReconciliationCanceled {
				span.SetStatus(codes.Error, "")
			}
			span.End()
			if instrumentErr == nil {
				duration.Record(ctx, time.Since(start).Seconds(), metric.WithAttributes(attrs...))
			}
			if result == incidentbundles.ReconciliationSucceeded {
				o.freshness.succeeded(meter, o.now)
			}
		})
	}
}

// reconciliationFreshness is the last successful sweep. Its gauge is
// registered at the first success, so it is absent until then; after that it
// ages through failed sweeps and resets at the next success. Observing it
// reads only this value. A gauge that cannot be registered is not emitted and
// changes nothing else; the next success tries again.
type reconciliationFreshness struct {
	mu         sync.Mutex
	last       time.Time
	registered bool
}

func (f *reconciliationFreshness) succeeded(meter metric.Meter, now func() time.Time) {
	f.mu.Lock()
	f.last = now()
	// The claim keeps two concurrent successes from registering twice.
	register := !f.registered
	f.registered = true
	f.mu.Unlock()
	if !register {
		return
	}
	_, err := meter.Float64ObservableGauge(telemetry.IncidentBundlesReconciliationAgeMetricName, metric.WithUnit("s"),
		metric.WithDescription("Elapsed seconds since the last successful Incident Bundles reconciliation sweep."),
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
