// Package gopackages is the one reader of what the Go command builds a
// package from (G94). The planner's unit closures, the inputs of the runtime
// binaries its rows run and the artifact store's build keys all ask here, so
// a binary's key and the closure of a unit that runs it hold the same files
// by construction.
//
// The package owns the questions to the Go command (`go list` for packages,
// `go env` for effective settings), the answers it keeps between processes,
// the rule that says when a kept answer still holds, and the composition of
// package answers into an import closure. It does not own its caller's view
// of the checkout: a Source says which files exist and what identifies each
// one. The planner passes its source snapshot; a caller that has none, such
// as the artifact store, passes the working tree.
package gopackages

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"
)

// ErrLoad reports that the Go command could not describe a closure, so
// nothing narrow can be made from it.
var ErrLoad = errors.New("the Go command could not load the package closure")

// SettleMargin is how much older than a question a file's last change must
// be before the answer made from it is kept: a later change then always
// moves the change time, which a file's owner cannot set back. It covers the
// kernel's coarse timestamp clock with room to spare.
var SettleMargin = 2 * time.Second

// Tool is the Go command as its caller runs it.
type Tool struct {
	// Executable is the go command and Environment the complete environment
	// it runs with.
	Executable  string
	Environment []string
	// Ready, when set, runs once before the first Go command. A caller whose
	// answers are all kept starts no command and readies nothing.
	Ready func() error
}

// decisive are the variables that change what `go list` and `go env` report,
// or which configuration file they read. Cache and temporary directories,
// proxies and credentials are not among them: they change how an answer is
// reached, not the answer.
var decisive = []string{
	"CC", "CGO_CFLAGS", "CGO_CPPFLAGS", "CGO_CXXFLAGS", "CGO_ENABLED", "CGO_LDFLAGS", "CXX",
	"GO111MODULE", "GO386", "GOAMD64", "GOARCH", "GOARM", "GOARM64", "GODEBUG", "GOENV", "GOEXPERIMENT", "GOFIPS140",
	"GOFLAGS", "GOMIPS", "GOMIPS64", "GOOS", "GOPATH", "GOPPC64", "GORISCV64", "GOROOT", "GOTOOLCHAIN", "GOWASM", "GOWORK",
	"HOME", "XDG_CONFIG_HOME",
}

// identity names what decides the tool's answers besides the sources: the
// resolved executable and the decisive variables. The search path is one of
// them only while it chooses cgo's default, which an explicit CGO_ENABLED
// takes from it.
func (t Tool) identity() (string, error) {
	if t.Executable == "" {
		return "", fmt.Errorf("%w: no Go command is bound", ErrLoad)
	}
	resolved, err := exec.LookPath(t.Executable)
	if err != nil {
		return "", err
	}
	info, err := os.Stat(resolved)
	if err != nil {
		return "", err
	}
	values := map[string]string{}
	search, hasSearch := "", false
	for _, entry := range t.Environment {
		name, value, ok := strings.Cut(entry, "=")
		switch {
		case !ok:
		case name == "PATH":
			search, hasSearch = value, true
		case slices.Contains(decisive, name):
			values[name] = value
		}
	}
	if _, explicit := values["CGO_ENABLED"]; !explicit && hasSearch {
		values["PATH"] = search
	}
	data, err := json.Marshal(map[string]any{"schema_id": answersSchemaID, "executable": resolved, "stat": statIdentity(info), "environment": values})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// Variant is one build configuration of one module: the module's root
// relative to the checkout ("" for the repository root), the build tags, and
// whether the race detector is on.
type Variant struct {
	Module string
	Tags   string
	Race   bool
}

func (v Variant) key() string {
	return fmt.Sprintf("%s\x00%s\x00%t", v.Module, v.Tags, v.Race)
}

// Package is what the Go command reports for one package in one variant.
type Package struct {
	// Dir is the package's directory relative to the checkout. It is empty
	// for a package outside it: the standard library or a module the module
	// cache holds.
	Dir string `json:"dir"`
	// Files are the files compiled into the package and the files it
	// embeds; TestFiles are those of its tests. Both are relative to Dir.
	Files     []string `json:"files"`
	TestFiles []string `json:"test_files"`
	// Imports are the import paths of Files; TestImports those of TestFiles.
	Imports     []string `json:"imports"`
	TestImports []string `json:"test_imports"`
	// Embeds says the package or its tests embed files, so a file added
	// beneath Dir can change Files.
	Embeds bool `json:"embeds"`
	// Error is the Go command's reason when it cannot load the package.
	Error string `json:"error,omitempty"`
}

// Member is one file of a Source: its path relative to the checkout and what
// identifies it there, which changes whenever its content does.
type Member struct {
	Path     string
	Identity []byte
}

// Source is the checkout as a caller sees it. The same checkout seen two ways
// holds different files, such as those Git ignores, so an answer kept under
// one view is never used under another.
type Source interface {
	// View names the kind of view.
	View() string
	// Text returns the text of a file the view holds.
	Text(path string) (string, error)
	// Member returns the file at a path, when the view holds it.
	Member(path string) (Member, bool)
	// Members returns, in path order, the files directly in a directory, or
	// with deep every file beneath it.
	Members(directory string, deep bool) []Member
}

// listFields are the fields of `go list -json` a package answer is made from.
const listFields = "ImportPath,Dir,GoFiles,CgoFiles,CFiles,CXXFiles,MFiles,HFiles,FFiles,SFiles,SwigFiles,SwigCXXFiles,SysoFiles," +
	"EmbedFiles,EmbedPatterns,TestGoFiles,XTestGoFiles,TestEmbedFiles,XTestEmbedFiles,TestEmbedPatterns,XTestEmbedPatterns," +
	"Imports,TestImports,XTestImports,Error"

// Provider answers for one checkout, one tool and one view.
type Provider struct {
	root   string
	tool   Tool
	source Source
	kept   *answers
	// checked are the package answers this process has already validated or
	// asked for, by variant and import path: the view is fixed for one
	// process, so an answer is checked once.
	checked map[string]Package
	// modules are the module paths read so far, by module root.
	modules  map[string]string
	readied  bool
	readyErr error
	// configured holds the digest of the Go configuration files once read.
	configured    bool
	configuration string
	configFiles   []string
	configErr     error
}

// Open returns the provider for the checkout at root. Answers are kept in
// directory between processes; with no directory, or a tool that cannot be
// identified, they live for this provider only.
func Open(root string, tool Tool, source Source, directory string) *Provider {
	return &Provider{root: root, tool: tool, source: source, kept: openAnswers(directory, source.View(), tool),
		checked: map[string]Package{}, modules: map[string]string{}}
}

// Save keeps what this provider learned for the next process.
func (p *Provider) Save() { p.kept.save(p.source) }

// ready runs the tool's readiness once, before its first command.
func (p *Provider) ready() error {
	if !p.readied {
		p.readied = true
		if p.tool.Ready != nil {
			p.readyErr = p.tool.Ready()
		}
	}
	return p.readyErr
}

// run starts the Go command in a directory of the checkout.
func (p *Provider) run(directory string, env []string, args ...string) ([]byte, error) {
	if p.tool.Executable == "" {
		return nil, errors.New("no Go command is bound")
	}
	if err := p.ready(); err != nil {
		return nil, err
	}
	command := exec.Command(p.tool.Executable, args...)
	command.Dir, command.Env = filepath.Join(p.root, filepath.FromSlash(directory)), env
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		return nil, fmt.Errorf("go %s: %v: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}

var moduleLine = regexp.MustCompile(`(?m)^module\s+(\S+)\s*$`)

// modulePath is the module path the go.mod file of a module root declares.
func (p *Provider) modulePath(module string) (string, error) {
	if known, ok := p.modules[module]; ok {
		return known, nil
	}
	text, err := p.source.Text(path.Join(module, "go.mod"))
	if err != nil {
		return "", err
	}
	match := moduleLine.FindStringSubmatch(text)
	if match == nil {
		return "", fmt.Errorf("%s has no module path", path.Join(module, "go.mod"))
	}
	p.modules[module] = match[1]
	return match[1], nil
}

// manifests are the module files a package answer depends on: the module's
// manifest and its vendored module list, which decide where every import
// resolves, and for a package outside the checkout its checksums too, which
// fix the version the module cache provides.
func manifests(variant Variant, pkg Package) []string {
	names := []string{path.Join(variant.Module, "go.mod"), path.Join(variant.Module, "vendor/modules.txt")}
	if pkg.Dir == "" {
		names = append(names, path.Join(variant.Module, "go.sum"))
	}
	return names
}

// signature identifies everything a package answer depends on besides the
// tool: the Go configuration files, the variant, the module files, and for a
// package in the checkout the files in its directory, or everything beneath
// it when it embeds files.
func (p *Provider) signature(configuration string, variant Variant, pkg Package) string {
	hash := sha256.New()
	write := func(part []byte) {
		hash.Write(part)
		hash.Write([]byte{0})
	}
	write([]byte(configuration))
	write([]byte(variant.key()))
	write([]byte(pkg.Dir))
	for _, manifest := range manifests(variant, pkg) {
		write([]byte(manifest))
		member, _ := p.source.Member(manifest)
		write(member.Identity)
	}
	if pkg.Dir != "" {
		for _, member := range p.source.Members(pkg.Dir, pkg.Embeds) {
			write(member.Identity)
		}
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// settled reports whether everything a package answer depends on last
// changed long enough before the question that the Go command and the view
// read the same state.
func (p *Provider) settled(variant Variant, pkg Package, asked time.Time) bool {
	names := map[string]bool{}
	for _, manifest := range manifests(variant, pkg) {
		if _, ok := p.source.Member(manifest); ok {
			names[manifest] = true
		}
	}
	if pkg.Dir != "" {
		names[pkg.Dir] = true
		for _, member := range p.source.Members(pkg.Dir, pkg.Embeds) {
			// A file added to a directory moves that directory's time.
			for name := member.Path; name != pkg.Dir && name != "."; name = path.Dir(name) {
				names[name] = true
			}
		}
	}
	absolute := p.presentConfiguration()
	for name := range names {
		absolute = append(absolute, filepath.Join(p.root, filepath.FromSlash(name)))
	}
	return settledBefore(absolute, asked)
}

// settledBefore reports whether every named file or directory exists and
// last changed more than the settle margin before asked.
func settledBefore(names []string, asked time.Time) bool {
	limit := asked.Add(-SettleMargin)
	for _, name := range names {
		info, err := os.Lstat(name)
		if err != nil || !changeTime(info).Before(limit) {
			return false
		}
	}
	return true
}

// list asks the Go command about import paths in one variant.
func (p *Provider) list(variant Variant, paths []string) (map[string]Package, error) {
	args := []string{"list", "-e", "-json=" + listFields}
	if variant.Race {
		args = append(args, "-race")
	}
	if variant.Tags != "" {
		args = append(args, "-tags", variant.Tags)
	}
	env := p.tool.Environment
	if variant.Race {
		// The race detector needs cgo, as a race build's environment has it.
		env = append(slices.Clone(env), "CGO_ENABLED=1")
	}
	output, err := p.run(variant.Module, env, append(append(args, "--"), paths...)...)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrLoad, err)
	}
	packages := map[string]Package{}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var listed struct {
			ImportPath, Dir                                                           string
			GoFiles, CgoFiles, CFiles, CXXFiles, MFiles, HFiles                       []string
			FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles                        []string
			EmbedFiles, EmbedPatterns                                                 []string
			TestGoFiles, XTestGoFiles, TestEmbedFiles, XTestEmbedFiles                []string
			TestEmbedPatterns, XTestEmbedPatterns, Imports, TestImports, XTestImports []string
			Error                                                                     *struct{ Err string }
		}
		if err := decoder.Decode(&listed); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, fmt.Errorf("%w: go list output: %v", ErrLoad, err)
		}
		pkg := Package{
			Files: dedupe(slices.Concat(listed.GoFiles, listed.CgoFiles, listed.CFiles, listed.CXXFiles, listed.MFiles, listed.HFiles,
				listed.FFiles, listed.SFiles, listed.SwigFiles, listed.SwigCXXFiles, listed.SysoFiles, listed.EmbedFiles)),
			TestFiles:   dedupe(slices.Concat(listed.TestGoFiles, listed.XTestGoFiles, listed.TestEmbedFiles, listed.XTestEmbedFiles)),
			Imports:     dedupe(listed.Imports),
			TestImports: dedupe(slices.Concat(listed.TestImports, listed.XTestImports)),
			Embeds:      len(listed.EmbedPatterns)+len(listed.TestEmbedPatterns)+len(listed.XTestEmbedPatterns) != 0,
		}
		if listed.Error != nil {
			pkg.Error = listed.Error.Err
		}
		if listed.Dir != "" {
			if relative, err := filepath.Rel(p.root, listed.Dir); err == nil && filepath.IsLocal(relative) {
				pkg.Dir = filepath.ToSlash(relative)
			}
		}
		packages[listed.ImportPath] = pkg
	}
	return packages, nil
}

// packages answers for import paths in one variant, from the kept answers
// that still hold and from the Go command otherwise. An answer that reports
// an error is never kept, so a package that appears is found; neither is one
// whose files changed while the Go command ran.
func (p *Provider) packages(variant Variant, paths []string) (map[string]Package, error) {
	configuration, err := p.configure()
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrLoad, err)
	}
	answers := map[string]Package{}
	var missing []string
	for _, importPath := range paths {
		key := variant.key() + "\x00" + importPath
		if pkg, ok := p.checked[key]; ok {
			answers[importPath] = pkg
			continue
		}
		if entry, ok := p.kept.Packages[key]; ok && entry.Signature == p.signature(configuration, variant, entry.Package) {
			answers[importPath], p.checked[key] = entry.Package, entry.Package
			continue
		}
		missing = append(missing, importPath)
	}
	if len(missing) == 0 {
		return answers, nil
	}
	asked := time.Now()
	listed, err := p.list(variant, missing)
	if err != nil {
		return nil, err
	}
	for _, importPath := range missing {
		pkg, ok := listed[importPath]
		if !ok {
			pkg = Package{Error: "the Go command did not list the package"}
		}
		key := variant.key() + "\x00" + importPath
		answers[importPath], p.checked[key] = pkg, pkg
		if !p.kept.outlives() {
			// Nothing is kept beyond this provider, so nothing is signed.
			continue
		}
		if pkg.Error != "" || !p.settled(variant, pkg, asked) {
			p.kept.dropPackage(key)
		} else {
			p.kept.keepPackage(key, packageAnswer{Signature: p.signature(configuration, variant, pkg), Package: pkg})
		}
	}
	return answers, nil
}

// Closure is what the Go command builds for the given package directories:
// the packages themselves, with their tests when tested is set, and every
// package of this checkout they import, directly or not. Imports follow
// compiled files only, and a selected package's tests when tested. An import
// can be of this checkout when its path is under the variant's module or
// under the module at the checkout's root; the Go command then says where it
// is. A package the module cache or the standard library provides is not
// part of the closure: the module's manifest and the toolchain bind it. It
// returns the packages by directory relative to the checkout.
func (p *Provider) Closure(variant Variant, directories []string, tested bool) (map[string]Package, error) {
	if len(directories) == 0 {
		return map[string]Package{}, nil
	}
	module, err := p.modulePath(variant.Module)
	if err != nil {
		return nil, err
	}
	checkout := []string{module}
	if _, ok := p.source.Member("go.mod"); ok && variant.Module != "" {
		repository, err := p.modulePath("")
		if err != nil {
			return nil, err
		}
		checkout = append(checkout, repository)
	}
	local := func(importPath string) bool {
		return slices.ContainsFunc(checkout, func(prefix string) bool { return importPath == prefix || strings.HasPrefix(importPath, prefix+"/") })
	}
	selected := map[string]bool{}
	var frontier []string
	for _, directory := range directories {
		if directory == "." || !fs.ValidPath(directory) {
			return nil, fmt.Errorf("package %q is unsafe", directory)
		}
		within := directory
		if variant.Module != "" {
			rest, ok := strings.CutPrefix(directory+"/", variant.Module+"/")
			if !ok {
				return nil, fmt.Errorf("package %s is outside module %s", directory, variant.Module)
			}
			within = strings.TrimSuffix(rest, "/")
		}
		importPath := module
		if within != "" {
			importPath += "/" + within
		}
		selected[importPath] = true
		frontier = append(frontier, importPath)
	}
	closure := map[string]Package{}
	visited := map[string]bool{}
	for len(frontier) != 0 {
		frontier = dedupe(frontier)
		answers, err := p.packages(variant, frontier)
		if err != nil {
			return nil, err
		}
		var next []string
		for _, importPath := range frontier {
			visited[importPath] = true
			pkg := answers[importPath]
			if pkg.Error != "" {
				return nil, fmt.Errorf("%w: %s: %s", ErrLoad, importPath, pkg.Error)
			}
			if pkg.Dir == "" {
				if selected[importPath] {
					return nil, fmt.Errorf("%w: %s is outside the checkout", ErrLoad, importPath)
				}
				continue
			}
			imports := pkg.Imports
			if selected[importPath] && tested {
				imports = slices.Concat(imports, pkg.TestImports)
			} else {
				pkg.TestFiles, pkg.TestImports = nil, nil
			}
			closure[pkg.Dir] = pkg
			for _, imported := range imports {
				if local(imported) && !visited[imported] {
					next = append(next, imported)
				}
			}
		}
		frontier = next
	}
	return closure, nil
}

// Files lists the files of a closure the Go command compiles and embeds,
// relative to the checkout and in path order: what a build of it reads.
func Files(closure map[string]Package) []string {
	var files []string
	for directory, pkg := range closure {
		for _, name := range slices.Concat(pkg.Files, pkg.TestFiles) {
			files = append(files, path.Join(directory, name))
		}
	}
	return dedupe(files)
}

func dedupe(values []string) []string {
	result := slices.Clone(values)
	slices.Sort(result)
	return slices.Compact(result)
}
