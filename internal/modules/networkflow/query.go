package networkflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/netip"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/platform/strictjson"
)

const (
	schemaTableQueryRequest             = "cartulary.network_flow.table_query_request.v3"
	schemaTableQueryContinuation        = "cartulary.network_flow.table_query_continuation.v3"
	schemaRowsQueryRequest              = "cartulary.network_flow.rows_query_request.v3"
	schemaRowsQueryContinuation         = "cartulary.network_flow.rows_query_continuation.v3"
	schemaRejectedRowsQueryRequest      = "cartulary.network_flow.rejected_rows_query_request.v2"
	schemaRejectedRowsQueryContinuation = "cartulary.network_flow.rejected_rows_query_continuation.v2"
)

type queryFilter struct {
	FieldKey string `json:"field_key"`
	Op       string `json:"op"`
	Value    any    `json:"value,omitempty"`
}

type sortSpec struct {
	FieldKey  string `json:"field_key"`
	Direction string `json:"direction"`
}

type rowCursorPosition struct {
	EffectiveSort      []sortSpec `json:"effective_sort"`
	Values             []any      `json:"values"`
	NetworkFlowTableID string     `json:"network_flow_table_id"`
	NetworkFlowRowID   string     `json:"network_flow_row_id"`
}

type diagnosticCursorPosition struct {
	SourceRowNumber     int64   `json:"source_row_number"`
	SourceColumnOrdinal *int64  `json:"source_column_ordinal"`
	FieldKey            *string `json:"field_key"`
	ErrorCode           string  `json:"error_code"`
	ReasonCode          string  `json:"reason_code"`
	DiagnosticID        string  `json:"diagnostic_id"`
}

type contributorCursorPosition struct {
	WorkspaceTableOrder int               `json:"workspace_table_order"`
	Row                 rowCursorPosition `json:"row"`
}

type tableScope struct {
	Mode             string
	ActiveTableID    string
	SelectedTableIDs []string
}

type rowQueryRequest struct {
	SchemaID     string
	Continuation bool
	CursorToken  string
	TableScope   tableScope
	Filters      []queryFilter
	Sort         []sortSpec
	Limit        int
}

type rejectedRowsQueryRequest struct {
	SchemaID     string
	Continuation bool
	CursorToken  string
	ErrorCodes   []string
	FieldKeys    []string
	SourceRowGTE *int64
	SourceRowLTE *int64
	Limit        int
}

func decodeAcceptedRowQueryRequest(reader io.Reader, expectedSchemaID string, continuationSchemaID string, limits EffectiveLimits) (rowQueryRequest, *semanticFailure) {
	raw, apiErr := decodeNetworkFlowObject(reader)
	if apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	schemaID, token, apiErr := decodeQueryVariant(raw, expectedSchemaID, continuationSchemaID)
	if apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	if schemaID == continuationSchemaID {
		return rowQueryRequest{SchemaID: schemaID, Continuation: true, CursorToken: token}, nil
	}
	allowed := []string{"schema_id", "filters", "sort", "limit"}
	if expectedSchemaID == schemaRowsQueryRequest {
		allowed = append(allowed, "table_scope")
	}
	if apiErr := ensureAllowedMembers(raw, allowed...); apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	request := rowQueryRequest{SchemaID: schemaID}
	if expectedSchemaID == schemaRowsQueryRequest {
		scope, apiErr := requiredTableScope(raw["table_scope"], limits)
		if apiErr != nil {
			return rowQueryRequest{}, apiErr
		}
		request.TableScope = scope
	}
	request.Limit, apiErr = decodeQueryLimit(raw["limit"], limits)
	if apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	filters, apiErr := decodeFilters(raw["filters"], limits)
	if apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	sortSpecs, apiErr := decodeSort(raw["sort"], limits)
	if apiErr != nil {
		return rowQueryRequest{}, apiErr
	}
	request.Filters = filters
	request.Sort = sortSpecs
	return request, nil
}

func decodeRejectedRowsQueryRequest(reader io.Reader, limits EffectiveLimits) (rejectedRowsQueryRequest, *semanticFailure) {
	raw, apiErr := decodeNetworkFlowObject(reader)
	if apiErr != nil {
		return rejectedRowsQueryRequest{}, apiErr
	}
	schemaID, token, apiErr := decodeQueryVariant(raw, schemaRejectedRowsQueryRequest, schemaRejectedRowsQueryContinuation)
	if apiErr != nil {
		return rejectedRowsQueryRequest{}, apiErr
	}
	if schemaID == schemaRejectedRowsQueryContinuation {
		return rejectedRowsQueryRequest{SchemaID: schemaID, Continuation: true, CursorToken: token}, nil
	}
	if apiErr := ensureAllowedMembers(raw, "schema_id", "error_codes", "field_keys", "source_row_range", "limit"); apiErr != nil {
		return rejectedRowsQueryRequest{}, apiErr
	}
	request := rejectedRowsQueryRequest{SchemaID: schemaID}
	var err *semanticFailure
	request.ErrorCodes, err = decodeDiagnosticTokens(raw["error_codes"], "error_codes")
	if err != nil {
		return rejectedRowsQueryRequest{}, err
	}
	request.FieldKeys, err = decodeDiagnosticTokens(raw["field_keys"], "field_keys")
	if err != nil {
		return rejectedRowsQueryRequest{}, err
	}
	if value, ok := raw["source_row_range"]; ok {
		gte, lte, apiErr := decodeIntegerRange(value)
		if apiErr != nil {
			return rejectedRowsQueryRequest{}, apiErr
		}
		request.SourceRowGTE = gte
		request.SourceRowLTE = lte
	}
	request.Limit, err = decodeQueryLimit(raw["limit"], limits)
	if err != nil {
		return rejectedRowsQueryRequest{}, err
	}
	return request, nil
}

// All paginated routes admit exactly one closed request variant. A caller
// cannot mix fresh query semantics into a sealed continuation's scope.
func decodeQueryVariant(raw map[string]json.RawMessage, initialSchemaID, continuationSchemaID string) (string, string, *semanticFailure) {
	schemaID, failure := requiredJSONString(raw, "schema_id")
	if failure != nil {
		return "", "", failure
	}
	switch schemaID {
	case continuationSchemaID:
		if failure := ensureAllowedMembers(raw, "schema_id", "cursor_token"); failure != nil {
			return "", "", cursorInvalid("mixed_initial_and_continuation")
		}
		token, failure := requiredJSONString(raw, "cursor_token")
		if failure != nil {
			return "", "", cursorInvalid("malformed")
		}
		return schemaID, token, nil
	case initialSchemaID:
		if _, mixed := raw["cursor_token"]; mixed {
			return "", "", cursorInvalid("mixed_initial_and_continuation")
		}
		return schemaID, "", nil
	default:
		return "", "", invalidNetworkFlowRequest("schema_id", "invalid_schema_id")
	}
}

func decodeNetworkFlowObject(reader io.Reader) (map[string]json.RawMessage, *semanticFailure) {
	raw, err := strictjson.DecodeUnicodeObject(reader)
	if err == nil {
		return raw, nil
	}
	switch {
	case errors.Is(err, strictjson.ErrDuplicateMember):
		return nil, invalidNetworkFlowRequest("", "duplicate_member")
	case errors.Is(err, strictjson.ErrMalformed), errors.Is(err, strictjson.ErrTrailingData):
		return nil, invalidNetworkFlowRequest("", "malformed_json")
	case errors.Is(err, strictjson.ErrNotObject):
		return nil, invalidNetworkFlowRequest("", "body_not_object")
	default:
		return nil, invalidNetworkFlowRequest("", "malformed_json")
	}
}

func requiredJSONString(raw map[string]json.RawMessage, field string) (string, *semanticFailure) {
	value, ok := raw[field]
	if !ok {
		return "", invalidNetworkFlowRequest(field, "missing_member")
	}
	if bytes.Equal(value, []byte("null")) {
		return "", invalidNetworkFlowRequest(field, "explicit_null")
	}
	var out string
	if err := json.Unmarshal(value, &out); err != nil || out == "" {
		return "", typeMismatch(field, value)
	}
	return out, nil
}

func ensureAllowedMembers(raw map[string]json.RawMessage, allowed ...string) *semanticFailure {
	allowedSet := map[string]struct{}{}
	for _, key := range allowed {
		allowedSet[key] = struct{}{}
	}
	keys := make([]string, 0, len(raw))
	for key := range raw {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if _, ok := allowedSet[key]; !ok {
			return invalidNetworkFlowRequest(key, "unknown_member")
		}
	}
	return nil
}

func decodeFilters(raw json.RawMessage, limits EffectiveLimits) ([]queryFilter, *semanticFailure) {
	return decodeAndNormalizeFilters(raw, limits)
}

func decodeSort(raw json.RawMessage, limits EffectiveLimits) ([]sortSpec, *semanticFailure) {
	if len(raw) == 0 {
		return nil, nil
	}
	var encodedSpecs []json.RawMessage
	if err := json.Unmarshal(raw, &encodedSpecs); err != nil || encodedSpecs == nil {
		return nil, invalidSortAt("invalid_direction", nil, nil, nil)
	}
	if int64(len(encodedSpecs)) > limits.MaxSortsPerQuery {
		return nil, invalidSortAt("too_many_sorts", nil, nil, nil)
	}
	specs := make([]sortSpec, 0, len(encodedSpecs))
	seen := map[string]struct{}{}
	for index, encoded := range encodedSpecs {
		object, err := strictjson.DecodeUnicodeObject(bytes.NewReader(encoded))
		if err != nil || len(object) != 2 {
			return nil, invalidSortAt("invalid_direction", &index, nil, nil)
		}
		for member := range object {
			if member != "field_key" && member != "direction" {
				return nil, invalidSortAt("invalid_direction", &index, nil, nil)
			}
		}
		fieldKey, fieldErr := strictSortString(object, "field_key")
		if fieldErr != nil {
			return nil, invalidSortAt("unknown_field", &index, nil, nil)
		}
		direction, directionErr := strictSortString(object, "direction")
		if directionErr != nil {
			return nil, invalidSortAt("invalid_direction", &index, &fieldKey, nil)
		}
		spec := sortSpec{FieldKey: fieldKey, Direction: direction}
		if !isSortField(spec.FieldKey) {
			return nil, invalidSortAt("unknown_field", &index, &fieldKey, &direction)
		}
		if spec.Direction != "asc" && spec.Direction != "desc" {
			return nil, invalidSortAt("invalid_direction", &index, &fieldKey, &direction)
		}
		if _, exists := seen[spec.FieldKey]; exists {
			return nil, invalidSortAt("duplicate_sort_field", &index, &fieldKey, &direction)
		}
		seen[spec.FieldKey] = struct{}{}
		specs = append(specs, spec)
	}
	return specs, nil
}

func strictSortString(object map[string]json.RawMessage, member string) (string, error) {
	raw, ok := object[member]
	if !ok || bytes.Equal(raw, []byte("null")) {
		return "", errors.New("missing sort member")
	}
	var value string
	if err := json.Unmarshal(raw, &value); err != nil || value == "" {
		return "", errors.New("invalid sort member")
	}
	return value, nil
}

func effectiveSort(specs []sortSpec) []sortSpec {
	result := append([]sortSpec(nil), specs...)
	seen := make(map[string]struct{}, len(result))
	for _, spec := range result {
		seen[spec.FieldKey] = struct{}{}
	}
	defaults := []sortSpec{
		{FieldKey: fieldFlowStartUTC, Direction: "asc"},
		{FieldKey: fieldFlowEndUTC, Direction: "asc"},
		{FieldKey: "source_row_number", Direction: "asc"},
		{FieldKey: "network_flow_row_id", Direction: "asc"},
	}
	for _, spec := range defaults {
		if _, exists := seen[spec.FieldKey]; exists {
			continue
		}
		result = append(result, spec)
	}
	return result
}

func sameSortSpecs(left, right []sortSpec) bool {
	if len(left) != len(right) {
		return false
	}
	for index := range left {
		if left[index] != right[index] {
			return false
		}
	}
	return true
}

func rowMatchesFilter(row flowRow, filter queryFilter) (bool, *semanticFailure) {
	if filter.FieldKey == fieldEndpointIP {
		if filter.Op != "eq" && filter.Op != "in" && filter.Op != "cidr_contains" {
			return false, invalidFilter("op", "operator_not_allowed")
		}
		filter.FieldKey = fieldEndpointAIP
		first, failure := rowMatchesFilter(row, filter)
		if failure != nil {
			return false, failure
		}
		filter.FieldKey = fieldEndpointBIP
		second, failure := rowMatchesFilter(row, filter)
		return first || second, failure
	}
	if directionalQueryField(filter.FieldKey) && row.Direction.Kind == directionUnknown {
		return false, nil
	}
	value := rowPublicFieldValue(row, filter.FieldKey)
	switch filter.Op {
	case "is_null":
		return value == nil, nil
	case "not_null":
		return value != nil, nil
	case "eq":
		return value != nil && compareFilterValues(filter.FieldKey, value, filter.Value) == 0, nil
	case "in":
		values, ok := filter.Value.([]any)
		if !ok || len(values) == 0 {
			return false, invalidFilter("value", "invalid_value")
		}
		seen := map[string]struct{}{}
		for _, candidate := range values {
			encoded, err := canonicalJSON(candidate)
			if err != nil {
				return false, invalidFilter("value", "invalid_value")
			}
			key := string(encoded)
			if _, exists := seen[key]; exists {
				return false, invalidFilter("value", "duplicate_in_value")
			}
			seen[key] = struct{}{}
			if value != nil && compareFilterValues(filter.FieldKey, value, candidate) == 0 {
				return true, nil
			}
		}
		return false, nil
	case "range":
		object, ok := filter.Value.(map[string]any)
		if !ok {
			return false, invalidFilter("value", "invalid_value")
		}
		if value == nil {
			return false, nil
		}
		gte, hasGTE := object["gte"]
		upperKey := "lte"
		if filter.FieldKey == fieldFlowStartUTC || filter.FieldKey == fieldFlowEndUTC {
			upperKey = "lt"
		}
		upper, hasUpper := object[upperKey]
		hasGTE = hasGTE && gte != nil
		hasUpper = hasUpper && upper != nil
		if !hasGTE && !hasUpper {
			return false, invalidFilter("value", "empty_range")
		}
		if hasGTE && compareFilterValues(filter.FieldKey, value, gte) < 0 {
			return false, nil
		}
		if hasUpper {
			comparison := compareFilterValues(filter.FieldKey, value, upper)
			if comparison > 0 || upperKey == "lt" && comparison == 0 {
				return false, nil
			}
		}
		return true, nil
	case "prefix":
		text, ok := value.(string)
		prefix, ok2 := filter.Value.(string)
		return ok && ok2 && strings.HasPrefix(text, prefix), nil
	case "contains":
		text, ok := value.(string)
		needle, ok2 := filter.Value.(string)
		return ok && ok2 && strings.Contains(text, needle), nil
	case "cidr_contains":
		cidr, ok := filter.Value.(string)
		if !ok {
			return false, invalidFilter("value", "invalid_value")
		}
		prefix, err := netip.ParsePrefix(cidr)
		if err != nil {
			return false, invalidFilter("value", "invalid_value")
		}
		text, _ := value.(string)
		addr, ok := parseIP(text)
		return ok && prefix.Contains(addr), nil
	default:
		return false, invalidFilter("op", "operator_not_allowed")
	}
}

func rowPublicFieldValue(row flowRow, field string) any {
	if directionalQueryField(field) {
		from, to, known := row.directedEndpoints()
		if !known {
			return nil
		}
		switch field {
		case fieldFromIP:
			return from.IP
		case fieldToIP:
			return to.IP
		case fieldFromPort:
			return nullableInt32Value(from.Port)
		case fieldToPort:
			return nullableInt32Value(to.Port)
		}
	}
	if field == fieldDirectionKind {
		return row.Direction.Kind
	}
	if field == fieldDirectionReason {
		if row.Direction.Reason == "" {
			return nil
		}
		return row.Direction.Reason
	}

	switch field {
	case fieldEndpointAIP:
		return row.EndpointAIP
	case fieldEndpointBIP:
		return row.EndpointBIP
	case fieldEndpointAPort:
		return nullableInt32Value(row.EndpointAPort)
	case fieldEndpointBPort:
		return nullableInt32Value(row.EndpointBPort)
	case fieldIPProtocol:
		return int64(row.IPProtocol)
	case fieldFlowStartUTC:
		return row.FlowStartUTC.UTC().Format(time.RFC3339Nano)
	case fieldFlowEndUTC:
		return row.FlowEndUTC.UTC().Format(time.RFC3339Nano)
	case fieldBytesCount:
		return row.BytesCount
	case fieldPacketsCount:
		return row.PacketsCount
	case fieldExporterID:
		return nullableStringValue(row.ExporterID)
	case fieldInputInterface:
		return nullableStringValue(row.InputInterface)
	case fieldOutputInterface:
		return nullableStringValue(row.OutputInterface)
	case "source_row_number":
		return row.SourceRowNumber
	case "network_flow_row_id":
		return row.RowID
	case "network_flow_table_id":
		return row.NetworkFlowTableID
	default:
		return nil
	}
}

func compareRowField(a, b flowRow, field string) int {
	left := rowPublicFieldValue(a, field)
	right := rowPublicFieldValue(b, field)
	if field == fieldFromIP || field == fieldToIP || field == fieldEndpointAIP || field == fieldEndpointBIP {
		return compareIPValues(left, right)
	}
	return compareFilterValues(field, left, right)
}

func compareIPValues(left any, right any) int {
	leftText, leftOK := left.(string)
	rightText, rightOK := right.(string)
	if !leftOK || !rightOK {
		return compareScalar(left, right)
	}
	leftIP, leftOK := parseIP(leftText)
	rightIP, rightOK := parseIP(rightText)
	if !leftOK || !rightOK {
		return compareScalar(left, right)
	}
	if leftIP.Is4() != rightIP.Is4() {
		if leftIP.Is4() {
			return -1
		}
		return 1
	}
	return leftIP.Compare(rightIP)
}

func compareScalar(left any, right any) int {
	if left == nil && right == nil {
		return 0
	}
	if left == nil {
		return -1
	}
	if right == nil {
		return 1
	}
	if l, ok := numericString(left); ok {
		if r, ok := numericString(right); ok {
			return l.Cmp(r)
		}
	}
	ls := fmt.Sprint(left)
	rs := fmt.Sprint(right)
	if t1, ok := parseTimeString(ls); ok {
		if t2, ok := parseTimeString(rs); ok {
			return t1.Compare(t2)
		}
	}
	if ls < rs {
		return -1
	}
	if ls > rs {
		return 1
	}
	return 0
}

func numericString(value any) (*big.Int, bool) {
	switch v := value.(type) {
	case int:
		return big.NewInt(int64(v)), true
	case int32:
		return big.NewInt(int64(v)), true
	case int64:
		return big.NewInt(v), true
	case float64:
		if v != float64(int64(v)) {
			return nil, false
		}
		return big.NewInt(int64(v)), true
	case json.Number:
		i, err := strconv.ParseInt(v.String(), 10, 64)
		if err != nil {
			return nil, false
		}
		return big.NewInt(i), true
	case string:
		if v == "" {
			return nil, false
		}
		n := new(big.Int)
		if _, ok := n.SetString(v, 10); ok {
			return n, true
		}
	}
	return nil, false
}

func parseTimeString(value string) (time.Time, bool) {
	parsed, err := time.Parse(time.RFC3339Nano, value)
	if err != nil {
		return time.Time{}, false
	}
	return parsed.UTC(), true
}

func parseIP(value string) (netip.Addr, bool) {
	addr, err := netip.ParseAddr(value)
	return addr, err == nil
}

func nullableInt32Value(value *int32) any {
	if value == nil {
		return nil
	}
	return int64(*value)
}

func nullableStringValue(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func filterOpAllowed(filter queryFilter) bool {
	switch filter.FieldKey {
	case fieldDirectionKind, fieldDirectionReason:
		return filter.Op == "eq" || filter.Op == "in"
	case fieldFromIP, fieldToIP, fieldEndpointAIP, fieldEndpointBIP, fieldEndpointIP:
		return filter.Op == "eq" || filter.Op == "in" || filter.Op == "cidr_contains"
	case fieldFromPort, fieldToPort, fieldEndpointAPort, fieldEndpointBPort:
		return filter.Op == "eq" || filter.Op == "in" || filter.Op == "range" || filter.Op == "is_null" || filter.Op == "not_null"
	case fieldIPProtocol, "source_row_number":
		return filter.Op == "eq" || filter.Op == "in" || filter.Op == "range"
	case fieldFlowStartUTC, fieldFlowEndUTC:
		return filter.Op == "range"
	case fieldBytesCount, fieldPacketsCount:
		return filter.Op == "eq" || filter.Op == "range"
	case fieldExporterID, fieldInputInterface, fieldOutputInterface:
		return filter.Op == "eq" || filter.Op == "in" || filter.Op == "prefix" || filter.Op == "contains" || filter.Op == "is_null" || filter.Op == "not_null"
	default:
		return false
	}
}

const fieldEndpointIP = "network_flow.endpoint_ip"

// fieldTableOrder sorts by the position of the row's table in the query's
// resolved table_ids[] (NF-REQ-123). It is a sort key only: it names no
// column, no filter admits it, and a cursor position stores no value for it.
const fieldTableOrder = "network_flow_table_order"

func isFilterField(field string) bool {
	if directionalQueryField(field) || field == fieldDirectionKind || field == fieldDirectionReason {
		return true
	}
	switch field {
	case fieldFromIP, fieldToIP, fieldEndpointAIP, fieldEndpointBIP, fieldEndpointIP, fieldEndpointAPort, fieldEndpointBPort, fieldIPProtocol, fieldFlowStartUTC, fieldFlowEndUTC, fieldBytesCount, fieldPacketsCount, fieldExporterID, fieldInputInterface, fieldOutputInterface, "source_row_number":
		return true
	default:
		return false
	}
}

func isSortField(field string) bool {
	if directionalQueryField(field) || field == fieldDirectionKind || field == fieldDirectionReason {
		return true
	}
	switch field {
	case fieldFromIP, fieldToIP, fieldEndpointAIP, fieldEndpointBIP, fieldEndpointAPort, fieldEndpointBPort, fieldIPProtocol, fieldFlowStartUTC, fieldFlowEndUTC, fieldBytesCount, fieldPacketsCount, fieldExporterID, fieldInputInterface, fieldOutputInterface, "source_row_number", "network_flow_row_id", "network_flow_table_id", fieldTableOrder:
		return true
	default:
		return false
	}
}

func newRowCursorPosition(row flowRow, specs []sortSpec) rowCursorPosition {
	effective := effectiveSort(specs)
	values := make([]any, 0, len(effective))
	for _, spec := range effective {
		if spec.FieldKey == fieldTableOrder {
			values = append(values, nil)
			continue
		}
		values = append(values, rowPublicFieldValue(row, spec.FieldKey))
	}
	return rowCursorPosition{
		EffectiveSort:      effective,
		Values:             values,
		NetworkFlowTableID: row.NetworkFlowTableID,
		NetworkFlowRowID:   row.RowID,
	}
}

func decodeRowCursorPosition(raw json.RawMessage) (rowCursorPosition, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var position rowCursorPosition
	if err := decoder.Decode(&position); err != nil {
		return rowCursorPosition{}, err
	}
	if len(position.EffectiveSort) == 0 || len(position.Values) != len(position.EffectiveSort) || position.NetworkFlowTableID == "" || position.NetworkFlowRowID == "" {
		return rowCursorPosition{}, errors.New("invalid row cursor position")
	}
	return position, nil
}

func compareRowToPosition(row flowRow, position rowCursorPosition) int {
	for index, spec := range position.EffectiveSort {
		left := rowPublicFieldValue(row, spec.FieldKey)
		right := position.Values[index]
		if left == nil || right == nil {
			var cmp int
			switch {
			case left == nil && right == nil:
				cmp = 0
			case left == nil:
				cmp = 1
			default:
				cmp = -1
			}
			if cmp != 0 {
				return cmp
			}
			continue
		}
		cmp := compareFilterValues(spec.FieldKey, left, right)
		if spec.FieldKey == fieldFromIP || spec.FieldKey == fieldToIP || spec.FieldKey == fieldEndpointAIP || spec.FieldKey == fieldEndpointBIP {
			cmp = compareIPValues(left, right)
		}
		if spec.Direction == "desc" {
			cmp = -cmp
		}
		if cmp != 0 {
			return cmp
		}
	}
	if row.NetworkFlowTableID < position.NetworkFlowTableID {
		return -1
	}
	if row.NetworkFlowTableID > position.NetworkFlowTableID {
		return 1
	}
	if row.RowID < position.NetworkFlowRowID {
		return -1
	}
	if row.RowID > position.NetworkFlowRowID {
		return 1
	}
	return 0
}

func newContributorCursorPosition(row flowRow, tableRanks map[string]int) contributorCursorPosition {
	return contributorCursorPosition{WorkspaceTableOrder: tableRanks[row.NetworkFlowTableID], Row: newRowCursorPosition(row, nil)}
}

func decodeContributorCursorPosition(raw json.RawMessage) (contributorCursorPosition, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var position contributorCursorPosition
	if err := decoder.Decode(&position); err != nil {
		return contributorCursorPosition{}, err
	}
	decodedRow, err := decodeRowCursorPosition(mustMarshalJSON(position.Row))
	if err != nil || position.WorkspaceTableOrder < 0 {
		return contributorCursorPosition{}, errors.New("invalid contributor cursor position")
	}
	position.Row = decodedRow
	return position, nil
}

func mustMarshalJSON(value any) json.RawMessage {
	encoded, _ := json.Marshal(value)
	return encoded
}

func newDiagnosticCursorPosition(value rejectedRowDiagnostic) diagnosticCursorPosition {
	return diagnosticCursorPosition{
		SourceRowNumber: value.SourceRowNumber, SourceColumnOrdinal: value.SourceColumnOrdinal,
		FieldKey: value.FieldKey, ErrorCode: value.ErrorCode, ReasonCode: value.ReasonCode,
		DiagnosticID: value.DiagnosticID,
	}
}

func queryHash(value any) (string, error) {
	encoded, err := canonicalJSON(value)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(encoded)
	return hex.EncodeToString(sum[:]), nil
}

func queryHashMatches(expected string, value any) bool {
	actual, err := queryHash(value)
	return err == nil && actual == expected
}

func decodePositiveInt(raw json.RawMessage, field string) (int, *semanticFailure) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var value any
	if err := decoder.Decode(&value); err != nil {
		return 0, typeMismatch(field, raw)
	}
	number, ok := value.(json.Number)
	if !ok {
		return 0, typeMismatch(field, raw)
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	if err != nil {
		return 0, typeMismatch(field, raw)
	}
	return int(parsed), nil
}

func decodeStringArray(raw json.RawMessage, field string, max int) ([]string, *semanticFailure) {
	if len(raw) == 0 {
		return nil, nil
	}
	var values []string
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, typeMismatch(field, raw)
	}
	if len(values) > max {
		return nil, invalidNetworkFlowRequest(field, "invalid_schema_id")
	}
	seen := map[string]struct{}{}
	for _, value := range values {
		if value == "" {
			return nil, typeMismatch(field, raw)
		}
		if _, exists := seen[value]; exists {
			return nil, invalidFilter(field, "duplicate_in_value")
		}
		seen[value] = struct{}{}
	}
	sort.Strings(values)
	return values, nil
}

func decodeIntegerRange(raw json.RawMessage) (*int64, *int64, *semanticFailure) {
	if bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
		return nil, nil, invalidFilter("source_row_range", "invalid_value")
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil || object == nil {
		return nil, nil, invalidFilter("source_row_range", "invalid_value")
	}
	if apiErr := ensureAllowedMembers(object, "gte", "lte"); apiErr != nil {
		return nil, nil, invalidFilter("source_row_range", "invalid_value")
	}
	var gte *int64
	var lte *int64
	if value, ok := object["gte"]; ok && !bytes.Equal(value, []byte("null")) {
		parsed, apiErr := decodePositiveInt(value, "gte")
		if apiErr != nil {
			return nil, nil, invalidFilter("source_row_range", "invalid_value")
		}
		v := int64(parsed)
		gte = &v
	}
	if value, ok := object["lte"]; ok && !bytes.Equal(value, []byte("null")) {
		parsed, apiErr := decodePositiveInt(value, "lte")
		if apiErr != nil {
			return nil, nil, invalidFilter("source_row_range", "invalid_value")
		}
		v := int64(parsed)
		lte = &v
	}
	if (gte == nil && lte == nil) || (gte != nil && lte != nil && *gte > *lte) {
		return nil, nil, invalidFilter("source_row_range", "empty_range")
	}
	return gte, lte, nil
}

// Omission alone selects the bounded default. Explicit values are never
// clamped, and null remains an invalid integer on every paginated route.
func decodeQueryLimit(raw json.RawMessage, limits EffectiveLimits) (int, *semanticFailure) {
	if len(raw) == 0 {
		return defaultQueryLimit(limits), nil
	}
	limit, failure := decodePositiveInt(raw, "limit")
	if failure != nil {
		return 0, invalidQueryLimit("not_integer", nil, limits)
	}
	if limit < 1 {
		return 0, invalidQueryLimit("below_minimum", &limit, limits)
	}
	if int64(limit) > limits.MaxQueryLimit {
		return 0, invalidQueryLimit("above_maximum", &limit, limits)
	}
	return limit, nil
}

func defaultQueryLimit(limits EffectiveLimits) int {
	if limits.MaxQueryLimit <= 0 || limits.MaxQueryLimit > defaultMaxQueryLimit {
		return 200
	}
	if limits.MaxQueryLimit < 200 {
		return int(limits.MaxQueryLimit)
	}
	return 200
}

func invalidNetworkFlowRequest(field string, reason string) *semanticFailure {
	return newSemanticFailure(failureInvalidRequest, field, reason)
}

// typeMismatch reports a member whose JSON kind the request contract rejects,
// with the kind the decoder found (NF NLSpec Table 21-B actual_kind).
func typeMismatch(field string, raw json.RawMessage) *semanticFailure {
	failure := newSemanticFailure(failureInvalidRequest, field, "type_mismatch")
	failure.details.ActualKind = jsonKind(raw)
	return failure
}

// jsonKind is the JSON kind of one complete value, or "" when it is absent or
// not a single well-formed value.
func jsonKind(raw json.RawMessage) string {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || !json.Valid(trimmed) {
		return ""
	}
	switch trimmed[0] {
	case 'n':
		return "null"
	case 't', 'f':
		return "boolean"
	case '"':
		return "string"
	case '[':
		return "array"
	case '{':
		return "object"
	default:
		return "number"
	}
}

func invalidFilter(field string, reason string) *semanticFailure {
	if reason == "value_forbidden" || reason == "unknown_member" {
		reason = "invalid_value"
	}
	return newSemanticFailure(failureInvalidFilter, "", reason)
}

// invalidSortAt reports an invalid sort with the members the decoder had
// determined: the failing entry's index, field key and direction.
func invalidSortAt(reason string, index *int, fieldKey, direction *string) *semanticFailure {
	failure := newSemanticFailure(failureInvalidSort, "", reason)
	if index != nil {
		at := *index
		failure.details.SortIndex = &at
	}
	failure.details.FieldKey, failure.details.SortDirection = fieldKey, direction
	return failure
}

// invalidQueryLimit reports a page limit outside network_flow.max_query_limit's
// bounds; value is nil when the presented limit is not an integer.
func invalidQueryLimit(reason string, value *int, limits EffectiveLimits) *semanticFailure {
	failure := newSemanticFailure(failureInvalidLimit, "limit", reason)
	minimum, maximum := 1, int(limits.MaxQueryLimit)
	failure.details.LimitKey = "network_flow.max_query_limit"
	failure.details.LimitValue, failure.details.LimitMinimum, failure.details.LimitMaximum = value, &minimum, &maximum
	return failure
}

func cursorInvalid(reason string) *semanticFailure {
	return newSemanticFailure(failureCursorInvalid, "", reason)
}

// Member selection is stable regardless of Go map iteration or JSON wire order.
func sortedObjectKeys(object map[string]json.RawMessage) []string {
	keys := make([]string, 0, len(object))
	for key := range object {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}
