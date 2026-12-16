package reportcomposition_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/scenariotest"
	"github.com/JochiRaider/cartulary/internal/modules/reportcomposition"
	"github.com/JochiRaider/cartulary/internal/modules/reporting"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
)

func TestCompositionPublicLifecycleAndAuthority_Integration(t *testing.T) {
	runtime := appsupport.StartRuntime(t)
	harness := runtime.StartServer(t, appsupport.ServerOptions{Prefix: "composition-lifecycle", TestRouteMode: appserver.TestRouteModeDisabled})
	admin, _ := flowtest.ProvisionBootstrapAdmin(t, http.DefaultClient, harness.Server.HTTP.URL)
	incident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "composition-lifecycle-incident", "incident_key": "IR-COMPOSITION", "title": "Composition lifecycle",
	})
	incidentID := incident["incident_id"].(string)
	collection := harness.Server.HTTP.URL + "/api/v1/incidents/" + incidentID + "/report-compositions"
	type actor struct{ session, csrf *http.Cookie }
	userIDs := map[string]string{}
	actors := map[string]actor{"admin": {admin.Session, admin.CSRF}}
	for _, role := range []string{"viewer", "editor", "reviewer", "outsider", "deployment_admin"} {
		email := "composition-" + role + "@example.test"
		user := flowtest.SeedLocalUserFlags(t, harness.DB, email, role, "CompositionLifecycle1!", false, role == "deployment_admin", true)
		login := flowtest.LoginLocalUser(t, http.DefaultClient, harness.Server.HTTP.URL, email, "CompositionLifecycle1!", nil)
		actors[role] = actor{login.Session, login.CSRF}
		userIDs[role] = user
		if role != "outsider" && role != "deployment_admin" {
			scenariotest.CreateMembership(t, harness.Server, admin, incidentID, map[string]any{
				"client_txn_id": "composition-membership-" + role, "user_id": user, "role": role,
			})
		}
	}
	do := func(role, method, url string, body any) *http.Response {
		t.Helper()
		a := actors[role]
		return httptestx.DoJSON(t, http.DefaultClient, method, url, body, httptestx.WithCookies(a.session, a.csrf), httptestx.WithHeader(authn.CSRFHeaderName, a.csrf.Value))
	}
	data := func(response *http.Response, status int) map[string]any {
		t.Helper()
		return httptestx.RequireSuccessEnvelope(t, response, status)["data"].(map[string]any)
	}
	// denied checks an error answer and, when field is given, the member it
	// names: the summary's first issue for a refused document, the details
	// otherwise.
	denied := func(response *http.Response, status int, code, validation string, field ...string) {
		t.Helper()
		body := httptestx.RequireErrorEnvelope(t, response, status, code)
		details, _ := body["error"].(map[string]any)["details"].(map[string]any)
		if validation != "" && details["validation_code"] != validation {
			t.Fatalf("wrong Composition failure: %#v", body)
		}
		if len(field) == 0 {
			return
		}
		named := details["field"]
		if summary, ok := details["validation_summary"].(map[string]any); ok {
			if issues, _ := summary["issues"].([]any); len(issues) > 0 {
				named = issues[0].(map[string]any)["safe_details"].(map[string]any)["field"]
			}
		}
		if named != field[0] {
			t.Fatalf("Composition failure names %v, want %s: %#v", named, field[0], body)
		}
	}
	create := map[string]any{"client_txn_id": "create", "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion}
	for _, role := range []string{"viewer", "reviewer", "outsider", "deployment_admin"} {
		status, code := http.StatusForbidden, "authorization_denied"
		if role == "outsider" || role == "deployment_admin" {
			status, code = http.StatusNotFound, "incident_not_found"
		}
		denied(do(role, http.MethodPost, collection, create), status, code, "")
	}
	denied(httptestx.DoJSON(t, http.DefaultClient, http.MethodPost, collection, create, httptestx.WithCookies(actors["editor"].session)), http.StatusForbidden, "csrf_verification_failed", "")
	listed := data(do("viewer", http.MethodGet, collection, nil), http.StatusOK)
	if len(listed["composition_resources"].([]any)) != 0 {
		t.Fatal("denied requests created a resource")
	}
	created := data(do("editor", http.MethodPost, collection, create), http.StatusCreated)
	resource := collection + "/" + created["composition_id"].(string)
	if created["draft_version"] != float64(1) || created["latest_composition_version"] != nil || created["retired_at"] != nil {
		t.Fatal("invalid initial lifecycle", created)
	}
	for _, key := range []string{"deck_ops", "diagram_decls", "authored_texts", "release_bound_versions"} {
		if values, ok := created[key].([]any); !ok || len(values) != 0 {
			t.Fatal("missing materialized empty array", key)
		}
	}
	if replay := data(do("editor", http.MethodPost, collection, create), http.StatusCreated); !reflect.DeepEqual(created, replay) {
		t.Fatal("create replay changed the committed resource")
	}
	// Table 6-A2: a committed key with a different normalized body is a Core
	// conflict on every mutating route; update's case follows below.
	denied(do("editor", http.MethodPost, collection, map[string]any{"client_txn_id": "create", "template_id": reporting.DefaultTemplateID, "template_version": "2"}), http.StatusConflict, "client_txn_conflict", "")
	for _, role := range []string{"viewer", "editor", "reviewer", "admin"} {
		if read := data(do(role, http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(created, read) {
			t.Fatal("member read changed the resource", role)
		}
	}
	for _, role := range []string{"outsider", "deployment_admin"} {
		denied(do(role, http.MethodGet, resource, nil), http.StatusNotFound, "incident_not_found", "")
		denied(do(role, http.MethodPost, resource+"/validate", map[string]any{}), http.StatusNotFound, "incident_not_found", "")
		denied(do(role, http.MethodPost, resource+"/preview", map[string]any{}), http.StatusNotFound, "incident_not_found", "")
	}
	text := map[string]any{"authored_text_id": "title", "text_role": "title_override", "body": "Review title", "disclosure_partition_ref": "internal_only"}
	update := map[string]any{"client_txn_id": "update", "base_draft_version": 1, "authored_texts": []any{text}}
	for _, role := range []string{"viewer", "reviewer"} {
		denied(do(role, http.MethodPatch, resource, update), http.StatusForbidden, "authorization_denied", "")
		denied(do(role, http.MethodPost, resource+"/versions", map[string]any{"client_txn_id": "freeze-denied", "base_draft_version": 1}), http.StatusForbidden, "authorization_denied", "")
		denied(do(role, http.MethodDelete, resource, map[string]any{"client_txn_id": "retire-denied", "base_draft_version": 1}), http.StatusForbidden, "authorization_denied", "")
	}
	updated := data(do("editor", http.MethodPatch, resource, update), http.StatusOK)
	originalUpdate := updated
	if updated["draft_version"] != float64(2) || !reflect.DeepEqual(updated["authored_texts"], []any{text}) {
		t.Fatal("update did not replace exactly one draft array", updated)
	}
	if replay := data(do("editor", http.MethodPatch, resource, update), http.StatusOK); !reflect.DeepEqual(updated, replay) {
		t.Fatal("update replay revalidated the stale base or changed output")
	}
	denied(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "update", "base_draft_version": 2}), http.StatusConflict, "client_txn_conflict", "")
	denied(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "stale", "base_draft_version": 1}), http.StatusConflict, "conflict", "composition_draft_version_conflict")
	for _, raw := range []string{
		`{"client_txn_id":"invalid","base_draft_version":2,"deck_ops":null}`,
		`{"client_txn_id":"invalid","base_draft_version":2,"base_draft_version":2}`,
		`{"client_txn_id":"invalid","base_draft_version":2.0}`,
		`{"client_txn_id":"invalid","base_draft_version":2,"raw_markdown":"# forbidden"}`,
	} {
		denied(httptestx.DoRawJSON(t, http.DefaultClient, http.MethodPatch, resource, raw, httptestx.WithCookies(actors["editor"].session, actors["editor"].csrf), httptestx.WithHeader(authn.CSRFHeaderName, actors["editor"].csrf.Value)), http.StatusBadRequest, "invalid_request", "composition_schema_invalid")
	}
	// Table 4-C: each request identifier holds to Reporting's identifier
	// grammar on every route that accepts one, before any state changes.
	previewBody := func(clientTxnID string) map[string]any {
		return map[string]any{
			"client_txn_id": clientTxnID, "source_kind": "draft", "snapshot_id": "00000000-0000-4000-8000-000000000001",
			"derivation_version": reporting.DerivationVersion, "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
			"redaction_profile_id": "cartulary.redaction.internal", "redaction_profile_version": "5", "redaction_profile_sha256": strings.Repeat("a", 64),
			"render_environment_profile_id": "cartulary.reporting.local.v1", "output_kind": reporting.OutputKindSlidev, "output_options": map[string]any{},
			"recipient_partition_refs": []any{}, "graph_projection_refs": []any{},
		}
	}
	badPreview := previewBody("preview-bad-snapshot")
	badPreview["snapshot_id"] = "snapshot/1"
	// G-17: preview graph references follow Reporting's closed Table 15-A
	// before Reporting is invoked; duplicate or unordered views are a context
	// defect (Table 6-F).
	graphRef := func(view string, change func(map[string]any)) map[string]any {
		ref := map[string]any{
			"source_owner_id": "network_flow_activity", "graph_view_id": view, "projection_result_id": "gpres_" + strings.Repeat("b", 64),
			"source_snapshot_id": "00000000-0000-4000-8000-000000000001", "projection_schema_id": "graph_projection.v2", "projection_version": "v2",
			"normalized_configuration_sha256": strings.Repeat("c", 64), "normalized_source_sha256": strings.Repeat("d", 64), "canonical_output_sha256": strings.Repeat("e", 64),
		}
		if change != nil {
			change(ref)
		}
		return ref
	}
	withMember := func(body map[string]any, member string, value any) map[string]any {
		body[member] = value
		return body
	}
	previewWithRefs := func(clientTxnID string, refs ...map[string]any) map[string]any {
		body := previewBody(clientTxnID)
		items := make([]any, len(refs))
		for index, ref := range refs {
			items[index] = ref
		}
		body["graph_projection_refs"] = items
		return body
	}
	for _, rejected := range []struct {
		role, method, url string
		body              map[string]any
		code              string
	}{
		{"editor", http.MethodPost, collection, map[string]any{"client_txn_id": "create-bad-template", "template_id": "report/default", "template_version": reporting.DefaultTemplateVersion}, "composition_schema_invalid"},
		{"editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "update-bad-snapshot", "base_draft_version": 2, "authored_against_snapshot_id": "snapshot#1"}, "composition_schema_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", badPreview, "composition_schema_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", previewWithRefs("preview-ref-missing", graphRef("view-a", func(ref map[string]any) { delete(ref, "canonical_output_sha256") })), "composition_schema_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", previewWithRefs("preview-ref-extra", graphRef("view-a", func(ref map[string]any) { ref["note"] = "x" })), "composition_schema_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", previewWithRefs("preview-ref-type", graphRef("view-a", func(ref map[string]any) { ref["projection_version"] = 2 })), "composition_schema_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", previewWithRefs("preview-ref-duplicate", graphRef("view-a", nil), graphRef("view-a", nil)), "composition_validation_context_invalid"},
		{"viewer", http.MethodPost, resource + "/preview", previewWithRefs("preview-ref-order", graphRef("view-b", nil), graphRef("view-a", nil)), "composition_validation_context_invalid"},
		// A preview's template must be the composition's.
		{"viewer", http.MethodPost, resource + "/preview", withMember(previewBody("preview-other-template"), "template_id", "cartulary.report.other"), "composition_template_mismatch"},
	} {
		denied(do(rejected.role, rejected.method, rejected.url, rejected.body), http.StatusBadRequest, "invalid_request", rejected.code)
	}
	// A preview delegates as internal_draft, so its recipient partitions stay
	// empty.
	denied(do("viewer", http.MethodPost, resource+"/preview", withMember(previewBody("preview-recipients"), "recipient_partition_refs", []any{"party:recipient"})),
		http.StatusBadRequest, "invalid_request", "composition_schema_invalid", "recipient_partition_refs")
	// REQ-RC-019b: a document item carries every member. One that omits a
	// member is refused with its summary; nothing fills it in.
	partial := map[string]any{
		"decl_id": "partial", "replaces_decl_id": nil, "diagram_kind": "flowchart", "diagram_source_kind": "graph", "source_graph_view_id": "view",
		"selection_rule":  map[string]any{"schema_id": "diagram_selection_rule.v1", "rule_id": "explicit_refs", "vertex_refs": []any{"a"}, "edge_refs": []any{}, "seed_vertex_refs": []any{}, "depth": nil, "edge_kind_filter": []any{}, "timeline_record_ids": []any{}, "overflow_policy": "fail"},
		"label_overrides": []any{}, "layout": nil,
	}
	omitted := httptestx.RequireErrorEnvelope(t, do("editor", http.MethodPost, collection, map[string]any{
		"client_txn_id": "create-omitted-member", "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion,
		"diagram_decls": []any{partial},
	}), http.StatusBadRequest, "invalid_request")
	// REQ-RC-033a: the validation code identifies the condition, and the
	// summary lists every finding.
	omittedDetails := omitted["error"].(map[string]any)["details"].(map[string]any)
	if summary := omittedDetails["validation_summary"].(map[string]any); omittedDetails["validation_code"] != "composition_schema_invalid" || summary["issues"].([]any)[0].(map[string]any)["code"] != "composition_schema_invalid" {
		t.Fatal("an item without a member was not refused as a schema defect", omitted)
	}
	resources := data(do("viewer", http.MethodGet, collection, nil), http.StatusOK)["composition_resources"].([]any)
	if len(resources) != 1 {
		t.Fatal("a rejected create stored a resource", resources)
	}
	// REQ-RC-034a: a list item is the resource view without its draft arrays.
	item := maps.Clone(updated)
	for _, member := range []string{"deck_ops", "diagram_decls", "authored_texts"} {
		delete(item, member)
	}
	if !reflect.DeepEqual(resources[0], item) {
		t.Fatal("a list item is not the resource's metadata view", resources[0])
	}
	if read := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(updated, read) {
		t.Fatal("rejected mutations changed the resource")
	}
	freeze := map[string]any{"client_txn_id": "freeze", "base_draft_version": 2}
	v1 := data(do("editor", http.MethodPost, resource+"/versions", freeze), http.StatusCreated)
	if v1["composition_version"] != "v1" {
		t.Fatal("version allocation did not start at v1", v1)
	}
	if replay := data(do("editor", http.MethodPost, resource+"/versions", freeze), http.StatusCreated); !reflect.DeepEqual(v1, replay) {
		t.Fatal("freeze replay allocated or changed a version")
	}
	updated = data(do("editor", http.MethodPatch, resource, map[string]any{"client_txn_id": "clear", "base_draft_version": 2, "authored_texts": []any{}}), http.StatusOK)
	if updated["draft_version"] != float64(3) {
		t.Fatal("draft revision skipped or regressed")
	}
	if read := data(do("viewer", http.MethodGet, resource+"/versions/v1", nil), http.StatusOK); !reflect.DeepEqual(v1, read) {
		t.Fatal("newer draft changed immutable version")
	}
	// REQ-RC-024: no composition route mutates an immutable version, so every
	// other method on its path is rejected by route resolution (Core 01
	// REQ-01-707: 405 method_not_allowed naming GET) and changes nothing.
	for _, method := range []string{http.MethodPatch, http.MethodPut, http.MethodDelete, http.MethodPost} {
		response := do("editor", method, resource+"/versions/v1", map[string]any{"client_txn_id": "mutate-version-" + method, "base_draft_version": 3})
		if allow := response.Header.Get("Allow"); allow != http.MethodGet {
			t.Fatalf("%s on an immutable version: Allow = %q", method, allow)
		}
		httptestx.RequireErrorEnvelope(t, response, http.StatusMethodNotAllowed, "method_not_allowed")
	}
	if read := data(do("viewer", http.MethodGet, resource+"/versions/v1", nil), http.StatusOK); !reflect.DeepEqual(v1, read) {
		t.Fatal("a rejected version mutation changed the immutable version")
	}
	v2 := data(do("editor", http.MethodPost, resource+"/versions", map[string]any{"client_txn_id": "freeze-next", "base_draft_version": 3}), http.StatusCreated)
	if v2["composition_version"] != "v2" || v2["composition_sha256"] == v1["composition_sha256"] {
		t.Fatal("gapless versions lost distinct canonical content")
	}
	// Table 6-A2: freeze and retire refuse a stale base as update does, and a
	// committed freeze key with another body is a Core conflict.
	for _, stale := range []struct{ method, suffix string }{{http.MethodPost, "/versions"}, {http.MethodDelete, ""}} {
		denied(do("editor", stale.method, resource+stale.suffix, map[string]any{"client_txn_id": "stale-" + stale.method, "base_draft_version": 2}), http.StatusConflict, "conflict", "composition_draft_version_conflict")
	}
	denied(do("editor", http.MethodPost, resource+"/versions", map[string]any{"client_txn_id": "freeze", "base_draft_version": 3}), http.StatusConflict, "client_txn_conflict", "")
	beforeValidation := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK)
	retainedCounts := func() [8]int64 {
		t.Helper()
		var counts [8]int64
		err := harness.DB.QueryRowContext(t.Context(), `SELECT
        (SELECT count(*) FROM report_composition_versions),
        (SELECT count(*) FROM report_composition_preview_attempts),
        (SELECT count(*) FROM report_composition_release_bindings),
        (SELECT count(*) FROM jobs),
        (SELECT count(*) FROM reporting_snapshots),
        (SELECT count(*) FROM artifacts),
        (SELECT count(*) FROM graph_projection_results),
        (SELECT count(*) FROM reference_pack_pins)`).Scan(&counts[0], &counts[1], &counts[2], &counts[3], &counts[4], &counts[5], &counts[6], &counts[7])
		if err != nil {
			t.Fatal(err)
		}
		return counts
	}
	beforeCounts := retainedCounts()
	for _, source := range []map[string]any{{}, {"source_kind": "inline", "inline_composition": v1["canonical_composition"]}, {"source_kind": "version", "composition_version": "v1"}} {
		validated := data(do("viewer", http.MethodPost, resource+"/validate", source), http.StatusOK)
		if validated["validation_scope"] != "local_authoring" || validated["valid"] != true || validated["stage"] != nil || len(validated["issues"].([]any)) != 0 {
			t.Fatal("valid local source rejected", validated)
		}
	}
	for _, source := range []map[string]any{{"source_kind": "draft", "composition_version": "v1"}, {"source_kind": "version"}, {"source_kind": "inline"}} {
		denied(do("viewer", http.MethodPost, resource+"/validate", source), http.StatusBadRequest, "invalid_request", "composition_source_invalid")
	}
	// A kind outside Table 12-B1 is a closed-token violation (Table 6-A2).
	denied(do("viewer", http.MethodPost, resource+"/validate", map[string]any{"source_kind": "latest"}), http.StatusBadRequest, "invalid_request", "composition_schema_invalid")
	// Table 12-E: a version the composition does not hold is a missing
	// version on every route that selects one, in its path or its body, even
	// beyond the representable range; it creates nothing.
	beforeMissingVersion := retainedCounts()
	for i, missing := range []string{"v99", "v99999999999999999999"} {
		denied(do("viewer", http.MethodPost, resource+"/validate", map[string]any{"source_kind": "version", "composition_version": missing}), http.StatusNotFound, "not_found", "composition_version_not_found")
		body := previewBody(fmt.Sprintf("preview-missing-version-%d", i))
		body["source_kind"], body["composition_version"] = "version", missing
		denied(do("viewer", http.MethodPost, resource+"/preview", body), http.StatusNotFound, "not_found", "composition_version_not_found")
	}
	if retainedCounts() != beforeMissingVersion {
		t.Fatal("a missing-version request created state")
	}
	// REQ-RC-019d: U+0000 anywhere in a body, as a value or a member name,
	// is refused with 400 before any other validation, on every route that
	// takes a body. It creates nothing and writes no receipt.
	nulOp := map[string]any{"op_id": "nul-op", "op_kind": "exclude_section", "on_unresolved": "drop", "payload": map[string]any{
		"section_anchor": map[string]any{"anchor_kind": "section_anchor", "template_section_decl_id": "findings", "expansion_key": "nul\u0000key"},
	}}
	nulCounts := func() [2]int64 {
		t.Helper()
		var counts [2]int64
		if err := harness.DB.QueryRowContext(t.Context(), `SELECT (SELECT count(*) FROM report_compositions), (SELECT count(*) FROM route_idempotency)`).Scan(&counts[0], &counts[1]); err != nil {
			t.Fatal(err)
		}
		return counts
	}
	beforeNUL, beforeNULRows := retainedCounts(), nulCounts()
	nulPreview := previewBody("preview-nul")
	nulPreview["client_txn_id"] = "preview\u0000nul"
	for _, refused := range []struct {
		method, url string
		body        map[string]any
		field       string
	}{
		{http.MethodPost, collection, map[string]any{"client_txn_id": "create-nul", "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion, "deck_ops": []any{nulOp}}, "deck_ops"},
		{http.MethodPost, collection, map[string]any{"client_txn_id": "create\u0000nul", "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion}, "client_txn_id"},
		{http.MethodPatch, resource, map[string]any{"client_txn_id": "update-nul", "base_draft_version": 1, "diagram_decls": []any{map[string]any{"selection_rule": map[string]any{"vertex_refs": []any{"vx\u0000"}}}}}, "diagram_decls"},
		{http.MethodPost, resource + "/validate", map[string]any{"source_kind": "inline", "inline_composition": map[string]any{"deck_ops": []any{map[string]any{"label\u0000": "x"}}}}, "inline_composition"},
		{http.MethodPost, resource + "/preview", nulPreview, "client_txn_id"},
		{http.MethodPost, resource + "/versions", map[string]any{"client_txn_id": "freeze-nul", "base_draft_version": 1, "zeta\u0000": true}, ""},
		{http.MethodDelete, resource, map[string]any{"client_txn_id": "retire\u0000nul", "base_draft_version": 1}, "client_txn_id"},
		// A committed key does not reach its replay or conflict check: the
		// refusal comes first.
		{http.MethodPatch, resource, map[string]any{"client_txn_id": "update", "base_draft_version": 1, "authored_texts": []any{withMember(maps.Clone(text), "body", "Review\u0000title")}}, "authored_texts"},
	} {
		body := httptestx.RequireErrorEnvelope(t, do("editor", refused.method, refused.url, refused.body), http.StatusBadRequest, "invalid_request")
		details := body["error"].(map[string]any)["details"].(map[string]any)
		field, named := details["field"]
		if details["validation_code"] != "composition_schema_invalid" || details["reason_code"] != "invalid_value" || named != (refused.field != "") || (named && field != refused.field) {
			t.Fatalf("%s %s with U+0000: %#v", refused.method, refused.url, details)
		}
	}
	if retainedCounts() != beforeNUL || nulCounts() != beforeNULRows {
		t.Fatal("a body holding U+0000 created state")
	}
	// SP-19 (G-55): a client_txn_id over its 128-byte bound is the request's
	// defect on every mutating route, refused before any receipt is read or
	// written, never a fault of the receipt store. The key is incompressible:
	// PostgreSQL compresses an index entry before it applies its size limit,
	// so a repeating key would not reach the store's own failure.
	var longKey strings.Builder
	for i := 0; longKey.Len() < 4096; i++ {
		sum := sha256.Sum256([]byte(strconv.Itoa(i)))
		longKey.WriteString(hex.EncodeToString(sum[:]))
	}
	long := longKey.String()
	longPreview := previewBody("preview-long")
	longPreview["client_txn_id"] = long
	for _, refused := range []struct {
		method, url string
		body        map[string]any
	}{
		{http.MethodPost, collection, map[string]any{"client_txn_id": long, "template_id": reporting.DefaultTemplateID, "template_version": reporting.DefaultTemplateVersion}},
		{http.MethodPatch, resource, map[string]any{"client_txn_id": long, "base_draft_version": 1}},
		{http.MethodPost, resource + "/versions", map[string]any{"client_txn_id": long, "base_draft_version": 1}},
		{http.MethodDelete, resource, map[string]any{"client_txn_id": long, "base_draft_version": 1}},
		{http.MethodPost, resource + "/preview", longPreview},
	} {
		body := httptestx.RequireErrorEnvelope(t, do("editor", refused.method, refused.url, refused.body), http.StatusBadRequest, "invalid_request")
		details := body["error"].(map[string]any)["details"].(map[string]any)
		if details["validation_code"] != "composition_schema_invalid" || details["reason_code"] != "invalid_value" || details["field"] != "client_txn_id" {
			t.Fatalf("%s %s with a 4,096-byte client_txn_id: %#v", refused.method, refused.url, details)
		}
	}
	if retainedCounts() != beforeNUL || nulCounts() != beforeNULRows {
		t.Fatal("a body with an overlong client_txn_id created state")
	}
	// G-38: a document array nested 6,000 levels deep is within body
	// admission's 10,000 levels. It reaches the document reader and is a
	// schema failure, not a fault in encoding the idempotency form.
	deep := strings.Repeat("[", 6000) + strings.Repeat("]", 6000)
	draftVersion := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK)["draft_version"]
	for _, nested := range []struct{ method, url, body, field string }{
		{http.MethodPost, collection, `{"client_txn_id":"create-deep","template_id":"` + reporting.DefaultTemplateID + `","template_version":"` + reporting.DefaultTemplateVersion + `","deck_ops":` + deep + `}`, "deck_ops"},
		{http.MethodPatch, resource, `{"client_txn_id":"update-deep","base_draft_version":` + fmt.Sprint(draftVersion) + `,"diagram_decls":` + deep + `}`, "diagram_decls"},
	} {
		denied(do("editor", nested.method, nested.url, json.RawMessage(nested.body)), http.StatusBadRequest, "invalid_request", "composition_schema_invalid", nested.field)
	}
	if retainedCounts() != beforeNUL || nulCounts() != beforeNULRows {
		t.Fatal("a deeply nested body created state")
	}
	for _, retiredInput := range []map[string]any{{"validation_context": nil}, {"validation_context": map[string]any{}}, {"release_scope": "external_release"}, {"release_scope": nil}} {
		denied(do("viewer", http.MethodPost, resource+"/validate", retiredInput), http.StatusBadRequest, "invalid_request", "composition_schema_invalid")
	}
	for _, invalid := range []struct{ member, value, code, stage string }{
		{"incident_id", "another-incident", "composition_incident_mismatch", "resource_binding_validation"},
		{"composition_id", "another-composition", "composition_id_mismatch", "resource_binding_validation"},
		{"template_id", "another-template", "composition_template_mismatch", "resource_binding_validation"},
		{"composition_sha256", strings.Repeat("0", 64), "composition_digest_mismatch", "canonical_digest_validation"},
	} {
		encoded, err := json.Marshal(v1["canonical_composition"])
		if err != nil {
			t.Fatal(err)
		}
		var inline map[string]any
		if err := json.Unmarshal(encoded, &inline); err != nil {
			t.Fatal(err)
		}
		inline[invalid.member] = invalid.value
		result := data(do("viewer", http.MethodPost, resource+"/validate", map[string]any{"source_kind": "inline", "inline_composition": inline}), http.StatusOK)
		issues := result["issues"].([]any)
		// Every issue is reported (G-26), the first stage leading: a changed
		// binding member also breaks the digest it was sealed under.
		want := []any{invalid.code, "composition_digest_mismatch"}
		if invalid.member == "composition_sha256" {
			want = want[:1]
		}
		codes := []any{}
		for _, issue := range issues {
			codes = append(codes, issue.(map[string]any)["code"])
		}
		if result["valid"] != false || result["stage"] != invalid.stage || !reflect.DeepEqual(codes, want) {
			t.Fatal("inline binding/digest validation lost first-stage precedence or an issue", invalid.member, result)
		}
	}
	// Table 12-B: an inline source is a composition document. One carrying
	// the preview-source schema fails at its schema (G-40), not at the
	// source-kind matrix.
	{
		encoded, err := json.Marshal(v1["canonical_composition"])
		if err != nil {
			t.Fatal(err)
		}
		var inline map[string]any
		if err := json.Unmarshal(encoded, &inline); err != nil {
			t.Fatal(err)
		}
		inline["schema_id"] = reportcomposition.PreviewSourceSchemaID
		result := data(do("viewer", http.MethodPost, resource+"/validate", map[string]any{"source_kind": "inline", "inline_composition": inline}), http.StatusOK)
		issues := result["issues"].([]any)
		if result["valid"] != false || result["stage"] != "schema_validation" || len(issues) != 1 ||
			issues[0].(map[string]any)["code"] != "composition_schema_invalid" || issues[0].(map[string]any)["safe_details"].(map[string]any)["field"] != "schema_id" {
			t.Fatal("an inline preview source was not refused at its schema", result)
		}
	}
	if after := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(beforeValidation, after) || retainedCounts() != beforeCounts {
		t.Fatal("local validation mutated the resource or allocated execution state")
	}
	retire := map[string]any{"client_txn_id": "retire", "base_draft_version": 3}
	retired := data(do("editor", http.MethodDelete, resource, retire), http.StatusOK)
	if retired["retired_at"] == nil || retired["latest_composition_version"] != "v2" {
		t.Fatal("retirement lost audit metadata", retired)
	}
	if replay := data(do("editor", http.MethodDelete, resource, retire), http.StatusOK); !reflect.DeepEqual(retired, replay) {
		t.Fatal("retirement replay changed its timestamp")
	}
	for _, operation := range []struct{ method, suffix string }{{http.MethodPatch, ""}, {http.MethodPost, "/versions"}, {http.MethodDelete, ""}} {
		denied(do("editor", operation.method, resource+operation.suffix, map[string]any{"client_txn_id": "after-retire", "base_draft_version": 3}), http.StatusConflict, "conflict", "composition_resource_retired")
	}
	denied(do("editor", http.MethodDelete, resource, map[string]any{"client_txn_id": "retire", "base_draft_version": 2}), http.StatusConflict, "client_txn_conflict", "")
	// RC-FIX-014: preview of a retired resource fails before any render state.
	beforeRetiredPreview := retainedCounts()
	denied(do("editor", http.MethodPost, resource+"/preview", previewBody("preview-after-retire")), http.StatusConflict, "conflict", "composition_resource_retired")
	if retainedCounts() != beforeRetiredPreview {
		t.Fatal("retired preview created render state")
	}
	if read := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(retired, read) {
		t.Fatal("retired resource is not audit-readable")
	}
	if replay := data(do("editor", http.MethodPatch, resource, update), http.StatusOK); !reflect.DeepEqual(replay, originalUpdate) {
		t.Fatal("exact replay was changed by retirement", replay)
	}
	// REQ-RC-033: a committed result is replayed only through the incident
	// that owns its composition. Through another incident the editor can see,
	// the same requests find no composition and disclose no committed result.
	otherIncident := scenariotest.CreateIncident(t, harness.Server, admin, map[string]any{
		"client_txn_id": "composition-lifecycle-other-incident", "incident_key": "IR-COMPOSITION-OTHER", "title": "Other composition incident",
	})
	otherIncidentID := otherIncident["incident_id"].(string)
	scenariotest.CreateMembership(t, harness.Server, admin, otherIncidentID, map[string]any{
		"client_txn_id": "composition-membership-other-editor", "user_id": userIDs["editor"], "role": "editor",
	})
	foreign := harness.Server.HTTP.URL + "/api/v1/incidents/" + otherIncidentID + "/report-compositions/" + created["composition_id"].(string)
	beforeForeign := retainedCounts()
	for _, committed := range []struct {
		method, suffix string
		body           map[string]any
	}{{http.MethodPatch, "", update}, {http.MethodPost, "/versions", freeze}, {http.MethodDelete, "", retire}} {
		denied(do("editor", committed.method, foreign+committed.suffix, committed.body), http.StatusNotFound, "not_found", "composition_not_found")
	}
	if retainedCounts() != beforeForeign {
		t.Fatal("a cross-incident replay created state")
	}
	// REQ-RC-033: a version read names the missing resource it found missing.
	// Another incident's composition is a missing composition, even for a
	// version it holds; a composition's absent version is a missing version.
	denied(do("editor", http.MethodGet, foreign+"/versions/v1", nil), http.StatusNotFound, "not_found", "composition_not_found")
	denied(do("viewer", http.MethodGet, resource+"/versions/v99", nil), http.StatusNotFound, "not_found", "composition_version_not_found")
	denied(do("viewer", http.MethodGet, resource+"/versions/v99999999999999999999", nil), http.StatusNotFound, "not_found", "composition_version_not_found")
	if read := data(do("viewer", http.MethodGet, resource, nil), http.StatusOK); !reflect.DeepEqual(retired, read) {
		t.Fatal("a cross-incident replay changed the composition", read)
	}
	// REQ-RC-031a and Core 01 REQ-01-554: the list pages by keyset in code
	// point order, active before retired, and a resource retired between
	// pages does not move another past the cursor.
	otherCollection := harness.Server.HTTP.URL + "/api/v1/incidents/" + otherIncidentID + "/report-compositions"
	ids := map[string]string{}
	for _, item := range []struct{ name, templateID, templateVersion string }{
		{"b1", "tpl-b", "1"}, {"a2", "tpl-a", "2"}, {"a10", "tpl-a", "10"}, {"a2-second", "tpl-a", "2"}, {"Z1", "Tpl-z", "1"},
	} {
		body := map[string]any{"client_txn_id": "page-" + item.name, "template_id": item.templateID, "template_version": item.templateVersion}
		ids[item.name] = data(do("editor", http.MethodPost, otherCollection, body), http.StatusCreated)["composition_id"].(string)
	}
	data(do("editor", http.MethodDelete, otherCollection+"/"+ids["b1"], map[string]any{"client_txn_id": "page-retire-b1", "base_draft_version": 1}), http.StatusOK)
	twoA := []string{ids["a2"], ids["a2-second"]}
	if twoA[1] < twoA[0] {
		twoA[0], twoA[1] = twoA[1], twoA[0]
	}
	// "Tpl-z" sorts first: 'T' precedes 't' in code point order.
	order := []string{ids["Z1"], ids["a10"], twoA[0], twoA[1], ids["b1"]}
	page := func(role, query string) ([]string, *string) {
		t.Helper()
		body := httptestx.RequireSuccessEnvelope(t, do(role, http.MethodGet, otherCollection+query, nil), http.StatusOK)
		listed := []string{}
		for _, item := range body["data"].(map[string]any)["composition_resources"].([]any) {
			listed = append(listed, item.(map[string]any)["composition_id"].(string))
		}
		paging := body["meta"].(map[string]any)["paging"].(map[string]any)
		next, _ := paging["next_cursor"].(string)
		if (next != "") != paging["has_more"].(bool) {
			t.Fatalf("paging %v disagrees with its cursor", paging)
		}
		if next == "" {
			return listed, nil
		}
		return listed, &next
	}
	walk := func(role string, limit int, between func(int)) []string {
		t.Helper()
		all, cursor := page(role, "?limit="+strconv.Itoa(limit))
		for pages := 1; cursor != nil; pages++ {
			if pages > len(order) {
				t.Fatalf("limit %d still had a next page after %d pages", limit, pages)
			}
			if between != nil {
				between(pages)
			}
			var listed []string
			listed, cursor = page(role, "?cursor_token="+url.QueryEscape(*cursor))
			if len(listed) == 0 || len(listed) > limit {
				t.Fatalf("page %d held %d items with limit %d", pages+1, len(listed), limit)
			}
			all = append(all, listed...)
		}
		return all
	}
	for _, limit := range []int{1, 2, 5} {
		if got := walk("editor", limit, nil); !reflect.DeepEqual(got, order) {
			t.Fatalf("limit %d listed %v, want %v", limit, got, order)
		}
	}
	// Core 01 REQ-01-583: the list query is the platform's. A repeated member
	// is refused before any other check, an unknown member is a list-query
	// error, and a pagination alias is a pagination error.
	for _, query := range []struct{ query, code, reason string }{
		{"?limit=1&limit=2", "invalid_list_query", "duplicate_query_member"},
		{"?zeta=1&zeta=2", "invalid_list_query", "duplicate_query_member"},
		{"?zeta=1", "invalid_list_query", "unknown_query_member"},
		{"?page_size=1", "invalid_pagination_request", "invalid_limit"},
		{"?offset=1", "invalid_pagination_request", "invalid_limit"},
	} {
		refused := httptestx.RequireErrorEnvelope(t, do("viewer", http.MethodGet, collection+query.query, nil), http.StatusBadRequest, query.code)
		if reason := refused["error"].(map[string]any)["details"].(map[string]any)["reason_code"]; reason != query.reason {
			t.Fatalf("list query %s: reason %v, want %s", query.query, reason, query.reason)
		}
	}
	// Another actor's cursor and a cursor of another incident are refused.
	scenariotest.CreateMembership(t, harness.Server, admin, otherIncidentID, map[string]any{
		"client_txn_id": "composition-membership-other-viewer", "user_id": userIDs["viewer"], "role": "viewer",
	})
	_, cursor := page("editor", "?limit=1")
	denied(do("viewer", http.MethodGet, otherCollection+"?cursor_token="+url.QueryEscape(*cursor), nil), http.StatusBadRequest, "invalid_pagination_request", "")
	denied(do("editor", http.MethodGet, collection+"?cursor_token="+url.QueryEscape(*cursor), nil), http.StatusBadRequest, "invalid_pagination_request", "")
	// Retiring a listed resource after the first page skips nothing: every
	// active resource still appears once, and the retired one reappears in
	// the retired half, where "Tpl-z" again precedes "tpl-b".
	got := walk("editor", 2, func(pages int) {
		if pages == 1 {
			data(do("editor", http.MethodDelete, otherCollection+"/"+ids["Z1"], map[string]any{"client_txn_id": "page-retire-z1", "base_draft_version": 1}), http.StatusOK)
		}
	})
	if want := []string{ids["Z1"], ids["a10"], twoA[0], twoA[1], ids["Z1"], ids["b1"]}; !reflect.DeepEqual(got, want) {
		t.Fatalf("a retirement between pages listed %v, want %v", got, want)
	}
	// A committed replay is not authority: a removed member cannot retrieve it.
	scenariotest.DeleteMembershipVersion(t, harness.Server, admin, incidentID, userIDs["editor"], 1)
	denied(do("editor", http.MethodPatch, resource, update), http.StatusNotFound, "incident_not_found", "")
	denied(do("editor", http.MethodPost, collection, create), http.StatusNotFound, "incident_not_found", "")
	denied(do("editor", http.MethodGet, resource, nil), http.StatusNotFound, "incident_not_found", "")

}
