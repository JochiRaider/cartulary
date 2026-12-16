package reportcomposition

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

// TestCompositionDocumentRules_Unit gives each local rule of §§9 and 10 a
// rejecting witness next to its accepted boundary: manual layout (Tables
// 10-D to 10-H, REQ-RC-063b to 063d), source kinds (REQ-RC-062), replacement
// (REQ-RC-061) and authored bodies and placeholders (REQ-RC-054 to 057). A
// rejecting case names the one code every issue it raises carries.
func TestCompositionDocumentRules_Unit(t *testing.T) {
	validate := func(decls, texts string) validationSummary {
		return validateDraft(json.RawMessage(`[]`), json.RawMessage(`[`+decls+`]`), json.RawMessage(`[`+texts+`]`))
	}
	expect := func(name, want, decls, texts string) {
		t.Helper()
		summary := validate(decls, texts)
		codes := make([]string, 0, len(summary.Issues))
		for _, issue := range summary.Issues {
			codes = append(codes, issue.Code)
		}
		if want == "" {
			if !summary.Valid {
				t.Errorf("%s: rejected a valid draft: %v", name, codes)
			}
			return
		}
		if summary.Valid || len(codes) == 0 || slices.ContainsFunc(codes, func(code string) bool { return code != want }) {
			t.Errorf("%s: issues %v, want only %s", name, codes, want)
		}
	}
	layout := func(old, replacement string) string {
		if !strings.Contains(testManualLayout, old) {
			t.Fatalf("layout fixture has no %q", old)
		}
		return testManualDecl(strings.Replace(testManualLayout, old, replacement, 1))
	}
	waypoints := func(count int) string {
		points := make([]string, count)
		for index := range points {
			points[index] = fmt.Sprintf(`{"x":%d,"y":1}`, index)
		}
		return layout(`"target_ref":"f","route_kind":"polyline","waypoints":[]`, `"target_ref":"f","route_kind":"polyline","waypoints":[`+strings.Join(points, ",")+`]`)
	}

	// Tables 10-D to 10-H and REQ-RC-063d: shape, bounds and order. The
	// fixture already sits on the bounds: node b ends at the width and
	// height, and waypoint e lies on the far corner.
	expect("manual layout", "", testManualDecl(testManualLayout), "")
	expect("coordinate space at its maximum", "", layout(`"width":100,"height":100}`, `"width":10000,"height":10000}`), "")
	expect("32 waypoints", "", waypoints(32), "")
	for name, decl := range map[string]string{
		"layout schema":             layout(`composition_diagram_layout.v1`, `composition_diagram_layout.v2`),
		"layout unknown member":     layout(`"coordinate_space"`, `"grid":1,"coordinate_space"`),
		"coordinate unit":           layout(`"unit":"css_px"`, `"unit":"pt"`),
		"coordinate origin":         layout(`"origin":"top_left"`, `"origin":"center"`),
		"coordinate width zero":     layout(`"width":100,"height":100}`, `"width":0,"height":100}`),
		"coordinate above maximum":  layout(`"width":100,"height":100}`, `"width":10001,"height":100}`),
		"node beyond the width":     layout(`"target_ref":"b","x":50`, `"target_ref":"b","x":51`),
		"node beyond the height":    layout(`"target_ref":"b","x":50,"y":50`, `"target_ref":"b","x":50,"y":51`),
		"node negative":             layout(`"target_ref":"a","x":0`, `"target_ref":"a","x":-1`),
		"node fractional":           layout(`"target_ref":"a","x":0`, `"target_ref":"a","x":0.5`),
		"node zero width":           layout(`"target_ref":"a","x":0,"y":0,"width":10`, `"target_ref":"a","x":0,"y":0,"width":0`),
		"node unknown member":       layout(`"target_ref":"a",`, `"target_ref":"a","z":1,`),
		"nodes out of order":        layout(`"target_ref":"a"`, `"target_ref":"c"`),
		"route kind":                layout(`"target_ref":"e","route_kind":"polyline"`, `"target_ref":"e","route_kind":"spline"`),
		"33 waypoints":              waypoints(33),
		"waypoint beyond the width": layout(`{"x":100,"y":100}`, `{"x":101,"y":100}`),
		"waypoint negative":         layout(`{"x":100,"y":100}`, `{"x":-1,"y":100}`),
		"waypoint unknown member":   layout(`{"x":100,"y":100}`, `{"x":100,"y":100,"z":1}`),
		"routes out of order":       layout(`"target_ref":"e"`, `"target_ref":"g"`),
		"manual without layout":     testManualDecl(`null`),
		"manual sequence diagram":   strings.Replace(testManualDecl(testManualLayout), `"diagram_kind":"flowchart"`, `"diagram_kind":"sequence"`, 1),
		"auto with a layout":        strings.Replace(testGraphDecl, `"layout_mode":"auto","layout":null`, `"layout_mode":"auto","layout":`+testManualLayout, 1),
	} {
		expect(name, "diagram_layout_invalid", decl, "")
	}
	expect("duplicate node target", "diagram_layout_duplicate_target", layout(`"target_ref":"b"`, `"target_ref":"a"`), "")
	expect("duplicate route target", "diagram_layout_duplicate_target", layout(`"target_ref":"f"`, `"target_ref":"e"`), "")
	expect("empty node target", "diagram_layout_unknown_target", layout(`"target_ref":"a"`, `"target_ref":""`), "")
	expect("empty route target", "diagram_layout_unknown_target", layout(`"target_ref":"e"`, `"target_ref":""`), "")
	expect("layout mode outside its values", "composition_schema_invalid", strings.Replace(testGraphDecl, `"layout_mode":"auto"`, `"layout_mode":"custom"`, 1), "")

	// REQ-RC-062: a timeline declaration has no graph view and selects with
	// timeline_sequence; a graph declaration names its view.
	expect("timeline declaration", "", testTimelineDecl, "")
	expect("timeline with a graph view", "composition_schema_invalid", strings.Replace(testTimelineDecl, `"source_graph_view_id":null`, `"source_graph_view_id":"mermaid-view"`, 1), "")
	expect("timeline with a graph rule", "composition_schema_invalid", strings.Replace(testTimelineDecl, testTimelineRule, testExplicitRefsRule, 1), "")
	expect("graph without a view", "composition_schema_invalid", strings.Replace(testGraphDecl, `"source_graph_view_id":"mermaid-view"`, `"source_graph_view_id":null`, 1), "")
	expect("graph with a timeline rule", "composition_schema_invalid", strings.Replace(testGraphDecl, testExplicitRefsRule, testTimelineRule, 1), "")
	expect("future source kind", "composition_schema_invalid", strings.Replace(testGraphDecl, `"diagram_source_kind":"graph"`, `"diagram_source_kind":"template_static"`, 1), "")
	expect("graph and timeline declarations together", "", testGraphDecl+`,`+testTimelineDecl, "")

	// REQ-RC-061: a replacement keeps its decl_id; template ownership is
	// Reporting's to resolve.
	expect("replacement under the same id", "", strings.Replace(testGraphDecl, `"replaces_decl_id":null`, `"replaces_decl_id":"diagram"`, 1), "")
	expect("replacement under another id", "composition_replacement_target_missing", strings.Replace(testGraphDecl, `"replaces_decl_id":null`, `"replaces_decl_id":"other"`, 1), "")

	// REQ-RC-054 and REQ-RC-056: bodies are non-blank, hold no NUL, CR, TAB,
	// C0 or C1 control, and hold LF only where the role allows it.
	text := func(role, body string) string {
		encoded, _ := json.Marshal(body)
		return `{"authored_text_id":"t","text_role":"` + role + `","body":` + string(encoded) + `,"disclosure_partition_ref":"internal_only"}`
	}
	for _, role := range []struct{ role, code string }{
		{"title_override", "authored_title_limit_exceeded"},
		{"authored_text", "authored_text_limit_exceeded"},
		{"speaker_notes", "authored_text_limit_exceeded"},
	} {
		expect(role.role+" plain", "", "", text(role.role, "Plain <text> & \"quotes\" é"))
		for name, body := range map[string]string{"empty": "", "blank": "   ", "CR": "a\rb", "TAB": "a\tb", "NUL": "a\u0000b", "C0": "a\u0001b", "DEL": "a\u007fb", "C1": "a\u0085b"} {
			expect(role.role+" "+name, role.code, "", text(role.role, body))
		}
		if role.role == "title_override" {
			expect("title_override LF", role.code, "", text(role.role, "a\nb"))
		} else {
			expect(role.role+" LF", "", "", text(role.role, "a\nb"))
		}
	}

	// REQ-RC-057: the placeholder grammar is checked locally; whether a
	// subject resolves is Reporting's to decide.
	// Composition and Reporting share one scanner, so an interior that is
	// only whitespace is non-empty here as it is at render.
	for _, body := range []string{"See {{subject:host-1}}.", "{{subject:a}}{{subject:b}}", "Not a placeholder: {subject:a} and {{subject }}", "See {{subject: }}."} {
		expect("placeholder "+body, "", "", text("authored_text", body))
		if err := textcontract.ScanSubjectPlaceholders(body, nil, nil); err != nil {
			t.Errorf("shared scanner refused %q: %v", body, err)
		}
	}
	for _, body := range []string{"See {{subject:}}.", "See {{subject:host-1", "{{subject:a}} then {{subject:", "See {{subject:a}"} {
		expect("placeholder "+body, "authored_subject_ref_unresolved", "", text("authored_text", body))
		if err := textcontract.ScanSubjectPlaceholders(body, nil, nil); !errors.Is(err, textcontract.ErrSubjectPlaceholder) {
			t.Errorf("shared scanner admitted %q: %v", body, err)
		}
	}

	// REQ-RC-062: a member that would carry raw source or graph content is
	// reported once, as raw_generated_source_invalid, wherever it sits in a
	// declaration.
	for name, decl := range map[string]string{
		"top level":         strings.Replace(testGraphDecl, `"decl_id":"diagram",`, `"decl_id":"diagram","mermaid":"graph TD",`, 1),
		"in selection rule": strings.Replace(testGraphDecl, `"rule_id":"explicit_refs",`, `"rule_id":"explicit_refs","raw_graph_query":"MATCH",`, 1),
		"in layout":         layout(`"schema_id":"composition_diagram_layout.v1",`, `"schema_id":"composition_diagram_layout.v1","nodes":[],`),
		"in label target":   strings.Replace(testGraphDecl, `"label_overrides":[]`, `"label_overrides":[{"target":{"target_kind":"vertex","ref":"a","raw_html":"<b>"},"label":"A"}]`, 1),
	} {
		expect("raw source "+name, "raw_generated_source_invalid", decl, "")
		if summary := validate(decl, ""); len(summary.Issues) != 1 {
			t.Errorf("raw source %s: %d issues, want one", name, len(summary.Issues))
		}
	}

	// REQ-RC-019b: every item member is required; a missing one is a schema
	// defect, never a default.
	for _, member := range []string{`"replaces_decl_id":null,`, `"label_overrides":[],`, `"layout_mode":"auto",`, `,"layout":null`} {
		expect("omitted "+member, "composition_schema_invalid", strings.Replace(testGraphDecl, member, "", 1), "")
	}
}

// TestCompositionSourcesReportAlike_Unit holds one defective document as a
// draft, as an immutable version and inline, and requires the same issues
// from all three (RC-AC-VALID-002).
func TestCompositionSourcesReportAlike_Unit(t *testing.T) {
	texts := `[{"authored_text_id":"title","text_role":"title_override","body":"two\nlines","disclosure_partition_ref":"internal_only"},{"authored_text_id":"notes","text_role":"speaker_notes","body":"{{subject:","disclosure_partition_ref":"internal_only"}]`
	decls := `[` + strings.Replace(testGraphDecl, `"replaces_decl_id":null`, `"replaces_decl_id":"other"`, 1) + `]`
	record := resourceRecord{CompositionID: uuid.New(), IncidentID: uuid.New(), TemplateID: "template", TemplateVersion: "1", DraftVersion: 1, Draft: storedDraft(`[]`, decls, texts)}
	draft := validationSummaryForResource(record)
	if draft.Valid || len(draft.Issues) != 3 {
		t.Fatalf("draft summary: %#v", draft)
	}
	// A version of the same document, sealed as freeze would seal a valid
	// one, and the same bytes inline.
	valid := record
	valid.Draft = storedDraft(`[]`, `[]`, `[]`)
	sealed, _, err := canonicalComposition(valid, 1)
	if err != nil {
		t.Fatal(err)
	}
	object, _ := decodeCompositionObject(sealed)
	_, object["diagram_decls"], object["authored_texts"] = storedDraftArrays(record.Draft)
	raw := resealRenderSource(t, object, "composition_sha256")
	digest, _ := compositionDigest(raw)
	version := validationSummaryForVersion(record, versionRecord{CompositionID: record.CompositionID, CompositionVersion: 1, CompositionSHA256: digest, CanonicalComposition: raw})
	inline := validateInlineComposition(record, raw)
	for name, summary := range map[string]validationSummary{"version": version, "inline": inline} {
		if !reflect.DeepEqual(summary.Issues, draft.Issues) || !reflect.DeepEqual(summary.Stage, draft.Stage) || summary.Valid {
			t.Errorf("%s summary differs from the draft's:\n%#v\n%#v", name, summary.Issues, draft.Issues)
		}
	}
}
