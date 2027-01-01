package imports_test

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"reflect"
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/google/uuid"
)

func TestCommittedSourceDownload_Integration(t *testing.T) {
	h := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{Prefix: "committed-source-download", TestRouteMode: appserver.TestRouteModeDisabled})
	login, actor := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, h.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, h.Server, login, map[string]any{
		"client_txn_id": "committed-download", "incident_key": "IR-DOWNLOAD", "title": "Committed download",
	})["incident_id"].(string)
	id := uuid.NewString()
	exec := func(query string, args ...any) {
		t.Helper()
		if _, err := h.DB.ExecContext(t.Context(), query, args...); err != nil {
			t.Fatal(err)
		}
	}
	const chunks = 512
	const size = chunks * 65536
	hash := sha256.New()
	block := bytes.Repeat([]byte("x"), 65536)
	for range chunks {
		hash.Write(block)
	}
	digest := hex.EncodeToString(hash.Sum(nil))
	exec(`INSERT INTO import_committed_source_blobs VALUES ($1,$2)`, digest, size)
	exec(`INSERT INTO import_committed_source_chunks SELECT $1,n,$2 FROM generate_series(0,$3::integer-1) n`, digest, block, chunks)
	exec(`INSERT INTO import_committed_sources (
committed_source_id, incident_id, content_sha256, source_file_kind, source_media_type,
original_filename, parser_profile_id, parser_version, locator_kind, locator, source_rect_a1, header_row_ref, data_start_row_ref,
approved_mapping_json, mapping_fingerprint, target_kind, target_view_schema_id, extension_profile_id,
origin_import_session_id, origin_import_unit_id, created_by_user_id, committed_at)
VALUES ($1,$2,$3,'csv','text/csv','test.csv','csv','1','csv','sheet','A1:A2',1,2,
'{}',$3,'timeline','cartulary.view.timeline.v2','base',gen_random_uuid(),gen_random_uuid(),$4,now())`, id, incident, digest, actor)
	href := h.Server.HTTP.URL + "/api/v1/incidents/" + incident + "/committed-sources/" + id + "/content"
	remove := func(ordinal int) {
		exec(`DELETE FROM import_committed_source_chunks WHERE content_sha256=$1 AND chunk_ordinal=$2`, digest, ordinal)
	}
	insert := func(ordinal int, data []byte) {
		exec(`INSERT INTO import_committed_source_chunks VALUES ($1,$2,$3)`, digest, ordinal, data)
	}
	httptestx.StoredDownload{
		DB: h.DB, Relation: "import_committed_source", Size: size, SHA256: digest, MediaType: "text/csv",
		Get: func() *http.Response {
			return httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, href, nil, httptestx.WithCookies(login.Session))
		},
		Stray: func() func() {
			insert(chunks+1, []byte{1})
			return func() { remove(chunks + 1) }
		},
		Corrupt: func() {
			remove(chunks - 1)
			insert(chunks-1, make([]byte, len(block)))
		},
		Delete: func() { remove(chunks - 1) },
		Restore: func() {
			remove(chunks - 1)
			insert(chunks-1, block)
		},
	}.Check(t)
}

func TestCommittedSourcesTransferThroughPublicBundleOperations_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	source := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "committed-source-a", TestRouteMode: appserver.TestRouteModeDisabled})
	reads := newMemberReadLog()
	target := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "committed-source-b", TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: func(options *server.Options) {
		options.ObserveIncidentBundleMemberReads = reads.observe
	}})
	sourceLogin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, source.Server.HTTP.URL)
	targetLogin, targetActor := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, target.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, source.Server, sourceLogin, map[string]any{"client_txn_id": "committed-source-incident", "incident_key": "COMMITTED-SOURCES", "title": "Immutable original sources"})
	id := incident["incident_id"].(string)
	original := []byte("Title,Unmapped\r\n\"Literal <script>界</script>\",\"original\r\nbytes\"\r\n")
	var originSession string
	// Two successful applications share the blob, but preserve separate origins.
	for _, txn := range []string{"first", "second"} {
		session, unit := startCSVImportSession(t, source.Server.HTTP.URL, sourceLogin, id, "upload-"+txn, string(original), "original.csv")
		originSession = session
		prefix := "/api/v1/import-sessions/" + session
		columns := []map[string]any{
			{"source_column_ordinal": 1, "source_header_text": "Title", "field_key": "timeline.activity_synopsis_text", "entity_binding_mode": nil, "transform_id": nil, "transform_options": map[string]any{}, "empty_value_policy": "omit_field"},
			{"source_column_ordinal": 2, "source_header_text": "Unmapped", "field_key": nil, "entity_binding_mode": nil, "transform_id": nil, "transform_options": map[string]any{}, "empty_value_policy": "omit_field"},
		}
		httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodPut, prefix+"/units/"+unit+"/mapping", map[string]any{"client_txn_id": "map-" + txn, "target_view_schema_id": "cartulary.view.timeline.v2", "header_row_ref": 1, "data_start_row_ref": 2, "unknown_column_policy": "preserve_raw_capture", "source_columns": columns}), http.StatusOK)
		httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodPost, prefix+"/units/"+unit+"/select", map[string]any{"client_txn_id": "select-" + txn}), http.StatusOK)
		job := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodPost, prefix+"/apply", map[string]any{"client_txn_id": "apply-" + txn}), http.StatusAccepted)["data"].(map[string]any)
		if terminal := waitIRApply(t, source.Server.HTTP.URL, sourceLogin, job["job_id"].(string)); terminal["status"] != "succeeded" {
			t.Fatalf("source import failed: %#v", terminal)
		}
	}
	before := irCommittedSources(t, source.Server.HTTP.URL, sourceLogin, id)
	if len(before) != 2 {
		t.Fatal("successful application identities collapsed")
	}
	assertRecordBindings := func(origin string, login authcookietest.AuthCookies) {
		t.Helper()
		seen := map[string]bool{}
		for _, row := range irQueryAll(t, origin, login, id, "cartulary.view.timeline.v2") {
			data := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, origin, login, http.MethodGet, "/api/v1/incidents/"+id+"/committed-sources?record_id="+row["record_id"].(string), nil), http.StatusOK)["data"].(map[string]any)
			sources := data["committed_sources"].([]any)
			if len(sources) != 1 {
				t.Fatalf("record binding count = %d, want one exact application", len(sources))
			}
			seen[sources[0].(map[string]any)["committed_source_id"].(string)] = true
		}
		if len(seen) != 2 {
			t.Fatal("identical source bytes collapsed distinct record associations")
		}
	}
	assertRecordBindings(source.Server.HTTP.URL, sourceLogin)
	listPath := "/api/v1/incidents/" + id + "/committed-sources"
	firstPage := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodGet, listPath+"?limit=1", nil), http.StatusOK)
	cursor := firstPage["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
	recordID := irQueryAll(t, source.Server.HTTP.URL, sourceLogin, id, "cartulary.view.timeline.v2")[0]["record_id"].(string)
	// Core 01 REQ-01-685 under REQ-01-583: the record_id list-query member and
	// the common paging members, validated in the declared order.
	for _, invalid := range []struct{ query, code, reason string }{
		{"?record_id=" + recordID + "&cursor_token=" + url.QueryEscape(cursor), "invalid_pagination_request", "cursor_query_mismatch"},
		{"?record_id=" + recordID + "&record_id=" + recordID, "invalid_list_query", "duplicate_query_member"},
		{"?limit=1&limit=2", "invalid_list_query", "duplicate_query_member"},
		{"?unknown=1&unknown=2&page=2", "invalid_list_query", "duplicate_query_member"},
		{"?record_id=%zz", "invalid_list_query", "malformed_query"},
		{"?page=2&unknown=1", "invalid_pagination_request", "invalid_limit"},
		{"?unknown=1&record_id=invalid", "invalid_list_query", "unknown_query_member"},
		{"?record_id=invalid", "invalid_list_query", "invalid_filter_value"},
		{"?record_id=00000000-0000-0000-0000-000000000000", "invalid_list_query", "invalid_filter_value"},
		{"?record_id=", "invalid_list_query", "invalid_filter_value"},
		{"?limit=0", "invalid_pagination_request", "invalid_limit"},
	} {
		body := httptestx.RequireErrorEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodGet, listPath+invalid.query, nil), http.StatusBadRequest, invalid.code)
		if details := httptestx.RequireErrorDetails(t, body); !reflect.DeepEqual(details, map[string]any{"reason_code": invalid.reason}) {
			t.Fatalf("%s details = %#v, want reason_code %s", invalid.query, details, invalid.reason)
		}
	}
	// Source access is narrower than incident read. Recheck it for list, scoped
	// list, metadata, bytes and an already issued continuation after revocation.
	const email, password = "source-reader@example.test", "SourceReader1!"
	readerID := flowtest.SeedLocalUser(t, source.DB, email, "Source reader", password, false)
	readerLogin := flowtest.LoginLocalUser(t, http.DefaultClient, source.Server.HTTP.URL, email, password, nil)
	membership := scenariotest.CreateMembership(t, source.Server, sourceLogin, id, map[string]any{"client_txn_id": "source-reader-membership", "email": email, "role": "editor"})
	var readerCursor string
	for _, role := range []string{"editor", "reviewer", "admin", "viewer", "removed"} {
		if role == "removed" {
			scenariotest.DeleteMembership(t, source.Server, sourceLogin, id, readerID, map[string]any{"base_membership_version": membership["membership_version"]})
		} else if role != "editor" {
			membership = scenariotest.PatchMembership(t, source.Server, sourceLogin, id, readerID, map[string]any{"base_membership_version": membership["membership_version"], "role": role})
		}
		if role == "editor" {
			page := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, readerLogin, http.MethodGet, listPath+"?limit=1", nil), http.StatusOK)
			readerCursor = page["meta"].(map[string]any)["paging"].(map[string]any)["next_cursor"].(string)
		}
		for _, suffix := range []string{"", "?record_id=" + recordID, "?cursor_token=" + url.QueryEscape(readerCursor), "/" + before[0]["committed_source_id"].(string), "/" + before[0]["committed_source_id"].(string) + "/content"} {
			response := doImportJSON(t, source.Server.HTTP.URL, readerLogin, http.MethodGet, listPath+suffix, nil)
			status := http.StatusOK
			if role == "viewer" {
				status = http.StatusForbidden
			}
			if role == "removed" {
				status = http.StatusNotFound
			}
			body := httptestx.ReadResponseBody(t, response, status)
			if status != http.StatusOK && (bytes.Contains(body, []byte("original.csv")) || bytes.Contains(body, []byte(before[0]["content_sha256"].(string)))) {
				t.Fatal("source authority rejection disclosed protected content")
			}
			// Core 01 REQ-01-685: the source routes require the
			// editor/reviewer/admin mapping-approval role, and a viewer is
			// told that role set, as on the other Imports routes.
			if role == "viewer" {
				var envelope struct {
					Error struct {
						Code    string         `json:"code"`
						Details map[string]any `json:"details"`
					} `json:"error"`
				}
				if err := json.Unmarshal(body, &envelope); err != nil || envelope.Error.Code != "authorization_denied" || !reflect.DeepEqual(envelope.Error.Details, map[string]any{"required_role": "editor|reviewer|admin"}) {
					t.Fatalf("%s viewer rejection = %s (%v)", suffix, body, err)
				}
			}
		}
		// REQ-01-704 and REQ-01-707 step 5: an invalid list query is decided
		// only after the incident's visibility and the source-access role.
		queryStatus, queryCode := http.StatusBadRequest, "invalid_list_query"
		if role == "viewer" {
			queryStatus, queryCode = http.StatusForbidden, "authorization_denied"
		}
		if role == "removed" {
			queryStatus, queryCode = http.StatusNotFound, "incident_not_found"
		}
		httptestx.RequireErrorEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, readerLogin, http.MethodGet, listPath+"?record_id=invalid", nil), queryStatus, queryCode)
	}
	bundle := readPublicBundle(t, source.Server.HTTP.URL, sourceLogin, id, "export")
	if _, err := source.DB.ExecContext(t.Context(), `DELETE FROM import_sessions WHERE incident_id=$1`, id); err != nil {
		t.Fatal(err)
	}
	assertRecordBindings(source.Server.HTTP.URL, sourceLogin)
	zipReader, err := zip.NewReader(bytes.NewReader(bundle), int64(len(bundle)))
	if err != nil {
		t.Fatal(err)
	}
	sourceMembers := 0
	for _, member := range zipReader.File {
		if len(member.Name) >= len("sources/sha256/") && member.Name[:len("sources/sha256/")] == "sources/sha256/" {
			sourceMembers++
		}
	}
	if sourceMembers != 1 {
		t.Fatalf("source byte deduplication produced %d members", sourceMembers)
	}
	job := uploadPublicSourceBundle(t, target.Server.HTTP.URL, targetLogin, bundle, "transfer")
	if terminal := waitIRApply(t, target.Server.HTTP.URL, targetLogin, job["job_id"].(string)); terminal["status"] != "succeeded" {
		t.Fatalf("transfer failed: %#v", terminal)
	}
	// Core 01 REQ-01-641: Records, Timeline and committed sources apply only
	// staged preparation streams; their final transaction reopens no member.
	reads.requireNoBundleReadsAfterBegin(t, "data/records.ndjson", "data/timeline_", "data/committed_source", "sources/")
	// The source bytes are an opaque payload: preparation verified their seal
	// and copied nothing, and the transaction streamed them from the sealed
	// bundle member through the payload reader.
	reads.requirePayloadReadsAfterBegin(t, "sources/*")
	replay := uploadPublicSourceBundle(t, target.Server.HTTP.URL, targetLogin, bundle, "transfer")
	if replay["job_id"] != job["job_id"] {
		t.Fatal("exact transfer replay duplicated the operation")
	}
	after := irCommittedSources(t, target.Server.HTTP.URL, targetLogin, id)
	if !reflect.DeepEqual(before, after) {
		t.Fatal("committed source summaries changed across transfer")
	}
	assertRecordBindings(target.Server.HTTP.URL, targetLogin)
	for _, summary := range before {
		path := "/api/v1/incidents/" + id + "/committed-sources/" + summary["committed_source_id"].(string)
		originalMetadata := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, source.Server.HTTP.URL, sourceLogin, http.MethodGet, path, nil), http.StatusOK)["data"]
		importedMetadata := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, target.Server.HTTP.URL, targetLogin, http.MethodGet, path, nil), http.StatusOK)["data"]
		if !reflect.DeepEqual(originalMetadata, importedMetadata) {
			t.Fatalf("portable source metadata changed: original=%#v imported=%#v", originalMetadata, importedMetadata)
		}
		response := doImportJSON(t, target.Server.HTTP.URL, targetLogin, http.MethodGet, path+"/content", nil)
		if response.StatusCode != http.StatusOK {
			t.Fatalf("source content status=%d", response.StatusCode)
		}
		actual, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil || !bytes.Equal(actual, original) {
			t.Fatal("exact source bytes changed after transfer", err)
		}
	}
	response := doImportJSON(t, target.Server.HTTP.URL, targetLogin, http.MethodGet, "/api/v1/import-sessions/"+originSession, nil)
	if response.StatusCode != http.StatusNotFound {
		t.Fatalf("source workflow copied or accessible at destination: %d", response.StatusCode)
	}
	_ = response.Body.Close()
	response = doImportJSON(t, target.Server.HTTP.URL, sourceLogin, http.MethodGet, "/api/v1/incidents/"+id+"/committed-sources", nil)
	if response.StatusCode != http.StatusUnauthorized {
		t.Fatalf("source credentials authenticated to destination: %d", response.StatusCode)
	}
	_ = response.Body.Close()
	again := readPublicBundle(t, target.Server.HTTP.URL, targetLogin, id, "reexport")
	if !bytes.Equal(sourceBundleMember(t, bundle, "data/committed_sources.ndjson"), sourceBundleMember(t, again, "data/committed_sources.ndjson")) {
		t.Fatal("re-export changed historical provenance")
	}
	if !bytes.Equal(sourceBundleMember(t, bundle, "data/committed_source_records.ndjson"), sourceBundleMember(t, again, "data/committed_source_records.ndjson")) {
		t.Fatal("re-export changed record-to-source associations")
	}
	// Subsequent destination work must supersede only its mutable attribution.
	// The importer is the physical FK actor before and after this edit, so
	// comparing only user IDs would incorrectly retain the original author.
	rows := irQueryAll(t, target.Server.HTTP.URL, targetLogin, id, "cartulary.view.timeline.v2")
	client := irPublicClient{t: t, origin: target.Server.HTTP.URL, login: targetLogin, incident: id}
	edited := client.patch("cartulary.view.timeline.v2", "destination-edit", rows[0], irValue("timeline.activity_synopsis_text", "Destination investigation continues"))
	assertRecordBindings(target.Server.HTTP.URL, targetLogin)
	changed := readPublicBundle(t, client.origin, targetLogin, id, "export-after-destination-edit")
	var originalRow, changedRow map[string]any
	for _, pair := range []struct {
		archive []byte
		target  *map[string]any
	}{{bundle, &originalRow}, {changed, &changedRow}} {
		decoder := json.NewDecoder(bytes.NewReader(sourceBundleMember(t, pair.archive, "data/records.ndjson")))
		for decoder.More() {
			var row map[string]any
			if err := decoder.Decode(&row); err != nil {
				t.Fatal(err)
			}
			if row["record_id"] == edited["record_id"] {
				*pair.target = row
			}
		}
	}
	if originalRow == nil || changedRow == nil || originalRow["created_by_user_id"] != changedRow["created_by_user_id"] || changedRow["updated_by_user_id"] != targetActor.String() || originalRow["updated_by_user_id"] == changedRow["updated_by_user_id"] {
		t.Fatal("destination edit lost creation attribution or retained the source updater")
	}
	if !bytes.Equal(sourceBundleMember(t, bundle, "data/committed_sources.ndjson"), sourceBundleMember(t, changed, "data/committed_sources.ndjson")) {
		t.Fatal("destination edit changed immutable source attribution")
	}
}

func readPublicBundle(t *testing.T, base string, login authcookietest.AuthCookies, id, txn string, optionalSections ...string) []byte {
	t.Helper()
	if optionalSections == nil {
		optionalSections = []string{}
	}
	job := httptestx.RequireSuccessEnvelope(t, doImportJSON(t, base, login, http.MethodPost, "/api/v1/incident-bundles/export", map[string]any{"incident_id": id, "client_txn_id": txn, "optional_sections": optionalSections}), http.StatusAccepted)["data"].(map[string]any)
	terminal := waitIRApply(t, base, login, job["job_id"].(string))
	if terminal["status"] != "succeeded" {
		t.Fatalf("bundle export failed: %#v", terminal)
	}
	ref := terminal["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)
	response := doImportJSON(t, base, login, http.MethodGet, "/api/v1/incident-bundles/"+ref["id"].(string)+"/content", nil)
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/zip" || response.Header.Get("Cache-Control") != httptestx.APICacheControl || response.Header.Get("X-Content-Type-Options") != "nosniff" {
		t.Fatalf("bundle content response status=%d headers=%v", response.StatusCode, response.Header)
	}
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return content
}
func uploadPublicSourceBundle(t *testing.T, base string, login authcookietest.AuthCookies, content []byte, txn string) map[string]any {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="metadata"`}, "Content-Type": {"application/json"}})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewEncoder(part).Encode(map[string]any{"client_txn_id": txn}); err != nil {
		t.Fatal(err)
	}
	part, err = writer.CreatePart(textproto.MIMEHeader{"Content-Disposition": {`form-data; name="file"; filename="incident.zip"`}, "Content-Type": {"application/zip"}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequest(http.MethodPost, base+"/api/v1/incident-bundles/import", &body)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
	request.AddCookie(login.Session)
	request.AddCookie(login.CSRF)
	return httptestx.RequireSuccessEnvelope(t, httptestx.Do(t, http.DefaultClient, request), http.StatusAccepted)["data"].(map[string]any)
}
func sourceBundleMember(t *testing.T, bundle []byte, path string) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(bundle), int64(len(bundle)))
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range reader.File {
		if member.Name == path {
			source, err := member.Open()
			if err != nil {
				t.Fatal(err)
			}
			defer source.Close()
			content, err := io.ReadAll(source)
			if err != nil {
				t.Fatal(err)
			}
			return content
		}
	}
	t.Fatalf("missing bundle member %s", path)
	return nil
}
