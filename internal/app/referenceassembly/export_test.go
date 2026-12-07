package referenceassembly

import (
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"go.opentelemetry.io/otel/metric"
)

// FreshnessRegistered records that many successes of one maintenance
// operation on meter and reports, after each, whether its gauge is registered.
func FreshnessRegistered(meter metric.Meter, successes int) []bool {
	f := &maintenanceFreshness{metric: "cartulary.test.last_success.age"}
	registered := make([]bool, 0, successes)
	for range successes {
		f.succeeded(meter, time.Now)
		f.mu.Lock()
		registered = append(registered, f.registered)
		f.mu.Unlock()
	}
	return registered
}

// NewOperationObserverAt is NewOperationObserver with the clock that dates
// maintenance successes and their age.
func NewOperationObserverAt(serviceVersion string, now func() time.Time) reference_data.OperationObserver {
	return newOperationObserver(serviceVersion, now)
}
