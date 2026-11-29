package appsupport

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/jobassembly"
	"github.com/JochiRaider/cartulary/internal/modules/extensions"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
)

// RecognizedJobDefinitions uses the production composition and typed
// package registry for service-backed owner tests.
func RecognizedJobDefinitions(t testing.TB) []jobs.Definition {
	t.Helper()
	coordinator, err := extensions.NewGeneratedCoordinator()
	if err != nil {
		t.Fatal(err)
	}
	definitions, err := jobassembly.RecognizedDefinitions(coordinator.JobKindContracts(), coordinator.WorkerRuntimeContracts())
	if err != nil {
		t.Fatal(err)
	}
	return definitions
}
