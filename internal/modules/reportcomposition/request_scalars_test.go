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
// values pass.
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
			_, err := decodeCreateDraftRequest(raw)
			return err
		},
		"update": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeUpdateDraftRequest(raw)
			return err
		},
		"freeze": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeDraftVersionRequest(raw)
			return err
		},
		"validate": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodeValidateRequest(raw)
			return err
		},
		"preview": func(raw map[string]json.RawMessage) *httpapi.APIError {
			_, err := decodePreviewRequest(raw)
			return err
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
	for _, group := range []struct {
		members map[string][]string
		bad     []any
	}{{identifiers, badIdentifiers}, {positives, badPositive}, {versions, badVersions}, {digests, badDigests}} {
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
	// The same request with several unknown members names the same one,
	// the first in byte order.
	for range 20 {
		apiErr := decode("freeze", map[string]any{"client_txn_id": "f", "base_draft_version": 1, "zeta": 1, "alpha": 1, "mu": 1})
		if apiErr == nil || apiErr.Details["field"] != "alpha" || apiErr.Details["reason_code"] != "unknown_field" {
			t.Fatalf("unknown members reported out of order: %#v", apiErr)
		}
	}
}
