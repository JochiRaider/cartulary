package harnessplan

import (
	"errors"
	"fmt"
	"maps"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// The row runner's closure (G36, TH-HARNESS-REQ-807 amended 2026-11-25). A
// test row's result depends on the runner that executes it, not on the rest
// of the harness. Go rows run under the Go row runner, whose closure is the
// repository-local import closure of its packages without tests. Vitest rows
// run under the JavaScript row runner, whose closure is its entry modules and
// every repository module they reach through a relative static import,
// re-export, literal dynamic import or literal require. Installed modules and
// packages are bound by the lockfile and go.sum, which every unit-aware
// closure already holds.
var (
	moduleFrom     = regexp.MustCompile(`(?:^|[\s;}])(?:import|export)\s[^'"]*?\bfrom\s*["']([^"']+)["']`)
	moduleBare     = regexp.MustCompile(`(?:^|[\s;}])import\s*["']([^"']+)["']`)
	moduleDynamic  = regexp.MustCompile(`\bimport\(\s*["']([^"']+)["']\s*\)`)
	moduleRequire  = regexp.MustCompile(`\brequire\w*\(\s*["']([^"']+)["']\s*[,)]`)
	moduleComputed = regexp.MustCompile(`\bimport\(\s*[^"'\s)]`)
	// moduleNamed is a string literal, inside a computed import's argument,
	// shaped like the repository path of a module.
	moduleNamed    = regexp.MustCompile(`["']([A-Za-z0-9_.@+-]+(?:/[A-Za-z0-9_.@+-]+)+\.[cm]?[jt]s)["']`)
	modulePatterns = []*regexp.Regexp{moduleFrom, moduleBare, moduleDynamic, moduleRequire}
	// moduleTestDouble is a module a test replaces or loads beside its
	// imports; moduleURL a file a module resolves against its own URL. A
	// file's import graph follows both (G112).
	moduleTestDouble = regexp.MustCompile(`\bvi\.(?:mock|doMock|unmock|doUnmock|importActual|importMock)\(\s*["']([^"']+)["']`)
	moduleURL        = regexp.MustCompile(`\bnew\s+URL\(\s*["'](\.{1,2}/[^"']+)["']\s*,\s*import\.meta\.url`)
)

// bareSpecifier reports whether an import names a package: not a relative or
// absolute path and not a Node built-in.
func bareSpecifier(specifier string) bool {
	return specifier != "" && !strings.HasPrefix(specifier, ".") && !strings.HasPrefix(specifier, "/") && !strings.HasPrefix(specifier, "node:") &&
		!strings.Contains(specifier, ":")
}

// computedImports reads a module's computed dynamic imports. An import whose
// argument holds exactly one string literal, shaped like a module's
// repository path, names that module: the argument only locates the
// repository root. Any other computed import leaves the closure unknown.
func computedImports(source string) (named []string, unknown bool) {
	for _, start := range moduleComputed.FindAllStringIndex(source, -1) {
		open := strings.IndexByte(source[start[0]:], '(') + start[0]
		depth, end := 0, -1
		for i := open; i < len(source) && end < 0; i++ {
			switch source[i] {
			case '(':
				depth++
			case ')':
				if depth--; depth == 0 {
					end = i
				}
			}
		}
		if end < 0 {
			return nil, true
		}
		argument := source[open+1 : end]
		literals := moduleNamed.FindAllStringSubmatch(argument, -1)
		if len(literals) != 1 || strings.Count(argument, `"`)+strings.Count(argument, "'")+strings.Count(argument, "`") != 2 {
			return nil, true
		}
		named = append(named, literals[0][1])
	}
	return named, false
}

type runnerClosure struct {
	set members
	err error
}

type moduleSet = runnerClosure

// runnerClosure returns the snapshot indices of a profile's runner closure,
// computed once per profile. An unresolvable relative specifier, or a
// computed dynamic import in a module not declared external, is an error, so
// the caller falls back to the broad closure rather than reuse a result on an
// incomplete key.
func (p *cachePlanner) runnerClosure(profile *CacheProfile) (members, error) {
	if known, ok := p.runners[profile.ProfileID]; ok {
		return known.set, known.err
	}
	set, err := p.resolveRunner(profile.UnitInputs)
	p.runners[profile.ProfileID] = runnerClosure{set: set, err: err}
	return set, err
}

func (p *cachePlanner) resolveRunner(inputs *UnitInputs) (members, error) {
	set := p.newMembers(0)
	packages, err := p.packages.Closure(gopackages.Variant{}, inputs.RunnerPackages, false)
	if err != nil {
		return members{}, err
	}
	for _, directory := range slices.Sorted(maps.Keys(packages)) {
		p.goFiles(packages[directory], set, p.origin(OriginRunner, directory, ""))
	}
	for _, entry := range inputs.RunnerEntries {
		modules, err := p.moduleClosure(entry, inputs.RunnerExternalImports)
		if err != nil {
			return members{}, err
		}
		set.merge(modules, p.origin(OriginRunner, entry, ""))
	}
	return set, nil
}

// moduleClosure is the closure of one Node entry module: the entry and every
// repository module it reaches through a relative static import, re-export,
// literal dynamic import or literal require, computed once. A module in it
// is only reached, so the caller says why it asked; what a module of the
// closure declares it reads keeps its directive as its source.
func (p *cachePlanner) moduleClosure(entry string, externals []string) (members, error) {
	known, ok := p.modules[entry]
	if !ok {
		known.set, known.err = p.resolveModules(entry, externals)
		p.modules[entry] = known
	}
	return known.set, known.err
}

// pendingModule is a module to follow with the origin it was reached under.
type pendingModule struct {
	module string
	from   originID
}

func (p *cachePlanner) resolveModules(entry string, externals []string) (members, error) {
	set := p.newMembers(0)
	pending := []pendingModule{{module: entry, from: reached}}
	for len(pending) != 0 {
		module, from := pending[0].module, pending[0].from
		pending = pending[1:]
		index, ok := p.index(module)
		if !ok {
			return members{}, fmt.Errorf("module %s is not in the source snapshot", module)
		}
		if set.holds(index) {
			continue
		}
		set.add(index, from)
		scan, err := p.moduleScan(index)
		if err != nil {
			return members{}, err
		}
		if scan.Computed && !slices.Contains(externals, module) {
			return members{}, fmt.Errorf("module %s has a computed import", module)
		}
		for _, named := range scan.Named {
			if target, ok := p.index(named); !ok || p.source[target].Kind != "file" {
				return members{}, fmt.Errorf("module %s imports %s, which is not in the source snapshot", module, named)
			}
			pending = append(pending, pendingModule{module: named, from: from})
		}
		// What a module declares it reads joins its closure; a declared
		// module is followed like an imported one, under its directive.
		declared, err := p.declare(module, scan.Reads, set)
		if err != nil {
			return members{}, err
		}
		pending = append(pending, declared...)
		for _, specifier := range scan.Specifiers {
			resolved, ok := p.resolveModule(path.Join(path.Dir(module), specifier))
			if !ok {
				return members{}, fmt.Errorf("module %s imports unresolvable %s", module, specifier)
			}
			pending = append(pending, pendingModule{module: resolved, from: from})
		}
	}
	return set, nil
}

// readsDirective is a reads directive in Go, JavaScript or TypeScript source:
// a line comment that names repository paths the code beside it reads when
// it runs.
//
//	//cartulary:reads fixtures/network-flow tools/toolchain_pins.json
var readsDirective = regexp.MustCompile(`(?m)^[ \t]*//cartulary:reads[ \t]+(\S.*?)[ \t]*$`)

// errDeclaration reports a reads directive that is an authoring error: one
// that names nothing in the source snapshot, or one outside the harness that
// names the test catalog.
var errDeclaration = errors.New("invalid reads directive")

// catalogPaths are the test catalog's files and directories. Only harness
// code reads them (TH-HARNESS-REQ-807): a row runner takes its rows from the
// plan, and the routing a product test depends on is a catalog route the
// catalog check holds, so no product unit's closure holds the catalog.
var catalogPaths = []string{
	catalogRegistryPath,
	"contracts/verification/owners",
	"contracts/verification/registry.json",
	"tools/test_catalog_routes.json",
	"tools/test_catalog_row_migrations.json",
	"tools/test_families",
}

// harnessCode are the roots of the code that may read the test catalog.
var harnessCode = []string{"internal/testutil/harness", "tools/harness/"}

// namesCatalog reports whether a reads directive in file names the test
// catalog from outside the harness: a catalog path or a path inside one.
func namesCatalog(file, read string) bool {
	if slices.ContainsFunc(harnessCode, func(root string) bool { return strings.HasPrefix(file, root) }) {
		return false
	}
	read = strings.TrimSuffix(read, "/")
	return slices.ContainsFunc(catalogPaths, func(path string) bool { return read == path || strings.HasPrefix(read, path+"/") })
}

// declaredInputs adds what the Go code a unit compiles declares it reads
// (D57). A directive sits beside the reading code, so a helper package's
// inputs reach every unit that compiles the helper, and no row repeats them.
// Each path is relative to the repository root and names a snapshot file, or
// a directory with everything beneath it. A declared Node module brings its
// module closure, since code that starts a module depends on what the module
// imports; a module whose closure cannot be resolved makes the closure broad.
func (p *cachePlanner) declaredInputs(sources []int, inputs *UnitInputs, set members) error {
	slices.Sort(sources)
	var modules []pendingModule
	for _, index := range slices.Compact(sources) {
		reads, err := p.goReads(index)
		if err != nil {
			return err
		}
		declared, err := p.declare(p.source[index].Path, reads, set)
		if err != nil {
			return err
		}
		modules = append(modules, declared...)
	}
	for _, declared := range modules {
		closure, err := p.moduleClosure(declared.module, inputs.RunnerExternalImports)
		if err != nil {
			return err
		}
		set.merge(closure, declared.from)
	}
	return nil
}

// declare adds what one file's reads directives name to set and returns the
// Node modules among them, each under its directive, whose closures the
// caller adds. A path that names nothing in the snapshot is an authoring
// error. A path the plan suppresses is checked and then left out, which is
// how the reads audit asks what a directive adds.
func (p *cachePlanner) declare(file string, reads []string, set members) ([]pendingModule, error) {
	var modules []pendingModule
	for _, read := range reads {
		if namesCatalog(file, read) {
			return nil, fmt.Errorf("%w: %s: //cartulary:reads %s names the test catalog, which only harness code reads", errDeclaration, file, read)
		}
		from := p.origin(OriginReadsDirective, strings.TrimSuffix(read, "/"), file)
		held := p.newMembers(0)
		if safeRelative(read) {
			p.under(read, held, from)
		}
		if held.size() == 0 {
			return nil, fmt.Errorf("%w: %s: //cartulary:reads %s names no source input", errDeclaration, file, read)
		}
		directive := Directive{File: file, Path: read}
		if p.suppressed[directive] {
			continue
		}
		if p.obeyed != nil {
			p.obeyed[directive] = true
		}
		set.merge(held, reached)
		if target, ok := p.index(read); ok && p.source[target].Kind == "file" && nodeModule(read) {
			modules = append(modules, pendingModule{module: read, from: from})
		}
	}
	return modules, nil
}

// nodeModule reports whether a path names a JavaScript or TypeScript module
// by its extension.
func nodeModule(name string) bool {
	return slices.ContainsFunc([]string{".mjs", ".js", ".cjs", ".jsx", ".mts", ".ts", ".cts", ".tsx"}, func(extension string) bool { return strings.HasSuffix(name, extension) })
}

// workspaceReach is what the files of one frontend workspace reach outside
// every workspace: the repository modules they import by a relative path or
// name by their repository path, with those modules' closures, and what
// their reads directives name. A workspace's own files and its declared
// workspace dependencies are already whole in the closure, and installed
// packages are bound by the lockfile, so only what leaves the workspaces is
// followed. A computed import inside a workspace is not followed: it loads
// the workspace's own code or an installed package.
func (p *cachePlanner) workspaceReach(root string, externals []string) (members, error) {
	if known, ok := p.reaches[root]; ok {
		return known.set, known.err
	}
	set, err := p.resolveReach(root, externals)
	if p.reaches == nil {
		p.reaches = map[string]runnerClosure{}
	}
	p.reaches[root] = runnerClosure{set: set, err: err}
	return set, err
}

func (p *cachePlanner) resolveReach(root string, externals []string) (members, error) {
	outside := func(target string) bool {
		if strings.HasPrefix(target, "../") {
			return false
		}
		for _, workspace := range p.workspaces {
			if strings.HasPrefix(target, workspace.root+"/") {
				return false
			}
		}
		return true
	}
	set := p.newMembers(0)
	var modules []pendingModule
	for _, index := range p.rangeOf(root + "/") {
		file := p.source[index].Path
		if p.source[index].Kind != "file" || !nodeModule(file) {
			continue
		}
		scan, err := p.moduleScan(index)
		if err != nil {
			return members{}, err
		}
		for _, specifier := range scan.Specifiers {
			target := path.Join(path.Dir(file), specifier)
			if !outside(target) {
				continue
			}
			resolved, ok := p.resolveModule(target)
			if !ok {
				return members{}, fmt.Errorf("%s imports unresolvable %s", file, specifier)
			}
			modules = append(modules, pendingModule{module: resolved, from: reached})
		}
		for _, named := range scan.Named {
			if _, ok := p.index(named); ok && outside(named) {
				modules = append(modules, pendingModule{module: named, from: reached})
			}
		}
		declared, err := p.declare(file, scan.Reads, set)
		if err != nil {
			return members{}, err
		}
		modules = append(modules, declared...)
	}
	for _, module := range modules {
		closure, err := p.moduleClosure(module.module, externals)
		if err != nil {
			return members{}, err
		}
		set.merge(closure, module.from)
	}
	return set, nil
}

// resolveModule finds a module the way Node and the TypeScript bundler
// resolve a relative specifier: the exact file, or the file with a
// JavaScript or TypeScript extension, or a directory's index.
func (p *cachePlanner) resolveModule(candidate string) (string, bool) {
	for _, suffix := range []string{"", ".mjs", ".js", ".cjs", "/index.mjs", "/index.js", ".ts", ".tsx", ".mts", "/index.ts", "/index.tsx"} {
		if index, ok := p.index(candidate + suffix); ok && p.source[index].Kind == "file" {
			return candidate + suffix, true
		}
	}
	// A TypeScript module is imported by the name of the JavaScript it
	// compiles to.
	for compiled, source := range map[string]string{".mjs": ".mts", ".js": ".ts", ".cjs": ".cts"} {
		if name, ok := strings.CutSuffix(candidate, compiled); ok {
			if index, ok := p.index(name + source); ok && p.source[index].Kind == "file" {
				return name + source, true
			}
		}
	}
	return "", false
}
