// Package executableinput reads the executable-input policy and classifies
// repository paths by it (TH-HARNESS-REQ-606, REQ-607). It is the Go half of
// tools/harness/contract/documentation-paths.mjs; both classify the shared
// corpus tools/harness/tests/fixtures/documentation-path-corpus.json alike.
package executableinput

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/executableinputpolicy"
)

// PolicyPath is the policy's repository-relative path.
const PolicyPath = "tools/executable_input_policy.json"

const maxPolicyBytes = 64 << 10

// Policy names the roots; the documentation file types are fixed here.
type Policy struct {
	RestrictedRoots               []string `json:"restricted_roots"`
	DocumentationMaintenanceRoots []string `json:"documentation_maintenance_roots"`
	MachineEvidenceRoots          []string `json:"machine_evidence_roots"`
}

// Class is a repository path's documentation classification.
type Class string

const (
	Restricted               Class = "restricted"
	DocumentationMaintenance Class = "documentation_maintenance"
	DocumentationFile        Class = "documentation_file"
	Admitted                 Class = "admitted"
)

var markdownExtensions = []string{"markdown", "md", "mdown", "mdwn", "mkd", "mkdn", "mkdown"}

var documentationSegment = regexp.MustCompile(`(?i)(\.(` + strings.Join(markdownExtensions, "|") + `)$|^readme(\.|$))`)

// IsDocumentationFileSegment reports a README segment or a Markdown name.
func IsDocumentationFileSegment(segment string) bool {
	return documentationSegment.MatchString(segment)
}

// Classify judges a repository-relative path alone. The directories that
// contain a checkout or a run root are never classified.
func (policy Policy) Classify(relative string) Class {
	within := func(roots []string) bool {
		return slices.ContainsFunc(roots, func(root string) bool {
			return relative == root || strings.HasPrefix(relative, root+"/")
		})
	}
	switch {
	case within(policy.RestrictedRoots):
		return Restricted
	case within(policy.DocumentationMaintenanceRoots):
		return DocumentationMaintenance
	case slices.ContainsFunc(strings.Split(relative, "/"), IsDocumentationFileSegment):
		return DocumentationFile
	}
	return Admitted
}

// Pathspec is Git's pathspec for the executable repository inputs. Git
// prunes these before it inspects untracked directories; the classifier
// still judges every path Git returns.
func (policy Policy) Pathspec() []string {
	pathspec := []string{"."}
	for _, root := range slices.Concat(policy.RestrictedRoots, policy.DocumentationMaintenanceRoots) {
		pathspec = append(pathspec, ":(top,exclude,literal)"+root)
	}
	patterns := make([]string, 0, len(markdownExtensions)+4)
	for _, extension := range markdownExtensions {
		patterns = append(patterns, "*."+extension)
	}
	for _, pattern := range append(patterns, "README", "README.*", "**/README", "**/README.*") {
		pathspec = append(pathspec, ":(exclude,icase)"+pattern)
	}
	return pathspec
}

// Load reads and validates the policy of the checkout at root.
func Load(root string) (Policy, error) {
	//cartulary:reads tools/executable_input_policy.json
	file, err := os.Open(filepath.Join(root, PolicyPath))
	if err != nil {
		return Policy{}, err
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxPolicyBytes+1))
	if err != nil {
		return Policy{}, err
	}
	if len(data) > maxPolicyBytes {
		return Policy{}, fmt.Errorf("%s exceeds %d bytes", PolicyPath, maxPolicyBytes)
	}
	value, err := harnessschema.Decode(data)
	if err != nil || harnessschema.Validate(executableinputpolicy.ID, value) != nil {
		return Policy{}, harnessschema.ErrInvalid
	}
	var policy Policy
	if err := json.Unmarshal(data, &policy); err != nil {
		return Policy{}, err
	}
	for _, roots := range [][]string{policy.RestrictedRoots, policy.DocumentationMaintenanceRoots, policy.MachineEvidenceRoots} {
		if !slices.IsSorted(roots) {
			return Policy{}, errors.New(PolicyPath + " roots must be ASCII-sorted")
		}
	}
	return policy, nil
}
