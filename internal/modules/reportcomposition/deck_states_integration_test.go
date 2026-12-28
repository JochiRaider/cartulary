package reportcomposition_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// TestCompositionClosedIncidentDecks_Integration proves REQ-RC-020a: on a
// closed incident decks are created, saved, exported and retired, and an
// export is downloaded and deleted, under the same roles as on an open
// incident; a viewer is still refused.
func TestCompositionClosedIncidentDecks_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-closed-incident")
	incident := f.harness.Server.HTTP.URL + "/api/v1/incidents/" + f.incidentID
	current := f.data(f.do("admin", http.MethodGet, incident, nil), http.StatusOK)
	f.data(f.do("admin", http.MethodPost, incident+"/close", map[string]any{
		"base_incident_version": current["incident_version"], "client_txn_id": "close", "reason": "Closed before the deck work.",
	}), http.StatusOK)

	f.denied(f.do("viewer", http.MethodPost, f.collection, map[string]any{"client_txn_id": "viewer-create", "title": "Viewer"}), http.StatusForbidden, "authorization_denied", nil)
	deck := f.createDeck("closed-create", "After closing", exportDeck())
	compositionID := deck["composition_id"].(string)
	saved := f.data(f.do("editor", http.MethodPatch, f.collection+"/"+compositionID, map[string]any{
		"client_txn_id": "closed-save", "base_draft_version": 1, "document": exportDeck(extraText("closed")),
	}), http.StatusOK)
	if saved["draft_version"] != float64(2) || saved["document_sha256"] == deck["document_sha256"] {
		t.Fatalf("save on a closed incident = %#v", saved)
	}
	exports := f.collection + "/" + compositionID + "/exports"
	exportID := f.job(f.data(f.start("editor", compositionID, "closed-export", 2, ""), http.StatusAccepted)["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	view := f.data(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusOK)
	if pdf := f.content("viewer", exports+"/"+exportID); view["document_sha256"] != saved["document_sha256"] || sha256Hex(pdf) != view["pdf_sha256"] {
		t.Fatalf("export of a closed incident's deck = %#v, %d bytes", view, len(pdf))
	}
	f.denied(f.do("viewer", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "viewer-delete"}), http.StatusForbidden, "authorization_denied", nil)
	f.data(f.do("editor", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "closed-delete"}), http.StatusOK)
	f.denied(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusNotFound, "not_found", map[string]any{"code": "composition_export_not_found"})
	retired := f.data(f.do("editor", http.MethodDelete, f.collection+"/"+compositionID, map[string]any{"client_txn_id": "closed-retire", "base_draft_version": 2}), http.StatusOK)
	if retired["retired_at"] == nil {
		t.Fatalf("retire on a closed incident = %#v", retired)
	}
}

// TestCompositionRetiredDeckExportDownload_Integration proves RC-FIX-118's
// download and REQ-RC-027: after a deck is retired its existing export still
// reads, lists and downloads with 200 and the same bytes and headers.
func TestCompositionRetiredDeckExportDownload_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-retired-download")
	deck := f.createDeck("deck", "Retired deck", exportDeck())
	compositionID := deck["composition_id"].(string)
	exports := f.collection + "/" + compositionID + "/exports"
	exportID := f.job(f.data(f.start("editor", compositionID, "export", 1, ""), http.StatusAccepted)["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	download := func() ([]byte, http.Header) {
		t.Helper()
		response := f.do("viewer", http.MethodGet, exports+"/"+exportID+"/content", nil)
		return httptestx.ReadResponseBody(t, response, http.StatusOK), response.Header
	}
	// A due idle slide must finish on the same single available connection
	// used for selection. A nested acquire would wait for its own release.
	t.Run("renew session with one available connection", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
		defer cancel()
		var stale time.Time
		if err := f.harness.DB.QueryRowContext(ctx, `UPDATE user_sessions SET
 authenticated_at=authenticated_at-interval '2 minutes',
 last_qualifying_activity_at=last_qualifying_activity_at-interval '2 minutes'
 WHERE user_id=$1 AND revoked_at IS NULL RETURNING last_qualifying_activity_at`, f.userIDs["viewer"]).Scan(&stale); err != nil {
			t.Fatal(err)
		}
		pool := f.harness.Pool
		for range pool.Config().MaxConns - 1 {
			conn, err := pool.Acquire(ctx)
			if err != nil {
				t.Fatal(err)
			}
			defer conn.Release()
		}
		response := httptestx.DoJSON(t, &http.Client{Timeout: 5 * time.Second}, http.MethodGet, exports+"/"+exportID+"/content", nil, httptestx.WithCookies(f.actors["viewer"].Session))
		httptestx.ReadResponseBody(t, response, http.StatusOK)
		var renewed time.Time
		if err := f.harness.DB.QueryRowContext(ctx, `SELECT last_qualifying_activity_at FROM user_sessions WHERE user_id=$1 AND revoked_at IS NULL`, f.userIDs["viewer"]).Scan(&renewed); err != nil || !renewed.After(stale) {
			t.Fatalf("session idle renewal = %v after %v, %v", renewed, stale, err)
		}
	})
	before, beforeHeaders := download()
	view := f.data(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusOK)

	f.data(f.do("editor", http.MethodDelete, f.collection+"/"+compositionID, map[string]any{"client_txn_id": "retire", "base_draft_version": 1}), http.StatusOK)
	after, afterHeaders := download()
	if !bytes.Equal(after, before) || sha256Hex(after) != view["pdf_sha256"] {
		t.Fatalf("a retired deck's export downloads %d bytes, want the %d exported", len(after), len(before))
	}
	for _, name := range []string{"Content-Type", "Content-Length", "Content-Disposition", "X-Content-Type-Options", "Cache-Control", "Content-Security-Policy"} {
		if afterHeaders.Get(name) != beforeHeaders.Get(name) || afterHeaders.Get(name) == "" {
			t.Fatalf("%s after retirement = %q, before %q", name, afterHeaders.Get(name), beforeHeaders.Get(name))
		}
	}
	if read := f.data(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusOK); !reflect.DeepEqual(read, view) {
		t.Fatalf("a retired deck's export reads %#v, want %#v", read, view)
	}
	if listed := f.data(f.do("viewer", http.MethodGet, exports, nil), http.StatusOK)["exports"].([]any); len(listed) != 1 || !reflect.DeepEqual(listed[0], view) {
		t.Fatalf("a retired deck lists %#v", listed)
	}
}

// TestCompositionPausedExportDownload_Integration proves how REQ-RC-136's
// download streams: a client that stops reading holds no database
// connection, the stream resumes to the exact PDF, and an export deleted
// while its download is paused never reaches that client whole.
func TestCompositionPausedExportDownload_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-paused-download")
	deck := f.createDeck("deck", "Paused download", exportDeck())
	compositionID := deck["composition_id"].(string)
	exports := f.collection + "/" + compositionID + "/exports"
	exportID := f.job(f.data(f.start("editor", compositionID, "export", 1, ""), http.StatusAccepted)["job_id"].(string), "succeeded")["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)["id"].(string)
	exec := func(sql string, args ...any) {
		t.Helper()
		if _, err := f.harness.DB.ExecContext(t.Context(), sql, args...); err != nil {
			t.Fatal(err)
		}
	}
	// 64 MiB in place of the PDF: more than the sockets between server and
	// client hold, so a client that stops reading stops the stream.
	const chunks = 1024
	size := int64(chunks) * 64 << 10
	hash := sha256.New()
	for ordinal := range chunks {
		hash.Write(bytes.Repeat(fmt.Appendf(nil, "%08x", ordinal), 64<<10/8))
	}
	largeSHA := hex.EncodeToString(hash.Sum(nil))
	exec(`DELETE FROM report_composition_export_chunks WHERE export_id=$1`, exportID)
	exec(`INSERT INTO report_composition_export_chunks (export_id, chunk_ordinal, content)
SELECT $1, ordinal, convert_to(repeat(lpad(to_hex(ordinal), 8, '0'), 8192), 'UTF8') FROM generate_series(0, $2 - 1) AS ordinal`, exportID, chunks)
	exec(`UPDATE report_composition_exports SET byte_size=$2, pdf_sha256=$3 WHERE export_id=$1`, exportID, size, largeSHA)

	// pause starts a download, reads its first MiB and stops reading.
	pause := func() (*http.Response, func() (string, error)) {
		t.Helper()
		response := f.do("viewer", http.MethodGet, exports+"/"+exportID+"/content", nil)
		received := sha256.New()
		if _, err := io.CopyN(received, response.Body, 1<<20); err != nil || response.StatusCode != http.StatusOK {
			t.Fatalf("download start = %d, %v", response.StatusCode, err)
		}
		time.Sleep(time.Second)
		return response, func() (string, error) {
			defer response.Body.Close()
			if _, err := io.Copy(received, response.Body); err != nil {
				return "", err
			}
			return hex.EncodeToString(received.Sum(nil)), nil
		}
	}
	remove := func(ordinal int) {
		exec(`DELETE FROM report_composition_export_chunks WHERE export_id=$1 AND chunk_ordinal=$2`, exportID, ordinal)
	}
	insert := func(ordinal int, data []byte) {
		exec(`INSERT INTO report_composition_export_chunks (export_id,chunk_ordinal,content) VALUES ($1,$2,$3)`, exportID, ordinal, data)
	}
	httptestx.StoredDownload{
		DB: f.harness.DB, Relation: "report_composition_export", Size: size, SHA256: largeSHA, MediaType: "application/pdf",
		Get: func() *http.Response { return f.do("viewer", http.MethodGet, exports+"/"+exportID+"/content", nil) },
		Stray: func() func() {
			insert(chunks+1, []byte{1})
			return func() { remove(chunks + 1) }
		},
		Corrupt: func() {
			remove(chunks - 1)
			insert(chunks-1, make([]byte, 65536))
		},
		Delete: func() { remove(chunks - 1) },
		Restore: func() {
			remove(chunks - 1)
			insert(chunks-1, bytes.Repeat(fmt.Appendf(nil, "%08x", chunks-1), 8192))
		},
	}.Check(t)
	t.Run("an export deleted during a paused download never arrives whole", func(t *testing.T) {
		_, resume := pause()
		f.data(f.do("editor", http.MethodDelete, exports+"/"+exportID, map[string]any{"client_txn_id": "delete-while-paused"}), http.StatusOK)
		if got, err := resume(); err == nil {
			t.Fatalf("a deleted export arrived whole as %s", got)
		}
	})
}

// TestCompositionExportStageNotes_Integration proves the part of REQ-RC-132
// ("Speaker notes MUST NOT appear in the PDF") that Go controls. The deck
// stage protocol gives the renderer the frozen document's canonical text,
// whose digest the renderer recomputes, so the notes travel inside that
// member; the Job puts them in no other member, and stores the renderer's
// PDF byte for byte with one page per slide, adding no page of notes. That
// the slide kit never draws the notes is the installed renderer's half,
// tested in TypeScript by "draws every page's slide text into the print page
// and never the speaker notes" in
// packages/report-renderer/src/deck-stage.integration.test.ts and by the
// speaker-notes case of packages/slide-kit/src/drawing.test.ts.
func TestCompositionExportStageNotes_Integration(t *testing.T) {
	f, recorder := startRecordedExportFixture(t, "deck-stage-notes", 0)
	deck := f.createDeck("deck", "Notes", exportDeck())
	compositionID := deck["composition_id"].(string)
	exportID := f.exportedID(f.startedJob("editor", deck, "export"))
	exports := f.collection + "/" + compositionID + "/exports"
	view := f.data(f.do("viewer", http.MethodGet, exports+"/"+exportID, nil), http.StatusOK)

	calls := recorder.deckCalls()
	if len(calls) != 1 {
		t.Fatalf("%d deck stage requests, want 1", len(calls))
	}
	call := calls[0]
	if names := slices.Sorted(maps.Keys(call.Members)); !reflect.DeepEqual(names, []string{"document", "document_sha256", "expected_pages", "images", "operation", "pages", "schema_id"}) {
		t.Fatalf("stage request members = %v", names)
	}
	sum := sha256.Sum256([]byte(call.Document))
	if hex.EncodeToString(sum[:]) != call.DocumentSHA256 || call.DocumentSHA256 != view["document_sha256"] || call.DocumentSHA256 != deck["document_sha256"] {
		t.Fatalf("the renderer received document %s, not the frozen document %v", call.DocumentSHA256, view["document_sha256"])
	}
	const notes = "Not printed."
	if strings.Count(call.Document, `"notes":"`+notes+`"`) != 7 {
		t.Fatal("the frozen document sent to the renderer lost its notes")
	}
	rest := maps.Clone(call.Members)
	delete(rest, "document")
	if encoded, err := json.Marshal(rest); err != nil || bytes.Contains(encoded, []byte(notes)) {
		t.Fatalf("speaker notes appear outside the document member (%v)", err)
	}
	if pdf := f.content("viewer", exports+"/"+exportID); !bytes.Equal(pdf, call.PDF) || view["page_count"] != float64(7) || call.ExpectedPages != 7 {
		t.Fatalf("the stored PDF (%d bytes, %v pages) is not the renderer's %d bytes for 7 slides", len(pdf), view["page_count"], len(call.PDF))
	}
}

// TestCompositionNestedRepeatedMember_Integration proves REQ-RC-040 and
// Table 6-A2 for a member repeated inside the document, not only at the top
// of the body (the build tracker's §11.3 hostile-input row "a deck document
// with repeated members"): a create or save whose document repeats a
// member of a slide, a block or an image body is refused with 400
// invalid_request and composition_schema_invalid, as a repeated top-level
// member is, and changes nothing: no deck, no new draft version and no
// receipt for its client_txn_id.
func TestCompositionNestedRepeatedMember_Integration(t *testing.T) {
	f := startExportFixture(t, "deck-nested-duplicate")
	raw := func(method, url, body string) *http.Response {
		t.Helper()
		a := f.actors["editor"]
		return httptestx.DoRawJSON(t, http.DefaultClient, method, url, body, httptestx.WithCookies(a.Session, a.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, a.CSRF.Value))
	}
	refused := map[string]any{"code": "composition_schema_invalid"}
	const prefix = `{"schema_id":"cartulary.report_composition.v3","slides":[{"slide_id":"s1",`
	slideTwice := prefix + `"title":"One","title":"Two","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[]}]}]}]}`
	blockTwice := prefix + `"title":"One","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[` +
		`{"block_id":"b1","kind":"text","height":null,"step":0,"step":1,"dimmed":false,"sources":[],"diagram":null,"image":null,"text":{"content":[{"kind":"paragraph","lines":[[{"kind":"plain","text":"x"}]]}],"size":"normal"}}]}]}]}]}`
	imageTwice := prefix + `"title":"One","notes":"","rows":[{"height":null,"columns":[{"width":12,"blocks":[` +
		`{"block_id":"b1","kind":"image","height":null,"step":0,"dimmed":false,"sources":[],"text":null,"diagram":null,"image":{"evidence_record_id":"5b0c6f8e-2a41-4d7e-9f3a-0c1d2e3f4a51","file_sha256":"21258b31e40b50267b8d5da89ad7e9f0260cf70a7b0f46c5d68f1e603850dab2","crop":null,"covers":[],"badge":null,"alt":"A","alt":"B","caption":"","marks":[]}}]}]}]}`
	decks := func() []any {
		t.Helper()
		return f.data(f.do("viewer", http.MethodGet, f.collection, nil), http.StatusOK)["composition_resources"].([]any)
	}

	for name, document := range map[string]string{"slide": slideTwice, "block": blockTwice, "image body": imageTwice} {
		f.denied(raw(http.MethodPost, f.collection, `{"client_txn_id":"nested-create","title":"Nested","document":`+document+`}`), http.StatusBadRequest, "invalid_request", refused)
		if listed := decks(); len(listed) != 0 {
			t.Fatalf("a create repeating a %s member stored %d decks", name, len(listed))
		}
	}
	// The refused key holds no receipt: a valid body under it creates.
	deck := f.data(raw(http.MethodPost, f.collection, `{"client_txn_id":"nested-create","title":"Nested"}`), http.StatusCreated)
	resource := f.collection + "/" + deck["composition_id"].(string)

	for name, document := range map[string]string{"slide": slideTwice, "block": blockTwice, "image body": imageTwice} {
		f.denied(raw(http.MethodPatch, resource, `{"client_txn_id":"nested-save","base_draft_version":1,"document":`+document+`}`), http.StatusBadRequest, "invalid_request", refused)
		if read := f.data(f.do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(read, deck) {
			t.Fatalf("a save repeating a %s member changed the deck: %#v", name, read)
		}
	}
	saved := f.data(raw(http.MethodPatch, resource, `{"client_txn_id":"nested-save","base_draft_version":1,"title":"Saved"}`), http.StatusOK)
	if saved["draft_version"] != float64(2) || saved["title"] != "Saved" {
		t.Fatalf("a valid save under the refused key = %#v", saved)
	}
}
