package revisions_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtureartifacts"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

const changeSetEnvelopeRollbackArtifact = "change-set-envelope-rollback.json"

// changeSetEnvelopeRows is the Core 02 REQ-02-276 envelope's row limit, and
// changeSetEnvelopeAffected its affected-record limit.
const (
	changeSetEnvelopeRows     = 500
	changeSetEnvelopeAffected = 1500
	changeSetEnvelopeRuns     = 2
)

type changeSetEnvelopeEvidence struct {
	ArtifactKind      string                         `json:"artifact_kind"`
	ClaimPosture      string                         `json:"claim_posture"`
	StatisticsPosture string                         `json:"statistics_posture"`
	ObservedAt        string                         `json:"observed_at"`
	GoMaxProcs        int                            `json:"go_max_procs"`
	NumCPU            int                            `json:"num_cpu"`
	Observations      []changeSetEnvelopeObservation `json:"observations"`
}

type changeSetEnvelopeObservation struct {
	Shape           string  `json:"shape"`
	Run             int     `json:"run"`
	Mutations       int     `json:"mutations"`
	ChangedRows     int     `json:"changed_rows"`
	AffectedRecords int     `json:"affected_records"`
	ProduceMS       float64 `json:"produce_ms"`
	AnalyzeMS       float64 `json:"analyze_ms"`
	RollbackMS      float64 `json:"rollback_ms"`
}

// TestChangeSetEnvelopeRollbackProfile measures whole-change-set rollback at
// the limits of the Core 02 REQ-02-276 envelope in each shape Core 04 AC-668
// names, each produced by its real producer through its route and rolled back
// through the rollback route (tracker §15.12, RX-8 stage 2):
//   - a Timeline paste of 500 rows whose cells add a tag and a host and an
//     identity token that each resolve to a different existing entity;
//   - a Host paste of 500 rows that each match an existing Host and add an
//     alias, so every row is an update;
//   - an entity merge whose loser 1,498 records link to, so it names 1,500.
//
// Each case analyzes the database before its rollback (tracker §15.9 F-25).
// The evidence is server-timed and environment-specific, and supports no claim
// by itself: AC-668 is measured rendered.
func TestChangeSetEnvelopeRollbackProfile(t *testing.T) {
	evidence := changeSetEnvelopeEvidence{
		ArtifactKind:      "cartulary.revisions_change_set_envelope_rollback_evidence.v1",
		ClaimPosture:      "environment_specific",
		StatisticsPosture: "analyzed_after_produce",
		ObservedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		GoMaxProcs:        runtime.GOMAXPROCS(0),
		NumCPU:            runtime.NumCPU(),
	}
	t.Cleanup(func() {
		root, err := fixtureartifacts.SelectedUnitRoot()
		if err != nil {
			t.Logf("change-set envelope evidence not retained: %v", err)
			return
		}
		raw, err := json.MarshalIndent(evidence, "", "  ")
		if err != nil {
			t.Error(err)
			return
		}
		if err := os.WriteFile(filepath.Join(root, changeSetEnvelopeRollbackArtifact), append(raw, '\n'), 0o600); err != nil {
			t.Error(err)
		}
	})

	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-change-set-envelope", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	call := func(method, path string, body any) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, method, harness.Server.HTTP.URL+path, body,
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	incident := func(key string) uuid.UUID {
		return uuid.MustParse(appsupport.CreateIncident(t, harness.Server, login, map[string]any{"client_txn_id": key, "incident_key": key, "title": key})["incident_id"].(string))
	}
	// paste sends one clipboard paste and returns its batch result.
	paste := func(t *testing.T, incidentID uuid.UUID, view, clientTxnID string, columns []string, lines []string, targets []map[string]any) map[string]any {
		t.Helper()
		data := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/incidents/"+incidentID.String()+"/views/"+view+"/clipboard-paste", map[string]any{
			"view_schema_id": view, "client_txn_id": clientTxnID, "clipboard_text": strings.Join(lines, "\n"), "format": "tsv",
			"start_field_key": columns[0], "columns": columns, "targets": targets,
		}), http.StatusOK)
		if conflicts, _ := data["conflicts"].([]any); len(conflicts) != 0 {
			t.Fatalf("%s paste conflicts: %#v", view, conflicts[0])
		}
		return data
	}
	creates := func(count int) []map[string]any {
		targets := make([]map[string]any, count)
		for index := range targets {
			targets[index] = map[string]any{"kind": "create"}
		}
		return targets
	}
	lines := func(count int, format string, args ...func(int) any) []string {
		out := make([]string, count)
		for index := range out {
			values := make([]any, len(args))
			for position, arg := range args {
				values[position] = arg(index)
			}
			out[index] = fmt.Sprintf(format, values...)
		}
		return out
	}
	text := func(prefix string) func(int) any {
		return func(index int) any { return fmt.Sprintf("%s-%d", prefix, index) }
	}
	// produced is one shape's change set and the record whose route rolls it
	// back.
	type produced struct {
		changeSetID string
		member      string
		rowVersion  float64
	}
	shapes := []struct {
		name    string
		produce func(t *testing.T, run int) produced
	}{
		{"timeline_paste_tag_host_identity", func(t *testing.T, run int) produced {
			incidentID := incident(fmt.Sprintf("IR-ENV-TL-%d", run))
			hostAlias, identityAlias := text(fmt.Sprintf("env-host-alias-%d", run)), text(fmt.Sprintf("env-user-alias-%d", run))
			paste(t, incidentID, "cartulary.view.hosts.v1", "env-hosts", []string{"host.hostname", "host.aliases"},
				lines(changeSetEnvelopeRows, "%s\t%s", text(fmt.Sprintf("env-host-%d", run)), hostAlias), creates(changeSetEnvelopeRows))
			paste(t, incidentID, "cartulary.view.identities.v1", "env-identities", []string{"identity.upn", "identity.aliases"},
				lines(changeSetEnvelopeRows, "%s@example.test\t%s", text(fmt.Sprintf("env-user-%d", run)), identityAlias), creates(changeSetEnvelopeRows))
			rows := paste(t, incidentID, "cartulary.view.timeline.v2", "env-timeline-rows", []string{"timeline.activity_synopsis_text"},
				lines(changeSetEnvelopeRows, "%s", text("Envelope row")), creates(changeSetEnvelopeRows))["rows"].([]any)
			targets := make([]map[string]any, len(rows))
			for index, raw := range rows {
				row := raw.(map[string]any)
				targets[index] = map[string]any{"kind": "record", "record_id": row["record_id"], "base_row_version": row["row_version"]}
			}
			result := paste(t, incidentID, "cartulary.view.timeline.v2", "env-timeline-gesture", []string{"timeline.tags", "timeline.host_refs", "timeline.identity_refs"},
				lines(changeSetEnvelopeRows, "Envelope\t%s\t%s", hostAlias, identityAlias), targets)
			first := result["rows"].([]any)[0].(map[string]any)
			return produced{changeSetID: result["change_set_id"].(string), member: first["record_id"].(string), rowVersion: first["row_version"].(float64)}
		}},
		{"host_paste_alias", func(t *testing.T, run int) produced {
			incidentID := incident(fmt.Sprintf("IR-ENV-HOST-%d", run))
			hostname := text(fmt.Sprintf("env-host-%d", run))
			paste(t, incidentID, "cartulary.view.hosts.v1", "env-hosts", []string{"host.hostname"},
				lines(changeSetEnvelopeRows, "%s", hostname), creates(changeSetEnvelopeRows))
			result := paste(t, incidentID, "cartulary.view.hosts.v1", "env-host-gesture", []string{"host.hostname", "host.aliases"},
				lines(changeSetEnvelopeRows, "%s\t%s", hostname, text(fmt.Sprintf("env-host-alias-%d", run))), creates(changeSetEnvelopeRows))
			first := result["rows"].([]any)[0].(map[string]any)
			return produced{changeSetID: result["change_set_id"].(string), member: first["record_id"].(string), rowVersion: first["row_version"].(float64)}
		}},
		{"entity_merge_links", func(t *testing.T, run int) produced {
			incidentID := incident(fmt.Sprintf("IR-ENV-MERGE-%d", run))
			survivor, loser := uuid.New(), uuid.New()
			for _, id := range []uuid.UUID{survivor, loser} {
				entitytest.SeedHostRecord(t, harness.DB, incidentID, actor, id, "Envelope host", id.String(), "", "")
			}
			for range changeSetEnvelopeAffected - 2 {
				source := uuid.New()
				timelinetest.SeedTimelineRecord(t, harness.DB, incidentID, actor, source)
				linktest.SeedRecordLink(t, harness.DB, incidentID, actor, uuid.New(), source, loser, "observed_on_host", "manual", nil)
			}
			merged := httptestx.RequireSuccessData(t, call(http.MethodPost, "/api/v1/records/"+survivor.String()+"/merge", map[string]any{
				"loser_record_id": loser.String(), "survivor_base_row_version": 1, "loser_base_row_version": 1, "client_txn_id": "env-merge",
			}), http.StatusOK)
			return produced{changeSetID: merged["change_set_id"].(string), member: survivor.String(), rowVersion: 2}
		}},
	}

	for run := range changeSetEnvelopeRuns {
		for _, shape := range shapes {
			started := time.Now()
			change := shape.produce(t, run)
			observation := changeSetEnvelopeObservation{Shape: shape.name, Run: run, ProduceMS: elapsedMS(started)}
			observation.Mutations = storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM change_set_mutations WHERE change_set_id=$1::uuid`, change.changeSetID)
			observation.ChangedRows = storesupport.QueryCount(t, harness.DB, `SELECT count(*) FROM record_revisions WHERE change_set_id=$1::uuid`, change.changeSetID)
			observation.AffectedRecords = storesupport.QueryCount(t, harness.DB, `SELECT count(DISTINCT record_id) FROM change_set_mutations, unnest(history_record_ids) AS record_id WHERE change_set_id=$1::uuid`, change.changeSetID)
			observation.AnalyzeMS = analyzeChangeSetRollbackScalingDatabase(t, harness)
			started = time.Now()
			resp := call(http.MethodPost, "/api/v1/records/"+change.member+"/rollback", map[string]any{
				"base_row_version": change.rowVersion, "client_txn_id": fmt.Sprintf("env-rollback-%s-%d", shape.name, run),
				"target": map[string]any{"kind": "change_set", "change_set_id": change.changeSetID},
			})
			observation.RollbackMS = elapsedMS(started)
			requireRollbackWithinReversed(t, harness.DB, resp)
			httptestx.RequireSuccessData(t, resp, http.StatusOK)
			evidence.Observations = append(evidence.Observations, observation)
			t.Logf("change-set envelope rollback: shape=%s run=%d mutations=%d changed_rows=%d affected=%d produce=%.0fms rollback=%.0fms",
				shape.name, run, observation.Mutations, observation.ChangedRows, observation.AffectedRecords, observation.ProduceMS, observation.RollbackMS)
			if observation.ChangedRows > changeSetEnvelopeRows || observation.AffectedRecords > changeSetEnvelopeAffected || observation.Mutations > 3000 {
				t.Fatalf("%s is outside the envelope: %#v", shape.name, observation)
			}
		}
	}
}
