package appsupport

import (
	"net/http"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func CreateIncident(t testing.TB, server *appserver.Server, admin authcookietest.AuthCookies, body map[string]any) map[string]any {
	t.Helper()

	resp := httptestx.DoJSON(t, http.DefaultClient,
		http.MethodPost,
		server.HTTP.URL+"/api/v1/incidents",
		body,
		httptestx.WithCookies(admin.Session, admin.CSRF),
		httptestx.WithHeader(authn.CSRFHeaderName, admin.CSRF.Value),
	)
	return httptestx.RequireSuccessEnvelope(t, resp, http.StatusCreated)["data"].(map[string]any)
}
