//go:build linux

package artifactstore

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// A Go binary's key is its import closure: every non-test source and embedded
// file of every package it imports, its own declaration and the files that
// shape its receipt (G47).
func TestGoBinaryKeyCoversItsImportClosure(t *testing.T) {
	module := t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(module, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/closure\n\ngo 1.22\n")
	write("go.sum", "")
	write("tools/toolchain_pins.json", `{"go_toolchain":"go1.22","cryptographic_module":{"selector":"fixture"}}`)
	for _, name := range append([]string{producerImplementation}, receiptWriter...) {
		write(name, "producer and receipt writer\n")
	}
	write("app/main.go", "package main\n\nimport \"example.test/closure/data\"\n\nfunc main() { _ = data.Schema }\n")
	write("data/data.go", "package data\n\nimport _ \"embed\"\n\n//go:embed schema.sql\nvar Schema string\n")
	write("data/schema.sql", "create table one();\n")
	write("data/data_test.go", "package data\n")
	node := filepath.Join(module, "node")
	write("node", "#!/bin/sh\necho v0.0.0-fixture\n")
	if err := os.Chmod(node, 0o755); err != nil {
		t.Fatal(err)
	}
	goExecutable := os.Getenv("GO")
	if goExecutable == "" {
		var err error
		if goExecutable, err = exec.LookPath("go"); err != nil {
			t.Fatal("the go command is unavailable:", err)
		}
	}
	binary := GoBinary{Module: module, Package: "./app", Name: "app", Go: goExecutable, Node: node, Env: append(os.Environ(), "GOWORK=off")}
	key := func(b GoBinary) string {
		t.Helper()
		k, err := b.Key()
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	closure, err := binary.Closure()
	if err != nil {
		t.Fatal(err)
	}
	if want := []string{"app/main.go", "data/data.go", "data/schema.sql"}; !slices.Equal(closure, want) {
		t.Fatalf("closure %v, want %v", closure, want)
	}
	base := key(binary)
	if key(binary) != base {
		t.Fatal("an unchanged closure changed its key")
	}
	write("data/data_test.go", "package data\n\nfunc helper() {}\n")
	if key(binary) != base {
		t.Fatal("a test file entered the key")
	}
	changed := map[string]func(){
		"an embedded file":   func() { write("data/schema.sql", "create table two();\n") },
		"a new source file":  func() { write("data/extra.go", "package data\n\nconst Extra = 1\n") },
		"the receipt writer": func() { write(receiptWriter[0], "changed writer\n") },
		"the producer":       func() { write(producerImplementation, "changed producer\n") },
		"the pinned module": func() {
			write("tools/toolchain_pins.json", `{"go_toolchain":"go1.22","cryptographic_module":{"selector":"other"}}`)
		},
		"the module requirement": func() { write("go.sum", "example.test/dependency v1.0.0 h1:x=\n") },
	}
	for _, name := range []string{"an embedded file", "a new source file", "the receipt writer", "the producer", "the pinned module", "the module requirement"} {
		previous := key(binary)
		changed[name]()
		if key(binary) == previous {
			t.Fatalf("%s did not change the key", name)
		}
	}
	current := key(binary)
	for name, declaration := range map[string]GoBinary{
		"tags": func() GoBinary { b := binary; b.Tags = "fixture"; return b }(),
		"name": func() GoBinary { b := binary; b.Name = "other"; return b }(),
	} {
		if key(declaration) == current {
			t.Fatalf("a different %s kept the key", name)
		}
	}
}

// While the Go command's answers are kept (P6-5, G94), a key starts no Go
// command until something those answers were made from changes, and the key
// is always the one the commands would give.
func TestGoBinaryKeyFromKeptAnswers(t *testing.T) {
	defer func(margin time.Duration) { gopackages.SettleMargin = margin }(gopackages.SettleMargin)
	gopackages.SettleMargin = -time.Hour // every file counts as settled
	module, answers := t.TempDir(), t.TempDir()
	write := func(name, content string) {
		t.Helper()
		path := filepath.Join(module, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.test/kept\n\ngo 1.22\n")
	write("go.sum", "")
	write("tools/toolchain_pins.json", `{"go_toolchain":"go1.22","cryptographic_module":{"selector":"fixture"}}`)
	for _, name := range append([]string{producerImplementation}, receiptWriter...) {
		write(name, "producer and receipt writer\n")
	}
	write("app/main.go", "package main\n\nimport \"example.test/kept/data\"\n\nfunc main() { _ = data.Schema }\n")
	write("data/data.go", "package data\n\nimport \"embed\"\n\n//go:embed schema\nvar Schema embed.FS\n")
	write("data/schema/one.sql", "create table one();\n")
	realGo := os.Getenv("GO")
	if realGo == "" {
		var err error
		if realGo, err = exec.LookPath("go"); err != nil {
			t.Fatal("the go command is unavailable:", err)
		}
	}
	// The Go command records each call, so a kept answer is visible.
	calls := filepath.Join(t.TempDir(), "calls")
	tools := t.TempDir()
	for name, body := range map[string]string{
		"go":   "#!/bin/sh\necho \"$1\" >>" + calls + "\nexec " + realGo + " \"$@\"\n",
		"node": "#!/bin/sh\necho v0.0.0-fixture\n",
	} {
		if err := os.WriteFile(filepath.Join(tools, name), []byte(body), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	readied := 0
	binary := GoBinary{Module: module, Package: "./app", Name: "app", Go: filepath.Join(tools, "go"), Node: filepath.Join(tools, "node"),
		Env: append(os.Environ(), "GOWORK=off"), Ready: func() error { readied++; return nil }}
	ran := func() []string {
		data, _ := os.ReadFile(calls)
		_ = os.Remove(calls)
		return strings.Fields(string(data))
	}
	// check computes the key from the kept answers and says which Go
	// commands that started.
	check := func(label string, b GoBinary, commands ...string) string {
		t.Helper()
		readied = 0
		got, err := b.KeptKey(answers)
		if err != nil {
			t.Fatal(err)
		}
		if started := ran(); !slices.Equal(started, commands) && !(len(started) == 0 && len(commands) == 0) {
			t.Fatalf("%s: started %v, want %v", label, started, commands)
		}
		if want := min(len(commands), 1); readied != want {
			t.Fatalf("%s: the toolchain was readied %d times, want %d", label, readied, want)
		}
		want, err := b.Key()
		if err != nil {
			t.Fatal(err)
		}
		ran()
		if got != want {
			t.Fatalf("%s: the key from kept answers %s differs from the key %s", label, got, want)
		}
		return got
	}
	// The first key finds the environment files, lists main and then the
	// package it imports, and asks for the settings.
	base := check("the first key", binary, "env", "list", "list", "env")
	if check("an unchanged closure", binary) != base {
		t.Fatal("kept answers changed the key")
	}
	// A test file is part of its package's answer and of no build: the
	// package is listed again and the key stays.
	write("data/data_test.go", "package data\n")
	if check("a test file", binary, "list") != base || check("a test file, again", binary) != base {
		t.Fatal("a test file changed the key")
	}
	previous := base
	for _, change := range []struct {
		label    string
		apply    func()
		commands []string
	}{
		{"a source edit", func() {
			write("data/data.go", "package data\n\nimport \"embed\"\n\n//go:embed schema\nvar Schema embed.FS\n\nconst Edited = 1\n")
		}, []string{"list"}},
		{"a new file in an embedded directory", func() { write("data/schema/two.sql", "create table two();\n") }, []string{"list"}},
		{"a new embedded subdirectory", func() { write("data/schema/more/three.sql", "create table three();\n") }, []string{"list"}},
		// The checksums are a key input the Go command's answers about
		// this checkout's packages do not depend on.
		{"the module requirement", func() { write("go.sum", "example.test/dependency v1.0.0 h1:x=\n") }, nil},
		// The manifest can select a toolchain and decides every import.
		{"the module manifest", func() { write("go.mod", "module example.test/kept\n\ngo 1.23\n") }, []string{"list", "list", "env"}},
	} {
		change.apply()
		key := check(change.label, binary, change.commands...)
		if key == previous {
			t.Fatalf("%s did not change the key", change.label)
		}
		if check(change.label+", again", binary) != key {
			t.Fatalf("%s: the kept answers changed the key", change.label)
		}
		previous = key
	}
	// A file a build constraint excludes changes its package's answer and
	// no key.
	write("data/other.go", "//go:build ignore\n\npackage data\n")
	if check("a file a build constraint excludes", binary, "list") != previous {
		t.Fatal("an excluded file changed the key")
	}
	// Another build environment has its own answers, and leaves these.
	other := binary
	other.Env = append(slices.Clone(binary.Env), "GOFLAGS=-tags=other")
	if check("another build environment", other, "env", "list", "list", "env") == previous {
		t.Fatal("another build environment kept the key")
	}
	check("the first environment", binary)
	// A workspace file can change where modules resolve, so an environment
	// that reads one checks every answer against it.
	workspace := binary
	workspace.Env = slices.DeleteFunc(slices.Clone(binary.Env), func(entry string) bool { return strings.HasPrefix(entry, "GOWORK=") })
	workspace.Env = append(workspace.Env, "GOWORK=")
	check("an environment that reads workspace files", workspace, "env", "list", "list", "env")
	check("an environment that reads workspace files, again", workspace)
	write("go.work", "go 1.23\n\nuse .\n")
	check("a workspace file", workspace, "list", "list", "env")
	check("a workspace file, again", workspace)
}
