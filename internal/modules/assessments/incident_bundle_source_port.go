package assessments

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/providers/incidentbundle"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
)

// NewIncidentBundleSourcePort builds the Assessments Incident Bundle source
// port. Apply admits each imported assessment's envelope and subject through
// scopes.
func NewIncidentBundleSourcePort(scopes RecordScopeReader) (sourceport.Port, error) {
	if isNilDependency(scopes) {
		return nil, errors.New("construct assessment incident bundle source port: record-scope reader is required")
	}
	return incidentbundle.NewSourcePort(scopes), nil
}
