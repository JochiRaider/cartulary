package reporting

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"errors"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/renderprocess"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

func TestReportingInstalledSandboxRenders(t *testing.T) {
	//cartulary:reads packages/report-renderer packages/slide-kit tools/report-renderer pnpm-lock.yaml package.json
	directory := checkout.Path(t, "build/report-renderer")
	installation, err := renderprocess.OpenInstallation(directory)
	if err != nil {
		t.Fatalf("required build-report-renderer installation: %v", err)
	}
	temporaryRoot := t.TempDir()
	for _, operation := range []string{"mermaid_svg", "slidev_pdf", "slidev_list_clicks"} {
		t.Run(operation, func(t *testing.T) {
			request := renderStageRequest{SchemaID: renderStageRequestSchema, Operation: operation, Source: "flowchart TD\n  n0001[\"First\"]\n  n0002[\"Second\"]\n  n0001 -->|\"Edge\"| n0002\n", AdmittedAt: "2026-04-05T12:00:00Z", IdentitySHA256: strings.Repeat("a", 64)}
			output := "diagram.svg"
			if operation != "mermaid_svg" {
				request.Operation = "slidev_pdf"
				//cartulary:reads contracts/reporting/fixtures/slidev-source.v2.json
				data, err := os.ReadFile(checkout.Path(t, "contracts/reporting/fixtures/slidev-source.v2.json"))
				if err != nil {
					t.Fatal(err)
				}
				var fixture struct {
					Deck     reportingDeckModel `json:"deck"`
					Template TemplateContract   `json:"template"`
				}
				if err := json.Unmarshal(data, &fixture); err != nil {
					t.Fatal(err)
				}
				if operation == "slidev_list_clicks" {
					fixture.Deck.Slides = []reportingDeckSlide{{SlideID: "sld-0001", Title: "List reveal", Layout: "default", Blocks: []ReportingBlock{{BlockID: "list", BlockKind: "bullet_list", Children: []ReportingBlock{
						{BlockID: "item-a", BlockKind: "paragraph", Fields: []ReportingField{{Value: "First"}}},
						{BlockID: "item-b", BlockKind: "paragraph", Fields: []ReportingField{{Value: "Second"}}},
						{BlockID: "item-c", BlockKind: "paragraph", Fields: []ReportingField{{Value: "Third"}}},
					}}}, clickProfile: "reveal_list_items"}}
					limits, err := resolveRenderLimits(nil)
					if err != nil {
						t.Fatal(err)
					}
					if err := materializeSlideClicks(&fixture.Deck.Slides[0], limits); err != nil {
						t.Fatal(err)
					}
				}
				source, err := serializeSlidevMarkdown(fixture.Deck, fixture.Template)
				if err != nil {
					t.Fatal(err)
				}
				pages := len(fixture.Deck.Slides)
				for _, slide := range fixture.Deck.Slides {
					pages += len(slide.ClickSteps)
				}
				request.Source, request.ExpectedPages, output = string(source), &pages, "deck.pdf"
			}
			input, err := json.Marshal(request)
			if err != nil {
				t.Fatal(err)
			}
			var first []byte
			for attempt := 0; attempt < 2; attempt++ {
				ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
				runtime := installation.Runtime(temporaryRoot, 32123)
				result, err := runtime.Run(ctx, input, []renderprocess.Output{{Path: output, MaxBytes: 32 << 20}})
				cancel()
				if err != nil {
					t.Fatalf("installed native stage: %v", err)
				}
				if _, err := admitRenderStageResult(request, result.Protocol, result.Files); err != nil {
					t.Fatal(err)
				}
				if len(result.NetworkObservations) != 1 || result.NetworkObservations[0].Kind != "loopback_allowed" || !result.NetworkObservations[0].Allowed || result.NetworkObservations[0].Count < 2 {
					t.Fatalf("native traffic not observed: %#v", result.NetworkObservations)
				}
				if attempt == 0 {
					first = result.Files[output]
				} else if !bytes.Equal(first, result.Files[output]) {
					t.Fatal("fresh native attempts produced different rendered bytes")
				}
				entries, err := os.ReadDir(temporaryRoot)
				if err != nil || len(entries) != 0 {
					t.Fatal("prior attempt survived into rerender")
				}
			}
		})
	}
	if err := installation.Verify(); err != nil {
		t.Fatal("renderer changed its installation")
	}
	t.Run("candidate_pipeline", func(t *testing.T) {
		renderer := newInstallationRenderer(installation, temporaryRoot)
		contract, _ := ResolveTemplateContract(DefaultTemplateID, DefaultTemplateVersion)
		model := fixtureStructuredRenderModel(t, []ExportField{
			{Path: "/incident/status", ContentClass: ContentClassDerivedAnalytic, Value: "open"},
			{Path: "/incident/title", ContentClass: ContentClassCuratedNarrative, Value: "Native candidate", SupportRefs: []string{"/incident/status"}},
			{Path: "/timeline/native-event", SourceFamily: "timeline_event", SourceRecordID: "native-event", SourceRecordType: "timeline_event", ContentClass: ContentClassSourceEvidence, Value: map[string]any{"capture_state": "rough", "value": "Observed"}},
		})
		encoded, err := canonicalJSON(model)
		if err != nil {
			t.Fatal(err)
		}
		for _, kind := range []string{OutputKindSlidev, OutputKindMermaid} {
			request := CreateReleaseRequest{OutputKind: kind, OutputOptions: fixtureOutputOptions(kind, ReleaseScopeInternalReview), ReleaseScope: ReleaseScopeInternalReview, RedactionProfileID: InternalRedactionProfileID, RedactionProfileVersion: DefaultRedactionProfileVersion}
			candidate := fixtureTimelineTemplate(contract, "flowchart", []string{"native-event"})
			if kind == OutputKindSlidev {
				candidate = contract
				candidate.Sections = append([]TemplateSection{}, contract.Sections...)
				candidate.Sections[0].ClickProfile = "reveal_blocks"
			}
			input := renderCandidateFixture(request, candidate, model, reportingObjectDigest(ExportModelSchemaID, encoded))
			rendered, reason, err := renderer.Render(context.Background(), input)
			if err != nil {
				t.Fatalf("installed candidate %s: %s: %v (supervisor: %v)", kind, reason, err, errors.Unwrap(err))
			}
			found, snapshots := false, 0
			for _, file := range rendered.RenderBundle.Files {
				if file.Role == renderBundleRoleRenderedPDF || file.Role == renderBundleRoleRenderedSVG {
					found = true
					if len(file.Bytes) < 1000 || bytes.Contains(file.Bytes, []byte("synthetic")) {
						t.Fatal("candidate emitted placeholder output")
					}
				}
				if file.Role == renderBundleRoleToolchainSnapshot {
					snapshots++
					var snapshot ToolchainSnapshot
					if json.Unmarshal(file.Bytes, &snapshot) != nil || snapshot.NodeVersion != installation.Manifest().NodeVersion || snapshot.OSImageSHA256 == nil || *snapshot.OSImageSHA256 != installation.Digest() || len(snapshot.BrowserLaunchArgs) == 0 || len(snapshot.EnvAllowlist) == 0 {
						t.Fatal("candidate toolchain is not bound to its installation")
					}
				}
				if file.Path == "validation/sandbox-observation.json" {
					t.Fatal("attempt observations entered approval content")
				}
			}
			if !found {
				t.Fatal("candidate omitted requested rendering")
			}
			if snapshots != 1 {
				t.Fatalf("candidate carried %d toolchain snapshots; want 1", snapshots)
			}
		}
	})
	t.Run("declared local assets", func(t *testing.T) {
		renderer := newInstallationRenderer(installation, temporaryRoot)
		for _, scope := range []string{ReleaseScopeInternalReview, ReleaseScopeExternal} {
			input := fixtureTemplateAssetInputForScope(t, scope)
			rendered, reason, err := renderer.Render(context.Background(), input)
			if err != nil {
				t.Fatalf("native declared assets in %s: %s: %v (supervisor: %v)", scope, reason, err, errors.Unwrap(err))
			}
			assertTemplateAssetOutput(t, input, rendered)
			if scope == ReleaseScopeExternal && rendered.RenderBundle.Manifest.ExternalDeterminismSHA256 == nil {
				t.Fatal("external native images omitted fresh-attempt determinism evidence")
			}
		}
	})
	t.Run("declared local themes", func(t *testing.T) { assertNativeTemplateThemes(t, installation, temporaryRoot) })
	t.Run("external Mermaid bundles", func(t *testing.T) { testNativeExternalMermaid(t, installation, temporaryRoot) })
	entries, err := os.ReadDir(temporaryRoot)
	if err != nil || len(entries) != 0 {
		t.Fatal("renderer attempt cleanup incomplete")
	}
}

func testNativeExternalMermaid(t *testing.T, installation *renderprocess.Installation, temporaryRoot string) {
	renderer := newInstallationRenderer(installation, temporaryRoot)
	contract, _ := ResolveTemplateContract(DefaultTemplateID, DefaultTemplateVersion)
	model, digest, err := buildStructuredTestExportModel("00000000-0000-0000-0000-000000000001", fixtureSnapshotID,
		time.Date(2026, 4, 5, 12, 0, 0, 0, time.UTC), SourceBoundaryTokenPrefix+strings.Repeat("0", 64), ReleaseScopeExternal, nil,
		[]ExportField{
			{Path: "/incident/title", ContentClass: ContentClassDerivedAnalytic, Value: "Public timeline", DisclosurePartitionRefs: []string{"public"}},
			{Path: "/timeline/native-event", SourceFamily: "timeline_event", SourceRecordID: "native-event", SourceRecordType: "timeline_event", ContentClass: ContentClassSourceEvidence, Value: map[string]any{"capture_state": "rough", "value": "Observed"}, DisclosurePartitionRefs: []string{"public"}},
		})
	if err != nil {
		t.Fatal(err)
	}
	for _, count := range []int{1, 3} {
		t.Run(strconv.Itoa(count), func(t *testing.T) {
			candidate := contract
			candidate.Sections = append([]TemplateSection{}, contract.Sections...)
			candidate.Sections[0].DiagramDecls = []TemplateDiagramDeclaration{}
			for i := 1; i <= count; i++ {
				decl := fixtureTimelineDeclaration("flowchart", []string{"native-event"})
				decl.DeclID = "timeline-" + strconv.Itoa(i)
				candidate.Sections[0].DiagramDecls = append(candidate.Sections[0].DiagramDecls, decl)
			}
			request := CreateReleaseRequest{OutputKind: OutputKindMermaid, OutputOptions: fixtureOutputOptions(OutputKindMermaid, ReleaseScopeExternal), ReleaseScope: ReleaseScopeExternal, RedactionProfileID: ExternalRedactionProfileID, RedactionProfileVersion: DefaultRedactionProfileVersion}
			input := renderCandidateFixture(request, candidate, model, digest)
			rendered, reason, err := renderer.Render(context.Background(), input)
			if err != nil {
				t.Fatalf("external Mermaid: %s: %v (supervisor: %v)", reason, err, errors.Unwrap(err))
			}
			if err := validateRenderCandidateBinding(input, rendered); err != nil {
				t.Fatal(err)
			}
			sources, images := []string{}, []string{}
			for _, file := range rendered.RenderBundle.Files {
				switch file.Role {
				case renderBundleRoleSourceMermaid:
					sources = append(sources, file.Path)
				case renderBundleRoleRenderedSVG:
					images = append(images, strings.TrimSuffix(file.Path, ".svg")+".mmd")
					if len(file.Bytes) < 1000 || validateRenderedSVG(file.Bytes) != nil {
						t.Fatal("missing actual passive SVG output")
					}
				}
			}
			if len(sources) != count || len(images) != count || strings.Join(sources, "\n") != strings.Join(images, "\n") || rendered.RenderBundle.Manifest.ExternalDeterminismSHA256 == nil {
				t.Fatal("external bundle lost diagram membership or fresh determinism evidence")
			}
		})
	}
}

func TestReportingRenderStageAdmitsRealSVG(t *testing.T) {
	// This is cross-language adapter evidence. The native namespace boundary is
	// covered separately; this test must not be reported as packaged-sandbox proof.
	repository := checkout.Root(t)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	sources := []string{
		"flowchart TD\n  n0001[\"First\"]\n  n0002[\"Second\"]\n  n0001 -->|\"Edge\"| n0002\n",
		"flowchart LR\n  n0001[\"First\"]\n  n0002[\"Second\"]\n  n0003[\"Third\"]\n  n0001 -->|\"Edge A\"| n0002\n  n0001 -->|\"Edge B\"| n0003\n  n0002 -->|\"Edge C\"| n0003\n",
		"sequenceDiagram\n  participant p0001 as First\n  participant p0002 as Second\n  p0001->>p0002: Message\n",
	}
	//cartulary:reads contracts/reporting/fixtures/mermaid-source.v4.json
	data, err := os.ReadFile(checkout.Path(t, "contracts/reporting/fixtures/mermaid-source.v4.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Cases []struct {
			Diagram     reportingDiagramModel `json:"diagram"`
			SourceLines []string              `json:"source_lines"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	for _, vector := range fixture.Cases {
		source, err := serializeMermaidSource(vector.Diagram)
		if err != nil || string(source) != strings.Join(vector.SourceLines, "\n") {
			t.Fatalf("canonical source diverged: %v", err)
		}
		sources = append(sources, string(source))
	}
	for _, source := range sources {
		request := renderStageRequest{SchemaID: renderStageRequestSchema, Operation: "mermaid_svg", Source: source, AdmittedAt: "2026-04-05T12:00:00Z", IdentitySHA256: strings.Repeat("a", 64)}
		data := exerciseReportingStage(t, repository, node, request, "diagram.svg")
		if !bytes.Contains(data, []byte("First")) || !bytes.Contains(data, []byte("Second")) {
			t.Fatal("stage lost admitted content")
		}
	}
}

func TestReportingRenderStageAdmitsRealPDF(t *testing.T) {
	repository := checkout.Root(t)
	node, err := exec.LookPath("node")
	if err != nil {
		t.Fatal(err)
	}
	//cartulary:reads contracts/reporting/fixtures/slidev-source.v2.json
	data, err := os.ReadFile(checkout.Path(t, "contracts/reporting/fixtures/slidev-source.v2.json"))
	if err != nil {
		t.Fatal(err)
	}
	var fixture struct {
		Deck        reportingDeckModel `json:"deck"`
		Template    TemplateContract   `json:"template"`
		SourceLines []string           `json:"source_lines"`
	}
	if err := json.Unmarshal(data, &fixture); err != nil {
		t.Fatal(err)
	}
	source, err := serializeSlidevMarkdown(fixture.Deck, fixture.Template)
	if err != nil || string(source) != strings.Join(fixture.SourceLines, "\n") {
		t.Fatalf("canonical source diverged: %v", err)
	}
	pages := len(fixture.Deck.Slides)
	request := renderStageRequest{SchemaID: renderStageRequestSchema, Operation: "slidev_pdf", Source: string(source), AdmittedAt: "2026-04-05T12:00:00Z", IdentitySHA256: strings.Repeat("a", 64), ExpectedPages: &pages}
	first := exerciseReportingStage(t, repository, node, request, "deck.pdf")
	second := exerciseReportingStage(t, repository, node, request, "deck.pdf")
	if !bytes.Equal(first, second) {
		t.Fatal("isolated stage renders changed immutable admitted PDF bytes")
	}
}

func exerciseReportingStage(t *testing.T, repository, node string, request renderStageRequest, outputPath string) []byte {
	t.Helper()
	input, err := json.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	work := t.TempDir()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	//cartulary:reads packages/report-renderer packages/slide-kit pnpm-lock.yaml package.json
	command := exec.CommandContext(ctx, node, filepath.Join(repository, "packages/report-renderer/src/stage-main.ts"))
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := listener.Addr().(*net.TCPAddr).Port
	if err := listener.Close(); err != nil {
		t.Fatal(err)
	}
	command.Env = append(os.Environ(), "CARTULARY_RENDER_LOOPBACK_PORT="+strconv.Itoa(port))
	command.Dir = work
	command.Stdin = bytes.NewReader(input)
	command.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	command.Cancel = func() error { return syscall.Kill(-command.Process.Pid, syscall.SIGKILL) }
	command.WaitDelay = 2 * time.Second
	var output, diagnostic bytes.Buffer
	command.Stdout, command.Stderr = &output, &diagnostic
	err = command.Run()
	cancel()
	if err != nil {
		t.Fatalf("synthetic renderer stage: %v; %s", err, diagnostic.String())
	}
	data, err := os.ReadFile(filepath.Join(work, outputPath))
	if err != nil {
		t.Fatal(err)
	}
	result, err := admitRenderStageResult(request, output.Bytes(), map[string][]byte{outputPath: data})
	if err != nil {
		decoder := xml.NewDecoder(bytes.NewReader(data))
		for {
			token, decodeErr := decoder.Token()
			if decodeErr != nil {
				break
			}
			if element, ok := token.(xml.StartElement); ok {
				for _, attr := range element.Attr {
					if !svgAttributeAllowed(element.Name.Local, attr) {
						t.Logf("synthetic SVG rejected attribute: %s %s=%q", element.Name.Local, attr.Name.Local, attr.Value)
					}
				}
			}
		}
		t.Fatalf("actual renderer output failed independent admission: %v", err)
	}
	if result.Artifact.SHA256 != hashHex(data) {
		t.Fatal("stage lost byte binding")
	}
	return data
}

func TestReportingRenderStageRejectsUnboundOutputs(t *testing.T) {
	t.Run("local diagram assets", testStageAssetAdmission)
	request := renderStageRequest{SchemaID: renderStageRequestSchema, Operation: "mermaid_svg", Source: "synthetic source", AdmittedAt: "2026-04-05T12:00:00Z", IdentitySHA256: strings.Repeat("a", 64)}
	artifact := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><text>Safe</text></svg>`)
	result := renderStageResult{SchemaID: renderStageResultSchema, Operation: request.Operation, IdentitySHA256: request.IdentitySHA256, SourceSHA256: hashHex([]byte(request.Source)), AssetsSHA256: renderStageAssetsDigest(request.Assets), Artifact: renderStageArtifact{Path: "diagram.svg", MediaType: "image/svg+xml", Bytes: int64(len(artifact)), SHA256: hashHex(artifact)}, BrowserObservations: []renderStageObservation{{SchemaID: "render_sandbox_observation.v1", NetworkPolicyID: "render_sandbox_policy_v1", Stage: "mermaid_render", ObservationKind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, AttemptCount: 2, LoopbackPortRef: "render-loopback-1"}}}
	encode := func(value any) []byte {
		t.Helper()
		data, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	protocol := encode(result)
	files := map[string][]byte{"diagram.svg": artifact}
	if _, err := admitRenderStageResult(request, protocol, files); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*renderStageResult){
		func(r *renderStageResult) { r.SchemaID = "cartulary.reporting_render_stage_result.v1" },
		func(r *renderStageResult) { r.Operation = "slidev_pdf" },
		func(r *renderStageResult) { r.IdentitySHA256 = strings.Repeat("b", 64) },
		func(r *renderStageResult) { r.SourceSHA256 = strings.Repeat("b", 64) },
		func(r *renderStageResult) { r.AssetsSHA256 = strings.Repeat("b", 64) },
		func(r *renderStageResult) { r.Artifact.Path = "../diagram.svg" },
		func(r *renderStageResult) { r.Artifact.MediaType = "application/pdf" },
		func(r *renderStageResult) { r.Artifact.Bytes++ },
		func(r *renderStageResult) { r.Artifact.SHA256 = strings.Repeat("b", 64) },
		func(r *renderStageResult) { r.BrowserObservations = nil },
		func(r *renderStageResult) {
			r.BrowserObservations = append(r.BrowserObservations, r.BrowserObservations[0])
		},
		func(r *renderStageResult) { r.BrowserObservations[0].AttemptCount = 0 },
		func(r *renderStageResult) { r.BrowserObservations[0].Allowed = false },
		func(r *renderStageResult) { r.BrowserObservations[0].LoopbackPortRef = "unallocated" },
		func(r *renderStageResult) { r.BrowserObservations[0].Stage = "slidev_export" },
		func(r *renderStageResult) { r.BrowserObservations[0].NetworkPolicyID = "network_none" },
	} {
		var candidate renderStageResult
		if err := json.Unmarshal(protocol, &candidate); err != nil {
			t.Fatal(err)
		}
		change(&candidate)
		if _, err := admitRenderStageResult(request, encode(candidate), files); !errors.Is(err, errRenderStageProtocol) {
			t.Fatalf("admitted altered result: %v", err)
		}
	}
	for _, candidate := range [][]byte{
		append(append([]byte(nil), protocol...), []byte(`{}`)...),
		bytes.Replace(protocol, []byte(`"artifact":{`), []byte(`"artifact":{"path":"diagram.svg",`), 1),
		bytes.Replace(protocol, []byte(`"artifact":{`), []byte(`"artifact":{"unknown":true,`), 1),
		bytes.Replace(protocol, []byte(`"allowed":true`), []byte(`"allowed":null`), 1),
		bytes.Replace(protocol, []byte(`"attempt_count":2`), []byte(`"attempt_count":2e0`), 1),
	} {
		if _, err := admitRenderStageResult(request, candidate, files); !errors.Is(err, errRenderStageProtocol) {
			t.Fatalf("admitted malformed protocol: %v", err)
		}
	}
	for _, candidate := range []map[string][]byte{nil, {"diagram.svg": []byte("changed")}, {"diagram.svg": artifact, "undeclared": artifact}} {
		if _, err := admitRenderStageResult(request, protocol, candidate); !errors.Is(err, errRenderStageProtocol) {
			t.Fatalf("admitted unbound artifacts: %v", err)
		}
	}
	unsafe := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>void 0</script></svg>`)
	result.Artifact.Bytes, result.Artifact.SHA256 = int64(len(unsafe)), hashHex(unsafe)
	var validation *renderValidationError
	if _, err := admitRenderStageResult(request, encode(result), map[string][]byte{"diagram.svg": unsafe}); !errors.As(err, &validation) || validation.ReasonCode != "external_reference_in_rendered_output" {
		t.Fatalf("admitted unsafe digest-bound SVG: %v", err)
	}
	t.Run("native observations are independently mandatory", func(t *testing.T) {
		for _, observations := range [][]renderprocess.NetworkObservation{
			nil,
			{{Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, Count: 0}},
			{{Kind: "loopback_allowed", DestinationClass: "external", Allowed: true, Count: 1}},
			{{Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: false, Count: 1}},
			{{Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, Count: 1}, {Kind: "loopback_allowed", DestinationClass: "loopback", Allowed: true, Count: 1}},
		} {
			renderer := &Renderer{runtime: alteredRenderRuntime{change: func(result *renderprocess.Result) { result.NetworkObservations = observations }}}
			limits, err := resolveRenderLimits(nil)
			if err != nil {
				t.Fatal(err)
			}
			bytes, err := renderer.renderStage(context.Background(), request, limits)
			var failure *renderValidationError
			if len(bytes) != 0 || !errors.As(err, &failure) || failure.ReasonCode != "sandbox_observation_missing" {
				t.Fatalf("native evidence admitted: %v", err)
			}
		}
	})
	t.Run("supervisor failures return no publishable output", func(t *testing.T) {
		for _, test := range []struct {
			err             error
			failure, reason string
		}{
			{context.Canceled, "render_canceled", "render_canceled"},
			{context.DeadlineExceeded, "render_timeout", "render_timeout"},
			{errors.Join(context.Canceled, renderprocess.ErrCleanup), "security_sandbox_violation", "partial_output_cleanup_failed"},
			{&renderprocess.NetworkError{Kind: "loopback_blocked"}, "security_sandbox_violation", "loopback_not_declared"},
			{&renderprocess.NetworkError{Kind: "outbound_blocked"}, "remote_asset_reference", "outbound_request_observed"},
			{renderprocess.ErrStart, "security_sandbox_violation", "render_runtime_unavailable"},
		} {
			renderer := &Renderer{runtime: alteredRenderRuntime{runErr: test.err}}
			limits, err := resolveRenderLimits(nil)
			if err != nil {
				t.Fatal(err)
			}
			bytes, err := renderer.renderStage(context.Background(), request, limits)
			var failure *renderValidationError
			if len(bytes) != 0 || !errors.As(err, &failure) || failure.FailureCode != test.failure || failure.ReasonCode != test.reason {
				t.Fatalf("classified output: %v", err)
			}
		}
	})
}

func testStageAssetAdmission(t *testing.T) {
	if templateAssetURL("assets/image/café !'()*+$&=.png") != "assets/image/caf%C3%A9%20%21%27%28%29%2A%2B%24%26%3D.png" {
		t.Fatal("asset URL does not preserve exact octets")
	}
	pack := fixtureTemplateAssetPack(t)
	image := renderStageAsset{Path: pack.Manifest.Assets[0].BundlePath, MediaType: "image/png", Bytes: pack.Files[0].Bytes, SHA256: pack.Manifest.Assets[0].SHA256}
	if validateRenderStageAssets(renderStageRequest{Operation: "slidev_pdf", Assets: []renderStageAsset{image}}) != nil {
		t.Fatal("binary PNG transport rejected")
	}
	svg := `<svg xmlns="http://www.w3.org/2000/svg"><text>é</text></svg>`
	asset := renderStageAsset{Path: "diagrams/a.svg", MediaType: "image/svg+xml", Bytes: []byte(svg), SHA256: hashHex([]byte(svg))}
	request := renderStageRequest{SchemaID: renderStageRequestSchema, Operation: "slidev_pdf", Assets: []renderStageAsset{asset}}
	if validateRenderStageAssets(request) != nil {
		t.Fatal("valid local asset rejected")
	}
	if renderStageAssetsDigest(request.Assets) != hashHex([]byte("cartulary.reporting_render_assets.v2\x0014:diagrams/a.svg13:image/svg+xml"+"61:"+svg)) {
		t.Fatal("asset framing differs")
	}
	for _, path := range []string{"../a.svg", "diagrams/../a.svg", "/diagrams/a.svg", "diagrams/a.svg?x", `diagrams\a.svg`, "diagrams/../../secret"} {
		bad := request
		bad.Assets = []renderStageAsset{{Path: path, MediaType: "image/svg+xml", Bytes: []byte(svg), SHA256: asset.SHA256}}
		if validateRenderStageAssets(bad) == nil {
			t.Fatal("asset escaped fixed directory")
		}
	}
	for _, content := range []string{`<svg xmlns="http://www.w3.org/2000/svg"><script>bad</script></svg>`, `<svg xmlns="http://www.w3.org/2000/svg"><image href="https://invalid.test"/></svg>`} {
		bad := request
		bad.Assets = []renderStageAsset{{Path: asset.Path, MediaType: "image/svg+xml", Bytes: []byte(content), SHA256: hashHex([]byte(content))}}
		if validateRenderStageAssets(bad) == nil {
			t.Fatal("active SVG reached stage")
		}
	}
	bad := request
	bad.Assets = []renderStageAsset{asset, asset}
	if validateRenderStageAssets(bad) == nil {
		t.Fatal("duplicate asset accepted")
	}
	bad = request
	bad.Operation = "mermaid_svg"
	if validateRenderStageAssets(bad) == nil {
		t.Fatal("Mermaid accepted local assets")
	}
	bad = request
	bad.Assets = []renderStageAsset{{Path: asset.Path, MediaType: "image/svg+xml", Bytes: []byte(svg), SHA256: strings.Repeat("0", 64)}}
	if validateRenderStageAssets(bad) == nil {
		t.Fatal("asset digest not enforced")
	}
}
