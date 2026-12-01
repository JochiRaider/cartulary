package harnessplan

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// scanMemoPath keeps what the planner scans out of source files, by content
// digest, between plans of one checkout (P6-5). The graph cache directory is
// machine state; the memo is never an input to a key.
const scanMemoPath = GraphCacheDirectory + "/source-scans.json"

const scanMemoSchemaID = "cartulary.harness_source_scan_memo.v7"

// scannerIdentity names the scanning rules a memo entry was made with, so a
// change to any pattern discards every entry.
var scannerIdentity = func() string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		scanMemoSchemaID, moduleFrom.String(), moduleBare.String(), moduleDynamic.String(),
		moduleRequire.String(), moduleComputed.String(), moduleNamed.String(), readsDirective.String(),
		moduleTestDouble.String(), moduleURL.String(),
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}()

// moduleScan is what a Node module's text says about its imports: whether it
// has a computed dynamic import that names no module, its relative specifiers
// in pattern order, and the repository paths its computed imports name.
type moduleScan struct {
	Computed   bool     `json:"computed"`
	Specifiers []string `json:"specifiers"`
	Named      []string `json:"named"`
	// Reads are the paths the module's reads directives name.
	Reads []string `json:"reads"`
	// Packages are the bare specifiers the module imports: installed
	// packages and workspace packages, which a file's import graph follows
	// (G112).
	Packages []string `json:"packages"`
	// Referenced are the relative paths a module names outside its imports:
	// the modules a test replaces or loads beside its imports, and the files
	// it resolves against its own URL.
	Referenced []string `json:"referenced"`
}

// sourceScans memoizes each scan by the scanned file's content digest. The
// digest is the snapshot's own, so an entry applies exactly to the bytes it
// was made from; only resolution against the snapshot happens per plan.
type sourceScans struct {
	SchemaID string                `json:"schema_id"`
	Scanner  string                `json:"scanner"`
	Modules  map[string]moduleScan `json:"modules"`
	// Reads are the paths a Go file's reads directives name, before they are
	// matched against the snapshot.
	Reads   map[string][]string `json:"reads"`
	changed bool
	// kept says the memo is read and written; otherwise it lives for one plan.
	kept bool
}

// loadSourceScans reads the memo when the checkout keeps one. A missing,
// unreadable or foreign memo is empty.
func loadSourceScans(root string, kept bool) *sourceScans {
	empty := &sourceScans{SchemaID: scanMemoSchemaID, Scanner: scannerIdentity, Modules: map[string]moduleScan{}, Reads: map[string][]string{}, kept: kept}
	if !kept {
		return empty
	}
	data, err := readBounded(filepath.Join(root, scanMemoPath))
	if err != nil {
		return empty
	}
	var memo sourceScans
	if json.Unmarshal(data, &memo) != nil || memo.SchemaID != scanMemoSchemaID || memo.Scanner != scannerIdentity || memo.Modules == nil || memo.Reads == nil {
		return empty
	}
	memo.kept = true
	return &memo
}

// save keeps only entries for content in the current snapshot and writes the
// memo when this plan added one. A memo that cannot be written is left as it
// was: it only saves work.
func (m *sourceScans) save(root string, source []SourceInput) {
	if !m.kept || !m.changed {
		return
	}
	current := make(map[string]bool, len(source))
	for _, input := range source {
		current[input.ByteDigest] = true
	}
	for digest := range m.Modules {
		if !current[digest] {
			delete(m.Modules, digest)
		}
	}
	for digest := range m.Reads {
		if !current[digest] {
			delete(m.Reads, digest)
		}
	}
	data, err := json.Marshal(m)
	if err != nil {
		return
	}
	path := filepath.Join(root, scanMemoPath)
	if os.MkdirAll(filepath.Dir(path), 0o755) == nil {
		_ = writeAtomic(path, data)
	}
}

// moduleScan returns a snapshot module's scan, from the memo when its content
// was scanned before.
func (p *cachePlanner) moduleScan(index int) (moduleScan, error) {
	digest := p.source[index].ByteDigest
	if scan, ok := p.scans.Modules[digest]; ok {
		return scan, nil
	}
	source, err := p.text(p.source[index].Path)
	if err != nil {
		return moduleScan{}, err
	}
	scan := moduleScan{Specifiers: []string{}, Reads: []string{}, Packages: []string{}, Referenced: []string{}}
	if scan.Named, scan.Computed = computedImports(source); scan.Named == nil {
		scan.Named = []string{}
	}
	for _, match := range readsDirective.FindAllStringSubmatch(source, -1) {
		scan.Reads = append(scan.Reads, strings.Fields(match[1])...)
	}
	// A module's own directory and its parent ("." and "..") are relative
	// specifiers too: they import that directory's index.
	relative := func(specifier string) bool {
		return specifier == "." || specifier == ".." || strings.HasPrefix(specifier, "./") || strings.HasPrefix(specifier, "../")
	}
	for _, pattern := range modulePatterns {
		for _, match := range pattern.FindAllStringSubmatch(source, -1) {
			switch specifier := match[1]; {
			case relative(specifier):
				scan.Specifiers = append(scan.Specifiers, specifier)
			case bareSpecifier(specifier):
				scan.Packages = append(scan.Packages, specifier)
			}
		}
	}
	for _, pattern := range []*regexp.Regexp{moduleTestDouble, moduleURL} {
		for _, match := range pattern.FindAllStringSubmatch(source, -1) {
			switch specifier := match[1]; {
			case relative(specifier):
				scan.Referenced = append(scan.Referenced, specifier)
			case bareSpecifier(specifier):
				scan.Packages = append(scan.Packages, specifier)
			}
		}
	}
	p.scans.Modules[digest], p.scans.changed = scan, true
	return scan, nil
}

// goReads returns the paths a snapshot Go file's reads directives name, from
// the memo when its content was scanned before.
func (p *cachePlanner) goReads(index int) ([]string, error) {
	digest := p.source[index].ByteDigest
	if reads, ok := p.scans.Reads[digest]; ok {
		return reads, nil
	}
	source, err := p.text(p.source[index].Path)
	if err != nil {
		return nil, err
	}
	reads := []string{}
	for _, match := range readsDirective.FindAllStringSubmatch(source, -1) {
		reads = append(reads, strings.Fields(match[1])...)
	}
	p.scans.Reads[digest], p.scans.changed = reads, true
	return reads, nil
}
