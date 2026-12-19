package reporting_test

import (
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	referencehttp "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport/fixturehttp"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/jobs"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Generated releases keep their retained state through concurrent admission,
// declared template assets, a private backup restore and unfinished Jobs.
func TestReleaseRetainedStateSurvivesRecoveryAndConcurrentAdmission_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	assetPack, templates := declaredTemplateImageRegistry(t)
	// The snapshot binds whichever pack set is current; it reads no pack
	// content. A small canonical dataset (Entra app IDs, about 1 MB) proves the
	// same binding as the 95 MB ATT&CK corpus at a fraction of the import cost.
	keys, err := referencepackfixture.NewSigningContext("fixture.entra.dataset.v1", "enrichment.entra_app_ids")
	if err != nil {
		t.Fatal(err)
	}
	fixture := referencefixture.EntraFixture(t, "fixture-a", time.Now().UTC(), keys, 3)
	fixtureSetSHA256 := referencefixture.EntraSetDigest(t, fixture)
	bootstrap := filepath.Join(t.TempDir(), "bootstrap.json")
	if err = os.WriteFile(bootstrap, fixture.Bootstrap, 0600); err != nil {
		t.Fatal(err)
	}
	var manager *jobs.Manager
	var transactions *jobs.TransactionService
	var runner *jobs.Runner
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "extension-profile-reporting-release-retained-state", Env: map[string]string{"CARTULARY__REFERENCE_PACKS__TRUST_BOOTSTRAP_PATH": bootstrap, "CARTULARY__REFERENCE_PACKS__CLOCK_TRUSTED": "true"}, TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: func(options *server.Options) {
		options.ReportingTemplatePacks = templates
		observeJobs := options.ObserveJobs
		options.ObserveJobs = func(m *jobs.Manager, txs *jobs.TransactionService, r *jobs.Runner, pool *pgxpool.Pool) {
			manager, transactions, runner = m, txs, r
			if observeJobs != nil {
				observeJobs(m, txs, r, pool)
			}
		}
	}})
	adminLogin, adminUserID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	referencehttp.ImportPackFixture(t, harness.Server, adminLogin, fixture.PortablePackFixture, "release-reference-pack-import")
	httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+"/api/v1/reference-packs/"+fixture.Key+"/"+fixture.Version+"/activate", map[string]any{"client_txn_id": "release-reference-pack-activate"}, httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value)), http.StatusOK)
	incident := scenariotest.CreateIncident(t, harness.Server, adminLogin, map[string]any{
		"client_txn_id": "txn-release-retained-incident",
		"incident_key":  "IR-RELEASE-RETAINED-01",
		"title":         "Release Retained State Incident",
		"severity":      "medium",
		"current_phase": "analysis",
	})
	incidentID := incident["incident_id"].(string)
	post := func(path string, body map[string]any) map[string]any {
		t.Helper()
		return httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(
			t, http.DefaultClient, http.MethodPost, harness.Server.HTTP.URL+path, body,
			httptestx.WithCookies(adminLogin.Session, adminLogin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, adminLogin.CSRF.Value),
		), http.StatusAccepted)["data"].(map[string]any)
	}
	seedTokenizableParty(t, harness.Server.HTTP.URL, adminLogin, incidentID, "txn-release-retained-party")
	snapshotJob := post("/api/v1/snapshots", map[string]any{"incident_id": incidentID, "client_txn_id": "txn-release-retained-snapshot"})
	snapshotID := requireSucceededJobResourceID(t, harness, adminLogin, snapshotJob, "snapshot")
	if requireSnapshotExportModel(t, harness.DB, snapshotID)["reference_packs"].(map[string]any)["pack_set_id"] != "rpset_"+fixtureSetSHA256 {
		t.Fatal("snapshot lost its authentic reference binding")
	}
	release := func(txn, profileID string) map[string]any {
		return post("/api/v1/releases", map[string]any{"snapshot_id": snapshotID, "client_txn_id": txn, "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion, "redaction_profile_id": profileID, "redaction_profile_version": reporting.DefaultRedactionProfileVersion, "output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalReview})
	}
	tokenReleaseJob := release("txn-release-retained-tokenized", reporting.TokenizedRedactionProfileID)
	tokenReleaseID := requireSucceededJobResourceID(t, harness, adminLogin, tokenReleaseJob, "release")
	requireTokenizedReleaseEvidence(t, harness.DB, tokenReleaseID)
	assertConcurrentReportingAdmissions(t, harness, adminLogin, incidentID)
	assertDeclaredTemplateImageAdmissions(t, harness, adminLogin, snapshotID, assetPack)
	assertReportingPrivateBackupRestore(t, runtime, harness, tokenReleaseID)
	// With the runner closed, admitted releases stay queued until the test
	// claims them itself.
	closeCtx, cancelClose := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelClose()
	if err := runner.Close(closeCtx); err != nil {
		t.Fatal(err)
	}
	assertUnfinishedReleaseReadiness(t, harness, manager, transactions, adminUserID.String(), func(txn string) map[string]any {
		return release(txn, reporting.InternalRedactionProfileID)
	})
}
