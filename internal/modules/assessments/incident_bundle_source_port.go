package assessments

import (
	"errors"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/providers/incidentbundle"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles/sourceport"
)

// MergedSubjectReader is the Assessments-owned port over entity merge state:
// which of the given records of an incident are a Host or an Identity in state
// merged. The entity owner answers it; Assessments never reads entity tables.
type MergedSubjectReader = incidentbundle.MergedSubjectReader

// NewIncidentBundleSourcePort builds the Assessments Incident Bundle source
// port. Apply admits each imported assessment's envelope and subject through
// scopes and refuses a subject that merged reports as a merged entity.
func NewIncidentBundleSourcePort(scopes RecordScopeReader, merged MergedSubjectReader) (sourceport.Port, error) {
	if isNilDependency(scopes) {
		return nil, errors.New("construct assessment incident bundle source port: record-scope reader is required")
	}
	if isNilDependency(merged) {
		return nil, errors.New("construct assessment incident bundle source port: merged-subject reader is required")
	}
	return incidentbundle.NewSourcePort(scopes, merged), nil
}
