package revisions_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	linktest "github.com/JochiRaider/cartulary/internal/modules/links/testsupport"
	projectiontest "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtureartifacts"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

const changeSetRollbackScalingArtifact = "change-set-rollback-scaling.json"

// changeSetRollbackScalingStopMS ends the sweep once one rollback takes this
// long: larger change sets only lengthen the run without changing the answer.
const changeSetRollbackScalingStopMS = 30_000

// changeSetRollbackScalingHistorySamples is how many history reads each case
// times before its rollback.
const changeSetRollbackScalingHistorySamples = 3

type changeSetRollbackScalingEvidence struct {
	ArtifactKind      string                          `json:"artifact_kind"`
	ClaimPosture      string                          `json:"claim_posture"`
	StatisticsPosture string                          `json:"statistics_posture"`
	ObservedAt        string                          `json:"observed_at"`
	GoMaxProcs        int                             `json:"go_max_procs"`
	NumCPU            int                             `json:"num_cpu"`
	Shapes            []changeSetRollbackScalingCurve `json:"shapes"`
}

// changeSetRollbackScalingCurve is one change-set shape's cases.
type changeSetRollbackScalingCurve struct {
	Shape string                                `json:"shape"`
	Cases []changeSetRollbackScalingObservation `json:"cases"`
}

// changeSetRollbackScalingShape seeds one change set of a shape: about size
// mutations in changeSetID. It returns the record whose history offers the
// rollback, that record's row version, how many mutations it seeded, and how
// many records the rollback affects.
type changeSetRollbackScalingShape struct {
	name string
	seed func(t *testing.T, harness *appsupport.ServerHarness, incidentID, actorID, changeSetID uuid.UUID, createdAt time.Time, size int) (member uuid.UUID, rowVersion int64, mutations int, affected int)
}

type changeSetRollbackScalingObservation struct {
	Mutations       int       `json:"mutations"`
	SeedMS          float64   `json:"seed_ms"`
	AnalyzeMS       float64   `json:"analyze_ms"`
	HistoryReadMS   []float64 `json:"history_read_ms"`
	RollbackMS      float64   `json:"rollback_ms"`
	RollbackStatus  int       `json:"rollback_status"`
	AffectedRecords int       `json:"affected_records"`
}

// TestChangeSetRollbackScalingSweep measures how change-set rollback and the
// history read that offers it grow with the number of mutations in the change
// set (tracker §15 RX-2), for three shapes. One seeds Host records and a
// change set that patches each of them once, the shape a batch patch writes,
// so every mutation is row-backed. One seeds one source Host and a change set
// that creates one record link from it to each of many Hosts, so every
// mutation is non-row. The third patches each of many Hosts and then links it
// to one shared Host, the interleaved order a paste with a collection column
// appends in (tracker §15.10 F-30). Each case times the history read of one member and the
// change-set rollback through the public routes. A shape's cases grow until a
// rollback takes changeSetRollbackScalingStopMS. Each case analyzes the database after seeding it. The test database is new,
// and autovacuum first analyzes it about a minute in, so without this the
// smaller cases would run with no planner statistics at all and the curve would
// depend on which pooled connection's cached plans served each rollback
// (tracker §15.9 F-25). A deployment reaches the analyzed state about a minute
// after its tables first change. The evidence is environment-specific and
// supports no claim by itself.
func TestChangeSetRollbackScalingSweep(t *testing.T) {
	sizes := []int{1, 10, 50, 100, 250, 500, 1000, 2000, 4000}
	shapes := []changeSetRollbackScalingShape{
		{name: "host_field_update_per_record", seed: seedHostPatchChangeSet},
		{name: "record_link_create_per_link", seed: seedLinkCreateChangeSet},
		{name: "host_patch_then_link_per_record", seed: seedHostPatchThenLinkChangeSet},
	}
	evidence := changeSetRollbackScalingEvidence{
		ArtifactKind:      "cartulary.revisions_change_set_rollback_scaling_evidence.v3",
		ClaimPosture:      "environment_specific",
		StatisticsPosture: "analyzed_after_seed",
		ObservedAt:        time.Now().UTC().Format(time.RFC3339Nano),
		GoMaxProcs:        runtime.GOMAXPROCS(0),
		NumCPU:            runtime.NumCPU(),
	}
	t.Cleanup(func() {
		root, err := fixtureartifacts.SelectedUnitRoot()
		if err != nil {
			t.Logf("change-set scaling evidence not retained: %v", err)
			return
		}
		raw, err := json.MarshalIndent(evidence, "", "  ")
		if err != nil {
			t.Error(err)
			return
		}
		if err := os.WriteFile(filepath.Join(root, changeSetRollbackScalingArtifact), append(raw, '\n'), 0o600); err != nil {
			t.Error(err)
		}
	})

	harness := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "revisions-change-set-scaling", TestRouteMode: appserver.TestRouteModeDisabled})
	// Seeded change sets precede every rollback, and a fixed clock keeps the
	// session inside its idle window however long the sweep runs.
	var clockBase time.Time
	if err := harness.DB.QueryRow(`SELECT clock_timestamp() + interval '5 minutes'`).Scan(&clockBase); err != nil {
		t.Fatal(err)
	}
	login, actorID := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID, _ := seedRecord(t, harness.DB, harness.Server, login, actorID, "IR-RX2-SCALING")
	appserver.SetClockFixed(t, harness.Server, clockBase.Add(time.Minute))

	for _, shape := range shapes {
		evidence.Shapes = append(evidence.Shapes, changeSetRollbackScalingCurve{Shape: shape.name})
		curve := &evidence.Shapes[len(evidence.Shapes)-1]
		for _, size := range sizes {
			observation, affected := measureChangeSetRollback(t, harness, login, incidentID, actorID, clockBase, shape, size)
			curve.Cases = append(curve.Cases, observation)
			t.Logf("change-set rollback scaling: shape=%s mutations=%d seed=%.0fms history=%v rollback=%.0fms status=%d affected=%d",
				shape.name, observation.Mutations, observation.SeedMS, observation.HistoryReadMS, observation.RollbackMS, observation.RollbackStatus, observation.AffectedRecords)
			if observation.RollbackStatus != http.StatusOK {
				t.Fatalf("%s rollback of %d mutations returned %d", shape.name, size, observation.RollbackStatus)
			}
			if observation.AffectedRecords != affected {
				t.Fatalf("%s rollback of %d mutations affected %d records, want %d", shape.name, size, observation.AffectedRecords, affected)
			}
			if observation.RollbackMS >= changeSetRollbackScalingStopMS {
				break
			}
		}
	}
}

// seedHostPatchChangeSet seeds size Hosts and a change set that patches each
// once.
func seedHostPatchChangeSet(t *testing.T, harness *appsupport.ServerHarness, incidentID, actorID, changeSetID uuid.UUID, createdAt time.Time, size int) (uuid.UUID, int64, int, int) {
	t.Helper()
	records := make([]uuid.UUID, size)
	for index := range records {
		recordID := uuid.New()
		name := fmt.Sprintf("scaling-%d-%d", size, index)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, recordID, name, name, "", "")
		projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)
		seedRollbackHostPatchEntry(t, harness.DB, incidentID, actorID, changeSetID, recordID, index+1, createdAt, name, name+" after")
		records[index] = recordID
	}
	return records[0], 2, size, size
}

// seedLinkCreateChangeSet seeds a source Host, size destination Hosts and a
// change set that creates one record link from the source to each of them.
// Rolling it back affects the source and every destination.
func seedLinkCreateChangeSet(t *testing.T, harness *appsupport.ServerHarness, incidentID, actorID, changeSetID uuid.UUID, createdAt time.Time, size int) (uuid.UUID, int64, int, int) {
	t.Helper()
	source := uuid.New()
	sourceName := fmt.Sprintf("scaling-links-%d-source", size)
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, source, sourceName, sourceName, "", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", source)
	linkedAt := createdAt.Add(-time.Minute)
	for index := range size {
		destination := uuid.New()
		name := fmt.Sprintf("scaling-links-%d-%d", size, index)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, destination, name, name, "", "")
		projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", destination)
		linkID := uuid.New()
		linktest.InsertLink(t, harness.DB, linktest.Link{
			RecordLinkID: linkID, IncidentID: incidentID, SourceID: source, TargetID: destination,
			LinkType: "references_record", CreatedBy: actorID, CreatedAt: linkedAt,
		})
		after := linkValueWithTimestamps(linkID, incidentID, source, destination, "references_record", nil, "manual", actorID, linkedAt, nil)
		insertMutation(t, harness.DB, changeSetID, index+1, "record_link", linkID.String(), "create", nil, after)
	}
	var rowVersion int64
	if err := harness.DB.QueryRow(`SELECT row_version FROM records WHERE record_id = $1`, source).Scan(&rowVersion); err != nil {
		t.Fatal(err)
	}
	return source, rowVersion, size, size + 1
}

// seedHostPatchThenLinkChangeSet seeds a destination Host, (size+1)/2 Hosts
// and a change set that patches each of those Hosts and then creates one
// record link from it to the destination, so row and non-row mutations
// alternate. Rolling it back affects every Host.
func seedHostPatchThenLinkChangeSet(t *testing.T, harness *appsupport.ServerHarness, incidentID, actorID, changeSetID uuid.UUID, createdAt time.Time, size int) (uuid.UUID, int64, int, int) {
	t.Helper()
	destination := uuid.New()
	destinationName := fmt.Sprintf("scaling-paste-%d-destination", size)
	entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, destination, destinationName, destinationName, "", "")
	projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", destination)
	linkedAt := createdAt.Add(-time.Minute)
	records := make([]uuid.UUID, (size+1)/2)
	sequenceNo := 0
	for index := range records {
		recordID := uuid.New()
		name := fmt.Sprintf("scaling-paste-%d-%d", size, index)
		entitytest.SeedHostRecord(t, harness.DB, incidentID, actorID, recordID, name, name, "", "")
		projectiontest.RefreshRows(t, harness.DB, "cartulary.view.hosts.v1", recordID)
		sequenceNo++
		seedRollbackHostPatchEntry(t, harness.DB, incidentID, actorID, changeSetID, recordID, sequenceNo, createdAt, name, name+" after")
		linkID := uuid.New()
		linktest.InsertLink(t, harness.DB, linktest.Link{
			RecordLinkID: linkID, IncidentID: incidentID, SourceID: recordID, TargetID: destination,
			LinkType: "references_record", CreatedBy: actorID, CreatedAt: linkedAt,
		})
		after := linkValueWithTimestamps(linkID, incidentID, recordID, destination, "references_record", nil, "manual", actorID, linkedAt, nil)
		sequenceNo++
		insertMutation(t, harness.DB, changeSetID, sequenceNo, "record_link", linkID.String(), "create", nil, after)
		records[index] = recordID
	}
	var rowVersion int64
	if err := harness.DB.QueryRow(`SELECT row_version FROM records WHERE record_id = $1`, records[0]).Scan(&rowVersion); err != nil {
		t.Fatal(err)
	}
	return records[0], rowVersion, sequenceNo, len(records) + 1
}

// measureChangeSetRollback seeds one change set of shape and times the
// history read and rollback of its member. It also returns how many records
// the rollback should affect.
func measureChangeSetRollback(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, incidentID uuid.UUID, actorID uuid.UUID, createdAt time.Time, shape changeSetRollbackScalingShape, size int) (changeSetRollbackScalingObservation, int) {
	t.Helper()
	var observation changeSetRollbackScalingObservation
	seedStarted := time.Now()
	changeSetID := uuid.New()
	seedChangeSet(t, harness.DB, historySeed{IncidentID: incidentID, ActorID: actorID, ChangeSetID: changeSetID, CreatedAt: createdAt, Source: "workbook.records.patch"})
	member, rowVersion, mutations, affected := shape.seed(t, harness, incidentID, actorID, changeSetID, createdAt, size)
	observation.Mutations = mutations
	observation.SeedMS = elapsedMS(seedStarted)
	observation.AnalyzeMS = analyzeChangeSetRollbackScalingDatabase(t, harness)

	for range changeSetRollbackScalingHistorySamples {
		started := time.Now()
		getHistory(t, harness.Server.HTTP.URL, login, member, "")
		observation.HistoryReadMS = append(observation.HistoryReadMS, elapsedMS(started))
	}

	body := map[string]any{
		"base_row_version": rowVersion,
		"client_txn_id":    fmt.Sprintf("txn-rx2-scaling-%s-%d", shape.name, size),
		"target":           map[string]any{"kind": "change_set", "change_set_id": changeSetID.String()},
	}
	started := time.Now()
	resp := rollbackRecord(t, harness, login, member, body)
	observation.RollbackMS = elapsedMS(started)
	observation.RollbackStatus = resp.StatusCode
	if resp.StatusCode != http.StatusOK {
		t.Logf("%s rollback of %d mutations: %#v", shape.name, size, httptestx.ReadJSONBody(t, resp))
		return observation, affected
	}
	data := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)["data"].(map[string]any)
	affectedIDs, _ := data["affected_record_ids"].([]any)
	observation.AffectedRecords = len(affectedIDs)
	return observation, affected
}

// analyzeChangeSetRollbackScalingDatabase gathers planner statistics for the
// whole database and fails if a table that holds rows still has none, since a
// table ANALYZE may not process is skipped with only a warning.
func analyzeChangeSetRollbackScalingDatabase(t *testing.T, harness *appsupport.ServerHarness) float64 {
	t.Helper()
	started := time.Now()
	if _, err := harness.DB.Exec(`ANALYZE`); err != nil {
		t.Fatalf("analyze scaling database: %v", err)
	}
	elapsed := elapsedMS(started)
	var unanalyzed []string
	rows, err := harness.DB.Query(`
SELECT relname
  FROM pg_class
 WHERE relnamespace = 'public'::regnamespace
   AND relkind = 'r'
   AND reltuples < 0
   AND pg_relation_size(oid) > 0
 ORDER BY relname`)
	if err != nil {
		t.Fatalf("list unanalyzed tables: %v", err)
	}
	defer rows.Close()
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			t.Fatalf("scan unanalyzed table: %v", err)
		}
		unanalyzed = append(unanalyzed, name)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list unanalyzed tables: %v", err)
	}
	if len(unanalyzed) > 0 {
		t.Fatalf("tables holding rows have no planner statistics after ANALYZE: %v", unanalyzed)
	}
	return elapsed
}

func elapsedMS(started time.Time) float64 {
	return float64(time.Since(started).Microseconds()) / 1000
}
