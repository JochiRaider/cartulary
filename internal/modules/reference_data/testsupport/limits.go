package testsupport

import (
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
)

// DefaultLimits returns the Reference Pack limits of an unconfigured
// deployment, for tests outside the owner package. Production code has no
// default: every runtime and tool takes its limits from the deployment
// configuration.
func DefaultLimits() reference_data.Limits {
	limits := packformat.DefaultArchiveLimits()
	return reference_data.Limits{
		Archives:       reference_data.ArchiveLimits{DefaultMaxExtractedBytes: limits.ExtractedBytes, MaxCompressionRatio: limits.CompressionRatio, MaxMembers: limits.Members},
		ReferencePacks: reference_data.ReferenceLimits{MaxExtractedBytes: limits.ExtractedBytes, MaxContainerBytes: limits.ContainerBytes, MaxVerificationSeconds: 1800},
	}
}
