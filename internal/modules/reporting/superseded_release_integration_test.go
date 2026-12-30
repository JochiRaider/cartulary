package reporting_test

import (
	"archive/zip"
	"bytes"
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/chunkio"
	"github.com/JochiRaider/cartulary/internal/platform/jobs/testsupport/jobtest"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// Reporting REQ-RPT-039b: a release recorded before the step keeps the bytes
// it recorded. Readiness, recovery, download and portable export check it
// only against the digests it recorded, and portable import refuses a bundle
// that carries it, before any change (REQ-RPT-046pa). The test records a
// current release, then rewrites its stored recipe, seal, manifests and
// reveal map into the superseded representations with digests recorded the
// way the step's predecessor recorded them.
func TestSupersededReleaseStaysReadableByDigest_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "reporting-superseded-release", TestRouteMode: appserver.TestRouteModeDisabled})
	base := harness.Server.HTTP.URL
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, base)
	incidentID := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-superseded-release-incident", "incident_key": "IR-SUPERSEDED-RELEASE", "title": "Superseded release",
	})["incident_id"].(string)
	seedTokenizableParty(t, base, admin, incidentID, "txn-superseded-release-party")
	snapshotID := requireSucceededJobResourceID(t, harness, admin, supersededPost(t, base, admin, "/api/v1/snapshots", map[string]any{
		"incident_id": incidentID, "client_txn_id": "txn-superseded-release-snapshot",
	}), "snapshot")
	// A tokenized release of the Party stores a token manifest file and a
	// reveal map.
	releaseJob := supersededPost(t, base, admin, "/api/v1/releases", map[string]any{
		"snapshot_id": snapshotID, "client_txn_id": "txn-superseded-release-release",
		"template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
		"redaction_profile_id": reporting.TokenizedRedactionProfileID, "redaction_profile_version": reporting.DefaultRedactionProfileVersion,
		"output_kind": reporting.OutputKindSlidev, "release_scope": reporting.ReleaseScopeInternalReview,
	})
	releaseID := requireSucceededJobResourceID(t, harness, admin, releaseJob, "release")
	requireTokenizedReleaseEvidence(t, harness.DB, releaseID)
	jobID := releaseJob["job_id"].(string)

	releaseBefore := requireRelease(t, harness, admin, releaseID)
	jobBefore := requireJobStatus(t, harness, admin, jobID, "succeeded")
	pdf := supersededReleaseContent(t, base, admin, releaseID)
	var storedPDF []byte
	if err := harness.DB.QueryRow(storedReleaseFileSQL, releaseID, "deck.pdf").Scan(&storedPDF); err != nil {
		t.Fatal(err)
	}
	if len(pdf) == 0 || !bytes.Equal(pdf, storedPDF) {
		t.Fatalf("release content is %d bytes, want the %d stored deck.pdf bytes", len(pdf), len(storedPDF))
	}
	// The same incident exported while its release is current imports; the
	// refused import below differs from it only in the superseded release.
	currentBundle := supersededExportBundle(t, harness, admin, incidentID, "txn-superseded-release-export-current")

	recorded := recordSupersededRelease(t, harness.DB, jobID, releaseID)

	ctx := t.Context()
	references := reportingReadinessReferences(t, harness)
	readiness := []struct {
		name  string
		check func() error
	}{
		{"job inventory", func() error { return reporting.ValidateRetainedJobInventory(ctx, harness.Jobs, harness.Pool) }},
		{"snapshots", func() error {
			return reporting.ValidateRetainedSnapshotModels(ctx, harness.Jobs, harness.Pool, references)
		}},
		{"releases", func() error { return reporting.ValidateRetainedReleases(ctx, harness.Jobs, harness.Pool, references) }},
		{"sensitive artifacts", func() error { return reporting.ValidateRetainedSensitiveArtifacts(ctx, harness.Pool) }},
	}
	requireReady := func(t *testing.T) {
		t.Helper()
		for _, step := range readiness {
			if err := step.check(); err != nil {
				t.Fatalf("%s readiness refused the superseded release: %v", step.name, err)
			}
		}
	}

	t.Run("readiness and recovery accept it by its recorded digests", func(t *testing.T) {
		requireReady(t)
		// A private backup restores it unchanged, readiness accepts the
		// restored copy, and a missing restored reveal map blocks readiness.
		assertReportingPrivateBackupRestore(t, runtime, harness, releaseID)
	})
	t.Run("the release reads and lists unchanged", func(t *testing.T) {
		want := maps.Clone(releaseBefore)
		want["output_sha256"] = recorded.manifestSHA256
		want["redaction_manifest_sha256"] = recorded.redactionManifestSHA256
		want["redaction_profile_version"] = recorded.profileVersion
		got := requireRelease(t, harness, admin, releaseID)
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("superseded release = %#v, want %#v", got, want)
		}
		listed := httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"/api/v1/incidents/"+incidentID+"/releases", nil, httptestx.WithCookies(admin.Session)), http.StatusOK)["data"].(map[string]any)["releases"].([]any)
		if len(listed) != 1 || !reflect.DeepEqual(listed[0], want) {
			t.Fatalf("release list = %#v, want the superseded release %#v", listed, want)
		}
	})
	t.Run("its rendered file downloads unchanged", func(t *testing.T) {
		if got := supersededReleaseContent(t, base, admin, releaseID); !bytes.Equal(got, pdf) {
			t.Fatalf("superseded release content is %d bytes, want the %d bytes recorded before the step", len(got), len(pdf))
		}
	})
	t.Run("its finished Job reads unchanged", func(t *testing.T) {
		if got := requireJobStatus(t, harness, admin, jobID, "succeeded"); !reflect.DeepEqual(got, jobBefore) {
			t.Fatalf("superseded release Job = %#v, want %#v", got, jobBefore)
		}
	})
	t.Run("portable export carries its recorded bytes and import refuses it", func(t *testing.T) {
		exported := supersededExportBundle(t, harness, admin, incidentID, "txn-superseded-release-export")
		members := supersededZipMembers(t, exported)
		releaseRoot := "ext/snapshots/releases/" + releaseID
		var storedManifest []byte
		if err := harness.DB.QueryRow(`SELECT bundle_manifest_json FROM reporting_render_bundles WHERE release_id=$1`, releaseID).Scan(&storedManifest); err != nil {
			t.Fatal(err)
		}
		wantManifest, err := reporting.CanonicalBytesForTest(storedManifest)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(members[releaseRoot+"/manifest.json"], wantManifest) {
			t.Fatal("export changed the superseded release's recorded manifest bytes")
		}
		if !bytes.Equal(members[releaseRoot+"/files/deck.pdf"], pdf) {
			t.Fatal("export changed the superseded release's rendered bytes")
		}
		var catalog struct {
			Releases []struct {
				ReleaseID      string `json:"release_id"`
				ManifestPath   string `json:"manifest_path"`
				ManifestSHA256 string `json:"manifest_sha256"`
			} `json:"releases"`
		}
		if err := json.Unmarshal(members["ext/snapshots/catalog.json"], &catalog); err != nil {
			t.Fatal(err)
		}
		if len(catalog.Releases) != 1 || catalog.Releases[0].ReleaseID != releaseID || catalog.Releases[0].ManifestPath != releaseRoot+"/manifest.json" || catalog.Releases[0].ManifestSHA256 != recorded.manifestSHA256 {
			t.Fatalf("catalog releases = %#v, want the superseded release with its recorded manifest digest", catalog.Releases)
		}

		destination := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "reporting-superseded-release-import", TestRouteMode: appserver.TestRouteModeDisabled})
		destinationAdmin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, destination.Server.HTTP.URL)
		refused := supersededImportBundle(t, destination, destinationAdmin, exported, "txn-superseded-release-import", "failed")
		summary, _ := refused["error_summary"].(map[string]any)
		if summary["code"] != "incident_bundle_import_rejected" || summary["retryable"] != false || !reflect.DeepEqual(summary["details"], map[string]any{"reason_code": "malformed_manifest"}) {
			t.Fatalf("superseded release import failure = %#v, want incident_bundle_import_rejected for a malformed manifest", summary)
		}
		for _, query := range []string{
			`SELECT count(*) FROM incidents WHERE id=$1`,
			`SELECT count(*) FROM reference_pack_portable_catalogs WHERE incident_id=$1`,
			`SELECT count(*) FROM reporting_imported_artifact_files WHERE incident_id=$1`,
		} {
			var count int
			if err := destination.DB.QueryRow(query, incidentID).Scan(&count); err != nil {
				t.Fatal(err)
			}
			if count != 0 {
				t.Fatalf("refused import left state behind: %s = %d", query, count)
			}
		}
		// The incident's current export then imports into the same
		// destination: the refusal changed nothing, and the superseded
		// release alone caused it.
		supersededImportBundle(t, destination, destinationAdmin, currentBundle, "txn-superseded-release-import-current", "succeeded")
	})
	t.Run("a changed recorded byte fails readiness", func(t *testing.T) {
		requireReady(t)
		tamper := func(t *testing.T, name, query string, args []any, restore func(), want error, checks ...string) {
			t.Helper()
			if _, err := harness.DB.Exec(query, args...); err != nil {
				t.Fatal(err)
			}
			for _, step := range readiness {
				if !slices.Contains(checks, step.name) {
					continue
				}
				if err := step.check(); !errors.Is(err, want) {
					t.Fatalf("%s: %s readiness = %v, want %v", name, step.name, err, want)
				}
			}
			restore()
			requireReady(t)
		}
		var manifest []byte
		if err := harness.DB.QueryRow(`SELECT bundle_manifest_json FROM reporting_render_bundles WHERE release_id=$1`, releaseID).Scan(&manifest); err != nil {
			t.Fatal(err)
		}
		// One hexadecimal digit of a recorded member changes; the manifest
		// stays within its storage rules.
		changed := supersededJSONEdit(t, manifest, func(object map[string]any) {
			digest := []byte(object["export_model_sha256"].(string))
			if digest[0] == '0' {
				digest[0] = '1'
			} else {
				digest[0] = '0'
			}
			object["export_model_sha256"] = string(digest)
		})
		tamper(t, "bundle manifest", `UPDATE reporting_render_bundles SET bundle_manifest_json=$2::jsonb WHERE release_id=$1`, []any{releaseID, string(changed)}, func() {
			if _, err := harness.DB.Exec(`UPDATE reporting_render_bundles SET bundle_manifest_json=$2::jsonb WHERE release_id=$1`, releaseID, string(manifest)); err != nil {
				t.Fatal(err)
			}
		}, reporting.ErrSupersededReleaseDigestForTest, "releases", "sensitive artifacts")

		var reveal []byte
		if err := harness.DB.QueryRow(`SELECT canonical_bytes FROM reporting_release_reveal_maps WHERE release_id=$1`, releaseID).Scan(&reveal); err != nil {
			t.Fatal(err)
		}
		changedReveal := bytes.Clone(reveal)
		changedReveal[len(changedReveal)/2] ^= 0x01
		tamper(t, "reveal map", `UPDATE reporting_release_reveal_maps SET canonical_bytes=$2 WHERE release_id=$1`, []any{releaseID, changedReveal}, func() {
			if _, err := harness.DB.Exec(`UPDATE reporting_release_reveal_maps SET canonical_bytes=$2 WHERE release_id=$1`, releaseID, reveal); err != nil {
				t.Fatal(err)
			}
		}, reporting.ErrSupersededReleaseDigestForTest, "releases", "sensitive artifacts")

		var chunk []byte
		if err := harness.DB.QueryRow(`SELECT content FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path='deck.pdf' AND chunk_ordinal=0`, releaseID).Scan(&chunk); err != nil {
			t.Fatal(err)
		}
		changedChunk := bytes.Clone(chunk)
		changedChunk[len(changedChunk)-1] ^= 0xff
		tamper(t, "file chunk", `UPDATE reporting_render_bundle_file_chunks SET content=$2 WHERE release_id=$1 AND bundle_path='deck.pdf' AND chunk_ordinal=0`, []any{releaseID, changedChunk}, func() {
			if _, err := harness.DB.Exec(`UPDATE reporting_render_bundle_file_chunks SET content=$2 WHERE release_id=$1 AND bundle_path='deck.pdf' AND chunk_ordinal=0`, releaseID, chunk); err != nil {
				t.Fatal(err)
			}
		}, chunkio.ErrIntegrity, "releases", "sensitive artifacts")
	})
}

// supersededRecording is what recordSupersededRelease recorded: the digests
// the release's resource reports and its recorded profile version.
type supersededRecording struct {
	manifestSHA256          string
	redactionManifestSHA256 string
	profileVersion          string
}

// recordSupersededRelease rewrites a current release and its create Job, in
// one transaction on the administrative connection, into the form a release
// recorded before the REQ-RPT-039b step has: release Job v4, render admission
// recipe v1 under redaction profile schema v3 and built-in version 5, bundle
// manifest v3, redaction manifest v5 and reveal map v3, each with the
// preview identity member those representations carried. Every recorded
// digest is recomputed with the helpers the digest-only path uses, so the
// stored bytes and recorded digests agree. The rendered files keep their
// bytes and digests.
func recordSupersededRelease(t *testing.T, db *sql.DB, jobID, releaseID string) supersededRecording {
	t.Helper()
	const supersededProfileSchema, supersededProfileVersion = "cartulary.redaction_profile.v3", "5"
	ctx := t.Context()
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback() }()
	exec := func(query string, args ...any) {
		t.Helper()
		result, err := tx.ExecContext(ctx, query, args...)
		if err != nil {
			t.Fatal(err)
		}
		if rows, err := result.RowsAffected(); err != nil || rows != 1 {
			t.Fatalf("%s changed %d rows (%v), want 1", query, rows, err)
		}
	}
	digest := func(domain string, canonical []byte) string {
		t.Helper()
		value, err := reporting.RecordedDigestForTest(domain, canonical)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	jobtest.ReplaceJobKind(t, tx, uuid.MustParse(jobID), reporting.ReleaseCreateJobKind, reporting.SupersededReleaseJobKindForTest)

	var recipe, seal []byte
	if err := tx.QueryRowContext(ctx, `SELECT request_json,render_preparation_json FROM reporting_job_payloads WHERE job_id=$1`, jobID).Scan(&recipe, &seal); err != nil {
		t.Fatal(err)
	}
	if seal == nil {
		t.Fatal("a rendered release Job has no preparation seal")
	}
	recipe = supersededJSONEdit(t, recipe, func(object map[string]any) {
		object["schema_id"] = reporting.SupersededRenderAdmissionDomainForTest
		profile := object["authored_redaction_profile"].(map[string]any)
		profile["schema_id"], profile["version"] = supersededProfileSchema, supersededProfileVersion
		object["identity"].(map[string]any)["preview_attempt_id"] = nil
	})
	recipeSHA256 := digest(reporting.SupersededRenderAdmissionDomainForTest, recipe)
	seal = supersededJSONEdit(t, seal, func(object map[string]any) { object["admission_sha256"] = recipeSHA256 })
	exec(`UPDATE reporting_job_payloads SET request_json=$2::jsonb,render_admission_sha256=$3,render_preparation_json=$4::jsonb,render_preparation_sha256=$5 WHERE job_id=$1`,
		jobID, string(recipe), recipeSHA256, string(seal), digest(reporting.RenderPreparationDomainForTest, seal))

	var redaction, manifest, reveal []byte
	if err := tx.QueryRowContext(ctx, `SELECT r.redaction_manifest_json,b.bundle_manifest_json,m.canonical_bytes FROM reporting_releases r JOIN reporting_render_bundles b USING(release_id) JOIN reporting_release_reveal_maps m USING(release_id) WHERE r.release_id=$1`, releaseID).Scan(&redaction, &manifest, &reveal); err != nil {
		t.Fatal(err)
	}
	redaction = supersededJSONEdit(t, redaction, func(object map[string]any) {
		object["schema_id"] = reporting.SupersededRedactionManifestDomainForTest
		object["redaction_profile_version"] = supersededProfileVersion
		object["preview_attempt_id"] = nil
	})
	recording := supersededRecording{redactionManifestSHA256: digest(reporting.SupersededRedactionManifestDomainForTest, redaction), profileVersion: supersededProfileVersion}
	manifest = supersededJSONEdit(t, manifest, func(object map[string]any) {
		object["schema_id"], object["manifest_version"] = reporting.SupersededBundleManifestDomainForTest, "3"
		object["redaction_manifest_sha256"] = recording.redactionManifestSHA256
		object["preview_attempt_id"] = nil
	})
	recording.manifestSHA256 = digest(reporting.SupersededBundleManifestDomainForTest, manifest)
	exec(`UPDATE reporting_render_bundles SET bundle_manifest_json=$2::jsonb,bundle_manifest_sha256=$3 WHERE release_id=$1`, releaseID, string(manifest), recording.manifestSHA256)
	exec(`UPDATE reporting_releases SET redaction_manifest_json=$2::jsonb,redaction_manifest_sha256=$3,output_sha256=$4,redaction_profile_version=$5 WHERE release_id=$1`,
		releaseID, string(redaction), recording.redactionManifestSHA256, recording.manifestSHA256, supersededProfileVersion)
	// A reveal map is stored as its exact canonical bytes, and its digest is
	// over those bytes.
	reveal = supersededJSONEdit(t, reveal, func(object map[string]any) {
		object["schema_id"] = reporting.SupersededRevealMapDomainForTest
		object["preview_attempt_id"] = nil
	})
	exec(`UPDATE reporting_release_reveal_maps SET canonical_bytes=$2,reveal_map_sha256=$3 WHERE release_id=$1`, releaseID, reveal, reporting.ObjectDigestForTest(reporting.SupersededRevealMapDomainForTest, reveal))
	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}
	return recording
}

// supersededJSONEdit applies edit to a stored JSON object and returns the
// result's canonical bytes. Numbers keep their literal text.
func supersededJSONEdit(t *testing.T, raw []byte, edit func(map[string]any)) []byte {
	t.Helper()
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var object map[string]any
	if err := decoder.Decode(&object); err != nil {
		t.Fatal(err)
	}
	edit(object)
	edited, err := json.Marshal(object)
	if err != nil {
		t.Fatal(err)
	}
	canonical, err := reporting.CanonicalBytesForTest(edited)
	if err != nil {
		t.Fatal(err)
	}
	return canonical
}

func supersededPost(t *testing.T, base string, login authcookietest.AuthCookies, path string, body map[string]any) map[string]any {
	t.Helper()
	return httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, base+path, body,
		httptestx.WithCookies(login.Session, login.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, login.CSRF.Value)), http.StatusAccepted)["data"].(map[string]any)
}

func supersededReleaseContent(t *testing.T, base string, login authcookietest.AuthCookies, releaseID string) []byte {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"/api/v1/releases/"+releaseID+"/content", nil, httptestx.WithCookies(login.Session))
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/pdf" {
		t.Fatalf("release content = %d %q, err %v", response.StatusCode, response.Header.Get("Content-Type"), err)
	}
	return content
}

// supersededExportBundle exports the incident with its Reporting artifacts
// and returns the archive bytes.
func supersededExportBundle(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, incidentID, txn string) []byte {
	t.Helper()
	base := harness.Server.HTTP.URL
	job := supersededPost(t, base, login, "/api/v1/incident-bundles/export", map[string]any{"incident_id": incidentID, "client_txn_id": txn, "optional_sections": []string{"snapshots"}})
	terminal := requireJobStatusWithin(t, harness, login, job["job_id"].(string), "succeeded", time.Minute)
	ref := terminal["result_summary"].(map[string]any)["resource_refs"].([]any)[0].(map[string]any)
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, base+"/api/v1/incident-bundles/"+ref["id"].(string)+"/content", nil, httptestx.WithCookies(login.Session))
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "application/zip" {
		t.Fatalf("bundle content = %d %q, err %v", response.StatusCode, response.Header.Get("Content-Type"), err)
	}
	return content
}

// supersededImportBundle uploads an incident bundle and waits for its import
// Job to reach want.
func supersededImportBundle(t *testing.T, harness *appsupport.ServerHarness, login authcookietest.AuthCookies, bundle []byte, txn, want string) map[string]any {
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
	if _, err := part.Write(bundle); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, harness.Server.HTTP.URL+"/api/v1/incident-bundles/import", &body)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set(authn.CSRFHeaderName, login.CSRF.Value)
	request.AddCookie(login.Session)
	request.AddCookie(login.CSRF)
	job := httptestx.RequireSuccessEnvelope(t, httptestx.Do(t, http.DefaultClient, request), http.StatusAccepted)["data"].(map[string]any)
	return requireJobStatusWithin(t, harness, login, job["job_id"].(string), want, time.Minute)
}

// supersededZipMembers returns every member of an archive by name.
func supersededZipMembers(t *testing.T, archive []byte) map[string][]byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
	if err != nil {
		t.Fatal(err)
	}
	members := map[string][]byte{}
	for _, file := range reader.File {
		source, err := file.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(source)
		if closeErr := source.Close(); err == nil {
			err = closeErr
		}
		if err != nil {
			t.Fatal(err)
		}
		members[file.Name] = content
	}
	return members
}
