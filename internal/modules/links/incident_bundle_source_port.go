package links

import (
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/sourcestate"
)

// NewIncidentBundleSourcePort returns the port that exports and imports the
// Links tables in incident bundles.
func NewIncidentBundleSourcePort() (sourceport.Port, error) {
	return sourcestate.NewSourcePort()
}
