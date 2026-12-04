package workbook

import (
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"time"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/google/uuid"
)

// keysetLinkOrder is the one order of the keyset link reads: link creation
// time descending, then link identity descending.
const keysetLinkOrder = "created_at_desc_link_id_desc"

// keysetListFilter is the one filter member a keyset link read admits, with
// its exact public wire tokens.
type keysetListFilter struct {
	member   string
	values   []string
	optional bool
}

// keysetListRequest is an admitted keyset link read: the filter value (empty
// when an optional filter is omitted), the effective limit, the cursor binding
// and, for a continuation, the position after which the page starts.
type keysetListRequest struct {
	filter     string
	limit      int
	binding    pagination.Binding
	beforeTime *time.Time
	beforeID   uuid.UUID
}

// decodeKeysetListQuery admits the public query of a keyset link read in the
// validation order of Core 01 REQ-01-675: query syntax, duplicate members,
// pagination aliases, unknown members, the filter value, the limit, then the
// cursor (route and actor, query binding, position). scope builds the cursor
// scope from the admitted filter value. The caller establishes visibility
// first.
func decodeKeysetListQuery(raw string, filter keysetListFilter, route string, actorID uuid.UUID, scope func(string) map[string]string, codec *pagination.Codec) (keysetListRequest, *httpapi.APIError) {
	listError := func(reason string) (keysetListRequest, *httpapi.APIError) {
		return keysetListRequest{}, &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_list_query", Message: "invalid list query", Details: map[string]any{"reason_code": reason}}
	}
	pagingError := func(reason string) (keysetListRequest, *httpapi.APIError) {
		return keysetListRequest{}, &httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_pagination_request", Message: "invalid pagination request", Details: map[string]any{"reason_code": reason}}
	}
	values, err := url.ParseQuery(raw)
	if err != nil {
		return listError("malformed_query")
	}
	for key, entries := range values {
		if !utf8.ValidString(key) {
			return listError("malformed_query")
		}
		for _, value := range entries {
			if !utf8.ValidString(value) {
				return listError("malformed_query")
			}
		}
	}
	for _, entries := range values {
		if len(entries) != 1 {
			return listError("duplicate_query_member")
		}
	}
	for _, alias := range []string{"page", "offset", "page_size", "block_size"} {
		if values.Has(alias) {
			return pagingError(pagination.ReasonInvalidLimit)
		}
	}
	for key := range values {
		if key != filter.member && key != "limit" && key != "cursor_token" {
			return listError("unknown_query_member")
		}
	}
	value := values.Get(filter.member)
	if !(filter.optional && !values.Has(filter.member)) && !slices.Contains(filter.values, value) {
		return listError("invalid_filter_value")
	}
	limit := pagination.DefaultLimit
	if values.Has("limit") {
		limit, err = strconv.Atoi(values.Get("limit"))
		if err != nil || limit < 1 || limit > pagination.MaxLimit {
			return pagingError(pagination.ReasonInvalidLimit)
		}
	}
	var cursor *pagination.Cursor
	if values.Has("cursor_token") {
		decoded, err := codec.Decode(values.Get("cursor_token"))
		if err != nil || decoded.Route != route || decoded.ActorUserID != actorID.String() {
			return pagingError(pagination.ReasonInvalidCursorToken)
		}
		cursor = &decoded
		if !values.Has("limit") {
			limit = cursor.Limit
		}
	}
	request := keysetListRequest{
		filter:  value,
		limit:   limit,
		binding: pagination.Binding{Route: route, ActorUserID: actorID.String(), Limit: limit, Scope: scope(value)},
	}
	if cursor == nil {
		return request, nil
	}
	if err := cursor.Validate(request.binding); err != nil {
		return pagingError(pagination.ReasonCursorQueryMismatch)
	}
	stamp, timeErr := time.Parse(time.RFC3339Nano, cursor.Position["created_at"])
	id, idErr := uuid.Parse(cursor.Position["link_id"])
	if cursor.Mode != pagination.ModeKeyset || len(cursor.Position) != 2 || timeErr != nil || idErr != nil || id == uuid.Nil {
		return pagingError(pagination.ReasonInvalidCursorToken)
	}
	request.beforeTime = &stamp
	request.beforeID = id
	return request, nil
}

// encodeKeysetCursor issues the continuation token of a keyset link read.
func encodeKeysetCursor(codec *pagination.Codec, binding pagination.Binding, lastTime time.Time, lastID uuid.UUID) (string, error) {
	return codec.Encode(pagination.Cursor{Mode: pagination.ModeKeyset, Route: binding.Route, ActorUserID: binding.ActorUserID, Limit: binding.Limit, Scope: binding.Scope, Position: map[string]string{"created_at": lastTime.UTC().Format(time.RFC3339Nano), "link_id": lastID.String()}})
}
