package referenceassembly

import (
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
)

// NewOperationObserverAt is NewOperationObserver with the clock that dates
// maintenance successes and their age.
func NewOperationObserverAt(serviceVersion string, now func() time.Time) reference_data.OperationObserver {
	return newOperationObserver(serviceVersion, now)
}
