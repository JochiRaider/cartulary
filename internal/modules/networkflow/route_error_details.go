package networkflow

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/gen/contractnetworkflow"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// routeErrorRetryActions maps each route-local Network Flow error code to its
// retry action in the packaged NF error registry (NF NLSpec Tables 21-A and
// 21-B1). Core-registered codes are not route-local and are absent.
var routeErrorRetryActions = func() map[string]string {
	var registry struct {
		Errors []struct {
			Code        string   `json:"code"`
			Contexts    []string `json:"contexts"`
			RetryAction string   `json:"retry_action"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(contractnetworkflow.Index["contracts/network-flow/errors.v2.json"].JSON), &registry); err != nil {
		panic(err)
	}
	actions := make(map[string]string, len(registry.Errors))
	for _, entry := range registry.Errors {
		if slices.Contains(entry.Contexts, "route") && entry.RetryAction != "" {
			actions[entry.Code] = entry.RetryAction
		}
	}
	return actions
}()

// routeErrorTexts is the human-readable summary of each route-local Network
// Flow error (Core 01 REQ-01-229). It follows from the code alone, so it tells
// a caller nothing that the code does not; the details carry what is particular
// to the request.
var routeErrorTexts = map[string]string{
	"network_flow_invalid_request":                      "request is not valid",
	"network_flow_table_limit_exceeded":                 "limit on Network Flow tables reached",
	"network_flow_resource_limit_exceeded":              "Network Flow resource limit exceeded",
	"network_flow_table_not_found":                      "Network Flow table not found",
	"network_flow_table_not_active":                     "Network Flow table is not active",
	"network_flow_table_version_conflict":               "Network Flow table has changed since the version in the request",
	"network_flow_invalid_display_name":                 "display name is not valid",
	"network_flow_invalid_table_scope":                  "table scope is not valid",
	"network_flow_invalid_filter":                       "filter is not valid",
	"network_flow_invalid_sort":                         "sort is not valid",
	"network_flow_invalid_limit":                        "query limit is not valid",
	"network_flow_cursor_invalid":                       "cursor cannot continue this query",
	"network_flow_invalid_time_range":                   "time range is not valid",
	"network_flow_invalid_graph_aggregation":            "graph aggregation is not valid",
	"network_flow_invalid_limit_override":               "graph limit override is not valid",
	"network_flow_graph_limit_exceeded":                 "graph exceeds one of its limits",
	"network_flow_counter_sum_limit_exceeded":           "a sum of the graph has too many digits",
	"network_flow_graph_projection_failed":              "graph could not be built",
	"network_flow_graph_query_stale":                    "graph or its selected object is no longer current",
	"network_flow_graph_view_not_found":                 "saved graph not found",
	"network_flow_graph_view_not_materialized":          "saved graph has no successful result",
	"network_flow_graph_view_version_conflict":          "saved graph has changed since the version in the request",
	"network_flow_graph_view_limit_exceeded":            "limit on saved graphs reached",
	"network_flow_graph_materialization_limit_exceeded": "limit on unfinished saved graph builds reached",
	"network_flow_graph_materialization_failed":         "saved graph could not be built",
	"network_flow_indicator_link_ambiguous":             "selection does not identify one value to link",
	"network_flow_invalid_indicator_selector":           "indicator selector is not valid",
	"network_flow_invalid_indicator_target":             "indicator target is not valid",
	"network_flow_indicator_link_forbidden":             "indicator link is not permitted",
	"network_flow_external_enrichment_forbidden":        "external enrichment is not permitted",
	"network_flow_id_generation_failed":                 "identifier could not be generated",
}

// routeErrorDetailMembers is NF NLSpec Table 21-B: the details members, beyond
// reason_code and retry_action, that a route-local error carries. A member the
// emitting path does not know is JSON null (NF-REQ-175).
var routeErrorDetailMembers = map[string][]string{
	"network_flow_invalid_request":               {"field", "expected_contract", "actual_kind"},
	"network_flow_table_not_found":               {"network_flow_table_id", "table_status", "allowed_states"},
	"network_flow_table_not_active":              {"network_flow_table_id", "table_status", "allowed_states"},
	"network_flow_table_version_conflict":        {"network_flow_table_id", "base_table_version", "current_table_version"},
	"network_flow_invalid_display_name":          {"field", "max_length", "normalized_length"},
	"network_flow_invalid_table_scope":           {"mode", "table_ids", "limit_key"},
	"network_flow_invalid_filter":                {"field_key", "op", "filter_index"},
	"network_flow_invalid_sort":                  {"field_key", "direction", "sort_index"},
	"network_flow_invalid_limit":                 {"limit_key", "limit", "minimum", "maximum"},
	"network_flow_invalid_limit_override":        {"limit_key", "limit", "minimum", "maximum"},
	"network_flow_cursor_invalid":                {"cursor_scope"},
	"network_flow_invalid_time_range":            {"field", "start_utc", "end_utc"},
	"network_flow_graph_projection_failed":       {"projection_contract_version"},
	"network_flow_graph_query_stale":             {"graph_query_digest"},
	"network_flow_table_limit_exceeded":          {"limit_key", "limit", "actual", "phase"},
	"network_flow_resource_limit_exceeded":       {"limit_key", "limit", "actual", "phase"},
	"network_flow_graph_limit_exceeded":          {"limit_key", "limit", "actual", "phase"},
	"network_flow_counter_sum_limit_exceeded":    {"limit_key", "limit", "actual", "phase"},
	"network_flow_indicator_link_ambiguous":      {"selector_kind", "field_key", "target_mode"},
	"network_flow_invalid_indicator_selector":    {"selector_kind", "field_key", "target_mode"},
	"network_flow_invalid_indicator_target":      {"selector_kind", "field_key", "target_mode"},
	"network_flow_indicator_link_forbidden":      {"selector_kind", "field_key", "target_mode"},
	"network_flow_id_generation_failed":          {"attempt_count"},
	"network_flow_external_enrichment_forbidden": {"requested_capability"},
}

// operationRequestSchemas is each operation's declared request schema from the
// packaged route contract: NF NLSpec Table 21-B expected_contract for a
// request that fails validation. A bodyless operation declares none.
var operationRequestSchemas = func() map[string]string {
	var contract struct {
		Routes []struct {
			RouteID         string  `json:"route_id"`
			RequestSchemaID *string `json:"request_schema_id"`
		} `json:"routes"`
	}
	if err := json.Unmarshal([]byte(contractnetworkflow.Index["contracts/network-flow/routes.v1.json"].JSON), &contract); err != nil {
		panic(err)
	}
	schemas := make(map[string]string, len(contract.Routes))
	for _, route := range contract.Routes {
		if route.RequestSchemaID != nil {
			schemas[route.RouteID] = *route.RequestSchemaID
		}
	}
	return schemas
}()

// cursorScopes is NF NLSpec Table 21-B cursor_scope: the paged collection a
// cursor belongs to, named by the route that presents it and never read from
// the cursor itself.
var cursorScopes = map[string]string{
	"nf.tables.query":                   "table_rows",
	"nf.rejected_rows.query":            "rejected_rows",
	"nf.rows.query":                     "incident_rows",
	"nf.graphs.contributors.query":      "graph_contributors",
	"nf.graph_views.contributors.query": "saved_graph_contributors",
}

// completeRouteError is the single completion of every Network Flow route error
// (NF-REQ-175): a route-local error gains its text, its registry retry_action
// when the emitting path chose none, and every Table 21-B member it lacks as
// JSON null. An indicator-link error on this incident-authorized route that
// carries no candidate value or safe digest carries resolved_candidate_value
// null. Core-registered codes pass unchanged.
func completeRouteError(apiErr *httpapi.APIError, operationID string) *httpapi.APIError {
	if apiErr == nil {
		return nil
	}
	action, routeLocal := routeErrorRetryActions[apiErr.Code]
	if !routeLocal {
		if strings.HasPrefix(apiErr.Code, "network_flow_") {
			return httpapi.InternalAPIError(nil)
		}
		return apiErr
	}
	completed := *apiErr
	completed.Message = routeErrorTexts[apiErr.Code]
	completed.Details = make(map[string]any, len(apiErr.Details)+4)
	for member, value := range apiErr.Details {
		completed.Details[member] = value
	}
	if _, chosen := completed.Details["retry_action"]; !chosen {
		completed.Details["retry_action"] = action
	}
	// Members the route itself determines complete what the emitting path
	// left unknown (NF-REQ-175).
	if apiErr.Code == string(failureInvalidRequest) && completed.Details["actual_kind"] == nil && completed.Details["reason_code"] == "explicit_null" {
		completed.Details["actual_kind"] = "null"
	}
	if apiErr.Code == string(failureInvalidRequest) && completed.Details["expected_contract"] == nil {
		if schema, declared := operationRequestSchemas[operationID]; declared {
			completed.Details["expected_contract"] = schema
		}
	}
	if apiErr.Code == string(failureCursorInvalid) && completed.Details["cursor_scope"] == nil {
		if scope, paged := cursorScopes[operationID]; paged {
			completed.Details["cursor_scope"] = scope
		}
	}
	for _, member := range routeErrorDetailMembers[apiErr.Code] {
		if _, present := completed.Details[member]; !present {
			completed.Details[member] = nil
		}
	}
	if _, linkError := routeErrorDetailMembers[apiErr.Code]; linkError && strings.Contains(apiErr.Code, "indicator") {
		_, value := completed.Details["resolved_candidate_value"]
		_, digest := completed.Details["resolved_candidate_safe_digest"]
		if !value && !digest {
			completed.Details["resolved_candidate_value"] = nil
		}
	}
	return &completed
}

// pathTableNotFound reports a not-found table the request path addresses with
// network_flow_table_id null, so a well-formed missing identifier receives the
// malformed identifier's response (NF NLSpec Table 21-B; Core 01 REQ-01-707
// step 3). Every other error passes unchanged.
func pathTableNotFound(apiErr *httpapi.APIError) *httpapi.APIError {
	if apiErr == nil || apiErr.Code != string(failureTableNotFound) {
		return apiErr
	}
	addressed := *apiErr
	addressed.Details = make(map[string]any, len(apiErr.Details))
	for member, value := range apiErr.Details {
		addressed.Details[member] = value
	}
	addressed.Details["network_flow_table_id"] = nil
	return &addressed
}

// writeAPIError writes every Network Flow route error through
// completeRouteError, keeping its retryable flag (Extensions EXT-REQ-219).
func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError) {
	operation, _ := httpapi.OperationMetadataFromContext(r.Context())
	writeOperationError(w, r, apiErr, operation.OperationID)
}

// writeOperationError completes and writes a route error for the admitted
// operation, whose contract determines expected_contract and cursor_scope.
func writeOperationError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError, operationID string) {
	apiErr = completeRouteError(apiErr, operationID)
	if apiErr == nil {
		httpapi.WriteAPIError(w, r, nil)
		return
	}
	// The platform builds some of its own errors, such as a concealed incident,
	// without a text, and its writer sends their code for it.
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = httpapi.WriteErrorWithOptions(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details, httpapi.ErrorOptions{Retryable: apiErr.Retryable})
}
