package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/enterpriseauthtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/enterpriseauth"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
)

func TestEnterpriseRouteRegistrationRequiresExactAdmission_Unit(t *testing.T) {
	t.Parallel()

	baseMux := http.NewServeMux()
	if err := RegisterRoutes()(baseMux, routeTestDependencies()); err != nil {
		t.Fatal(err)
	}
	assertRoutePattern(t, baseMux, http.MethodPost, "/api/v1/auth/login", "POST /api/v1/auth/login")
	assertRoutePattern(t, baseMux, http.MethodGet, "/api/v1/auth/providers", "")
	assertRoutePattern(t, baseMux, http.MethodPost, "/api/v1/auth/providers/provider/begin", "")
	assertRoutePattern(t, baseMux, http.MethodGet, "/api/v1/auth/oidc/provider/callback", "")
	assertRoutePattern(t, baseMux, http.MethodPost, "/api/v1/auth/saml/provider/acs", "")

	enterpriseMux := http.NewServeMux()
	if err := RegisterEnterpriseRoutes()(enterpriseMux, routeTestDependencies()); err != nil {
		t.Fatal(err)
	}
	assertRoutePattern(t, enterpriseMux, http.MethodGet, "/api/v1/auth/providers", "GET /api/v1/auth/providers")
	assertRoutePattern(t, enterpriseMux, http.MethodPost, "/api/v1/auth/providers/provider/begin", "POST /api/v1/auth/providers/{provider_key}/begin")
	assertRoutePattern(t, enterpriseMux, http.MethodGet, "/api/v1/auth/oidc/provider/callback", "GET /api/v1/auth/oidc/{provider_key}/callback")
	assertRoutePattern(t, enterpriseMux, http.MethodPost, "/api/v1/auth/saml/provider/acs", "POST /api/v1/auth/saml/{provider_key}/acs")

}

func TestEnterpriseAuthBindingsUseNarrowRouteAdmission_Unit(t *testing.T) {
	t.Parallel()

	request, err := http.NewRequest(http.MethodPost, "/api/v1/users/10000000-0000-0000-0000-000000000001/auth-bindings", nil)
	if err != nil {
		t.Fatal(err)
	}
	baseMux := http.NewServeMux()
	if err := RegisterRoutes()(baseMux, routeTestDependencies()); err != nil {
		t.Fatal(err)
	}
	baseResponse := httptest.NewRecorder()
	baseMux.ServeHTTP(baseResponse, request)
	if baseResponse.Code != http.StatusNotFound {
		t.Fatalf("unadmitted auth bindings status = %d; want 404", baseResponse.Code)
	}

	admittedMux := http.NewServeMux()
	if err := RegisterRoutes(WithEnterpriseAuthBindings())(admittedMux, routeTestDependencies()); err != nil {
		t.Fatal(err)
	}
	admittedResponse := httptest.NewRecorder()
	admittedMux.ServeHTTP(admittedResponse, request.Clone(request.Context()))
	if admittedResponse.Code != http.StatusUnauthorized {
		t.Fatalf("admitted auth bindings status = %d; want 401", admittedResponse.Code)
	}
}

// TestEnterpriseProtocolOverrideIsOneCompleteUnit_Unit proves the protocol
// override contract: a complete replacement registers, while a wrong type or a
// protocol missing any part fails registration, whether or not the registrar
// admits enterprise authentication. The harness replacement also fails closed
// on a missing request time in every part, as the production protocol does, so
// a handler that stops passing the time fails under the harness too.
func TestEnterpriseProtocolOverrideIsOneCompleteUnit_Unit(t *testing.T) {
	t.Parallel()

	complete := enterpriseauthtest.DeterministicProtocol()
	missingRedirect, missingOIDC, missingSAML := complete, complete, complete
	missingRedirect.BeginRedirect = nil
	missingOIDC.OIDC = nil
	missingSAML.SAML = nil
	registrars := map[string]httpapi.RouteRegistrar{
		"base":       RegisterRoutes(),
		"bindings":   RegisterRoutes(WithEnterpriseAuthBindings()),
		"enterprise": RegisterEnterpriseRoutes(),
	}
	for name, registrar := range registrars {
		deps := routeTestDependencies()
		deps.ModuleOverrides = map[string]any{EnterpriseProtocolOverrideKey: complete}
		if err := registrar(http.NewServeMux(), deps); err != nil {
			t.Fatalf("%s registrar rejected a complete protocol: %v", name, err)
		}
		for label, override := range map[string]any{
			"wrong type":             enterpriseauthtest.DeterministicOIDCVerifier{},
			"missing begin redirect": missingRedirect,
			"missing OIDC verifier":  missingOIDC,
			"missing SAML verifier":  missingSAML,
		} {
			deps := routeTestDependencies()
			deps.ModuleOverrides = map[string]any{EnterpriseProtocolOverrideKey: override}
			if err := registrar(http.NewServeMux(), deps); err == nil {
				t.Fatalf("%s registrar accepted an override with %s", name, label)
			}
		}
	}

	if !enterpriseauth.ProductionProtocol().Complete() || !enterpriseauth.UnconfiguredProtocol().Complete() {
		t.Fatal("built-in enterprise protocols must be complete")
	}

	if _, err := complete.BeginRedirect(authn.EnterpriseAuthProviderRecord{}, "", authn.EnterpriseAuthTransactionRecord{}, "", time.Time{}); err == nil {
		t.Fatal("harness begin redirect admitted a zero request time")
	}
	if _, apiErr := complete.OIDC.VerifyCallback(context.Background(), enterpriseauth.OIDCCallbackVerificationRequest{}); apiErr == nil || apiErr.Status != http.StatusInternalServerError || apiErr.Code != "internal_error" {
		t.Fatalf("harness OIDC verifier with a zero request time = %#v, want the fail-closed internal error", apiErr)
	}
	if _, apiErr := complete.SAML.VerifyACS(context.Background(), enterpriseauth.SAMLACSVerificationRequest{}); apiErr == nil || apiErr.Status != http.StatusInternalServerError || apiErr.Code != "internal_error" {
		t.Fatalf("harness SAML verifier with a zero request time = %#v, want the fail-closed internal error", apiErr)
	}
}

// routeTestDependencies supplies the central authenticator the auth operations
// are admitted with (Core 01 REQ-01-707); these tests present no credential.
func routeTestDependencies() httpapi.DependencySet {
	return httpapi.DependencySet{Authenticator: httpauth.NewAuthenticator(httpauth.Options{})}
}

func assertRoutePattern(t testing.TB, mux *http.ServeMux, method string, path string, want string) {
	t.Helper()
	request, err := http.NewRequest(method, path, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, got := mux.Handler(request)
	if got != want {
		t.Fatalf("route %q pattern = %q; want %q", path, got, want)
	}
}
