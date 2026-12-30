package codegenboundary_test

import (
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/sourcecheck"
)

const (
	repoImportPrefix         = "github.com/JochiRaider/cartulary/"
	testutilImportPathPrefix = repoImportPrefix + "internal/testutil"
)

const revisionsSupportImportPath = testutilImportPathPrefix + "/revisionsupport"

func TestRuntimeGoFilesDoNotImportInternalTestutil(t *testing.T) {
	t.Run("scanner fixtures", func(t *testing.T) {
		fixture := fstest.MapFS{
			"cmd/a/main.go":                          {Data: []byte("package main\nimport alias `" + testutilImportPathPrefix + "/child`")},
			"internal/modules/x/deep/runtime.go":     {Data: []byte("//go:build never_enabled\n\npackage x\nimport (\n_ \"" + testutilImportPathPrefix + "\"\n)")},
			"internal/modules/x/comment.go":          {Data: []byte("package x\n// import `" + testutilImportPathPrefix + "`\nimport `" + testutilImportPathPrefix + "suffix`")},
			"internal/modules/x/testsupport/bad.go":  {Data: []byte("invalid")},
			"internal/gen/bad.go":                    {Data: []byte("invalid")},
			"internal/platform/x/testsupport/bad.go": {Data: []byte("invalid")},
			"internal/testutil/bad.go":               {Data: []byte("invalid")},
			"internal/testharness/bad.go":            {Data: []byte("invalid")},
			"internal/platform/contracttest/bad.go":  {Data: []byte("invalid")},
			"internal/modules/x/ignored_test.go":     {Data: []byte("invalid")},
			"outside/poison.go":                      {Data: []byte("invalid")},
		}
		files, err := runtimeImports(fixture)
		if err != nil {
			t.Fatal(err)
		}
		got := strings.Join(importOffenders(files, testutilImportPathPrefix), "\n")
		if got != "cmd/a/main.go\ninternal/modules/x/deep/runtime.go" {
			t.Fatalf("offenders: %s", got)
		}
		fixture["internal/modules/x/broken.go"] = &fstest.MapFile{Data: []byte("package x\nimport (")}
		if _, err := runtimeImports(fixture); err == nil {
			t.Fatal("malformed source accepted")
		}
		delete(fixture, "internal/modules/x/broken.go")
		fixture["cmd/link.go"] = &fstest.MapFile{Mode: fs.ModeSymlink, Data: []byte("elsewhere.go")}
		if _, err := runtimeImports(fixture); err == nil {
			t.Fatal("linked source accepted")
		}
		delete(fixture, "cmd/link.go")
		delete(fixture, "cmd/a/main.go")
		if _, err := runtimeImports(fixture); err == nil {
			t.Fatal("missing root accepted")
		}
	})

	offenders := runtimeGoImportOffenders(t, testutilImportPathPrefix)
	if len(offenders) > 0 {
		t.Fatalf("runtime Go files must not import internal/testutil:\n%s", strings.Join(offenders, "\n"))
	}
}

// The narrow witness preserves Revisions-only selection under single-owner
// catalog routing; mechanics and production scanning remain shared.
func TestRuntimeGoFilesDoNotImportRevisionsSupport(t *testing.T) {
	if _, err := runtimeImports(fstest.MapFS{"cmd": {Mode: fs.ModeDir}, "internal": {Mode: fs.ModeDir}}); err == nil {
		t.Fatal("empty runtime scope accepted")
	}
	files := []sourcecheck.FileImports{{Path: "internal/modules/peer/runtime.go", Imports: []string{revisionsSupportImportPath + "/child"}}}
	if got := importOffenders(files, revisionsSupportImportPath); len(got) != 1 {
		t.Fatal("Revisions witness did not reject support descendant")
	}
	offenders := runtimeGoImportOffenders(t, revisionsSupportImportPath)
	if len(offenders) > 0 {
		t.Fatalf("runtime Go files must not import Revisions test support:\n%s", strings.Join(offenders, "\n"))
	}
}

func runtimeGoImportOffenders(t *testing.T, importPathPrefix string) []string {
	t.Helper()
	files, err := runtimeImports(os.DirFS(checkout.Root(t)))
	if err != nil {
		t.Fatal(err)
	}
	return importOffenders(files, importPathPrefix)
}

// runtimeImports reads the production Go files of the runtime trees: cmd and
// what lies under internal beside generated code and test support. A new
// tree under internal is walked too, and is refused until it is declared here.
func runtimeImports(source fs.FS) ([]sourcecheck.FileImports, error) {
	//cartulary:reads cmd internal/app internal/modules internal/platform
	files, err := sourcecheck.ReadImportsUnder(source, []string{"cmd", "internal"}, func(path string) bool {
		return path == "internal/gen" || path == "internal/testutil" || path == "internal/testharness" ||
			path == "internal/platform/contracttest" ||
			((strings.HasPrefix(path, "internal/modules/") || strings.HasPrefix(path, "internal/platform/")) &&
				strings.HasSuffix(path, "/testsupport"))
	})
	if err == nil && len(files) == 0 {
		return nil, fmt.Errorf("runtime import scope contains no production Go files")
	}
	return files, err
}

func importOffenders(files []sourcecheck.FileImports, prefix string) []string {
	var offenders []string
	for _, file := range files {
		for _, imported := range file.Imports {
			if imported == prefix || strings.HasPrefix(imported, prefix+"/") {
				offenders = append(offenders, file.Path)
				break
			}
		}
	}
	return offenders
}

// readsDirectiveMarker starts a harness reads directive: the declaration of a
// repository file that test code, test support or a tool reads at run time.
// Runtime Go files hold none. What a product binary reads is its
// configuration, never an input of the test harness.
const readsDirectiveMarker = "//cartulary:reads"

func TestRuntimeGoFilesHoldNoReadsDirective(t *testing.T) {
	t.Run("scanner fixtures", func(t *testing.T) {
		directive := readsDirectiveMarker + " contracts\n"
		fixture := fstest.MapFS{
			"cmd/a/main.go":                          {Data: []byte("package main\n\nfunc main() {\n\t" + directive + "}\n")},
			"internal/platform/x/quoted.go":          {Data: []byte("package x\n\nconst marker = \"" + readsDirectiveMarker + " contracts\"\n")},
			"internal/platform/x/trailing.go":        {Data: []byte("package x // " + directive)},
			"internal/modules/x/testsupport/read.go": {Data: []byte("package testsupport\n\n" + directive)},
			"internal/testutil/read.go":              {Data: []byte("package testutil\n\n" + directive)},
			"internal/modules/x/read_test.go":        {Data: []byte("package x\n\n" + directive)},
		}
		offenders, err := readsDirectiveOffenders(fixture)
		if err != nil {
			t.Fatal(err)
		}
		// Only a directive on its own line in a runtime file counts: not the
		// marker in a string or after code, and not test code or test support.
		if got := strings.Join(offenders, "\n"); got != "cmd/a/main.go" {
			t.Fatalf("offenders: %s", got)
		}
	})

	offenders, err := readsDirectiveOffenders(os.DirFS(checkout.Root(t)))
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Fatalf("runtime Go files must not declare harness reads; move the reading code to a tool or to test support:\n%s", strings.Join(offenders, "\n"))
	}
}

// readsDirectiveOffenders lists the runtime Go files that hold a reads
// directive, over the same runtime scope as the import guards.
func readsDirectiveOffenders(source fs.FS) ([]string, error) {
	files, err := runtimeImports(source)
	if err != nil {
		return nil, err
	}
	var offenders []string
	for _, file := range files {
		data, err := fs.ReadFile(source, file.Path)
		if err != nil {
			return nil, err
		}
		for line := range strings.SplitSeq(string(data), "\n") {
			if strings.HasPrefix(strings.TrimLeft(line, " \t"), readsDirectiveMarker) {
				offenders = append(offenders, file.Path)
				break
			}
		}
	}
	return offenders, nil
}
