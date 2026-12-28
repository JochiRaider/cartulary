package incidentbundles_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// exerciseMergedAssessmentRoundTrip exports and imports incidents in which a
// merge repointed an assessment. The merge commits the assessment as a record
// (Core 01 REQ-01-191), so its retained revisions stay one chain that ends on
// its row (Core 02 REQ-02-238) and the import's reconstruction of that chain
// accepts it: straight after the merge, after the assessment is deleted and
// restored, and after the merge is rolled back.
func exerciseMergedAssessmentRoundTrip(t *testing.T, source, target *appsupport.ServerHarness, sourceAdmin, targetAdmin authcookietest.AuthCookies) {
	for _, after := range []string{"merge", "delete-restore", "rollback"} {
		t.Run("after "+after, func(t *testing.T) {
			requests := 0
			send := func(wantStatus int, method, path string, body map[string]any) map[string]any {
				t.Helper()
				requests++
				body["client_txn_id"] = fmt.Sprintf("txn-merged-assessment-%s-%d", after, requests)
				return httptestx.RequireSuccessData(t, httptestx.DoJSON(t, http.DefaultClient, method, source.Server.HTTP.URL+path, body,
					httptestx.WithCookies(sourceAdmin.Session, sourceAdmin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, sourceAdmin.CSRF.Value)), wantStatus)
			}
			incident := scenariotest.CreateIncident(t, source.Server, sourceAdmin, map[string]any{
				"client_txn_id": "txn-merged-assessment-incident-" + after,
				"incident_key":  "BUNDLE-MERGED-" + after,
				"title":         "Merged assessment round trip after " + after,
			})["incident_id"].(string)
			create := func(view string, body map[string]any) string {
				t.Helper()
				return send(http.StatusCreated, http.MethodPost, "/api/v1/incidents/"+incident+"/views/"+view+"/rows", body)["row"].(map[string]any)["record_id"].(string)
			}
			rowVersion := func(harness *appsupport.ServerHarness, record string) int {
				t.Helper()
				var value int
				if err := harness.DB.QueryRow(`SELECT row_version FROM records WHERE record_id = $1::uuid`, record).Scan(&value); err != nil {
					t.Fatalf("read the row version of %s: %v", record, err)
				}
				return value
			}
			survivor := create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Survivor " + after, "host.hostname": "merged-assessment-survivor-" + after})
			loser := create("cartulary.view.hosts.v1", map[string]any{"host.display_name": "Loser " + after, "host.hostname": "merged-assessment-loser-" + after})
			assessment := create("cartulary.view.assessments.v1", map[string]any{
				"assessment.subject_ref": loser, "assessment.subject_type": "host",
				"assessment.assessment_state": "suspected", "assessment.rationale": "Round trip after " + after,
			})
			merged := send(http.StatusOK, http.MethodPost, "/api/v1/records/"+survivor+"/merge", map[string]any{
				"loser_record_id": loser, "survivor_base_row_version": rowVersion(source, survivor), "loser_base_row_version": rowVersion(source, loser),
			})
			wantSubject := survivor
			switch after {
			case "delete-restore":
				send(http.StatusOK, http.MethodDelete, "/api/v1/records/"+assessment, map[string]any{"base_row_version": rowVersion(source, assessment)})
				send(http.StatusOK, http.MethodPost, "/api/v1/records/"+assessment+"/restore", map[string]any{"base_row_version": rowVersion(source, assessment)})
			case "rollback":
				send(http.StatusOK, http.MethodPost, "/api/v1/records/"+survivor+"/rollback", map[string]any{
					"base_row_version": rowVersion(source, survivor),
					"target":           map[string]any{"kind": "change_set", "change_set_id": merged["change_set_id"]},
				})
				wantSubject = loser
			}
			wantVersion := rowVersion(source, assessment)

			bundle := exportBundleBytes(t, source, sourceAdmin, incident, "txn-merged-assessment-export-"+after)
			accepted := httptestx.RequireSuccessEnvelope(t, postImport(t, target.Server, targetAdmin, `{"client_txn_id":"txn-merged-assessment-import-`+after+`"}`, bundle, "bundle.zip"), http.StatusAccepted)["data"].(map[string]any)
			job := httptestx.PollJob(t, target.Server.HTTP.URL, accepted["job_id"].(string), incidentBundleJobPoll(targetAdmin), "succeeded", "failed")
			if job["status"] != "succeeded" {
				summary, _ := json.Marshal(job["error_summary"])
				t.Fatalf("import of an incident whose merge repointed an assessment: status=%v error=%s", job["status"], summary)
			}
			var subject string
			var revisions int
			if err := target.DB.QueryRow(`
SELECT a.subject_record_id::text, (SELECT count(*) FROM record_revisions v WHERE v.record_id = a.record_id)
  FROM assessments a
 WHERE a.record_id = $1::uuid`, assessment).Scan(&subject, &revisions); err != nil {
				t.Fatalf("read the imported assessment: %v", err)
			}
			if got := rowVersion(target, assessment); subject != wantSubject || revisions != wantVersion || got != wantVersion {
				t.Fatalf("imported assessment names %s with %d revisions at row version %d, want %s with %d revisions at row version %d",
					subject, revisions, got, wantSubject, wantVersion, wantVersion)
			}
		})
	}
}
