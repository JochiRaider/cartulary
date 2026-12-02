//go:build linux

package harnessruntime

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessunitexecution"
)

func TestRuntimeUnitExecution(t *testing.T) {
	launched := time.UnixMilli(1_000_000)
	fixture := func(t *testing.T, unit, facts string) (root string) {
		t.Helper()
		root = t.TempDir()
		if err := os.Mkdir(filepath.Join(root, unitExecutionDirectory), 0700); err != nil {
			t.Fatal(err)
		}
		if facts != "" {
			if err := os.WriteFile(unitExecutionFacts(root, unit), []byte(facts), 0600); err != nil {
				t.Fatal(err)
			}
		}
		foldUnitExecution(root, unit, launched)
		if _, err := os.Stat(unitExecutionFacts(root, unit)); !os.IsNotExist(err) {
			t.Fatal("the appended facts outlived the unit", err)
		}
		return root
	}
	record := func(t *testing.T, root, name string) map[string]any {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, unitExecutionDirectory, name))
		if err != nil {
			t.Fatal(err)
		}
		value, err := harnessschema.Decode(data)
		if err != nil || harnessschema.Validate(harnessunitexecution.ID, value) != nil {
			t.Fatalf("the record does not validate: %s", data)
		}
		var document map[string]any
		if err := json.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		return document
	}
	t.Run("facts become the unit's validated record", func(t *testing.T) {
		root := fixture(t, "operation:harness.build_migrate", `{"work":{"producer":"migrate","mode":"reused","reason":"record_valid"}}
{"stage":{"name":"build image","start_unix_ms":1000250,"duration_ms":40}}

{"stage":{"name":"before launch","start_unix_ms":999000,"duration_ms":5}}
`)
		got := record(t, root, "operation-harness.build_migrate.json")
		work, stages := got["work"].([]any), got["stages"].([]any)
		if got["unit_id"] != "operation:harness.build_migrate" || got["complete"] != true || len(work) != 1 || len(stages) != 2 {
			t.Fatal(got)
		}
		if first := stages[0].(map[string]any); first["name"] != "build image" || first["offset_ms"] != float64(250) || first["duration_ms"] != float64(40) {
			t.Fatal("a stage's offset is not from the unit's launch", first)
		}
		if early := stages[1].(map[string]any); early["offset_ms"] != float64(0) {
			t.Fatal("a stage before the launch has a negative offset", early)
		}
		if info, err := os.Stat(filepath.Join(root, unitExecutionDirectory, "operation-harness.build_migrate.json")); err != nil || info.Mode().Perm() != 0600 {
			t.Fatal("the record is not private", info, err)
		}
	})
	t.Run("a fact that is not well formed marks the record incomplete", func(t *testing.T) {
		for name, facts := range map[string]string{
			"not JSON":           "work reused\n",
			"an unknown member":  `{"work":{"producer":"migrate","mode":"reused","reason":"record_valid","extra":1}}` + "\n",
			"an unknown mode":    `{"work":{"producer":"migrate","mode":"skipped","reason":"record_valid"}}` + "\n",
			"a free-text reason": `{"work":{"producer":"migrate","mode":"built","reason":"Because It Changed"}}` + "\n",
			"both members":       `{"work":{"producer":"migrate","mode":"built","reason":"forced"},"stage":{"name":"x","start_unix_ms":1,"duration_ms":1}}` + "\n",
			"a negative span":    `{"stage":{"name":"build","start_unix_ms":1000000,"duration_ms":-1}}` + "\n",
		} {
			good := `{"work":{"producer":"server","mode":"built","reason":"record_absent"}}` + "\n"
			got := record(t, fixture(t, "unit", facts+good), "unit.json")
			if got["complete"] != false || len(got["work"].([]any)) != 1 || len(got["stages"].([]any)) != 0 {
				t.Fatal(name, got)
			}
		}
	})
	t.Run("a unit that recorded nothing has no record", func(t *testing.T) {
		for _, facts := range []string{"", "\n\n"} {
			root := fixture(t, "unit", facts)
			if entries, err := os.ReadDir(filepath.Join(root, unitExecutionDirectory)); err != nil || len(entries) != 0 {
				t.Fatal(entries, err)
			}
		}
	})
}
