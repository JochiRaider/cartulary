package webassets_test

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi/webassets"
	"github.com/JochiRaider/cartulary/internal/testutil/browserbuild"
	"io"
	"io/fs"
	"slices"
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

// A file's gzip form is the archive's own deflate stream as one gzip member,
// and a file that it does not make a tenth shorter has none (Core 01
// REQ-01-726). A stream that does not decode to the file's row refuses the
// build, also where the archive's own reader would overlook it.
func TestStaticFileGzipForm(t *testing.T) {
	text := bytes.Repeat([]byte("export const value = 'fixture';\n"), 64)
	noise := make([]byte, 4096) // as a compressed font: nothing repeats
	state := uint32(1)
	for i := range noise {
		state = state*1664525 + 1013904223
		noise[i] = byte(state >> 24)
	}
	static := map[string][]byte{
		"assets/app.js": text, "assets/face.woff2": noise, "assets/tiny.js": []byte("export{};"), "assets/empty.txt": {},
		// Both forms are shorter than their files: one by less than a tenth,
		// and one by more.
		"assets/under.bin": append(slices.Clone(noise), make([]byte, 400)...),
		"assets/over.bin":  append(slices.Clone(noise), make([]byte, 600)...),
	}
	files := browserbuild.FilesOf(t, static)
	b, err := webassets.Load(files)
	if err != nil {
		t.Fatal(err)
	}
	for name := range static {
		file, ok := b.StaticFile(name)
		if !ok || (file.Gzip != nil) != (name == "assets/app.js" || name == "assets/over.bin") {
			t.Fatalf("%s: a static file %v, a gzip form %v", name, ok, file.Gzip != nil)
		}
	}
	file, _ := b.StaticFile("assets/app.js")
	for range 2 { // every Open reads from the start
		reader, err := file.Gzip.Open()
		if err != nil {
			t.Fatal(err)
		}
		form, err := io.ReadAll(reader)
		if closeErr := reader.Close(); err != nil || closeErr != nil || int64(len(form)) != file.Gzip.ByteLength {
			t.Fatalf("gzip form: %d bytes, want %d: %v %v", len(form), file.Gzip.ByteLength, err, closeErr)
		}
		member, err := gzip.NewReader(bytes.NewReader(form))
		if err != nil {
			t.Fatal(err)
		}
		if body, err := io.ReadAll(member); err != nil || !bytes.Equal(body, text) {
			t.Fatalf("the gzip form decodes to %d bytes, want the file's %d: %v", len(body), len(text), err)
		}
	}

	// The same build with one entry's stream changed, in an archive that
	// states the change.
	for name, change := range map[string]func(*zip.FileHeader, []byte) []byte{
		"unchanged":                  func(_ *zip.FileHeader, stream []byte) []byte { return stream },
		"bytes after the stream":     func(_ *zip.FileHeader, stream []byte) []byte { return append(stream, "trailing"...) },
		"no checksum in the archive": func(header *zip.FileHeader, stream []byte) []byte { header.CRC32 = 0; return stream },
		"a stream cut short":         func(_ *zip.FileHeader, stream []byte) []byte { return stream[:len(stream)-4] },
	} {
		original := files["assets/generated/web-assets.zip"].Data
		source, err := zip.NewReader(bytes.NewReader(original), int64(len(original)))
		if err != nil {
			t.Fatal(err)
		}
		var rebuilt bytes.Buffer
		writer := zip.NewWriter(&rebuilt)
		for _, entry := range source.File {
			raw, err := entry.OpenRaw()
			if err != nil {
				t.Fatal(err)
			}
			stream, err := io.ReadAll(raw)
			if err != nil {
				t.Fatal(err)
			}
			header := entry.FileHeader
			if entry.Name == "assets/app.js" {
				stream = change(&header, stream)
				header.CompressedSize64 = uint64(len(stream))
			}
			target, err := writer.CreateRaw(&header)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := target.Write(stream); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		changed := fstest.MapFS{"assets/generated/web-assets.zip": {Data: rebuilt.Bytes()}}
		if _, err := webassets.Load(changed); (err == nil) != (name == "unchanged") {
			t.Errorf("%s: load: %v", name, err)
		}
	}
}
