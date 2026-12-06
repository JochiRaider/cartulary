package reference_data

import (
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/archivepolicy"
)

type ArchiveLimits = archivepolicy.Limits

// maxAdministrativeRequestBytes bounds JSON bodies and upload metadata before
// parsing. It is fixed independently of the container's streaming byte limit.
const maxAdministrativeRequestBytes = 65536

// ReferenceLimits contains Reference Pack-specific extraction ceilings.
type ReferenceLimits struct {
	MaxExtractedBytes      int64
	MaxContainerBytes      int64
	MaxVerificationSeconds int64
}

type Limits struct {
	Archives       archivepolicy.Limits
	ReferencePacks ReferenceLimits
}

func DefaultLimits() Limits {
	limits := packformat.DefaultArchiveLimits()
	return Limits{Archives: ArchiveLimits{DefaultMaxExtractedBytes: limits.ExtractedBytes, MaxCompressionRatio: limits.CompressionRatio, MaxMembers: limits.Members}, ReferencePacks: ReferenceLimits{MaxExtractedBytes: limits.ExtractedBytes, MaxContainerBytes: limits.ContainerBytes, MaxVerificationSeconds: 1800}}
}

// Validate is the one admission rule for runtime limits. Every constructor and
// startup entry point that reads limits calls it, so no path runs under a zero
// or out-of-range bound. Deployment configuration validation enforces the same
// ranges before a runtime exists.
func (l Limits) Validate() error {
	a := l.verificationArchiveLimits()
	if a.ContainerBytes < 1 || a.ExtractedBytes < 1 || a.CompressionRatio < 1 || a.CompressionRatio > 1000 || a.Members < 1 || l.ReferencePacks.MaxVerificationSeconds < 60 || l.ReferencePacks.MaxVerificationSeconds > 86400 {
		return errors.New("reference pack: invalid runtime limits")
	}
	return nil
}

// verificationTimeout bounds one verification, reconciliation or integrity
// operation.
func (l Limits) verificationTimeout() time.Duration {
	return time.Duration(l.ReferencePacks.MaxVerificationSeconds) * time.Second
}

func (l Limits) verificationArchiveLimits() packformat.ArchiveLimits {
	return packformat.ArchiveLimits{ContainerBytes: l.ReferencePacks.MaxContainerBytes, ExtractedBytes: l.ReferencePacks.MaxExtractedBytes, CompressionRatio: l.Archives.MaxCompressionRatio, Members: l.Archives.MaxMembers}
}
