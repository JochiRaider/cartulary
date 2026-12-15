package incidentportabilityassembly

import (
	"time"

	"go.opentelemetry.io/otel/metric"

	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
)

// NewReconciliationObserverAt is NewReconciliationObserver with the clock that
// dates successful sweeps and their age.
func NewReconciliationObserverAt(serviceVersion string, now func() time.Time) incidentbundles.ReconciliationObserver {
	return newReconciliationObserver(serviceVersion, now)
}

// ReconciliationFreshnessRegistered records that many successful sweeps on
// meter and reports, after each, whether the gauge is registered.
func ReconciliationFreshnessRegistered(meter metric.Meter, successes int) []bool {
	f := &reconciliationFreshness{}
	registered := make([]bool, 0, successes)
	for range successes {
		f.succeeded(meter, time.Now)
		f.mu.Lock()
		registered = append(registered, f.registered)
		f.mu.Unlock()
	}
	return registered
}
