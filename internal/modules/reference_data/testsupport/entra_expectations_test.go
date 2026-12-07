package testsupport

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

func TestEntraCorpusExpectations_Unit(t *testing.T) {
	manifest, members := corpusDatasetMembers(t, "entra")
	if err := checkEntraBaseline(checkout.Root(t), manifest, members["payload/objects.ndjson"]); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"unchanged", "historical missing", "historical changed", "summary changed", "null description", "wrong index", "source revision", "source digest", "source URL", "missing provenance", "duplicate provenance", "publisher", "SPN", "deprecated", "replacement", "extensions"} {
		t.Run(mode, func(t *testing.T) {
			m := manifest
			m.Artifacts = slices.Clone(manifest.Artifacts)
			lines := strings.Split(strings.TrimSuffix(string(members["payload/objects.ndjson"]), "\n"), "\n")
			rows := make([]map[string]any, len(lines))
			historical, summary, empty := -1, -1, -1
			for i, line := range lines {
				if err := json.Unmarshal([]byte(line), &rows[i]); err != nil {
					t.Fatal(err)
				}
				text, hasText := rows[i]["description"].(string)
				if !hasText {
					empty = i
				} else if strings.HasPrefix(text, "Catalog note:") {
					historical = i
				} else {
					summary = i
				}
			}
			if historical < 0 || summary < 0 || empty < 0 {
				t.Fatal("missing description classes")
			}
			source := rows[historical]["source_refs"].([]any)[0].(map[string]any)
			index := int(source["artifact_index"].(float64))
			switch mode {
			case "historical missing":
				delete(rows[historical], "description")
			case "historical changed":
				rows[historical]["description"] = "Current application"
			case "summary changed":
				rows[summary]["description"] = "Unsupported editorial text"
			case "null description":
				rows[empty]["description"] = "Invented description"
			case "wrong index":
				source["artifact_index"] = (index + 1) % len(m.Artifacts)
			case "source revision":
				m.Artifacts[index].Version = "different-pinned-revision"
			case "source digest":
				m.Artifacts[index].SHA256 = strings.Repeat("a", 64)
			case "source URL":
				m.Artifacts[index].Ref += "?other-source"
			case "missing provenance":
				rows[historical]["source_refs"] = []any{}
			case "duplicate provenance":
				rows[historical]["source_refs"] = []any{source, source}
			case "publisher":
				rows[historical]["data"].(map[string]any)["publisher"] = nil
			case "SPN":
				rows[historical]["data"].(map[string]any)["service_principal_names"] = []string{"synthetic"}
			case "deprecated":
				rows[historical]["deprecated"] = true
			case "replacement":
				rows[historical]["replacement_object_id"] = rows[summary]["object_id"]
			case "extensions":
				rows[historical]["data"].(map[string]any)["extensions"] = map[string]any{"extra": true}
			}
			for i, row := range rows {
				b, err := canonicaljson.Marshal(row)
				if err != nil {
					t.Fatal(err)
				}
				lines[i] = string(b)
			}
			err := checkEntraBaseline(checkout.Root(t), m, []byte(strings.Join(lines, "\n")+"\n"))
			if mode == "unchanged" {
				if err != nil {
					t.Fatal("unmutated re-encoded corpus rejected", err)
				}
				return
			}
			if err == nil {
				t.Fatal("corpus oracle admitted", mode)
			}
		})
	}
}
