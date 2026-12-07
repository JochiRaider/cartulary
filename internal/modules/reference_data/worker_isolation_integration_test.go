package reference_data_test

import (
	"net/http"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestWorkerDatabaseBarriersAreInstanceScoped_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	firstBarrier, secondBarrier := &appsupport.ReferencePackVerificationBarrier{}, &appsupport.ReferencePackVerificationBarrier{}
	first := startReferencePackServerWithEnv(t, runtime, "reference-worker-first", nil, firstBarrier)
	second := startReferencePackServerConfigured(t, runtime, appsupport.ServerOptions{
		Prefix:           "reference-worker-second",
		TestRouteMode:    appserver.TestRouteModeDisabled,
		ConfigureRuntime: func(o *server.Options) { o.ReferencePackVerificationHooks = secondBarrier.Hooks() },
	})
	firstAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, first.Server.HTTP.URL)
	secondAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, second.Server.HTTP.URL)
	entered, release := make(chan struct{}), make(chan struct{})
	released := false
	defer func() {
		if !released {
			close(release)
		}
	}()
	firstBarrier.BlockNext(entered, release)
	body := referencePackBundle(t, bundleOptions{PackKey: "type_registry.host", PackKind: "type_registry", PackVersion: "1"})
	response := postReferencePackUpload(t, first.Server.HTTP.URL, firstAdmin, `{"client_txn_id":"isolated-first"}`, body, "pack.zip", reference_data.MediaTypeZip)
	firstJob := httptestx.RequireSuccessEnvelope(t, response, http.StatusAccepted)["data"].(map[string]any)["job_id"].(string)
	select {
	case <-entered:
	case <-time.After(10 * time.Second):
		t.Fatal("first worker did not reach barrier")
	}
	// The second application must finish while the first application is blocked.
	importReferencePack(t, second, secondAdmin, "type_registry.host", "1", "isolated-second")
	if job := requireJobNow(t, first, firstAdmin, firstJob); job["status"] != "running" {
		t.Fatal("first worker escaped its barrier", job)
	}
	if queryCount(t, first.DB, `SELECT count(*) FROM reference_pack_versions WHERE pack_key='type_registry.host' AND pack_version='1'`) != 0 {
		t.Fatal("blocked worker published")
	}
	close(release)
	released = true
	if job := requireJob(t, first, firstAdmin, firstJob); job["status"] != "succeeded" {
		t.Fatal("released worker failed", job)
	}
}
