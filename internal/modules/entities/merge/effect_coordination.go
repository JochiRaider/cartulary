package merge

import "errors"

func classifyAssessmentRepointError(err error) error {
	var protectedSetChanged *AssessmentProtectedSetChangedError
	if errors.As(err, &protectedSetChanged) {
		return &MergePreconditionError{
			ReasonCode: "protected_set_changed",
			Details: map[string]any{
				"record_id": protectedSetChanged.RecordID.String(),
			},
		}
	}
	return err
}
