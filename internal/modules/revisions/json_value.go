package revisions

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strconv"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

func jsonOrNil(value any) any {
	if value == nil {
		return nil
	}
	payload, err := json.Marshal(value)
	if err != nil {
		return nil
	}
	return payload
}

// sameJSON reports whether two values have the same JSON encoding. Values
// built only from what a JSON decoder yields compare structurally, without
// encoding; any other value is compared by its encoding.
func sameJSON(left, right any) bool {
	if equal, decided := sameDecodedJSON(left, right); decided {
		return equal
	}
	leftJSON, leftErr := json.Marshal(left)
	rightJSON, rightErr := json.Marshal(right)
	return leftErr == nil && rightErr == nil && bytes.Equal(leftJSON, rightJSON)
}

// jsonNumberLiteral is the JSON number grammar (RFC 8259 section 6).
var jsonNumberLiteral = regexp.MustCompile(`^-?(?:0|[1-9][0-9]*)(?:\.[0-9]+)?(?:[eE][+-]?[0-9]+)?$`)

// sameDecodedJSON compares two values built from non-nil objects and arrays,
// valid UTF-8 strings and member names, booleans, null and valid json.Number
// literals, whose JSON encodings are equal exactly when the values are. It
// decides nothing, returning decided false, when either value holds anything
// else or the two differ in kind, so the caller compares encodings.
func sameDecodedJSON(left, right any) (equal, decided bool) {
	switch leftValue := left.(type) {
	case nil:
		if right == nil {
			return true, true
		}
	case bool:
		if rightValue, ok := right.(bool); ok {
			return leftValue == rightValue, true
		}
	case string:
		if rightValue, ok := right.(string); ok && utf8.ValidString(leftValue) && utf8.ValidString(rightValue) {
			return leftValue == rightValue, true
		}
	case json.Number:
		if rightValue, ok := right.(json.Number); ok &&
			jsonNumberLiteral.MatchString(string(leftValue)) && jsonNumberLiteral.MatchString(string(rightValue)) {
			return leftValue == rightValue, true
		}
	case []any:
		rightValue, ok := right.([]any)
		if !ok || leftValue == nil || rightValue == nil {
			return false, false
		}
		equal = len(leftValue) == len(rightValue)
		for index := range min(len(leftValue), len(rightValue)) {
			same, decided := sameDecodedJSON(leftValue[index], rightValue[index])
			if !decided {
				return false, false
			}
			equal = equal && same
		}
		return equal, true
	case map[string]any:
		rightValue, ok := right.(map[string]any)
		if !ok || leftValue == nil || rightValue == nil {
			return false, false
		}
		equal = len(leftValue) == len(rightValue)
		for key, member := range leftValue {
			if !utf8.ValidString(key) {
				return false, false
			}
			other, present := rightValue[key]
			if !present {
				equal = false
				continue
			}
			same, decided := sameDecodedJSON(member, other)
			if !decided {
				return false, false
			}
			equal = equal && same
		}
		for key := range rightValue {
			if !utf8.ValidString(key) {
				return false, false
			}
		}
		return equal, true
	}
	return false, false
}

// maxDecodedJSONDepth is the nesting depth canonicaljson.DecodeStrict admits.
const maxDecodedJSONDepth = 10000

// cloneDecodedJSON copies a value, nested depth levels below the root it was
// decoded from, that holds only what canonicaljson.DecodeStrict yields: non-nil
// objects and arrays, valid UTF-8 strings and member names, booleans, null and
// valid json.Number literals, within its depth limit. Encoding such a value and
// decoding it again under the strict rule yields an equal value, so the copy is
// what that round trip returns. ok is false for any other value.
func cloneDecodedJSON(value any, depth int) (cloned any, ok bool) {
	if depth > maxDecodedJSONDepth {
		return nil, false
	}
	switch typed := value.(type) {
	case nil, bool:
		return typed, true
	case string:
		return typed, utf8.ValidString(typed)
	case json.Number:
		return typed, jsonNumberLiteral.MatchString(string(typed))
	case []any:
		if typed == nil {
			return nil, false
		}
		out := make([]any, len(typed))
		for index, item := range typed {
			if out[index], ok = cloneDecodedJSON(item, depth+1); !ok {
				return nil, false
			}
		}
		return out, true
	case map[string]any:
		if typed == nil {
			return nil, false
		}
		out := make(map[string]any, len(typed))
		for key, member := range typed {
			if !utf8.ValidString(key) {
				return nil, false
			}
			if out[key], ok = cloneDecodedJSON(member, depth+1); !ok {
				return nil, false
			}
		}
		return out, true
	}
	return nil, false
}

// errStoredJSONNotObject reports stored JSON that must be an object but is
// another kind of value.
var errStoredJSONNotObject = errors.New("stored JSON is not an object")

// decodeStoredJSONObject decodes stored JSON that must be an object or null
// under the platform's strict rule (canonicaljson.DecodeStrict): exactly one
// value, no duplicate member at any depth, valid Unicode and exact numbers.
// null decodes to a nil map. Callers classify its errors.
func decodeStoredJSONObject(data []byte) (map[string]any, error) {
	value, err := canonicaljson.DecodeStrict(data)
	if err != nil || value == nil {
		return nil, err
	}
	object, ok := value.(map[string]any)
	if !ok {
		return nil, errStoredJSONNotObject
	}
	return object, nil
}

var revisionsPositiveInteger = regexp.MustCompile(`^[1-9][0-9]*$`)

// canonicalRevisionsUUID reads a decoded JSON string that is a non-nil UUID in
// canonical lowercase form.
func canonicalRevisionsUUID(value any) (uuid.UUID, bool) {
	text, ok := value.(string)
	if !ok {
		return uuid.Nil, false
	}
	parsed, err := uuid.Parse(text)
	return parsed, err == nil && parsed != uuid.Nil && parsed.String() == text
}

// positiveRevisionsInt reads a decoded JSON number that is a positive int64
// written without sign, fraction, exponent or leading zero.
func positiveRevisionsInt(value any) (int64, bool) {
	number, ok := value.(json.Number)
	if !ok || !revisionsPositiveInteger.MatchString(number.String()) {
		return 0, false
	}
	parsed, err := strconv.ParseInt(number.String(), 10, 64)
	return parsed, err == nil && parsed >= 1
}
