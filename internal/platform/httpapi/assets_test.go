package httpapi

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi/webassets"
)

// fixtureBuild is a browser build's static files by logical path, each with
// the digest its manifest row would hold. That digest is not the hash of the
// file's bytes, so a server that computed a validator of its own fails. A file
// that gzip makes a tenth shorter has that form, as in a packaged build.
type fixtureBuild map[string]string

func (b fixtureBuild) StaticFile(logicalPath string) (webassets.StaticFile, bool) {
	body, ok := b[logicalPath]
	if !ok {
		return webassets.StaticFile{}, false
	}
	file := webassets.StaticFile{
		LogicalPath: logicalPath,
		ByteLength:  int64(len(body)),
		SHA256:      fixtureDigest(logicalPath),
		Open:        func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader(body)), nil },
	}
	if form := gzipForm(body); 10*len(form) <= 9*len(body) {
		file.Gzip = &webassets.GzipForm{
			ByteLength: int64(len(form)),
			Open:       func() (io.ReadCloser, error) { return io.NopCloser(bytes.NewReader(form)), nil },
		}
	}
	return file, true
}

// numberedLines is text of the given length in which no two places read
// alike, so a part answered from the wrong place is seen.
func numberedLines(length int) string {
	var text strings.Builder
	for line := 0; text.Len() < length; line++ {
		fmt.Fprintf(&text, "%07d\n", line)
	}
	return text.String()[:length]
}

func fixtureDigest(of string) string {
	sum := sha256.Sum256([]byte("manifest row of " + of))
	return hex.EncodeToString(sum[:])
}

// The diagram frame's headers come from the file its build emitted beside it,
// never from this server's own copy (Core 04 REQ-04-046e). The fixture's
// values differ from the build's so a server that sent any other headers fails.
func TestRegisterAssets_DiagramFrameCarriesSandboxPolicy(t *testing.T) {
	t.Parallel()

	const (
		frame   = "<!doctype html><title>Diagram frame</title>"
		policy  = "sandbox allow-scripts; default-src 'none'; img-src data:"
		options = "nosniff"
	)
	mux := http.NewServeMux()
	if err := registerAssets(mux, fixtureBuild{
		"assets/report-builder/diagram-frame.html":         frame,
		"assets/report-builder/diagram-frame.headers.json": `{"Content-Security-Policy":"` + policy + `","X-Content-Type-Options":"` + options + `"}` + "\n",
		"assets/app.js": "console.log('fixture');",
	}); err != nil {
		t.Fatalf("register assets: %v", err)
	}
	serve := func(method, target string, conditions ...string) *http.Response {
		request := httptest.NewRequest(method, target, nil)
		for i := 0; i+1 < len(conditions); i += 2 {
			request.Header.Set(conditions[i], conditions[i+1])
		}
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		return recorder.Result()
	}

	for _, method := range []string{http.MethodGet, http.MethodHead} {
		response := serve(method, "/assets/report-builder/diagram-frame.html")
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil {
			t.Fatalf("%s frame: read body: %v", method, err)
		}
		if response.StatusCode != http.StatusOK {
			t.Fatalf("%s frame: status %d", method, response.StatusCode)
		}
		want := map[string]string{
			"Content-Security-Policy": policy,
			"X-Content-Type-Options":  options,
			"Content-Type":            "text/html; charset=utf-8",
		}
		for name, value := range want {
			if got := response.Header.Values(name); len(got) != 1 || got[0] != value {
				t.Fatalf("%s frame: %s = %q, want %q", method, name, got, value)
			}
		}
		if method == http.MethodGet && string(body) != frame {
			t.Fatalf("frame body = %q, want %q", body, frame)
		}

		// A browser that holds the frame is told so without a body, and that
		// answer carries the policy too.
		kept := serve(method, "/assets/report-builder/diagram-frame.html", "If-None-Match", response.Header.Get("ETag"))
		_ = kept.Body.Close()
		if kept.StatusCode != http.StatusNotModified || kept.Header.Get("Content-Security-Policy") != policy || kept.Header.Get("X-Content-Type-Options") != options {
			t.Fatalf("%s frame, kept copy: status %d policy %q options %q", method, kept.StatusCode, kept.Header.Get("Content-Security-Policy"), kept.Header.Get("X-Content-Type-Options"))
		}
	}

	// A path that cleans to the frame is redirected to it, never served
	// without the frame's policy.
	unclean := serve(http.MethodGet, "/assets/report-builder/../report-builder/diagram-frame.html")
	_ = unclean.Body.Close()
	if unclean.StatusCode/100 != 3 || unclean.Header.Get("Location") != "/assets/report-builder/diagram-frame.html" {
		t.Fatalf("unclean frame path: status %d location %q", unclean.StatusCode, unclean.Header.Get("Location"))
	}

	// The frame's policy is the frame's alone.
	other := serve(http.MethodGet, "/assets/app.js")
	_ = other.Body.Close()
	if other.StatusCode != http.StatusOK || other.Header.Get("Content-Security-Policy") != "" {
		t.Fatalf("other asset: status %d policy %q", other.StatusCode, other.Header.Get("Content-Security-Policy"))
	}
}

// A build whose frame lacks valid emitted headers is refused, so the frame is
// never served without its policy; a build without the frame serves no frame.
func TestRegisterAssets_RefusesFrameWithoutItsHeaders(t *testing.T) {
	t.Parallel()

	const frame = "assets/report-builder/diagram-frame.html"
	const headers = "assets/report-builder/diagram-frame.headers.json"
	refused := map[string]fixtureBuild{
		"frame without headers": {frame: "<!doctype html>"},
		"headers without frame": {headers: `{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff"}`},
		"headers not JSON":      {frame: "<!doctype html>", headers: "sandbox"},
		"an unknown header":     {frame: "<!doctype html>", headers: `{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff","X-Frame-Options":"DENY"}`},
		"a missing header":      {frame: "<!doctype html>", headers: `{"Content-Security-Policy":"sandbox"}`},
		"an empty policy":       {frame: "<!doctype html>", headers: `{"Content-Security-Policy":"","X-Content-Type-Options":"nosniff"}`},
		"a line break":          {frame: "<!doctype html>", headers: `{"Content-Security-Policy":"sandbox\r\nX-Other: 1","X-Content-Type-Options":"nosniff"}`},
		"two objects":           {frame: "<!doctype html>", headers: `{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff"}{}`},
	}
	for name, files := range refused {
		if err := registerAssets(http.NewServeMux(), files); err == nil {
			t.Errorf("%s: the build was admitted", name)
		}
	}

	mux := http.NewServeMux()
	if err := registerAssets(mux, fixtureBuild{"assets/app.js": "console.log('fixture');"}); err != nil {
		t.Fatalf("a build without the frame: %v", err)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/report-builder/diagram-frame.html", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("a build without the frame served it: status %d", recorder.Code)
	}
}

// Core 04 AC-703 for Core 01 REQ-01-722: a static file is answered with the
// digest of its manifest row as its validator and a direction to ask before a
// kept copy is used, and never with a date. A browser whose copy is this
// build's is told so without a body; any other request receives the file.
func TestRegisterAssets_AnswersStaticFilesByManifestDigest(t *testing.T) {
	t.Parallel()

	build := fixtureBuild{
		"assets/app-3f9a1c.js":    "console.log('fixture');",
		"assets/fonts/face.woff2": "wOF2 a font file with a fixed name",
		"assets/fonts/fonts.css":  "@font-face { font-family: Fixture; }",
		"assets/empty.txt":        "",
		// No extension: its type is read from its first bytes, which the
		// server then has to read again from the start.
		"assets/fonts/LICENSE":       "Fixture license text.\n",
		"assets/report-builder/a.js": numberedLines(65536),
	}
	mux := http.NewServeMux()
	if err := registerAssets(mux, build); err != nil {
		t.Fatalf("register assets: %v", err)
	}
	serve := func(method, target string, conditions ...string) (*http.Response, string) {
		t.Helper()
		request := httptest.NewRequest(method, target, nil)
		for i := 0; i+1 < len(conditions); i += 2 {
			request.Header.Set(conditions[i], conditions[i+1])
		}
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, request)
		response := recorder.Result()
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil {
			t.Fatalf("%s %s: read body: %v", method, target, err)
		}
		return response, string(body)
	}
	// Every 2xx and 304 answer carries exactly the validator and the
	// direction, and no date.
	requireValidator := func(label string, response *http.Response, tag string) {
		t.Helper()
		if got := response.Header.Values("ETag"); len(got) != 1 || got[0] != tag {
			t.Fatalf("%s: ETag = %q, want %q", label, got, tag)
		}
		if got := response.Header.Values("Cache-Control"); len(got) != 1 || got[0] != "no-cache" {
			t.Fatalf("%s: Cache-Control = %q, want no-cache", label, got)
		}
		if got := response.Header.Values("Last-Modified"); len(got) != 0 {
			t.Fatalf("%s: Last-Modified = %q, want none", label, got)
		}
	}

	for logicalPath, content := range build {
		target := "/" + logicalPath
		tag := `"sha256:` + fixtureDigest(logicalPath) + `"`
		otherBuild := `"sha256:` + fixtureDigest("another build's "+logicalPath) + `"`
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			wantBody := content
			if method == http.MethodHead {
				wantBody = ""
			}
			label := method + " " + target

			response, body := serve(method, target)
			if response.StatusCode != http.StatusOK || body != wantBody {
				t.Fatalf("%s: status %d, %d body bytes, want 200 and %d", label, response.StatusCode, len(body), len(wantBody))
			}
			if length := response.Header.Get("Content-Length"); length != strconv.Itoa(len(content)) || response.Header.Get("Content-Type") == "" {
				t.Fatalf("%s: Content-Length %q, Content-Type %q, want %d and a type", label, length, response.Header.Get("Content-Type"), len(content))
			}
			requireValidator(label, response, tag)

			// The copy is this build's: as a browser sends it back, as a
			// cache weakens it, and among other tags.
			for _, kept := range []string{tag, "W/" + tag, otherBuild + ", " + tag} {
				response, body := serve(method, target, "If-None-Match", kept)
				if response.StatusCode != http.StatusNotModified || body != "" {
					t.Fatalf("%s with If-None-Match %s: status %d, %d body bytes, want 304 and none", label, kept, response.StatusCode, len(body))
				}
				requireValidator(label+" with its own tag", response, tag)
			}

			// The copy is another build's, or the request gives only a date.
			// Every build's files carry 1980-01-01, so a date confirms nothing.
			for name, conditions := range map[string][]string{
				"another digest's tag":             {"If-None-Match", otherBuild},
				"a date after every build":         {"If-Modified-Since", "Fri, 01 Jan 2100 00:00:00 GMT"},
				"the date every build's files had": {"If-Modified-Since", "Tue, 01 Jan 1980 00:00:00 GMT"},
				"a date before it":                 {"If-Modified-Since", "Mon, 01 Jan 1979 00:00:00 GMT"},
				"a kept copy's date, unmodified":   {"If-Unmodified-Since", "Mon, 01 Jan 1979 00:00:00 GMT"},
			} {
				response, body := serve(method, target, conditions...)
				if response.StatusCode != http.StatusOK || body != wantBody {
					t.Fatalf("%s with %s: status %d, %d body bytes, want 200 and %d", label, name, response.StatusCode, len(body), len(wantBody))
				}
				requireValidator(label+" with "+name, response, tag)
			}
		}
	}

	// A part of a file is answered from the same row, with the same headers.
	const large = "assets/report-builder/a.js"
	for _, span := range []struct {
		header, contentRange string
		from, to             int
	}{
		{"bytes=0-9", "bytes 0-9/65536", 0, 10},
		{"bytes=40000-40099", "bytes 40000-40099/65536", 40000, 40100},
		{"bytes=-16", "bytes 65520-65535/65536", 65520, 65536},
	} {
		response, body := serve(http.MethodGet, "/"+large, "Range", span.header)
		if response.StatusCode != http.StatusPartialContent || response.Header.Get("Content-Range") != span.contentRange || body != build[large][span.from:span.to] {
			t.Fatalf("Range %s: status %d, Content-Range %q, %d body bytes", span.header, response.StatusCode, response.Header.Get("Content-Range"), len(body))
		}
		requireValidator("Range "+span.header, response, `"sha256:`+fixtureDigest(large)+`"`)
	}

	// An address that names no manifest row is no static file.
	for _, target := range []string{"/assets/", "/assets/fonts", "/assets/fonts/", "/assets/missing.js", "/assets/app-3f9a1c.js/", "/assets/report-builder/"} {
		response, _ := serve(http.MethodGet, target)
		if response.StatusCode != http.StatusNotFound || response.Header.Get("ETag") != "" {
			t.Fatalf("GET %s: status %d ETag %q, want 404 and none", target, response.StatusCode, response.Header.Get("ETag"))
		}
	}
}
