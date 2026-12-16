package canonicaljson_test

import (
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reporting/canonicaljson"
)

// TestReportingCanonicalJSONNestingDepth_Unit pins one nesting rule for both
// directions: Canonicalize and Marshal admit the same values, counting only
// arrays and objects, so a value one admits the other encodes.
func TestReportingCanonicalJSONNestingDepth_Unit(t *testing.T) {
	for _, levels := range []int{1, 5000, 5001, 10000, 10001, 20000} {
		raw := strings.Repeat("[", levels) + strings.Repeat("]", levels)
		var value any = []any{}
		for range levels - 1 {
			value = []any{value}
		}
		canonical, canonicalErr := canonicaljson.Canonicalize([]byte(raw))
		encoded, marshalErr := canonicaljson.Marshal(value)
		admitted := levels <= 10000
		if (canonicalErr == nil) != admitted || (marshalErr == nil) != admitted {
			t.Fatalf("%d levels: Canonicalize error %v, Marshal error %v, want admitted=%t", levels, canonicalErr, marshalErr, admitted)
		}
		if admitted && (string(canonical) != raw || string(encoded) != raw) {
			t.Fatalf("%d levels changed bytes", levels)
		}
	}

	// Objects count as arrays do, and interfaces and pointers between them
	// add no level.
	objects := func(levels int) any {
		var value any = map[string]any{}
		for range levels - 1 {
			inner := value
			value = map[string]any{"a": &inner}
		}
		return value
	}
	if _, err := canonicaljson.Marshal(objects(10000)); err != nil {
		t.Fatalf("10,000 nested objects behind pointers: %v", err)
	}
	if _, err := canonicaljson.Marshal(objects(10001)); err == nil {
		t.Fatal("10,001 nested objects were admitted")
	}

	// A cycle of indirections nests nothing; it is refused, not followed.
	var cycle any
	cycle = &cycle
	if _, err := canonicaljson.Marshal(cycle); err == nil {
		t.Fatal("a pointer cycle was admitted")
	}
}
