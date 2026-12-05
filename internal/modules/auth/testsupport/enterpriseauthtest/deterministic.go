package enterpriseauthtest

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/enterpriseauth"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// DeterministicProtocol is the harness enterprise protocol: begin redirects
// point straight back at the application's own callback or ACS route with the
// transaction's correlation values, and the verifiers accept the fixed fixture
// answers below. It is harness evidence only (Core 04 §1.2) and never counts as
// provider interoperability.
func DeterministicProtocol() enterpriseauth.Protocol {
	return enterpriseauth.Protocol{
		BeginRedirect: deterministicBeginRedirect,
		OIDC:          DeterministicOIDCVerifier{},
		SAML:          DeterministicSAMLVerifier{},
	}
}

// errMissingClock mirrors the production protocol: a zero request time is a
// binding error that fails closed rather than reading the wall clock.
var errMissingClock = errors.New("deterministic enterprise authentication requires the request time")

func deterministicBeginRedirect(provider authn.EnterpriseAuthProviderRecord, _ string, transaction authn.EnterpriseAuthTransactionRecord, _ string, now time.Time) (enterpriseauth.BeginRedirect, error) {
	if now.IsZero() {
		return enterpriseauth.BeginRedirect{}, errMissingClock
	}
	return enterpriseauth.BeginRedirect{
		URL:           deterministicRedirectURL(provider, transaction),
		SAMLRequestID: transaction.SAMLRequestID,
	}, nil
}

func deterministicRedirectURL(provider authn.EnterpriseAuthProviderRecord, transaction authn.EnterpriseAuthTransactionRecord) string {
	base := ""
	if provider.AuthorizationEndpoint != nil {
		base = *provider.AuthorizationEndpoint
	}
	if base == "" {
		switch provider.ProviderType {
		case "oidc":
			base = "/api/v1/auth/oidc/" + url.PathEscape(provider.ProviderKey) + "/callback"
		default:
			base = "/api/v1/auth/saml/" + url.PathEscape(provider.ProviderKey) + "/acs"
		}
	}
	parsed, err := url.Parse(base)
	if err != nil {
		return base
	}
	query := parsed.Query()
	if transaction.State != nil {
		query.Set("state", *transaction.State)
	}
	if transaction.Nonce != nil {
		query.Set("nonce", *transaction.Nonce)
	}
	if transaction.RelayState != nil {
		query.Set("RelayState", *transaction.RelayState)
	}
	parsed.RawQuery = query.Encode()
	return parsed.String()
}

type DeterministicOIDCVerifier struct{}

func (DeterministicOIDCVerifier) VerifyCallback(_ context.Context, request enterpriseauth.OIDCCallbackVerificationRequest) (enterpriseauth.OIDCCallback, *httpapi.APIError) {
	if request.Now.IsZero() {
		return enterpriseauth.OIDCCallback{}, httpapi.InternalAPIError(errMissingClock)
	}
	query := request.Values
	state := strings.TrimSpace(query.Get("state"))
	code := strings.TrimSpace(query.Get("code"))
	nonce := strings.TrimSpace(query.Get("nonce"))
	subject := query.Get("subject")
	if state == "" || code == "" || nonce == "" {
		return enterpriseauth.OIDCCallback{}, providerResponseRejected("missing_required_field")
	}
	if request.Transaction.State == nil || state != *request.Transaction.State {
		return enterpriseauth.OIDCCallback{}, providerResponseRejected("state_mismatch")
	}
	if request.Transaction.Nonce == nil || nonce != *request.Transaction.Nonce {
		return enterpriseauth.OIDCCallback{}, providerResponseRejected("nonce_mismatch")
	}
	if code != "valid-code" {
		return enterpriseauth.OIDCCallback{}, providerResponseRejected("code_exchange_failed")
	}
	if subject == "" {
		return enterpriseauth.OIDCCallback{}, providerIdentityRejected("subject_missing")
	}
	return enterpriseauth.OIDCCallback{State: state, Nonce: nonce, ProviderSubject: subject}, nil
}

type DeterministicSAMLVerifier struct{}

type deterministicSAMLAssertion struct {
	Subject        string `json:"subject"`
	Issuer         string `json:"issuer"`
	Audience       string `json:"audience"`
	SignatureValid *bool  `json:"signature_valid"`
	ExpiresAt      string `json:"expires_at"`
}

func (DeterministicSAMLVerifier) VerifyACS(_ context.Context, request enterpriseauth.SAMLACSVerificationRequest) (enterpriseauth.SAMLAssertionResult, *httpapi.APIError) {
	provider := request.Provider
	form := request.Values
	now := request.Now
	if now.IsZero() {
		return enterpriseauth.SAMLAssertionResult{}, httpapi.InternalAPIError(errMissingClock)
	}
	assertion, apiErr := decodeDeterministicSAMLAssertion(form.Get("SAMLResponse"))
	if apiErr != nil {
		return enterpriseauth.SAMLAssertionResult{}, apiErr
	}
	relayState := strings.TrimSpace(form.Get("RelayState"))
	if request.Transaction.RelayState == nil || relayState != *request.Transaction.RelayState {
		return enterpriseauth.SAMLAssertionResult{}, providerResponseRejected("relay_state_mismatch")
	}
	if provider.Issuer != nil && assertion.Issuer != *provider.Issuer {
		return enterpriseauth.SAMLAssertionResult{}, providerResponseRejected("issuer_mismatch")
	}
	if provider.Audience != nil && assertion.Audience != *provider.Audience {
		return enterpriseauth.SAMLAssertionResult{}, providerResponseRejected("audience_mismatch")
	}
	if assertion.SignatureValid == nil || !*assertion.SignatureValid {
		return enterpriseauth.SAMLAssertionResult{}, providerResponseRejected("signature_invalid")
	}
	if assertion.ExpiresAt != "" {
		expiresAt, err := time.Parse(time.RFC3339, assertion.ExpiresAt)
		if err != nil || !expiresAt.After(now.UTC()) {
			return enterpriseauth.SAMLAssertionResult{}, providerResponseRejected("assertion_expired")
		}
	}
	if assertion.Subject == "" {
		return enterpriseauth.SAMLAssertionResult{}, providerIdentityRejected("subject_missing")
	}
	return enterpriseauth.SAMLAssertionResult{ProviderSubject: assertion.Subject}, nil
}

func decodeDeterministicSAMLAssertion(value string) (deterministicSAMLAssertion, *httpapi.APIError) {
	if strings.TrimSpace(value) == "" {
		return deterministicSAMLAssertion{}, providerResponseRejected("missing_required_field")
	}
	payload := []byte(value)
	var assertion deterministicSAMLAssertion
	if err := json.Unmarshal(payload, &assertion); err != nil {
		decoded, decodeErr := base64.StdEncoding.DecodeString(value)
		if decodeErr != nil || json.Unmarshal(decoded, &assertion) != nil {
			return deterministicSAMLAssertion{}, providerResponseRejected("missing_required_field")
		}
	}
	return assertion, nil
}

func providerResponseRejected(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "provider_response_rejected", Details: map[string]any{"reason_code": reasonCode}}
}

func providerIdentityRejected(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "provider_identity_rejected", Details: map[string]any{"reason_code": reasonCode}}
}
