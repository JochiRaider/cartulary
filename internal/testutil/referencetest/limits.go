package referencetest

import (
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
)

// DefaultLimits returns the Reference Pack limits of an unconfigured
// deployment, for tests of packages that may not import the owner's test
// support. Production code has no default: every runtime and tool takes its
// limits from the deployment configuration.
func DefaultLimits() reference_data.Limits { return testsupport.DefaultLimits() }
