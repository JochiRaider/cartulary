package reportcomposition

import (
	"bytes"
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// TestCompositionViewsFollowTheirTables_Unit holds each route view to its
// NLSpec table, transcribed here, and to the byte order a replayed receipt is
// written in.
func TestCompositionViewsFollowTheirTables_Unit(t *testing.T) {
	tables := []struct {
		name    string
		view    any
		members []string
	}{
		{"Table 6-G resource view", resourceView{}, []string{
			"composition_id", "incident_id", "template_id", "template_version", "draft_version",
			"authored_against_snapshot_id", "deck_ops", "diagram_decls", "authored_texts",
			"latest_composition_version", "release_bound_versions", "retired_at",
		}},
		{"REQ-RC-034a list page", listView{}, []string{"composition_resources"}},
		{"REQ-RC-034a list item", listItemView{}, []string{
			"composition_id", "incident_id", "template_id", "template_version", "draft_version",
			"authored_against_snapshot_id", "latest_composition_version", "release_bound_versions", "retired_at",
		}},
		{"Table 6-H version view", versionView{}, []string{
			"composition_id", "composition_version", "composition_sha256", "canonical_composition",
			"created_at", "release_bound",
		}},
		{"Table 6-I preview view", previewView{}, []string{
			"preview_attempt_id", "render_attempt_id", "incident_id", "composition_id", "source_kind",
			"draft_version", "composition_version", "preview_source_sha256", "composition_sha256",
			"snapshot_id", "derivation_version", "template_id", "template_version", "redaction_profile_id",
			"redaction_profile_version", "redaction_profile_sha256", "render_environment_profile_id",
			"output_kind", "output_options", "recipient_partition_refs", "graph_projection_refs", "release_scope",
		}},
		{"Table 12-C validation summary", validationSummary{}, []string{
			"validation_scope", "valid", "stage", "issues", "issue_count", "composition_id",
			"composition_version", "composition_sha256",
		}},
		{"Table 12-D validation issue", compositionIssue{}, []string{
			"severity", "code", "message_key", "safe_details",
		}},
	}
	for _, table := range tables {
		viewType := reflect.TypeOf(table.view)
		declared := make([]string, 0, viewType.NumField())
		for i := range viewType.NumField() {
			tag := viewType.Field(i).Tag.Get("json")
			// No option: every member is written, null included.
			if tag == "" || strings.Contains(tag, ",") {
				t.Errorf("%s: field %s has tag %q", table.name, viewType.Field(i).Name, tag)
			}
			declared = append(declared, tag)
		}
		if !slices.IsSorted(declared) {
			t.Errorf("%s: members are not declared in byte order: %v", table.name, declared)
		}
		if want := slices.Sorted(slices.Values(table.members)); !slices.Equal(declared, want) {
			t.Errorf("%s: members = %v, want %v", table.name, declared, want)
		}
	}

	// A view written fresh and the same view decoded from its receipt and
	// written again are the same bytes.
	version := int64(3)
	digest := strings.Repeat("a", 64)
	digestComposition := uuid.New()
	retired := time.Date(2026, 12, 15, 1, 2, 3, 4000, time.UTC)
	decl, err := canonicaljson.DecodeStrict([]byte(testGraphDecl))
	if err != nil {
		t.Fatal(err)
	}
	draft, err := admitDraft([]any{}, []any{decl}, []any{})
	if err != nil {
		t.Fatal(err)
	}
	record := resourceRecord{
		CompositionID: uuid.New(), IncidentID: uuid.New(), TemplateID: "template", TemplateVersion: "1",
		DraftVersion: 9007199254740991, Draft: draft, LatestCompositionVersion: &version, RetiredAt: &retired,
	}
	resource, err := newResourceView(record, []int64{1, 2})
	if err != nil || !bytes.Equal(storedDraft(string(resource.DeckOps), string(resource.DiagramDecls), string(resource.AuthoredTexts)), draft) {
		t.Fatalf("resource view = %#v, %v: want the stored arrays as stored", resource, err)
	}
	// G-36: a stored draft that is not one object of the three arrays has no
	// view.
	// G-43 (a): the view reads it with the one strict reader, so a repeated
	// member or a member that is not an array has no view either.
	for _, stored := range []string{`[]`, `{"deck_ops":[],"diagram_decls":[]}`, `{"authored_texts":[],"deck_ops":[],"diagram_decls":[],"other":[]}`, `{"authored_texts":[]`,
		`{"authored_texts":[],"authored_texts":[],"deck_ops":[],"diagram_decls":[]}`, `{"authored_texts":{},"deck_ops":[],"diagram_decls":[]}`, `{"authored_texts":[-0],"deck_ops":[],"diagram_decls":[]}`} {
		unreadable := record
		unreadable.Draft = json.RawMessage(stored)
		if _, err := newResourceView(unreadable, nil); err == nil {
			t.Errorf("a stored draft %s has a view", stored)
		}
	}
	views := []any{
		resource,
		newVersionView(versionRecord{CompositionID: uuid.New(), CompositionVersion: version, CompositionSHA256: digest, CanonicalComposition: json.RawMessage(`{"a":1}`), CreatedAt: retired}, true),
		newPreviewView(PreviewRenderSource{
			PreviewAttemptID: uuid.New(), RenderAttemptID: uuid.New(), IncidentID: uuid.New(), CompositionID: uuid.New(),
			SourceKind: sourceKindVersion, CompositionVersion: &version, CompositionSHA256: &digest, PreviewSourceSHA256: digest,
			OutputKind: "slidev", OutputOptions: json.RawMessage(`{}`), RecipientPartitionRefs: json.RawMessage(`[]`), GraphProjectionRefs: json.RawMessage(`[]`),
		}),
		findingsSummary(&digestComposition, []compositionFinding{issue(CodeDigestMismatch, safeDetails{compositionID: digestComposition.String()})}),
	}
	for _, view := range views {
		fresh, err := json.Marshal(view)
		if err != nil {
			t.Fatal(err)
		}
		decoder := json.NewDecoder(bytes.NewReader(fresh))
		decoder.UseNumber()
		var receipt any
		if err := decoder.Decode(&receipt); err != nil {
			t.Fatal(err)
		}
		replayed, err := json.Marshal(receipt)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(fresh, replayed) {
			t.Errorf("%T replays differently:\n%s\n%s", view, fresh, replayed)
		}
	}
}
