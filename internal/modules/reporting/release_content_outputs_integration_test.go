package reporting_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/modules/reporting/diagramcontract"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport/eventtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/authcookietest"
	"github.com/JochiRaider/cartulary/internal/testutil/dbassert"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

// The built-in template declares no diagram, so a mermaid release needs a
// template that does. This one declares two timeline diagrams of different
// kinds, whose rendered SVGs therefore differ.
const (
	releaseContentTemplateID      = "test.release-content-diagrams"
	releaseContentTemplateVersion = "1"
)

// Core 01 REQ-01-478b and Reporting REQ-RPT-107b: a mermaid release's file is
// the rendered SVG of its primary diagram, found at the manifest's
// primary_path with .mmd replaced by .svg, and served whole with that file's
// media type, length, .svg attachment name and download headers.
func TestReleaseContentServesPrimaryDiagramSVG_Integration(t *testing.T) {
	fixture := startReleaseContentFixture(t, "reporting-release-content-svg")
	db := fixture.harness.DB
	releaseID := fixture.createRelease(t, "txn-release-content-svg", releaseContentTemplateID, releaseContentTemplateVersion, reporting.OutputKindMermaid, reporting.ReleaseScopeInternalDraft, nil)

	var primaryPath, manifestPrimaryPath string
	if err := db.QueryRow(`SELECT primary_bundle_path, bundle_manifest_json->>'primary_path' FROM reporting_render_bundles WHERE release_id=$1`, releaseID).Scan(&primaryPath, &manifestPrimaryPath); err != nil {
		t.Fatal(err)
	}
	source, isDiagram := strings.CutSuffix(manifestPrimaryPath, ".mmd")
	if primaryPath != manifestPrimaryPath || !isDiagram {
		t.Fatalf("primary path %q, manifest primary_path %q; want one diagram source path", primaryPath, manifestPrimaryPath)
	}
	var primaryRole string
	if err := db.QueryRow(`SELECT role FROM reporting_render_bundle_files WHERE release_id=$1 AND bundle_path=$2`, releaseID, primaryPath).Scan(&primaryRole); err != nil {
		t.Fatal(err)
	}
	if primaryRole != "source_mermaid" {
		t.Fatalf("primary member %q has role %q, want source_mermaid", primaryPath, primaryRole)
	}
	svgPath := source + ".svg"

	// Each diagram has its own rendered SVG, with different bytes, so serving
	// the wrong one cannot pass the byte comparison below.
	type storedFile struct {
		path, mediaType, sha string
		size                 int64
	}
	rows, err := db.Query(`SELECT bundle_path,media_type,file_sha256,size_bytes FROM reporting_render_bundle_files WHERE release_id=$1 AND role='rendered_svg' ORDER BY bundle_path`, releaseID)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var rendered []storedFile
	for rows.Next() {
		var file storedFile
		if err := rows.Scan(&file.path, &file.mediaType, &file.sha, &file.size); err != nil {
			t.Fatal(err)
		}
		rendered = append(rendered, file)
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}
	var served *storedFile
	var others []storedFile
	for i := range rendered {
		if rendered[i].path == svgPath {
			served = &rendered[i]
		} else {
			others = append(others, rendered[i])
		}
	}
	if served == nil || served.mediaType != "image/svg+xml" || len(others) != 1 || others[0].sha == served.sha {
		t.Fatalf("rendered SVG members = %+v; want two with different bytes, one at %q", rendered, svgPath)
	}
	content := releaseContentStoredBytes(t, fixture.harness, releaseID, svgPath)
	if sum := sha256.Sum256(content); hex.EncodeToString(sum[:]) != served.sha || int64(len(content)) != served.size {
		t.Fatalf("stored %q holds %d bytes of %x; its record says %d bytes of %s", svgPath, len(content), sum, served.size, served.sha)
	}

	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, fixture.harness.Server.HTTP.URL+"/api/v1/releases/"+releaseID+"/content", nil, httptestx.WithCookies(fixture.admin.Session))
	requireReleaseContentFile(t, response, releaseID, "image/svg+xml", ".svg", content)
}

// Core 01 REQ-01-478b and Reporting REQ-RPT-107b: a release whose output
// options left out its rendered file (pdf=false for slidev, svg=false for
// mermaid) has no file to serve; reading it fails with 409
// release_state_conflict and reason_code no_rendered_file.
func TestReleaseContentWithoutRenderedOutput_Integration(t *testing.T) {
	fixture := startReleaseContentFixture(t, "reporting-release-content-none")
	for _, tc := range []struct {
		name, txn, templateID, templateVersion, kind, scope string
		option, sourceRole, renderedRole, wantState         string
		wantSources                                         int
	}{
		{
			name: "slidev without pdf", txn: "txn-release-content-no-pdf",
			templateID: reporting.DefaultTemplateID, templateVersion: reporting.DefaultTemplateVersion,
			kind: reporting.OutputKindSlidev, scope: reporting.ReleaseScopeInternalReview,
			option: "pdf", sourceRole: "source_slidev", renderedRole: "rendered_pdf", wantState: reporting.ReleaseStatePendingApproval, wantSources: 1,
		},
		{
			name: "mermaid without svg", txn: "txn-release-content-no-svg",
			templateID: releaseContentTemplateID, templateVersion: releaseContentTemplateVersion,
			kind: reporting.OutputKindMermaid, scope: reporting.ReleaseScopeInternalDraft,
			option: "svg", sourceRole: "source_mermaid", renderedRole: "rendered_svg", wantState: reporting.ReleaseStateApproved, wantSources: 2,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			releaseID := fixture.createRelease(t, tc.txn, tc.templateID, tc.templateVersion, tc.kind, tc.scope, map[string]any{tc.option: false})
			// The release rendered and is in a state whose file is served;
			// only its output options left the rendered file out.
			resource := requireRelease(t, fixture.harness, fixture.admin, releaseID)
			options, _ := resource["output_options"].(map[string]any)
			if resource["release_state"] != tc.wantState || options[tc.option] != false || options["source_only"] != false {
				t.Fatalf("release state %v, output options %v; want %s with %s=false and source_only=false", resource["release_state"], resource["output_options"], tc.wantState, tc.option)
			}
			count := func(role string) int {
				return dbassert.CountSQL(t, fixture.harness.DB, `SELECT count(*) FROM reporting_render_bundle_files WHERE release_id=$1 AND role=$2`, releaseID, role)
			}
			if sources, renderedFiles := count(tc.sourceRole), count(tc.renderedRole); sources != tc.wantSources || renderedFiles != 0 {
				t.Fatalf("bundle has %d %s and %d %s members; want %d and 0", sources, tc.sourceRole, renderedFiles, tc.renderedRole, tc.wantSources)
			}
			body := httptestx.RequireErrorEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, fixture.harness.Server.HTTP.URL+"/api/v1/releases/"+releaseID+"/content", nil, httptestx.WithCookies(fixture.admin.Session)), http.StatusConflict, "release_state_conflict")
			if details := httptestx.RequireErrorDetails(t, body); details["reason_code"] != "no_rendered_file" {
				t.Fatalf("details = %#v, want reason_code no_rendered_file", details)
			}
		})
	}
}

// releaseContentFixture is a server that also offers the diagram template,
// with an admin and a snapshot of an incident holding the timeline event the
// template's diagrams select.
type releaseContentFixture struct {
	harness    *appsupport.ServerHarness
	admin      authcookietest.AuthCookies
	snapshotID string
}

// startReleaseContentFixture chooses the timeline event's identity before the
// server starts, because the template, registered at start, names it.
func startReleaseContentFixture(t *testing.T, prefix string) releaseContentFixture {
	t.Helper()
	eventID := uuid.NewString()
	templates, err := reporting.NewTemplatePackRegistry(releaseContentDiagramPack(t, eventID))
	if err != nil {
		t.Fatal(err)
	}
	harness := appsupport.StartRuntime(t).StartServer(t, appsupport.ServerOptions{Prefix: prefix, TestRouteMode: appserver.TestRouteModeDisabled, ConfigureRuntime: func(options *server.Options) {
		options.ReportingTemplatePacks = templates
	}})
	admin, adminID := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incidentID := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "txn-" + prefix + "-incident", "incident_key": "IR-RELEASE-CONTENT", "title": "Release content",
	})["incident_id"].(string)
	eventRecord := envelopetest.InsertEnvelope(t, harness.DB, envelopetest.Envelope{
		RecordID: uuid.MustParse(eventID), IncidentID: uuid.MustParse(incidentID), RecordType: "timeline_event", CreatedBy: adminID,
	})
	eventtest.InsertEvent(t, harness.DB, eventtest.Event{
		RecordID: eventRecord, IncidentID: uuid.MustParse(incidentID), Synopsis: "Diagram timeline summary",
		RawActivity: "Diagram timeline details", DataSource: "Diagram timeline source", CreatedBy: adminID,
	})
	fixture := releaseContentFixture{harness: harness, admin: admin}
	fixture.snapshotID = requireSucceededJobResourceID(t, harness, admin, fixture.post(t, "/api/v1/snapshots", map[string]any{
		"incident_id": incidentID, "client_txn_id": "txn-" + prefix + "-snapshot",
	}), "snapshot")
	events, _ := requireSnapshotExportModel(t, harness.DB, fixture.snapshotID)["timeline_events"].([]any)
	found := false
	for _, event := range events {
		record, _ := event.(map[string]any)
		found = found || record["record_id"] == eventID
	}
	if !found {
		t.Fatalf("snapshot %s lacks timeline event %s", fixture.snapshotID, eventID)
	}
	return fixture
}

// releaseContentDiagramPack is the built-in template with two required
// timeline diagrams, a flowchart and a sequence, each selecting the event.
func releaseContentDiagramPack(t *testing.T, eventID string) reporting.TemplatePack {
	t.Helper()
	contract, ok := reporting.ResolveTemplateContract(reporting.DefaultTemplateID, reporting.DefaultTemplateVersion)
	if !ok {
		t.Fatal("the built-in template does not resolve")
	}
	contract.TemplateID, contract.TemplateVersion = releaseContentTemplateID, releaseContentTemplateVersion
	diagram := func(id, kind string) reporting.TemplateDiagramDeclaration {
		return reporting.TemplateDiagramDeclaration{
			SchemaID: "template_diagram_decl.v1", DeclID: id, DiagramKind: kind, DiagramSourceKind: "timeline", Required: true,
			SelectionRule: diagramcontract.SelectionRule{
				SchemaID: "diagram_selection_rule.v1", RuleID: "timeline_sequence",
				VertexRefs: []string{}, EdgeRefs: []string{}, SeedVertexRefs: []string{}, EdgeKindFilter: []string{},
				TimelineRecordIDs: []string{eventID}, OverflowPolicy: "fail",
			},
		}
	}
	sections := append([]reporting.TemplateSection{}, contract.Sections...)
	sections[0].DiagramDecls = []reporting.TemplateDiagramDeclaration{diagram("flow", "flowchart"), diagram("steps", "sequence")}
	contract.Sections = sections
	return reporting.TemplatePack{Manifest: contract, Files: []reporting.TemplatePackFile{}}
}

func (f releaseContentFixture) post(t *testing.T, path string, body map[string]any) map[string]any {
	t.Helper()
	return httptestx.RequireSuccessEnvelope(t, httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, f.harness.Server.HTTP.URL+path, body,
		httptestx.WithCookies(f.admin.Session, f.admin.CSRF), httptestx.WithHeader(authn.CSRFHeaderName, f.admin.CSRF.Value)), http.StatusAccepted)["data"].(map[string]any)
}

// createRelease admits a release through the public create route and waits
// for its render to succeed. A nil options leaves output_options out.
func (f releaseContentFixture) createRelease(t *testing.T, txn, templateID, templateVersion, kind, scope string, options map[string]any) string {
	t.Helper()
	body := map[string]any{
		"snapshot_id": f.snapshotID, "client_txn_id": txn,
		"template_id": templateID, "template_version": templateVersion,
		"output_kind": kind, "release_scope": scope,
	}
	if options != nil {
		body["output_options"] = options
	}
	return requireSucceededJobResourceID(t, f.harness, f.admin, f.post(t, "/api/v1/releases", body), "release")
}

// releaseContentStoredBytes reads a bundle member's stored bytes in chunk
// order.
func releaseContentStoredBytes(t *testing.T, harness *appsupport.ServerHarness, releaseID, path string) []byte {
	t.Helper()
	var content []byte
	if err := harness.DB.QueryRow(`SELECT string_agg(content, ''::bytea ORDER BY chunk_ordinal) FROM reporting_render_bundle_file_chunks WHERE release_id=$1 AND bundle_path=$2`, releaseID, path).Scan(&content); err != nil {
		t.Fatal(err)
	}
	return content
}

// requireReleaseContentFile requires a REQ-01-478b success: 200 with exactly
// the stored bytes, the file's media type and length, the attachment name for
// that media type, and the download safety headers.
func requireReleaseContentFile(t *testing.T, response *http.Response, releaseID, mediaType, extension string, want []byte) {
	t.Helper()
	defer response.Body.Close()
	got, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != http.StatusOK || !bytes.Equal(got, want) {
		t.Fatalf("content = %d, %d bytes, err %v; want 200 with the %d stored bytes", response.StatusCode, len(got), err, len(want))
	}
	for name, value := range map[string]string{
		"Content-Type":            mediaType,
		"Content-Length":          fmt.Sprint(len(want)),
		"Content-Disposition":     "attachment; filename=release-" + releaseID + extension,
		"X-Content-Type-Options":  "nosniff",
		"Cache-Control":           httptestx.APICacheControl,
		"Content-Security-Policy": "sandbox; default-src 'none'",
	} {
		if header := response.Header.Get(name); header != value {
			t.Fatalf("%s = %q, want %q", name, header, value)
		}
	}
}
