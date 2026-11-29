package gopackages

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fixture is a checkout in a temporary directory and a Go command that
// records the subcommand of every call, so a kept answer is visible.
type fixture struct {
	t     *testing.T
	root  string
	calls string
	tool  Tool
}

func newFixture(t *testing.T, files map[string]string) *fixture {
	t.Helper()
	f := &fixture{t: t, root: t.TempDir(), calls: filepath.Join(t.TempDir(), "calls")}
	for name, content := range files {
		f.write(name, content)
	}
	realGo := os.Getenv("GO")
	if realGo == "" {
		var err error
		if realGo, err = exec.LookPath("go"); err != nil {
			t.Fatal("the go command is unavailable:", err)
		}
	}
	wrapper := filepath.Join(t.TempDir(), "go")
	if err := os.WriteFile(wrapper, []byte("#!/bin/sh\necho \"$1\" >>"+f.calls+"\nexec "+realGo+" \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	f.tool = Tool{Executable: wrapper, Environment: append(os.Environ(), "GOWORK=off", "GOFLAGS=", "CGO_ENABLED=0")}
	return f
}

func (f *fixture) write(name, content string) {
	f.t.Helper()
	path := filepath.Join(f.root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		f.t.Fatal(err)
	}
}

// ran returns the Go subcommands started since the last call.
func (f *fixture) ran() []string {
	data, _ := os.ReadFile(f.calls)
	_ = os.Remove(f.calls)
	return strings.Fields(string(data))
}

func (f *fixture) open(directory string) *Provider {
	return Open(f.root, f.tool, WorkingTree(f.root), directory)
}

// everySettled counts every file as settled for one test: a fixture's files
// are written moments before they are asked about.
func everySettled(t *testing.T) {
	t.Helper()
	margin := SettleMargin
	SettleMargin = -time.Hour
	t.Cleanup(func() { SettleMargin = margin })
}

var moduleFiles = map[string]string{
	"go.mod":                  "module example.test/m\n\ngo 1.22\n",
	"go.sum":                  "",
	"cmd/tool/main.go":        "package main\n\nimport _ \"example.test/m/web\"\n\nfunc main() {}\n",
	"cmd/tool/main_test.go":   "package main\n\nimport _ \"example.test/m/testonly\"\n",
	"web/web.go":              "package web\n\nimport \"embed\"\n\n//go:embed fallback\nvar Files embed.FS\n",
	"web/web_special.go":      "//go:build special\n\npackage web\n\nimport _ \"example.test/m/special\"\n",
	"web/web_test.go":         "package web\n\nimport _ \"example.test/m/webtests\"\n",
	"web/fallback/index.html": "<html></html>\n",
	"web/notes.txt":           "not embedded\n",
	"web/inner/inner.go":      "package inner\n",
	"testonly/testonly.go":    "package testonly\n",
	"webtests/webtests.go":    "package webtests\n",
	"special/special.go":      "package special\n",
	"elsewhere/unrelated.go":  "package elsewhere\n",
	"analysis/go.mod":         "module example.test/m/analysis\n\ngo 1.22\n",
	"analysis/tool/main.go":   "package main\n\nimport _ \"example.test/m/analysis/lib\"\n\nfunc main() {}\n",
	"analysis/lib/lib.go":     "package lib\n",
}

// A closure is what the Go command builds: the selected packages, with
// their tests when asked, and the packages of the checkout they import,
// each with the files it compiles and embeds.
func TestClosureIsWhatTheGoCommandBuilds(t *testing.T) {
	f := newFixture(t, moduleFiles)
	p := f.open("")
	files := func(variant Variant, tested bool, directories ...string) []string {
		t.Helper()
		closure, err := p.Closure(variant, directories, tested)
		if err != nil {
			t.Fatal(err)
		}
		return Files(closure)
	}
	// Without tests: no test file, no package only a test imports, no file a
	// build constraint excludes, no data file nothing embeds, no package
	// beneath one that nothing imports.
	if got, want := files(Variant{}, false, "cmd/tool"), []string{"cmd/tool/main.go", "web/fallback/index.html", "web/web.go"}; !slices.Equal(got, want) {
		t.Fatalf("closure %v, want %v", got, want)
	}
	// With tests: the selected package's tests and what they import, and
	// never the tests of a package it imports.
	if got, want := files(Variant{}, true, "cmd/tool"), []string{"cmd/tool/main.go", "cmd/tool/main_test.go", "testonly/testonly.go", "web/fallback/index.html", "web/web.go"}; !slices.Equal(got, want) {
		t.Fatalf("tested closure %v, want %v", got, want)
	}
	// Build tags select files, and imports follow the files selected.
	if got := files(Variant{Tags: "special"}, false, "cmd/tool"); !slices.Contains(got, "web/web_special.go") || !slices.Contains(got, "special/special.go") {
		t.Fatalf("tagged closure %v", got)
	}
	// A module beneath the root is asked in its own directory.
	if got, want := files(Variant{Module: "analysis"}, false, "analysis/tool"), []string{"analysis/lib/lib.go", "analysis/tool/main.go"}; !slices.Equal(got, want) {
		t.Fatalf("nested module closure %v, want %v", got, want)
	}
	if closure, err := p.Closure(Variant{}, nil, true); err != nil || len(closure) != 0 {
		t.Fatalf("no directories gave %v, %v", closure, err)
	}
	for name, attempt := range map[string]func() error{
		"a package the Go command cannot load": func() error { _, err := p.Closure(Variant{}, []string{"absent"}, false); return err },
	} {
		if err := attempt(); !errors.Is(err, ErrLoad) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, directory := range []string{"", ".", "../outside", "/absolute"} {
		if _, err := p.Closure(Variant{}, []string{directory}, false); err == nil {
			t.Errorf("directory %q was accepted", directory)
		}
	}
	if _, err := p.Closure(Variant{Module: "analysis"}, []string{"cmd/tool"}, false); err == nil {
		t.Error("a package outside the variant's module was accepted")
	}
	if _, err := Open(f.root, Tool{}, WorkingTree(f.root), "").Closure(Variant{}, []string{"cmd/tool"}, false); !errors.Is(err, ErrLoad) {
		t.Errorf("no Go command: %v", err)
	}
}

// Kept answers are used while everything they were made from is unchanged,
// and then start no Go command; a change asks again about what it touches.
func TestAnswersAreKeptWhileTheirFilesAreUnchanged(t *testing.T) {
	everySettled(t)
	f := newFixture(t, moduleFiles)
	kept := t.TempDir()
	readied := 0
	f.tool.Ready = func() error { readied++; return nil }
	// ask opens a provider as a new process would and returns the closure's
	// files and the Go subcommands it started.
	ask := func(tested bool) ([]string, []string) {
		t.Helper()
		readied = 0
		p := f.open(kept)
		closure, err := p.Closure(Variant{}, []string{"cmd/tool"}, tested)
		if err != nil {
			t.Fatal(err)
		}
		p.Save()
		commands := f.ran()
		if want := min(len(commands), 1); readied != want {
			t.Fatalf("the tool was readied %d times for %v", readied, commands)
		}
		return Files(closure), commands
	}
	expect := func(label string, tested bool, commands ...string) []string {
		t.Helper()
		files, started := ask(tested)
		if !slices.Equal(started, commands) && len(started)+len(commands) != 0 {
			t.Fatalf("%s: started %v, want %v", label, started, commands)
		}
		return files
	}
	// The first question finds the environment files, then lists the
	// selected package and the package it imports.
	first := expect("the first question", false, "env", "list", "list")
	if again := expect("an unchanged checkout", false); !slices.Equal(again, first) {
		t.Fatalf("kept answers gave %v, the Go command %v", again, first)
	}
	// The same answers serve a closure with tests; only what the tests
	// import is new.
	expect("the tests' imports", true, "list")
	expect("the tests' imports, again", true)
	// A package nothing asked about, and a file beneath a package that
	// embeds nothing, change no answer.
	f.write("elsewhere/unrelated.go", "package elsewhere\n\nconst Changed = 1\n")
	f.write("cmd/tool/data/unread.txt", "changed\n")
	expect("files no answer depends on", false)
	// A file in a package's own directory is part of its answer, because
	// the Go command reads the directory: the package is listed again, and
	// the closure is the same.
	f.write("cmd/tool/data.txt", "changed\n")
	if got := expect("a data file beside a package", false, "list"); !slices.Equal(got, first) {
		t.Fatalf("closure %v", got)
	}
	expect("a data file beside a package, again", false)
	// A changed import is followed.
	f.write("web/web.go", "package web\n\nimport (\n\t\"embed\"\n\n\t_ \"example.test/m/special\"\n)\n\n//go:embed fallback\nvar Files embed.FS\n")
	if got := expect("a changed import", false, "list", "list"); !slices.Contains(got, "special/special.go") {
		t.Fatalf("the new import was not followed: %v", got)
	}
	// A file added beneath a package that embeds changes its answer.
	f.write("web/fallback/more/extra.html", "<p></p>\n")
	if got := expect("a new embedded file", false, "list"); !slices.Contains(got, "web/fallback/more/extra.html") {
		t.Fatalf("the embedded file was not found: %v", got)
	}
	// The manifest decides every import.
	f.write("go.mod", "module example.test/m\n\ngo 1.23\n")
	expect("the module manifest", false, "list", "list", "list")
	expect("the module manifest, again", false)

	t.Run("an answer that reports an error is never kept", func(t *testing.T) {
		p := f.open(kept)
		if _, err := p.Closure(Variant{}, []string{"late"}, false); !errors.Is(err, ErrLoad) {
			t.Fatalf("an absent package: %v", err)
		}
		p.Save()
		f.ran()
		f.write("late/late.go", "package late\n")
		p = f.open(kept)
		if closure, err := p.Closure(Variant{}, []string{"late"}, false); err != nil || !slices.Equal(Files(closure), []string{"late/late.go"}) {
			t.Fatalf("the package that appeared: %v, %v", closure, err)
		}
		p.Save()
		if started := f.ran(); !slices.Equal(started, []string{"list"}) {
			t.Fatalf("started %v", started)
		}
	})

	t.Run("answers kept under one view are not used under another", func(t *testing.T) {
		p := Open(f.root, f.tool, otherView{WorkingTree(f.root)}, kept)
		if _, err := p.Closure(Variant{}, []string{"cmd/tool"}, false); err != nil {
			t.Fatal(err)
		}
		if started := f.ran(); len(started) == 0 {
			t.Fatal("another view used the working tree's answers")
		}
		expect("the first view", false)
	})

	t.Run("another build environment has its own answers", func(t *testing.T) {
		tool := f.tool
		f.tool.Environment = append(slices.Clone(tool.Environment), "GOFLAGS=-tags=special")
		if got := expect("another environment", false, "env", "list", "list", "list"); !slices.Contains(got, "web/web_special.go") {
			t.Fatalf("closure %v", got)
		}
		f.tool = tool
		expect("the first environment", false)
		entries, err := os.ReadDir(kept)
		if err != nil || len(entries) != 2 {
			t.Fatalf("answers files %v, %v", entries, err)
		}
	})

	t.Run("two processes that learn at once keep both answers", func(t *testing.T) {
		f.write("one/one.go", "package one\n")
		f.write("two/two.go", "package two\n")
		left, right := f.open(kept), f.open(kept)
		if _, err := left.Closure(Variant{}, []string{"one"}, false); err != nil {
			t.Fatal(err)
		}
		if _, err := right.Closure(Variant{}, []string{"two"}, false); err != nil {
			t.Fatal(err)
		}
		left.Save()
		right.Save()
		f.ran()
		p := f.open(kept)
		if _, err := p.Closure(Variant{}, []string{"one", "two"}, false); err != nil {
			t.Fatal(err)
		}
		if started := f.ran(); len(started) != 0 {
			t.Fatalf("a saved answer was lost: started %v", started)
		}
	})

	t.Run("an answer about a directory that is gone is dropped", func(t *testing.T) {
		if err := os.RemoveAll(filepath.Join(f.root, "one")); err != nil {
			t.Fatal(err)
		}
		f.write("two/two.go", "package two\n\nconst Changed = 1\n")
		p := f.open(kept)
		if _, err := p.Closure(Variant{}, []string{"two"}, false); err != nil {
			t.Fatal(err)
		}
		p.Save()
		f.ran()
		var saved answers
		data, err := os.ReadFile(p.kept.file)
		if err != nil || json.Unmarshal(data, &saved) != nil {
			t.Fatal(err)
		}
		for key, answer := range saved.Packages {
			if answer.Package.Dir == "one" {
				t.Fatalf("the answer %q outlived its directory", key)
			}
		}
	})

	t.Run("an answers file unused for its age is removed", func(t *testing.T) {
		stale := filepath.Join(kept, "working-tree-stale.json")
		if err := os.WriteFile(stale, []byte("{}"), 0o600); err != nil {
			t.Fatal(err)
		}
		old := time.Now().Add(-answersAge - time.Hour)
		if err := os.Chtimes(stale, old, old); err != nil {
			t.Fatal(err)
		}
		f.write("two/two.go", "package two\n\nconst Changed = 2\n")
		p := f.open(kept)
		if _, err := p.Closure(Variant{}, []string{"two"}, false); err != nil {
			t.Fatal(err)
		}
		p.Save()
		f.ran()
		if _, err := os.Stat(stale); !errors.Is(err, os.ErrNotExist) {
			t.Fatalf("the stale answers file remains: %v", err)
		}
		if _, err := os.Stat(p.kept.file); err != nil {
			t.Fatal(err)
		}
	})
}

// otherView is the working tree under another view's name.
type otherView struct{ *Tree }

func (otherView) View() string { return "another" }

// An answer made from a file that changed while the Go command ran may
// describe another state than the view read, so it is not kept.
func TestAnswersFromUnsettledFilesAreNotKept(t *testing.T) {
	f := newFixture(t, moduleFiles)
	kept := t.TempDir()
	for range 2 {
		p := f.open(kept)
		if _, err := p.Closure(Variant{}, []string{"cmd/tool"}, false); err != nil {
			t.Fatal(err)
		}
		if _, err := p.Settings([]string{"GOOS"}); err != nil {
			t.Fatal(err)
		}
		p.Save()
		// Only where the environment files are is kept: the tool's identity
		// fixes that.
		if started := f.ran(); !slices.Contains(started, "list") || !slices.Equal(started[len(started)-1:], []string{"env"}) {
			t.Fatalf("started %v", started)
		}
	}
	everySettled(t)
	p := f.open(kept)
	if _, err := p.Closure(Variant{}, []string{"cmd/tool"}, false); err != nil {
		t.Fatal(err)
	}
	p.Save()
	if started := f.ran(); !slices.Equal(started, []string{"list", "list"}) {
		t.Fatalf("with the files settled: started %v", started)
	}
	if _, err := f.open(kept).Closure(Variant{}, []string{"cmd/tool"}, false); err != nil || len(f.ran()) != 0 {
		t.Fatalf("a settled answer was not kept: %v", err)
	}
}

// Effective settings are what `go env` reports; a kept answer holds until the
// tool, a configuration file or the root manifest changes.
func TestSettingsAreKeptWhileTheirFilesAreUnchanged(t *testing.T) {
	everySettled(t)
	f := newFixture(t, moduleFiles)
	kept := t.TempDir()
	settings := func(label string, commands ...string) map[string]string {
		t.Helper()
		p := f.open(kept)
		values, err := p.Settings([]string{"GOOS", "CGO_ENABLED", "GOFLAGS"})
		if err != nil {
			t.Fatal(err)
		}
		p.Save()
		if started := f.ran(); !slices.Equal(started, commands) && len(started)+len(commands) != 0 {
			t.Fatalf("%s: started %v, want %v", label, started, commands)
		}
		return values
	}
	first := settings("the first question", "env", "env")
	if first["CGO_ENABLED"] != "0" || first["GOOS"] == "" || len(first) != 3 {
		t.Fatalf("settings %v", first)
	}
	if again := settings("unchanged"); !equalMaps(again, first) {
		t.Fatalf("kept settings %v, the Go command's %v", again, first)
	}
	f.write("go.mod", "module example.test/m\n\ngo 1.23\n")
	settings("the root manifest", "env")
	settings("the root manifest, again")
	// A workspace file is read only by an environment that leaves
	// workspaces on; that environment's answers follow it.
	base := f.tool
	f.tool.Environment = append(slices.Clone(base.Environment), "GOWORK=")
	settings("an environment that reads workspace files", "env", "env")
	f.write("go.work", "go 1.23\n\nuse .\n")
	settings("a workspace file", "env")
	settings("a workspace file, again")
	f.tool = base
	settings("the environment that reads none")
}

func equalMaps(a, b map[string]string) bool {
	left, _ := json.Marshal(a)
	right, _ := json.Marshal(b)
	return string(left) == string(right)
}

// A tool's identity is its resolved executable and the variables that decide
// its answers. The search path is one only while it chooses cgo's default.
func TestToolIdentity(t *testing.T) {
	f := newFixture(t, nil)
	identity := func(entries ...string) string {
		t.Helper()
		id, err := Tool{Executable: f.tool.Executable, Environment: entries}.identity()
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	base := identity("CGO_ENABLED=0", "PATH=/one", "GOCACHE=/cache/one", "GOTMPDIR=/tmp/one", "GOPROXY=off")
	if identity("CGO_ENABLED=0", "PATH=/two", "GOCACHE=/cache/two", "GOTMPDIR=/tmp/two", "GOPROXY=direct") != base {
		t.Fatal("a variable that decides no answer changed the identity")
	}
	for _, entry := range []string{"GOFLAGS=-tags=x", "GOOS=plan9", "GOWORK=off", "GOTOOLCHAIN=go1.99.0", "GOENV=/other", "CGO_ENABLED=1"} {
		if identity("CGO_ENABLED=0", "PATH=/one", entry) == base {
			t.Errorf("%s kept the identity", entry)
		}
	}
	if identity("PATH=/one") == identity("PATH=/two") {
		t.Fatal("the search path chooses cgo's default here and kept the identity")
	}
	other := filepath.Join(t.TempDir(), "go")
	if err := os.WriteFile(other, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if id, err := (Tool{Executable: other, Environment: []string{"CGO_ENABLED=0"}}).identity(); err != nil || id == identity("CGO_ENABLED=0") {
		t.Fatalf("another executable: %v, %v", id, err)
	}
	for _, tool := range []Tool{{}, {Executable: filepath.Join(t.TempDir(), "absent")}} {
		if _, err := tool.identity(); err == nil {
			t.Errorf("tool %+v was identified", tool)
		}
	}
	// A tool that cannot be identified keeps nothing.
	kept := t.TempDir()
	Open(f.root, Tool{Executable: filepath.Join(kept, "absent")}, WorkingTree(f.root), kept).Save()
	if entries, _ := os.ReadDir(kept); len(entries) != 0 {
		t.Fatalf("an unidentified tool kept %v", entries)
	}
}

// The working tree holds every file on disk, identified by its content, and
// reads each once.
func TestWorkingTree(t *testing.T) {
	f := newFixture(t, map[string]string{"a/one.txt": "one\n", "a/two.txt": "two\n", "a/b/three.txt": "three\n", "a-b/four.txt": "four\n"})
	if err := os.Symlink("one.txt", filepath.Join(f.root, "a", "link")); err != nil {
		t.Fatal(err)
	}
	tree := WorkingTree(f.root)
	paths := func(members []Member) []string {
		var names []string
		for _, member := range members {
			names = append(names, member.Path)
		}
		return names
	}
	if got, want := paths(tree.Members("a", false)), []string{"a/link", "a/one.txt", "a/two.txt"}; !slices.Equal(got, want) {
		t.Fatalf("members %v, want %v", got, want)
	}
	if got, want := paths(tree.Members("a", true)), []string{"a/b/three.txt", "a/link", "a/one.txt", "a/two.txt"}; !slices.Equal(got, want) {
		t.Fatalf("deep members %v, want %v", got, want)
	}
	if len(tree.Members("absent", true)) != 0 {
		t.Fatal("an absent directory has members")
	}
	if _, ok := tree.Member("a"); ok {
		t.Fatal("a directory is a member")
	}
	if _, ok := tree.Member("a/absent.txt"); ok {
		t.Fatal("an absent file is a member")
	}
	one, ok := tree.Member("a/one.txt")
	link, linked := tree.Member("a/link")
	if !ok || !linked || string(one.Identity) == string(link.Identity) || !strings.Contains(string(link.Identity), "one.txt") {
		t.Fatalf("identities %q and %q", one.Identity, link.Identity)
	}
	digest, err := tree.Digest("a/one.txt")
	if err != nil || !strings.HasSuffix(string(one.Identity), digest) {
		t.Fatalf("digest %q, identity %q, %v", digest, one.Identity, err)
	}
	// A view reads a file once: what it identified is what it digests.
	f.write("a/one.txt", "changed\n")
	if again, _ := tree.Digest("a/one.txt"); again != digest {
		t.Fatal("one view read a file twice")
	}
	if fresh, _ := WorkingTree(f.root).Digest("a/one.txt"); fresh == digest {
		t.Fatal("a new view kept an old digest")
	}
	if text, err := tree.Text("a/two.txt"); err != nil || text != "two\n" {
		t.Fatalf("text %q, %v", text, err)
	}
	if _, err := tree.Digest("a/absent.txt"); err == nil {
		t.Fatal("an absent file has a digest")
	}
}
