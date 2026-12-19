package reportcomposition_test

import (
	"bytes"
	"io"
	"net/http"
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
)

// TestCompositionDecksSurviveRestore_Integration restores a deployment that
// holds a deck and a finished export. The restored server starts: its start-up
// checks accept the export's retained Job, which belongs to Report
// Composition, not Reporting, though both share the snapshot_reporting
// profile. The export keeps its bytes, and exporting the deck again gives the
// same PDF, because the fixture renderer's PDF follows the document's digest.
func TestCompositionDecksSurviveRestore_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-restore")
	deck := f.createDeck("deck", "Restored deck", exportDeck())
	compositionID := deck["composition_id"].(string)
	job := f.data(f.start("editor", compositionID, "before-backup", 1, ""), http.StatusAccepted)
	exportID := f.job(job["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	exports := f.collection + "/" + compositionID + "/exports"
	kept := f.content("viewer", exports+"/"+exportID)

	f.harness.Server.Close()
	f.harness = f.app.CaptureRestoreServer(t, f.harness, appsupport.ServerOptions{
		Prefix: "deck-restore-target", TestRouteMode: appserver.TestRouteModeDisabled,
		ConfigureRuntime: func(options *server.Options) { options.ReportingRuntime = f.runtime },
	})
	t.Cleanup(f.harness.Server.Close)
	f.collection = f.harness.Server.HTTP.URL + "/api/v1/incidents/" + f.incidentID + "/report-compositions"
	exports = f.collection + "/" + compositionID + "/exports"
	for _, role := range []string{"editor", "viewer"} {
		f.actors[role] = flowtest.LoginLocalUser(t, http.DefaultClient, f.harness.Server.HTTP.URL, "deck-restore-"+role+"@example.test", "DeckExports1!", nil)
	}

	restored := f.data(f.do("viewer", http.MethodGet, f.collection+"/"+compositionID, nil), http.StatusOK)
	if restored["document_sha256"] != deck["document_sha256"] || restored["draft_version"] != float64(1) {
		t.Fatalf("restored deck = %#v, want document %v at draft 1", restored, deck["document_sha256"])
	}
	listed := f.data(f.do("viewer", http.MethodGet, exports, nil), http.StatusOK)["exports"].([]any)
	if len(listed) != 1 || listed[0].(map[string]any)["export_id"] != exportID {
		t.Fatalf("restored export list = %#v, want the one export %s", listed, exportID)
	}
	if again := f.content("viewer", exports+"/"+exportID); !bytes.Equal(again, kept) {
		t.Fatalf("restored export is %d bytes, want the %d bytes exported before backup", len(again), len(kept))
	}

	fresh := f.data(f.start("editor", compositionID, "after-restore", 1, ""), http.StatusAccepted)
	freshID := f.job(fresh["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	if pdf := f.content("viewer", exports+"/"+freshID); !bytes.Equal(pdf, kept) {
		t.Fatalf("an export after restore is %d bytes and differs from the %d bytes exported before backup", len(pdf), len(kept))
	}
}

// content downloads an export's PDF.
func (f *exportFixture) content(role, export string) []byte {
	f.t.Helper()
	response := f.do(role, http.MethodGet, export+"/content", nil)
	pdf, err := io.ReadAll(response.Body)
	_ = response.Body.Close()
	if err != nil || response.StatusCode != http.StatusOK {
		f.t.Fatalf("download %s = %d, %v", export, response.StatusCode, err)
	}
	return pdf
}
