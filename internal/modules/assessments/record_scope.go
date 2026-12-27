package assessments

import "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/recordscope"

// RecordScope is the incident and record type of one current record envelope.
type RecordScope = recordscope.Scope

// RecordScopeReader is the Assessments-owned port over current record
// envelopes. Rollback and Incident Bundle apply ask it where an assessment's
// envelope and subject are; each decides eligibility from the answer.
type RecordScopeReader = recordscope.Reader
