package extensiondiscovery_test

import (
	"net/http"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestExtensionDiscoverySessionSliding_ServiceBacked(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension-discovery-session", TestRouteMode: appserver.TestRouteModeDisabled})

	_, _ = flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	userID := flowtest.SeedLocalUserFlags(
		t,
		harness.DB,
		"extension-discovery@example.test",
		"Extension Discovery",
		"ExtensionDiscovery1!",
		false,
		false,
		true,
	)
	login := flowtest.LoginLocalUser(
		t, http.DefaultClient,
		harness.Server.HTTP.URL,
		"extension-discovery@example.test",
		"ExtensionDiscovery1!",
		nil,
	)
	// Slides persist at most once per httpauth.SessionSlideWriteInterval, so
	// age the stored activity past it; discovery must then persist a slide.
	if _, err := harness.DB.Exec(`UPDATE user_sessions SET last_qualifying_activity_at = last_qualifying_activity_at - interval '2 minutes' WHERE user_id = $1 AND revoked_at IS NULL`, userID); err != nil {
		t.Fatal(err)
	}
	before := flowtest.QuerySessionRow(t, harness.DB, userID)

	response := httptestx.DoJSON(
		t, http.DefaultClient,
		http.MethodGet,
		harness.Server.HTTP.URL+"/api/v1/extensions",
		nil,
		httptestx.WithCookies(login.Session),
	)
	body := httptestx.RequireSuccessEnvelope(t, response, http.StatusOK)
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("extension discovery data = %#v", body["data"])
	}
	items, ok := data["extensions"].([]any)
	if !ok || len(items) != 6 {
		t.Fatalf("extension discovery items = %#v", data["extensions"])
	}
	after := flowtest.QuerySessionRow(t, harness.DB, userID)
	if !after.LastQualifyingActivityAt.After(before.LastQualifyingActivityAt) ||
		!after.IdleExpiresAt.After(before.IdleExpiresAt) {
		t.Fatalf("extension discovery did not slide the session: before=%#v after=%#v", before, after)
	}
}
