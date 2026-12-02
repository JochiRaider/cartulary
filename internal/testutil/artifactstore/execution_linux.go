//go:build linux

package artifactstore

import (
	"encoding/json"
	"os"
	"syscall"
)

// A unit's execution record says how the unit executed, beyond whether it
// passed (TH-HARNESS-REQ-881, G160). The runtime names a file in the unit's
// environment; the unit's processes append one JSON line per fact, and the
// runtime folds the lines into the unit's validated record when the unit
// ends. A producer's fact is its work: whether it reused what the store held,
// built it or installed it, and why.
//
// The record is an observation: RecordWork never fails its caller, and a
// process outside a unit, which has no file, records nothing. The Node form
// is tools/harness/runtime/unit-execution-record.mjs.

// ExecutionRecordName names the file a unit's processes append to.
const ExecutionRecordName = "CARTULARY_UNIT_EXECUTION_RECORD"

// Work modes.
const (
	Reused    = "reused"
	Built     = "built"
	Installed = "installed"
)

// RecordWork appends what a producer did, and why, to the unit's record.
func RecordWork(producer, mode, reason string) {
	name := os.Getenv(ExecutionRecordName)
	if name == "" {
		return
	}
	line, err := json.Marshal(map[string]any{"work": map[string]any{"producer": producer, "mode": mode, "reason": reason}})
	if err != nil {
		return
	}
	// One short write in append mode keeps concurrent appenders' lines whole.
	file, err := os.OpenFile(name, os.O_WRONLY|os.O_APPEND|os.O_CREATE|syscall.O_NOFOLLOW, 0o600)
	if err != nil {
		return
	}
	_, _ = file.Write(append(line, '\n'))
	_ = file.Close()
}
