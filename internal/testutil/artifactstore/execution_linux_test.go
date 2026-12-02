//go:build linux

package artifactstore

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRecordWorkAppendsToTheUnitRecord(t *testing.T) {
	file := filepath.Join(t.TempDir(), "unit.ndjson")
	// A process outside a unit records nothing.
	t.Setenv(ExecutionRecordName, "")
	RecordWork("migrate", Reused, "record_valid")
	if _, err := os.Stat(file); !os.IsNotExist(err) {
		t.Fatal("a process with no record file wrote one", err)
	}
	t.Setenv(ExecutionRecordName, file)
	RecordWork("migrate", Reused, "record_valid")
	RecordWork("server", Built, "record_absent")
	data, err := os.ReadFile(file)
	want := `{"work":{"mode":"reused","producer":"migrate","reason":"record_valid"}}` + "\n" +
		`{"work":{"mode":"built","producer":"server","reason":"record_absent"}}` + "\n"
	if err != nil || string(data) != want {
		t.Fatalf("appended %q, %v", data, err)
	}
	if info, err := os.Stat(file); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("the record file is not private", info, err)
	}
	// An appender never fails its caller.
	t.Setenv(ExecutionRecordName, filepath.Join(t.TempDir(), "missing", "unit.ndjson"))
	RecordWork("migrate", Installed, "receipt_stale")
}
