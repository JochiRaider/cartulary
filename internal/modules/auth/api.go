package auth

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

var sixDigitCodePattern = regexp.MustCompile(`^[0-9]{6}$`)

type loginRequest struct {
	Username     string
	Password     string
	SecondFactor *secondFactorAssertion
}

type secondFactorAssertion struct {
	Kind string
	Code string
}

type passwordChangeRequest struct {
	ClientTxnID     string
	CurrentPassword string
	NewPassword     string
	SecondFactor    *secondFactorAssertion
}

type totpBeginRequest struct {
	ClientTxnID     string
	CurrentPassword *string
	SecondFactor    *secondFactorAssertion
}

type totpCompleteRequest struct {
	ClientTxnID  string
	EnrollmentID string
	Code         string
}

func decodeLoginRequest(reader io.Reader) (loginRequest, *httpapi.APIError) {
	raw, apiErr := decodeStrictObject(reader, malformedAuthRequest)
	if apiErr != nil {
		return loginRequest{}, apiErr
	}

	request := loginRequest{}
	allowed := map[string]struct{}{
		"username":      {},
		"password":      {},
		"second_factor": {},
	}

	for key := range raw {
		if _, ok := allowed[key]; ok {
			continue
		}
		return loginRequest{}, invalidAuthRequest(key, "unknown or forbidden top-level member")
	}

	if value, ok := raw["username"]; !ok {
		return loginRequest{}, invalidAuthRequest("username", "missing username")
	} else {
		var username string
		if err := json.Unmarshal(value, &username); err != nil {
			return loginRequest{}, invalidAuthRequest("username", "username must be a non-null string")
		}
		normalized, _, ok := authn.NormalizeEmailAddress(username)
		if !ok {
			return loginRequest{}, invalidAuthRequest("username", "username must satisfy email_address_v1")
		}
		request.Username = normalized
	}

	if value, ok := raw["password"]; !ok {
		return loginRequest{}, invalidAuthRequest("password", "missing password")
	} else {
		var password string
		if err := json.Unmarshal(value, &password); err != nil || password == "" {
			return loginRequest{}, invalidAuthRequest("password", "password must be a non-empty string")
		}
		request.Password = password
	}

	if value, ok := raw["second_factor"]; ok {
		var secondFactor map[string]json.RawMessage
		if err := json.Unmarshal(value, &secondFactor); err != nil {
			return loginRequest{}, invalidAuthRequest("second_factor", "second_factor must be an object")
		}
		for key := range secondFactor {
			switch key {
			case "kind", "assertion":
			default:
				return loginRequest{}, invalidAuthRequest("second_factor."+key, "unknown second_factor member")
			}
		}

		var kind string
		if value, ok := secondFactor["kind"]; !ok {
			return loginRequest{}, invalidAuthRequest("second_factor.kind", "missing second_factor.kind")
		} else if err := json.Unmarshal(value, &kind); err != nil {
			return loginRequest{}, invalidAuthRequest("second_factor.kind", "second_factor.kind must be a string")
		}
		if kind != "totp" {
			return loginRequest{}, invalidAuthRequest("second_factor.kind", "unsupported second-factor kind")
		}

		value, ok := secondFactor["assertion"]
		if !ok {
			return loginRequest{}, invalidAuthRequest("second_factor.assertion", "missing second_factor.assertion")
		}
		var assertion map[string]json.RawMessage
		if err := json.Unmarshal(value, &assertion); err != nil {
			return loginRequest{}, invalidAuthRequest("second_factor.assertion", "second_factor.assertion must be an object")
		}
		for key := range assertion {
			if key != "code" {
				return loginRequest{}, invalidAuthRequest("second_factor.assertion."+key, "unknown assertion member")
			}
		}

		value, ok = assertion["code"]
		if !ok {
			return loginRequest{}, invalidAuthRequest("second_factor.assertion.code", "missing second_factor.assertion.code")
		}
		var code string
		if err := json.Unmarshal(value, &code); err != nil || !sixDigitCodePattern.MatchString(code) {
			return loginRequest{}, invalidAuthRequest("second_factor.assertion.code", "totp code must be exactly six ASCII decimal digits")
		}

		request.SecondFactor = &secondFactorAssertion{
			Kind: kind,
			Code: code,
		}
	}

	return request, nil
}

func buildCredentialStateResource(user authn.UserRecord, pendingExpiresAt *time.Time) map[string]any {
	totpState := "not_enrolled"
	if pendingExpiresAt != nil {
		totpState = "pending"
	}
	if user.TOTPEnrolledAt != nil {
		totpState = "active"
	}

	return map[string]any{
		"user_id":        user.ID,
		"auth_kind":      "local",
		"mfa_required":   user.MFARequired,
		"recovery_model": "admin_assisted",
		"password": map[string]any{
			"changed_at": user.PasswordChangedAt,
		},
		"totp": map[string]any{
			"state":              totpState,
			"enrolled_at":        user.TOTPEnrolledAt,
			"pending_expires_at": pendingExpiresAt,
		},
	}
}

func buildTOTPSetup(secretBase32 string, username string) map[string]any {
	label := "Cartulary:" + username
	return map[string]any{
		"secret_base32":  secretBase32,
		"otpauth_uri":    "otpauth://totp/" + url.PathEscape(label) + "?secret=" + url.QueryEscape(secretBase32) + "&issuer=Cartulary&algorithm=SHA256&digits=6&period=30",
		"algorithm":      "SHA256",
		"digits":         6,
		"period_seconds": 30,
	}
}

func totpSetupNotPendingError(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusConflict,
		Code:    "totp_setup_not_pending",
		Message: "totp setup is not pending",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}

func decodePasswordChangeRequest(reader io.Reader) (passwordChangeRequest, *httpapi.APIError) {
	raw, apiErr := decodeStrictObject(reader, malformedAuthRequest)
	if apiErr != nil {
		return passwordChangeRequest{}, apiErr
	}

	request := passwordChangeRequest{}
	allowed := map[string]struct{}{
		"client_txn_id":    {},
		"current_password": {},
		"new_password":     {},
		"second_factor":    {},
	}
	for key := range raw {
		if _, ok := allowed[key]; ok {
			continue
		}
		return passwordChangeRequest{}, invalidAuthRequest(key, "unknown top-level member")
	}

	if value, ok := raw["client_txn_id"]; !ok {
		return passwordChangeRequest{}, invalidAuthRequest("client_txn_id", "missing client_txn_id")
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return passwordChangeRequest{}, invalidAuthRequest("client_txn_id", "client_txn_id must be a non-empty string")
	}

	if value, ok := raw["current_password"]; !ok {
		return passwordChangeRequest{}, invalidAuthRequest("current_password", "missing current_password")
	} else if err := json.Unmarshal(value, &request.CurrentPassword); err != nil || request.CurrentPassword == "" {
		return passwordChangeRequest{}, invalidAuthRequest("current_password", "current_password must be a non-empty string")
	}

	if value, ok := raw["new_password"]; !ok {
		return passwordChangeRequest{}, invalidAuthRequest("new_password", "missing new_password")
	} else if err := json.Unmarshal(value, &request.NewPassword); err != nil {
		return passwordChangeRequest{}, invalidAuthRequest("new_password", "new_password must be a string")
	}
	if _, err := authn.ValidatePasswordProvision(request.NewPassword); err != nil {
		return passwordChangeRequest{}, invalidAuthRequest("new_password", err.Error())
	}

	secondFactor, apiErr := decodeOptionalSecondFactor(raw["second_factor"])
	if apiErr != nil {
		return passwordChangeRequest{}, apiErr
	}
	request.SecondFactor = secondFactor
	return request, nil
}

func decodeTOTPBeginRequest(reader io.Reader) (totpBeginRequest, *httpapi.APIError) {
	raw, apiErr := decodeStrictObject(reader, malformedAuthRequest)
	if apiErr != nil {
		return totpBeginRequest{}, apiErr
	}

	request := totpBeginRequest{}
	allowed := map[string]struct{}{
		"client_txn_id":    {},
		"current_password": {},
		"second_factor":    {},
	}
	for key := range raw {
		if _, ok := allowed[key]; ok {
			continue
		}
		return totpBeginRequest{}, invalidAuthRequest(key, "unknown top-level member")
	}

	if value, ok := raw["client_txn_id"]; !ok {
		return totpBeginRequest{}, invalidAuthRequest("client_txn_id", "missing client_txn_id")
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return totpBeginRequest{}, invalidAuthRequest("client_txn_id", "client_txn_id must be a non-empty string")
	}

	if value, ok := raw["current_password"]; ok {
		var password string
		if err := json.Unmarshal(value, &password); err != nil || password == "" {
			return totpBeginRequest{}, invalidAuthRequest("current_password", "current_password must be a non-empty string")
		}
		request.CurrentPassword = &password
	}

	secondFactor, apiErr := decodeOptionalSecondFactor(raw["second_factor"])
	if apiErr != nil {
		return totpBeginRequest{}, apiErr
	}
	request.SecondFactor = secondFactor
	return request, nil
}

func decodeTOTPCompleteRequest(reader io.Reader) (totpCompleteRequest, *httpapi.APIError) {
	raw, apiErr := decodeStrictObject(reader, malformedAuthRequest)
	if apiErr != nil {
		return totpCompleteRequest{}, apiErr
	}

	request := totpCompleteRequest{}
	allowed := map[string]struct{}{
		"client_txn_id": {},
		"enrollment_id": {},
		"code":          {},
	}
	for key := range raw {
		if _, ok := allowed[key]; ok {
			continue
		}
		return totpCompleteRequest{}, invalidAuthRequest(key, "unknown top-level member")
	}

	if value, ok := raw["client_txn_id"]; !ok {
		return totpCompleteRequest{}, invalidAuthRequest("client_txn_id", "missing client_txn_id")
	} else if err := json.Unmarshal(value, &request.ClientTxnID); err != nil || strings.TrimSpace(request.ClientTxnID) == "" {
		return totpCompleteRequest{}, invalidAuthRequest("client_txn_id", "client_txn_id must be a non-empty string")
	}
	if value, ok := raw["enrollment_id"]; !ok {
		return totpCompleteRequest{}, invalidAuthRequest("enrollment_id", "missing enrollment_id")
	} else if err := json.Unmarshal(value, &request.EnrollmentID); err != nil || strings.TrimSpace(request.EnrollmentID) == "" {
		return totpCompleteRequest{}, invalidAuthRequest("enrollment_id", "enrollment_id must be a non-empty string")
	}
	if value, ok := raw["code"]; !ok {
		return totpCompleteRequest{}, invalidAuthRequest("code", "missing code")
	} else if err := json.Unmarshal(value, &request.Code); err != nil || !sixDigitCodePattern.MatchString(request.Code) {
		return totpCompleteRequest{}, invalidAuthRequest("code", "code must be exactly six ASCII decimal digits")
	}

	return request, nil
}

func invalidAuthRequest(field string, message string) *httpapi.APIError {
	details := map[string]any{}
	if field != "" {
		details["field"] = field
	}
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_auth_request",
		Message: message,
		Details: details,
	}
}

func decodeOptionalSecondFactor(value json.RawMessage) (*secondFactorAssertion, *httpapi.APIError) {
	if len(value) == 0 {
		return nil, nil
	}

	var secondFactor map[string]json.RawMessage
	if err := json.Unmarshal(value, &secondFactor); err != nil {
		return nil, invalidAuthRequest("second_factor", "second_factor must be an object")
	}
	for key := range secondFactor {
		switch key {
		case "kind", "assertion":
		default:
			return nil, invalidAuthRequest("second_factor."+key, "unknown second_factor member")
		}
	}

	var kind string
	if value, ok := secondFactor["kind"]; !ok {
		return nil, invalidAuthRequest("second_factor.kind", "missing second_factor.kind")
	} else if err := json.Unmarshal(value, &kind); err != nil {
		return nil, invalidAuthRequest("second_factor.kind", "second_factor.kind must be a string")
	}
	if kind != "totp" {
		return nil, invalidAuthRequest("second_factor.kind", "unsupported second-factor kind")
	}

	value, ok := secondFactor["assertion"]
	if !ok {
		return nil, invalidAuthRequest("second_factor.assertion", "missing second_factor.assertion")
	}
	var assertion map[string]json.RawMessage
	if err := json.Unmarshal(value, &assertion); err != nil {
		return nil, invalidAuthRequest("second_factor.assertion", "second_factor.assertion must be an object")
	}
	for key := range assertion {
		if key != "code" {
			return nil, invalidAuthRequest("second_factor.assertion."+key, "unknown assertion member")
		}
	}

	value, ok = assertion["code"]
	if !ok {
		return nil, invalidAuthRequest("second_factor.assertion.code", "missing second_factor.assertion.code")
	}
	var code string
	if err := json.Unmarshal(value, &code); err != nil || !sixDigitCodePattern.MatchString(code) {
		return nil, invalidAuthRequest("second_factor.assertion.code", "totp code must be exactly six ASCII decimal digits")
	}

	return &secondFactorAssertion{Kind: kind, Code: code}, nil
}
