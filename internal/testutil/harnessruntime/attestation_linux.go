//go:build linux

package harnessruntime

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/harnesslocal"
)

// sandboxInputs is the list an attested unit writes in its artifact
// directory: the repository paths its own sandbox bound, one to a line
// (G120). Such a unit builds a sandbox the kernel refuses inside the read
// boundary, so it runs unconfined, and its key is held by this list instead.
const sandboxInputs = "sandbox-inputs.txt"

// sandboxInputsLimit bounds the list's size.
const sandboxInputsLimit = 16 << 20

// attestedClosure is what an attested unit's sandbox may bind: the files of
// its closure, and the generated directories it reaches, whose inputs the
// closure holds.
type attestedClosure struct {
	files     map[string]bool
	generated []string
}

func (c attestedClosure) holds(path string) bool {
	return c.files[path] || slices.ContainsFunc(c.generated, func(directory string) bool { return strings.HasPrefix(path, directory+"/") })
}

// attested are the closures of the plan's attested units, by unit.
func (p *Plan) attested() map[string]attestedClosure {
	if p.source == nil {
		return nil
	}
	closures := map[string]attestedClosure{}
	for unit, reads := range p.source.ReadBoundary.Attested {
		files := make(map[string]bool, len(reads.Sources))
		for _, index := range reads.Sources {
			if index >= 0 && index < len(p.facts.SourceInputs) {
				files[p.facts.SourceInputs[index].Path] = true
			}
		}
		closures[unit] = attestedClosure{files: files, generated: slices.Clone(reads.Generated)}
	}
	return closures
}

// attestation checks a passed attested unit's list against its closure. It
// returns the unit's log line naming what is missing or outside, or nil when
// every bound input is in the closure.
func attestation(artifact, unitID string, closure attestedClosure) []byte {
	data, err := harnesslocal.ReadFile(filepath.Join(artifact, sandboxInputs), sandboxInputsLimit, false)
	text := strings.TrimSpace(string(data))
	if err != nil || text == "" {
		return fmt.Appendf(nil, "[SANDBOX-INPUTS] unit=%s missing=%s\n", unitID, sandboxInputs)
	}
	var outside []string
	for _, line := range strings.Split(text, "\n") {
		if line = strings.TrimSpace(line); line != "" && !closure.holds(line) {
			outside = append(outside, line)
		}
	}
	if len(outside) == 0 {
		return nil
	}
	slices.Sort(outside)
	shown := outside[:min(len(outside), 20)]
	return fmt.Appendf(nil, "[SANDBOX-INPUTS] unit=%s outside=%s (%d)\n", unitID, strings.Join(shown, ","), len(outside))
}

// attest fails a passed attested unit whose list is missing or names an
// input outside its closure: its key would not hold what its result
// depends on, so the result is never recorded.
func attest(r unitResult, artifact, unitID string, closure attestedClosure) unitResult {
	if r.Status != "passed" {
		return r
	}
	if line := attestation(artifact, unitID, closure); line != nil {
		r.Status = "failed"
		r.Failure = failed("config", "configuration_error")
		r.ExitCode = failureExitCode(r.Failure, "")
		r.Stderr = append(r.Stderr, line...)
	}
	return r
}
