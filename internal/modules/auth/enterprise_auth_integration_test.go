package auth_test

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/auditassert"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/securityassert"
)

func TestEnterpriseAuthProviderOIDC_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assertEnterpriseCompletionAdmission(t, runtime, "oidc")
	server, db := startEnterpriseServer(t, runtime, "extension_profile-enterprise-oidc")
	defer db.Close()

	userID := seedLocalUser(t, db, "oidc.enterprise@example.test", "OIDC Enterprise", "EnterpriseOIDC1!", false)
	localLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "oidc.enterprise@example.test", "EnterpriseOIDC1!", nil)
	providerID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "corp-oidc",
		Type:        "oidc",
		Name:        "Corporate OIDC",
		Enabled:     true,
		Interactive: true,
	})
	seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "alpha-saml",
		Type:        "saml",
		Name:        "Alpha SAML",
		Enabled:     true,
		Interactive: true,
	})
	seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "corp-oidc-b",
		Type:        "oidc",
		Name:        "Corporate OIDC",
		Enabled:     true,
		Interactive: true,
	})
	otherProviderID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "other-oidc",
		Type:        "oidc",
		Name:        "Other OIDC",
		Enabled:     true,
		Interactive: true,
	})
	seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "disabled-oidc",
		Type:        "oidc",
		Name:        "Disabled OIDC",
		Enabled:     false,
		Interactive: true,
	})
	seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "hidden-oidc",
		Type:        "oidc",
		Name:        "Hidden OIDC",
		Enabled:     true,
		Interactive: false,
	})
	seedEnterpriseBinding(t, db, userID, providerID, "Subject-Exact-001", userID)

	listResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/providers", nil)
	listBody := httptestx.RequireSuccessEnvelope(t, listResp, http.StatusOK)
	providers := listBody["data"].(map[string]any)["providers"].([]any)
	if len(providers) != 4 {
		t.Fatalf("expected only enabled interactive providers, got %#v", providers)
	}
	wantProviderKeys := []string{"alpha-saml", "corp-oidc", "corp-oidc-b", "other-oidc"}
	for index, raw := range providers {
		got := raw.(map[string]any)
		requireExactMapKeys(t, got, "display_name", "provider_key", "provider_type")
		if got["provider_key"] != wantProviderKeys[index] {
			t.Fatalf("provider discovery order mismatch at %d: got %#v want %q", index, got, wantProviderKeys[index])
		}
	}
	requireJSONDoesNotContain(t, listBody, "client_secret", "issuer", "audience", "claim_map", "authorization_endpoint", "private_key")

	pagedList := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/providers?limit=1", nil)
	requireErrorReason(t, pagedList, http.StatusBadRequest, "invalid_pagination_request", "pagination_not_supported")

	badBeginObject := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", "not-object")
	requireErrorReason(t, badBeginObject, http.StatusBadRequest, "invalid_enterprise_auth_request", "request_not_object")

	badBeginDuplicate := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", `{"return_to":"/one","return_to":"/two"}`)
	requireErrorReason(t, badBeginDuplicate, http.StatusBadRequest, "invalid_enterprise_auth_request", "request_not_object")

	badBeginTrailing := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", `{"return_to":"/"}{}`)
	requireErrorReason(t, badBeginTrailing, http.StatusBadRequest, "invalid_enterprise_auth_request", "request_not_object")

	badBeginField := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", map[string]any{
		"client_txn_id": "forbidden",
	})
	requireErrorReason(t, badBeginField, http.StatusBadRequest, "invalid_enterprise_auth_request", "unknown_field")

	for _, returnTo := range []any{"", "https://evil.example.test/callback", "//evil.example.test/callback", "/safe#fragment", "relative/path"} {
		beginResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", map[string]any{"return_to": returnTo})
		requireErrorReason(t, beginResp, http.StatusBadRequest, "invalid_enterprise_auth_request", "return_to_not_allowed")
	}

	defaultBegin := beginEnterpriseAuthWithBody(t, server, "corp-oidc", map[string]any{})
	nullBegin := beginEnterpriseAuthWithBody(t, server, "corp-oidc", map[string]any{"return_to": nil})
	defaultRedirect := parseEnterpriseRedirect(t, defaultBegin.redirectURL)
	nullRedirect := parseEnterpriseRedirect(t, nullBegin.redirectURL)
	if defaultRedirect.Query().Get("state") == nullRedirect.Query().Get("state") || defaultBegin.cookie.Value == nullBegin.cookie.Value {
		t.Fatalf("provider begin must mint fresh non-idempotent transactions")
	}
	nullCallbackResp := doNoRedirect(
		t,
		http.MethodGet,
		oidcCallbackURL(server, "corp-oidc", nullRedirect.Query().Get("state"), nullRedirect.Query().Get("nonce"), "valid-code", "Subject-Exact-001"),
		nil,
		httptestx.WithCookies(nullBegin.cookie),
	)
	if nullCallbackResp.StatusCode != http.StatusSeeOther || nullCallbackResp.Header.Get("Location") != "/" {
		t.Fatalf("null return_to must normalize to root, got status=%d location=%q", nullCallbackResp.StatusCode, nullCallbackResp.Header.Get("Location"))
	}

	beginResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/corp-oidc/begin", map[string]any{
		"return_to": "/?incident_id=abc",
	})
	beginBody := httptestx.RequireSuccessEnvelope(t, beginResp, http.StatusOK)
	beginData := beginBody["data"].(map[string]any)
	if beginData["provider_key"] != "corp-oidc" || beginData["provider_type"] != "oidc" {
		t.Fatalf("unexpected begin response: %#v", beginData)
	}
	if _, ok := beginData["auth_transaction_id"]; ok {
		t.Fatalf("begin response must not expose public transaction ids: %#v", beginData)
	}
	enterpriseCookie := requireEnterpriseAuthCookie(t, beginResp.Cookies())
	redirectURL := parseEnterpriseRedirect(t, beginData["redirect_url"].(string))
	state := redirectURL.Query().Get("state")
	nonce := redirectURL.Query().Get("nonce")
	if state == "" || nonce == "" {
		t.Fatalf("begin redirect missing OIDC state/nonce: %s", redirectURL.String())
	}

	callbackResp := doNoRedirect(t, http.MethodGet, oidcCallbackURL(server, "corp-oidc", state, nonce, "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(enterpriseCookie))
	if callbackResp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected OIDC callback 303, got %d body=%#v", callbackResp.StatusCode, httptestx.ReadJSONBody(t, callbackResp))
	}
	if location := callbackResp.Header.Get("Location"); location != "/?incident_id=abc" {
		t.Fatalf("unexpected callback location: got %q", location)
	}
	authCookies := authcookietest.RequireAuthCookies(t, callbackResp.Cookies())

	sessionResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(authCookies.Session))
	sessionBody := httptestx.RequireSuccessEnvelope(t, sessionResp, http.StatusOK)
	sessionData := sessionBody["data"].(map[string]any)
	if sessionData["user_id"] != userID || sessionData["provider_type"] != "oidc" {
		t.Fatalf("enterprise callback did not converge to same session resource: %#v", sessionData)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text = $1 AND provider_type = 'oidc' AND auth_binding_id IS NOT NULL AND revoked_at IS NULL`, userID); got == 0 {
		t.Fatalf("OIDC callback session must preserve binding attribution in user_sessions")
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM users WHERE email = 'oidc.enterprise@example.test'`); got != 1 {
		t.Fatalf("OIDC callback must not JIT-create users, got %d rows", got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships WHERE user_id::text = $1`, userID); got != 0 {
		t.Fatalf("OIDC callback must not provision incident memberships, got %d rows", got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE last_auth_at IS NOT NULL`); got != 1 {
		t.Fatalf("expected last_auth_at on resolved active binding, got %d", got)
	}

	incident := createIncidentResource(t, server, localLogin.Session, localLogin.CSRF, map[string]any{
		"client_txn_id": "txn-enterprise-audit-lineage-create",
		"incident_key":  "IR-EAUTH-LINEAGE",
		"title":         "Enterprise Auth Lineage",
	})
	incidentID := incident["incident_id"].(string)
	lineagePatch := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPatch,
		server.HTTP.URL+"/api/v1/incidents/"+incidentID,
		map[string]any{
			"base_incident_version": 1,
			"tlp":                   "TLP:AMBER",
		},
		httptestx.WithCookies(authCookies.Session, authCookies.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, authCookies.CSRF.Value),
	)
	lineageData := httptestx.RequireSuccessEnvelope(t, lineagePatch, http.StatusOK)["data"].(map[string]any)
	if lineageData["updated_by_user_id"] != userID {
		t.Fatalf("enterprise login must preserve existing incident attribution user_id, got %#v", lineageData)
	}

	replayResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", state, nonce, "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(enterpriseCookie))
	requireErrorReason(t, replayResp, http.StatusConflict, "enterprise_auth_transaction_rejected", "already_used")
	requireNoSessionCookie(t, replayResp)

	missingStateBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	missingStateURL := parseEnterpriseRedirect(t, missingStateBegin.redirectURL)
	missingStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", "", missingStateURL.Query().Get("nonce"), "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(missingStateBegin.cookie))
	requireErrorReason(t, missingStateResp, http.StatusConflict, "provider_response_rejected", "missing_required_field")
	requireNoSessionCookie(t, missingStateResp)

	badCodeBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	badCodeURL := parseEnterpriseRedirect(t, badCodeBegin.redirectURL)
	badCodeResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", badCodeURL.Query().Get("state"), badCodeURL.Query().Get("nonce"), "invalid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(badCodeBegin.cookie))
	requireErrorReason(t, badCodeResp, http.StatusConflict, "provider_response_rejected", "code_exchange_failed")
	requireNoSessionCookie(t, badCodeResp)

	badStateBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	badStateURL := parseEnterpriseRedirect(t, badStateBegin.redirectURL)
	badStateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", "wrong-state", badStateURL.Query().Get("nonce"), "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(badStateBegin.cookie))
	requireErrorReason(t, badStateResp, http.StatusConflict, "provider_response_rejected", "state_mismatch")
	requireNoSessionCookie(t, badStateResp)

	badNonceBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	badNonceURL := parseEnterpriseRedirect(t, badNonceBegin.redirectURL)
	badNonceResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", badNonceURL.Query().Get("state"), "wrong-nonce", "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(badNonceBegin.cookie))
	requireErrorReason(t, badNonceResp, http.StatusConflict, "provider_response_rejected", "nonce_mismatch")
	requireNoSessionCookie(t, badNonceResp)

	mismatchBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	mismatchURL := parseEnterpriseRedirect(t, mismatchBegin.redirectURL)
	mismatchResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "other-oidc", mismatchURL.Query().Get("state"), mismatchURL.Query().Get("nonce"), "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(mismatchBegin.cookie))
	requireErrorReason(t, mismatchResp, http.StatusConflict, "enterprise_auth_transaction_rejected", "provider_mismatch")
	requireNoSessionCookie(t, mismatchResp)

	issuedAt := time.Now().UTC().Truncate(time.Microsecond)
	appserver.SetClockFixed(t, server, issuedAt)
	expiredBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	if !expiredBegin.expiresAt.After(issuedAt) || expiredBegin.expiresAt.After(issuedAt.Add(10*time.Minute)) {
		t.Fatal("enterprise transaction expiry must be positive and no later than ten minutes after creation")
	}
	expiredURL := parseEnterpriseRedirect(t, expiredBegin.redirectURL)
	appserver.SetClockFixed(t, server, expiredBegin.expiresAt)
	expiredResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", expiredURL.Query().Get("state"), expiredURL.Query().Get("nonce"), "valid-code", "Subject-Exact-001"), nil, httptestx.WithCookies(expiredBegin.cookie))
	requireErrorReason(t, expiredResp, http.StatusConflict, "enterprise_auth_transaction_rejected", "expired")
	requireNoSessionCookie(t, expiredResp)

	noLinkBegin := beginEnterpriseAuth(t, server, "corp-oidc")
	noLinkURL := parseEnterpriseRedirect(t, noLinkBegin.redirectURL)
	beforeUsers := queryCount(t, db, `SELECT COUNT(*) FROM users`)
	beforeBindings := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings`)
	beforeMemberships := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships`)
	noLinkResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-oidc", noLinkURL.Query().Get("state"), noLinkURL.Query().Get("nonce"), "valid-code", "missing-subject"), nil, httptestx.WithCookies(noLinkBegin.cookie))
	requireErrorReason(t, noLinkResp, http.StatusConflict, "provider_identity_rejected", "no_linked_user")
	requireNoSessionCookie(t, noLinkResp)
	if got := queryCount(t, db, `SELECT COUNT(*) FROM users`); got != beforeUsers {
		t.Fatalf("unknown OIDC subject must not create users, before=%d after=%d", beforeUsers, got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings`); got != beforeBindings {
		t.Fatalf("unknown OIDC subject must not create auth bindings, before=%d after=%d", beforeBindings, got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships`); got != beforeMemberships {
		t.Fatalf("OIDC claims must not create incident memberships, before=%d after=%d", beforeMemberships, got)
	}

	inactiveUserID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "oidc.inactive@example.test", DisplayName: "Inactive OIDC", Disabled: true}).ID.String()
	seedEnterpriseBinding(t, db, inactiveUserID, otherProviderID, "inactive-subject", userID)
	inactiveBegin := beginEnterpriseAuth(t, server, "other-oidc")
	inactiveURL := parseEnterpriseRedirect(t, inactiveBegin.redirectURL)
	inactiveResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "other-oidc", inactiveURL.Query().Get("state"), inactiveURL.Query().Get("nonce"), "valid-code", "inactive-subject"), nil, httptestx.WithCookies(inactiveBegin.cookie))
	requireErrorReason(t, inactiveResp, http.StatusConflict, "provider_identity_rejected", "inactive_user")
	requireNoSessionCookie(t, inactiveResp)
}

func TestEnterpriseSAMLACS_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assertEnterpriseCompletionAdmission(t, runtime, "saml")
	server, db := startEnterpriseServer(t, runtime, "extension_profile-enterprise-saml")
	defer db.Close()

	userID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "saml.enterprise@example.test", DisplayName: "SAML Enterprise"}).ID.String()
	providerID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "corp-saml",
		Type:        "saml",
		Name:        "Corporate SAML",
		Enabled:     true,
		Interactive: true,
		Issuer:      "https://idp.example.test",
		Audience:    "cartulary-sp",
	})
	otherProviderID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "other-saml",
		Type:        "saml",
		Name:        "Other SAML",
		Enabled:     true,
		Interactive: true,
		Issuer:      "https://idp.example.test",
		Audience:    "cartulary-sp",
	})
	_ = otherProviderID
	seedEnterpriseBinding(t, db, userID, providerID, "saml-subject-001", userID)

	begin := beginEnterpriseAuth(t, server, "corp-saml")
	redirectURL := parseEnterpriseRedirect(t, begin.redirectURL)
	relayState := redirectURL.Query().Get("RelayState")
	if relayState == "" {
		t.Fatalf("SAML begin redirect missing RelayState: %s", redirectURL.String())
	}
	assertion := fakeSAMLResponse(t, map[string]any{
		"subject":         "saml-subject-001",
		"issuer":          "https://idp.example.test",
		"audience":        "cartulary-sp",
		"signature_valid": true,
		"expires_at":      time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	})
	acsResp := doFormNoRedirect(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"RelayState":   []string{relayState},
		"SAMLResponse": []string{assertion},
	})
	if acsResp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected SAML ACS 303, got %d body=%#v", acsResp.StatusCode, httptestx.ReadJSONBody(t, acsResp))
	}
	if hasCookie(acsResp.Cookies(), "cartulary_session") {
		t.Fatalf("SAML ACS must not issue the session directly: %#v", acsResp.Cookies())
	}
	completionLocation := acsResp.Header.Get("Location")
	if !strings.HasPrefix(completionLocation, "/api/v1/auth/saml/corp-saml/acs/complete?completion=") {
		t.Fatalf("unexpected SAML completion redirect: %q", completionLocation)
	}

	noCookieCompletion := doNoRedirect(t, http.MethodGet, server.HTTP.URL+completionLocation, nil)
	requireErrorReason(t, noCookieCompletion, http.StatusConflict, "enterprise_auth_transaction_rejected", "browser_binding_mismatch")
	requireNoSessionCookie(t, noCookieCompletion)

	wrongCompletion := doNoRedirect(t, http.MethodGet, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs/complete?completion=wrong", nil, httptestx.WithCookies(begin.cookie))
	requireErrorReason(t, wrongCompletion, http.StatusConflict, "enterprise_auth_transaction_rejected", "completion_mismatch")
	requireNoSessionCookie(t, wrongCompletion)

	completionResp := doNoRedirect(t, http.MethodGet, server.HTTP.URL+completionLocation, nil, httptestx.WithCookies(begin.cookie))
	if completionResp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected SAML completion 303, got %d body=%#v", completionResp.StatusCode, httptestx.ReadJSONBody(t, completionResp))
	}
	authCookies := authcookietest.RequireAuthCookies(t, completionResp.Cookies())
	sessionResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(authCookies.Session))
	sessionData := httptestx.RequireSuccessEnvelope(t, sessionResp, http.StatusOK)["data"].(map[string]any)
	if sessionData["provider_type"] != "saml" || sessionData["user_id"] != userID {
		t.Fatalf("unexpected SAML session data: %#v", sessionData)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text = $1 AND provider_type = 'saml' AND auth_binding_id IS NOT NULL AND revoked_at IS NULL`, userID); got == 0 {
		t.Fatalf("SAML callback session must preserve binding attribution in user_sessions")
	}

	replayResp := doNoRedirect(t, http.MethodGet, server.HTTP.URL+completionLocation, nil, httptestx.WithCookies(begin.cookie))
	requireErrorReason(t, replayResp, http.StatusConflict, "enterprise_auth_transaction_rejected", "already_used")
	requireNoSessionCookie(t, replayResp)

	failBegin := beginEnterpriseAuth(t, server, "corp-saml")
	failURL := parseEnterpriseRedirect(t, failBegin.redirectURL)
	badAssertion := fakeSAMLResponse(t, map[string]any{
		"subject":         "saml-subject-001",
		"issuer":          "https://idp.example.test",
		"audience":        "cartulary-sp",
		"signature_valid": false,
		"expires_at":      time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
	})
	badACS := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"RelayState":   []string{failURL.Query().Get("RelayState")},
		"SAMLResponse": []string{badAssertion},
	})
	requireErrorReason(t, badACS, http.StatusConflict, "provider_response_rejected", "signature_invalid")
	requireNoSessionCookie(t, badACS)

	idpInitiated := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"SAMLResponse": []string{assertion},
	})
	requireErrorReason(t, idpInitiated, http.StatusConflict, "enterprise_auth_transaction_rejected", "not_found")
	requireNoSessionCookie(t, idpInitiated)

	for _, tc := range []struct {
		name      string
		assertion map[string]any
		code      string
		reason    string
	}{
		{
			name: "issuer",
			assertion: map[string]any{
				"subject":         "saml-subject-001",
				"issuer":          "https://wrong-idp.example.test",
				"audience":        "cartulary-sp",
				"signature_valid": true,
				"expires_at":      time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
			},
			code:   "provider_response_rejected",
			reason: "issuer_mismatch",
		},
		{
			name: "audience",
			assertion: map[string]any{
				"subject":         "saml-subject-001",
				"issuer":          "https://idp.example.test",
				"audience":        "wrong-sp",
				"signature_valid": true,
				"expires_at":      time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
			},
			code:   "provider_response_rejected",
			reason: "audience_mismatch",
		},
		{
			name: "expired_assertion",
			assertion: map[string]any{
				"subject":         "saml-subject-001",
				"issuer":          "https://idp.example.test",
				"audience":        "cartulary-sp",
				"signature_valid": true,
				"expires_at":      time.Now().UTC().Add(-time.Hour).Format(time.RFC3339),
			},
			code:   "provider_response_rejected",
			reason: "assertion_expired",
		},
		{
			name: "missing_subject",
			assertion: map[string]any{
				"issuer":          "https://idp.example.test",
				"audience":        "cartulary-sp",
				"signature_valid": true,
				"expires_at":      time.Now().UTC().Add(time.Hour).Format(time.RFC3339),
			},
			code:   "provider_identity_rejected",
			reason: "subject_missing",
		},
	} {
		testBegin := beginEnterpriseAuth(t, server, "corp-saml")
		testURL := parseEnterpriseRedirect(t, testBegin.redirectURL)
		resp := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
			"RelayState":   []string{testURL.Query().Get("RelayState")},
			"SAMLResponse": []string{fakeSAMLResponse(t, tc.assertion)},
		})
		requireErrorReason(t, resp, http.StatusConflict, tc.code, tc.reason)
		requireNoSessionCookie(t, resp)
	}

	missingResponseBegin := beginEnterpriseAuth(t, server, "corp-saml")
	missingResponseURL := parseEnterpriseRedirect(t, missingResponseBegin.redirectURL)
	missingResponse := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"RelayState": []string{missingResponseURL.Query().Get("RelayState")},
	})
	requireErrorReason(t, missingResponse, http.StatusConflict, "provider_response_rejected", "missing_required_field")
	requireNoSessionCookie(t, missingResponse)

	relayMismatchBegin := beginEnterpriseAuth(t, server, "corp-saml")
	relayMismatchResp := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"RelayState":   []string{"wrong-relay-state"},
		"SAMLResponse": []string{assertion},
	})
	_ = relayMismatchBegin
	requireErrorReason(t, relayMismatchResp, http.StatusConflict, "provider_response_rejected", "relay_state_mismatch")
	requireNoSessionCookie(t, relayMismatchResp)

	providerMismatchBegin := beginEnterpriseAuth(t, server, "corp-saml")
	providerMismatchURL := parseEnterpriseRedirect(t, providerMismatchBegin.redirectURL)
	providerMismatchResp := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/other-saml/acs", url.Values{
		"RelayState":   []string{providerMismatchURL.Query().Get("RelayState")},
		"SAMLResponse": []string{assertion},
	})
	requireErrorReason(t, providerMismatchResp, http.StatusConflict, "enterprise_auth_transaction_rejected", "provider_mismatch")
	requireNoSessionCookie(t, providerMismatchResp)

	issuedAt := time.Now().UTC().Truncate(time.Microsecond)
	appserver.SetClockFixed(t, server, issuedAt)
	expiredBegin := beginEnterpriseAuth(t, server, "corp-saml")
	if !expiredBegin.expiresAt.After(issuedAt) || expiredBegin.expiresAt.After(issuedAt.Add(10*time.Minute)) {
		t.Fatal("enterprise transaction expiry must be positive and no later than ten minutes after creation")
	}
	expiredURL := parseEnterpriseRedirect(t, expiredBegin.redirectURL)
	appserver.SetClockFixed(t, server, expiredBegin.expiresAt)
	expiredACS := doForm(t, server.HTTP.URL+"/api/v1/auth/saml/corp-saml/acs", url.Values{
		"RelayState":   []string{expiredURL.Query().Get("RelayState")},
		"SAMLResponse": []string{assertion},
	})
	requireErrorReason(t, expiredACS, http.StatusConflict, "enterprise_auth_transaction_rejected", "expired")
	requireNoSessionCookie(t, expiredACS)
}

func TestEnterpriseAuthBindingLifecycle_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	server, db := startEnterpriseServer(t, runtime, "extension_profile-enterprise-bindings")
	defer db.Close()

	adminID := seedLocalUserFlags(t, db, "enterprise.admin@example.test", "Enterprise Admin", "EnterpriseAdmin1!", false, true, true)
	targetID := seedLocalUser(t, db, "binding.target@example.test", "Binding Target", "BindingTarget1!", false)
	otherID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "binding.other@example.test", DisplayName: "Binding Other"}).ID.String()
	caseVariantID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "binding.case@example.test", DisplayName: "Binding Case"}).ID.String()
	spaceVariantID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "binding.space@example.test", DisplayName: "Binding Space"}).ID.String()
	conflictTargetID := flowtest.SeedActor(t, db, flowtest.ActorAttributes{Email: "binding.conflict@example.test", DisplayName: "Binding Conflict"}).ID.String()
	incidentAdminID := seedLocalUserFlags(t, db, "enterprise.incident.admin@example.test", "Enterprise Incident Admin", "EnterpriseIncidentAdmin1!", false, false, true)
	providerID := seedEnterpriseProvider(t, db, enterpriseProviderSeed{
		Key:         "corp-bind",
		Type:        "oidc",
		Name:        "Corporate Bind",
		Enabled:     false,
		Interactive: false,
	})
	adminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "enterprise.admin@example.test", "EnterpriseAdmin1!", nil)
	incidentAdminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "enterprise.incident.admin@example.test", "EnterpriseIncidentAdmin1!", nil)

	incident := createIncidentResource(t, server, adminLogin.Session, adminLogin.CSRF, map[string]any{
		"client_txn_id": "txn-enterprise-binding-scope-incident",
		"incident_key":  "IR-EAUTH-BIND",
		"title":         "Enterprise Binding Scope",
	})
	createIncidentMembership(t, server, incident["incident_id"].(string), adminLogin.Session, adminLogin.CSRF, map[string]any{
		"client_txn_id": "txn-enterprise-binding-scope-membership",
		"email":         "enterprise.incident.admin@example.test",
		"role":          "admin",
	})
	if got := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships WHERE user_id::text = $1 AND role = 'admin'`, incidentAdminID); got != 1 {
		t.Fatalf("expected incident admin setup, got %d memberships", got)
	}

	incidentAdminDenied := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-incident-admin-denied",
		"provider_key":      "corp-bind",
		"provider_subject":  "DeniedSubject",
	}, httptestx.WithCookies(incidentAdminLogin.Session, incidentAdminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, incidentAdminLogin.CSRF.Value))
	httptestx.RequireErrorEnvelope(t, incidentAdminDenied, http.StatusForbidden, "authorization_denied")

	targetNonAdminLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "binding.target@example.test", "BindingTarget1!", nil)
	nonAdminDenied := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-non-admin-denied",
		"provider_key":      "corp-bind",
		"provider_subject":  "DeniedSubject",
	}, httptestx.WithCookies(targetNonAdminLogin.Session, targetNonAdminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, targetNonAdminLogin.CSRF.Value))
	httptestx.RequireErrorEnvelope(t, nonAdminDenied, http.StatusForbidden, "authorization_denied")

	for _, tc := range []struct {
		name   string
		body   any
		reason string
	}{
		{name: "request_not_object", body: "not-object", reason: "request_not_object"},
		{name: "unknown_field", body: map[string]any{
			"base_user_version": queryUserVersion(t, db, targetID),
			"client_txn_id":     "txn-create-unknown-field",
			"provider_key":      "corp-bind",
			"provider_subject":  "BindingSubject",
			"extra":             true,
		}, reason: "unknown_field"},
		{name: "missing_required_field", body: map[string]any{
			"base_user_version": queryUserVersion(t, db, targetID),
			"client_txn_id":     "txn-create-missing-subject",
			"provider_key":      "corp-bind",
		}, reason: "missing_required_field"},
		{name: "field_not_nullable", body: map[string]any{
			"base_user_version": queryUserVersion(t, db, targetID),
			"client_txn_id":     "txn-create-null-subject",
			"provider_key":      "corp-bind",
			"provider_subject":  nil,
		}, reason: "field_not_nullable"},
		{name: "non_string_reason", body: map[string]any{
			"base_user_version": queryUserVersion(t, db, targetID),
			"client_txn_id":     "txn-create-non-string-reason",
			"provider_key":      "corp-bind",
			"provider_subject":  "BindingSubject",
			"reason":            true,
		}, reason: "field_not_nullable"},
	} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", tc.body, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
		requireErrorReason(t, resp, http.StatusBadRequest, "invalid_mutation_payload", tc.reason)
	}

	duplicateBindingBody := `{"base_user_version":1,"base_user_version":1,"client_txn_id":"txn-create-duplicate-json","provider_key":"corp-bind","provider_subject":"BindingSubject"}`
	duplicateBinding := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", duplicateBindingBody, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireErrorReason(t, duplicateBinding, http.StatusBadRequest, "invalid_mutation_payload", "request_not_object")

	trailingBindingBody := `{"base_user_version":1,"client_txn_id":"txn-create-trailing-json","provider_key":"corp-bind","provider_subject":"BindingSubject"}{}`
	trailingBinding := httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", trailingBindingBody, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireErrorReason(t, trailingBinding, http.StatusBadRequest, "invalid_mutation_payload", "request_not_object")

	unknownProvider := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-create-unknown-provider",
		"provider_key":      "missing-provider",
		"provider_subject":  "BindingSubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireErrorEnvelope(t, unknownProvider, http.StatusNotFound, "auth_provider_not_found")

	createResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-create-binding",
		"provider_key":      "corp-bind",
		"provider_subject":  "BindingSubject",
		"reason":            "",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	createData := httptestx.RequireSuccessEnvelope(t, createResp, http.StatusCreated)["data"].(map[string]any)
	bindings := createData["auth_bindings"].([]any)
	if len(bindings) != 2 {
		t.Fatalf("safe user must include local plus enterprise binding, got %#v", bindings)
	}
	requireExactMapKeys(t, createData, "auth_bindings", "created_at", "display_name", "email", "is_active", "is_deployment_admin", "last_login_at", "mfa_required", "updated_at", "updated_by_user_id", "user_id", "user_version")
	localBinding := bindings[0].(map[string]any)
	enterpriseBinding := bindings[1].(map[string]any)
	requireExactMapKeys(t, localBinding, "created_at", "provider_key", "provider_type", "username")
	requireExactMapKeys(t, enterpriseBinding, "auth_binding_id", "created_at", "last_auth_at", "provider_key", "provider_subject", "provider_type")
	if localBinding["provider_type"] != "local" || localBinding["username"] != "binding.target@example.test" {
		t.Fatalf("unexpected local binding summary: %#v", localBinding)
	}
	authBindingID := enterpriseBinding["auth_binding_id"].(string)
	if enterpriseBinding["provider_subject"] != "BindingSubject" || enterpriseBinding["provider_type"] != "oidc" {
		t.Fatalf("unexpected enterprise binding summary: %#v", enterpriseBinding)
	}
	if enterpriseBinding["last_auth_at"] != nil {
		t.Fatalf("new binding must not synthesize last_auth_at: %#v", enterpriseBinding)
	}
	requireJSONDoesNotContain(t, createData, "password_hash", "client_secret", "SAMLResponse", "id_token", "access_token")

	replayResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-create-binding",
		"provider_key":      "corp-bind",
		"provider_subject":  "BindingSubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireJSONEquivalent(t, httptestx.RequireSuccessEnvelope(t, replayResp, http.StatusOK)["data"], createData)

	nullReasonReplay := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-create-binding",
		"provider_key":      "corp-bind",
		"provider_subject":  "BindingSubject",
		"reason":            nil,
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireJSONEquivalent(t, httptestx.RequireSuccessEnvelope(t, nullReasonReplay, http.StatusOK)["data"], createData)

	normalizedEmptyReasonReplay := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-create-binding",
		"provider_key":      "corp-bind",
		"provider_subject":  "BindingSubject",
		"reason":            " \t ",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireJSONEquivalent(t, httptestx.RequireSuccessEnvelope(t, normalizedEmptyReasonReplay, http.StatusOK)["data"], createData)

	divergentReplay := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-create-binding",
		"provider_key":      "corp-bind",
		"provider_subject":  "BindingSubjectDivergent",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	divergentBody := httptestx.RequireErrorEnvelope(t, divergentReplay, http.StatusConflict, "client_txn_conflict")
	httptestx.RequireErrorDetail(t, divergentBody, "client_txn_id", "txn-create-binding")

	alreadyLinked := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-create-provider-already-linked",
		"provider_key":      "corp-bind",
		"provider_subject":  "AnotherBindingSubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireErrorReason(t, alreadyLinked, http.StatusConflict, "auth_binding_conflict", "provider_already_linked_for_user")

	seedEnterpriseBinding(t, db, otherID, providerID, "OtherSubject", adminID)
	conflictResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+conflictTargetID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, conflictTargetID),
		"client_txn_id":     "txn-create-conflict",
		"provider_key":      "corp-bind",
		"provider_subject":  "OtherSubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireErrorReason(t, conflictResp, http.StatusConflict, "auth_binding_conflict", "provider_subject_in_use")

	caseVariantResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+caseVariantID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, caseVariantID),
		"client_txn_id":     "txn-create-case-variant",
		"provider_key":      "corp-bind",
		"provider_subject":  "othersubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, caseVariantResp, http.StatusCreated)

	spaceVariantResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+spaceVariantID+"/auth-bindings", map[string]any{
		"base_user_version": queryUserVersion(t, db, spaceVariantID),
		"client_txn_id":     "txn-create-space-variant",
		"provider_key":      "corp-bind",
		"provider_subject":  "OtherSubject ",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, spaceVariantResp, http.StatusCreated)

	initialTargetVersion := queryUserVersion(t, db, targetID)
	sameSubjectResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings/"+authBindingID+"/rotate", map[string]any{
		"base_user_version":    initialTargetVersion,
		"client_txn_id":        "txn-rotate-same-subject",
		"new_provider_subject": "BindingSubject",
		"reason":               "same subject no-op",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	sameSubjectData := httptestx.RequireSuccessEnvelope(t, sameSubjectResp, http.StatusOK)["data"].(map[string]any)
	if sameSubjectData["user_version"] != float64(initialTargetVersion) || queryUserVersion(t, db, targetID) != initialTargetVersion {
		t.Fatalf("same-subject rotate must not advance user version: response=%#v", sameSubjectData)
	}
	sameBindings := sameSubjectData["auth_bindings"].([]any)
	if sameBindings[1].(map[string]any)["auth_binding_id"] != authBindingID {
		t.Fatalf("same-subject rotate must not re-key the binding: %#v", sameBindings)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE user_id::text = $1 AND provider_subject = 'BindingSubject' AND retired_at IS NULL`, targetID); got != 1 {
		t.Fatalf("same-subject rotate must preserve one active binding row, got %d", got)
	}

	targetLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "binding.target@example.test", "BindingTarget1!", nil)
	activeBeforeRotate := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text = $1 AND revoked_at IS NULL`, targetID)
	if activeBeforeRotate == 0 {
		t.Fatal("expected active target session before rotate")
	}
	rotateResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings/"+authBindingID+"/rotate", map[string]any{
		"base_user_version":    queryUserVersion(t, db, targetID),
		"client_txn_id":        "txn-rotate-binding",
		"new_provider_subject": "BindingSubjectRotated",
		"reason":               "  admin rotation  ",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	rotateData := httptestx.RequireSuccessEnvelope(t, rotateResp, http.StatusOK)["data"].(map[string]any)
	rotatedBindings := rotateData["auth_bindings"].([]any)
	if got := rotatedBindings[1].(map[string]any)["provider_subject"]; got != "BindingSubjectRotated" {
		t.Fatalf("rotate did not expose replacement subject: %#v", rotatedBindings)
	}
	revokedAfterRotate := queryCount(t, db, `SELECT COUNT(*) FROM user_sessions WHERE user_id::text = $1 AND revoked_at IS NOT NULL`, targetID)
	if revokedAfterRotate < activeBeforeRotate {
		t.Fatalf("rotate must revoke target sessions, revoked=%d before=%d", revokedAfterRotate, activeBeforeRotate)
	}
	sessionAfterRotate := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(targetLogin.Session))
	httptestx.RequireErrorEnvelope(t, sessionAfterRotate, http.StatusUnauthorized, "session_required")

	newAuthBindingID := rotatedBindings[1].(map[string]any)["auth_binding_id"].(string)
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE id::text = $1 AND retired_at IS NOT NULL AND replaced_by_auth_binding_id::text = $2`, authBindingID, newAuthBindingID); got != 1 {
		t.Fatalf("rotate must retire old row and link replacement, got %d", got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE id::text = $1 AND provider_subject = 'BindingSubjectRotated' AND retired_at IS NULL`, newAuthBindingID); got != 1 {
		t.Fatalf("rotate must create one active replacement row, got %d", got)
	}

	if _, err := db.ExecContext(context.Background(), `UPDATE enterprise_auth_providers SET is_enabled = true, is_interactive = true WHERE id::text = $1`, providerID); err != nil {
		t.Fatalf("enable binding provider for callback validation: %v", err)
	}
	oldSubjectBegin := beginEnterpriseAuth(t, server, "corp-bind")
	oldSubjectURL := parseEnterpriseRedirect(t, oldSubjectBegin.redirectURL)
	oldSubjectResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, oidcCallbackURL(server, "corp-bind", oldSubjectURL.Query().Get("state"), oldSubjectURL.Query().Get("nonce"), "valid-code", "BindingSubject"), nil, httptestx.WithCookies(oldSubjectBegin.cookie))
	requireErrorReason(t, oldSubjectResp, http.StatusConflict, "provider_identity_rejected", "no_linked_user")
	requireNoSessionCookie(t, oldSubjectResp)

	newSubjectBegin := beginEnterpriseAuth(t, server, "corp-bind")
	newSubjectURL := parseEnterpriseRedirect(t, newSubjectBegin.redirectURL)
	newSubjectResp := doNoRedirect(t, http.MethodGet, oidcCallbackURL(server, "corp-bind", newSubjectURL.Query().Get("state"), newSubjectURL.Query().Get("nonce"), "valid-code", "BindingSubjectRotated"), nil, httptestx.WithCookies(newSubjectBegin.cookie))
	if newSubjectResp.StatusCode != http.StatusSeeOther {
		t.Fatalf("expected rotated subject callback success, got %d body=%#v", newSubjectResp.StatusCode, httptestx.ReadJSONBody(t, newSubjectResp))
	}
	newSubjectCookies := authcookietest.RequireAuthCookies(t, newSubjectResp.Cookies())
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE id::text = $1 AND last_auth_at IS NULL`, authBindingID); got != 1 {
		t.Fatalf("old retired binding must not receive last_auth_at, got %d", got)
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE id::text = $1 AND last_auth_at IS NOT NULL`, newAuthBindingID); got != 1 {
		t.Fatalf("replacement binding must receive last_auth_at after callback, got %d", got)
	}

	targetPasswordHashBeforeRetire := queryUserPasswordHash(t, db, targetID)
	targetMembershipsBeforeRetire := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships WHERE user_id::text = $1`, targetID)
	retireBaseVersion := queryUserVersion(t, db, targetID)
	retireResp := httptestx.DoJSON(t, http.DefaultClient, http.MethodDelete, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings/"+newAuthBindingID, map[string]any{
		"base_user_version": retireBaseVersion,
		"client_txn_id":     "txn-retire-binding",
		"reason":            "retire provider",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	retireData := httptestx.RequireSuccessEnvelope(t, retireResp, http.StatusOK)["data"].(map[string]any)
	if got := len(retireData["auth_bindings"].([]any)); got != 1 {
		t.Fatalf("retire must remove enterprise binding from safe user, got %#v", retireData["auth_bindings"])
	}
	requireExactMapKeys(t, retireData["auth_bindings"].([]any)[0].(map[string]any), "created_at", "provider_key", "provider_type", "username")

	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE user_id::text = $1 AND retired_at IS NULL`, targetID); got != 0 {
		t.Fatalf("expected no active enterprise bindings after retire, got %d", got)
	}
	sessionAfterRetire := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(newSubjectCookies.Session))
	httptestx.RequireErrorEnvelope(t, sessionAfterRetire, http.StatusUnauthorized, "session_required")

	retireReplay := httptestx.DoJSON(t, http.DefaultClient, http.MethodDelete, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings/"+newAuthBindingID, map[string]any{
		"base_user_version": retireBaseVersion,
		"client_txn_id":     "txn-retire-binding",
		"reason":            "retire provider",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireJSONEquivalent(t, httptestx.RequireSuccessEnvelope(t, retireReplay, http.StatusOK)["data"], retireData)

	retireAlreadyInactive := httptestx.DoJSON(t, http.DefaultClient, http.MethodDelete, server.HTTP.URL+"/api/v1/users/"+targetID+"/auth-bindings/"+newAuthBindingID, map[string]any{
		"base_user_version": queryUserVersion(t, db, targetID),
		"client_txn_id":     "txn-retire-binding-inactive",
		"reason":            "retire already inactive",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	requireErrorReason(t, retireAlreadyInactive, http.StatusConflict, "auth_binding_conflict", "binding_not_active")

	// Core 01 REQ-01-539..541: a {user_id, auth_binding_id} pair that identifies
	// no current binding target, whether the binding belongs to another user or
	// the user does not exist, fails rotate and retire with 404
	// auth_binding_not_found.
	const absentUserID = "6f1c2d3e-0000-4000-8000-000000000404"
	for _, target := range []struct {
		name, userID string
		baseVersion  any
	}{
		{"foreign binding", otherID, queryUserVersion(t, db, otherID)},
		{"absent user", absentUserID, 1},
	} {
		for _, action := range []struct {
			name, method, path string
			body               map[string]any
		}{
			{"rotate", http.MethodPost, "/auth-bindings/" + authBindingID + "/rotate", map[string]any{"new_provider_subject": "AbsentTargetSubject"}},
			{"retire", http.MethodDelete, "/auth-bindings/" + newAuthBindingID, map[string]any{}},
		} {
			body := map[string]any{"base_user_version": target.baseVersion, "client_txn_id": "txn-binding-target-" + action.name + "-" + strings.ReplaceAll(target.name, " ", "-")}
			for key, value := range action.body {
				body[key] = value
			}
			response := httptestx.DoJSON(t, http.DefaultClient, action.method, server.HTTP.URL+"/api/v1/users/"+target.userID+action.path, body,
				httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			httptestx.RequireErrorEnvelope(t, response, http.StatusNotFound, "auth_binding_not_found")
		}
	}
	// Core 01 REQ-01-118 and REQ-01-538: binding create for a user_id naming no
	// user fails with 404 user_not_found and empty details before any receipt,
	// binding, session or audit effect.
	beforeAbsentCreate := observeUserAdministration(t, db, absentUserID, adminID)
	absentCreate := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/users/"+absentUserID+"/auth-bindings", map[string]any{
		"base_user_version": 1,
		"client_txn_id":     "txn-create-binding-absent-user",
		"provider_key":      "corp-bind",
		"provider_subject":  "AbsentUserSubject",
	}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
	if details := httptestx.RequireErrorDetails(t, httptestx.RequireErrorEnvelope(t, absentCreate, http.StatusNotFound, "user_not_found")); len(details) != 0 {
		t.Fatalf("user_not_found details = %#v, want empty", details)
	}
	beforeAbsentCreate.requireUnchanged(t, observeUserAdministration(t, db, absentUserID, adminID))
	if got := queryCount(t, db, `SELECT COUNT(*) FROM enterprise_auth_bindings WHERE user_id::text = $1`, absentUserID); got != 0 {
		t.Fatalf("binding create for an absent user wrote %d bindings", got)
	}

	if got := queryUserPasswordHash(t, db, targetID); got != targetPasswordHashBeforeRetire {
		t.Fatalf("retire must not mutate local credential hash")
	}
	if got := queryCount(t, db, `SELECT COUNT(*) FROM incident_memberships WHERE user_id::text = $1`, targetID); got != targetMembershipsBeforeRetire {
		t.Fatalf("retire must not mutate incident memberships, before=%d after=%d", targetMembershipsBeforeRetire, got)
	}
	postRetireLocalLogin := flowtest.LoginLocalUser(t, server.HTTP.Client(), server.HTTP.URL, "binding.target@example.test", "BindingTarget1!", nil)
	postRetireSession := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(postRetireLocalLogin.Session, postRetireLocalLogin.CSRF))
	postRetireSessionData := httptestx.RequireSuccessEnvelope(t, postRetireSession, http.StatusOK)["data"].(map[string]any)
	if postRetireSessionData["provider_type"] != "local" || postRetireSessionData["user_id"] != targetID {
		t.Fatalf("local login must remain available after retire: %#v", postRetireSessionData)
	}

	// Replay remains the original committed result even after binding retirement
	// and a new local login. It must not revoke that newly established session.
	type bindingReplayState struct {
		administration userAdministrationObservation
		bindings       string
	}
	observeReplayState := func(t testing.TB) bindingReplayState {
		t.Helper()
		var bindings string
		if err := db.QueryRowContext(context.Background(), `SELECT coalesce(jsonb_agg(to_jsonb(b) ORDER BY id),'[]')::text FROM enterprise_auth_bindings b WHERE user_id::text=$1`, targetID).Scan(&bindings); err != nil {
			t.Fatal("observe binding replay state", err)
		}
		return bindingReplayState{observeUserAdministration(t, db, targetID, adminID), bindings}
	}
	beforeLateReplays := observeReplayState(t)
	for _, replay := range []struct {
		name, method, path string
		body               map[string]any
		original           map[string]any
	}{
		{"create", http.MethodPost, "/auth-bindings", map[string]any{
			"base_user_version": 1, "client_txn_id": "txn-create-binding",
			"provider_key": "corp-bind", "provider_subject": "BindingSubject",
		}, createData},
		{"no-op rotate", http.MethodPost, "/auth-bindings/" + authBindingID + "/rotate", map[string]any{
			"base_user_version": initialTargetVersion, "client_txn_id": "txn-rotate-same-subject",
			"new_provider_subject": "BindingSubject", "reason": "same subject no-op",
		}, sameSubjectData},
		{"rotate", http.MethodPost, "/auth-bindings/" + authBindingID + "/rotate", map[string]any{
			"base_user_version": initialTargetVersion, "client_txn_id": "txn-rotate-binding",
			"new_provider_subject": "BindingSubjectRotated", "reason": "admin rotation",
		}, rotateData},
		{"retire", http.MethodDelete, "/auth-bindings/" + newAuthBindingID, map[string]any{
			"base_user_version": retireBaseVersion, "client_txn_id": "txn-retire-binding",
			"reason": "retire provider",
		}, retireData},
	} {
		t.Run("late original-result replay/"+replay.name, func(t *testing.T) {
			response := httptestx.DoJSON(t, http.DefaultClient, replay.method, server.HTTP.URL+"/api/v1/users/"+targetID+replay.path, replay.body,
				httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value))
			requireJSONEquivalent(t, httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)["data"], replay.original)
			if observeReplayState(t) != beforeLateReplays {
				t.Fatal("binding replay repeated durable or session effects")
			}
			sessionResponse := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, server.HTTP.URL+"/api/v1/auth/session", nil, httptestx.WithCookies(postRetireLocalLogin.Session))
			data := httptestx.RequireSuccessEnvelope(t, sessionResponse, http.StatusOK)["data"].(map[string]any)
			if data["user_id"] != targetID || data["provider_type"] != "local" {
				t.Fatal("binding replay changed the new local session identity")
			}
		})
	}

	secretKeys := enterpriseForbiddenSecretKeys()
	createIDem := lookupRouteIdempotency(t, db, "users.auth_bindings.create", adminID, targetID, "txn-create-binding")
	if createIDem.StatusCode != http.StatusCreated {
		t.Fatalf("unexpected create idempotency status: %#v", createIDem)
	}
	securityassert.RequireSecretSafePayload(t, createIDem.Response, secretKeys)
	requireJSONEquivalent(t, createIDem.Response, createData)
	rotateIDem := lookupRouteIdempotency(t, db, "users.auth_bindings.rotate", adminID, authBindingID, "txn-rotate-binding")
	if rotateIDem.StatusCode != http.StatusOK {
		t.Fatalf("unexpected rotate idempotency status: %#v", rotateIDem)
	}
	securityassert.RequireSecretSafePayload(t, rotateIDem.Response, secretKeys)
	requireJSONEquivalent(t, rotateIDem.Response, rotateData)
	retireIDem := lookupRouteIdempotency(t, db, "users.auth_bindings.retire", adminID, newAuthBindingID, "txn-retire-binding")
	if retireIDem.StatusCode != http.StatusOK {
		t.Fatalf("unexpected retire idempotency status: %#v", retireIDem)
	}
	securityassert.RequireSecretSafePayload(t, retireIDem.Response, secretKeys)
	requireJSONEquivalent(t, retireIDem.Response, retireData)

	events := lookupUserAuditEvents(t, db, targetID)
	createEvent := requireAuditEventBySource(t, events, "users.auth_bindings.create")
	auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
		ActorUserID: createEvent.ActorUserID,
		Source:      createEvent.EventSource,
		ClientTxnID: createEvent.ClientTxnID,
		RequestID:   createEvent.RequestID,
		CreatedAt:   createEvent.CreatedAt,
	}, adminID, "users.auth_bindings.create", "txn-create-binding")
	if createEvent.After["provider_key"] != "corp-bind" || createEvent.After["provider_subject"] != "BindingSubject" || createEvent.After["auth_binding_id"] != authBindingID {
		t.Fatalf("unexpected create audit payload: %#v", createEvent.After)
	}
	if createEvent.After["reason"] != nil {
		t.Fatalf("empty create reason must persist as null, got %#v", createEvent.After)
	}
	securityassert.RequireSecretSafePayload(t, createEvent.After, secretKeys)

	rotateEvent := requireAuditEventBySource(t, events, "users.auth_bindings.rotate")
	auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
		ActorUserID: rotateEvent.ActorUserID,
		Source:      rotateEvent.EventSource,
		ClientTxnID: rotateEvent.ClientTxnID,
		RequestID:   rotateEvent.RequestID,
		CreatedAt:   rotateEvent.CreatedAt,
	}, adminID, "users.auth_bindings.rotate", "txn-rotate-binding")
	if rotateEvent.Before["auth_binding_id"] != authBindingID || rotateEvent.Before["provider_subject"] != "BindingSubject" ||
		rotateEvent.After["auth_binding_id"] != newAuthBindingID || rotateEvent.After["provider_subject"] != "BindingSubjectRotated" {
		t.Fatalf("unexpected rotate audit payload: before=%#v after=%#v", rotateEvent.Before, rotateEvent.After)
	}
	if rotateEvent.After["reason"] != "admin rotation" {
		t.Fatalf("rotate reason must be reason_note_v1-normalized, got %#v", rotateEvent.After)
	}
	securityassert.RequireSecretSafePayload(t, rotateEvent.Before, secretKeys)
	securityassert.RequireSecretSafePayload(t, rotateEvent.After, secretKeys)

	retireEvent := requireAuditEventBySource(t, events, "users.auth_bindings.retire")
	auditassert.RequireMutationAttribution(t, auditassert.MutationAttribution{
		ActorUserID: retireEvent.ActorUserID,
		Source:      retireEvent.EventSource,
		ClientTxnID: retireEvent.ClientTxnID,
		RequestID:   retireEvent.RequestID,
		CreatedAt:   retireEvent.CreatedAt,
	}, adminID, "users.auth_bindings.retire", "txn-retire-binding")
	if retireEvent.Before["auth_binding_id"] != newAuthBindingID || retireEvent.Before["provider_subject"] != "BindingSubjectRotated" {
		t.Fatalf("unexpected retire audit before payload: %#v", retireEvent.Before)
	}
	securityassert.RequireSecretSafePayload(t, retireEvent.Before, secretKeys)
	securityassert.RequireSecretSafePayload(t, retireEvent.After, secretKeys)

	for _, source := range []string{"users.auth_bindings.create", "users.auth_bindings.rotate", "users.auth_bindings.retire"} {
		if got := queryCount(t, db, `SELECT COUNT(*) FROM deployment_admin_audit_events WHERE actor_user_id::text = $1 AND target_user_id::text = $2 AND event_source = $3`, adminID, targetID, source); got != 1 {
			t.Fatalf("expected one audit event for %s, got %d", source, got)
		}
	}
	assertConcurrentBindingReceipts(t, runtime)
}

type enterpriseProviderSeed struct {
	Key         string
	Type        string
	Name        string
	Enabled     bool
	Interactive bool
	Issuer      string
	Audience    string
}

type enterpriseBeginResult struct {
	expiresAt   time.Time
	cookie      *http.Cookie
	redirectURL string
}

func seedEnterpriseProvider(t testing.TB, db *sql.DB, seed enterpriseProviderSeed) string {
	t.Helper()
	var providerID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO enterprise_auth_providers (provider_key, provider_type, display_name, is_enabled, is_interactive, issuer, audience)
VALUES ($1, $2, $3, $4, $5, NULLIF($6, ''), NULLIF($7, ''))
RETURNING id::text
`, seed.Key, seed.Type, seed.Name, seed.Enabled, seed.Interactive, seed.Issuer, seed.Audience).Scan(&providerID); err != nil {
		t.Fatalf("seed enterprise provider: %v", err)
	}
	return providerID
}

func seedEnterpriseBinding(t testing.TB, db *sql.DB, userID string, providerID string, subject string, actorUserID string) string {
	t.Helper()
	var bindingID string
	if err := db.QueryRowContext(context.Background(), `
INSERT INTO enterprise_auth_bindings (user_id, provider_id, provider_key, provider_type, provider_subject, created_by_user_id)
SELECT $1::uuid, p.id, p.provider_key, p.provider_type, $3, $4::uuid
  FROM enterprise_auth_providers p
 WHERE p.id::text = $2
RETURNING id::text
`, userID, providerID, subject, actorUserID).Scan(&bindingID); err != nil {
		t.Fatalf("seed enterprise binding: %v", err)
	}
	return bindingID
}

func beginEnterpriseAuth(t testing.TB, server *appserver.Server, providerKey string) enterpriseBeginResult {
	t.Helper()
	return beginEnterpriseAuthWithBody(t, server, providerKey, map[string]any{})
}

func beginEnterpriseAuthWithBody(t testing.TB, server *appserver.Server, providerKey string, body map[string]any) enterpriseBeginResult {
	t.Helper()
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, server.HTTP.URL+"/api/v1/auth/providers/"+providerKey+"/begin", body)
	responseBody := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
	expiresText, _ := responseBody["data"].(map[string]any)["expires_at"].(string)
	expiresAt, err := time.Parse(time.RFC3339Nano, expiresText)
	if err != nil {
		t.Fatal("enterprise begin returned an invalid expiry timestamp")
	}
	return enterpriseBeginResult{
		expiresAt:   expiresAt,
		cookie:      requireEnterpriseAuthCookie(t, resp.Cookies()),
		redirectURL: responseBody["data"].(map[string]any)["redirect_url"].(string),
	}
}

func parseEnterpriseRedirect(t testing.TB, rawURL string) *url.URL {
	t.Helper()
	parsed, err := url.Parse(rawURL)
	if err != nil {
		t.Fatalf("parse enterprise redirect_url %q: %v", rawURL, err)
	}
	return parsed
}

func oidcCallbackURL(server *appserver.Server, providerKey string, state string, nonce string, code string, subject string) string {
	query := url.Values{}
	if state != "" {
		query.Set("state", state)
	}
	if nonce != "" {
		query.Set("nonce", nonce)
	}
	if code != "" {
		query.Set("code", code)
	}
	if subject != "" {
		query.Set("subject", subject)
	}
	return server.HTTP.URL + "/api/v1/auth/oidc/" + url.PathEscape(providerKey) + "/callback?" + query.Encode()
}

func requireErrorReason(t testing.TB, resp *http.Response, status int, code string, reason string) {
	t.Helper()
	body := httptestx.RequireErrorEnvelope(t, resp, status, code)
	details := body["error"].(map[string]any)["details"].(map[string]any)
	if details["reason_code"] != reason {
		t.Fatalf("unexpected reason_code: got %#v want %q in %#v", details["reason_code"], reason, details)
	}
}

func requireNoSessionCookie(t testing.TB, resp *http.Response) {
	t.Helper()
	for _, cookie := range resp.Cookies() {
		if cookie.Name == "cartulary_session" || cookie.Name == "cartulary_csrf" {
			t.Fatalf("failure response must not issue auth cookies: %#v", resp.Cookies())
		}
	}
}

func requireExactMapKeys(t testing.TB, got map[string]any, keys ...string) {
	t.Helper()
	if len(got) != len(keys) {
		t.Fatalf("unexpected key set: got %#v want %v", got, keys)
	}
	for _, key := range keys {
		if _, ok := got[key]; !ok {
			t.Fatalf("missing key %q in %#v", key, got)
		}
	}
}

func requireJSONDoesNotContain(t testing.TB, value any, forbidden ...string) {
	t.Helper()
	payload, err := json.Marshal(value)
	if err != nil {
		t.Fatalf("marshal payload for forbidden scan: %v", err)
	}
	for _, needle := range forbidden {
		if strings.Contains(string(payload), needle) {
			t.Fatalf("payload contains forbidden marker %q: %s", needle, payload)
		}
	}
}

func enterpriseForbiddenSecretKeys() []string {
	keys := append([]string{}, forbiddenSecretKeys()...)
	keys = append(keys,
		"client_secret",
		"private_key",
		"assertion",
		"SAMLResponse",
		"id_token",
		"access_token",
		"refresh_token",
		"code_verifier",
		"pkce_verifier",
	)
	return keys
}

func requireEnterpriseAuthCookie(t testing.TB, cookies []*http.Cookie) *http.Cookie {
	t.Helper()
	cookie := requireCookie(t, cookies, "cartulary_enterprise_auth_txn")
	if !cookie.HttpOnly {
		t.Fatalf("enterprise auth cookie must be HttpOnly: %#v", cookie)
	}
	if !cookie.Secure {
		t.Fatalf("enterprise auth cookie must be Secure: %#v", cookie)
	}
	if cookie.Path != "/api/v1/auth" {
		t.Fatalf("enterprise auth cookie must be scoped to /api/v1/auth, got %q", cookie.Path)
	}
	if cookie.SameSite != http.SameSiteLaxMode {
		t.Fatalf("enterprise auth cookie must use SameSite=Lax, got %v", cookie.SameSite)
	}
	return cookie
}

func requireCookie(t testing.TB, cookies []*http.Cookie, name string) *http.Cookie {
	t.Helper()
	for _, cookie := range cookies {
		if cookie.Name == name {
			return cookie
		}
	}
	t.Fatalf("missing cookie %s in %#v", name, cookies)
	return nil
}

func hasCookie(cookies []*http.Cookie, name string) bool {
	for _, cookie := range cookies {
		if cookie.Name == name {
			return true
		}
	}
	return false
}

func queryUserVersion(t testing.TB, db *sql.DB, userID string) int64 {
	t.Helper()
	var version int64
	if err := db.QueryRowContext(context.Background(), `SELECT user_version FROM users WHERE id::text = $1`, userID).Scan(&version); err != nil {
		t.Fatalf("query user version: %v", err)
	}
	return version
}

func fakeSAMLResponse(t testing.TB, payload map[string]any) string {
	t.Helper()
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("marshal fake SAML response: %v", err)
	}
	return string(data)
}

func doNoRedirect(t testing.TB, method string, rawURL string, body any, options ...func(*http.Request)) *http.Response {
	t.Helper()
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return httptestx.DoJSON(t, client, method, rawURL, body, options...)
}

func doForm(t testing.TB, rawURL string, values url.Values, options ...func(*http.Request)) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, rawURL, strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatalf("new form request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, option := range options {
		option(req)
	}
	return httptestx.Do(t, http.DefaultClient, req)
}

func doFormNoRedirect(t testing.TB, rawURL string, values url.Values, options ...func(*http.Request)) *http.Response {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, rawURL, strings.NewReader(values.Encode()))
	if err != nil {
		t.Fatalf("new form request: %v", err)
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for _, option := range options {
		option(req)
	}
	client := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}}
	return httptestx.Do(t, client, req)
}
