package auth

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/gen/stringcontracts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

type userCreateDefaults struct {
	MFARequired       bool
	IsDeploymentAdmin bool
}

type userCreateRequest struct {
	ClientTxnID       string
	AuthKind          string
	Email             string
	DisplayName       string
	InitialPassword   string
	MFARequired       bool
	IsDeploymentAdmin bool
}

type userPatchRequest struct {
	BaseUserVersion   int64
	Email             *string
	DisplayName       *string
	IsActive          *bool
	MFARequired       *bool
	IsDeploymentAdmin *bool
}

type accountProfilePatchRequest struct {
	BaseUserVersion int64
	ClientTxnID     string
	DisplayName     string
}

type accountPreferencesPutRequest struct {
	BasePreferencesVersion int64
	ClientTxnID            string
	DensityMode            *string
}

type adminPasswordResetRequest struct {
	BaseUserVersion int64
	ClientTxnID     string
	NewPassword     string
	Reason          *string
}

type adminTOTPResetRequest struct {
	BaseUserVersion int64
	ClientTxnID     string
	Reason          *string
}

type adminRevokeAllRequest struct {
	ClientTxnID string
	Reason      *string
}

func applyUserCreateDefaults(mfaRequired *bool, isDeploymentAdmin *bool) userCreateDefaults {
	defaults := userCreateDefaults{
		MFARequired:       true,
		IsDeploymentAdmin: false,
	}
	if mfaRequired != nil {
		defaults.MFARequired = *mfaRequired
	}
	if isDeploymentAdmin != nil {
		defaults.IsDeploymentAdmin = *isDeploymentAdmin
	}
	return defaults
}

func buildSafeUserResource(user authn.UserRecord, bindings []authn.EnterpriseAuthBindingSummary) map[string]any {
	return authn.SafeUserResponseWithEnterpriseBindings(user, bindings)
}

func buildAccountProfileResource(user authn.UserRecord) map[string]any {
	return map[string]any{
		"user_id":      user.ID,
		"email":        user.Email,
		"display_name": user.DisplayName,
		"user_version": user.UserVersion,
		"created_at":   user.CreatedAt,
		"updated_at":   user.UpdatedAt,
	}
}

func buildAccountPreferencesResource(record authn.AccountPreferencesRecord) map[string]any {
	return map[string]any{
		"user_id":             record.UserID,
		"density_mode":        record.DensityMode,
		"preferences_version": record.PreferencesVersion,
		"created_at":          record.CreatedAt,
		"updated_at":          record.UpdatedAt,
	}
}

func decodeUserCreateRequest(raw map[string]json.RawMessage) (userCreateRequest, *httpapi.APIError) {

	allowed := map[string]struct{}{
		"client_txn_id":       {},
		"auth_kind":           {},
		"email":               {},
		"display_name":        {},
		"initial_password":    {},
		"mfa_required":        {},
		"is_deployment_admin": {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return userCreateRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	request := userCreateRequest{}
	if value, ok := raw["client_txn_id"]; !ok {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}

	if value, ok := raw["auth_kind"]; !ok {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("auth_kind", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.AuthKind); err != nil || request.AuthKind != "local" {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("auth_kind", mutationreason.InvalidAuthKind)
	}

	if value, ok := raw["email"]; !ok {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("email", mutationreason.MissingRequiredField)
	} else {
		var email string
		if err := json.Unmarshal(value, &email); err != nil {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("email", mutationreason.FieldNotNullable)
		}
		normalized, _, ok := authn.NormalizeEmailAddress(email)
		if !ok {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("email", mutationreason.InvalidEmail)
		}
		request.Email = normalized
	}

	if value, ok := raw["display_name"]; !ok {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("display_name", mutationreason.MissingRequiredField)
	} else {
		var displayName string
		if err := json.Unmarshal(value, &displayName); err != nil {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("display_name", mutationreason.FieldNotNullable)
		}
		normalized, ok := fieldnorm.RequiredText(stringcontracts.DisplayNameLineV1, displayName)
		if !ok {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("display_name", mutationreason.InvalidDisplayName)
		}
		request.DisplayName = normalized
	}

	if value, ok := raw["initial_password"]; !ok {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("initial_password", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.InitialPassword); err != nil {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("initial_password", mutationreason.FieldNotNullable)
	}
	if _, err := authn.ValidatePasswordProvision(request.InitialPassword); err != nil {
		return userCreateRequest{}, httpapi.InvalidMutationPayload("initial_password", mutationreason.InvalidPassword)
	}

	var requestedMFARequired *bool
	if value, ok := raw["mfa_required"]; ok {
		var flag bool
		if string(value) == "null" {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("mfa_required", mutationreason.FieldNotNullable)
		}
		if err := json.Unmarshal(value, &flag); err != nil {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("mfa_required", mutationreason.FieldNotNullable)
		}
		requestedMFARequired = &flag
	}

	var requestedIsDeploymentAdmin *bool
	if value, ok := raw["is_deployment_admin"]; ok {
		var flag bool
		if string(value) == "null" {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("is_deployment_admin", mutationreason.FieldNotNullable)
		}
		if err := json.Unmarshal(value, &flag); err != nil {
			return userCreateRequest{}, httpapi.InvalidMutationPayload("is_deployment_admin", mutationreason.FieldNotNullable)
		}
		requestedIsDeploymentAdmin = &flag
	}

	defaults := applyUserCreateDefaults(requestedMFARequired, requestedIsDeploymentAdmin)
	request.MFARequired = defaults.MFARequired
	request.IsDeploymentAdmin = defaults.IsDeploymentAdmin
	return request, nil
}

func decodeUserPatchRequest(raw map[string]json.RawMessage) (userPatchRequest, *httpapi.APIError) {

	allowed := map[string]struct{}{
		"base_user_version":   {},
		"email":               {},
		"display_name":        {},
		"is_active":           {},
		"mfa_required":        {},
		"is_deployment_admin": {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return userPatchRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request userPatchRequest
	if value, ok := raw["base_user_version"]; !ok {
		return userPatchRequest{}, httpapi.InvalidMutationPayload("base_user_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseUserVersion); err != nil || request.BaseUserVersion < 1 {
		return userPatchRequest{}, httpapi.InvalidMutationPayload("base_user_version", mutationreason.InvalidBaseUserVersion)
	}

	if value, ok := raw["email"]; ok {
		var email string
		if err := json.Unmarshal(value, &email); err != nil {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("email", mutationreason.FieldNotNullable)
		}
		normalized, _, ok := authn.NormalizeEmailAddress(email)
		if !ok {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("email", mutationreason.InvalidEmail)
		}
		request.Email = &normalized
	}
	if value, ok := raw["display_name"]; ok {
		var displayName string
		if err := json.Unmarshal(value, &displayName); err != nil {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("display_name", mutationreason.FieldNotNullable)
		}
		normalized, ok := fieldnorm.RequiredText(stringcontracts.DisplayNameLineV1, displayName)
		if !ok {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("display_name", mutationreason.InvalidDisplayName)
		}
		request.DisplayName = &normalized
	}
	if value, ok := raw["is_active"]; ok {
		var flag bool
		if string(value) == "null" {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("is_active", mutationreason.FieldNotNullable)
		}
		if err := json.Unmarshal(value, &flag); err != nil {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("is_active", mutationreason.FieldNotNullable)
		}
		request.IsActive = &flag
	}
	if value, ok := raw["mfa_required"]; ok {
		var flag bool
		if string(value) == "null" {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("mfa_required", mutationreason.FieldNotNullable)
		}
		if err := json.Unmarshal(value, &flag); err != nil {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("mfa_required", mutationreason.FieldNotNullable)
		}
		request.MFARequired = &flag
	}
	if value, ok := raw["is_deployment_admin"]; ok {
		var flag bool
		if string(value) == "null" {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("is_deployment_admin", mutationreason.FieldNotNullable)
		}
		if err := json.Unmarshal(value, &flag); err != nil {
			return userPatchRequest{}, httpapi.InvalidMutationPayload("is_deployment_admin", mutationreason.FieldNotNullable)
		}
		request.IsDeploymentAdmin = &flag
	}
	return request, nil
}

func decodeAccountProfilePatchRequest(raw map[string]json.RawMessage) (accountProfilePatchRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_user_version": {},
		"client_txn_id":     {},
		"display_name":      {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return accountProfilePatchRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}
	var request accountProfilePatchRequest
	if value, ok := raw["base_user_version"]; !ok {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseUserVersion); err != nil || request.BaseUserVersion < 1 {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.InvalidBaseUserVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, ok := raw["display_name"]; !ok {
		return request, httpapi.InvalidMutationPayload("display_name", mutationreason.MissingRequiredField)
	} else {
		var displayName string
		if err := json.Unmarshal(value, &displayName); err != nil {
			return request, httpapi.InvalidMutationPayload("display_name", mutationreason.FieldNotNullable)
		}
		normalized, ok := fieldnorm.RequiredText(stringcontracts.DisplayNameLineV1, displayName)
		if !ok {
			return request, httpapi.InvalidMutationPayload("display_name", mutationreason.InvalidDisplayName)
		}
		request.DisplayName = normalized
	}
	return request, nil
}

func decodeAccountPreferencesPutRequest(raw map[string]json.RawMessage) (accountPreferencesPutRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_preferences_version": {},
		"client_txn_id":            {},
		"density_mode":             {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return accountPreferencesPutRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}
	var request accountPreferencesPutRequest
	if value, ok := raw["base_preferences_version"]; !ok {
		return request, httpapi.InvalidMutationPayload("base_preferences_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BasePreferencesVersion); err != nil || request.BasePreferencesVersion < 1 {
		return request, httpapi.InvalidMutationPayload("base_preferences_version", mutationreason.InvalidBasePreferencesVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	value, ok := raw["density_mode"]
	if !ok {
		return request, httpapi.InvalidMutationPayload("density_mode", mutationreason.MissingRequiredField)
	}
	if string(value) == "null" {
		request.DensityMode = nil
		return request, nil
	}
	var densityMode string
	if err := json.Unmarshal(value, &densityMode); err != nil {
		return request, httpapi.InvalidMutationPayload("density_mode", mutationreason.InvalidValue)
	}
	switch densityMode {
	case "compact", "default", "comfortable":
		request.DensityMode = &densityMode
		return request, nil
	default:
		return request, httpapi.InvalidMutationPayload("density_mode", mutationreason.InvalidValue)
	}
}

func decodeAdminPasswordResetRequest(raw map[string]json.RawMessage) (adminPasswordResetRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_user_version": {},
		"client_txn_id":     {},
		"new_password":      {},
		"reason":            {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return adminPasswordResetRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request adminPasswordResetRequest
	if value, ok := raw["base_user_version"]; !ok {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseUserVersion); err != nil || request.BaseUserVersion < 1 {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.InvalidBaseUserVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	if value, ok := raw["new_password"]; !ok {
		return request, httpapi.InvalidMutationPayload("new_password", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.NewPassword); err != nil {
		return request, httpapi.InvalidMutationPayload("new_password", mutationreason.FieldNotNullable)
	}
	if _, err := authn.ValidatePasswordProvision(request.NewPassword); err != nil {
		return request, httpapi.InvalidMutationPayload("new_password", mutationreason.InvalidPassword)
	}
	reason, apiErr := decodeOptionalReason(raw["reason"])
	if apiErr != nil {
		return request, apiErr
	}
	request.Reason = reason
	return request, nil
}

func decodeAdminTOTPResetRequest(raw map[string]json.RawMessage) (adminTOTPResetRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"base_user_version": {},
		"client_txn_id":     {},
		"reason":            {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return adminTOTPResetRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request adminTOTPResetRequest
	if value, ok := raw["base_user_version"]; !ok {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.BaseUserVersion); err != nil || request.BaseUserVersion < 1 {
		return request, httpapi.InvalidMutationPayload("base_user_version", mutationreason.InvalidBaseUserVersion)
	}
	if value, ok := raw["client_txn_id"]; !ok {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	reason, apiErr := decodeOptionalReason(raw["reason"])
	if apiErr != nil {
		return request, apiErr
	}
	request.Reason = reason
	return request, nil
}

func decodeAdminRevokeAllRequest(raw map[string]json.RawMessage) (adminRevokeAllRequest, *httpapi.APIError) {
	allowed := map[string]struct{}{
		"client_txn_id": {},
		"reason":        {},
	}
	for key := range raw {
		if _, ok := allowed[key]; !ok {
			return adminRevokeAllRequest{}, httpapi.InvalidMutationPayload(key, mutationreason.UnknownField)
		}
	}

	var request adminRevokeAllRequest
	if value, ok := raw["client_txn_id"]; !ok {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return request, httpapi.InvalidMutationPayload("client_txn_id", mutationreason.MissingRequiredField)
	}
	reason, apiErr := decodeOptionalReason(raw["reason"])
	if apiErr != nil {
		return request, apiErr
	}
	request.Reason = reason
	return request, nil
}

func userPaginationError(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status: http.StatusBadRequest,
		Code:   "invalid_pagination_request",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}

func userListQueryError(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status: http.StatusBadRequest,
		Code:   "invalid_list_query",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}
