package reportcomposition

import (
	"encoding/json"
	"maps"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// TestCompositionRequestScalars_Unit holds every request member to the scalar
// its table names (Tables 4-C, 6-B to 6-F and 12-B): each bad value fails the
// decoder with composition_schema_invalid naming the member, and the boundary
// values pass. It also pins the order in which one admission of a body
// refuses it, and the normalized form of one request per route.
func TestCompositionRequestScalars_Unit(t *testing.T) {
	sha := strings.Repeat("a", 64)
	bodies := map[string]map[string]any{
		"create":   {"client_txn_id": "c", "template_id": "cartulary.report.default", "template_version": "1", "authored_against_snapshot_id": "snapshot"},
		"update":   {"client_txn_id": "u", "base_draft_version": 1, "authored_against_snapshot_id": nil},
		"freeze":   {"client_txn_id": "f", "base_draft_version": 1},
		"validate": {"source_kind": "version", "composition_version": "v1"},
		"preview": {
			"client_txn_id": "p", "source_kind": "version", "composition_version": "v1", "snapshot_id": "snapshot",
			"derivation_version": "cartulary.reporting_derivation_profile.v2", "template_id": "cartulary.report.default",
			"template_version": "1", "redaction_profile_id": "profile", "redaction_profile_version": "1",
			"redaction_profile_sha256": sha, "render_environment_profile_id": "local", "output_kind": "slidev",
		},
	}
	decoders := map[string]func(map[string]json.RawMessage) *httpapi.APIError{
		"create": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeBody(raw, decodeCreateDraftRequest)
			return answerOf(err)
		},
		"update": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeBody(raw, decodeUpdateDraftRequest)
			return answerOf(err)
		},
		"freeze": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeBody(raw, decodeDraftVersionRequest)
			return answerOf(err)
		},
		"validate": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeBody(raw, decodeValidateRequest)
			return answerOf(err)
		},
		"preview": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeBody(raw, decodePreviewRequest)
			return answerOf(err)
		},
	}
	decode := func(route string, body map[string]any) *httpapi.APIError {
		t.Helper()
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		return decoders[route](testMembers(encoded))
	}
	with := func(route, member string, value any) map[string]any {
		body := maps.Clone(bodies[route])
		body[member] = value
		return body
	}
	for route, body := range bodies {
		if apiErr := decode(route, body); apiErr != nil {
			t.Fatalf("%s: valid body rejected: %#v", route, apiErr)
		}
	}

	badIdentifiers := []any{"", "a/b", `a\b`, "a#b", " lead", "trail ", "tab\there", "nul\x00", "c1\u0085", strings.Repeat("x", 129), 7, true}
	identifiers := map[string][]string{
		"create":  {"template_id", "template_version", "authored_against_snapshot_id"},
		"update":  {"authored_against_snapshot_id"},
		"preview": {"snapshot_id", "derivation_version", "template_id", "template_version", "redaction_profile_id", "redaction_profile_version", "render_environment_profile_id"},
	}
	badPositive := []any{0, -1, 9007199254740992, 1.5, "1", nil}
	positives := map[string][]string{"update": {"base_draft_version"}, "freeze": {"base_draft_version"}}
	badVersions := []any{"v0", "v01", "1", "v", "latest", "V1", 1, nil}
	versions := map[string][]string{"validate": {"composition_version"}, "preview": {"composition_version"}}
	badDigests := []any{strings.Repeat("A", 64), strings.Repeat("a", 63), strings.Repeat("g", 64), nil}
	digests := map[string][]string{"preview": {"redaction_profile_sha256"}}
	// Table 4-C client_txn_id (SP-19): nonblank, at most 128 UTF-8 bytes, no
	// C0 or C1 control. A key over the bound is the request's defect, never
	// the receipt store's.
	badTxnIDs := []any{"", " \t ", strings.Repeat("k", 129), strings.Repeat("k", 127) + "é", strings.Repeat("k", 4096), "a\u0007b", "a\u007fb", "a\u0085b", 7, nil}
	txnIDs := map[string][]string{"create": {"client_txn_id"}, "update": {"client_txn_id"}, "freeze": {"client_txn_id"}, "preview": {"client_txn_id"}}
	for _, group := range []struct {
		members map[string][]string
		bad     []any
	}{{identifiers, badIdentifiers}, {positives, badPositive}, {versions, badVersions}, {digests, badDigests}, {txnIDs, badTxnIDs}} {
		for route, members := range group.members {
			for _, member := range members {
				for _, value := range group.bad {
					apiErr := decode(route, with(route, member, value))
					if apiErr == nil || apiErr.Status != 400 || apiErr.Details["validation_code"] != "composition_schema_invalid" || apiErr.Details["field"] != member {
						t.Errorf("%s %s=%#v: %#v", route, member, value, apiErr)
					}
				}
			}
		}
	}
	// Boundary values each scalar admits.
	for _, accepted := range []struct {
		route, member string
		value         any
	}{
		{"create", "template_id", strings.Repeat("x", 128)},
		{"create", "client_txn_id", strings.Repeat("k", 128)},
		{"create", "client_txn_id", strings.Repeat("k", 126) + "é"},
		{"create", "client_txn_id", " spaced key "},
		{"create", "client_txn_id", "κλειδί\u200d✓"},
		{"create", "template_id", "ünïcode.id"},
		{"create", "authored_against_snapshot_id", nil},
		{"update", "base_draft_version", 9007199254740991},
		{"validate", "composition_version", "v9007199254740991"},
		// Table 4-C bounds vN by its grammar alone. A version beyond the
		// representable range is a valid scalar that names no version, so
		// the route answers composition_version_not_found (G-23).
		{"validate", "composition_version", "v9223372036854775808"},
		{"preview", "composition_version", "v9223372036854775808"},
	} {
		if apiErr := decode(accepted.route, with(accepted.route, accepted.member, accepted.value)); apiErr != nil {
			t.Errorf("%s %s=%#v rejected: %#v", accepted.route, accepted.member, accepted.value, apiErr)
		}
	}
	// A source kind outside Table 12-B1 is a closed-token violation; a known
	// kind with the wrong members, or inline on preview, is a source defect.
	for _, route := range []string{"validate", "preview"} {
		if apiErr := decode(route, with(route, "source_kind", "latest")); apiErr == nil || apiErr.Status != 400 || apiErr.Details["validation_code"] != "composition_schema_invalid" || apiErr.Details["field"] != "source_kind" {
			t.Errorf("%s source_kind=latest: %#v", route, apiErr)
		}
	}
	if apiErr := decode("preview", with("preview", "source_kind", "inline")); apiErr == nil || apiErr.Status != 400 || apiErr.Details["validation_code"] != "composition_source_invalid" {
		t.Errorf("preview source_kind=inline: %#v", apiErr)
	}
	// REQ-RC-019d: U+0000 at any depth, in a value or a member name, refuses
	// the body before any other member validation, naming the first
	// top-level member in byte order that holds it. A top-level name holding it is not
	// attributable. Only U+0000 is refused here; an escaped backslash
	// followed by "u0000", and other controls, are left to member grammars.
	for _, nul := range []struct{ body, field string }{
		{`{"client_txn_id":"c\u0000"}`, "client_txn_id"},
		{`{"deck_ops":[{"payload":{"section_anchor":{"expansion_key":"k\u0000"}}}]}`, "deck_ops"},
		{`{"diagram_decls":[{"n\u0000ame":1}]}`, "diagram_decls"},
		{`{"zeta":"\u0000","alpha":["\u0000"],"mu":"clean"}`, "alpha"},
		{`{"a\u0000b":1,"client_txn_id":"c"}`, ""},
	} {
		_, rejected := admitBody(testMembers(nul.body))
		if rejected == nil {
			t.Errorf("%s: U+0000 admitted", nul.body)
			continue
		}
		apiErr := answerOf(rejected)
		field, named := apiErr.Details["field"]
		if apiErr.Status != 400 || apiErr.Code != "invalid_request" || apiErr.Details["validation_code"] != "composition_schema_invalid" || apiErr.Details["reason_code"] != "invalid_value" || named != (nul.field != "") || (named && field != nul.field) {
			t.Errorf("%s: %#v", nul.body, apiErr)
		}
	}
	for _, clean := range []string{`{"client_txn_id":"c\\u0000"}`, `{"deck_ops":["\u0001","\u001f"]}`, `{}`} {
		if _, rejected := admitBody(testMembers(clean)); rejected != nil {
			t.Errorf("%s: refused as U+0000: %#v", clean, rejected)
		}
	}
	// The same request with several unknown members names the same one,
	// the first in byte order.
	for range 20 {
		apiErr := decode("freeze", map[string]any{"client_txn_id": "f", "base_draft_version": 1, "zeta": 1, "alpha": 1, "mu": 1})
		if apiErr == nil || apiErr.Details["field"] != "alpha" || apiErr.Details["reason_code"] != "unknown_field" {
			t.Fatalf("unknown members reported out of order: %#v", apiErr)
		}
	}
	// The body is admitted once, in this order (REQ-RC-019d, then Reporting
	// canonical JSON, then unknown members, then each member in its table's
	// order). Each body has two defects of different kinds; the refusal
	// names the one that order reaches first.
	t.Run("refusal order", func(t *testing.T) {
		for _, refused := range []struct{ name, route, body, field, reason string }{
			{"nul-vs-number", "create", `{"aa":1.0,"client_txn_id":"x\u0000"}`, "client_txn_id", "invalid_value"},
			{"nul-in-name-vs-value", "create", `{"\u0000k":1,"aa":"\u0000"}`, "", "invalid_value"},
			{"two-nul", "create", `{"b":"\u0000","a":"\u0000"}`, "a", "invalid_value"},
			{"nul-nested-key-vs-number", "create", `{"deck_ops":[{"k\u0000":1}],"aa":1.0}`, "deck_ops", "invalid_value"},
			{"number-vs-unknown", "draftversion", `{"zz":1,"base_draft_version":1.0,"client_txn_id":"f"}`, "base_draft_version", "invalid_value"},
			{"two-numbers", "create", `{"zz":1e2,"deck_ops":[{"n":-0}],"client_txn_id":"c"}`, "deck_ops", "invalid_value"},
			{"unknown-vs-missing", "create", `{"aa":true,"client_txn_id":"c"}`, "aa", "unknown_field"},
			{"nested-number-vs-unknown", "create", `{"client_txn_id":"c","deck_ops":[{"n":1e2}],"zz":1}`, "deck_ops", "invalid_value"},
			{"table-order", "create", `{"client_txn_id":"","template_id":"bad/id"}`, "client_txn_id", "invalid_value"},
			{"fraction-array", "create", `{"client_txn_id":"c","template_id":"t","template_version":"1","deck_ops":1.5}`, "deck_ops", "invalid_value"},
			{"inline-negative-zero", "validate", `{"inline_composition":{"deck_ops":[{"k":-0}]},"source_kind":"inline"}`, "inline_composition", "invalid_value"},
			{"inline-null", "validate", `{"inline_composition":null,"source_kind":"inline"}`, "inline_composition", "field_not_nullable"},
			{"inline-array", "validate", `{"inline_composition":[],"source_kind":"inline"}`, "inline_composition", "invalid_value"},
			{"preview-nul-vs-unknown", "preview", `{"zz":1,"client_txn_id":"\u0000"}`, "client_txn_id", "invalid_value"},
			{"preview-table-order", "preview", `{"client_txn_id":"p","output_kind":"nope"}`, "snapshot_id", "missing_required_field"},
			{"preview-recipients", "preview", `{"client_txn_id":"p-1","snapshot_id":"snapshot","derivation_version":"d","template_id":"t","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + sha + `","render_environment_profile_id":"local","output_kind":"slidev","recipient_partition_refs":["x"]}`, "recipient_partition_refs", "invalid_value"},
			{"preview-refs-not-array", "preview", `{"client_txn_id":"p-1","snapshot_id":"snapshot","derivation_version":"d","template_id":"t","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + sha + `","render_environment_profile_id":"local","output_kind":"slidev","graph_projection_refs":{}}`, "graph_projection_refs", "invalid_value"},
			{"update-arrays-null", "update", `{"client_txn_id":"u","base_draft_version":1,"deck_ops":null}`, "deck_ops", "field_not_nullable"},
			{"update-array-object", "update", `{"client_txn_id":"u","base_draft_version":1,"deck_ops":{}}`, "deck_ops", "invalid_value"},
			{"key-blank", "draftversion", `{"client_txn_id":"   ","base_draft_version":1}`, "client_txn_id", "invalid_value"},
		} {
			_, err := routeBody(refused.route, testMembers(refused.body))
			apiErr := answerOf(err)
			if apiErr == nil {
				t.Errorf("%s: admitted", refused.name)
				continue
			}
			field, named := apiErr.Details["field"]
			if apiErr.Status != 400 || apiErr.Code != "invalid_request" || apiErr.Details["validation_code"] != "composition_schema_invalid" ||
				apiErr.Details["reason_code"] != refused.reason || named != (refused.field != "") || (named && field != refused.field) {
				t.Errorf("%s: %#v", refused.name, apiErr)
			}
		}
	})
	// The normalized form of one request per route is the idempotency
	// identity of every retained receipt: these bytes must not change.
	t.Run("normalized forms", func(t *testing.T) {
		for _, form := range []struct{ name, route, body, normalized string }{
			{"create-full", "create", `{"client_txn_id":"c-1 κλειδί ✓","template_id":"cartulary.report.default","template_version":"1","authored_against_snapshot_id":"snap-1","deck_ops":[{"z":1,"a":{"y":[3,2],"b":"x"},"op_id":"op-1"}],"diagram_decls":[],"authored_texts":[{"authored_text_id":"t1","text_role":"authored_text","body":"Café 1","disclosure_partition_ref":"public"}]}`, `{"authored_against_snapshot_id":"snap-1","authored_texts":[{"authored_text_id":"t1","body":"Café 1","disclosure_partition_ref":"public","text_role":"authored_text"}],"client_txn_id":"c-1 κλειδί ✓","deck_ops":[{"a":{"b":"x","y":[3,2]},"op_id":"op-1","z":1}],"diagram_decls":[],"template_id":"cartulary.report.default","template_version":"1"}`},
			{"create-omitted", "create", `{"client_txn_id":"c-2","template_id":"cartulary.report.default","template_version":"1"}`, `{"authored_against_snapshot_id":null,"authored_texts":[],"client_txn_id":"c-2","deck_ops":[],"diagram_decls":[],"template_id":"cartulary.report.default","template_version":"1"}`},
			{"create-null-authored", "create", `{"template_version":"1","authored_against_snapshot_id":null,"client_txn_id":"c-3","template_id":"cartulary.report.default","deck_ops":[]}`, `{"authored_against_snapshot_id":null,"authored_texts":[],"client_txn_id":"c-3","deck_ops":[],"diagram_decls":[],"template_id":"cartulary.report.default","template_version":"1"}`},
			{"update-absent", "update", `{"client_txn_id":"u-1","base_draft_version":3,"deck_ops":[{"op_id":"op-2","n":-7}]}`, `{"authored_against_present":false,"authored_against_snapshot_id":null,"authored_texts":null,"base_draft_version":3,"client_txn_id":"u-1","deck_ops":[{"n":-7,"op_id":"op-2"}],"diagram_decls":null}`},
			{"update-null", "update", `{"client_txn_id":"u-2","base_draft_version":2,"authored_against_snapshot_id":null,"authored_texts":[{"body":"Å"}]}`, `{"authored_against_present":true,"authored_against_snapshot_id":null,"authored_texts":[{"body":"Å"}],"base_draft_version":2,"client_txn_id":"u-2","deck_ops":null,"diagram_decls":null}`},
			{"update-set", "update", `{"client_txn_id":"u-3","base_draft_version":9007199254740991,"authored_against_snapshot_id":"snap-2","deck_ops":[],"diagram_decls":[{"decl_id":"d"}],"authored_texts":[]}`, `{"authored_against_present":true,"authored_against_snapshot_id":"snap-2","authored_texts":[],"base_draft_version":9007199254740991,"client_txn_id":"u-3","deck_ops":[],"diagram_decls":[{"decl_id":"d"}]}`},
			{"draftversion", "draftversion", `{"client_txn_id":"f-1","base_draft_version":7}`, `{"base_draft_version":7,"client_txn_id":"f-1"}`},
			{"preview-draft-defaults", "preview", `{"client_txn_id":"p-1","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + strings.Repeat("a", 64) + `","render_environment_profile_id":"local","output_kind":"slidev"}`, `{"client_txn_id":"p-1","composition_version":null,"derivation_version":"cartulary.reporting_derivation_profile.v2","graph_projection_refs":[],"output_kind":"slidev","output_options":{"pdf":true,"png":false,"pptx":false,"rendered_diagrams":true,"schema_id":"cartulary.reporting_render_request_options.v1","source_only":false,"svg":false},"recipient_partition_refs":[],"redaction_profile_id":"profile","redaction_profile_sha256":"aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa","redaction_profile_version":"1","render_environment_profile_id":"local","snapshot_id":"snapshot","source_kind":"draft","template_id":"cartulary.report.default","template_version":"1"}`},
			{"preview-version-options", "preview", `{"client_txn_id":"p-2","source_kind":"version","composition_version":"v2","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + strings.Repeat("b", 64) + `","render_environment_profile_id":"local","output_kind":"slidev","output_options":{"source_only":true},"recipient_partition_refs":[],"graph_projection_refs":[]}`, `{"client_txn_id":"p-2","composition_version":"v2","derivation_version":"cartulary.reporting_derivation_profile.v2","graph_projection_refs":[],"output_kind":"slidev","output_options":{"pdf":false,"png":false,"pptx":false,"rendered_diagrams":false,"schema_id":"cartulary.reporting_render_request_options.v1","source_only":true,"svg":false},"recipient_partition_refs":[],"redaction_profile_id":"profile","redaction_profile_sha256":"bbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbbb","redaction_profile_version":"1","render_environment_profile_id":"local","snapshot_id":"snapshot","source_kind":"version","template_id":"cartulary.report.default","template_version":"1"}`},
			{"preview-explicit-draft", "preview", `{"client_txn_id":"p-3","source_kind":"draft","snapshot_id":"snapshot","derivation_version":"cartulary.reporting_derivation_profile.v2","template_id":"cartulary.report.default","template_version":"1","redaction_profile_id":"profile","redaction_profile_version":"1","redaction_profile_sha256":"` + strings.Repeat("c", 64) + `","render_environment_profile_id":"local","output_kind":"slidev","output_options":{}}`, `{"client_txn_id":"p-3","composition_version":null,"derivation_version":"cartulary.reporting_derivation_profile.v2","graph_projection_refs":[],"output_kind":"slidev","output_options":{"pdf":true,"png":false,"pptx":false,"rendered_diagrams":true,"schema_id":"cartulary.reporting_render_request_options.v1","source_only":false,"svg":false},"recipient_partition_refs":[],"redaction_profile_id":"profile","redaction_profile_sha256":"cccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccccc","redaction_profile_version":"1","render_environment_profile_id":"local","snapshot_id":"snapshot","source_kind":"draft","template_id":"cartulary.report.default","template_version":"1"}`},
		} {
			normalized, err := routeBody(form.route, testMembers(form.body))
			if err != nil || string(normalized) != form.normalized {
				t.Errorf("%s: %s %v", form.name, normalized, err)
			}
		}
	})
}

// routeBody decodes a body as the named route admits and decodes it, and
// returns the request's normalized form; validate has none.
func routeBody(route string, raw map[string]json.RawMessage) ([]byte, error) {
	switch route {
	case "create":
		request, err := decodeBody(raw, decodeCreateDraftRequest)
		return request.Normalized, err
	case "update":
		request, err := decodeBody(raw, decodeUpdateDraftRequest)
		return request.Normalized, err
	case "draftversion":
		request, err := decodeBody(raw, decodeDraftVersionRequest)
		return request.Normalized, err
	case "validate":
		_, err := decodeBody(raw, decodeValidateRequest)
		return nil, err
	case "preview":
		request, err := decodeBody(raw, decodePreviewRequest)
		return request.Normalized, err
	}
	panic("unknown route " + route)
}
