package serverprocess

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/testutil/fixtures"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookscenariotest"
)

// jsonBodyOperations is every catalog operation that declares a JSON request
// body (Core 01 REQ-01-715 and REQ-01-716).
func jsonBodyOperations(operations map[string]httpapi.ContractOperation) []string {
	var ids []string
	for id, operation := range operations {
		if operation.JSONBody != nil {
			ids = append(ids, id)
		}
	}
	slices.Sort(ids)
	return ids
}

// retryAfterRejection names the idempotent operations whose prepared request
// the operation rejects rather than accepts, with the reason. Their retry with
// a duplicate member still must fail body admission instead of answering from
// the earlier request.
var retryAfterRejection = map[string]string{
	"cancelJob":                     "public fixtures offer only terminal Jobs, whose cancel is rejected with 409 job_cancel_rejected",
	"activateReferencePackVersion":  absentReferencePack,
	"disableReferencePackVersion":   absentReferencePack,
	"removeReferencePackVersion":    absentReferencePack,
	"reverifyReferencePackVersion":  absentReferencePack,
	"changeCurrentPassword":         adminHoldsTOTP,
	"beginTOTPEnrollment":           adminHoldsTOTP,
	"completeTOTPEnrollment":        "no TOTP setup is pending for the bootstrap admin, so completion is rejected with 409 totp_setup_not_pending",
	"rotateEnterpriseAuthBinding":   absentAuthBinding,
	"retireEnterpriseAuthBinding":   absentAuthBinding,
	"approveRelease":                "the fixture release is an internal review, which only a reviewer approves, and the bootstrap admin approves as an admin, so approval is rejected with 409 release_approval_rejected reviewer_approval_required",
	"publishRelease":                "the fixture release awaits approval, so publication is rejected with 409 release_state_conflict approval_required",
	"startReportCompositionExport":  "the fixture deck has no slides, so its export is rejected with 409 composition_export_empty",
	"deleteReportCompositionExport": "the fixture deck has no export, so the deletion is rejected with 404 composition_export_not_found",
	"nf.tables.patch":               absentNetworkFlowTableReason,
	"nf.tables.delete":              absentNetworkFlowTableReason,
	"nf.graph_views.create":         "the graph view selects an absent Network Flow table, so its creation is rejected",
	"nf.graph_views.patch":          absentGraphViewReason,
	"nf.graph_views.delete":         absentGraphViewReason,
	"nf.graph_views.refresh":        absentGraphViewReason,
	"nf.indicator_links.create":     "the selector names a row of an absent Network Flow table, so the link is rejected",
}

const (
	absentNetworkFlowTableReason = "the fixture incident holds no Network Flow table, so the action on an absent one is rejected with 404 network_flow_table_not_found"
	absentGraphViewReason        = "the fixture incident holds no graph view, so the action on an absent one is rejected with 404 network_flow_graph_view_not_found"
	adminHoldsTOTP               = "the bootstrap admin holds TOTP, whose secret the fixture does not keep, so the request without a second factor is rejected with 401 invalid_second_factor"
	absentAuthBinding            = "the candidate user holds no binding with the addressed identifier, so the action is rejected with 404 auth_binding_not_found"
)

// retryLast orders, after every other operation of the retry phase and in
// this order, the operations whose acceptance ends a fixture that earlier
// operations address: invalidating the fixture release, which publication
// precedes; creating a release with the fixture release's snapshot and tuple,
// which supersedes and so invalidates it; retiring the fixture deck, which
// its save precedes; and closing the fixture incident, which would reject
// every later mutation, then reopening it, which needs it closed.
var retryLast = []string{"invalidateRelease", "createRelease", "retireReportComposition", "closeIncident", "reopenIncident"}

const absentReferencePack = "the conformance deployment retains no reference pack version, so the action on an absent one is rejected with 404 reference_pack_not_found"

// jsonBodyRequest prepares the request of an operation that declares a JSON
// body but lies outside the non-member matrix, and names the list operation
// whose data shows the operation's deployment-scope effect, which a malformed
// body must leave unchanged as it leaves the fixture incident's.
type jsonBodyRequest struct {
	prepare  func(*concealmentEnv) conformanceRequest
	observed string
}

var jsonBodyRequests = map[string]jsonBodyRequest{
	"createIncident": {observed: "listVisibleIncidents", prepare: func(e *concealmentEnv) conformanceRequest {
		return conformanceRequest{label: "incident", body: map[string]any{"client_txn_id": e.txn("create-incident"), "incident_key": "IR-JSON-BODY-CREATE", "title": "JSON body conformance"}}
	}},
	"refreshReferencePacks": {observed: "listReferencePacks", prepare: func(e *concealmentEnv) conformanceRequest {
		return conformanceRequest{label: "refresh", body: map[string]any{"client_txn_id": e.txn("refresh-packs")}}
	}},
	"activateReferencePackVersion": {observed: "listReferencePacks", prepare: func(e *concealmentEnv) conformanceRequest {
		return absentPackRequest("activate", map[string]any{"client_txn_id": e.txn("activate-pack")})
	}},
	"disableReferencePackVersion": {observed: "listReferencePacks", prepare: func(e *concealmentEnv) conformanceRequest {
		return absentPackRequest("disable", map[string]any{"client_txn_id": e.txn("disable-pack")})
	}},
	"removeReferencePackVersion": {observed: "listReferencePacks", prepare: func(e *concealmentEnv) conformanceRequest {
		return absentPackRequest("remove", map[string]any{"client_txn_id": e.txn("remove-pack"), "reason": "JSON body conformance"})
	}},
	"reverifyReferencePackVersion": {observed: "listReferencePacks", prepare: func(e *concealmentEnv) conformanceRequest {
		return absentPackRequest("reverify", map[string]any{"client_txn_id": e.txn("reverify-pack")})
	}},
}

// Auth requests. The admin's own credential and account requests run as the
// bootstrap admin; user administration and enterprise bindings address the
// membership fixtures' candidate user.
func init() {
	for id, request := range map[string]jsonBodyRequest{
		"loginLocalUser": {observed: "listDeploymentUsers", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "member login", body: map[string]any{"username": "concealment-member@example.test", "password": "ConcealmentMember1!"}}
		}},
		"changeCurrentPassword": {observed: "getCredentialState", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "password change", body: map[string]any{"client_txn_id": e.txn("password-change"), "current_password": "BootstrapPass1!", "new_password": "Conformance passphrase 1"}}
		}},
		"beginTOTPEnrollment": {observed: "getCredentialState", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "TOTP begin", body: map[string]any{"client_txn_id": e.txn("totp-begin"), "current_password": "BootstrapPass1!"}}
		}},
		"completeTOTPEnrollment": {observed: "getCredentialState", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "TOTP complete", body: map[string]any{"client_txn_id": e.txn("totp-complete"), "enrollment_id": absentID, "code": "123456"}}
		}},
		"patchCurrentAccountProfile": {observed: "getCurrentAccountProfile", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("profile")
			return conformanceRequest{label: "display name", body: func(t *testing.T) any {
				return map[string]any{"base_user_version": e.currentMember(t, "/api/v1/account/profile", "user_version"), "client_txn_id": txn, "display_name": "Conformance Admin"}
			}}
		}},
		"putCurrentAccountPreferences": {observed: "getCurrentAccountPreferences", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("preferences")
			return conformanceRequest{label: "density", body: func(t *testing.T) any {
				return map[string]any{"base_preferences_version": e.currentMember(t, "/api/v1/account/preferences", "preferences_version"), "client_txn_id": txn, "density_mode": "compact"}
			}}
		}},
		"createDeploymentUser": {observed: "listDeploymentUsers", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "local user", body: map[string]any{
				"client_txn_id": e.txn("user-create"), "auth_kind": "local", "email": "json-body-user@example.test", "display_name": "JSON Body User", "initial_password": "Conformance passphrase 1",
			}}
		}},
		"patchDeploymentUser": {observed: "listDeploymentUsers", prepare: func(e *concealmentEnv) conformanceRequest {
			return e.candidateRequest("display name", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "display_name": "Conformance Candidate"}
			})
		}},
		"resetDeploymentUserPassword": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("password-reset")
			return e.candidateRequest("password reset", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "client_txn_id": txn, "new_password": "Conformance passphrase 2"}
			})
		}},
		"resetDeploymentUserTOTP": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("totp-reset")
			return e.candidateRequest("TOTP reset", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "client_txn_id": txn}
			})
		}},
		"revokeAllDeploymentUserSessions": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "revoke all", params: map[string]string{"user_id": e.candidateID.String()}, body: map[string]any{"client_txn_id": e.txn("revoke-all")}}
		}},
		"beginEnterpriseAuth": {observed: "listEnterpriseAuthProviders", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "OIDC begin", params: map[string]string{"provider_key": conformanceOIDCProvider}, body: map[string]any{"return_to": "/incidents"}}
		}},
		"createEnterpriseAuthBinding": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("binding-create")
			return e.candidateRequest("OIDC binding", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "client_txn_id": txn, "provider_key": conformanceOIDCProvider, "provider_subject": "conformance-subject"}
			})
		}},
		"rotateEnterpriseAuthBinding": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("binding-rotate")
			request := e.candidateRequest("absent binding", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "client_txn_id": txn, "new_provider_subject": "conformance-subject-2"}
			})
			request.params["auth_binding_id"] = absentID
			return request
		}},
		"retireEnterpriseAuthBinding": {observed: "listAdministrativeAuditEvents", prepare: func(e *concealmentEnv) conformanceRequest {
			txn := e.txn("binding-retire")
			request := e.candidateRequest("absent binding", func(t *testing.T, version any) map[string]any {
				return map[string]any{"base_user_version": version, "client_txn_id": txn}
			})
			request.params["auth_binding_id"] = absentID
			return request
		}},
	} {
		if _, exists := jsonBodyRequests[id]; exists {
			panic("jsonBodyRequests prepares " + id + " twice")
		}
		jsonBodyRequests[id] = request
	}
}

// Network Flow requests address the fixture incident, which holds no Network
// Flow table or graph view: each names a well-formed absent table or graph
// view, so no request starts a Job. The queries are never accepted here, as
// they carry no client_txn_id and so have no retry.
func init() {
	incident := func(e *concealmentEnv) map[string]string {
		return map[string]string{"incident_id": e.incidentID.String()}
	}
	table := func(e *concealmentEnv) map[string]string {
		return map[string]string{"incident_id": e.incidentID.String(), "network_flow_table_id": absentNetworkFlowTable}
	}
	graphView := func(e *concealmentEnv) map[string]string {
		return map[string]string{"incident_id": e.incidentID.String(), "graph_view_id": absentGraphView}
	}
	semanticQuery := map[string]any{
		"schema_id": "cartulary.network_flow.graph_semantic_query.v3", "selected_table_ids": []string{absentNetworkFlowTable}, "filters": []any{},
		"time_range": map[string]any{"start_utc": nil, "end_utc": nil}, "aggregation": map[string]any{"mode": "default_flow_edge_v1", "include_example_row_refs": true},
	}
	vertex := map[string]any{"kind": "vertex", "source_vertex_id": "nfe_" + strings.Repeat("a", 64), "endpoint_value": "192.0.2.10"}
	for id, request := range map[string]jsonBodyRequest{
		"nf.tables.patch": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent table rename", params: table(e), body: map[string]any{"client_txn_id": e.txn("nf-table-rename"), "base_table_version": 1, "display_name": "JSON body conformance"}}
		}},
		"nf.tables.delete": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent table delete", params: table(e), body: map[string]any{"client_txn_id": e.txn("nf-table-delete"), "base_table_version": 1}}
		}},
		"nf.tables.query": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent table query", params: table(e), body: map[string]any{"schema_id": "cartulary.network_flow.table_query_request.v3"}}
		}},
		"nf.rejected_rows.query": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent table diagnostics", params: table(e), body: map[string]any{"schema_id": "cartulary.network_flow.rejected_rows_query_request.v2"}}
		}},
		"nf.rows.query": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "rows", params: incident(e), body: map[string]any{"schema_id": "cartulary.network_flow.rows_query_request.v3", "table_scope": map[string]any{"mode": "all_active_tables"}}}
		}},
		"nf.graphs.query": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "graph", params: incident(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_query_request.v3", "table_scope": map[string]any{"mode": "all_active_tables"}, "aggregation": map[string]any{"mode": "default_flow_edge_v1"},
			}}
		}},
		"nf.graphs.contributors.query": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "graph contributors", params: incident(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_contributor_query_request.v3", "graph_query": semanticQuery, "graph_query_digest": strings.Repeat("b", 64), "selector": vertex,
			}}
		}},
		"nf.graph_views.create": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent table graph view", params: incident(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_view_create_request.v5", "refresh_scope": "selected_tables", "client_txn_id": e.txn("nf-graph-view-create"),
				"display_name": "JSON body conformance", "semantic_query": semanticQuery,
			}}
		}},
		"nf.graph_views.patch": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent graph view rename", params: graphView(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_view_rename_request.v2", "client_txn_id": e.txn("nf-graph-view-rename"), "base_graph_view_version": 1, "display_name": "JSON body conformance",
			}}
		}},
		"nf.graph_views.delete": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent graph view retire", params: graphView(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_view_retire_request.v1", "client_txn_id": e.txn("nf-graph-view-retire"), "base_graph_view_version": 1,
			}}
		}},
		"nf.graph_views.refresh": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent graph view refresh", params: graphView(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_view_refresh_request.v1", "client_txn_id": e.txn("nf-graph-view-refresh"), "base_graph_view_version": 1,
			}}
		}},
		"nf.graph_views.contributors.query": {observed: "nf.graph_views.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent graph view contributors", params: graphView(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.graph_view_contributor_query_request.v3", "projection_result_id": "gpres_" + strings.Repeat("c", 64), "selector": vertex,
			}}
		}},
		"nf.indicator_links.create": {observed: "nf.tables.list", prepare: func(e *concealmentEnv) conformanceRequest {
			return conformanceRequest{label: "absent row indicator link", params: incident(e), body: map[string]any{
				"schema_id": "cartulary.network_flow.indicator_link_request.v2", "client_txn_id": e.txn("nf-indicator-link"),
				"selector": map[string]any{"kind": "row_field_value", "network_flow_table_id": absentNetworkFlowTable, "network_flow_row_id": "nfr_" + strings.Repeat("b", 64), "field_key": "network_flow.endpoint_a_ip"},
				"target":   map[string]any{"mode": "create_indicator", "indicator_type": "ipv4_addr"}, "observation_mode": "binding_only", "confirm_exact_value": "192.0.2.10",
			}}
		}},
	} {
		if _, exists := jsonBodyRequests[id]; exists {
			panic("jsonBodyRequests prepares " + id + " twice")
		}
		jsonBodyRequests[id] = request
	}
}

// absentNetworkFlowTable and absentGraphView name a Network Flow table and a
// graph view that no fixture creates.
const (
	absentNetworkFlowTable = "nft_000000000000400080000000000006a1"
	absentGraphView        = "nfgv_000000000000400080000000000006a1"
)

// networkFlowConformanceEnv claims Network Flow Activity with the fixture key
// rings, so its reserved route family is bound.
func networkFlowConformanceEnv() map[string]string {
	return map[string]string{
		"CARTULARY__NETWORK_FLOW_ACTIVITY__CLAIMED":                "true",
		"CARTULARY__NETWORK_FLOW_ACTIVITY__KEY_RING_MANIFEST_PATH": fixtures.Path("network-flow", "key-rings.json"),
		"CARTULARY_SECRET_TEST_NETWORK_FLOW_CURSOR":                "AQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQEBAQE",
		"CARTULARY_SECRET_TEST_NETWORK_FLOW_SAFE_DIGEST":           "AgICAgICAgICAgICAgICAgICAgICAgICAgICAgICAgI",
	}
}

// publicOperationsByID is every public operation a route registry binds: the
// OpenAPI catalog and the Network Flow route contract.
func publicOperationsByID(t *testing.T) map[string]httpapi.ContractOperation {
	t.Helper()
	operations := map[string]httpapi.ContractOperation{}
	for _, operation := range httpapi.PublicRouteOperations() {
		operations[operation.OperationID] = operation
	}
	if len(operations) == 0 {
		t.Fatal("public route operations are empty")
	}
	return operations
}

// absentID names a resource that no fixture creates.
const absentID = "00000000-0000-4000-8000-0000000006a1"

// conformanceOIDCProvider is the provider that enterpriseConformanceEnv
// configures.
const conformanceOIDCProvider = "conformance-oidc"

// enterpriseConformanceEnv claims Enterprise Authentication with one OIDC
// provider whose endpoints are static, so its operations, including the
// provider-addressed sign-in begin, are reachable without an identity
// provider.
func enterpriseConformanceEnv(t *testing.T) map[string]string {
	t.Helper()
	manifest := filepath.Join(t.TempDir(), "enterprise-auth-providers.json")
	document := `{
  "provider_manifest_schema_id": "cartulary.enterprise_auth_providers.v1",
  "providers": [
    {
      "provider_key": "` + conformanceOIDCProvider + `",
      "provider_type": "oidc",
      "display_name": "Conformance OIDC",
      "issuer": "https://oidc.conformance.test",
      "authorization_endpoint": "https://oidc.conformance.test/auth",
      "token_endpoint": "https://oidc.conformance.test/token",
      "jwks_uri": "https://oidc.conformance.test/jwks",
      "client_id": "cartulary-conformance",
      "client_secret_ref": {"kind": "env", "name": "conformance-oidc-secret"}
    }
  ]
}
`
	if err := os.WriteFile(manifest, []byte(document), 0o600); err != nil {
		t.Fatal(err)
	}
	return map[string]string{
		"CARTULARY__ENTERPRISE_AUTHENTICATION__CLAIMED":                "true",
		"CARTULARY__ENTERPRISE_AUTHENTICATION__PROVIDER_MANIFEST_PATH": manifest,
		"CARTULARY_SECRET_CONFORMANCE_OIDC_SECRET":                     "conformance-client-secret",
	}
}

// currentMember reads one member of the admin's GET of path, such as a
// version that a request must name as its base.
func (e *concealmentEnv) currentMember(t *testing.T, path string, member string) any {
	t.Helper()
	response := httptestx.DoJSON(t, http.DefaultClient, http.MethodGet, e.harness.Server.HTTP.URL+path, nil, e.authOptions(e.login)...)
	data := httptestx.RequireSuccessData(t, response, http.StatusOK)
	value, ok := data[member]
	if !ok {
		t.Fatalf("GET %s has no %s: %#v", path, member, data)
	}
	return value
}

// candidateRequest addresses the candidate user, with a body built at send
// time from the candidate's current user version.
func (e *concealmentEnv) candidateRequest(label string, body func(*testing.T, any) map[string]any) conformanceRequest {
	return conformanceRequest{label: label, params: map[string]string{"user_id": e.candidateID.String()}, body: func(t *testing.T) any {
		return body(t, e.currentMember(t, "/api/v1/users/"+e.candidateID.String(), "user_version"))
	}}
}

func absentPackRequest(label string, body map[string]any) conformanceRequest {
	return conformanceRequest{label: label, params: map[string]string{"pack_key": "conformance.absent", "pack_version": "1"}, body: body}
}

// TestJSONBodyAdmissionConformance verifies Core 04 AC-671 for every catalog
// operation that declares a JSON request body (Core 01 REQ-01-715). Each
// operation starts from the non-member matrix's request, which succeeds for a
// member, or from jsonBodyRequests for an operation outside that matrix.
// First, before any request is accepted, a malformed body, a scalar, an array,
// a top-level null, a top-level or nested duplicate member, trailing data and,
// where the operation rejects them, malformed UTF-8 and an unpaired surrogate
// escape each fail with 400, the operation's declared malformed-body code, the
// reason it declares for that failure class and its declared details; and
// none commits an effect of any AC-616 class. In the same phase the byte bound
// of Core 01 REQ-01-716 is checked for every operation (AC-673): the valid
// body padded with whitespace to one byte over the bound fails with 413
// request_body_too_large and limit_bytes, with its length declared and with
// it undeclared, and commits no such effect; and a body with a duplicate
// member padded to exactly the bound fails as a duplicate member, not for its
// size. The media type of Core 01 REQ-01-724 is checked there too (AC-706): a
// request whose Content-Type is absent, repeated, unparseable, another type or
// carries another parameter fails with 415 unsupported_media_type and empty
// details, before the byte bound and every malformed class, and commits no
// such effect. Then each idempotent request is accepted, with its valid body
// padded to exactly the bound, its Job if any is awaited, and a retry under
// its client_txn_id whose body holds a duplicate member, or whose media type
// is another, fails the same way instead of replaying. Operations that change
// the fixture incident's lifecycle run last in that phase. Last, when no later
// request depends on the fixtures, each remaining operation's valid body
// padded to exactly the bound is sent and is not refused for its size. The
// valid bodies are sent under the two other admitted spellings of the type.
func TestJSONBodyAdmissionConformance(t *testing.T) {
	catalog := publicOperationsByID(t)
	operations := jsonBodyOperations(catalog)
	if len(operations) == 0 {
		t.Fatal("no catalog operation declares a JSON request body")
	}
	for _, id := range operations {
		_, inMatrix := concealmentCases[id]
		_, outside := jsonBodyRequests[id]
		switch {
		case inMatrix && outside:
			t.Errorf("%s is prepared both by the non-member matrix and by jsonBodyRequests", id)
		case !inMatrix && !outside:
			t.Errorf("%s declares a JSON body but neither the non-member matrix nor jsonBodyRequests prepares a request for it", id)
		}
	}
	for id, request := range jsonBodyRequests {
		if !slices.Contains(operations, id) {
			t.Errorf("jsonBodyRequests names %s, which declares no JSON body", id)
		}
		if _, ok := catalog[request.observed]; !ok {
			t.Errorf("jsonBodyRequests observes %s for %s, which is not a catalog operation", request.observed, id)
		}
	}
	for id := range retryAfterRejection {
		if !slices.Contains(operations, id) {
			t.Errorf("retryAfterRejection names %s, which declares no JSON body", id)
		}
	}
	if t.Failed() {
		t.FailNow()
	}

	env := enterpriseConformanceEnv(t)
	maps.Copy(env, networkFlowConformanceEnv())
	e := &concealmentEnv{conformanceEnv: startConformanceEnvWith(t, "json-body-conformance", "IR-JSON-BODY-CONFORMANCE", env)}
	e.seedMembershipFixtures(t)
	type preparedBody struct {
		request conformanceRequest
		encoded []byte
		members map[string]json.RawMessage
	}
	prepared := make(map[string]preparedBody, len(operations))
	for _, id := range operations {
		var request conformanceRequest
		if outside, ok := jsonBodyRequests[id]; ok {
			request = outside.prepare(e)
		} else {
			pairs := concealmentCases[id](e)
			if len(pairs) == 0 {
				t.Fatalf("%s case prepared no request", id)
			}
			request = pairs[0].live
		}
		body := request.body
		if late, ok := body.(func(*testing.T) any); ok {
			body = late(t)
		}
		encoded, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("encode %s body: %v", id, err)
		}
		members := map[string]json.RawMessage{}
		if err := json.Unmarshal(encoded, &members); err != nil {
			t.Fatalf("%s prepared body is not an object: %v", id, err)
		}
		prepared[id] = preparedBody{request: request, encoded: encoded, members: members}
	}
	e.quiesce()
	// current reads again a body evaluated at send time, such as one holding
	// the incident version.
	current := func(t *testing.T, id string, body preparedBody) ([]byte, map[string]json.RawMessage) {
		t.Helper()
		late, ok := body.request.body.(func(*testing.T) any)
		if !ok {
			return body.encoded, body.members
		}
		encoded, err := json.Marshal(late(t))
		if err != nil {
			t.Fatalf("encode %s body: %v", id, err)
		}
		members := map[string]json.RawMessage{}
		if err := json.Unmarshal(encoded, &members); err != nil {
			t.Fatalf("%s body is not an object: %v", id, err)
		}
		return encoded, members
	}

	// No request has been accepted yet, so no Job of this test can commit
	// inside another operation's effect snapshot.
	t.Run("malformed bodies", func(t *testing.T) {
		for _, id := range operations {
			operation, body := catalog[id], prepared[id]
			t.Run(id, func(t *testing.T) {
				variants := malformedBodyVariants(body.members, body.encoded)
				if operation.JSONBody.EmptyBodyObject {
					delete(variants, "empty body")
				}
				if operation.JSONBody.StrictUnicode {
					for label, variant := range unicodeBodyVariants(body.members, body.encoded) {
						variants[label] = variant
					}
				}
				bound := operation.JSONBody.MaxBytes
				overBound := paddedBody(t, body.encoded, bound+1)
				variants["one byte over the byte bound"] = bodyVariant{raw: overBound, class: refusedByteBound}
				variants["one byte over the byte bound, length undeclared"] = bodyVariant{raw: overBound, class: refusedByteBound, undeclaredLength: true}
				variants["duplicate member at the byte bound"] = bodyVariant{raw: paddedBody(t, duplicatedMembers(body.members), bound), class: httpapi.JSONBodyDuplicateMember}
				maps.Copy(variants, mediaTypeVariants(operation.JSONBody, body.members, body.encoded, overBound))
				for _, label := range sortedKeys(variants) {
					t.Run(label, func(t *testing.T) {
						request := withRawBody(body.request, variants[label].raw)
						request.undeclaredLength = variants[label].undeclaredLength
						if variants[label].class == refusedMediaType {
							request = withMediaTypes(request, variants[label].mediaTypes...)
						}
						requireMalformedBody(t, e, catalog, operation, request, variants[label].class)
					})
				}
			})
		}
	})
	// A view query admits an empty or whitespace-only body as {} (the
	// view-query clause of Core 01 REQ-01-715): it answers as {} does. Only a
	// request without one body byte needs no media type (REQ-01-724).
	t.Run("empty body as an empty object", func(t *testing.T) {
		for _, id := range operations {
			operation, body := catalog[id], prepared[id]
			if !operation.JSONBody.EmptyBodyObject {
				continue
			}
			t.Run(id, func(t *testing.T) {
				want := admittedQueryMeta(t, e, operation, withRawBody(body.request, []byte(`{}`)))
				for _, raw := range []string{``, " \t\r\n "} {
					request := withRawBody(body.request, []byte(raw))
					if raw == "" {
						request = withMediaTypes(request)
					}
					before := workbookscenariotest.SnapshotIncidentEffects(t, e.harness, e.incidentID)
					if got := admittedQueryMeta(t, e, operation, request); !reflect.DeepEqual(got, want) {
						t.Fatalf("body %q: rows and query %#v, want those of {} %#v", raw, got, want)
					}
					workbookscenariotest.RequireIncidentEffectsUnchanged(t, fmt.Sprintf("%s empty body %q", id, raw), before, workbookscenariotest.SnapshotIncidentEffects(t, e.harness, e.incidentID))
				}
			})
		}
	})
	t.Run("retry with a duplicate member", func(t *testing.T) {
		order := slices.DeleteFunc(slices.Clone(operations), func(id string) bool { return slices.Contains(retryLast, id) })
		for _, id := range retryLast {
			if slices.Contains(operations, id) {
				order = append(order, id)
			}
		}
		for _, id := range order {
			operation, body := catalog[id], prepared[id]
			if _, idempotent := body.members["client_txn_id"]; !idempotent {
				continue
			}
			t.Run(id, func(t *testing.T) {
				body.encoded, body.members = current(t, id, body)
				// The valid body is sent padded to exactly the byte bound,
				// which does not refuse it for its size (AC-673).
				first := e.send(t, operation, e.login, withMediaTypes(withRawBody(body.request, paddedBody(t, body.encoded, operation.JSONBody.MaxBytes)), "application/json; charset=UTF-8"))
				response := httptestx.ReadJSONBody(t, first)
				if first.StatusCode == http.StatusRequestEntityTooLarge || first.StatusCode == http.StatusUnsupportedMediaType {
					t.Fatalf("%s valid body at the byte bound was refused with status %d: %#v", id, first.StatusCode, response)
				}
				if reason, rejected := retryAfterRejection[id]; rejected {
					if first.StatusCode < 400 {
						t.Fatalf("%s prepared request was accepted (status %d), but retryAfterRejection expects a rejection: %s", id, first.StatusCode, reason)
					}
				} else if first.StatusCode < 200 || first.StatusCode > 299 {
					t.Fatalf("%s prepared request: status %d; body=%#v", id, first.StatusCode, response)
				}
				// The accepted request's own Job commits after the response;
				// it must finish before the retry's effect snapshot.
				for _, jobID := range unfinishedJobs(t, e) {
					httptestx.PollJob(t, e.harness.Server.HTTP.URL, jobID, httptestx.PollOptions{
						Timeout: 2 * time.Minute, Interval: 50 * time.Millisecond, Request: []func(*http.Request){httptestx.WithCookies(e.login.Session)},
					}, "succeeded", "failed", "canceled")
				}
				requireMalformedBody(t, e, catalog, operation, withRawBody(body.request, duplicatedMembers(body.members)), httpapi.JSONBodyDuplicateMember)
				requireMalformedBody(t, e, catalog, operation, withMediaTypes(withRawBody(body.request, body.encoded), "text/plain"), refusedMediaType)
			})
		}
	})
	// The operations the retry phase does not send have no client_txn_id to
	// retry under. Their valid body runs here, after every phase that reads
	// the fixtures it may change.
	t.Run("valid body at the byte bound", func(t *testing.T) {
		for _, id := range operations {
			operation, body := catalog[id], prepared[id]
			if _, idempotent := body.members["client_txn_id"]; idempotent {
				continue
			}
			t.Run(id, func(t *testing.T) {
				encoded, _ := current(t, id, body)
				response := e.send(t, operation, e.login, withMediaTypes(withRawBody(body.request, paddedBody(t, encoded, operation.JSONBody.MaxBytes)), "Application/JSON"))
				// An accepted request may answer without a body.
				answer, err := io.ReadAll(response.Body)
				if closeErr := response.Body.Close(); err != nil || closeErr != nil {
					t.Fatalf("read %s response: %v, close: %v", id, err, closeErr)
				}
				if response.StatusCode == http.StatusRequestEntityTooLarge || response.StatusCode == http.StatusUnsupportedMediaType {
					t.Fatalf("%s valid body at the byte bound was refused with status %d: %s", id, response.StatusCode, answer)
				}
				for _, jobID := range unfinishedJobs(t, e) {
					httptestx.PollJob(t, e.harness.Server.HTTP.URL, jobID, httptestx.PollOptions{
						Timeout: 2 * time.Minute, Interval: 50 * time.Millisecond, Request: []func(*http.Request){httptestx.WithCookies(e.login.Session)},
					}, "succeeded", "failed", "canceled")
				}
			})
		}
	})
}

// unfinishedJobs lists the deployment's Jobs that have not reached a terminal
// status, whatever response member names them (job_id, a preview's
// render_attempt_id, a Network Flow job object).
func unfinishedJobs(t *testing.T, e *concealmentEnv) []string {
	t.Helper()
	rows, err := e.harness.DB.QueryContext(t.Context(), `SELECT job_id::text FROM jobs WHERE status NOT IN ('succeeded', 'failed', 'canceled') ORDER BY job_id`)
	if err != nil {
		t.Fatalf("list unfinished Jobs: %v", err)
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			t.Fatalf("read unfinished Job: %v", err)
		}
		ids = append(ids, id)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("list unfinished Jobs: %v", err)
	}
	return ids
}

// admittedQueryMeta sends a view query, requires 200 and returns its rows and
// the normalized query the response echoes in meta.
func admittedQueryMeta(t *testing.T, e *concealmentEnv, operation httpapi.ContractOperation, request conformanceRequest) [2]any {
	t.Helper()
	response := e.send(t, operation, e.login, request)
	body := httptestx.ReadJSONBody(t, response)
	if response.StatusCode != http.StatusOK {
		t.Fatalf("%s %q: status %d; body=%#v", operation.OperationID, request.raw, response.StatusCode, body)
	}
	data, _ := body["data"].(map[string]any)
	meta, _ := body["meta"].(map[string]any)
	if data == nil || meta == nil || meta["query"] == nil {
		t.Fatalf("%s %q: response has no rows or query echo: %#v", operation.OperationID, request.raw, body)
	}
	return [2]any{data["rows"], meta["query"]}
}

// The two refusals that precede every failure class of Core 01 REQ-01-715: a
// request without the JSON media type (REQ-01-724), then a body over the
// operation's byte bound (REQ-01-716).
const (
	refusedMediaType httpapi.JSONBodyFailureClass = "media type"
	refusedByteBound httpapi.JSONBodyFailureClass = "byte bound"
)

// bodyVariant is one refused request and the REQ-01-715 failure class it fails
// with, or the refusal that precedes them. undeclaredLength sends it without a
// Content-Length; mediaTypes are the Content-Type lines of a variant refused
// for its media type.
type bodyVariant struct {
	raw              []byte
	class            httpapi.JSONBodyFailureClass
	undeclaredLength bool
	mediaTypes       []string
}

// mediaTypeVariants are AC-706's refused requests. Two hold a defect that a
// later check answers, which the media type must outrank, and one holds no
// object: no byte at all, or whitespace for an operation that admits an empty
// body and then needs no media type.
func mediaTypeVariants(declaration *httpapi.JSONBodyDeclaration, members map[string]json.RawMessage, encoded []byte, overBound []byte) map[string]bodyVariant {
	blank := []byte{}
	if declaration.EmptyBodyObject {
		blank = []byte(" ")
	}
	return map[string]bodyVariant{
		"media type absent":                         {raw: encoded, class: refusedMediaType},
		"media type absent without an object":       {raw: blank, class: refusedMediaType},
		"media type repeated":                       {raw: encoded, class: refusedMediaType, mediaTypes: []string{"application/json", "application/json"}},
		"media type unparseable":                    {raw: encoded, class: refusedMediaType, mediaTypes: []string{"application/json; charset"}},
		"another media type over the byte bound":    {raw: overBound, class: refusedMediaType, mediaTypes: []string{"text/plain"}},
		"another parameter with a duplicate member": {raw: duplicatedMembers(members), class: refusedMediaType, mediaTypes: []string{"application/json; profile=fixture"}},
	}
}

// paddedBody is the encoded object with whitespace after its opening brace,
// length bytes long in all: the same JSON value at a chosen encoded size.
func paddedBody(t *testing.T, encoded []byte, length int64) []byte {
	t.Helper()
	padding := length - int64(len(encoded))
	if padding < 0 || len(encoded) == 0 || encoded[0] != '{' {
		t.Fatalf("a %d-byte body cannot be padded to %d bytes", len(encoded), length)
	}
	padded := make([]byte, 0, length)
	padded = append(padded, '{')
	padded = append(padded, bytes.Repeat([]byte(" "), int(padding))...)
	return append(padded, encoded[1:]...)
}

// malformedBodyVariants derives AC-671's malformed bodies from an operation's
// valid body: duplicates are built from its own members, so the body differs
// from an accepted one only by the duplicate.
func malformedBodyVariants(members map[string]json.RawMessage, encoded []byte) map[string]bodyVariant {
	return map[string]bodyVariant{
		"empty body":          {raw: []byte{}, class: httpapi.JSONBodyNotObject},
		"malformed json":      {raw: []byte(`{"client_txn_id":`), class: httpapi.JSONBodyMalformed},
		"string scalar":       {raw: []byte(`"body"`), class: httpapi.JSONBodyNotObject},
		"number scalar":       {raw: []byte(`1`), class: httpapi.JSONBodyNotObject},
		"array":               {raw: append(append([]byte("["), encoded...), ']'), class: httpapi.JSONBodyNotObject},
		"top-level null":      {raw: []byte(`null`), class: httpapi.JSONBodyNotObject},
		"top-level duplicate": {raw: duplicatedMembers(members), class: httpapi.JSONBodyDuplicateMember},
		"nested duplicate":    {raw: withProbeMember(members, encoded, `{"member":1,"member":2}`), class: httpapi.JSONBodyDuplicateMember},
		"trailing value":      {raw: append(append([]byte{}, encoded...), []byte(` {}`)...), class: httpapi.JSONBodyTrailingData},
	}
}

// unicodeBodyVariants are the malformed-Unicode bodies an operation that
// declares StrictUnicode rejects. A body that replaced them would reach the
// owner's member admission, which rejects the probe member with another answer;
// one variant also precedes a duplicate member, which the Unicode failure must
// outrank.
func unicodeBodyVariants(members map[string]json.RawMessage, encoded []byte) map[string]bodyVariant {
	return map[string]bodyVariant{
		"invalid utf-8":                    {raw: withProbeMember(members, encoded, "\"\xff\""), class: httpapi.JSONBodyMalformed},
		"lone surrogate escape":            {raw: withProbeMember(members, encoded, `"\ud800"`), class: httpapi.JSONBodyMalformed},
		"lone low surrogate key":           {raw: append([]byte(`{"\udc00":1,`), encoded[1:]...), class: httpapi.JSONBodyMalformed},
		"invalid utf-8 before a duplicate": {raw: withProbeMember(members, duplicatedMembers(members), "\"\xff\""), class: httpapi.JSONBodyMalformed},
	}
}

// withProbeMember prepends an admission_probe member holding value to the
// encoded object.
func withProbeMember(members map[string]json.RawMessage, encoded []byte, value string) []byte {
	probe := []byte(`{"admission_probe":` + value)
	if len(members) == 0 && string(encoded) == "{}" {
		return append(probe, '}')
	}
	return append(append(probe, ','), encoded[1:]...)
}

// duplicatedMembers encodes members with the first member, in key order,
// repeated; an empty object gains one repeated probe member.
func duplicatedMembers(members map[string]json.RawMessage) []byte {
	keys := sortedKeys(members)
	if len(keys) == 0 {
		return []byte(`{"admission_probe":1,"admission_probe":1}`)
	}
	parts := []string{strconv.Quote(keys[0]) + ":" + string(members[keys[0]])}
	for _, key := range keys {
		parts = append(parts, strconv.Quote(key)+":"+string(members[key]))
	}
	return []byte("{" + strings.Join(parts, ",") + "}")
}

func withRawBody(request conformanceRequest, body []byte) conformanceRequest {
	request.body = nil
	request.raw = body
	return withMediaTypes(request, "application/json")
}

// withMediaTypes sends request with the given Content-Type lines, or with none.
func withMediaTypes(request conformanceRequest, mediaTypes ...string) conformanceRequest {
	request.headers = http.Header{"Content-Type": mediaTypes}
	return request
}

// requireMalformedBody sends request and requires the operation's declared
// answer for the failure class, or the platform's answer for the refusals that
// precede the classes, no committed effect of any AC-616 class on the fixture
// incident and, for an operation outside the non-member matrix, unchanged data
// from its observed list operation, read in the fixture incident when the list
// is incident-scoped.
func requireMalformedBody(t *testing.T, e *concealmentEnv, catalog map[string]httpapi.ContractOperation, operation httpapi.ContractOperation, request conformanceRequest, class httpapi.JSONBodyFailureClass) {
	t.Helper()
	status, code, want := declaredBodyFailure(operation.JSONBody, class)
	observe := func() any { return nil }
	if outside, ok := jsonBodyRequests[operation.OperationID]; ok {
		list := catalog[outside.observed]
		params := map[string]string{}
		if strings.Contains(list.PathTemplate, "{incident_id}") {
			params["incident_id"] = e.incidentID.String()
		}
		observe = func() any {
			response := e.send(t, list, e.login, conformanceRequest{label: "observe", params: params})
			return httptestx.RequireSuccessData(t, response, http.StatusOK)
		}
	}
	before, observedBefore := workbookscenariotest.SnapshotIncidentEffects(t, e.harness, e.incidentID), observe()
	response := e.send(t, operation, e.login, request)
	envelope := httptestx.RequireErrorEnvelope(t, response, status, code)
	details, _ := envelope["error"].(map[string]any)["details"].(map[string]any)
	if !reflect.DeepEqual(details, want) {
		t.Fatalf("%s %q: details %#v, want %#v", operation.OperationID, request.label, details, want)
	}
	workbookscenariotest.RequireIncidentEffectsUnchanged(t, operation.OperationID+" "+request.label, before, workbookscenariotest.SnapshotIncidentEffects(t, e.harness, e.incidentID))
	if observedAfter := observe(); !reflect.DeepEqual(observedAfter, observedBefore) {
		t.Fatalf("%s %q changed %s: %#v, before %#v", operation.OperationID, request.label, jsonBodyRequests[operation.OperationID].observed, observedAfter, observedBefore)
	}
}

// declaredBodyFailure is the answer a declaration states for a failure class,
// with details as an error envelope decodes them. Every operation answers the
// two refusals that precede the classes alike: 415 unsupported_media_type with
// empty details (Core 01 REQ-01-724), and 413 request_body_too_large with only
// limit_bytes (REQ-01-716).
func declaredBodyFailure(declaration *httpapi.JSONBodyDeclaration, class httpapi.JSONBodyFailureClass) (int, string, map[string]any) {
	details := func(static map[string]string, nulls []string, reason string) map[string]any {
		want := map[string]any{}
		for key, value := range static {
			want[key] = value
		}
		for _, key := range nulls {
			want[key] = nil
		}
		if reason != "" {
			want["reason_code"] = reason
		}
		return want
	}
	switch class {
	case refusedMediaType:
		return http.StatusUnsupportedMediaType, "unsupported_media_type", map[string]any{}
	case refusedByteBound:
		return http.StatusRequestEntityTooLarge, "request_body_too_large", map[string]any{"limit_bytes": float64(declaration.MaxBytes)}
	}
	reason := declaration.ReasonCode
	if classReason, ok := declaration.ClassReasonCodes[class]; ok {
		reason = classReason
	}
	return http.StatusBadRequest, declaration.ErrorCode, details(declaration.Details, declaration.NullDetails, reason)
}
