package goenv

import (
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
)

// The pinned Go environment is the declared settings with the pinned
// toolchain and cryptographic module; the repository's pins declare it with
// cgo disabled.
func TestPinnedEnvironment(t *testing.T) {
	environment, err := Read(checkout.Root(t))
	if err != nil {
		t.Fatal(err)
	}
	if environment["CGO_ENABLED"] != "0" || environment["GOOS"] != "linux" || environment["GOENV"] != "off" || environment["GOFLAGS"] != "-buildvcs=false" ||
		!strings.HasPrefix(environment["GOTOOLCHAIN"], "go1.") || environment["GOFIPS140"] == "" {
		t.Fatalf("pinned environment %v", environment)
	}
	if Race(environment)["CGO_ENABLED"] != "1" || environment["CGO_ENABLED"] != "0" {
		t.Fatal("a race build must enable cgo without changing the pinned environment")
	}
	entries := Entries(map[string]string{"B": "2", "A": "1"})
	if strings.Join(entries, ",") != "A=1,B=2" {
		t.Fatalf("entries %v", entries)
	}
	settings := `"GOOS":"linux","GOARCH":"amd64","GOAMD64":"v1","CGO_ENABLED":"0","GOFLAGS":"","GOENV":"off","GOEXPERIMENT":"","GOWORK":"off","GO111MODULE":"on"`
	for name, pins := range map[string]string{
		"a missing setting":  `{"go_toolchain":"go1.27.4","go_environment":{"GOOS":"linux"},"cryptographic_module":{"selector":"s"}}`,
		"an extra setting":   `{"go_toolchain":"go1.27.4","go_environment":{` + settings + `,"GOROOT":"/x"},"cryptographic_module":{"selector":"s"}}`,
		"no toolchain":       `{"go_environment":{` + settings + `},"cryptographic_module":{"selector":"s"}}`,
		"no module selector": `{"go_toolchain":"go1.27.4","go_environment":{` + settings + `}}`,
	} {
		if _, err := Parse([]byte(pins)); err == nil {
			t.Fatalf("%s was accepted", name)
		}
	}
}

// A Go command that loads a command package asks Git for the checkout's state
// unless it is told not to, and fails where Git cannot answer. A confined
// unit cannot read Git's directory (TH-HARNESS-REQ-876), so the pinned flags
// tell every Go command not to ask (G104). The fixture's Git directory is one
// Git itself rejects, which is what such a unit meets.
func TestPinnedFlagsKeepGoFromAskingGit(t *testing.T) {
	pinned, err := Read(checkout.Root(t))
	if err != nil {
		t.Fatal(err)
	}
	module := t.TempDir()
	for name, content := range map[string]string{
		"go.mod":           "module example.test/stamped\n\ngo 1.22\n",
		"cmd/tool/main.go": "package main\n\nfunc main() {}\n",
	} {
		if err := os.MkdirAll(filepath.Dir(filepath.Join(module, name)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(module, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(module, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	run := func(flags string, args ...string) (string, error) {
		environment := maps.Clone(pinned)
		environment["GOFLAGS"] = flags
		command := exec.Command("go", args...)
		command.Dir = module
		command.Env = append(os.Environ(), Entries(environment)...)
		output, err := command.CombinedOutput()
		return string(output), err
	}
	commands := [][]string{{"list", "-deps", "./cmd/tool"}, {"list", "-deps", "-test", "./cmd/tool"}, {"build", "-o", os.DevNull, "./cmd/tool"}}
	for _, args := range commands {
		// With no flag the command asks Git: the fixture can show the defect.
		if output, err := run("", args...); err == nil || !strings.Contains(output, "error obtaining VCS status") {
			t.Fatalf("go %v without the pinned flags = %v, and does not ask Git:\n%s", args, err, output)
		}
		// Under the pinned flags it does not ask, with no flag of its own.
		if output, err := run(pinned["GOFLAGS"], args...); err != nil {
			t.Fatalf("go %v under the pinned flags: %v\n%s", args, err, output)
		}
		// A tool that sets its own flags extends the pinned ones.
		if output, err := run(pinned["GOFLAGS"]+" -mod=readonly", args...); err != nil {
			t.Fatalf("go %v under extended flags: %v\n%s", args, err, output)
		}
	}
}
