package referencetest

import (
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
)

// NewRuntime builds Reference Data through reference_data.NewRuntime, the one
// construction path the server uses, so another owner's test reads and seeds
// the composition production serves. The test supplies Postgres and Storage.
// Zero fields take fixture defaults: this package's Lifetime and
// DefaultLimits, the wall clock, and a finalizer that fails the test on an
// indeterminate commit.
func NewRuntime(t testing.TB, options reference_data.RuntimeOptions) *reference_data.Runtime {
	t.Helper()
	if options.Lifetime == nil {
		options.Lifetime = Lifetime(t)
	}
	if options.Finalizer == nil {
		finalizer, err := extensionassembly.NewReferencePackMutationFinalizer(func(err error) { t.Errorf("indeterminate Reference Pack commit: %v", err) })
		if err != nil {
			t.Fatal(err)
		}
		options.Finalizer = finalizer
	}
	if options.Limits == (reference_data.Limits{}) {
		options.Limits = DefaultLimits()
	}
	if options.Now == nil {
		options.Now = func() time.Time { return time.Now().UTC() }
	}
	runtime, err := reference_data.NewRuntime(options)
	if err != nil {
		t.Fatal(err)
	}
	return runtime
}
