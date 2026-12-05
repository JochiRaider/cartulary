package auth

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
)

func TestSessionInspectionHelpers(t *testing.T) {
	query := url.Values{
		"limit": []string{"10"},
	}
	apiErr := httpapi.ValidateSingletonReadQuery(query)
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_pagination_request", "")
	if got := apiErr.Details["reason_code"]; got != "pagination_not_supported" {
		t.Fatalf("unexpected pagination reason_code: got %v", got)
	}

	// Qualifying activity is decided by the resolved operation (Core 04
	// REQ-04-010): session inspection never slides idle expiry.
	if qualifiesForIdleSlideAt(t, "getCurrentSession") {
		t.Fatal("session inspection must not extend idle expiry")
	}
	if !qualifiesForIdleSlideAt(t, "logoutCurrentSession") || !qualifiesForIdleSlideAt(t, "getCredentialState") {
		t.Fatal("other authenticated API operations should qualify for idle sliding")
	}
}

// qualifiesForIdleSlideAt resolves a request to the auth operation and reports
// httpauth.QualifiesForIdleSlide for its request context.
func qualifiesForIdleSlideAt(t *testing.T, operationID string) bool {
	t.Helper()
	registry, err := httpapi.NewRouteRegistry(nil)
	if err != nil {
		t.Fatal(err)
	}
	var operation httpapi.ContractOperation
	for _, candidate := range httpapi.ContractOperationsForOwner("module.auth") {
		if candidate.OperationID == operationID {
			operation = candidate
		}
	}
	if operation.OperationID == "" {
		t.Fatalf("no auth operation %q", operationID)
	}
	qualifies, resolved := false, false
	mux := http.NewServeMux()
	if err := registry.Bind(mux, "module.auth", operationID, func(_ http.ResponseWriter, r *http.Request) {
		resolved, qualifies = true, httpauth.QualifiesForIdleSlide(r.Context())
	}); err != nil {
		t.Fatal(err)
	}
	registry.Handler(mux).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(operation.Method, operation.PathTemplate, nil))
	if !resolved {
		t.Fatalf("%s did not resolve", operationID)
	}
	return qualifies
}

func TestAdminListQueriesUseCoreListQueryErrors(t *testing.T) {
	users, apiErr := parseUsersListScope("search=Admin+User&is_active=true&is_deployment_admin=false")
	if apiErr != nil {
		t.Fatalf("parse valid users query: %v", apiErr)
	}
	if users.Scope["search"] != "admin user" || users.Scope["is_active"] != "true" || users.Scope["is_deployment_admin"] != "false" {
		t.Fatalf("unexpected users scope: %#v", users.Scope)
	}

	_, apiErr = parseUsersListScope("is_active=yes")
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_list_query", "")
	if got := apiErr.Details["reason_code"]; got != "invalid_filter_value" {
		t.Fatalf("unexpected users invalid filter reason: %v", got)
	}
	_, apiErr = parseUsersListScope("search=a&search=b")
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_list_query", "")
	if got := apiErr.Details["reason_code"]; got != "duplicate_query_member" {
		t.Fatalf("unexpected users duplicate reason: %v", got)
	}

	audit, apiErr := parseAdministrativeAuditScope("target_kind=user&target_id=00000000-0000-0000-0000-000000000001&occurred_at_gte=2026-04-20T12:00:00Z&occurred_at_lt=2026-04-21T12:00:00Z")
	if apiErr != nil {
		t.Fatalf("parse valid administrative audit query: %v", apiErr)
	}
	if audit.Scope["target_kind"] != "user" || audit.Scope["target_id"] == "" {
		t.Fatalf("unexpected administrative audit scope: %#v", audit.Scope)
	}
	_, apiErr = parseAdministrativeAuditScope("search=user")
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_list_query", "")
	if got := apiErr.Details["reason_code"]; got != "unknown_query_member" {
		t.Fatalf("unexpected administrative audit unknown reason: %v", got)
	}
	_, apiErr = parseAdministrativeAuditScope("occurred_at_gte=2026-04-22T12:00:00Z&occurred_at_lt=2026-04-21T12:00:00Z")
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_list_query", "")
	if got := apiErr.Details["reason_code"]; got != "invalid_filter_range" {
		t.Fatalf("unexpected administrative audit range reason: %v", got)
	}
}

func TestCSRFHelpers(t *testing.T) {
	if apiErr := httpauth.ValidateCSRF(http.MethodPost, httpauth.AuthSourceCookie, "csrf-cookie", ""); apiErr == nil {
		t.Fatal("expected missing csrf header to fail for cookie-authenticated state change")
	}
	if apiErr := httpauth.ValidateCSRF(http.MethodPost, httpauth.AuthSourceCookie, "csrf-cookie", "wrong-value"); apiErr == nil {
		t.Fatal("expected mismatched csrf header to fail for cookie-authenticated state change")
	}
	if apiErr := httpauth.ValidateCSRF(http.MethodPost, httpauth.AuthSourceCookie, "csrf-cookie", "csrf-cookie"); apiErr != nil {
		t.Fatalf("expected matching csrf proof to pass, got %v", apiErr)
	}
	if apiErr := httpauth.ValidateCSRF(http.MethodPost, httpauth.AuthSourceBearer, "", ""); apiErr != nil {
		t.Fatalf("bearer-authenticated state changes must not require csrf, got %v", apiErr)
	}
	if apiErr := httpauth.ValidateCSRF(http.MethodGet, httpauth.AuthSourceCookie, "", ""); apiErr != nil {
		t.Fatalf("safe methods must not require csrf, got %v", apiErr)
	}
}

func TestCredentialStateBuilders(t *testing.T) {
	userID := uuid.MustParse("20000000-0000-0000-0000-000000000001")
	changedAt := time.Date(2026, time.April, 17, 12, 30, 0, 0, time.UTC)
	enrolledAt := time.Date(2026, time.April, 17, 13, 0, 0, 0, time.UTC)
	pendingUntil := time.Date(2026, time.April, 17, 13, 15, 0, 0, time.UTC)

	notEnrolled := buildCredentialStateResource(authn.UserRecord{
		ID:                userID,
		MFARequired:       true,
		PasswordChangedAt: changedAt,
	}, nil)
	if got := notEnrolled["totp"].(map[string]any)["state"]; got != "not_enrolled" {
		t.Fatalf("unexpected not-enrolled totp.state: got %v", got)
	}

	pending := buildCredentialStateResource(authn.UserRecord{
		ID:                userID,
		MFARequired:       true,
		PasswordChangedAt: changedAt,
	}, &pendingUntil)
	if got := pending["totp"].(map[string]any)["state"]; got != "pending" {
		t.Fatalf("unexpected pending totp.state: got %v", got)
	}

	active := buildCredentialStateResource(authn.UserRecord{
		ID:                userID,
		MFARequired:       true,
		PasswordChangedAt: changedAt,
		TOTPEnrolledAt:    &enrolledAt,
	}, nil)
	totp := active["totp"].(map[string]any)
	if got := totp["state"]; got != "active" {
		t.Fatalf("unexpected active totp.state: got %v", got)
	}
	if got := active["auth_kind"]; got != "local" {
		t.Fatalf("unexpected auth_kind: got %v", got)
	}
	if got := active["recovery_model"]; got != "admin_assisted" {
		t.Fatalf("unexpected recovery_model: got %v", got)
	}
	requireNoSecretKeys(t, active, "password_hash", "bootstrap_token", "secret_base32", "otpauth_uri")

	apiErr := httpauth.BootstrapRejectedError("not_allowed_for_route")
	requireAPIError(t, apiErr, http.StatusConflict, "credential_bootstrap_rejected", "")
	if got := apiErr.Details["reason_code"]; got != "not_allowed_for_route" {
		t.Fatalf("unexpected bootstrap rejection reason_code: got %v", got)
	}
}

func TestPasswordChangeDecode(t *testing.T) {
	request, apiErr := decodePasswordChangeRequest(strings.NewReader(`{
		"client_txn_id":"txn-password-1",
		"current_password":"  Exact Current  ",
		"new_password":"Replacement passphrase 1",
		"second_factor":{"kind":"totp","assertion":{"code":"123456"}}
	}`))
	if apiErr != nil {
		t.Fatalf("decode valid password-change request: %v", apiErr)
	}
	if request.CurrentPassword != "  Exact Current  " {
		t.Fatalf("current_password must remain exact after decode: got %q", request.CurrentPassword)
	}
	if request.NewPassword != "Replacement passphrase 1" {
		t.Fatalf("new_password must remain exact after decode: got %q", request.NewPassword)
	}

	_, apiErr = decodePasswordChangeRequest(strings.NewReader(`{"current_password":"x","new_password":"y"}`))
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_auth_request", "client_txn_id")

	_, apiErr = decodePasswordChangeRequest(strings.NewReader(`{
		"client_txn_id":"txn-password-2",
		"current_password":"current password",
		"new_password":"Replacement passphrase 1",
		"second_factor":{"kind":"totp","assertion":{"code":"12 3456"}}
	}`))
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_auth_request", "second_factor.assertion.code")

	conflict := httpapi.ClientTxnConflictError("txn-password-2")
	requireAPIError(t, conflict, http.StatusConflict, "client_txn_conflict", "")
	if got := conflict.Details["client_txn_id"]; got != "txn-password-2" {
		t.Fatalf("unexpected client_txn_conflict details: got %v want txn-password-2", got)
	}
}

func TestStrictAuthRequestDecoding(t *testing.T) {
	for _, tc := range []struct {
		name       string
		body       string
		decode     func(io.Reader) *httpapi.APIError
		wantCode   string
		wantReason string
	}{
		{
			name: "login rejects duplicate top-level members",
			body: `{"username":"analyst@example.test","username":"other@example.test","password":"exact password"}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeLoginRequest(reader)
				return apiErr
			},
			wantCode: "invalid_auth_request",
		},
		{
			name: "login rejects trailing json",
			body: `{"username":"analyst@example.test","password":"exact password"}{}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeLoginRequest(reader)
				return apiErr
			},
			wantCode: "invalid_auth_request",
		},
		{
			name: "credential request rejects non-object bodies",
			body: `"not-object"`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodePasswordChangeRequest(reader)
				return apiErr
			},
			wantCode: "invalid_auth_request",
		},
		{
			name: "credential request rejects duplicate top-level members",
			body: `{"client_txn_id":"txn-password","client_txn_id":"txn-password-2","current_password":"current password","new_password":"Replacement passphrase 1"}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodePasswordChangeRequest(reader)
				return apiErr
			},
			wantCode: "invalid_auth_request",
		},
		{
			name: "credential request rejects trailing json",
			body: `{"client_txn_id":"txn-password","current_password":"current password","new_password":"Replacement passphrase 1"}{}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodePasswordChangeRequest(reader)
				return apiErr
			},
			wantCode: "invalid_auth_request",
		},
		{
			name: "account request rejects non-object bodies",
			body: `"not-object"`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeAccountProfilePatchRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
		{
			name: "account request rejects duplicate top-level members",
			body: `{"base_user_version":1,"client_txn_id":"txn-profile","display_name":"Analyst","display_name":"Other Analyst"}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeAccountProfilePatchRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
		{
			name: "account request rejects trailing json",
			body: `{"base_user_version":1,"client_txn_id":"txn-profile","display_name":"Analyst"}{}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeAccountProfilePatchRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
		{
			name: "deployment-user admin request rejects non-object bodies",
			body: `"not-object"`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeUserCreateRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
		{
			name: "deployment-user admin request rejects duplicate top-level members",
			body: `{"client_txn_id":"txn-user-create","auth_kind":"local","email":"new.user@example.test","email":"other.user@example.test","display_name":"New User","initial_password":"Initial passphrase 1"}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeUserCreateRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
		{
			name: "deployment-user admin request rejects trailing json",
			body: `{"client_txn_id":"txn-user-create","auth_kind":"local","email":"new.user@example.test","display_name":"New User","initial_password":"Initial passphrase 1"}{}`,
			decode: func(reader io.Reader) *httpapi.APIError {
				_, apiErr := decodeUserCreateRequest(reader)
				return apiErr
			},
			wantCode:   "invalid_mutation_payload",
			wantReason: "request_not_object",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			apiErr := tc.decode(strings.NewReader(tc.body))
			requireAPIErrorReason(t, apiErr, http.StatusBadRequest, tc.wantCode, tc.wantReason)
		})
	}
}

// REQ-01-488 and REQ-01-496: an optional reason that normalizes to empty is
// absent, while a reason holding a rejected control (also at a trimmed
// boundary) or exceeding 4096 scalars fails the request instead of being
// dropped.
func TestOptionalReasonAdmission(t *testing.T) {
	decoders := map[string]func(reason string) (*string, *httpapi.APIError){
		"auth binding": func(reason string) (*string, *httpapi.APIError) {
			value, _ := json.Marshal(reason)
			return decodeOptionalReason(value)
		},
		"password reset": func(reason string) (*string, *httpapi.APIError) {
			body, _ := json.Marshal(map[string]any{"base_user_version": 1, "client_txn_id": "txn-reset", "new_password": "Replacement passphrase 1", "reason": reason})
			request, apiErr := decodeAdminPasswordResetRequest(bytes.NewReader(body))
			return request.Reason, apiErr
		},
		"totp reset": func(reason string) (*string, *httpapi.APIError) {
			body, _ := json.Marshal(map[string]any{"base_user_version": 1, "client_txn_id": "txn-totp", "reason": reason})
			request, apiErr := decodeAdminTOTPResetRequest(bytes.NewReader(body))
			return request.Reason, apiErr
		},
		"revoke all": func(reason string) (*string, *httpapi.APIError) {
			body, _ := json.Marshal(map[string]any{"client_txn_id": "txn-revoke", "reason": reason})
			request, apiErr := decodeAdminRevokeAllRequest(bytes.NewReader(body))
			return request.Reason, apiErr
		},
	}
	for name, decode := range decoders {
		t.Run(name, func(t *testing.T) {
			reason, apiErr := decode(" \u2003Cafe\u0301\r\nZoe\u200Cy\tline\u2003 ")
			if apiErr != nil || reason == nil || *reason != "Café\nZoe\u200Cy\tline" {
				t.Fatalf("valid reason: reason=%v err=%v", reason, apiErr)
			}
			if reason, apiErr := decode(" \r\n\t "); apiErr != nil || reason != nil {
				t.Fatalf("blank reason must be absent: reason=%v err=%v", reason, apiErr)
			}
			for _, invalid := range []string{"Ana\u0007Lyst", "Ana\u0085Lyst", "\u000BReason", "Reason\u0085", strings.Repeat("a", 4097)} {
				_, apiErr := decode(invalid)
				requireAPIErrorReason(t, apiErr, http.StatusBadRequest, "invalid_mutation_payload", "invalid_value")
			}
		})
	}
}

func requireAPIErrorReason(t testing.TB, apiErr *httpapi.APIError, wantStatus int, wantCode string, wantReason string) {
	t.Helper()
	requireAPIError(t, apiErr, wantStatus, wantCode, "")
	if wantReason == "" {
		return
	}
	if got := apiErr.Details["reason_code"]; got != wantReason {
		t.Fatalf("unexpected reason_code detail: got %v want %s", got, wantReason)
	}
}

func TestTOTPBootstrapHelpers(t *testing.T) {
	// The bootstrap allowlist is the declared security: central admission
	// admits a bootstrap token exactly where an operation declares
	// credentialBootstrapBearer, which Core 01 REQ-01-522 limits to TOTP begin
	// and complete. /ws/v1/* is not a public operation and never admits one.
	var bootstrapOperations []string
	for _, operation := range httpapi.ContractOperations() {
		for _, alternative := range operation.Security {
			if slices.Contains(alternative, "credentialBootstrapBearer") {
				bootstrapOperations = append(bootstrapOperations, operation.OperationID)
				break
			}
		}
	}
	slices.Sort(bootstrapOperations)
	if want := []string{"beginTOTPEnrollment", "completeTOTPEnrollment"}; !slices.Equal(bootstrapOperations, want) {
		t.Fatalf("operations admitting a bootstrap token = %v, want %v", bootstrapOperations, want)
	}

	setup := buildTOTPSetup("RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA", "analyst@example.test")
	if got := setup["algorithm"]; got != "SHA256" {
		t.Fatalf("unexpected TOTP algorithm: got %v", got)
	}
	if got := setup["digits"]; got != 6 {
		t.Fatalf("unexpected TOTP digits: got %v", got)
	}
	if got := setup["period_seconds"]; got != 30 {
		t.Fatalf("unexpected TOTP period_seconds: got %v", got)
	}
	if got := setup["secret_base32"]; got != "RPS5CE6AQ4OODIJC22FH374UBK33BGWY37H5TKC2UXA2ZQBGE6PA" {
		t.Fatalf("unexpected TOTP secret_base32: got %v", got)
	}

	_, apiErr := decodeTOTPBeginRequest(strings.NewReader(`{
		"client_txn_id":"txn-totp-begin",
		"second_factor":{"kind":"totp","assertion":{"code":"123456"}}
	}`))
	if apiErr != nil {
		t.Fatalf("decode valid totp begin request: %v", apiErr)
	}

	_, apiErr = decodeTOTPCompleteRequest(strings.NewReader(`{
		"client_txn_id":"txn-totp-complete",
		"enrollment_id":"10000000-0000-0000-0000-000000000001",
		"code":"12 3456"
	}`))
	requireAPIError(t, apiErr, http.StatusBadRequest, "invalid_auth_request", "code")
}

func TestUserCreateDefaultsAndSafeShape(t *testing.T) {
	defaults := applyUserCreateDefaults(nil, nil)
	if !defaults.MFARequired {
		t.Fatal("omitted mfa_required must default to true")
	}
	if defaults.IsDeploymentAdmin {
		t.Fatal("omitted is_deployment_admin must default to false")
	}

	userID := uuid.MustParse("30000000-0000-0000-0000-000000000001")
	createdAt := time.Date(2026, time.April, 17, 15, 0, 0, 0, time.UTC)
	resource := buildSafeUserResource(authn.UserRecord{
		ID:                userID,
		Email:             "analyst@example.test",
		DisplayName:       "Analyst",
		IsActive:          true,
		MFARequired:       true,
		IsDeploymentAdmin: false,
		CreatedAt:         createdAt,
		UpdatedAt:         createdAt,
		UserVersion:       1,
	}, nil)

	if got := resource["email"]; got != "analyst@example.test" {
		t.Fatalf("unexpected email in safe user resource: got %v", got)
	}
	if got := resource["is_active"]; got != true {
		t.Fatalf("unexpected is_active in safe user resource: got %v", got)
	}
	authBindings, ok := resource["auth_bindings"].([]map[string]any)
	if !ok || len(authBindings) != 1 {
		t.Fatalf("expected one local auth binding summary, got %#v", resource["auth_bindings"])
	}
	if got := authBindings[0]["provider_type"]; got != "local" {
		t.Fatalf("unexpected local binding provider_type: got %v", got)
	}
	if _, ok := resource["password_hash"]; ok {
		t.Fatal("safe user resource must not expose password_hash")
	}
	requireNoSecretKeys(t, resource, "password_hash", "initial_password", "bootstrap_token", "secret_base32")
}

func TestAdminCredentialActionsRequireDeploymentAdmin(t *testing.T) {
	if apiErr := httpauth.RequireDeploymentAdmin(authn.UserRecord{IsDeploymentAdmin: true}); apiErr != nil {
		t.Fatalf("deployment admin should pass admin-action guard: %v", apiErr)
	}
	apiErr := httpauth.RequireDeploymentAdmin(authn.UserRecord{IsDeploymentAdmin: false})
	if apiErr == nil {
		t.Fatal("non-deployment-admin must fail admin-action guard")
	}
	if apiErr.Status != http.StatusForbidden || apiErr.Code != "authorization_denied" {
		t.Fatalf("unexpected admin-action guard error: %#v", apiErr)
	}
	if apiErr.Details["required_capability"] != "deployment_admin" {
		t.Fatalf("admin-action guard must identify required capability: %#v", apiErr.Details)
	}

	_, apiErr = decodeAdminPasswordResetRequest(strings.NewReader(`{
		"base_user_version":1,
		"client_txn_id":"txn-reset",
		"new_password":"PasswordReset123!"
	}`))
	if apiErr != nil {
		t.Fatalf("decode valid admin password reset request: %v", apiErr)
	}
}
