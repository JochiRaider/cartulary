package assessments

import assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"

// AssessmentsViewSchemaID is the public identity of the Assessments view.
const AssessmentsViewSchemaID = assessmentpolicy.ViewSchemaID

type CreateValidationError struct {
	Field      string
	ReasonCode string
}

func (e *CreateValidationError) Error() string {
	return "assessments: invalid create request"
}
