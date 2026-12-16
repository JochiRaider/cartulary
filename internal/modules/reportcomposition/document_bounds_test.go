package reportcomposition

import (
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// TestCompositionDocumentBounds_Unit holds each Table 6-G1 bound and the
// canonical draft bound (REQ-RC-034b). A request at a bound passes the
// bounds; one item over it is refused with composition_limit_exceeded,
// naming the member's path and the bound, before the document reader judges
// that member: the items here are empty objects the reader would refuse. The
// canonical draft bound names no member, only the bound (SP-16).
func TestCompositionDocumentBounds_Unit(t *testing.T) {
	items := func(n int) string {
		return "[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"
	}
	refused := func(t *testing.T, answer *httpapi.APIError, field string, limit int) {
		t.Helper()
		if answer == nil {
			t.Fatalf("over the bound of %q: admitted", field)
		}
		named, hasField := answer.Details["field"]
		if answer.Status != 400 || answer.Code != "invalid_request" || answer.Details["validation_code"] != "composition_limit_exceeded" ||
			hasField != (field != "") || (hasField && named != field) || answer.Details["limit"] != limit {
			t.Fatalf("over the bound of %q: %#v", field, answer)
		}
	}
	for _, bound := range []struct {
		field    string
		limit    int
		document func(string) string // the document members with the bounded array
	}{
		{"deck_ops", 1000, func(a string) string { return `"deck_ops":` + a }},
		{"diagram_decls", 100, func(a string) string { return `"diagram_decls":` + a }},
		{"authored_texts", 1000, func(a string) string { return `"authored_texts":` + a }},
		{"deck_ops[0].payload.section_anchors", 500, func(a string) string { return `"deck_ops":[{"payload":{"section_anchors":` + a + `}}]` }},
		{"deck_ops[0].payload.label_overrides", 1000, func(a string) string { return `"deck_ops":[{"payload":{"label_overrides":` + a + `}}]` }},
		{"diagram_decls[0].label_overrides", 1000, func(a string) string { return `"diagram_decls":[{"label_overrides":` + a + `}]` }},
		{"diagram_decls[0].layout.node_positions", 1000, func(a string) string { return `"diagram_decls":[{"layout":{"node_positions":` + a + `}}]` }},
		{"diagram_decls[0].layout.edge_routes", 1000, func(a string) string { return `"diagram_decls":[{"layout":{"edge_routes":` + a + `}}]` }},
		{"diagram_decls[0].layout.edge_routes[0].waypoints", 32, func(a string) string {
			return `"diagram_decls":[{"layout":{"edge_routes":[{"waypoints":` + a + `}]}}]`
		}},
	} {
		t.Run(bound.field, func(t *testing.T) {
			create := func(n int) *httpapi.APIError {
				_, err := decodeBody(testMembers(`{"client_txn_id":"bounds","template_id":"cartulary.report.default","template_version":"1",`+bound.document(items(n))+`}`), decodeCreateDraftRequest)
				return answerOf(err)
			}
			update := func(n int) *httpapi.APIError {
				_, err := decodeBody(testMembers(`{"client_txn_id":"bounds","base_draft_version":1,`+bound.document(items(n))+`}`), decodeUpdateDraftRequest)
				return answerOf(err)
			}
			validate := func(n int) *httpapi.APIError {
				_, err := decodeBody(testMembers(`{"source_kind":"inline","inline_composition":{`+bound.document(items(n))+`}}`), decodeValidateRequest)
				return answerOf(err)
			}
			for _, route := range []struct {
				name   string
				decode func(int) *httpapi.APIError
				prefix string
			}{{"create", create, ""}, {"update", update, ""}, {"validate", validate, "inline_composition."}} {
				if answer := route.decode(bound.limit); answer != nil {
					t.Fatalf("%s at the bound: %#v", route.name, answer)
				}
				refused(t, route.decode(bound.limit+1), route.prefix+bound.field, bound.limit)
			}
		})
	}
	t.Run("canonical draft", func(t *testing.T) {
		texts := func(n int) any {
			body := strings.Repeat("a", 20000)
			parts := make([]string, n)
			for i := range parts {
				parts[i] = `{"authored_text_id":"notes-` + strconv.Itoa(i) + `","text_role":"speaker_notes","body":"` + body + `","disclosure_partition_ref":"internal_only"}`
			}
			value, err := canonicaljson.DecodeStrict([]byte("[" + strings.Join(parts, ",") + "]"))
			if err != nil {
				t.Fatal(err)
			}
			return value
		}
		// 200 texts encode to under 4 MiB, 210 to over it.
		if _, err := admitDraft([]any{}, []any{}, texts(200)); err != nil {
			t.Fatalf("a draft under the byte bound: %v", err)
		}
		_, err := admitDraft([]any{}, []any{}, texts(210))
		refused(t, answerOf(err), "", maxDraftBytes)
		// The bound is measured before the reader judges any item: an
		// oversized draft whose first item is defective is still refused by
		// its size, and the same defect under the bound is reported.
		defective := func(n int) any {
			value := texts(n).([]any)
			value[0].(map[string]any)["text_role"] = "unknown_role"
			return value
		}
		_, err = admitDraft([]any{}, []any{}, defective(210))
		refused(t, answerOf(err), "", maxDraftBytes)
		if _, err := admitDraft([]any{}, []any{}, defective(200)); answerOf(err) == nil || answerOf(err).Details["validation_code"] == "composition_limit_exceeded" {
			t.Fatalf("a defective draft under the byte bound: %v", err)
		}
	})
}
