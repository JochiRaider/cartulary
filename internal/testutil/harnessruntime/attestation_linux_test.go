//go:build linux

package harnessruntime

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRuntimeAttestation covers G120: a unit that builds a sandbox of its own
// runs unconfined and lists the inputs its sandbox bound; a passed result
// whose list is missing, empty or names a path outside the unit's closure
// fails as a configuration error, naming what is wrong, so it is never
// recorded; a list inside the closure, and a result that did not pass, are
// left as they are.
func TestRuntimeAttestation(t *testing.T) {
	closure := attestedClosure{files: map[string]bool{"cmd/server/main.go": true, "contracts/index.json": true}, generated: []string{"internal/web/assets/generated"}}
	passed := unitResult{Status: "passed", Stderr: []byte("ran\n")}
	for name, test := range map[string]struct {
		list   *string
		status string
		line   string
	}{
		"missing":            {status: "failed", line: "[SANDBOX-INPUTS] unit=operation:harness.check missing=sandbox-inputs.txt\n"},
		"empty":              {list: new(string), status: "failed", line: "[SANDBOX-INPUTS] unit=operation:harness.check missing=sandbox-inputs.txt\n"},
		"inside the closure": {list: ptr("cmd/server/main.go\ncontracts/index.json\ninternal/web/assets/generated/manifest.json\n"), status: "passed"},
		"outside the closure": {list: ptr("contracts/index.json\napps/web/main.ts\ndocs/notes.md\ninternal/web/assets/generated-other/x\n"), status: "failed",
			line: "[SANDBOX-INPUTS] unit=operation:harness.check outside=apps/web/main.ts,docs/notes.md,internal/web/assets/generated-other/x (3)\n"},
	} {
		t.Run(name, func(t *testing.T) {
			artifact := t.TempDir()
			if err := os.Chmod(artifact, 0o700); err != nil {
				t.Fatal(err)
			}
			if test.list != nil {
				if err := os.WriteFile(filepath.Join(artifact, sandboxInputs), []byte(*test.list), 0o600); err != nil {
					t.Fatal(err)
				}
			}
			r := attest(passed, artifact, "operation:harness.check", closure)
			if r.Status != test.status || !strings.HasPrefix(string(r.Stderr), "ran\n") || strings.TrimPrefix(string(r.Stderr), "ran\n") != test.line {
				t.Fatalf("status %s, log %q", r.Status, r.Stderr)
			}
			if test.status == "failed" && (r.Failure == nil || r.Failure.Class != "config" || r.Failure.Reason != "configuration_error" || r.ExitCode != 2) {
				t.Fatalf("failure %+v, exit %d", r.Failure, r.ExitCode)
			}
		})
	}
	failed := unitResult{Status: "failed", Failure: failed("product", "test_assertion_failure"), ExitCode: 10}
	if r := attest(failed, t.TempDir(), "operation:harness.check", closure); r.Status != "failed" || r.Failure.Reason != "test_assertion_failure" || len(r.Stderr) != 0 {
		t.Fatalf("a failed unit was attested: %+v", r)
	}
}

func ptr(value string) *string { return &value }
