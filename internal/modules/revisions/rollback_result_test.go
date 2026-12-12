package revisions

import (
	"encoding/json"
	"testing"
)

func TestRollbackStoredValuesPreserveJSONNumbers_Unit(t *testing.T) {
	for _, want := range []json.Number{"9007199254740993", "9223372036854775807"} {
		t.Run(string(want), func(t *testing.T) {
			value, err := decodeRollbackValue([]byte(`{"record":{"row_version":` + string(want) + `},"source":{"row_version":` + string(want) + `,"confidence_score":25},"nested":[` + string(want) + `]}`))
			if err != nil {
				t.Fatal(err)
			}
			for _, member := range []string{"record", "source"} {
				if got := value[member].(map[string]any)["row_version"]; got != want {
					t.Errorf("%s version = %#v, want %s", member, got, want)
				}
			}
			if got := value["nested"].([]any)[0]; got != want {
				t.Errorf("nested value = %#v, want %s", got, want)
			}
			if got := value["source"].(map[string]any)["confidence_score"]; got != json.Number("25") {
				t.Errorf("score = %#v, want exact 25", got)
			}
		})
	}
	for _, raw := range []string{"", "null"} {
		if value, err := decodeRollbackValue([]byte(raw)); err != nil || value != nil {
			t.Errorf("absent snapshot %q = %#v, %v", raw, value, err)
		}
	}
	for _, raw := range []string{`{"record":`, `[]`, `{} {}`, `{} null`, `{} invalid`} {
		if _, err := decodeRollbackValue([]byte(raw)); err == nil {
			t.Errorf("invalid stored snapshot %q accepted", raw)
		}
	}
}
