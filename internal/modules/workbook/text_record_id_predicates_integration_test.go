package workbook_test

import (
	"context"
	"fmt"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// TestTextPredicates_Integration checks the Core 01 REQ-01-719 predicates
// through the public routes on all six surfaces that declare them (Core 04
// AC-694): each is discoverable as a filter-only synthetic predicate, a token
// in each source field matches its row, a token held only by another field
// matches nothing, and every query token must match. Notes keep the rows the
// statement before the generalization returned.
func TestTextPredicates_Integration(t *testing.T) {
	h, login, _, incident := ConflictFixture(t, "text-predicates", "IR-TEXT-PREDICATES")
	create := func(view string, body map[string]any) string {
		t.Helper()
		return requireWorkbookCreate(t, h, login, incident, view, body)["row"].(map[string]any)["record_id"].(string)
	}
	matches := func(view, predicate, query string) []string {
		t.Helper()
		url := h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/" + view + "/query"
		body := map[string]any{"filters": []map[string]any{{"field_key": predicate, "op": "full_text", "arg": map[string]any{"query": query}}}}
		return sortedRowIDs(queryWorkbook(t, h, login, url, body))
	}

	// Each case writes one row per source field holding a token no other row
	// holds, one row whose token is only in a field outside the sources, and
	// one row holding two tokens. The base values keep every row creatable
	// without repeating a token.
	type sourceToken struct {
		fieldKey string
		value    any
		token    string
	}
	for _, tc := range []struct {
		view, predicate, label string
		base                   func(index int) map[string]any
		sources                []sourceToken
		other                  sourceToken
		pair                   map[string]any
		pairQuery              string
	}{
		{
			view: TimelineViewSchemaID, predicate: "timeline.full_text", label: "Text",
			base: func(index int) map[string]any {
				return map[string]any{"timeline.activity_synopsis_text": fmt.Sprintf("plain row %d", index)}
			},
			sources: []sourceToken{
				{"timeline.activity_synopsis_text", "Synopsisword logon", "synopsisword"},
				{"timeline.raw_activity_text", "EventID=4624 Rawword", "rawword"},
				{"timeline.device_object_text", "WS-Deviceword-01", "deviceword"},
				{"timeline.ip_address_text", "10.0.0.5 ipword", "ipword"},
				{"timeline.data_source_text", "Sourceword.evtx", "sourceword"},
				{"timeline.mitre_stage_text", "Mitreword", "mitreword"},
			},
			other:     sourceToken{"timeline.analyst_text", "Analystword", "analystword"},
			pair:      map[string]any{"timeline.activity_synopsis_text": "Firstpair", "timeline.raw_activity_text": "secondpair"},
			pairQuery: "firstpair secondpair",
		},
		{
			view: "cartulary.view.hosts.v1", predicate: "host.full_text", label: "Text",
			base: func(index int) map[string]any {
				return map[string]any{"host.display_name": fmt.Sprintf("Plain host %d", index)}
			},
			sources: []sourceToken{
				{"host.display_name", "Displayword host", "displayword"},
				{"host.hostname", "hostnameword", "hostnameword"},
				{"host.fqdn", "fqdnword.example.test", "fqdnword"},
			},
			other:     sourceToken{"host.location", "Locationword", "locationword"},
			pair:      map[string]any{"host.display_name": "Firstpair host", "host.hostname": "secondpair"},
			pairQuery: "firstpair secondpair",
		},
		{
			view: "cartulary.view.identities.v1", predicate: "identity.full_text", label: "Text",
			base: func(index int) map[string]any {
				return map[string]any{"identity.display_name": fmt.Sprintf("Plain identity %d", index)}
			},
			sources: []sourceToken{
				{"identity.display_name", "Displayword person", "displayword"},
				{"identity.upn", "upnword@corp.test", "upnword"},
				{"identity.email", "emailword@mail.test", "emailword"},
				{"identity.sam_account_name", "samword", "samword"},
			},
			other:     sourceToken{"identity.privilege_level", "Privilegeword", "privilegeword"},
			pair:      map[string]any{"identity.display_name": "Firstpair person", "identity.sam_account_name": "secondpair"},
			pairQuery: "firstpair secondpair",
		},
		{
			view: "cartulary.view.evidence.v1", predicate: "evidence.full_text", label: "Text",
			base: func(index int) map[string]any {
				return map[string]any{"evidence.title": fmt.Sprintf("Plain evidence %d", index)}
			},
			sources:   []sourceToken{{"evidence.title", "Titleword image", "titleword"}},
			other:     sourceToken{"evidence.collector_party_text", "Collectorword", "collectorword"},
			pair:      map[string]any{"evidence.title": "Firstpair secondpair image"},
			pairQuery: "firstpair secondpair",
		},
		{
			view: "cartulary.view.notes.v1", predicate: "note.full_text", label: "Full Text",
			base: func(index int) map[string]any {
				return map[string]any{"note.title": fmt.Sprintf("Plain note %d", index)}
			},
			sources: []sourceToken{
				{"note.title", "Titleword note", "titleword"},
				{"note.body", "Bodyword text", "bodyword"},
			},
			other:     sourceToken{"note.tags", collectionActions(map[string]any{"op": "add_tag", "tag_name": "tagword"}), "tagword"},
			pair:      map[string]any{"note.title": "Firstpair note", "note.body": "secondpair"},
			pairQuery: "firstpair secondpair",
		},
		{
			view: "cartulary.view.findings.v1", predicate: "finding.full_text", label: "Text",
			base: func(index int) map[string]any {
				return map[string]any{"finding.statement": fmt.Sprintf("Plain finding %d", index)}
			},
			sources:   []sourceToken{{"finding.statement", "Statementword observed", "statementword"}},
			other:     sourceToken{"finding.kind", "hypothesis", "hypothesis"},
			pair:      map[string]any{"finding.statement": "Firstpair and secondpair observed"},
			pairQuery: "firstpair secondpair",
		},
	} {
		t.Run(tc.predicate, func(t *testing.T) {
			requireSyntheticPredicate(t, h, login, tc.view, tc.predicate, tc.label, "full_text")
			row := func(index int, values map[string]any) string {
				t.Helper()
				body := tc.base(index)
				body["client_txn_id"] = fmt.Sprintf("%s-%d", tc.predicate, index)
				for key, value := range values {
					body[key] = value
				}
				return create(tc.view, body)
			}
			for index, source := range tc.sources {
				id := row(index, map[string]any{source.fieldKey: source.value})
				if got := matches(tc.view, tc.predicate, source.token); !slices.Equal(got, []string{id}) {
					t.Fatalf("a token in %s must match its row: got %v want [%s]", source.fieldKey, got, id)
				}
			}
			row(len(tc.sources), map[string]any{tc.other.fieldKey: tc.other.value})
			if got := matches(tc.view, tc.predicate, tc.other.token); len(got) != 0 {
				t.Fatalf("a token only in %s must match nothing, got %v", tc.other.fieldKey, got)
			}
			pair := row(len(tc.sources)+1, tc.pair)
			if got := matches(tc.view, tc.predicate, tc.pairQuery); !slices.Equal(got, []string{pair}) {
				t.Fatalf("a row holding every token must match, got %v want [%s]", got, pair)
			}
			if got := matches(tc.view, tc.predicate, strings.Fields(tc.pairQuery)[0]+" "+tc.sources[0].token); len(got) != 0 {
				t.Fatalf("every query token must match within one row, got %v", got)
			}
		})
	}

	// The generalized note predicate returns the rows of the statement it
	// replaced: each folded token an element of the title and body split into
	// runs of letters and digits.
	t.Run("note.full_text keeps its earlier rows", func(t *testing.T) {
		for index, note := range []struct{ title, body string }{
			{"Alpha Delta", "Responder contained shell"},
			{"Powershell only", ""},
			{"Phrase note", "alpha middle shell"},
			{"Wildcard note", "shells alpha"},
			{"Cafe note", "cafe token"},
			{"Accent note", "café token"},
			{"Joined", "alpha-shell/beta_gamma"},
		} {
			body := map[string]any{"client_txn_id": fmt.Sprintf("note-earlier-%d", index), "note.title": note.title}
			if note.body != "" {
				body["note.body"] = note.body
			}
			create("cartulary.view.notes.v1", body)
		}
		earlier := func(tokens []string) []string {
			t.Helper()
			var matched []string
			for index, token := range tokens {
				rows, err := h.DB.QueryContext(context.Background(), `
SELECT p.record_id::text
  FROM artifact_grid_projection p
  JOIN records r
    ON r.incident_id = p.incident_id
   AND r.record_id = p.record_id
   AND r.deleted_at IS NULL
 WHERE p.incident_id = $1
   AND p.artifact_type = 'note'
   AND $2 = ANY(regexp_split_to_array(lower(coalesce(p.title, '') || ' ' || coalesce(p.body, '')), '[^[:alnum:]]+'))
`, incident, token)
				if err != nil {
					t.Fatalf("earlier note statement: %v", err)
				}
				ids := []string{}
				for rows.Next() {
					var id string
					if err := rows.Scan(&id); err != nil {
						t.Fatalf("scan earlier note row: %v", err)
					}
					ids = append(ids, id)
				}
				if err := rows.Err(); err != nil {
					t.Fatalf("earlier note rows: %v", err)
				}
				rows.Close()
				if index == 0 {
					matched = ids
				} else {
					matched = slices.DeleteFunc(matched, func(id string) bool { return !slices.Contains(ids, id) })
				}
			}
			slices.Sort(matched)
			return matched
		}
		// The queries are already folded tokens, so the earlier statement
		// receives exactly the tokens the route normalizes them to.
		for _, tokens := range [][]string{{"shell"}, {"alpha", "shell"}, {"alpha"}, {"cafe"}, {"token"}, {"beta", "gamma"}, {"gamma"}, {"powershell"}, {"note"}, {"middle", "phrase", "shell"}} {
			want := earlier(tokens)
			if got := matches("cartulary.view.notes.v1", "note.full_text", strings.Join(tokens, " ")); !slices.Equal(got, want) {
				t.Fatalf("note.full_text %q: got %v, the earlier statement returned %v", tokens, got, want)
			}
		}
	})

	t.Run("folded operands preserve combining boundaries across pages", func(t *testing.T) {
		const hosts, notes = "cartulary.view.hosts.v1", "cartulary.view.notes.v1"
		ids := map[string][]string{}
		formatIDs := map[string]string{}
		for index, value := range []string{"ß\u0301", "ẞ\u0301", "sś", "\ufeffß\u0301"} {
			name := fmt.Sprintf("composition-%d", index)
			host := create(hosts, map[string]any{"client_txn_id": name + "-host", "host.display_name": name, "host.location": value})
			note := create(notes, map[string]any{"client_txn_id": name + "-note", "note.title": name,
				"note.tags": collectionActions(map[string]any{"op": "add_tag", "tag_name": value})})
			if index < 2 {
				ids[hosts] = append(ids[hosts], host)
				ids[notes] = append(ids[notes], note)
			} else if index == 3 {
				formatIDs[hosts], formatIDs[notes] = host, note
			}
		}
		for _, tc := range []struct{ view, key, op, member string }{
			{hosts, "host.location", "eq", "value"},
			{hosts, "host.location", "eq", "values"},
			{hosts, "host.location", "prefix", "value"},
			{notes, "note.tags", "contains_any", "values"},
			{notes, "note.tags", "contains_all", "values"},
		} {
			url := h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/" + tc.view + "/query"
			filters := func(text string) []any {
				var value any = text
				if tc.member == "values" {
					value = []any{text}
				}
				return []any{map[string]any{"field_key": tc.key, "op": tc.op, "arg": map[string]any{tc.member: value}}}
			}
			if tc.view == notes {
				for _, raw := range []string{"\tpriority", "priority\u0085"} {
					response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, url, map[string]any{"filters": filters(raw)}, httptestx.WithCookies(login.Session))
					body := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_view_query")
					if body["error"].(map[string]any)["details"].(map[string]any)["reason_code"] != "invalid_filter_operand" {
						t.Fatalf("expected invalid filter operand for %s", tc.op)
					}
				}
			}
			format := queryWorkbook(t, h, login, url, map[string]any{"filters": filters("\ufeffß\u0301")})
			if got := sortedRowIDs(format); !slices.Equal(got, []string{formatIDs[tc.view]}) {
				t.Fatalf("%+v format character changed membership: %v", tc, got)
			}
			first := queryWorkbook(t, h, login, url, map[string]any{"limit": 1, "filters": filters("ß\u0301")})
			meta := first["meta"].(map[string]any)["query"].(map[string]any)["filters"]
			if !reflect.DeepEqual(meta, filters("ß\u0301")) {
				t.Fatalf("%+v metadata: %v", tc, meta)
			}
			for _, next := range []any{meta, filters("ẞ\u0301")} {
				second := queryWorkbook(t, h, login, url, map[string]any{"limit": 1, "filters": next, "cursor_token": responsePaging(first)["next_cursor"]})
				got := append(sortedRowIDs(first), sortedRowIDs(second)...)
				slices.Sort(got)
				slices.Sort(ids[tc.view])
				if !slices.Equal(got, ids[tc.view]) || responsePaging(second)["has_more"] != false {
					t.Fatalf("%+v rows %v, want %v and exhaustion", tc, got, ids[tc.view])
				}
			}
		}
	})

	// Stored tokens are folded as query tokens are, by full Unicode case
	// folding (REQ-01-488), and a token is a run of Unicode letters and
	// numbers whatever the database's locale. Lowercasing alone missed each
	// of these rows.
	t.Run("stored tokens fold as query tokens do", func(t *testing.T) {
		note := func(key, title string) string {
			t.Helper()
			return create("cartulary.view.notes.v1", map[string]any{"client_txn_id": "note-fold-" + key, "note.title": title})
		}
		sharp, ligature, dotted, superscript := note("sharp", "Straße closure"), note("ligature", "Recovered ﬁle"), note("dotted", "İstanbul office"), note("superscript", "Area x² notes")
		for query, want := range map[string][]string{
			"STRASSE":  {sharp},
			"straße":   {sharp},
			"file":     {ligature},
			"İSTANBUL": {dotted},
			// The dot is not folded away: diacritics stay significant.
			"istanbul": nil,
			"X²":       {superscript},
		} {
			if got := matches("cartulary.view.notes.v1", "note.full_text", query); !slices.Equal(got, want) {
				t.Fatalf("note.full_text %q: got %v want %v", query, got, want)
			}
		}
		other := note("dotted-second", "İstanbul airport")
		url := h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/cartulary.view.notes.v1/query"
		first := queryWorkbook(t, h, login, url, map[string]any{"limit": 1, "filters": []any{map[string]any{"field_key": "note.full_text", "op": "full_text", "arg": map[string]any{"query": "İSTANBUL İstanbul"}}}})
		filters := first["meta"].(map[string]any)["query"].(map[string]any)["filters"]
		second := queryWorkbook(t, h, login, url, map[string]any{"limit": 1, "cursor_token": responsePaging(first)["next_cursor"], "filters": filters})
		got := append(sortedRowIDs(first), sortedRowIDs(second)...)
		slices.Sort(got)
		want := []string{dotted, other}
		slices.Sort(want)
		if !slices.Equal(got, want) || !reflect.DeepEqual(filters, second["meta"].(map[string]any)["query"].(map[string]any)["filters"]) {
			t.Fatalf("canonical replay: %v, want %v, filters %v", got, want, filters)
		}
	})
}

// TestRecordIDPredicates_Integration checks the Core 01 REQ-01-720 predicates
// through the public routes on all six surfaces that declare them (Core 04
// AC-695): each is discoverable as a filter-only synthetic predicate, one to
// 100 identifiers return exactly the active rows among them in the ordinary
// sort order, a malformed operand fails, and an identifier that is absent,
// deleted, merged away, or in another incident returns the same empty page.
func TestRecordIDPredicates_Integration(t *testing.T) {
	h, login, _, incident := ConflictFixture(t, "record-id-predicates", "IR-RECORD-ID-PREDICATES")
	create := func(view string, body map[string]any) string {
		t.Helper()
		return requireWorkbookCreate(t, h, login, incident, view, body)["row"].(map[string]any)["record_id"].(string)
	}
	queryURL := func(view string) string {
		return h.Server.HTTP.URL + "/api/v1/incidents/" + incident.String() + "/views/" + view + "/query"
	}
	page := func(view, predicate string, ids []string) map[string]any {
		t.Helper()
		body := map[string]any{"filters": []map[string]any{{"field_key": predicate, "op": "eq", "arg": map[string]any{"values": ids}}}}
		return queryWorkbook(t, h, login, queryURL(view), body)
	}
	absentIDs := func(count int) []string {
		ids := make([]string, count)
		for index := range ids {
			ids[index] = fmt.Sprintf("00000000-0000-4000-8000-%012d", index+1)
		}
		return ids
	}

	for _, tc := range []struct {
		view, predicate string
		row             func(index int) map[string]any
	}{
		{TimelineViewSchemaID, "timeline.record_id", func(index int) map[string]any {
			return map[string]any{"timeline.activity_synopsis_text": fmt.Sprintf("Record row %d", index)}
		}},
		{"cartulary.view.hosts.v1", "host.record_id", func(index int) map[string]any {
			return map[string]any{"host.display_name": fmt.Sprintf("Record host %d", 3-index)}
		}},
		{"cartulary.view.identities.v1", "identity.record_id", func(index int) map[string]any {
			return map[string]any{"identity.display_name": fmt.Sprintf("Record identity %d", 3-index)}
		}},
		{"cartulary.view.evidence.v1", "evidence.record_id", func(index int) map[string]any {
			return map[string]any{"evidence.title": fmt.Sprintf("Record evidence %d", index)}
		}},
		{"cartulary.view.notes.v1", "note.record_id", func(index int) map[string]any {
			return map[string]any{"note.title": fmt.Sprintf("Record note %d", index)}
		}},
		{"cartulary.view.findings.v1", "finding.record_id", func(index int) map[string]any {
			return map[string]any{"finding.statement": fmt.Sprintf("Record finding %d", index)}
		}},
	} {
		t.Run(tc.predicate, func(t *testing.T) {
			requireSyntheticPredicate(t, h, login, tc.view, tc.predicate, "Record", "eq")
			ids := make([]string, 0, 3)
			for index := range 3 {
				body := tc.row(index)
				body["client_txn_id"] = fmt.Sprintf("%s-%d", tc.predicate, index)
				ids = append(ids, create(tc.view, body))
			}
			// The ordinary order is the unfiltered page's order of the same rows.
			requested := []string{ids[2], ids[0]}
			ordinary := slices.DeleteFunc(rowIDs(responseRows(queryWorkbook(t, h, login, queryURL(tc.view), map[string]any{}))), func(id string) bool {
				return !slices.Contains(requested, id)
			})
			for name, operand := range map[string][]string{
				"one identifier":               {ids[1]},
				"two identifiers":              requested,
				"100 identifiers":              append(slices.Clone(requested), absentIDs(98)...),
				"duplicates coalescing to 100": append(append(slices.Clone(requested), absentIDs(98)...), requested...),
			} {
				t.Run(name, func(t *testing.T) {
					want := ordinary
					if len(operand) == 1 {
						want = operand
					}
					if got := rowIDs(responseRows(page(tc.view, tc.predicate, operand))); !slices.Equal(got, want) {
						t.Fatalf("got %v want %v", got, want)
					}
				})
			}

			for name, arg := range map[string]any{
				"single value":    map[string]any{"value": ids[0]},
				"null":            map[string]any{"value": nil},
				"empty set":       map[string]any{"values": []string{}},
				"101 identifiers": map[string]any{"values": append(absentIDs(100), ids[0])},
				"malformed":       map[string]any{"values": []string{strings.ToUpper(ids[0])}},
			} {
				t.Run("rejects "+name, func(t *testing.T) {
					response := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, queryURL(tc.view), map[string]any{
						"filters": []map[string]any{{"field_key": tc.predicate, "op": "eq", "arg": arg}},
					}, httptestx.WithCookies(login.Session))
					body := httptestx.RequireErrorEnvelope(t, response, http.StatusBadRequest, "invalid_view_query")
					details := body["error"].(map[string]any)["details"].(map[string]any)
					if details["reason_code"] != "invalid_filter_operand" || details["field_key"] != tc.predicate || details["filter_index"] != float64(0) {
						t.Fatalf("expected invalid_filter_operand at filter 0, got %#v", details)
					}
				})
			}
		})
	}

	t.Run("inactive identifiers are indistinguishable", func(t *testing.T) {
		foreign := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "rid-foreign", "incident_key": "IR-RECORD-ID-FOREIGN", "title": "Foreign"})
		foreignIncident := storesupport.MustUUID(t, foreign["incident_id"].(string))
		foreignHost := requireWorkbookCreate(t, h, login, foreignIncident, "cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rid-foreign-host", "host.display_name": "Foreign host"})["row"].(map[string]any)["record_id"].(string)

		loser := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rid-host-loser", "host.display_name": "Merged host"})
		survivor := create("cartulary.view.hosts.v1", map[string]any{"client_txn_id": "rid-host-survivor", "host.display_name": "Surviving host"})
		merge := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, h.Server.HTTP.URL+"/api/v1/records/"+survivor+"/merge",
			map[string]any{"loser_record_id": loser, "survivor_base_row_version": 1, "loser_base_row_version": 1, "client_txn_id": "rid-merge"},
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
		httptestx.RequireSuccessEnvelope(t, merge, http.StatusOK)

		deleted := create("cartulary.view.notes.v1", map[string]any{"client_txn_id": "rid-note-deleted", "note.title": "Note to delete"})
		httptestx.RequireSuccessData(t, doWorkbookJSON(t, h, login, http.MethodDelete, uuid.Nil, "", storesupport.MustUUID(t, deleted), map[string]any{"client_txn_id": "rid-delete-note", "base_row_version": 1}), http.StatusOK)

		absent := "7b1c2c2e-6f0a-4a57-9f3e-5c0f1d2e3a4b"
		for _, tc := range []struct {
			name, view, predicate, operand string
		}{
			{"merged away", "cartulary.view.hosts.v1", "host.record_id", loser},
			{"in another incident", "cartulary.view.hosts.v1", "host.record_id", foreignHost},
			{"deleted", "cartulary.view.notes.v1", "note.record_id", deleted},
		} {
			t.Run(tc.name, func(t *testing.T) {
				empty := page(tc.view, tc.predicate, []string{absent})["data"].(map[string]any)
				if rows := empty["rows"].([]any); len(rows) != 0 {
					t.Fatalf("an absent identifier must match nothing, got %d rows", len(rows))
				}
				got := page(tc.view, tc.predicate, []string{tc.operand})["data"].(map[string]any)
				if !reflect.DeepEqual(got["rows"], empty["rows"]) || !reflect.DeepEqual(got["page"], empty["page"]) {
					t.Fatalf("a %s identifier must be indistinguishable from an absent one: %#v", tc.name, got)
				}
			})
		}
		// A merged-away identifier does not redirect to its survivor.
		if got := rowIDs(responseRows(page("cartulary.view.hosts.v1", "host.record_id", []string{loser, survivor}))); !slices.Equal(got, []string{survivor}) {
			t.Fatalf("only the survivor's own identifier selects it, got %v", got)
		}
	})
}

// requireSyntheticPredicate checks that the view schema publishes predicate
// as a filter-only synthetic predicate with its label and one operator (Core
// 01 REQ-01-719, REQ-01-720).
func requireSyntheticPredicate(t testing.TB, h *appsupport.ServerHarness, login authcookietest.AuthCookies, view, predicate, label, op string) {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, h.Server.HTTP.URL+"/api/v1/view-schemas/"+view, nil, httptestx.WithCookies(login.Session))
	schema := httptestx.RequireSuccessData(t, response, http.StatusOK)
	want := map[string]any{"field_key": predicate, "label": label, "filter_ops": []any{op}}
	declared := false
	for _, raw := range schema["synthetic_filter_predicates"].([]any) {
		declared = declared || reflect.DeepEqual(raw, want)
	}
	if !declared {
		t.Fatalf("%s must publish %#v, got %#v", view, want, schema["synthetic_filter_predicates"])
	}
	for _, raw := range schema["fields"].([]any) {
		if raw.(map[string]any)["field_key"] == predicate {
			t.Fatalf("%s must not publish %s as a field", view, predicate)
		}
	}
	for _, member := range []string{"sort_fields", "grouping_fields"} {
		keys, _ := schema[member].([]any)
		for _, key := range keys {
			if key == predicate {
				t.Fatalf("%s must not list %s in %s", view, predicate, member)
			}
		}
	}
}

func sortedRowIDs(envelope map[string]any) []string {
	ids := rowIDs(responseRows(envelope))
	slices.Sort(ids)
	return ids
}
