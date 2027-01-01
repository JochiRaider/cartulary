package reporting_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// Core 01 REQ-01-478a and REQ-01-478b: the incident's release list and the
// release file route, read by every member role and by no one else.
func TestReleaseListAndContentReads_Integration(t *testing.T) {
	harness := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{Prefix: "reporting-release-reads", TestRouteMode: appserver.TestRouteModeDisabled})
	base := harness.Server.HTTP.URL
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, base)
	user := func(name string, deploymentAdmin bool) (string, authcookietest.AuthCookies) {
		t.Helper()
		email := "release-reads-" + name + "@example.test"
		password := "ReleaseReads-" + name + "-1!"
		id := flowtest.SeedLocalUserFlags(t, harness.DB, email, "Release reads "+name, password, false, deploymentAdmin, true)
		return id, flowtest.LoginLocalUser(t, http.DefaultClient, base, email, password, nil)
	}
	send := func(method, url string, login authcookietest.AuthCookies, body any) *http.Response {
		t.Helper()
		return httptestx.DoJSON(t, http.DefaultClient, method, url, body, httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value))
	}
	get := func(url string, login authcookietest.AuthCookies) *http.Response {
		t.Helper()
		return httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, url, nil, httptestx.WithCookies(login.Session))
	}
	incident := func(key string) string {
		t.Helper()
		return scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
			"client_txn_id": "txn-release-reads-" + key, "incident_key": "IR-RELEASE-READS-" + key, "title": "Release reads " + key,
		})["incident_id"].(string)
	}
	incidentID, otherIncidentID := incident("MAIN"), incident("OTHER")
	members := map[string]authcookietest.AuthCookies{"admin": admin}
	for _, role := range []string{"viewer", "editor", "reviewer"} {
		id, login := user(role, false)
		scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{"client_txn_id": "txn-release-reads-" + role, "user_id": id, "role": role})
		members[role] = login
	}
	_, deploymentAdmin := user("deployment-admin", true)
	otherID, otherMember := user("other-member", false)
	scenariotest.CreateMembership(t, harness.Server, admin, otherIncidentID, map[string]any{"client_txn_id": "txn-release-reads-other", "user_id": otherID, "role": "viewer"})

	snapshotID := requireSucceededJobResourceID(t, harness, admin, httptestx.RequireSuccessEnvelope(t, send(http.MethodPost, base+"/api/v1/snapshots", admin, map[string]any{
		"incident_id": incidentID, "client_txn_id": "txn-release-reads-snapshot",
	}), http.StatusAccepted)["data"].(map[string]any), "snapshot")
	releaseID := requireSucceededJobResourceID(t, harness, admin, httptestx.RequireSuccessEnvelope(t, send(http.MethodPost, base+"/api/v1/releases", admin, map[string]any{
		"snapshot_id": snapshotID, "client_txn_id": "txn-release-reads-release",
		"template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
		"output_kind": reporting.OutputKindSlidev, "release_scope": "internal_draft",
	}), http.StatusAccepted)["data"].(map[string]any), "release")
	// The served file is the rendered PDF, not the manifest's primary
	// (source) member.
	var pdfPath, mediaType, fileSHA string
	var fileSize int64
	if err := harness.DB.QueryRow(`SELECT bundle_path,media_type,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 AND role='rendered_pdf'`, releaseID).Scan(&pdfPath, &mediaType, &fileSHA, &fileSize); err != nil {
		t.Fatal(err)
	}
	if pdfPath != "deck.pdf" || mediaType != "application/pdf" {
		t.Fatalf("rendered file = %q %q", pdfPath, mediaType)
	}
	listURL := base + "/api/v1/incidents/" + incidentID + "/releases"
	missingListURL := base + "/api/v1/incidents/" + uuid.NewString() + "/releases"
	contentURL := base + "/api/v1/releases/" + releaseID + "/content"
	missingContentURL := base + "/api/v1/releases/" + uuid.NewString() + "/content"

	requireFile := func(t *testing.T, response *http.Response, wantSHA string, wantSize int64) {
		t.Helper()
		defer response.Body.Close()
		hash := sha256.New()
		n, err := io.Copy(hash, response.Body)
		if err != nil || response.StatusCode != http.StatusOK || n != wantSize || hex.EncodeToString(hash.Sum(nil)) != wantSHA {
			t.Fatalf("content = %d, %d bytes, err %v; want 200 with %d bytes of %s", response.StatusCode, n, err, wantSize, wantSHA)
		}
		want := map[string]string{
			"Content-Type":            "application/pdf",
			"Content-Length":          fmt.Sprint(wantSize),
			"Content-Disposition":     "attachment; filename=release-" + releaseID + ".pdf",
			"X-Content-Type-Options":  "nosniff",
			"Cache-Control":           httptestx.APICacheControl,
			"Content-Security-Policy": "sandbox; default-src 'none'",
		}
		for name, value := range want {
			if got := response.Header.Get(name); got != value {
				t.Fatalf("%s = %q, want %q", name, got, value)
			}
		}
	}
	page := func(t *testing.T, url string, login authcookietest.AuthCookies) ([]string, *string) {
		t.Helper()
		body := httptestx.RequireSuccessEnvelope(t, get(url, login), http.StatusOK)
		var ids []string
		for _, item := range body["data"].(map[string]any)["releases"].([]any) {
			resource := item.(map[string]any)
			requireReleaseResourceShape(t, resource)
			ids = append(ids, resource["release_id"].(string))
		}
		paging := body["meta"].(map[string]any)["paging"].(map[string]any)
		if next, ok := paging["next_cursor"].(string); ok {
			return ids, &next
		}
		return ids, nil
	}

	t.Run("every member role lists the release and reads its file", func(t *testing.T) {
		single := httptestx.RequireSuccessEnvelope(t, get(base+"/api/v1/releases/"+releaseID, admin), http.StatusOK)["data"]
		for role, login := range members {
			listed := httptestx.RequireSuccessEnvelope(t, get(listURL, login), http.StatusOK)["data"].(map[string]any)["releases"].([]any)
			if len(listed) != 1 || !reflect.DeepEqual(listed[0], single) {
				t.Fatalf("%s list = %#v, want the release resource %#v", role, listed, single)
			}
			requireFile(t, get(contentURL, login), fileSHA, fileSize)
		}
	})
	t.Run("a caller who cannot read the release gets the answer for a missing one", func(t *testing.T) {
		for name, login := range map[string]authcookietest.AuthCookies{"deployment admin": deploymentAdmin, "other incident member": otherMember} {
			t.Log(name)
			requireReportingResponsesAlike(t, "release_not_found", get(contentURL, login), get(missingContentURL, login))
			requireReportingResponsesAlike(t, "release_not_found", get(contentURL+"?limit=1", login), get(missingContentURL+"?limit=1", login))
			requireReportingResponsesAlike(t, "incident_not_found", get(listURL, login), get(missingListURL, login))
			requireReportingResponsesAlike(t, "incident_not_found", get(listURL+"?unknown=1", login), get(missingListURL+"?unknown=1", login))
		}
		if ids, next := page(t, base+"/api/v1/incidents/"+otherIncidentID+"/releases", otherMember); len(ids) != 0 || next != nil {
			t.Fatalf("other incident lists %v", ids)
		}
	})
	t.Run("query members are checked after visibility", func(t *testing.T) {
		httptestx.RequireErrorEnvelope(t, get(contentURL+"?limit=1", members["viewer"]), http.StatusBadRequest, "invalid_pagination_request")
		body := httptestx.RequireErrorEnvelope(t, get(listURL+"?unknown=1", members["viewer"]), http.StatusBadRequest, "invalid_list_query")
		if details := httptestx.RequireErrorDetails(t, body); details["reason_code"] != "unknown_query_member" {
			t.Fatalf("details = %#v", details)
		}
		httptestx.RequireErrorEnvelope(t, get(listURL+"?limit=0", members["viewer"]), http.StatusBadRequest, "invalid_pagination_request")
	})

	// Copies of the release in other states and times exercise the order
	// and the state rules; none of them has a file.
	copyRelease := func(id string, offset time.Duration, state string, options string) {
		t.Helper()
		if _, err := harness.DB.Exec(`INSERT INTO reporting_releases
SELECT (jsonb_populate_record(NULL::reporting_releases, to_jsonb(r) || jsonb_build_object(
  'release_id', $2::uuid, 'created_at', r.created_at + make_interval(secs => $3), 'release_state', $4::text,
  'output_options', r.output_options || $5::jsonb))).*
FROM reporting_releases r WHERE r.release_id=$1`, releaseID, id, offset.Seconds(), state, options); err != nil {
			t.Fatal(err)
		}
	}
	failedID, invalidatedID, sourceOnlyID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	const greaterID, lesserID = "ffffffff-ffff-4fff-bfff-ffffffffffff", "00000000-0000-4000-8000-000000000001"
	copyRelease(failedID, time.Second, reporting.ReleaseStateRenderFailed, `{}`)
	copyRelease(invalidatedID, 2*time.Second, reporting.ReleaseStateInvalidated, `{}`)
	copyRelease(sourceOnlyID, 3*time.Second, reporting.ReleaseStateApproved, `{"source_only": true, "pdf": false, "rendered_diagrams": false}`)
	copyRelease(greaterID, 0, reporting.ReleaseStateApproved, `{}`)
	copyRelease(lesserID, 0, reporting.ReleaseStateApproved, `{}`)

	t.Run("pages run newest first and the cursor is bound to its route, incident and actor", func(t *testing.T) {
		var all []string
		url := listURL + "?limit=2"
		var first *string
		for {
			ids, next := page(t, url, members["viewer"])
			all = append(all, ids...)
			if next == nil {
				break
			}
			if first == nil {
				first = next
			}
			url = listURL + "?cursor_token=" + *next
		}
		if want := []string{sourceOnlyID, invalidatedID, failedID, greaterID, releaseID, lesserID}; !reflect.DeepEqual(all, want) {
			t.Fatalf("order = %v, want %v", all, want)
		}
		httptestx.RequireErrorEnvelope(t, get(listURL+"?cursor_token="+*first, members["editor"]), http.StatusBadRequest, "invalid_pagination_request")
		httptestx.RequireErrorEnvelope(t, get(base+"/api/v1/incidents/"+otherIncidentID+"/releases?cursor_token="+*first, admin), http.StatusBadRequest, "invalid_pagination_request")
	})
	t.Run("a failed, invalidated or source-only release has no file", func(t *testing.T) {
		for id, reason := range map[string]string{failedID: "render_failed", invalidatedID: "already_invalidated", sourceOnlyID: "no_rendered_file"} {
			body := httptestx.RequireErrorEnvelope(t, get(base+"/api/v1/releases/"+id+"/content", members["viewer"]), http.StatusConflict, "release_state_conflict")
			if details := httptestx.RequireErrorDetails(t, body); details["reason_code"] != reason {
				t.Fatalf("%s details = %#v, want %s", id, details, reason)
			}
		}
	})
	t.Run("a changed stored byte never reaches the client whole", func(t *testing.T) {
		var original []byte
		if err := harness.DB.QueryRow(`SELECT content FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2 AND chunk_ordinal=0`, releaseID, pdfPath).Scan(&original); err != nil {
			t.Fatal(err)
		}
		changed := bytes.Clone(original)
		changed[len(changed)-1] ^= 0xff
		setChunk := func(content []byte) {
			if _, err := harness.DB.Exec(`UPDATE reporting_render_bundle_file_chunks SET content=$3 WHERE release_id=$1 AND bundle_path=$2 AND chunk_ordinal=0`, releaseID, pdfPath, content); err != nil {
				t.Fatal(err)
			}
		}
		setChunk(changed)
		defer setChunk(original)
		// The server aborts the response: the client sees a broken
		// connection, before or after the headers, never the whole file.
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, contentURL, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.AddCookie(members["viewer"].Session)
		var received []byte
		response, err := http.DefaultClient.Do(request)
		if err == nil {
			received, err = io.ReadAll(response.Body)
			_ = response.Body.Close()
		}
		if err == nil {
			t.Fatalf("a changed file arrived as a complete response of %d bytes (status %d)", len(received), response.StatusCode)
		}
	})
	t.Run("a closed incident's releases stay readable", func(t *testing.T) {
		current := httptestx.RequireSuccessEnvelope(t, get(base+"/api/v1/incidents/"+incidentID, admin), http.StatusOK)["data"].(map[string]any)
		httptestx.RequireSuccessEnvelope(t, send(http.MethodPost, base+"/api/v1/incidents/"+incidentID+"/close", admin, map[string]any{
			"base_incident_version": current["incident_version"], "client_txn_id": "txn-release-reads-close", "reason": "Closed for the release read test.",
		}), http.StatusOK)
		if ids, _ := page(t, listURL, members["viewer"]); len(ids) != 6 {
			t.Fatalf("closed incident lists %v", ids)
		}
		requireFile(t, get(contentURL, members["viewer"]), fileSHA, fileSize)
	})
	t.Run("a large file streams in bounded memory and a paused download holds no connection", func(t *testing.T) {
		// 64 MiB keeps the test inside the test database's 1 GiB tmpfs. A
		// server holding the whole file would exceed the bound six times over.
		const chunks = 1024
		var size int64 = chunks * 64 << 10
		hash := sha256.New()
		for ordinal := range chunks {
			hash.Write(bytes.Repeat(fmt.Appendf(nil, "%08x", ordinal), 64<<10/8))
		}
		largeSHA := hex.EncodeToString(hash.Sum(nil))
		if _, err := harness.DB.Exec(`DELETE FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2`, releaseID, pdfPath); err != nil {
			t.Fatal(err)
		}
		if _, err := harness.DB.Exec(`INSERT INTO reporting_render_bundle_file_chunks (release_id, bundle_path, chunk_ordinal, content)
SELECT $1, $2, ordinal, convert_to(repeat(lpad(to_hex(ordinal), 8, '0'), 8192), 'UTF8') FROM generate_series(0, $3 - 1) AS ordinal`, releaseID, pdfPath, chunks); err != nil {
			t.Fatal(err)
		}
		if _, err := harness.DB.Exec(`UPDATE reporting_render_bundle_files SET file_sha256=$3, size_bytes=$4 WHERE release_id=$1 AND bundle_path=$2`, releaseID, pdfPath, largeSHA, size); err != nil {
			t.Fatal(err)
		}
		live := func() uint64 {
			runtime.GC()
			var stats runtime.MemStats
			runtime.ReadMemStats(&stats)
			return stats.HeapAlloc
		}
		baseline := live()
		var peak uint64
		var mu sync.Mutex
		done := make(chan struct{})
		sampled := make(chan struct{})
		go func() {
			defer close(sampled)
			for {
				select {
				case <-done:
					return
				case <-time.After(20 * time.Millisecond):
					value := live()
					mu.Lock()
					peak = max(peak, value)
					mu.Unlock()
				}
			}
		}()
		requireFile(t, get(contentURL, members["viewer"]), largeSHA, size)
		close(done)
		<-sampled
		if peak == 0 {
			t.Fatal("no heap sample was taken during the download")
		}
		if peak > baseline && peak-baseline >= 10<<20 {
			t.Fatalf("live heap rose by %d bytes while streaming %d bytes", peak-baseline, size)
		}

		exec := func(statement string, args ...any) {
			t.Helper()
			if _, err := harness.DB.ExecContext(t.Context(), statement, args...); err != nil {
				t.Fatal(err)
			}
		}
		remove := func(ordinal int) {
			exec(`DELETE FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2 AND chunk_ordinal=$3`, releaseID, pdfPath, ordinal)
		}
		insert := func(ordinal int, data []byte) {
			exec(`INSERT INTO reporting_render_bundle_file_chunks (release_id,bundle_path,chunk_ordinal,content) VALUES ($1,$2,$3,$4)`, releaseID, pdfPath, ordinal, data)
		}
		httptestx.StoredDownload{
			DB: harness.DB, Relation: "reporting_render_bundle_file", Size: size, SHA256: largeSHA, MediaType: mediaType,
			Get: func() *http.Response { return get(contentURL, members["viewer"]) },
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
	})
}
