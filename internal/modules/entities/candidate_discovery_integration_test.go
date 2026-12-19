package entities_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/entities/candidates"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtureartifacts"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

func TestEntityCandidateDiscovery_Integration(t *testing.T) {
	h := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity-candidate-discovery", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incident := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "candidate-incident", "incident_key": "IR-CANDIDATES", "title": "Candidate discovery"})
	incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
	for i := 0; i < 105; i++ {
		entitytest.SeedHostRecord(t, h.DB, incidentID, actor, uuid.New(), fmt.Sprintf("A host %03d", i), fmt.Sprintf("host-%03d", i), "", "")
	}
	target := uuid.New()
	entitytest.SeedHostRecord(t, h.DB, incidentID, actor, target, "Zulu Café", "zulu", "zulu.example.test", "device-unique")
	entitytest.SeedEntityAlias(t, h.DB, incidentID, actor, target, "host", "Distinct Alias")
	deleted, merged := uuid.New(), uuid.New()
	entitytest.SeedHostRecord(t, h.DB, incidentID, actor, deleted, "Deleted target", "deleted", "", "")
	entitytest.SeedHostRecord(t, h.DB, incidentID, actor, merged, "Merged target", "merged", "", "")
	transitionEntityClaimLifecycle(t, h.DB, deleted, actor, true)
	setEntityClaimMergeState(t, h.DB, merged, target, actor, true)
	identity := uuid.New()
	entitytest.SeedIdentityRecord(t, h.DB, incidentID, actor, identity, "Identity", "unique@example.test", "mail@example.test", "sam-unique")
	for _, entry := range []struct{ value, classification string }{{"preserved-match", "suggestion_only"}, {"exact-marker", "exact_match_reuse"}, {"excluded-marker", "provenance_only"}} {
		_, err := h.DB.Exec(`INSERT INTO entity_preserved_identifiers(incident_id,record_id,entity_type,identifier_type,raw_value,normalized_value,classification,created_by_user_id) VALUES($1,$2,'host','hostname',$3,$3,$4,$5)`, incidentID, target, entry.value, entry.classification, actor)
		if err != nil {
			t.Fatal(err)
		}
	}
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := h.DB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}
	exec(`UPDATE identities SET sid='sid-unique', aad_object_id='object-unique' WHERE record_id=$1`, identity)
	entitytest.SeedEntityAlias(t, h.DB, incidentID, actor, target, "host", "retired-alias")
	exec(`UPDATE entity_aliases SET deleted_at=now() WHERE record_id=$1 AND raw_text='retired-alias'`, target)
	exec(`INSERT INTO entity_preserved_identifiers(incident_id,record_id,entity_type,identifier_type,raw_value,normalized_value,classification,created_by_user_id,deleted_at) VALUES($1,$2,'host','hostname','retired-identifier','retired-identifier','suggestion_only',$3,now())`, incidentID, target, actor)
	base := h.Server.HTTP.URL + "/api/v1/incidents/" + incidentID.String() + "/entity-candidates"
	before := storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM change_sets WHERE incident_id=$1`, incidentID)
	get := func(query string) map[string]any {
		t.Helper()
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+query, nil, httptestx.WithCookies(login.Session))
		return httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)
	}
	for _, search := range []string{"distinct ali", "ZULU café", "zulu example", "preserved mat", "exact mark", "device uni", " café café "} {
		envelope := get("?entity_type=host&search=" + url.QueryEscape(search))
		rows := envelope["data"].(map[string]any)["candidates"].([]any)
		if len(rows) != 1 || rows[0].(map[string]any)["record_id"] != target.String() {
			t.Fatalf("search %q: %#v", search, rows)
		}
	}
	for _, search := range []string{"excluded marker", "cafe", "retired alias", "retired identifier", "deleted target", "merged target"} {
		rows := get("?entity_type=host&search=" + url.QueryEscape(search))["data"].(map[string]any)["candidates"].([]any)
		if len(rows) != 0 {
			t.Fatalf("excluded %q: %#v", search, rows)
		}
	}
	for _, search := range []string{"sam uni", "unique example", "mail example", "sid uni", "object uni"} {
		rows := get("?entity_type=identity&search=" + url.QueryEscape(search))["data"].(map[string]any)["candidates"].([]any)
		if len(rows) != 1 || rows[0].(map[string]any)["record_id"] != identity.String() {
			t.Fatal(rows)
		}
	}
	for _, kind := range []string{"host", "identity"} {
		names := []string{"alpha", "Beta", "gamma", "Zeta"}
		for i, name := range names {
			id := uuid.New()
			if kind == "host" {
				entitytest.SeedHostRecord(t, h.DB, incidentID, actor, id, name, fmt.Sprintf("nameorder-%d", i), "", "")
			} else {
				entitytest.SeedIdentityRecord(t, h.DB, incidentID, actor, id, name, fmt.Sprintf("nameorder-%d@example.test", i), "", "")
			}
		}
		q := "?entity_type=" + kind + "&search=nameorder&limit=1"
		cursor := ""
		for i, name := range names {
			page := get(q + cursor)
			rows := page["data"].(map[string]any)["candidates"].([]any)
			if len(rows) != 1 || rows[0].(map[string]any)["display_name"] != name {
				t.Fatalf("%s candidate #%d: %#v", kind, i, rows)
			}
			if i+1 < len(names) {
				cursor = "&cursor_token=" + url.QueryEscape(page["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string))
			}
		}
	}
	first := get("?entity_type=host&limit=1")
	token := first["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
	second := get("?entity_type=host&limit=1&cursor_token=" + url.QueryEscape(token))
	if first["data"].(map[string]any)["candidates"].([]any)[0].(map[string]any)["record_id"] == second["data"].(map[string]any)["candidates"].([]any)[0].(map[string]any)["record_id"] {
		t.Fatal("continuation repeated its anchor")
	}
	for _, query := range []string{"?entity_type=identity&limit=1", "?entity_type=host&limit=2", "?entity_type=host&limit=1&search=zulu"} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+query+"&cursor_token="+url.QueryEscape(token), nil, httptestx.WithCookies(login.Session))
		httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_pagination_request")
	}
	for _, tc := range []struct{ query, code, reason string }{
		{"", "invalid_list_query", "invalid_filter_value"},
		{"?entity_type=%20host%20", "invalid_list_query", "invalid_filter_value"},
		{"?entity_type=identity+", "invalid_list_query", "invalid_filter_value"},
		{"?entity_type=host&entity_type=host", "invalid_list_query", "duplicate_query_member"},
		{"?entity_type=host&entity_type=identity&search=%ZZ", "invalid_list_query", "duplicate_query_member"},
		{"?entity_type=%&%65ntity_type=identity", "invalid_list_query", "duplicate_query_member"},
		{"?entity_type=host&%ZZ=1&%25ZZ=2&page=1", "invalid_pagination_request", "invalid_limit"},
		{"?page=1&%25ZZ=1&%ZZ=2", "invalid_pagination_request", "invalid_limit"},
		{"?%ZZ=1&%ZZ=2&page=1", "invalid_list_query", "duplicate_query_member"},
		{"?%25ZZ=1&%25%5AZ=2&page=1", "invalid_list_query", "duplicate_query_member"},
		{"?entity_type=host&unknown=%ZZ&page=2", "invalid_pagination_request", "invalid_limit"},
		{"?entity_type=host&unknown=%ZZ", "invalid_list_query", "unknown_query_member"},
		{"?entity_type=%ZZ", "invalid_list_query", "invalid_filter_value"},
		{"?entity_type=host&cursor_token=%", "invalid_pagination_request", "invalid_cursor_token"},
		{"?entity_type=host&limit=%", "invalid_pagination_request", "invalid_limit"},
		{"?entity_type=host&search=%01", "invalid_list_query", "invalid_search"},
		{"?entity_type=host&unknown=1", "invalid_list_query", "unknown_query_member"},
		{"?entity_type=host&page=1&unknown=1", "invalid_pagination_request", "invalid_limit"},
		{"?unknown=1&page=1&entity_type=host", "invalid_pagination_request", "invalid_limit"},
		{"?page=1&unknown=1&unknown=2", "invalid_list_query", "duplicate_query_member"},
	} {
		resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+tc.query, nil, httptestx.WithCookies(login.Session))
		body := httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, tc.code)
		if got := body["error"].(map[string]any)["details"].(map[string]any)["reason_code"]; got != tc.reason {
			t.Fatalf("%s: got %v want %s", tc.query, got, tc.reason)
		}
	}
	resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"?entity_type=host", nil)
	httptestx.RequireErrorEnvelope(t, resp, http.StatusUnauthorized, "session_required")
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, h.Server.HTTP.URL+"/api/v1/incidents/"+uuid.NewString()+"/entity-candidates?entity_type=host", nil, httptestx.WithCookies(login.Session))
	httptestx.RequireErrorEnvelope(t, resp, http.StatusNotFound, "incident_not_found")
	if after := storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM change_sets WHERE incident_id=$1`, incidentID); after != before {
		t.Fatal("discovery mutated revisions")
	}
	// Cursor identity and authorization are checked live, independently of mutation permission.
	other := authflowtest.SeedLocalUserRecord(t, h.DB, "candidate-reader@example.test", "Candidate reader", "CandidatePass1!", false, false, true)
	otherLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, h.Server.HTTP.URL, other.Email, "CandidatePass1!", nil)
	otherIncident := storesupport.CreateIncidentInStore(t, h.Pool, other, "candidate-other", "IR-CANDIDATE-OTHER", "Other incident")
	entitytest.SeedHostRecord(t, h.DB, otherIncident.ID, other.ID, uuid.New(), "Elsewhere target", "elsewhere", "", "")
	if rows := get("?entity_type=host&search=elsewhere")["data"].(map[string]any)["candidates"].([]any); len(rows) != 0 {
		t.Fatalf("search leaked another incident: %#v", rows)
	}
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, h.Server.HTTP.URL+"/api/v1/incidents/"+otherIncident.ID.String()+"/entity-candidates?entity_type=host", nil, httptestx.WithCookies(login.Session))
	httptestx.RequireErrorEnvelope(t, resp, http.StatusNotFound, "incident_not_found")
	exec(`WITH issued AS (INSERT INTO incident_membership_versions(incident_id,user_id,last_version) VALUES($1,$2,1) ON CONFLICT DO NOTHING) INSERT INTO incident_memberships(incident_id,user_id,role,added_by_user_id,updated_by_user_id) VALUES($1,$2,'viewer',$3,$3)`, incidentID, other.ID, actor)
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"?entity_type=host&limit=1&cursor_token="+url.QueryEscape(token), nil, httptestx.WithCookies(otherLogin.Session))
	httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_pagination_request")
	viewer := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"?entity_type=host&limit=1", nil, httptestx.WithCookies(otherLogin.Session))
	viewerToken := httptestx.RequireSuccessEnvelope(t, viewer, http.StatusOK)["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, h.Server.HTTP.URL+"/api/v1/incidents/"+otherIncident.ID.String()+"/entity-candidates?entity_type=host&limit=1&cursor_token="+url.QueryEscape(viewerToken), nil, httptestx.WithCookies(otherLogin.Session))
	httptestx.RequireErrorEnvelope(t, resp, http.StatusBadRequest, "invalid_pagination_request")
	exec(`DELETE FROM incident_memberships WHERE incident_id=$1 AND user_id=$2`, incidentID, other.ID)
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"?entity_type=host&limit=1&cursor_token="+url.QueryEscape(viewerToken), nil, httptestx.WithCookies(otherLogin.Session))
	httptestx.RequireErrorEnvelope(t, resp, http.StatusNotFound, "incident_not_found")
	exec(`UPDATE user_sessions SET revoked_at=now(),revoke_reason_code='logout' WHERE user_id=$1`, actor)
	resp = httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"?entity_type=host", nil, httptestx.WithCookies(login.Session))
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("revoked session status: %d", resp.StatusCode)
	}
	resp.Body.Close()
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := candidates.NewReader(nil).Page(ctx, candidates.Request{IncidentID: incidentID, EntityType: "host", Limit: 100}); err != context.Canceled {
		t.Fatalf("cancellation: %v", err)
	}

	// Beyond thirty source batches, sparse reads must not repeatedly order
	// the incident. Include duplicate display keys and a match at the tail.
	exec(`WITH seed AS (
 INSERT INTO records (incident_id,record_type,created_by_user_id,updated_by_user_id)
 SELECT $1,'host',$2,$2 FROM generate_series(1,3000) RETURNING record_id)
 INSERT INTO hosts (record_id,incident_id,display_name,host_state,created_by_user_id,updated_by_user_id)
 SELECT record_id,$1,'Repeated name','stub',$2,$2 FROM seed`, incidentID, actor)
	exec(`WITH seed AS (
 INSERT INTO records (incident_id,record_type,created_by_user_id,updated_by_user_id)
 SELECT $1,'identity',$2,$2 FROM generate_series(1,3000) RETURNING record_id)
 INSERT INTO identities (record_id,incident_id,display_name,identity_state,created_by_user_id,updated_by_user_id)
 SELECT record_id,$1,'Repeated name','stub',$2,$2 FROM seed`, incidentID, actor)
	for _, kind := range []string{"host", "identity"} {
		last := uuid.New()
		if kind == "host" {
			entitytest.SeedHostRecord(t, h.DB, incidentID, actor, last, "ZZZ final", "raretail", "", "")
		} else {
			entitytest.SeedIdentityRecord(t, h.DB, incidentID, actor, last, "ZZZ final", "raretail@example.test", "", "")
		}
		for _, tc := range []struct {
			search string
			count  int
		}{{"raretail", 1}, {"neverpresent", 0}, {"repeated", 1}} {
			probe := &candidateScanProbe{DB: h.Pool}
			request := candidates.Request{IncidentID: incidentID, EntityType: kind, Search: tc.search, Limit: 1}
			start := time.Now()
			result, err := candidates.NewReader(probe).Page(t.Context(), request)
			duration := time.Since(start)
			if err != nil || len(result.Candidates) != tc.count || (tc.search == "raretail" && result.Candidates[0].RecordID != last) || (result.Next != nil) != (tc.search == "repeated") {
				t.Fatalf("%s candidate matches: %v, %v", kind, result, err)
			}
			t.Logf("%s matches=%d more=%v elapsed=%v scans=%d batches=%d", kind, tc.count, result.Next != nil, duration, probe.orders, probe.batches)
			wantBatches := 1
			if kind == "host" {
				wantBatches = 2
			}
			if probe.orders != 1 || probe.batches == 0 || (result.Next != nil && probe.batches != wantBatches) || (result.Next == nil && probe.batches < 30) {
				t.Errorf("%s repeated ordering or incorrect fetch bound: %d orders, %d batches", kind, probe.orders, probe.batches)
			}
			if result.Next != nil {
				request.After = result.Next
				second, err := candidates.NewReader(h.Pool).Page(t.Context(), request)
				if err != nil || len(second.Candidates) != 1 || second.Candidates[0].RecordID.String() <= result.Next.RecordID.String() {
					t.Fatalf("tie continuation: %+v, %v", second, err)
				}
			}
		}
		// A single entity spans many fetches. Its query tokens come from
		// three different sources. Neither rows nor match state may leak
		// across an entity boundary.
		measureCandidateScan(t, h.Pool, incidentID, kind, 0)
		exec(`INSERT INTO entity_aliases(incident_id,record_id,entity_type,raw_text,normalized_text,classification,created_by_user_id)
 SELECT $1,$2,$3,'shelf-'||i,'shelf-'||i,'suggestion_only',$4 FROM generate_series(1,512) i`, incidentID, last, kind, actor)
		identifierType := "hostname"
		if kind == "identity" {
			identifierType = "sam_account_name"
		}
		exec(`INSERT INTO entity_preserved_identifiers(incident_id,record_id,entity_type,identifier_type,raw_value,normalized_value,classification,created_by_user_id)
 SELECT $1,$2,$3,$4,'legacy-'||i,'legacy-'||i,'suggestion_only',$5 FROM generate_series(1,512) i`, incidentID, last, kind, identifierType, actor)
		measureCandidateScan(t, h.Pool, incidentID, kind, 1024)
		request := candidates.Request{IncidentID: incidentID, EntityType: kind, Search: "raretail shelf 512 legacy", Limit: 1,
			After: &candidates.Position{DisplayName: "ZZZ", RecordID: uuid.New()}}
		stream := &candidateScanProbe{DB: h.Pool}
		result, err := candidates.NewReader(stream).Page(t.Context(), request)
		if err != nil || len(result.Candidates) != 1 || result.Candidates[0].RecordID != last || result.Next != nil || stream.orders != 1 || stream.batches != 11 || stream.maxFields > 6 {
			t.Fatalf("%s fan-out: %+v, %v, orders=%d batches=%d fields=%d", kind, result, err, stream.orders, stream.batches, stream.maxFields)
		}
		request.After = nil
		request.Search = "repeated shelf"
		if result, err := candidates.NewReader(h.Pool).Page(t.Context(), request); err != nil || len(result.Candidates) != 0 {
			t.Fatalf("%s combined different records: %+v, %v", kind, result, err)
		}
		for _, batch := range []int{1, 2} {
			ctx, cancel := context.WithCancel(t.Context())
			probe := &candidateScanProbe{DB: h.Pool, cancel: cancel, cancelAt: batch}
			request.After = &candidates.Position{DisplayName: "ZZZ", RecordID: uuid.New()}
			request.Search = "neverpresent"
			_, err = candidates.NewReader(probe).Page(ctx, request)
			cancel()
			if !errors.Is(err, context.Canceled) || probe.batches != batch {
				t.Fatalf("%s cancellation during identifier fetch %d: %v, batches=%d", kind, batch, err, probe.batches)
			}
		}
	}
}

// Count database work rather than asserting a machine-dependent duration.
type candidateScanProbe struct {
	dbport.DB
	orders, batches, maxFields, cancelAt int
	cancel                               context.CancelFunc
	statement                            string
	args                                 []any
	rows, maxRows, maxBytes              int
	heapSample, liveSample               uint64
}

func (p *candidateScanProbe) Query(ctx context.Context, text string, args ...any) (pgx.Rows, error) {
	p.orders++
	p.batches++
	return p.DB.Query(ctx, text, args...)
}

func (p *candidateScanProbe) BeginTx(ctx context.Context, opts pgx.TxOptions) (pgx.Tx, error) {
	tx, err := p.DB.BeginTx(ctx, opts)
	if err != nil {
		return nil, err
	}
	return &candidateScanTx{tx, p}, nil
}

type candidateScanTx struct {
	pgx.Tx
	probe *candidateScanProbe
}

func (tx *candidateScanTx) Exec(ctx context.Context, text string, args ...any) (pgconn.CommandTag, error) {
	if strings.HasPrefix(text, "DECLARE ") {
		tx.probe.orders++
		tx.probe.statement, tx.probe.args = text, args
	}
	return tx.Tx.Exec(ctx, text, args...)
}

func (tx *candidateScanTx) Query(ctx context.Context, text string, args ...any) (pgx.Rows, error) {
	if strings.HasPrefix(text, "FETCH ") {
		tx.probe.batches++
		if tx.probe.heapSample != 0 {
			var sample runtime.MemStats
			runtime.ReadMemStats(&sample)
			tx.probe.heapSample = max(tx.probe.heapSample, sample.HeapAlloc)
			// Separate still-reachable heap from transient allocations.
			// These instrumented reads are never used as latency samples.
			if tx.probe.batches%8 == 0 {
				runtime.GC()
				runtime.ReadMemStats(&sample)
				tx.probe.liveSample = max(tx.probe.liveSample, sample.HeapAlloc)
			}
		}
	}
	rows, err := tx.Tx.Query(ctx, text, args...)
	if err != nil {
		return nil, err
	}
	if tx.probe.cancel != nil && tx.probe.batches == tx.probe.cancelAt {
		tx.probe.cancel()
	}
	return &candidateScanRows{Rows: rows, probe: tx.probe}, nil
}

type candidateScanRows struct {
	pgx.Rows
	probe          *candidateScanProbe
	count, payload int
}

func (r *candidateScanRows) Scan(dest ...any) error {
	if err := r.Rows.Scan(dest...); err != nil {
		return err
	}
	r.count++
	r.probe.rows++
	for _, field := range r.RawValues() {
		r.payload += len(field)
	}
	r.probe.maxRows = max(r.probe.maxRows, r.count)
	r.probe.maxBytes = max(r.probe.maxBytes, r.payload)
	for _, field := range dest {
		if fields, ok := field.(*[]string); ok {
			r.probe.maxFields = max(r.probe.maxFields, len(*fields))
		}
	}
	return nil
}

// Retain plan shape and numeric measurements only. Plans with expressions
// would also include parameter values and the database's internal SQL.
type candidatePlan struct {
	Node       string          `json:"Node Type"`
	Relation   string          `json:"Relation Name,omitempty"`
	Rows       float64         `json:"Actual Rows"`
	Loops      int             `json:"Actual Loops"`
	Space      int             `json:"Sort Space Used,omitempty"`
	Storage    string          `json:"Sort Space Type,omitempty"`
	TempBlocks int             `json:"Temp Written Blocks"`
	Children   []candidatePlan `json:"Plans,omitempty"`
}

// Exhaustion visits the entire eligible incident. EXPLAIN the same DECLARE
// with the same parameters so the planner sees the forward cursor options.
func measureCandidateScan(t *testing.T, db dbport.DB, incident uuid.UUID, kind string, extra int) {
	t.Helper()
	probe := &candidateScanProbe{DB: db}
	request := candidates.Request{IncidentID: incident, EntityType: kind, Search: "neverpresent", Limit: 1}
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	probe.heapSample = before.HeapAlloc
	probe.liveSample = before.HeapAlloc
	page, err := candidates.NewReader(probe).Page(t.Context(), request)
	runtime.ReadMemStats(&after)
	if err != nil || len(page.Candidates) != 0 || page.Next != nil || probe.orders != 1 ||
		probe.rows < 3000+extra || probe.maxRows > 100 || probe.maxFields > 6 {
		t.Fatalf("%s scan: rows=%d batches=%d maxRows=%d maxFields=%d: %v", kind, probe.rows, probe.batches, probe.maxRows, probe.maxFields, err)
	}
	var plans []struct{ Plan candidatePlan }
	if err := db.QueryRow(t.Context(), "EXPLAIN (ANALYZE, BUFFERS, TIMING OFF, FORMAT JSON) "+probe.statement, probe.args...).Scan(&plans); err != nil {
		t.Fatal(err)
	}
	if len(plans) != 1 || plans[0].Plan.Rows != float64(probe.rows) {
		t.Fatalf("%s expected %d actual rows, plan %+v", kind, probe.rows, plans)
	}
	plan := plans[0].Plan
	sorts := 0
	var visit func(candidatePlan, bool)
	visit = func(node candidatePlan, sorted bool) {
		if node.Node == "Sort" || node.Node == "Incremental Sort" {
			sorts += node.Loops
			sorted = true
		}
		if sorted && (node.Relation == "entity_aliases" || node.Relation == "entity_preserved_identifiers") {
			t.Errorf("%s sorts hydrated identifiers", kind)
		}
		for _, child := range node.Children {
			visit(child, sorted)
		}
	}
	visit(plan, false)
	if sorts > 1 {
		t.Errorf("%s repeated sort: %d executions", kind, sorts)
	}
	root, err := fixtureartifacts.SelectedUnitRoot()
	if err != nil {
		t.Fatal(err)
	}
	evidence, err := json.MarshalIndent(map[string]any{
		"entity_type": kind, "added_identifiers": extra, "source_rows": probe.rows,
		"fetches": probe.batches, "max_batch_rows": probe.maxRows, "max_batch_payload_bytes": probe.maxBytes,
		"max_fields": probe.maxFields, "sort_executions": sorts, "plan": plan,
		"process_allocated_bytes":           after.TotalAlloc - before.TotalAlloc,
		"process_sampled_heap_growth_bytes": max(probe.heapSample, after.HeapAlloc) - before.HeapAlloc,
		"process_sampled_live_growth_bytes": probe.liveSample - before.HeapAlloc,
	}, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("candidate-scan-%s-%d.json", kind, extra)), evidence, 0o600); err != nil {
		t.Fatal(err)
	}
}
