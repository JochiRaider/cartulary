package webassets_test

import (
	"archive/zip"
	"bytes"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi/webassets"
	"github.com/JochiRaider/cartulary/internal/testutil/browserbuild"
	"io"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
)

func TestReadBrowserRootHTMLValidatesAndInjectsBuildBoundSupport(t *testing.T) {
	t.Run("client support byte ceiling precedes parsing", func(t *testing.T) {
		files := browserbuild.Files(t)
		files["assets/generated/client-extension-support-registry.json"].Data = bytes.Repeat([]byte(" "), (1<<20)+1)
		browserbuild.Seal(t, files)
		if _, err := webassets.Load(files); err == nil || !strings.Contains(err.Error(), "byte limit") {
			t.Fatalf("support byte limit was not applied before parsing: %v", err)
		}
	})

	b := browserbuild.New(t)
	if !strings.Contains(string(b.RootHTML()), `id="cartulary-client-extension-support-registry"`) {
		t.Fatal("missing client support bootstrap")
	}
	for _, mutate := range []func(fstest.MapFS){
		func(f fstest.MapFS) { delete(f, "assets/generated/extension-registry-integrity.json") },
		func(f fstest.MapFS) {
			f["assets/generated/extension-registry-integrity.sha256"].Data = []byte(strings.Repeat("a", 64) + "\n")
		},
		func(f fstest.MapFS) {
			f["assets/generated/client-extension-support-registry.json"].Data = []byte("{}\n")
		},
		func(f fstest.MapFS) { f["assets/generated/client-bootstrap-template.json"].Data = []byte("{}\n") },
	} {
		f := browserbuild.Files(t)
		mutate(f)
		browserbuild.Seal(t, f)
		if _, err := webassets.Load(f); err == nil {
			t.Fatal("corrupt final package admitted")
		}
	}
}
func TestReadBrowserRootHTMLRejectsStaticMappingMismatch(t *testing.T) {
	for _, name := range []string{"assets/extra.js", "index.html", "outside.js", "assets/app.js"} {
		t.Run(name, func(t *testing.T) {
			f := browserbuild.Files(t)
			var data bytes.Buffer
			w := zip.NewWriter(&data)
			for _, entry := range []string{"assets/app.js", name} {
				file, err := w.Create(entry)
				if err != nil {
					t.Fatal(err)
				}
				if _, err := file.Write([]byte("console.log('fixture');")); err != nil {
					t.Fatal(err)
				}
			}
			if err := w.Close(); err != nil {
				t.Fatal(err)
			}
			f["assets/generated/web-assets.zip"].Data = data.Bytes()
			browserbuild.Seal(t, f)
			if _, err := webassets.Load(f); err == nil {
				t.Fatal("invalid static mapping admitted")
			}
		})
	}
}
func TestReadIndexHTMLUsesArchiveWhenPresent(t *testing.T) {
	f := browserbuild.Files(t)
	b, err := webassets.Load(f)
	if err != nil {
		t.Fatal(err)
	}
	// Mutating callers' buffers and returned metadata cannot alter the build.
	original := string(b.RootHTML())
	root := b.RootHTML()
	root[0] = 'x'
	c := b.Contracts()
	c.ClientSupportJSON[0] = 'x'
	f["assets/generated/web-assets.zip"].Data[0] = 'x'
	if string(b.RootHTML()) != original {
		t.Fatal("mutable bootstrap")
	}
	if _, ok := b.StaticFile("assets/app.js"); !ok {
		t.Fatal("the build lost its static file")
	}
	if b.Contracts().ClientSupportJSON[0] != '{' {
		t.Fatal("mutable contracts")
	}
}

// A static file is a row of the client asset-set manifest, with the row's
// digest and the archived bytes (Core 01 REQ-01-722). Nothing else in the
// archive is one.
func TestStaticFileUsesArchiveWhenPresent(t *testing.T) {
	files := browserbuild.Files(t)
	archiveBytes := files["assets/generated/web-assets.zip"].Data
	archive, err := zip.NewReader(bytes.NewReader(archiveBytes), int64(len(archiveBytes)))
	if err != nil {
		t.Fatal(err)
	}
	b, err := webassets.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	file, ok := b.StaticFile("assets/app.js")
	if !ok {
		t.Fatal("assets/app.js is no static file")
	}
	for range 2 { // every Open reads from the start
		reader, err := file.Open()
		if err != nil {
			t.Fatalf("open the static file: %v", err)
		}
		body, err := io.ReadAll(reader)
		if closeErr := reader.Close(); err != nil || closeErr != nil || string(body) != "console.log('fixture');" {
			t.Fatalf("static bytes: %q %v %v", body, err, closeErr)
		}
		if file.LogicalPath != "assets/app.js" || file.ByteLength != int64(len(body)) || file.SHA256 != browserbuild.SHA(body) {
			t.Fatalf("static file row: %q %d %q", file.LogicalPath, file.ByteLength, file.SHA256)
		}
	}
	for _, name := range []string{"index.html", "client-bootstrap-template.json", "client-extension-support-registry.json", "assets", "assets/", "/assets/app.js", "assets/missing.js"} {
		if _, ok := b.StaticFile(name); ok {
			t.Fatalf("no static file, yet served: %s", name)
		}
	}
	for _, name := range []string{
		"_contracts/client-asset-set-manifest.json",
		"_contracts/client-extension-support-registry.json",
		"_contracts/client-bootstrap-template.json",
		"_contracts/extension-registry-integrity.json",
		"_contracts/extension-registry-integrity.sha256",
	} {
		if body, err := fs.ReadFile(archive, name); err != nil || len(body) == 0 {
			t.Fatalf("private contract fixture missing: %s: %v", name, err)
		}
		if _, ok := b.StaticFile(name); ok {
			t.Fatalf("private contract is a static file: %s", name)
		}
	}
}
func TestReadIndexHTMLRejectsMissingFinalPackage(t *testing.T) {
	if _, err := webassets.Load(fstest.MapFS{"assets/fallback/index.html": {Data: []byte("fallback")}}); err == nil {
		t.Fatal("missing final package admitted")
	}
}
