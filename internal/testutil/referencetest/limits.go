package referencetest

import (
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
)

// DefaultLimits returns the Reference Pack limits of an unconfigured
// deployment. NewRuntime uses it when a test sets none, and a test that builds
// another collaborator of the same deployment passes it there. The values are
// the owner's: this package forwards them because application wiring and
// process tests may not import the owner's test support. Production code has
// no default: every runtime and tool takes its limits from the deployment
// configuration.
func DefaultLimits() reference_data.Limits { return referencefixture.DefaultLimits() }
