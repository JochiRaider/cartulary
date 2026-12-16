package reportcomposition

import (
	"bytes"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/textcontract"
)

func TestCompositionRenderSourceAdmission_Unit(t *testing.T) {
	for _, ref := range []string{"public", "internal_only", "party:é", "party:" + strings.Repeat("p", 128)} {
		if !textcontract.ValidAuthoredPartitionRef(ref) {
			t.Fatal("valid authored partition rejected", ref)
		}
	}
	for _, ref := range []string{"", "internal", "blocked", "public ", "party:", "party:a/b", "party:a:b", "party:a\\b", "party:a#b", "party:a\u2003b", "party:a\u0085b", "party:" + strings.Repeat("p", 129)} {
		raw, _ := json.Marshal([]any{map[string]any{"authored_text_id": "text", "text_role": "authored_text", "body": "Text", "disclosure_partition_ref": ref}})
		if textcontract.ValidAuthoredPartitionRef(ref) || validateDraft(json.RawMessage(`[]`), json.RawMessage(`[]`), raw).Valid {
			t.Fatal("invalid authored partition admitted", ref)
		}
	}
	record := resourceRecord{CompositionID: uuid.New(), IncidentID: uuid.New(), TemplateID: "template", TemplateVersion: "1", DraftVersion: 3, Draft: storedDraft(`[]`, `[]`, `[]`)}
	raw, digest, err := canonicalComposition(record, 2)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := DecodeRenderSource(raw)
	if err != nil || decoded.SchemaID != CompositionSchemaID || decoded.CompositionSHA256 == nil || *decoded.CompositionSHA256 != digest {
		t.Fatalf("immutable source: %#v %v", decoded, err)
	}
	version := &versionRecord{CanonicalComposition: raw, CompositionSHA256: digest, CompositionVersion: 2}
	for _, kind := range []string{"draft", "version"} {
		var selected *versionRecord
		if kind == "version" {
			selected = version
		}
		preview, _, _, _, err := previewSource(record, selected, PreviewRequest{SourceKind: kind})
		if err != nil {
			t.Fatal(err)
		}
		got, err := DecodeRenderSource(preview)
		if err != nil || got.SourceKind != kind || (got.DraftVersion != nil) != (kind == "draft") {
			t.Fatalf("preview source: %#v %v", got, err)
		}
		// A draft carries no immutable digest, and a version's must match.
		object, _ := decodeCompositionObject(preview)
		want := CodeSourceInvalid
		if kind == "draft" {
			object["composition_sha256"] = digest
		} else {
			object["composition_sha256"] = strings.Repeat("f", 64)
			want = CodeDigestMismatch
		}
		assertRenderSourceRejects(t, resealRenderSource(t, object, "preview_source_sha256"), want)
	}
	// Each entry point reads only its own schema (G-40): a preview source is
	// no composition document, and a composition document no preview source.
	preview, _, _, _, err := previewSource(record, nil, PreviewRequest{SourceKind: "draft"})
	if err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"version reader on a preview source": func() error { _, err := decodeVersionSource(preview, nil); return err }(),
		"preview reader on a version":        func() error { _, err := DecodePreviewSource(raw); return err }(),
	} {
		var invalid *RenderSourceError
		if !errors.As(err, &invalid) || invalid.Code != CodeSchemaInvalid || invalid.field != "schema_id" {
			t.Errorf("%s: %v, want composition_schema_invalid at schema_id", name, err)
		}
	}
	if _, err := DecodePreviewSource(preview); err != nil {
		t.Fatalf("preview reader on a preview source: %v", err)
	}
	for name, change := range map[string]func(map[string]any){
		"unknown member":            func(o map[string]any) { o["future"] = true },
		"missing schema":            func(o map[string]any) { delete(o, "schema_id") },
		"retired schema":            func(o map[string]any) { o["schema_id"] = "cartulary.report_composition.v0" },
		"missing required nullable": func(o map[string]any) { delete(o, "authored_against_snapshot_id") },
		"null arrays":               func(o map[string]any) { o["deck_ops"] = nil },
		"null array item":           func(o map[string]any) { o["deck_ops"] = []any{nil} },
		"invalid identifier":        func(o map[string]any) { o["template_id"] = "outside/path" },
		"version alias":             func(o map[string]any) { o["composition_version"] = "latest" },
		"version null":              func(o map[string]any) { o["composition_version"] = nil },
		"unknown operation field": func(o map[string]any) {
			o["deck_ops"] = []any{map[string]any{"op_id": "op", "op_kind": "exclude_section", "on_unresolved": "fail", "payload": map[string]any{}, "ignored": "secret"}}
		},
		"unknown authored field": func(o map[string]any) {
			o["authored_texts"] = []any{map[string]any{"authored_text_id": "text", "text_role": "authored_text", "body": "safe", "disclosure_partition_ref": "internal_only", "ignored": "secret"}}
		},
	} {
		t.Run(name, func(t *testing.T) {
			o, _ := decodeCompositionObject(raw)
			change(o)
			assertRenderSourceRejects(t, resealRenderSource(t, o, "composition_sha256"), CodeSchemaInvalid)
		})
	}
	for _, altered := range []struct {
		raw  []byte
		want ValidationCode
	}{
		{append([]byte(" "), raw...), CodeSchemaInvalid},
		{bytes.Replace(raw, []byte(digest), []byte(strings.Repeat("0", 64)), 1), CodeDigestMismatch},
		{bytes.Replace(raw, []byte(`"deck_ops":[]`), []byte(`"deck_ops":[],"deck_ops":[]`), 1), CodeSchemaInvalid},
		{bytes.Replace(raw, []byte(`"deck_ops":[]`), []byte(`"deck_ops":[{"op_id":"x","op_id":"y"}]`), 1), CodeSchemaInvalid},
		{[]byte(`null`), CodeSchemaInvalid},
		{[]byte(`[]`), CodeSchemaInvalid},
	} {
		assertRenderSourceRejects(t, altered.raw, altered.want)
	}
	t.Run("every member NFC bodies and opaque identifiers", func(t *testing.T) {
		draft := record
		draft.Draft = storedDraft(`[{"op_id":"op","op_kind":"override_title","on_unresolved":"fail","payload":{"section_anchor":{"anchor_kind":"section_anchor","template_section_decl_id":"mermaid-section","expansion_key":null},"authored_text_ref":"text"}}]`,
			`[`+testGraphDecl+`]`,
			`[{"authored_text_id":"text","text_role":"title_override","body":"Café","disclosure_partition_ref":"internal_only"}]`)
		first, _, err := canonicalComposition(draft, 2)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := DecodeRenderSource(first); err != nil {
			t.Fatal(err)
		}
		// REQ-RC-019b: an item carries every member; none is supplied by
		// default, and a stored body is already NFC.
		for name, omitted := range map[string]resourceRecord{
			"on_unresolved":    withDraft(draft, `"on_unresolved":"fail",`, ``),
			"replaces_decl_id": withDraft(draft, `"replaces_decl_id":null,`, ``),
			"label_overrides":  withDraft(draft, `"label_overrides":[],`, ``),
			"layout_mode":      withDraft(draft, `"layout_mode":"auto",`, ``),
			"layout":           withDraft(draft, `,"layout":null`, ``),
			"NFD body":         withDraft(draft, "Café", "Cafe\u0301"),
		} {
			if _, _, err := canonicalComposition(omitted, 2); !errors.As(err, new(*RenderSourceError)) || err.(*RenderSourceError).Code != CodeSchemaInvalid {
				t.Fatalf("%s: stored draft admitted or refused with another code: %v", name, err)
			}
		}
		for name, mutate := range map[string]func(map[string]any){
			"selection unknown":         func(o map[string]any) { o["selection_rule"].(map[string]any)["future"] = "secret" },
			"selection null array":      func(o map[string]any) { o["selection_rule"].(map[string]any)["edge_refs"] = nil },
			"selection source mismatch": func(o map[string]any) { o["diagram_source_kind"] = "timeline"; o["source_graph_view_id"] = nil },
			"null layout mode":          func(o map[string]any) { o["layout_mode"] = nil },
			"missing member":            func(o map[string]any) { delete(o, "label_overrides") },
			"unknown diagram kind":      func(o map[string]any) { o["diagram_kind"] = "future" },
		} {
			t.Run(name, func(t *testing.T) {
				object, _ := decodeCompositionObject(first)
				mutate(object["diagram_decls"].([]any)[0].(map[string]any))
				assertRenderSourceRejects(t, resealRenderSource(t, object, "composition_sha256"), CodeSchemaInvalid)
			})
		}
		object, _ := decodeCompositionObject(first)
		object["authored_texts"].([]any)[0].(map[string]any)["body"] = "Cafe\u0301"
		assertRenderSourceRejects(t, resealRenderSource(t, object, "composition_sha256"), CodeSchemaInvalid)
	})
}

// withDraft replaces the first occurrence of old in the stored draft's text.
func withDraft(record resourceRecord, old, replacement string) resourceRecord {
	record.Draft = json.RawMessage(strings.Replace(string(record.Draft), old, replacement, 1))
	return record
}

func resealRenderSource(t *testing.T, object map[string]any, digestMember string) []byte {
	t.Helper()
	delete(object, digestMember)
	base, err := canonicalJSON(object)
	if err != nil {
		t.Fatal(err)
	}
	object[digestMember] = hashHex(base)
	sealed, err := canonicalJSON(object)
	if err != nil {
		t.Fatal(err)
	}
	return sealed
}

// assertRenderSourceRejects requires the exact code, so a rewrite of the
// reader cannot pass a case by failing it for another reason.
func assertRenderSourceRejects(t *testing.T, raw []byte, want ValidationCode) {
	t.Helper()
	_, err := DecodeRenderSource(raw)
	var sourceErr *RenderSourceError
	if !errors.As(err, &sourceErr) || sourceErr.Code != want || strings.Contains(err.Error(), "secret") {
		t.Fatalf("expected %s, got %v", want, err)
	}
}
