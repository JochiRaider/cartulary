//go:build linux

package harnessplan

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/artifactstore"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/gopackages"
)

// The package provider composes a closure from the Go command's answers
// about single packages, following imports under the checkout's module
// paths. The Go command can also list a package's whole dependency graph
// itself. For every Go package a registered producer builds, the two give
// the same files of the checkout (G94), so a module layout the provider's
// rule does not follow, such as a foreign module replaced by a local
// directory, fails here instead of leaving a file out of a key.
func TestBuildClosuresEqualTheGoCommandsDependencyList(t *testing.T) {
	root := checkout.Root(t)
	registry, err := artifactstore.ReadRegistry(root)
	if err != nil {
		t.Fatal(err)
	}
	tool := processGoTool(t)
	provider := gopackages.Open(root, tool, gopackages.WorkingTree(root), "")
	builds := registry.GoBuilds()
	if len(builds) < 4 {
		t.Fatalf("the registry builds only %v", builds)
	}
	for _, build := range builds {
		directory := path.Join(build.ModuleDir, strings.TrimPrefix(build.Package, "./"))
		closure, err := provider.Closure(gopackages.Variant{Module: build.ModuleDir, Tags: build.Tags}, []string{directory}, false)
		if err != nil {
			t.Fatal(build.Producer, err)
		}
		composed := gopackages.Files(closure)
		listed := dependencyList(t, tool, root, build)
		if len(listed) == 0 {
			t.Fatalf("%s: the Go command lists no file of the checkout", build.Producer)
		}
		for _, file := range listed {
			if !slices.Contains(composed, file) {
				t.Errorf("%s: the build reads %s, which the provider's closure lacks", build.Producer, file)
			}
		}
		for _, file := range composed {
			if !slices.Contains(listed, file) {
				t.Errorf("%s: the provider's closure holds %s, which the build does not read", build.Producer, file)
			}
		}
	}
}

// dependencyList is what `go list -deps` says a build of one package reads
// from the checkout: the files compiled and embedded for every package the
// Go command places beneath the checkout's root.
func dependencyList(t *testing.T, tool gopackages.Tool, root string, build artifactstore.GoBuild) []string {
	t.Helper()
	args := []string{"list", "-deps", "-json=Dir,Standard,GoFiles,CgoFiles,CFiles,CXXFiles,MFiles,HFiles,FFiles,SFiles,SwigFiles,SwigCXXFiles,SysoFiles,EmbedFiles"}
	if build.Tags != "" {
		args = append(args, "-tags", build.Tags)
	}
	command := exec.Command(tool.Executable, append(args, "--", build.Package)...)
	command.Dir, command.Env = filepath.Join(root, filepath.FromSlash(build.ModuleDir)), tool.Environment
	var stderr bytes.Buffer
	command.Stderr = &stderr
	output, err := command.Output()
	if err != nil {
		t.Fatalf("%s: go list -deps: %v: %s", build.Producer, err, stderr.String())
	}
	var files []string
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var listed struct {
			Dir                                                 string
			Standard                                            bool
			GoFiles, CgoFiles, CFiles, CXXFiles, MFiles, HFiles []string
			FFiles, SFiles, SwigFiles, SwigCXXFiles, SysoFiles  []string
			EmbedFiles                                          []string
		}
		if err := decoder.Decode(&listed); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			t.Fatal(err)
		}
		relative, err := filepath.Rel(root, listed.Dir)
		if listed.Standard || err != nil || !filepath.IsLocal(relative) {
			continue
		}
		for _, name := range slices.Concat(listed.GoFiles, listed.CgoFiles, listed.CFiles, listed.CXXFiles, listed.MFiles, listed.HFiles,
			listed.FFiles, listed.SFiles, listed.SwigFiles, listed.SwigCXXFiles, listed.SysoFiles, listed.EmbedFiles) {
			files = append(files, path.Join(filepath.ToSlash(relative), name))
		}
	}
	return dedupe(files)
}

// A unit that runs a built binary and the artifact store that builds it
// agree on what the binary is built from (G94). One package provider answers
// both; this checks the two compositions on the repository itself: every
// file of the store's build closure that the source snapshot holds is an
// input of the unit, and every Go file among the unit's binary inputs is in
// the build closure.
func TestRuntimeBinaryInputsMatchTheBuildKey(t *testing.T) {
	root := checkout.Root(t)
	in, err := Load(root)
	if err != nil {
		t.Fatal(err)
	}
	source, err := CaptureSource(root)
	if err != nil {
		t.Fatal(err)
	}
	registry, err := artifactstore.ReadRegistry(root)
	if err != nil {
		t.Fatal(err)
	}
	tool := processGoTool(t)
	planner := newCachePlanner(root, in, source.Inputs, CacheContext{Go: tool}, false)
	if len(in.Topology.RuntimeBinaries) == 0 {
		t.Fatal("the topology declares no runtime binary")
	}
	for _, binary := range in.Topology.RuntimeBinaries {
		index := slices.IndexFunc(registry.Producers, func(d artifactstore.Declaration) bool {
			return d.Kind == "go_binary" && d.Binding == binary.OutputMakeVariable
		})
		if index < 0 {
			t.Fatalf("runtime binary %s has no Go binary producer", binary.ID)
		}
		declared := registry.Producers[index]
		built, err := artifactstore.GoBinary{Module: root, Package: declared.Package, Tags: declared.Tags, Name: declared.Name,
			Go: tool.Executable, Env: tool.Environment}.Closure()
		if err != nil {
			t.Fatal(err)
		}
		set := planner.newMembers(0)
		if _, err := planner.binaryInputs([]string{binary.ID}, set); err != nil {
			t.Fatal(err)
		}
		inputs := map[string]bool{}
		for index := range set.first {
			inputs[source.Inputs[index].Path] = true
		}
		held, generated := 0, 0
		for _, file := range built {
			if _, ok := planner.index(file); !ok {
				// Another producer's output, such as the embedded web
				// assets: Git ignores it and the unit is keyed through
				// that producer's declared inputs.
				generated++
				continue
			}
			held++
			if !inputs[file] {
				t.Errorf("%s: the build reads %s, which the unit's inputs lack", binary.ID, file)
			}
		}
		for file := range inputs {
			if strings.HasSuffix(file, ".go") && !slices.Contains(built, file) {
				t.Errorf("%s: the unit's inputs hold %s, which the build does not read", binary.ID, file)
			}
		}
		if held == 0 {
			t.Errorf("%s: the build closure holds no snapshot file", binary.ID)
		}
		t.Logf("%s: %d build files in the snapshot, %d generated", binary.ID, held, generated)
	}
}
