package harnessplan

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// goAnswersDirectory keeps the Go command's answers in the graph cache
// between plans of one checkout. The package provider owns them (G94).
const goAnswersDirectory = GraphCacheDirectory + "/go-command"

// offlineLookup is how the Go command reports a module it may not fetch
// because its module sources are off (offlineModules).
const offlineLookup = "module lookup disabled by GOPROXY=off"

// goClosure asks the Go command for the import closure of paths.
func (p *cachePlanner) goClosure(variant gopackages.Variant, paths []string, tests bool) (map[string]gopackages.Package, error) {
	packages, err := p.packages.Closure(variant, paths, tests)
	return packages, missingModule(err)
}

// missingModule names the recovery for a closure the Go command could not
// load because the machine's module cache lacks a module: the planner's Go
// command is offline, so only the setup that fills the cache can supply it.
// The recovery leads the message, whose end a diagnostic's length may cut.
func missingModule(err error) error {
	if err == nil || !strings.Contains(err.Error(), offlineLookup) {
		return err
	}
	return fmt.Errorf("a Go module is not in the module cache (run make bootstrap PART=go): %w", err)
}

// snapshotView is the source snapshot as the package provider sees it: the
// files a plan is prepared from, each identified by its snapshot entry.
type snapshotView struct{ p *cachePlanner }

func (v snapshotView) View() string { return "snapshot" }

func (v snapshotView) Text(relative string) (string, error) { return v.p.text(relative) }

func (v snapshotView) Member(relative string) (gopackages.Member, bool) {
	index, ok := v.p.index(relative)
	if !ok {
		return gopackages.Member{}, false
	}
	return gopackages.Member{Path: relative, Identity: v.p.entry(index)}, true
}

func (v snapshotView) Members(directory string, deep bool) []gopackages.Member {
	var members []gopackages.Member
	for _, index := range v.p.rangeOf(directory + "/") {
		if relative := v.p.source[index].Path; deep || !strings.Contains(strings.TrimPrefix(relative, directory+"/"), "/") {
			members = append(members, gopackages.Member{Path: relative, Identity: v.p.entry(index)})
		}
	}
	return members
}

// goFiles adds a package's compiled and embedded files to set and returns
// the snapshot indices of its Go sources, whose directives the closure
// reads. A file the snapshot does not hold, such as a generated asset Git
// ignores, is another producer's output and is keyed through that producer.
func (p *cachePlanner) goFiles(pkg gopackages.Package, set members, from originID) []int {
	var sources []int
	for _, name := range slices.Concat(pkg.Files, pkg.TestFiles) {
		index, ok := p.index(path.Join(pkg.Dir, name))
		if !ok {
			continue
		}
		set.add(index, from)
		if strings.HasSuffix(name, ".go") {
			sources = append(sources, index)
		}
	}
	return sources
}

// goUnread adds the Go files of a package's directory that the Go command
// reads to load the package and does not compile: its tests, when another
// package imports it, and files its build constraints exclude.
func (p *cachePlanner) goUnread(pkg gopackages.Package, set map[int]bool) {
	for _, index := range p.rangeOf(pkg.Dir + "/") {
		if name := strings.TrimPrefix(p.source[index].Path, pkg.Dir+"/"); !strings.Contains(name, "/") && strings.HasSuffix(name, ".go") {
			set[index] = true
		}
	}
}

// moduleManifests adds the manifest and checksums of the module that holds a
// package directory: they fix the versions of everything outside the
// checkout that the package is built with.
func (p *cachePlanner) moduleManifests(directory string, set members) {
	for module := directory; ; module = path.Dir(module) {
		if _, ok := p.index(path.Join(module, "go.mod")); ok {
			from := p.origin(OriginModuleFiles, module, "")
			p.under(path.Join(module, "go.mod"), set, from)
			p.under(path.Join(module, "go.sum"), set, from)
			return
		}
		if module == "." {
			return
		}
	}
}
