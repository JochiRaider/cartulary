package enterpriseauth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

type OIDCCallback struct {
	State           string
	Nonce           string
	ProviderSubject string
}

type SAMLAssertionResult struct {
	ProviderSubject string
}

type OIDCCallbackVerificationRequest struct {
	Provider     authn.EnterpriseAuthProviderRecord
	Transaction  authn.EnterpriseAuthTransactionRecord
	Values       url.Values
	PKCEVerifier string
	PublicOrigin string
	Env          map[string]string
	Now          time.Time
}

type SAMLACSVerificationRequest struct {
	Provider     authn.EnterpriseAuthProviderRecord
	Transaction  authn.EnterpriseAuthTransactionRecord
	Values       url.Values
	PublicOrigin string
	Now          time.Time
}

type BeginRedirect struct {
	URL           string
	SAMLRequestID *string
}

// BeginRedirectBuilder builds the browser redirect that starts an enterprise
// sign-in transaction. It runs before the transaction is stored, so it reads
// only the transaction's values. now is the request's time, the same instant
// the transaction opens at.
type BeginRedirectBuilder func(provider authn.EnterpriseAuthProviderRecord, publicOrigin string, transaction authn.EnterpriseAuthTransactionRecord, pkceVerifier string, now time.Time) (BeginRedirect, error)

// errMissingClock reports a caller that supplied no request time. Each
// enterprise authentication step takes its time from the caller's injected
// clock and never falls back to the wall clock, so a zero time is a binding
// error that fails closed.
var errMissingClock = errors.New("enterprise authentication requires the request time")

func missingClock() *httpapi.APIError {
	return httpapi.InternalAPIError(errMissingClock)
}

// Protocol is one enterprise sign-in protocol implementation: the redirect a
// begin request issues and the verifiers that accept the provider's answers.
// The parts are supplied and replaced together, so a runtime never pairs one
// implementation's redirects with another implementation's verification.
type Protocol struct {
	BeginRedirect BeginRedirectBuilder
	OIDC          OIDCVerifier
	SAML          SAMLVerifier
}

// ProductionProtocol is the deployment protocol a runtime serves when it
// admits enterprise authentication (Core 04 §1.2).
func ProductionProtocol() Protocol {
	return Protocol{BeginRedirect: BuildBeginRedirect, OIDC: ProductionOIDCVerifier{}, SAML: ProductionSAMLVerifier{}}
}

// UnconfiguredProtocol fails closed at every step. It backs a runtime that has
// not admitted enterprise authentication.
func UnconfiguredProtocol() Protocol {
	return Protocol{BeginRedirect: unconfiguredBeginRedirect, OIDC: UnconfiguredOIDCVerifier{}, SAML: UnconfiguredSAMLVerifier{}}
}

// Complete reports whether every part of the protocol is present.
func (protocol Protocol) Complete() bool {
	return protocol.BeginRedirect != nil && protocol.OIDC != nil && protocol.SAML != nil
}

func unconfiguredBeginRedirect(authn.EnterpriseAuthProviderRecord, string, authn.EnterpriseAuthTransactionRecord, string, time.Time) (BeginRedirect, error) {
	return BeginRedirect{}, errors.New("enterprise authentication is not configured")
}

type OIDCVerifier interface {
	VerifyCallback(context.Context, OIDCCallbackVerificationRequest) (OIDCCallback, *httpapi.APIError)
}

type SAMLVerifier interface {
	VerifyACS(context.Context, SAMLACSVerificationRequest) (SAMLAssertionResult, *httpapi.APIError)
}

type UnconfiguredOIDCVerifier struct{}

func (UnconfiguredOIDCVerifier) VerifyCallback(context.Context, OIDCCallbackVerificationRequest) (OIDCCallback, *httpapi.APIError) {
	return OIDCCallback{}, verifierUnavailable()
}

type UnconfiguredSAMLVerifier struct{}

func (UnconfiguredSAMLVerifier) VerifyACS(context.Context, SAMLACSVerificationRequest) (SAMLAssertionResult, *httpapi.APIError) {
	return SAMLAssertionResult{}, verifierUnavailable()
}

type ProductionOIDCVerifier struct {
	// Empty in application assembly: operators provision runtime system trust.
	// Package-local fixtures supply an isolated CA without modifying host trust.
	rootCertificatePath string
}

func (verifierPolicy ProductionOIDCVerifier) VerifyCallback(ctx context.Context, request OIDCCallbackVerificationRequest) (OIDCCallback, *httpapi.APIError) {
	if request.Now.IsZero() {
		return OIDCCallback{}, missingClock()
	}
	code := strings.TrimSpace(request.Values.Get("code"))
	state := strings.TrimSpace(request.Values.Get("state"))
	if code == "" || state == "" {
		return OIDCCallback{}, providerResponseRejected("missing_required_field")
	}
	if request.Transaction.State == nil || state != *request.Transaction.State {
		return OIDCCallback{}, providerResponseRejected("state_mismatch")
	}
	if request.Transaction.Nonce == nil || *request.Transaction.Nonce == "" {
		return OIDCCallback{}, providerResponseRejected("nonce_mismatch")
	}
	if request.PKCEVerifier == "" {
		return OIDCCallback{}, providerResponseRejected("code_exchange_failed")
	}
	clientID, apiErr := requiredProviderValue(request.Provider.ClientID, "audience_mismatch")
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}
	clientSecret, apiErr := resolveOIDCClientSecret(request.Provider, request.Env)
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}
	tokenEndpoint, apiErr := requiredProviderValue(request.Provider.TokenEndpoint, "code_exchange_failed")
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}
	authorizationEndpoint, apiErr := requiredProviderValue(request.Provider.AuthorizationEndpoint, "code_exchange_failed")
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}
	issuer, apiErr := requiredProviderValue(request.Provider.Issuer, "issuer_mismatch")
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}

	jwksURI, apiErr := requiredProviderValue(request.Provider.JWKSURI, "signature_invalid")
	if apiErr != nil {
		return OIDCCallback{}, apiErr
	}
	for _, endpoint := range []string{issuer, authorizationEndpoint, tokenEndpoint, jwksURI} {
		if !validHTTPSProviderURL(endpoint) {
			return OIDCCallback{}, providerResponseRejected("signature_invalid")
		}
	}
	client, closeClient, err := providerHTTPClient(jwksURI, verifierPolicy.rootCertificatePath, issuer, tokenEndpoint, authorizationEndpoint)
	if err != nil {
		return OIDCCallback{}, providerResponseRejected("signature_invalid")
	}
	defer closeClient()
	ctx = oidc.ClientContext(ctx, client)

	oauthConfig := oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint: oauth2.Endpoint{
			AuthURL:  authorizationEndpoint,
			TokenURL: tokenEndpoint,
		},
		RedirectURL: OIDCRedirectURL(request.PublicOrigin, request.Provider.ProviderKey),
		Scopes:      append([]string{"openid"}, request.Provider.AdditionalScopes...),
	}
	token, err := oauthConfig.Exchange(ctx, code, oauth2.VerifierOption(request.PKCEVerifier))
	if err != nil {
		return OIDCCallback{}, providerResponseRejected("code_exchange_failed")
	}
	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok || rawIDToken == "" {
		return OIDCCallback{}, providerResponseRejected("missing_required_field")
	}

	if admitOIDCToken(rawIDToken) != nil {
		return OIDCCallback{}, providerResponseRejected("signature_invalid")
	}
	provider, err := oidc.NewProvider(ctx, issuer)
	if err != nil {
		return OIDCCallback{}, providerResponseRejected(classifyOIDCDiscoveryError(err))
	}
	var discovery oidc.ProviderConfig
	if provider.Claims(&discovery) != nil || discovery.JWKSURL != jwksURI || discovery.TokenURL != tokenEndpoint || discovery.AuthURL != authorizationEndpoint {
		return OIDCCallback{}, providerResponseRejected("signature_invalid")
	}
	verifier := oidc.NewVerifier(issuer, oidcPolicyKeySet{client: client, endpoint: jwksURI}, &oidc.Config{
		ClientID:             clientID,
		SupportedSigningAlgs: []string{oidc.RS256, oidc.PS256, oidc.ES256},
		Now: func() time.Time {
			return request.Now.UTC()
		},
	})
	idToken, err := verifier.Verify(ctx, rawIDToken)
	if err != nil {
		return OIDCCallback{}, providerResponseRejected(classifyOIDCVerificationError(err))
	}
	if idToken.Nonce != *request.Transaction.Nonce {
		return OIDCCallback{}, providerResponseRejected("nonce_mismatch")
	}
	if idToken.Subject == "" {
		return OIDCCallback{}, providerIdentityRejected("subject_missing")
	}
	return OIDCCallback{State: state, Nonce: idToken.Nonce, ProviderSubject: idToken.Subject}, nil
}

func OIDCRedirectURL(publicOrigin string, providerKey string) string {
	return strings.TrimRight(publicOrigin, "/") + "/api/v1/auth/oidc/" + url.PathEscape(providerKey) + "/callback"
}

func SAMLACSURL(publicOrigin string, providerKey string) string {
	return strings.TrimRight(publicOrigin, "/") + "/api/v1/auth/saml/" + url.PathEscape(providerKey) + "/acs"
}

func BuildBeginRedirect(provider authn.EnterpriseAuthProviderRecord, publicOrigin string, transaction authn.EnterpriseAuthTransactionRecord, pkceVerifier string, now time.Time) (BeginRedirect, error) {
	if now.IsZero() {
		return BeginRedirect{}, errMissingClock
	}
	switch provider.ProviderType {
	case "oidc":
		if transaction.State == nil || transaction.Nonce == nil {
			return BeginRedirect{}, errors.New("enterprise auth OIDC transaction missing state or nonce")
		}
		clientID, err := requiredString(provider.ClientID, "missing OIDC client_id")
		if err != nil {
			return BeginRedirect{}, err
		}
		authURL, err := requiredString(provider.AuthorizationEndpoint, "missing OIDC authorization endpoint")
		if err != nil {
			return BeginRedirect{}, err
		}
		tokenURL, err := requiredString(provider.TokenEndpoint, "missing OIDC token endpoint")
		if err != nil {
			return BeginRedirect{}, err
		}
		config := oauth2.Config{
			ClientID: clientID,
			Endpoint: oauth2.Endpoint{
				AuthURL:  authURL,
				TokenURL: tokenURL,
			},
			RedirectURL: OIDCRedirectURL(publicOrigin, provider.ProviderKey),
			Scopes:      append([]string{"openid"}, provider.AdditionalScopes...),
		}
		return BeginRedirect{
			URL: config.AuthCodeURL(
				*transaction.State,
				oauth2.S256ChallengeOption(pkceVerifier),
				oauth2.SetAuthURLParam("nonce", *transaction.Nonce),
			),
		}, nil
	case "saml":
		if transaction.RelayState == nil {
			return BeginRedirect{}, errors.New("enterprise auth SAML transaction missing relay state")
		}
		return buildSAMLRedirect(provider, publicOrigin, transaction, now)
	default:
		return BeginRedirect{}, fmt.Errorf("unsupported enterprise auth provider type %q", provider.ProviderType)
	}
}

func verifierUnavailable() *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusConflict,
		Code:    "provider_response_rejected",
		Message: "enterprise auth verifier is not configured",
		Details: map[string]any{"reason_code": "signature_invalid"},
	}
}

func requiredProviderValue(value *string, reasonCode string) (string, *httpapi.APIError) {
	if value == nil || *value == "" {
		return "", providerResponseRejected(reasonCode)
	}
	return *value, nil
}

func requiredString(value *string, message string) (string, error) {
	if value == nil || *value == "" {
		return "", errors.New(message)
	}
	return *value, nil
}

func resolveOIDCClientSecret(provider authn.EnterpriseAuthProviderRecord, env map[string]string) (string, *httpapi.APIError) {
	if provider.ClientSecretRefKind == nil || *provider.ClientSecretRefKind != "env" || provider.ClientSecretRefName == nil || *provider.ClientSecretRefName == "" {
		return "", providerResponseRejected("code_exchange_failed")
	}
	value, ok := lookupEnv(env, secretRefEnvName(*provider.ClientSecretRefName))
	if !ok || value == "" {
		return "", providerResponseRejected("code_exchange_failed")
	}
	return value, nil
}

func providerResponseRejected(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "provider_response_rejected", Details: map[string]any{"reason_code": normalizeProviderResponseReason(reasonCode)}}
}

func providerIdentityRejected(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{Status: http.StatusConflict, Code: "provider_identity_rejected", Details: map[string]any{"reason_code": normalizeProviderIdentityReason(reasonCode)}}
}

var providerResponseReasonRegistry = map[string]struct{}{
	"missing_required_field": {},
	"state_mismatch":         {},
	"relay_state_mismatch":   {},
	"nonce_mismatch":         {},
	"code_exchange_failed":   {},
	"issuer_mismatch":        {},
	"audience_mismatch":      {},
	"signature_invalid":      {},
	"assertion_expired":      {},
}

var providerIdentityReasonRegistry = map[string]struct{}{
	"subject_missing": {},
	"no_linked_user":  {},
	"ambiguous_link":  {},
	"inactive_user":   {},
}

func normalizeProviderResponseReason(reasonCode string) string {
	if _, ok := providerResponseReasonRegistry[reasonCode]; ok {
		return reasonCode
	}
	return "signature_invalid"
}

func normalizeProviderIdentityReason(reasonCode string) string {
	if _, ok := providerIdentityReasonRegistry[reasonCode]; ok {
		return reasonCode
	}
	return "no_linked_user"
}

func classifyOIDCDiscoveryError(err error) string {
	var issuerMismatch *oidc.IssuerMismatchError
	if errors.As(err, &issuerMismatch) {
		return "issuer_mismatch"
	}
	return "signature_invalid"
}

func classifyOIDCVerificationError(err error) string {
	var expired *oidc.TokenExpiredError
	if errors.As(err, &expired) {
		return "assertion_expired"
	}
	message := err.Error()
	switch {
	case strings.Contains(message, "issued by a different provider"):
		return "issuer_mismatch"
	case strings.Contains(message, "expected audience"), strings.Contains(message, "clientID must be provided"):
		return "audience_mismatch"
	default:
		return "signature_invalid"
	}
}

func lookupEnv(env map[string]string, key string) (string, bool) {
	if env != nil {
		value, ok := env[key]
		return value, ok
	}
	return os.LookupEnv(key)
}

func secretRefEnvName(name string) string {
	return "CARTULARY_SECRET_" + normalizedSecretRefSuffix(name)
}

func normalizedSecretRefSuffix(name string) string {
	var builder strings.Builder
	previousUnderscore := false
	for _, r := range name {
		var next rune
		switch {
		case r >= 'a' && r <= 'z':
			next = r - ('a' - 'A')
		case r >= 'A' && r <= 'Z':
			next = r
		case r >= '0' && r <= '9':
			next = r
		default:
			next = '_'
		}
		if next == '_' {
			if builder.Len() == 0 || previousUnderscore {
				previousUnderscore = true
				continue
			}
			previousUnderscore = true
			builder.WriteRune(next)
			continue
		}
		previousUnderscore = false
		builder.WriteRune(next)
	}
	return strings.Trim(builder.String(), "_")
}
