package revisions

import (
	"encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
)

// TestStoredJSONDecodersAreStrict_Unit proves that every root decoder of
// stored JSON applies the platform's strict rule: one value, no duplicate
// member at any depth, valid Unicode and exact numbers. It also proves that
// decoded values compare and copy without encoding exactly as they would by
// their encodings.
func TestStoredJSONDecodersAreStrict_Unit(t *testing.T) {
	decoders := map[string]func([]byte) (any, error){
		"stored object":   func(data []byte) (any, error) { return decodeStoredJSONObject(data) },
		"history value":   func(data []byte) (any, error) { return decodeHistoryValue(data) },
		"rollback value":  func(data []byte) (any, error) { return decodeRollbackValue(data) },
		"database value":  decodeDatabaseJSON,
		"database object": func(data []byte) (any, error) { return decodeDatabaseJSONObject(data) },
	}
	rejected := map[string]string{
		"duplicate member":         `{"record":{"row_version":1},"record":{"row_version":2}}`,
		"nested duplicate member":  `{"record":{"row_version":1,"row_version":2}}`,
		"escaped duplicate member": `{"record":{"row_version":1,"row_version":2}}`,
		"duplicate inside array":   `{"items":[{"id":1,"id":2}]}`,
		"lone surrogate escape":    `{"record":{"title":"a\ud800b"}}`,
		"invalid UTF-8":            "{\"record\":{\"title\":\"a\xffb\"}}",
		"trailing value":           `{} {}`,
		"truncated":                `{"record":`,
	}
	for name, decode := range decoders {
		t.Run(name, func(t *testing.T) {
			value, err := decode([]byte(`{"record":{"row_version":9007199254740993,"title":"a😀b"}}`))
			if err != nil {
				t.Fatalf("valid stored object rejected: %v", err)
			}
			encoded, err := json.Marshal(value)
			if err != nil || string(encoded) != `{"record":{"row_version":9007199254740993,"title":"a😀b"}}` {
				t.Fatalf("valid stored object = %s, %v", encoded, err)
			}
			for input, raw := range rejected {
				if value, err := decode([]byte(raw)); err == nil {
					t.Errorf("%s accepted as %#v", input, value)
				}
			}
		})
	}
	t.Run("decoded values compare and copy as their encodings", func(t *testing.T) {
		decoded := func(raw string) map[string]any {
			value, err := decodeStoredJSONObject([]byte(raw))
			if err != nil {
				t.Fatal(err)
			}
			return value
		}
		encodingEqual := func(left, right any) bool {
			leftJSON, leftErr := json.Marshal(left)
			rightJSON, rightErr := json.Marshal(right)
			return leftErr == nil && rightErr == nil && string(leftJSON) == string(rightJSON)
		}
		document := `{"cells":{"title":"a😀b","tags":["x","y"],"count":12,"ratio":1.50,"flag":true,"none":null},"empty":{},"list":[]}`
		pairs := map[string][2]any{
			"equal documents":            {decoded(document), decoded(`{"list":[],"empty":{},"cells":{"none":null,"flag":true,"ratio":1.50,"count":12,"tags":["x","y"],"title":"a😀b"}}`)},
			"changed member":             {decoded(document), decoded(`{"cells":{"title":"a😀c","tags":["x","y"],"count":12,"ratio":1.50,"flag":true,"none":null},"empty":{},"list":[]}`)},
			"missing member":             {decoded(`{"a":1,"b":2}`), decoded(`{"a":1,"c":2}`)},
			"extra member":               {decoded(`{"a":1}`), decoded(`{"a":1,"b":2}`)},
			"array order":                {decoded(`{"a":["x","y"]}`), decoded(`{"a":["y","x"]}`)},
			"array length":               {decoded(`{"a":["x"]}`), decoded(`{"a":["x","x"]}`)},
			"number lexical form":        {decoded(`{"a":1}`), decoded(`{"a":1.0}`)},
			"number and string":          {decoded(`{"a":1}`), decoded(`{"a":"1"}`)},
			"null and absent object":     {nil, map[string]any(nil)},
			"null and empty array":       {[]any(nil), []any{}},
			"number and float":           {json.Number("1"), float64(1)},
			"typed and decoded array":    {[]string{"a"}, []any{"a"}},
			"invalid UTF-8 strings":      {"a\xffb", "a\xfeb"},
			"invalid number literal":     {json.Number("01"), json.Number("01")},
			"unencodable value":          {map[string]any{"a": func() {}}, map[string]any{"a": func() {}}},
			"booleans":                   {true, false},
			"null and false":             {nil, false},
			"nested decoded and foreign": {decoded(`{"a":{"b":1}}`), map[string]any{"a": map[string]int{"b": 1}}},
		}
		for name, pair := range pairs {
			for _, order := range [][2]any{pair, {pair[1], pair[0]}} {
				if got, want := sameJSON(order[0], order[1]), encodingEqual(order[0], order[1]); got != want {
					t.Errorf("%s: sameJSON = %v, encodings equal = %v", name, got, want)
				}
			}
		}
		roundTrip := func(value map[string]any) (map[string]any, error) {
			encoded, err := json.Marshal(value)
			if err != nil {
				return nil, err
			}
			return decodeStoredJSONObject(encoded)
		}
		for _, raw := range []string{
			document,
			`{"n":[1.50,1e2,-0,0.000,9007199254740993,-12E-3],"s":"<a & b>\u00e9\u2028😀","k\u00e9y":{"":[{}]}}`,
		} {
			original := decoded(raw)
			copied, err := cloneJSONMap(original)
			want, wantErr := roundTrip(original)
			if err != nil || wantErr != nil || !reflect.DeepEqual(copied, want) {
				t.Fatalf("copy of %s = %#v, %v; round trip %#v, %v", raw, copied, err, want, wantErr)
			}
			copied["changed"] = true
			for _, member := range copied {
				if object, ok := member.(map[string]any); ok {
					object["changed"] = true
				}
				if array, ok := member.([]any); ok && len(array) > 0 {
					array[0] = "changed"
				}
			}
			if !reflect.DeepEqual(original, decoded(raw)) {
				t.Fatalf("changing the copy changed the original: %#v", original)
			}
		}
		deep := any("leaf")
		for range maxDecodedJSONDepth {
			deep = []any{deep}
		}
		if _, ok := cloneDecodedJSON(map[string]any{"a": deep}, 0); ok {
			t.Error("value deeper than the strict decoder admits copied structurally")
		}
		if _, ok := cloneDecodedJSON(deep, 0); !ok {
			t.Error("value at the strict decoder's depth limit not copied structurally")
		}
		// Values outside the decoder's types take the round trip, which
		// normalizes, repairs or rejects them as before.
		for name, value := range map[string]map[string]any{
			"float":            {"a": 1.5},
			"typed list":       {"a": []string{"x"}},
			"nil list":         {"a": []any(nil)},
			"nil object":       {"a": map[string]any(nil)},
			"invalid string":   {"a": "x\xffy"},
			"invalid key":      {"x\xffy": "a"},
			"invalid number":   {"a": json.Number("01")},
			"unencodable item": {"a": func() {}},
		} {
			if copied, ok := cloneDecodedJSON(value, 0); ok {
				t.Errorf("%s copied structurally: %#v", name, copied)
			}
			copied, err := cloneJSONMap(value)
			want, wantErr := roundTrip(value)
			if (err == nil) != (wantErr == nil) || !reflect.DeepEqual(copied, want) {
				t.Errorf("%s copy = %#v, %v; round trip %#v, %v", name, copied, err, want, wantErr)
			}
		}
	})
	t.Run("absent and non-object values", func(t *testing.T) {
		if value, err := decodeStoredJSONObject([]byte("null")); err != nil || value != nil {
			t.Fatalf("null = %#v, %v", value, err)
		}
		for _, raw := range []string{`[]`, `"record"`, `1`, `true`} {
			if _, err := decodeStoredJSONObject([]byte(raw)); !errors.Is(err, errStoredJSONNotObject) {
				t.Errorf("non-object %s error = %v", raw, err)
			}
		}
		if _, err := decodeHistoryValue([]byte(`{"a":1,"a":2}`)); !errors.Is(err, historycontract.ErrInvalidFacts) {
			t.Errorf("history duplicate error = %v, want invalid retained facts", err)
		}
	})
}
