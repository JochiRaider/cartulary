package harnessplan

import "slices"

// Why a file is in a closure (G97). A dependency closure is composed from
// several contributors: the packages a unit runs and imports, its runner, its
// fixtures, what its code declares it reads, and so on. Each member has one
// origin: the first contributor that brought it, in the order the closure is
// composed. Reads directives are followed after the code that carries them,
// so a directive's origin holds the files it adds to a key beyond what the
// unit already held. The origins partition the closure: their counts add up
// to its size.

// The kinds of origin.
const (
	// OriginSelectedPackage is a Go package a unit's rows select: everything
	// beneath its directory.
	OriginSelectedPackage = "selected_package"
	// OriginImportedPackage is a Go package of the checkout the selected
	// packages import: the files the Go command compiles and embeds for it.
	OriginImportedPackage = "imported_package"
	// OriginModuleFiles are a Go module's manifest and checksums.
	OriginModuleFiles = "module_files"
	// OriginRuntimeBinary is what a built binary the unit runs is made
	// from: a package of its import closure, the declarations that name its
	// producer, or a declared input of what it embeds.
	OriginRuntimeBinary = "runtime_binary"
	// OriginFixtureRoot is a fixture root a row declares.
	OriginFixtureRoot = "fixture_root"
	// OriginServicePackage is a package of a service a service-backed unit
	// uses, by the registry's services.
	OriginServicePackage = "service_package"
	// OriginRunner is the row runner: a Go package of it, or a Node entry
	// module with the modules it imports.
	OriginRunner = "runner"
	// OriginReadsDirective is a path a reads directive names; File is the
	// file that carries the directive. A declared Node module brings the
	// modules it imports.
	OriginReadsDirective = "reads_directive"
	// OriginWorkspace is a frontend workspace: everything beneath its root.
	OriginWorkspace = "workspace"
	// OriginWorkspaceImport is a repository module a workspace's files
	// import from outside every workspace, with the modules it imports.
	OriginWorkspaceImport = "workspace_import"
	// OriginPackageManager is a package manager manifest.
	OriginPackageManager = "package_manager"
	// OriginRegisteredRoot is a root of a profile's registered broad closure.
	OriginRegisteredRoot = "registered_root"
	// OriginSnapshot is the whole source snapshot, for a row exception keyed
	// on it.
	OriginSnapshot = "snapshot"
	// OriginImportGraph is a Vitest file's import graph (G115): the file, the
	// modules it reaches, what they declare and the file's snapshot file;
	// Path is the file. A browser group's candidate closure names its first
	// spec.
	OriginImportGraph = "import_graph"
	// OriginWorkspaceConfig are the configuration files directly beneath a
	// workspace a Vitest file's graph enters.
	OriginWorkspaceConfig = "workspace_config"
)

var originKinds = []string{
	OriginFixtureRoot, OriginImportGraph, OriginImportedPackage, OriginModuleFiles, OriginPackageManager, OriginReadsDirective, OriginRegisteredRoot,
	OriginRunner, OriginRuntimeBinary, OriginSelectedPackage, OriginServicePackage, OriginSnapshot, OriginWorkspace, OriginWorkspaceConfig, OriginWorkspaceImport,
}

// Origin is why files are in a dependency closure.
type Origin struct {
	Kind string `json:"kind"`
	// Path is what brought the files, relative to the checkout: a package
	// directory, a module's root, a registered root, a Node module, or the
	// path a directive names. It is empty for the whole snapshot.
	Path string `json:"path"`
	// File is the file that carries a reads directive; empty for every other
	// kind.
	File string `json:"file"`
}

// ClosureOrigins partitions one dependency closure by origin.
type ClosureOrigins struct {
	Origins []Origin `json:"origins"`
	// Runs are [position in Origins, count] pairs that walk the closure's
	// members in the order of its indices: count consecutive members have
	// that origin.
	Runs [][2]int `json:"runs"`
}

// Of returns the position in Origins of each member of a closure with size
// members, in the order of its indices, or nil when the runs do not describe
// exactly that many.
func (c ClosureOrigins) Of(size int) []int {
	positions := make([]int, 0, size)
	for _, run := range c.Runs {
		if run[0] < 0 || run[0] >= len(c.Origins) || run[1] < 1 || len(positions)+run[1] > size {
			return nil
		}
		for range run[1] {
			positions = append(positions, run[0])
		}
	}
	if len(positions) != size {
		return nil
	}
	return positions
}

// Directive is one path of a reads directive: the file that carries the
// directive and a path it names.
type Directive struct {
	File string `json:"file"`
	Path string `json:"path"`
}

// originID names an origin while closures are composed.
type originID int32

// reached is the origin of a module in a module closure that has none of its
// own yet: whoever asks for the closure says why it did.
const reached originID = 0

// members is a closure under construction: each snapshot file, by index,
// with the origin that brought it first. A planner that tracks contributors
// (G112) also keeps, for a file more than one contributor brought, the later
// ones: what a file's closure would lose if one origin left it is the files
// that origin alone brought. A planner that does not track keeps no list, so
// planning pays nothing for it.
type members struct {
	first map[int]originID
	also  map[int][]originID
}

// newMembers returns an empty set that tracks contributors when the planner
// does.
func (p *cachePlanner) newMembers(capacity int) members {
	set := members{first: make(map[int]originID, capacity)}
	if p.track {
		set.also = map[int][]originID{}
	}
	return set
}

// size is how many files the set holds.
func (m members) size() int { return len(m.first) }

// holds reports whether the set holds a file.
func (m members) holds(index int) bool {
	_, held := m.first[index]
	return held
}

// remove takes a file out of the set.
func (m members) remove(index int) {
	delete(m.first, index)
	if m.also != nil {
		delete(m.also, index)
	}
}

// add records a file with the contributor that brought it: the first, or,
// when tracking, a later one.
func (m members) add(index int, from originID) {
	held, ok := m.first[index]
	if !ok {
		m.first[index] = from
		return
	}
	if m.also != nil && held != from && !slices.Contains(m.also[index], from) {
		m.also[index] = append(m.also[index], from)
	}
}

// merge adds another set's files with all their contributors; those that
// were only reached take the origin the caller gives.
func (m members) merge(other members, as originID) {
	for index, from := range other.first {
		if from == reached {
			from = as
		}
		m.add(index, from)
	}
	for index, froms := range other.also {
		for _, from := range froms {
			if from == reached {
				from = as
			}
			m.add(index, from)
		}
	}
}

// origin interns an origin.
func (p *cachePlanner) origin(kind, path, file string) originID {
	source := Origin{Kind: kind, Path: path, File: file}
	if id, ok := p.originIDs[source]; ok {
		return id
	}
	if p.originIDs == nil {
		// Position zero is the reached origin, which names nothing.
		p.originIDs, p.origins = map[Origin]originID{}, []Origin{{}}
	}
	id := originID(len(p.origins))
	p.origins, p.originIDs[source] = append(p.origins, source), id
	return id
}

// closureOrigins is a composed closure's partition by origin.
func (p *cachePlanner) closureOrigins(c closure) ClosureOrigins {
	result := ClosureOrigins{Origins: []Origin{}, Runs: [][2]int{}}
	positions := map[originID]int{}
	for _, from := range c.origins {
		position, ok := positions[from]
		if !ok {
			position = len(result.Origins)
			positions[from] = position
			result.Origins = append(result.Origins, p.origins[from])
		}
		if last := len(result.Runs) - 1; last >= 0 && result.Runs[last][0] == position {
			result.Runs[last][1]++
		} else {
			result.Runs = append(result.Runs, [2]int{position, 1})
		}
	}
	return result
}

// validOrigin reports whether an origin is of a known kind and well formed.
func validOrigin(source Origin) bool {
	if !slices.Contains(originKinds, source.Kind) {
		return false
	}
	switch source.Kind {
	case OriginSnapshot:
		return source.Path == "" && source.File == ""
	case OriginReadsDirective:
		return safeRelative(source.Path) && safeRelative(source.File)
	}
	return source.File == "" && (safeRelative(source.Path) || source.Kind == OriginModuleFiles && source.Path == ".")
}
