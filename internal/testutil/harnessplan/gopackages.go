package harnessplan

import (
	"path"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// goAnswersDirectory keeps the Go command's answers in the graph cache
// between plans of one checkout. The package provider owns them (G94).
const goAnswersDirectory = GraphCacheDirectory + "/go-command"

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
