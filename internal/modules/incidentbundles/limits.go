package incidentbundles

import (
	"errors"
	"fmt"
	"math"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
)

// Limits contains the admitted archive ceilings used by incident portability.
// Deployment configuration admits each value as at least 1, and construction
// rejects any other value, so no reader substitutes a default.
type Limits struct {
	Archives        ArchiveLimits
	IncidentBundles IncidentBundleLimits
}

// ArchiveLimits are the deployment-wide archive ceilings incident portability
// reads; the extracted-byte ceiling is Incident Bundles' own.
type ArchiveLimits struct {
	MaxCompressionRatio int64
	MaxMembers          int64
}

type IncidentBundleLimits struct {
	MaxExtractedBytes int64
}

// validate admits the ceilings. An extracted-byte ceiling whose stored-archive
// ceiling would overflow is refused, so the start fails with the reason
// instead of every upload and export failing.
func (l Limits) validate() error {
	if l.Archives.MaxMembers < 1 || l.Archives.MaxCompressionRatio < 1 || l.IncidentBundles.MaxExtractedBytes < 1 {
		return errors.New("incident bundle archive limits must be positive")
	}
	if l.IncidentBundles.MaxExtractedBytes > math.MaxInt64-archiveOverheadBytes {
		return fmt.Errorf("incident bundle extracted-byte limit %d leaves no room for the %d bytes of archive overhead", l.IncidentBundles.MaxExtractedBytes, archiveOverheadBytes)
	}
	if l.Archives.MaxMembers > (math.MaxInt64-l.IncidentBundles.MaxExtractedBytes-incidentportability.MaxControlMemberBytes-1)/tarMemberFramingBytes {
		return fmt.Errorf("incident bundle limits of %d members and %d extracted bytes overflow the TAR framing bound", l.Archives.MaxMembers, l.IncidentBundles.MaxExtractedBytes)
	}
	return nil
}

// tarMemberFramingBytes is the TAR framing allowed per member: its header and
// any PAX header.
const tarMemberFramingBytes int64 = 1024

// archiveOverheadBytes is the container framing allowed above the extracted
// byte ceiling when an uploaded or published archive is stored: directory
// records, headers and the generated control members.
const archiveOverheadBytes int64 = 64 << 20

// storedArchiveBytes is the stored-archive ceiling: the extracted-byte ceiling
// and the overhead, which validate keeps within int64.
func (l Limits) storedArchiveBytes() int64 {
	return l.IncidentBundles.MaxExtractedBytes + archiveOverheadBytes
}
