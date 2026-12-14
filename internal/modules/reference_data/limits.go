package reference_data

import (
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/platform/archivepolicy"
)

type ArchiveLimits = archivepolicy.Limits

// maxAdministrativeRequestBytes bounds upload metadata before parsing. It is
// fixed independently of the container's streaming byte limit, and each
// administrative JSON body declares the same bound in its contract (Core 01
// REQ-01-715), which api_test.go checks.
var maxAdministrativeRequestBytes = packformat.AdministrativeRequestMaxBytes

// TrustBootstrapMaxBytes bounds the trust bootstrap file that application
// assembly reads for AdmitTrustBootstrap.
func TrustBootstrapMaxBytes() int64 { return int64(packformat.TrustBootstrapMaxBytes) }

// VerificationSecondsCeiling is the greatest verification bound that a
// deployment may configure.
func VerificationSecondsCeiling() int64 { return packformat.VerificationSeconds.Max }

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

// Validate is the one admission rule for runtime limits. Every constructor and
// startup entry point that reads limits calls it, so no path runs under a zero
// or out-of-range bound. Deployment configuration validation enforces the same
// ranges before a runtime exists.
func (l Limits) Validate() error {
	a := l.verificationArchiveLimits()
	if a.ContainerBytes < 1 || a.ExtractedBytes < 1 || !packformat.CompressionRatio.Admits(int64(a.CompressionRatio)) || a.Members < 1 || !packformat.VerificationSeconds.Admits(l.ReferencePacks.MaxVerificationSeconds) {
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
