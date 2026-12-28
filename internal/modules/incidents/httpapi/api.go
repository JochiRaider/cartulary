package httpapi

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/incidents"
	platformhttpapi "github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// admitBody admits the bound operation's JSON body on the platform (Core 01
// REQ-01-715) and then its members under the operation's own rules.
func admitBody[T any](r *http.Request, admit func(map[string]json.RawMessage) (T, *platformhttpapi.APIError)) (T, *platformhttpapi.APIError) {
	members, apiErr := platformhttpapi.AdmitJSONBody(r)
	if apiErr != nil {
		var zero T
		return zero, apiErr
	}
	return admit(members)
}

func admitIncidentCreateJSON(raw map[string]json.RawMessage) (incidents.IncidentCreateAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitIncidentCreateJSON(raw)
	return admission, mapAdmissionError(admissionErr, invalidIncidentCreate)
}

func admitIncidentPatchJSON(raw map[string]json.RawMessage) (incidents.IncidentPatchAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitIncidentPatchJSON(raw)
	return admission, mapAdmissionError(admissionErr, invalidIncidentPatch)
}

func admitIncidentLifecycleJSON(
	action incidents.LifecycleAction,
	raw map[string]json.RawMessage,
) (incidents.IncidentLifecycleAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitIncidentLifecycleJSON(action, raw)
	return admission, mapAdmissionError(admissionErr, invalidIncidentLifecycleRequest)
}

func admitMembershipCreateJSON(raw map[string]json.RawMessage) (incidents.MembershipCreateAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitMembershipCreateJSON(raw)
	return admission, membershipAdmissionError(admissionErr)
}

func admitMembershipPatchJSON(raw map[string]json.RawMessage) (incidents.MembershipPatchAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitMembershipPatchJSON(raw)
	return admission, membershipAdmissionError(admissionErr)
}

func admitMembershipDeleteJSON(raw map[string]json.RawMessage) (incidents.MembershipDeleteAdmission, *platformhttpapi.APIError) {
	admission, admissionErr := incidents.AdmitMembershipDeleteJSON(raw)
	return admission, membershipAdmissionError(admissionErr)
}

// membershipAdmissionError answers a membership admission failure. Incident
// admission reports one token vocabulary for four error codes, so the reason
// arrives as a token. The error registry lists each membership token. A token
// it lacks is a defect, and the zero Reason then makes the answer the internal
// error.
func membershipAdmissionError(admissionErr *incidents.AdmissionError) *platformhttpapi.APIError {
	if admissionErr == nil {
		return nil
	}
	field, _ := admissionErr.Field()
	reason, _ := mutationreason.Lookup(admissionErr.ReasonCode())
	return platformhttpapi.InvalidMutationPayload(field, reason)
}

func mapAdmissionError(
	admissionErr *incidents.AdmissionError,
	invalid func(string, string) *platformhttpapi.APIError,
) *platformhttpapi.APIError {
	if admissionErr == nil {
		return nil
	}
	field, _ := admissionErr.Field()
	return invalid(field, admissionErr.ReasonCode())
}

func invalidIncidentCreate(field string, reasonCode string) *platformhttpapi.APIError {
	details := map[string]any{}
	if field != "" {
		details["field"] = field
	}
	if reasonCode != "" {
		details["reason_code"] = reasonCode
	}
	return &platformhttpapi.APIError{
		Status: http.StatusBadRequest, Code: "invalid_incident_create",
		Message: "invalid incident create request", Details: details,
	}
}

func invalidIncidentPatch(field string, reasonCode string) *platformhttpapi.APIError {
	details := map[string]any{}
	if field != "" {
		details["field"] = field
	}
	if reasonCode != "" {
		details["reason_code"] = reasonCode
	}
	return &platformhttpapi.APIError{
		Status: http.StatusBadRequest, Code: "invalid_incident_patch",
		Message: "invalid incident patch request", Details: details,
	}
}

func invalidIncidentLifecycleRequest(field string, reasonCode string) *platformhttpapi.APIError {
	details := map[string]any{}
	if field != "" {
		details["field"] = field
	}
	if reasonCode != "" {
		details["reason_code"] = reasonCode
	}
	return &platformhttpapi.APIError{
		Status: http.StatusBadRequest, Code: "invalid_incident_lifecycle_request",
		Message: "invalid incident lifecycle request", Details: details,
	}
}

func invalidPaginationRequest(reasonCode string) *platformhttpapi.APIError {
	return &platformhttpapi.APIError{
		Status: http.StatusBadRequest, Code: "invalid_pagination_request",
		Message: "invalid pagination request", Details: map[string]any{"reason_code": reasonCode},
	}
}

func invalidListQuery(reasonCode string) *platformhttpapi.APIError {
	return &platformhttpapi.APIError{
		Status: http.StatusBadRequest, Code: "invalid_list_query",
		Message: "invalid list query", Details: map[string]any{"reason_code": reasonCode},
	}
}

func userNotFoundError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusNotFound, Code: "user_not_found", Details: map[string]any{}}
}

func incidentKeyConflictError(conflict *incidents.IncidentKeyConflictError) *platformhttpapi.APIError {
	return &platformhttpapi.APIError{
		Status: http.StatusConflict, Code: "incident_key_conflict",
		Details: map[string]any{"field": "incident_key", "incident_key_canonical": conflict.IncidentKeyCanonical()},
	}
}

func incidentVersionConflictError(conflict *incidents.IncidentVersionConflictError) *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "incident_version_conflict", Details: conflict.Details()}
}

func incidentClosedError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{
		Status: http.StatusConflict, Code: "incident_closed", Message: "incident closed", Details: map[string]any{},
	}
}

func incidentIllegalTransitionError(action incidents.LifecycleAction) *platformhttpapi.APIError {
	// REQ-01-231: a rejected action leaves the incident where it is, so the
	// requested result equals the persisted state.
	var reasonCode, status string
	switch action {
	case incidents.LifecycleActionClose:
		reasonCode, status = "incident_already_closed", "closed"
	case incidents.LifecycleActionReopen:
		reasonCode, status = "incident_not_closed", "active"
	default:
		return internalAPIError(errors.New("incidents http: invalid lifecycle action"))
	}
	return &platformhttpapi.APIError{
		Status: http.StatusConflict, Code: "illegal_transition", Message: "illegal transition",
		Details: map[string]any{"reason_code": reasonCode, "from_status": status, "to_status": status, "violated_guards": []string{}},
	}
}

func membershipNotFoundError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusNotFound, Code: "membership_not_found", Details: map[string]any{}}
}

func membershipExistsUsePatchError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "membership_exists_use_patch", Details: map[string]any{}}
}

func membershipVersionConflictError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "membership_version_conflict", Details: map[string]any{}}
}

func lastIncidentAdminError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "last_incident_admin", Details: map[string]any{}}
}

func userInactiveError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "user_inactive", Details: map[string]any{}}
}

func authorizationDeniedError(requiredRole string) *platformhttpapi.APIError {
	details := map[string]any{}
	if requiredRole != "" {
		details["required_role"] = requiredRole
	}
	return &platformhttpapi.APIError{
		Status: http.StatusForbidden, Code: "authorization_denied",
		Message: "authorization denied", Details: details,
	}
}
