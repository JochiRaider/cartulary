package incidentbundles

import (
	"errors"
	"math"

	"github.com/JochiRaider/cartulary/internal/platform/archivepolicy"
)

// Limits contains the admitted archive ceilings used by incident portability.
// Deployment configuration admits each value as at least 1, and construction
// rejects any other value, so no reader substitutes a default.
type Limits struct {
	Archives        archivepolicy.Limits
	IncidentBundles IncidentBundleLimits
}

type IncidentBundleLimits struct {
	MaxExtractedBytes int64
}

// validate admits the ceilings Incident Bundles reads. Archives'
// DefaultMaxExtractedBytes belongs to other archive owners and is not read here.
func (l Limits) validate() error {
	if l.Archives.MaxMembers < 1 || l.Archives.MaxCompressionRatio < 1 || l.IncidentBundles.MaxExtractedBytes < 1 {
		return errors.New("incident bundle archive limits must be positive")
	}
	return nil
}

// archiveOverheadBytes is the container framing allowed above the extracted
// byte ceiling when an uploaded or published archive is stored: directory
// records, headers and the generated control members.
const archiveOverheadBytes int64 = 64 << 20

// incidentBundleArchiveByteLimit is the stored-archive ceiling for an admitted
// extracted-byte ceiling.
func incidentBundleArchiveByteLimit(maxExtractedBytes int64) int64 {
	if maxExtractedBytes > math.MaxInt64-archiveOverheadBytes {
		return math.MaxInt64
	}
	return maxExtractedBytes + archiveOverheadBytes
}
