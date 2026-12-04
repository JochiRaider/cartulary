package entities_test

// Entity state parity (Core 02 REQ-02-274, Core 04 AC-640): in the current
// profile no rule distinguishes a `stub` Host or Identity from a `canonical`
// one. Resolution, candidate discovery, merge eligibility and merge effects
// treat them alike.
import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	viewtest "github.com/JochiRaider/cartulary/internal/platform/viewschema/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestStubAndCanonicalEntitiesBehaveAlike_Integration runs one scenario in two
// incidents. Every Host and Identity is created through the route, so each
// starts `stub`; the second incident then holds them `canonical`, the reserved
// value a portability import or rollback may carry. Candidate discovery,
// exact-match reuse, mention resolution and merge must give the same results
// in both, with record identifiers replaced by their role in the scenario and
// the fixture's own state value by the word "fixture".
func TestStubAndCanonicalEntitiesBehaveAlike_Integration(t *testing.T) {
	h := appsupport.StartServer(t, appsupport.ServerOptions{Prefix: "entity-state-parity", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := authflowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := h.DB.Exec(query, args...); err != nil {
			t.Fatal(err)
		}
	}

	run := func(state string) []string {
		var outcomes []string
		note := func(format string, args ...any) { outcomes = append(outcomes, fmt.Sprintf(format, args...)) }
		incident := appsupport.CreateIncident(t, h.Server, login, map[string]any{
			"client_txn_id": "txn-entity-parity-incident-" + state,
			"incident_key":  "IR-ENTITY-PARITY-" + strings.ToUpper(state),
			"title":         "Entity state parity " + state,
		})
		incidentID := storesupport.MustUUID(t, incident["incident_id"].(string))
		roles := map[string]string{"none": "none"}
		role := func(id any) string {
			if name, ok := roles[fmt.Sprint(id)]; ok {
				return name
			}
			return fmt.Sprintf("unknown %v", id)
		}
		// A response is its status and either the row's role and version or
		// the error code.
		post := func(path string, body map[string]any) (int, map[string]any) {
			t.Helper()
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, h.Server.HTTP.URL+path, body,
				httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
			status := resp.StatusCode
			return status, httptestx.ReadJSONBody(t, resp)
		}
		errorCode := func(body map[string]any) any {
			if failure, ok := body["error"].(map[string]any); ok {
				return failure["code"]
			}
			return nil
		}
		rows := "/api/v1/incidents/" + incidentID.String() + "/views/"
		create := func(name, viewSchemaID string, values map[string]any) uuid.UUID {
			t.Helper()
			values["client_txn_id"] = "txn-entity-parity-" + state + "-" + strings.ReplaceAll(name, " ", "-")
			status, body := post(rows+viewSchemaID+"/rows", values)
			if status != http.StatusCreated {
				t.Fatalf("%s: create %s returned %d %#v", state, name, status, body)
			}
			id := body["data"].(map[string]any)["row"].(map[string]any)["record_id"].(string)
			roles[id] = name
			return storesupport.MustUUID(t, id)
		}
		host := create("host", viewtest.HostsViewSchemaID, map[string]any{"host.display_name": "Parity host", "host.hostname": "PARITY-HOST", "host.aad_device_id": "AAD-PARITY-HOST"})
		hostDuplicate := create("host duplicate", viewtest.HostsViewSchemaID, map[string]any{"host.display_name": "Parity host duplicate", "host.hostname": "PARITY-HOST-DUPLICATE"})
		identity := create("identity", viewtest.IdentitiesViewSchemaID, map[string]any{"identity.display_name": "Parity person", "identity.email": "parity.person@example.test", "identity.aad_object_id": "AAD-PARITY-PERSON"})
		identityDuplicate := create("identity duplicate", viewtest.IdentitiesViewSchemaID, map[string]any{"identity.display_name": "Parity person duplicate", "identity.email": "parity.duplicate@example.test"})

		// The state of each entity, by role; the fixture's value reads "fixture".
		states := func() string {
			t.Helper()
			result, err := h.DB.Query(`
SELECT record_id::text, host_state, COALESCE(merged_into_record_id::text, '') FROM hosts WHERE incident_id = $1
UNION ALL
SELECT record_id::text, identity_state, COALESCE(merged_into_record_id::text, '') FROM identities WHERE incident_id = $1`, incidentID)
			if err != nil {
				t.Fatal(err)
			}
			defer result.Close()
			var parts []string
			for result.Next() {
				var id, value, mergedInto string
				if err := result.Scan(&id, &value, &mergedInto); err != nil {
					t.Fatal(err)
				}
				if value == state {
					value = "fixture"
				}
				if mergedInto != "" {
					value += " into " + role(mergedInto)
				}
				parts = append(parts, role(id)+"="+value)
			}
			if err := result.Err(); err != nil {
				t.Fatal(err)
			}
			slices.Sort(parts)
			return strings.Join(parts, ", ")
		}
		// Every create gives `stub` (REQ-02-274); only the second incident is
		// then moved to the reserved value, below any route.
		if got := storesupport.QueryCount(t, h.DB, `
SELECT (SELECT count(*) FROM hosts WHERE incident_id = $1 AND host_state = 'stub')
     + (SELECT count(*) FROM identities WHERE incident_id = $1 AND identity_state = 'stub')`, incidentID); got != 4 {
			t.Fatalf("%s: %d of 4 created entities are stub: %s", state, got, states())
		}
		if state != "stub" {
			exec(`UPDATE hosts SET host_state = $2 WHERE incident_id = $1`, incidentID, state)
			exec(`UPDATE identities SET identity_state = $2 WHERE incident_id = $1`, incidentID, state)
		}
		note("states before: %s", states())

		candidates := func(label, query string) []string {
			t.Helper()
			resp := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, h.Server.HTTP.URL+"/api/v1/incidents/"+incidentID.String()+"/entity-candidates?"+query, nil, httptestx.WithCookies(login.Session))
			listed := httptestx.RequireSuccessEnvelope(t, resp, http.StatusOK)["data"].(map[string]any)["candidates"].([]any)
			names := make([]string, 0, len(listed))
			for _, raw := range listed {
				row := raw.(map[string]any)
				names = append(names, fmt.Sprintf("%s v%v", role(row["record_id"]), row["row_version"]))
			}
			note("candidates %s: %v", label, names)
			return names
		}
		candidates("hosts", "entity_type=host")
		candidates("identities", "entity_type=identity")
		candidates("host by name", "entity_type=host&search="+url.QueryEscape("parity host"))
		if got := candidates("host by identifier", "entity_type=host&search="+url.QueryEscape("aad parity host")); len(got) != 1 || !strings.HasPrefix(got[0], "host v") {
			t.Fatalf("%s: the identifier search listed %v, want the host", state, got)
		}
		if got := candidates("identity by identifier", "entity_type=identity&search="+url.QueryEscape("aad parity person")); len(got) != 1 || !strings.HasPrefix(got[0], "identity v") {
			t.Fatalf("%s: the identifier search listed %v, want the identity", state, got)
		}

		// Exact-match reuse returns the existing record.
		reuse := func(name, viewSchemaID string, values map[string]any) {
			t.Helper()
			values["client_txn_id"] = "txn-entity-parity-" + state + "-reuse-" + name
			status, body := post(rows+viewSchemaID+"/rows", values)
			if data, ok := body["data"].(map[string]any); ok {
				row := data["row"].(map[string]any)
				note("reuse %s: %d %s v%v", name, status, role(row["record_id"]), row["row_version"])
				return
			}
			note("reuse %s: %d %v", name, status, errorCode(body))
		}
		reuse("host", viewtest.HostsViewSchemaID, map[string]any{"host.display_name": "Parity host", "host.aad_device_id": "AAD-PARITY-HOST"})
		reuse("identity", viewtest.IdentitiesViewSchemaID, map[string]any{"identity.display_name": "Parity person", "identity.aad_object_id": "AAD-PARITY-PERSON"})

		// Mention resolution, each mention on its own Timeline record.
		mentions := map[string]uuid.UUID{}
		resolve := func(name, entityType, fieldKey string, target uuid.UUID) {
			t.Helper()
			timelineID, mentionID := uuid.New(), uuid.New()
			timelinetest.SeedTimelineRecord(t, h.DB, incidentID, actor, timelineID)
			roles[timelineID.String()] = "timeline " + name
			entitytest.SeedMention(t, h.DB, actor, mentionID, timelineID, fieldKey, entityType, "Parity", "unresolved", nil, nil)
			mentions[name] = mentionID
			status, body := post("/api/v1/entity-mentions/"+mentionID.String()+"/resolve",
				entitytest.MentionResolveRoutePayload(1, "txn-entity-parity-"+state+"-resolve-"+strings.ReplaceAll(name, " ", "-"), entitytest.MentionActionResolve, &target, nil))
			mention := entitytest.LookupMention(t, h.DB, mentionID)
			links := storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM record_links WHERE src_record_id = $1 AND dst_record_id = $2 AND deleted_at IS NULL`, timelineID, target)
			note("resolve %s: %d %v %s %s v%d links=%d", name, status, errorCode(body), mention.ResolutionStatus, role(uuidText(mention.ResolvedRecordID)), mention.RowVersion, links)
		}
		resolve("host", "host", timelinetest.FieldHostRefs, host)
		resolve("host duplicate", "host", timelinetest.FieldHostRefs, hostDuplicate)
		resolve("identity", "identity", timelinetest.FieldIdentityRefs, identity)
		resolve("identity duplicate", "identity", timelinetest.FieldIdentityRefs, identityDuplicate)

		// Merge eligibility and effects.
		rowVersion := func(recordID uuid.UUID) int64 {
			t.Helper()
			var version int64
			if err := h.DB.QueryRow(`SELECT row_version FROM records WHERE record_id = $1`, recordID).Scan(&version); err != nil {
				t.Fatal(err)
			}
			return version
		}
		merge := func(name string, survivor, loser uuid.UUID) {
			t.Helper()
			status, body := post("/api/v1/records/"+survivor.String()+"/merge", map[string]any{
				"loser_record_id":           loser.String(),
				"survivor_base_row_version": rowVersion(survivor),
				"loser_base_row_version":    rowVersion(loser),
				"client_txn_id":             "txn-entity-parity-" + state + "-merge-" + name,
				"reason":                    "Parity merge",
			})
			if data, ok := body["data"].(map[string]any); ok {
				note("merge %s: %d %v survivor=%s v%v loser=%s v%v", name, status, data["record_type"], role(data["survivor_record_id"]), data["survivor_row_version"], role(data["loser_record_id"]), data["loser_row_version"])
				return
			}
			note("merge %s: %d %v", name, status, errorCode(body))
		}
		merge("host", host, hostDuplicate)
		merge("identity", identity, identityDuplicate)
		note("states after: %s", states())
		for _, name := range []string{"host duplicate", "identity duplicate"} {
			mention := entitytest.LookupMention(t, h.DB, mentions[name])
			note("mention %s after merge: %s %s v%d", name, mention.ResolutionStatus, role(uuidText(mention.ResolvedRecordID)), mention.RowVersion)
		}
		candidates("hosts after merge", "entity_type=host")
		candidates("identities after merge", "entity_type=identity")
		return outcomes
	}

	stub, canonical := run("stub"), run("canonical")
	if !reflect.DeepEqual(stub, canonical) {
		var diff strings.Builder
		for index := 0; index < max(len(stub), len(canonical)); index++ {
			var left, right string
			if index < len(stub) {
				left = stub[index]
			}
			if index < len(canonical) {
				right = canonical[index]
			}
			if left != right {
				fmt.Fprintf(&diff, "\n  stub:      %s\n  canonical: %s", left, right)
			}
		}
		t.Fatalf("a rule distinguishes stub from canonical:%s", diff.String())
	}
	// The scenario did what it names: both merges committed and repointed the
	// mention that named each loser.
	for _, want := range []string{
		"merge host: 200 host survivor=host",
		"merge identity: 200 identity survivor=identity",
		"mention host duplicate after merge: resolved host ",
		"mention identity duplicate after merge: resolved identity ",
	} {
		if !slices.ContainsFunc(stub, func(outcome string) bool { return strings.HasPrefix(outcome, want) }) {
			t.Errorf("no outcome starts %q in %v", want, stub)
		}
	}
}

func uuidText(id *uuid.UUID) string {
	if id == nil {
		return "none"
	}
	return id.String()
}
