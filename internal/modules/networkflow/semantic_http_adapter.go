package networkflow

import (
	"encoding/json"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// networkFlowAPIError is a route-local error without its text, which
// completeRouteError adds.
func networkFlowAPIError(status int, code string, field string, reason string) *httpapi.APIError {
	details := map[string]any{"reason_code": reason}
	if field != "" {
		details["field"] = field
	}
	return &httpapi.APIError{Status: status, Code: code, Details: details}
}

func graphQueryStaleHTTP(reason string, digest string) *httpapi.APIError {
	value0 := graphQueryStale(reason, digest)
	return semanticHTTPError(value0)
}

// admitBody admits a request body through platform admission (Core 01
// REQ-01-715; NF NLSpec Table 21-C level 4, after the query and body-presence
// checks of admittedOperation), then runs the operation's typed decoding
// (level 5).
func admitBody[T any](r *http.Request, decode func(map[string]json.RawMessage) (T, *semanticFailure)) (T, *httpapi.APIError) {
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		var zero T
		return zero, apiErr
	}
	value, failure := decode(raw)
	return value, semanticHTTPError(failure)
}

func decodeAcceptedRowQueryRequestHTTP(r *http.Request, expectedSchemaID string, continuationSchemaID string, limits EffectiveLimits) (rowQueryRequest, *httpapi.APIError) {
	return admitBody(r, func(raw map[string]json.RawMessage) (rowQueryRequest, *semanticFailure) {
		return decodeAcceptedRowQueryRequest(raw, expectedSchemaID, continuationSchemaID, limits)
	})
}

func decodeRejectedRowsQueryRequestHTTP(r *http.Request, limits EffectiveLimits) (rejectedRowsQueryRequest, *httpapi.APIError) {
	return admitBody(r, func(raw map[string]json.RawMessage) (rejectedRowsQueryRequest, *semanticFailure) {
		return decodeRejectedRowsQueryRequest(raw, limits)
	})
}
