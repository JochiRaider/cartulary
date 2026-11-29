package harnessplan

import (
	"encoding/json"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
)

// ReadBoundary is launch state: what the runtime lets each confined unit read
// inside the checkout (TH-HARNESS-REQ-876). A cache-eligible unit may read
// its dependency closure, which is exactly what its key holds, and the
// registered output and cache roots. The boundary does not depend on the
// cache mode: a run that reuses nothing still refuses an undeclared read.
type ReadBoundary struct {
	// Units are the confined units. A unit that is absent runs unconfined:
	// its result is never reused, or it holds a row exception whose reason
	// the kernel cannot satisfy inside the boundary.
	Units map[string]UnitReads
	// Roots are the registered output and cache roots, relative to the
	// checkout. A root may hold "*" segments; the runtime resolves them when
	// it starts a unit.
	Roots []string
}

// UnitReads is one confined unit's part of the boundary.
type UnitReads struct {
	// Sources is the unit's dependency closure, as indices into the source
	// snapshot.
	Sources []int
	// Unkeyed are snapshot files the unit reads on which no result depends,
	// so the key leaves them out: the test files of the Go packages a Go
	// unit imports, and the profile's planning-validated paths.
	Unkeyed []int
	// Git lets the unit read Git's metadata: a unit that reads the checkout
	// as a whole may ask Git what the checkout holds.
	Git bool
}

// The read boundary's modes, as the run manifest states them.
const (
	readBoundaryEnforced = "enforced"
	readBoundaryOff      = "off"
)

func readBoundaryMode(unconfined bool) string {
	if unconfined {
		return readBoundaryOff
	}
	return readBoundaryEnforced
}

// readBoundary derives the boundary from the facts cache planning computed,
// before a cache mode of "off" discards them.
func readBoundary(in *Inputs, graph *Graph, facts []CacheFact, closures, unkeyed map[string][]int, roots []string) ReadBoundary {
	boundary := ReadBoundary{Units: map[string]UnitReads{}, Roots: roots}
	units := graph.Sorted()
facts:
	for i, fact := range facts {
		if !fact.Eligible {
			continue
		}
		reads := UnitReads{Sources: closures[*fact.DependencyDigest], Unkeyed: unkeyed[*fact.DependencyDigest]}
		if index := slices.IndexFunc(in.Cache.Profiles, func(c CacheProfile) bool { return c.ProfileID == *fact.ProfileID }); index >= 0 {
			for _, reason := range in.Cache.Profiles[index].exceptionReasons(units[i]) {
				if !rowExceptionReasons[reason].confined {
					continue facts
				}
				reads.Git = reads.Git || reason == reasonWholeRepository
			}
		}
		boundary.Units[fact.UnitID] = reads
	}
	return boundary
}

// outputRoots are the workspace layout's directories: the checkout's
// registered output and cache roots, without those another root contains.
func outputRoots(root string) ([]string, error) {
	var layout struct {
		Directories []struct {
			Path string `json:"path"`
		} `json:"directories"`
	}
	data, err := readBounded(filepath.Join(root, workspaceLayoutPath))
	if err != nil || json.Unmarshal(data, &layout) != nil {
		return nil, fmt.Errorf("%w: cannot read %s", ErrInput, workspaceLayoutPath)
	}
	var paths []string
	for _, directory := range layout.Directories {
		path := directory.Path
		if path == "" || filepath.IsAbs(path) || filepath.ToSlash(filepath.Clean(path)) != path || path == "." || path == ".." || strings.HasPrefix(path, "../") {
			return nil, fmt.Errorf("%w: %s names a directory outside the checkout: %q", ErrInput, workspaceLayoutPath, path)
		}
		paths = append(paths, path)
	}
	paths = dedupe(paths)
	var roots []string
	for _, path := range paths {
		if !slices.ContainsFunc(paths, func(other string) bool { return strings.HasPrefix(path, other+"/") }) {
			roots = append(roots, path)
		}
	}
	return roots, nil
}
