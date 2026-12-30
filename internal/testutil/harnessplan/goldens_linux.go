//go:build linux

package harnessplan

import (
	"encoding/json"
	"fmt"
	"path/filepath"
)

// goldenManifestPath is the generated list of the committed visual goldens.
const goldenManifestPath = "tools/frontend_visual_golden_manifest.json"

// replacedGoldens reads the committed goldens that REPLACE names for a
// snapshot update (TH-HARNESS-REQ-255), in order. The update selects every
// snapshot-producing row, and its reconciliation refuses a golden that none
// of them captures, so a committed golden is one of a selected row.
func replacedGoldens(root, file string) ([]string, error) {
	named, err := pathLines(root, "REPLACE", file)
	if err != nil {
		return nil, err
	}
	data, err := readBounded(filepath.Join(root, goldenManifestPath))
	if err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, goldenManifestPath, err)
	}
	var manifest struct {
		Goldens []struct {
			Path string `json:"path"`
		} `json:"goldens"`
	}
	if err := json.Unmarshal(data, &manifest); err != nil {
		return nil, fmt.Errorf("%w: %s: %v", ErrInput, goldenManifestPath, err)
	}
	committed := map[string]bool{}
	for _, golden := range manifest.Goldens {
		committed[golden.Path] = true
	}
	for _, name := range named {
		if !committed[name] {
			return nil, fmt.Errorf("%w: REPLACE names %s, which is not a committed golden", ErrSelection, name)
		}
	}
	return dedupe(named), nil
}
