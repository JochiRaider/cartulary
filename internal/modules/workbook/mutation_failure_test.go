package workbook

import (
	"net/http"
	"reflect"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func TestInvalidPayloadFailureDetailMapping_Unit(t *testing.T) {
	tests := []struct {
		name        string
		failure     *MutationFailure
		wantDetails map[string]any
	}{
		{
			name:    "plain",
			failure: InvalidPayloadFailure("view_schema_id", mutationreason.UnknownViewSchema),
			wantDetails: map[string]any{
				"field": "view_schema_id", "reason_code": "unknown_view_schema",
			},
		},
		{
			name: "collection context without counts",
			failure: InvalidPayloadCollectionFailure(
				"decision.support_refs.actions", mutationreason.EmptyCollectionActions, "decision.support_refs",
			),
			wantDetails: map[string]any{
				"field": "decision.support_refs.actions", "reason_code": "empty_collection_actions",
				"field_key": "decision.support_refs",
			},
		},
		{
			name:    "patch count limit",
			failure: InvalidPayloadLimitFailure("changes", mutationreason.ChangeCountExceeded, 33, 32, ""),
			wantDetails: map[string]any{
				"field": "changes", "reason_code": "change_count_exceeded",
				"requested_count": 33, "max_count": 32,
			},
		},
		{
			name: "collection count limit",
			failure: InvalidPayloadLimitFailure(
				"decision.support_refs.actions", mutationreason.CollectionActionCountExceeded, 65, 64, "decision.support_refs",
			),
			wantDetails: map[string]any{
				"field": "decision.support_refs.actions", "reason_code": "collection_action_count_exceeded",
				"field_key": "decision.support_refs", "requested_count": 65, "max_count": 64,
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			apiError := mutationFailureAPIError(test.failure)
			if apiError.Status != 400 || apiError.Code != "invalid_mutation_payload" ||
				apiError.Message != "invalid mutation payload" {
				t.Fatalf("public mapping = %#v", apiError)
			}
			if !reflect.DeepEqual(apiError.Details, test.wantDetails) {
				t.Fatalf("details = %#v, want %#v", apiError.Details, test.wantDetails)
			}
		})
	}
}

// TestDirectMutationResponsesMatchTheClassifier_Unit: routes that classify a
// failure themselves build exactly the response the mutation-failure
// classifier builds for the same failure.
func TestDirectMutationResponsesMatchTheClassifier_Unit(t *testing.T) {
	if got, want := recordDeletedAPIError(), mutationFailureAPIError(RecordDeletedFailure()); !reflect.DeepEqual(got, want) {
		t.Fatalf("record deleted = %#v, classifier %#v", got, want)
	}
	if got, want := unsupportedLifecycleActionAPIError("superseded"), mutationFailureAPIError(UnsupportedLifecycleActionFailure("superseded")); !reflect.DeepEqual(got, want) {
		t.Fatalf("unsupported lifecycle action = %#v, classifier %#v", got, want)
	}
}

// TestChangeSetLimitFailureResponse_Unit: the Core 02 REQ-02-277 refusal of a
// batch answers 409 reversible_change_set_limit_exceeded with no details.
func TestChangeSetLimitFailureResponse_Unit(t *testing.T) {
	want := &httpapi.APIError{
		Status: http.StatusConflict, Code: "reversible_change_set_limit_exceeded",
		Message: "reversible change set limit exceeded", Details: map[string]any{},
	}
	if got := mutationFailureAPIError(ChangeSetLimitFailure()); !reflect.DeepEqual(got, want) {
		t.Fatalf("change-set limit = %#v, want %#v", got, want)
	}
}
