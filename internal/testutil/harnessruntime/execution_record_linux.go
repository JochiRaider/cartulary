//go:build linux

package harnessruntime

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessunitexecution"
)

// A unit's execution record says how the unit executed, beyond whether it
// passed: what each producer in it did and how long each named stage of a
// long operation took (TH-HARNESS-REQ-881, G160). The unit's processes append
// facts to a file the runtime names in the unit's environment (the artifact
// store's RecordWork, and the Node and shell appenders); when the unit's
// process ends, the runtime folds the file into unit-execution/<unit>.json
// and removes it. A unit that recorded nothing, and a unit the cache
// replayed, has no record.
//
// The record is an observation and never fails its unit. A line that is not a
// well-formed fact, or facts beyond the bounds, mark the record incomplete.
const (
	// executionRecordName names the file a unit's processes append to.
	executionRecordName    = "CARTULARY_UNIT_EXECUTION_RECORD"
	unitExecutionDirectory = "unit-execution"
	// maximumExecutionFacts bounds the appended file the runtime reads.
	maximumExecutionFacts = 1 << 20
	maximumExecutionWork  = 64
	maximumExecutionStage = 256
)

var (
	executionProducer = regexp.MustCompile(`^[A-Za-z0-9_.:/-]{1,128}$`)
	executionReason   = regexp.MustCompile(`^[a-z0-9_]{1,64}$`)
	executionStage    = regexp.MustCompile(`^[A-Za-z0-9_.:/ -]{1,128}$`)
)

// unitExecutionFacts is the file a unit's processes append to.
func unitExecutionFacts(runRoot, unitID string) string {
	return filepath.Join(runRoot, unitExecutionDirectory, safeUnitName.ReplaceAllString(unitID, "-")+".ndjson")
}

// executionFact is one appended line: exactly one of its members is set.
type executionFact struct {
	Work *struct {
		Producer string `json:"producer"`
		Mode     string `json:"mode"`
		Reason   string `json:"reason"`
	} `json:"work"`
	Stage *struct {
		Name     string `json:"name"`
		Start    int64  `json:"start_unix_ms"`
		Duration int64  `json:"duration_ms"`
	} `json:"stage"`
}

// foldUnitExecution publishes the record of a unit whose process was launched
// at launched, from the facts the process appended, and removes the facts.
func foldUnitExecution(runRoot, unitID string, launched time.Time) {
	facts := unitExecutionFacts(runRoot, unitID)
	data, err := harnesslocal.ReadFile(facts, maximumExecutionFacts, true)
	_ = os.Remove(facts)
	if err != nil {
		return
	}
	work, stages, complete := []map[string]any{}, []map[string]any{}, true
	for _, line := range bytes.Split(data, []byte{'\n'}) {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var fact executionFact
		decoder := json.NewDecoder(bytes.NewReader(line))
		decoder.DisallowUnknownFields()
		if decoder.Decode(&fact) != nil || decoder.More() || (fact.Work == nil) == (fact.Stage == nil) {
			complete = false
			continue
		}
		switch {
		case fact.Work != nil:
			mode := fact.Work.Mode
			known := mode == "reused" || mode == "built" || mode == "installed"
			if !known || !executionProducer.MatchString(fact.Work.Producer) || !executionReason.MatchString(fact.Work.Reason) || len(work) == maximumExecutionWork {
				complete = false
				continue
			}
			work = append(work, map[string]any{"producer": fact.Work.Producer, "mode": mode, "reason": fact.Work.Reason})
		default:
			if !executionStage.MatchString(fact.Stage.Name) || fact.Stage.Duration < 0 || len(stages) == maximumExecutionStage {
				complete = false
				continue
			}
			stages = append(stages, map[string]any{"name": fact.Stage.Name, "offset_ms": max(0, fact.Stage.Start-launched.UnixMilli()), "duration_ms": fact.Stage.Duration})
		}
	}
	if len(work) == 0 && len(stages) == 0 && complete {
		return
	}
	document, err := documentBytes(harnessunitexecution.ID, map[string]any{"schema_id": harnessunitexecution.ID, "unit_id": unitID, "complete": complete, "work": work, "stages": stages})
	if err != nil {
		return
	}
	_ = harnesslocal.PublishNew(filepath.Join(runRoot, unitExecutionDirectory, safeUnitName.ReplaceAllString(unitID, "-")+".json"), append(document, '\n'))
}
