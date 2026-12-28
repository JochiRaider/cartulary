package assessments

import (
	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	assessmentpolicy "github.com/JochiRaider/cartulary/internal/modules/assessments/internal/policy"
)

// AssessmentsViewSchemaID is the public identity of the Assessments view.
const AssessmentsViewSchemaID = assessmentpolicy.ViewSchemaID

type CreateValidationError struct {
	Field      string
	ReasonCode mutationreason.Reason
}

func (e *CreateValidationError) Error() string {
	return "assessments: invalid create request"
}
