package workbook_test

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

// recordReferenceFixture seeds links directly so that each fixture link has a
// known creation time, link type and field key.
type recordReferenceFixture struct {
	t        *testing.T
	harness  *appsupport.ServerHarness
	incident uuid.UUID
	actor    uuid.UUID
	base     time.Time
}

func (f recordReferenceFixture) link(src, dst uuid.UUID, linkType string, fieldKey *string, minute int) uuid.UUID {
	f.t.Helper()
	var id uuid.UUID
	if err := f.harness.DB.QueryRowContext(context.Background(), `
INSERT INTO record_links (incident_id, src_record_id, dst_record_id, link_type, field_key, provenance, owner_user_id, created_by_user_id, decided_at, created_at)
VALUES ($1, $2, $3, $4, $5, 'manual', $6, $6, $7, $7)
RETURNING record_link_id`, f.incident, src, dst, linkType, fieldKey, f.actor, f.base.Add(time.Duration(minute)*time.Minute)).Scan(&id); err != nil {
		f.t.Fatalf("seed %s link: %v", linkType, err)
	}
	return id
}

func (f recordReferenceFixture) exec(sql string, args ...any) {
	f.t.Helper()
	execSeed(f.t, f.harness, sql, args...)
}

func referenceRequest(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, recordID uuid.UUID, query string) *http.Response {
	t.Helper()
	return httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, harness.Server.HTTP.URL+"/api/v1/records/"+recordID.String()+"/references"+query, nil, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
}

type referenceItem struct {
	link        uuid.UUID
	direction   string
	linkType    string
	fieldKey    *string
	counterpart uuid.UUID
	view        string
	label       string
}

func (item referenceItem) wire() map[string]any {
	wire := map[string]any{
		"item_ref": "record_link:" + item.link.String(), "direction": item.direction, "link_type": item.linkType,
		"field_key": nil, "record_id": item.counterpart.String(), "display_text": item.label,
	}
	if item.fieldKey != nil {
		wire["field_key"] = *item.fieldKey
	}
	if item.view != "" {
		wire["view_schema_id"] = item.view
	}
	return wire
}

func wireItems(items ...referenceItem) []any {
	wire := make([]any, 0, len(items))
	for _, item := range items {
		wire = append(wire, item.wire())
	}
	return wire
}

func baseSurface(t *testing.T, recordType, artifactType string) string {
	t.Helper()
	view, ok := viewschema.BaseSurfaceFor(recordType, artifactType)
	if !ok {
		t.Fatalf("%s has no base surface", recordType)
	}
	return view
}

// TestRecordReferencesMembershipOrderAndPaging verifies Core 04 AC-630: the
// read lists exactly the member links of the six included types, incoming with
// any field key and outgoing with a null one, newest first with counterpart
// identity, base surface and label. Excluded types, tombstoned links,
// field-routed outgoing links and, for a Note, the bindings its association
// read presents never appear. Paging is keyset and the cursor is bound to
// actor, record, direction and limit.
func TestRecordReferencesMembershipOrderAndPaging(t *testing.T) {
	h, login, actorID, incidentID := ConflictFixture(t, "record-references", "IR-RECORD-REFERENCES")
	f := recordReferenceFixture{t: t, harness: h, incident: incidentID, actor: actorID, base: time.Date(2026, 11, 1, 12, 0, 0, 0, time.UTC)}
	field := func(key string) *string { return &key }
	subject := seedDecisionRecord(t, h, incidentID, actorID, "Referenced decision")
	citing := seedTaskRecord(t, h, incidentID, actorID, "Citing task")
	fieldTask := seedTaskRecord(t, h, incidentID, actorID, "Field task")
	derived := seedTaskRecord(t, h, incidentID, actorID, "Derived task")
	evidence := seedEvidenceRecord(t, h, incidentID, actorID, "Supporting evidence")
	later := seedDecisionRecord(t, h, incidentID, actorID, "Superseding decision")
	note := storesupport.MustUUID(t, CreateNote(t, h, login, incidentID, "txn-reference-note", "Citing note", "Body")["record_id"].(string))
	host := storesupport.MustUUID(t, requireWorkbookCreate(t, h, login, incidentID, "cartulary.view.hosts.v1", map[string]any{
		"client_txn_id": "txn-reference-host", "host.display_name": "Observed host", "host.hostname": "observed.reference.test",
	})["row"].(map[string]any)["record_id"].(string))
	indicator := uuid.New()
	seedRecordEnvelope(t, h, incidentID, actorID, indicator, "indicator")
	taskView, decisionView, evidenceView := baseSurface(t, "task_request", ""), baseSurface(t, "decision", ""), baseSurface(t, "evidence", "")
	noteView := baseSurface(t, "artifact", "note")

	// Members, oldest first.
	members := []referenceItem{
		{f.link(citing, subject, "references_record", nil, 1), "incoming", "references_record", nil, citing, taskView, "Citing task"},
		{f.link(fieldTask, subject, "references_record", field("task_request.related_record_ids"), 2), "incoming", "references_record", field("task_request.related_record_ids"), fieldTask, taskView, "Field task"},
		{f.link(subject, evidence, "supported_by", nil, 3), "outgoing", "supported_by", nil, evidence, evidenceView, "Supporting evidence"},
		{f.link(note, subject, "references_artifact", nil, 4), "incoming", "references_artifact", nil, note, noteView, "Citing note"},
		{f.link(subject, evidence, "attached_evidence", nil, 5), "outgoing", "attached_evidence", nil, evidence, evidenceView, "Supporting evidence"},
		{f.link(subject, derived, "derived_from", nil, 6), "outgoing", "derived_from", nil, derived, taskView, "Derived task"},
		{f.link(later, subject, "supersedes", nil, 7), "incoming", "supersedes", nil, later, decisionView, "Superseding decision"},
	}
	// Never listed: a field-routed outgoing link, the excluded types, and a
	// tombstoned member.
	f.link(subject, fieldTask, "references_record", field("decision.related_record_ids"), 8)
	f.link(subject, host, "observed_on_host", nil, 9)
	f.link(subject, indicator, "references_indicator", nil, 10)
	f.link(subject, later, "merged_into", nil, 11)
	tombstoned := f.link(derived, subject, "references_record", nil, 12)
	f.exec(`UPDATE record_links SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_link_id = $1`, tombstoned, actorID)
	newest := []referenceItem{members[6], members[5], members[4], members[3], members[2], members[1], members[0]}

	get := func(login authcookietest.AuthCookies, recordID uuid.UUID, query string) map[string]any {
		t.Helper()
		return httptestx.RequireSuccessEnvelope(t, referenceRequest(t, h, login, recordID, query), http.StatusOK)
	}
	page := get(login, subject, "")
	if data := page["data"].(map[string]any); data["record_id"] != subject.String() || !reflect.DeepEqual(data["items"], wireItems(newest...)) {
		t.Fatalf("reference page:\n got %#v\nwant %#v", data, wireItems(newest...))
	}
	if paging := page["meta"].(map[string]any)["paging"]; !reflect.DeepEqual(paging, map[string]any{"limit": float64(100), "has_more": false, "next_cursor": nil}) {
		t.Fatalf("paging = %#v", paging)
	}
	if items := get(login, subject, "?direction=incoming")["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(members[6], members[3], members[1], members[0])) {
		t.Fatalf("incoming items = %#v", items)
	}
	if items := get(login, subject, "?direction=outgoing")["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(members[5], members[4], members[2])) {
		t.Fatalf("outgoing items = %#v", items)
	}

	t.Run("keyset paging is bound to actor, record, direction and limit", func(t *testing.T) {
		var walked []any
		query := "?limit=2"
		var firstCursor string
		for pages := 0; ; pages++ {
			envelope := get(login, subject, query)
			items := envelope["data"].(map[string]any)["items"].([]any)
			if len(items) > 2 || pages > 4 {
				t.Fatalf("page %d holds %d items", pages, len(items))
			}
			walked = append(walked, items...)
			next, _ := envelope["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
			if next == "" {
				break
			}
			if firstCursor == "" {
				firstCursor = next
			}
			query = "?limit=2&cursor_token=" + url.QueryEscape(next)
		}
		if !reflect.DeepEqual(walked, wireItems(newest...)) {
			t.Fatalf("walked %#v", walked)
		}
		mismatch := func(recordID uuid.UUID, query, reason string) {
			t.Helper()
			body := httptestx.RequireErrorEnvelope(t, referenceRequest(t, h, login, recordID, query+url.QueryEscape(firstCursor)), http.StatusBadRequest, "invalid_pagination_request")
			if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"reason_code": reason}) {
				t.Fatalf("%s: details %#v", query, details)
			}
		}
		mismatch(subject, "?limit=3&cursor_token=", "cursor_query_mismatch")
		mismatch(subject, "?limit=2&direction=incoming&cursor_token=", "cursor_query_mismatch")
		mismatch(later, "?limit=2&cursor_token=", "cursor_query_mismatch")
		viewerPassword := "RecordReferenceViewer1!"
		viewer := authflowtest.SeedLocalUserRecord(t, h.DB, "record-reference-viewer@example.test", "Record Reference Viewer", viewerPassword, false, false, true)
		storesupport.SeedMembershipSQL(t, h.DB, incidentID, viewer.ID, "viewer", actorID)
		viewerLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, h.Server.HTTP.URL, viewer.Email, viewerPassword, nil)
		// Any member role reads, and another actor cannot continue the walk.
		if items := get(viewerLogin, subject, "")["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(newest...)) {
			t.Fatalf("viewer items = %#v", items)
		}
		body := httptestx.RequireErrorEnvelope(t, referenceRequest(t, h, viewerLogin, subject, "?limit=2&cursor_token="+url.QueryEscape(firstCursor)), http.StatusBadRequest, "invalid_pagination_request")
		if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"reason_code": "invalid_cursor_token"}) {
			t.Fatalf("foreign actor cursor details %#v", details)
		}
	})

	t.Run("query validation follows the Note association order", func(t *testing.T) {
		for _, test := range []struct{ query, code, reason string }{
			{"?direction=incoming&bad=%zz", "invalid_list_query", "malformed_query"},
			{"?x=1&x=2&page=1", "invalid_list_query", "duplicate_query_member"},
			{"?direction=incoming&direction=outgoing", "invalid_list_query", "duplicate_query_member"},
			{"?unknown=1&page=1", "invalid_pagination_request", "invalid_limit"},
			{"?kind=source", "invalid_list_query", "unknown_query_member"},
			{"?direction=", "invalid_list_query", "invalid_filter_value"},
			{"?direction=both&limit=0", "invalid_list_query", "invalid_filter_value"},
			{"?direction=Incoming", "invalid_list_query", "invalid_filter_value"},
			{"?limit=501", "invalid_pagination_request", "invalid_limit"},
			{"?limit=0&cursor_token=bad", "invalid_pagination_request", "invalid_limit"},
			{"?cursor_token=bad", "invalid_pagination_request", "invalid_cursor_token"},
		} {
			body := httptestx.RequireErrorEnvelope(t, referenceRequest(t, h, login, subject, test.query), http.StatusBadRequest, test.code)
			if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"reason_code": test.reason}) {
				t.Fatalf("%s: details %#v", test.query, details)
			}
		}
		for _, limit := range []string{"1", "500"} {
			get(login, subject, "?limit="+limit)
		}
	})

	t.Run("a Note withholds the bindings its association read presents", func(t *testing.T) {
		subjectNote := storesupport.MustUUID(t, CreateNote(t, h, login, incidentID, "txn-reference-subject-note", "Subject note", "Body")["record_id"].(string))
		relatedNote := storesupport.MustUUID(t, CreateNote(t, h, login, incidentID, "txn-reference-related-note", "Related note", "Body")["record_id"].(string))
		citingNote := storesupport.MustUUID(t, CreateNote(t, h, login, incidentID, "txn-reference-citing-note", "Citing related note", "Body")["record_id"].(string))
		hostView := baseSurface(t, "host", "")
		// Presented by the Note association read (REQ-01-675): a source, an
		// Evidence attachment, and an outgoing related Note.
		f.link(host, subjectNote, "references_artifact", nil, 20)
		f.link(subjectNote, evidence, "attached_evidence", nil, 21)
		f.link(subjectNote, relatedNote, "references_artifact", nil, 22)
		// Not presented there, so listed here. A related-note read lists the
		// Note's outgoing references only, so a Note that cites this one is
		// listed here.
		listed := []referenceItem{
			{f.link(citingNote, subjectNote, "references_artifact", nil, 23), "incoming", "references_artifact", nil, citingNote, noteView, "Citing related note"},
			{f.link(host, subjectNote, "references_artifact", field("host.related_record_ids"), 24), "incoming", "references_artifact", field("host.related_record_ids"), host, hostView, "Observed host"},
			{f.link(subjectNote, evidence, "references_artifact", nil, 25), "outgoing", "references_artifact", nil, evidence, evidenceView, "Supporting evidence"},
			{f.link(citing, subjectNote, "references_record", nil, 26), "incoming", "references_record", nil, citing, taskView, "Citing task"},
		}
		if items := get(login, subjectNote, "")["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(listed[3], listed[2], listed[1], listed[0])) {
			t.Fatalf("Note reference items:\n got %#v\nwant %#v", items, wireItems(listed[3], listed[2], listed[1], listed[0]))
		}
		// Withheld links never count towards a page: one item per page still
		// walks exactly the listed links.
		cursor := ""
		for index, want := range []referenceItem{listed[3], listed[1], listed[0]} {
			query := "?limit=1&direction=incoming"
			if cursor != "" {
				query += "&cursor_token=" + url.QueryEscape(cursor)
			}
			envelope := get(login, subjectNote, query)
			paging := envelope["meta"].(map[string]any)["paging"].(map[string]any)
			cursor, _ = paging["next_cursor"].(string)
			last := index == 2
			if items := envelope["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(want)) || (cursor == "") != last || paging["has_more"] != !last {
				t.Fatalf("incoming Note page %d %#v", index, envelope)
			}
		}
	})

	// walk reads every page of a record at one limit and returns each page's
	// items and paging.
	walk := func(t *testing.T, recordID uuid.UUID, limit string) (pages [][]any, paging []map[string]any) {
		t.Helper()
		query := "?limit=" + limit
		for len(pages) <= 10 {
			envelope := get(login, recordID, query)
			pages = append(pages, envelope["data"].(map[string]any)["items"].([]any))
			meta := envelope["meta"].(map[string]any)["paging"].(map[string]any)
			paging = append(paging, meta)
			next, _ := meta["next_cursor"].(string)
			if next == "" {
				return pages, paging
			}
			query = "?limit=" + limit + "&cursor_token=" + url.QueryEscape(next)
		}
		t.Fatalf("%s: more than ten pages", recordID)
		return nil, nil
	}

	t.Run("equal creation times page by descending link identity", func(t *testing.T) {
		tied := seedDecisionRecord(t, h, incidentID, actorID, "Tied decision")
		newer := seedTaskRecord(t, h, incidentID, actorID, "Newer task")
		older := seedTaskRecord(t, h, incidentID, actorID, "Older task")
		var ties []referenceItem
		for index := range 5 {
			source := seedTaskRecord(t, h, incidentID, actorID, "Tied task "+strconv.Itoa(index))
			ties = append(ties, referenceItem{f.link(source, tied, "references_record", nil, 31), "incoming", "references_record", nil, source, taskView, "Tied task " + strconv.Itoa(index)})
		}
		slices.SortFunc(ties, func(a, b referenceItem) int { return strings.Compare(b.link.String(), a.link.String()) })
		want := append([]referenceItem{{f.link(newer, tied, "references_record", nil, 32), "incoming", "references_record", nil, newer, taskView, "Newer task"}}, ties...)
		want = append(want, referenceItem{f.link(older, tied, "references_record", nil, 30), "incoming", "references_record", nil, older, taskView, "Older task"})
		pages, _ := walk(t, tied, "2")
		var walked []any
		for _, page := range pages {
			walked = append(walked, page...)
		}
		if len(pages) != 4 || !reflect.DeepEqual(walked, wireItems(want...)) {
			t.Fatalf("tied walk over %d pages:\n got %#v\nwant %#v", len(pages), walked, wireItems(want...))
		}
	})

	t.Run("exclusions across several scan windows never count towards a page", func(t *testing.T) {
		gapped := seedDecisionRecord(t, h, incidentID, actorID, "Gapped decision")
		newest := seedTaskRecord(t, h, incidentID, actorID, "Newest listed task")
		middle := seedTaskRecord(t, h, incidentID, actorID, "Middle listed task")
		excluded := func(fromMinute, count int) {
			for minute := fromMinute; minute > fromMinute-count; minute-- {
				gone := seedTaskRecord(t, h, incidentID, actorID, "Deleted citing task")
				f.link(gone, gapped, "references_record", nil, minute)
				f.exec(`UPDATE records SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_id = $1`, gone, actorID)
			}
		}
		first := referenceItem{f.link(newest, gapped, "references_record", nil, 50), "incoming", "references_record", nil, newest, taskView, "Newest listed task"}
		excluded(49, 5)
		second := referenceItem{f.link(middle, gapped, "references_record", nil, 44), "incoming", "references_record", nil, middle, taskView, "Middle listed task"}
		excluded(43, 4)
		// One item per page reads two links per scan window, so each page
		// crosses several windows of deleted counterparts, the last of them
		// trailing.
		pages, paging := walk(t, gapped, "1")
		if len(pages) != 2 || !reflect.DeepEqual(pages[0], wireItems(first)) || !reflect.DeepEqual(pages[1], wireItems(second)) {
			t.Fatalf("gapped pages %#v", pages)
		}
		if paging[0]["has_more"] != true || paging[1]["has_more"] != false || paging[1]["next_cursor"] != nil {
			t.Fatalf("gapped paging %#v", paging)
		}
	})

	t.Run("a continuation without limit keeps the cursor's limit", func(t *testing.T) {
		envelope := get(login, subject, "?limit=3")
		next := envelope["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
		continued := get(login, subject, "?cursor_token="+url.QueryEscape(next))
		paging := continued["meta"].(map[string]any)["paging"].(map[string]any)
		if items := continued["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(newest[3:6]...)) || paging["limit"] != float64(3) || paging["has_more"] != true {
			t.Fatalf("continuation without limit: items %#v paging %#v", items, paging)
		}
		last := get(login, subject, "?limit=3&cursor_token="+url.QueryEscape(paging["next_cursor"].(string)))
		if items := last["data"].(map[string]any)["items"]; !reflect.DeepEqual(items, wireItems(newest[6:]...)) || last["meta"].(map[string]any)["paging"].(map[string]any)["has_more"] != false {
			t.Fatalf("final page %#v", last)
		}
	})

	t.Run("the read writes no link, history, revision or collaboration state", func(t *testing.T) {
		state := func() map[string]string {
			t.Helper()
			snapshot := map[string]string{}
			for name, query := range map[string]string{
				"record_links":         `SELECT md5(coalesce(string_agg(l::text, ',' ORDER BY record_link_id), '')) FROM record_links l`,
				"records":              `SELECT md5(coalesce(string_agg(r::text, ',' ORDER BY record_id), '')) FROM records r`,
				"change_sets":          `SELECT count(*)::text FROM change_sets`,
				"change_set_mutations": `SELECT count(*)::text FROM change_set_mutations`,
				"record_revisions":     `SELECT count(*)::text FROM record_revisions`,
			} {
				var value string
				if err := h.DB.QueryRowContext(context.Background(), query).Scan(&value); err != nil {
					t.Fatalf("snapshot %s: %v", name, err)
				}
				snapshot[name] = value
			}
			// Intent content excludes dispatch progress, so earlier intents
			// may drain while the read runs.
			snapshot["collaboration_intents"] = fmt.Sprintf("%x", collaborationsupport.SnapshotIntentContent(t, h.DB, incidentID))
			return snapshot
		}
		before := state()
		walk(t, subject, "2")
		get(login, subject, "?direction=outgoing")
		if after := state(); !reflect.DeepEqual(after, before) {
			t.Fatalf("reading references changed state:\nbefore %v\n after %v", before, after)
		}
	})
}

// concealedReferenceResponse returns the status, the headers a client can
// observe, and the body with its request identifier removed.
func concealedReferenceResponse(t *testing.T, response *http.Response) (int, string, []byte) {
	t.Helper()
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	if requestID := response.Header.Get("X-Request-ID"); requestID != "" {
		body = bytes.ReplaceAll(body, []byte(requestID), []byte("request"))
	}
	return response.StatusCode, response.Header.Get("Content-Type") + "|" + response.Header.Get("Cache-Control"), body
}

// TestRecordReferencesConcealmentAndMergedCounterparts verifies Core 04
// AC-631: an absent, soft-deleted, merged-away or other-incident record, and a
// caller who is not a member, receive byte-identical responses; a soft-deleted
// counterpart is absent; and a counterpart merged after its link was created
// appears as its survivor.
func TestRecordReferencesConcealmentAndMergedCounterparts(t *testing.T) {
	h, login, actorID, incidentID := ConflictFixture(t, "record-reference-concealment", "IR-RECORD-REFERENCE-CONCEALMENT")
	f := recordReferenceFixture{t: t, harness: h, incident: incidentID, actor: actorID, base: time.Date(2026, 11, 2, 12, 0, 0, 0, time.UTC)}
	subject := seedDecisionRecord(t, h, incidentID, actorID, "Concealment subject")
	createHost := func(name string) (uuid.UUID, int64) {
		row := requireWorkbookCreate(t, h, login, incidentID, "cartulary.view.hosts.v1", map[string]any{
			"client_txn_id": "txn-reference-" + name, "host.display_name": name, "host.hostname": name + ".reference.test",
		})["row"].(map[string]any)
		return storesupport.MustUUID(t, row["record_id"].(string)), int64(row["row_version"].(float64))
	}
	survivor, survivorVersion := createHost("Survivor host")
	loser, loserVersion := createHost("Duplicate host")
	cited := f.link(subject, loser, "references_record", nil, 1)
	gone := seedTaskRecord(t, h, incidentID, actorID, "Deleted task")
	f.link(gone, subject, "references_record", nil, 2)
	f.exec(`UPDATE records SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_id = $1`, gone, actorID)

	merge := httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, h.Server.HTTP.URL+"/api/v1/records/"+survivor.String()+"/merge", map[string]any{
		"loser_record_id": loser.String(), "survivor_base_row_version": survivorVersion, "loser_base_row_version": loserVersion,
		"client_txn_id": "txn-reference-merge", "reason": "Duplicate host",
	}, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	httptestx.RequireSuccessEnvelope(t, merge, http.StatusOK)

	items := httptestx.RequireSuccessEnvelope(t, referenceRequest(t, h, login, subject, ""), http.StatusOK)["data"].(map[string]any)["items"].([]any)
	if len(items) != 1 {
		t.Fatalf("subject items after merge and counterpart deletion = %#v", items)
	}
	item := items[0].(map[string]any)
	if item["record_id"] != survivor.String() || item["display_text"] != "Survivor host" || item["view_schema_id"] != baseSurface(t, "host", "") || item["direction"] != "outgoing" || item["link_type"] != "references_record" {
		t.Fatalf("merged counterpart item = %#v (link %s)", item, cited)
	}

	// A fresh link addition to the merged-away Host fails exactly as one to a
	// soft-deleted Host does (REQ-02-273), and neither writes anything.
	deletedHost, _ := createHost("Deleted host")
	f.exec(`UPDATE records SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_id = $1`, deletedHost, actorID)
	linkedNote := func(source uuid.UUID, txn string) *http.Response {
		return httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, h.Server.HTTP.URL+"/api/v1/records/"+source.String()+"/linked-notes",
			map[string]any{"client_txn_id": txn, "note.title": "Fresh link " + txn, "note.body": "Fresh link body"},
			httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	writes := func() [2]int {
		return [2]int{
			storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM record_links WHERE incident_id = $1`, incidentID),
			storesupport.QueryCount(t, h.DB, `SELECT count(*) FROM records WHERE incident_id = $1`, incidentID),
		}
	}
	before := writes()
	deletedStatus, deletedHeaders, deletedBody := concealedReferenceResponse(t, linkedNote(deletedHost, "txn-reference-fresh-deleted"))
	mergedStatus, mergedHeaders, mergedBody := concealedReferenceResponse(t, linkedNote(loser, "txn-reference-fresh-merged"))
	if deletedStatus != http.StatusConflict || !bytes.Contains(deletedBody, []byte(`"record_deleted_use_restore"`)) {
		t.Fatalf("fresh link to a soft-deleted Host: %d %s", deletedStatus, deletedBody)
	}
	if mergedStatus != deletedStatus || mergedHeaders != deletedHeaders || !bytes.Equal(mergedBody, deletedBody) {
		t.Fatalf("fresh link to the merged-away Host: %d %s %s differs from the soft-deleted Host's %d %s %s", mergedStatus, mergedHeaders, mergedBody, deletedStatus, deletedHeaders, deletedBody)
	}
	if after := writes(); after != before {
		t.Fatalf("rejected fresh links wrote %v, had %v", after, before)
	}

	deleted := seedDecisionRecord(t, h, incidentID, actorID, "Deleted subject")
	f.exec(`UPDATE records SET deleted_at = now(), deleted_by_user_id = $2 WHERE record_id = $1`, deleted, actorID)
	other := appsupport.CreateIncident(t, h.Server, login, map[string]any{"client_txn_id": "txn-reference-other", "incident_key": "IR-RECORD-REFERENCE-OTHER", "title": "Other incident"})
	otherIncident := storesupport.MustUUID(t, other["incident_id"].(string))
	foreign := seedDecisionRecord(t, h, otherIncident, actorID, "Foreign subject")
	f.exec(`DELETE FROM incident_memberships WHERE incident_id = $1 AND user_id = $2`, otherIncident, actorID)
	outsiderPassword := "RecordReferenceOutsider1!"
	outsider := authflowtest.SeedLocalUserRecord(t, h.DB, "record-reference-outsider@example.test", "Record Reference Outsider", outsiderPassword, false, false, true)
	outsiderLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, h.Server.HTTP.URL, outsider.Email, outsiderPassword, nil)
	// deployment_admin alone grants nothing (REQ-04-172).
	administratorPassword := "RecordReferenceAdministrator1!"
	administrator := authflowtest.SeedLocalUserRecord(t, h.DB, "record-reference-administrator@example.test", "Record Reference Administrator", administratorPassword, false, true, true)
	administratorLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, h.Server.HTTP.URL, administrator.Email, administratorPassword, nil)

	wantStatus, wantHeaders, wantBody := concealedReferenceResponse(t, referenceRequest(t, h, login, uuid.New(), "?direction=incoming"))
	if wantStatus != http.StatusNotFound || !bytes.Contains(wantBody, []byte(`"incident_not_found"`)) {
		t.Fatalf("absent record response %d %s", wantStatus, wantBody)
	}
	for _, test := range []struct {
		name   string
		login  authcookietest.AuthCookies
		record uuid.UUID
	}{
		{"soft-deleted record", login, deleted},
		{"merged-away record", login, loser},
		{"other-incident record", login, foreign},
		{"non-member caller", outsiderLogin, subject},
		{"deployment administrator without membership", administratorLogin, subject},
	} {
		status, headers, body := concealedReferenceResponse(t, referenceRequest(t, h, test.login, test.record, "?direction=incoming"))
		if status != wantStatus || headers != wantHeaders || !bytes.Equal(body, wantBody) {
			t.Fatalf("%s: %d %s %s differs from the absent record's %d %s %s", test.name, status, headers, body, wantStatus, wantHeaders, wantBody)
		}
	}

	// Authorization is re-derived for every page (REQ-04-172): any member
	// continues a walk in a closed incident, and a caller whose membership ends
	// between pages receives the concealed response.
	f.link(seedTaskRecord(t, h, incidentID, actorID, "Second citing task"), subject, "references_record", nil, 3)
	readerPassword := "RecordReferenceReader1!"
	reader := authflowtest.SeedLocalUserRecord(t, h.DB, "record-reference-reader@example.test", "Record Reference Reader", readerPassword, false, false, true)
	storesupport.SeedMembershipSQL(t, h.DB, incidentID, reader.ID, "viewer", actorID)
	readerLogin := authflowtest.LoginLocalUser(t, http.DefaultClient, h.Server.HTTP.URL, reader.Email, readerPassword, nil)
	firstPage := func() (string, []any) {
		t.Helper()
		envelope := httptestx.RequireSuccessEnvelope(t, referenceRequest(t, h, readerLogin, subject, "?limit=1"), http.StatusOK)
		next, _ := envelope["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
		items := envelope["data"].(map[string]any)["items"].([]any)
		if next == "" || len(items) != 1 {
			t.Fatalf("first page %#v", envelope)
		}
		return next, items
	}
	openCursor, openItems := firstPage()
	f.exec(`UPDATE incidents SET status = 'closed', closed_at = now() WHERE id = $1`, incidentID)
	continued := httptestx.RequireSuccessEnvelope(t, referenceRequest(t, h, readerLogin, subject, "?limit=1&cursor_token="+url.QueryEscape(openCursor)), http.StatusOK)
	closedItems := continued["data"].(map[string]any)["items"].([]any)
	if len(closedItems) != 1 || reflect.DeepEqual(closedItems, openItems) || continued["meta"].(map[string]any)["paging"].(map[string]any)["has_more"] != false {
		t.Fatalf("closed incident continuation %#v after %#v", continued, openItems)
	}
	closedCursor, closedFirst := firstPage()
	if !reflect.DeepEqual(closedFirst, openItems) {
		t.Fatalf("closed incident first page %#v, open %#v", closedFirst, openItems)
	}
	f.exec(`DELETE FROM incident_memberships WHERE incident_id = $1 AND user_id = $2`, incidentID, reader.ID)
	for name, query := range map[string]string{"continuation": "?limit=1&cursor_token=" + url.QueryEscape(closedCursor), "first page": "?limit=1"} {
		status, headers, body := concealedReferenceResponse(t, referenceRequest(t, h, readerLogin, subject, query))
		if status != wantStatus || headers != wantHeaders || !bytes.Equal(body, wantBody) {
			t.Fatalf("revoked %s: %d %s %s differs from the absent record's %d %s %s", name, status, headers, body, wantStatus, wantHeaders, wantBody)
		}
	}
}
