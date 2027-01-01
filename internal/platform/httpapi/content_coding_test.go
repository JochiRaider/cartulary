package httpapi

import (
	"bytes"
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// gzipForm is the gzip form of a text, as packaging would make one.
func gzipForm(text string) []byte {
	var form bytes.Buffer
	writer := gzip.NewWriter(&form)
	_, _ = io.WriteString(writer, text) // a buffer takes every write
	_ = writer.Close()
	return form.Bytes()
}

func gunzip(t testing.TB, form string) string {
	t.Helper()
	reader, err := gzip.NewReader(strings.NewReader(form))
	if err != nil {
		t.Fatalf("read the gzip form: %v", err)
	}
	text, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("decode the gzip form: %v", err)
	}
	return string(text)
}

// Core 01 REQ-01-726, the preference: gzip has a weight above zero that is not
// below the weight the request gives identity by name.
func TestPrefersGzip_ReadsAcceptEncoding(t *testing.T) {
	t.Parallel()

	for _, example := range []struct {
		lines []string
		want  bool
	}{
		{nil, false},
		{[]string{""}, false},
		{[]string{"gzip"}, true},
		{[]string{"GZip"}, true},
		{[]string{"x-gzip"}, true},
		{[]string{"gzip, deflate, br, zstd"}, true}, // what Chromium sends
		{[]string{"br", "gzip"}, true},              // two field lines are one list
		{[]string{" , gzip ,, "}, true},
		{[]string{"br, deflate"}, false},
		{[]string{"identity"}, false},
		{[]string{"*"}, true},
		{[]string{"*;q=0"}, false},
		{[]string{"*;q=0, gzip"}, true},
		{[]string{"*, gzip;q=0"}, false},
		{[]string{"gzip;q=0"}, false},
		{[]string{"gzip;q=0.000"}, false},
		{[]string{"gzip;q=0.001"}, true},
		{[]string{"gzip ; Q=1.000"}, true},
		{[]string{"gzip;q=0.5, identity"}, false},
		{[]string{"gzip;q=0.5, identity;q=0.6"}, false},
		{[]string{"gzip;q=0.5, identity;q=0.5"}, true},
		{[]string{"gzip;q=0.5, identity;q=0.049"}, true},
		{[]string{"gzip;q=0.5, *;q=1"}, true}, // identity is not named
		{[]string{"identity;q=0"}, false},
		// None of these parses, so none prefers gzip.
		{[]string{"gzip;q=1.001"}, false},
		{[]string{"gzip;q=2"}, false},
		{[]string{"gzip;q=0.0001"}, false},
		{[]string{"gzip;q=.5"}, false},
		{[]string{"gzip;q="}, false},
		{[]string{"gzip;q=0.x"}, false},
		{[]string{"gzip;level=9"}, false},
		{[]string{"gzip;q=1;q=1"}, false},
		{[]string{"gz ip"}, false},
		{[]string{"gzip, (br)"}, false},
		{[]string{";q=1, gzip"}, false},
		{[]string{"gzip, gzip;q=0"}, false},
		{[]string{"gzip, x-gzip"}, false},
	} {
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header["Accept-Encoding"] = example.lines
		if got := prefersGzip(request); got != example.want {
			t.Errorf("Accept-Encoding %q: prefers gzip = %v, want %v", example.lines, got, example.want)
		}
	}
	ranged := httptest.NewRequest(http.MethodGet, "/", nil)
	ranged.Header.Set("Accept-Encoding", "gzip")
	ranged.Header.Set("Range", "bytes=0-9")
	if prefersGzip(ranged) {
		t.Error("a request for a range prefers gzip")
	}
}

// Core 04 AC-714: the 200 answer of an operation that declares the coding is
// sent in gzip form to a request that prefers it. No other answer is, and no
// operation of Core declares it.
func TestWriteSuccess_CodesOnlyDeclaredAnswers(t *testing.T) {
	t.Parallel()

	data := map[string]any{"text": strings.Repeat("repeated text <&> ", 4096)}
	answer := func(metadata OperationMetadata, accepted string, write func(http.ResponseWriter, *http.Request) error) (*http.Response, string) {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Accept-Encoding", accepted)
		request = request.WithContext(context.WithValue(request.Context(), operationMetadataContextKey{}, metadata))
		recorder := httptest.NewRecorder()
		if err := write(recorder, request); err != nil {
			t.Fatal(err)
		}
		return recorder.Result(), recorder.Body.String()
	}
	success := func(status int) func(http.ResponseWriter, *http.Request) error {
		return func(w http.ResponseWriter, r *http.Request) error { return WriteSuccess(w, r, status, data) }
	}
	declared, undeclared := OperationMetadata{OperationID: "fx.coded", GzipSuccess: true}, OperationMetadata{OperationID: "fx.plain"}
	_, plain := answer(undeclared, "", success(http.StatusOK))

	for range 3 { // a writer from the pool starts a form of its own
		response, body := answer(declared, "gzip, deflate, br, zstd", success(http.StatusOK))
		if response.StatusCode != http.StatusOK || response.Header.Get("Content-Encoding") != "gzip" || response.Header.Get("Vary") != "Accept-Encoding" || response.Header.Get("Content-Type") != "application/json" {
			t.Fatalf("declared, gzip preferred: status %d, header %v", response.StatusCode, response.Header)
		}
		if gunzip(t, body) != plain || 2*len(body) > len(plain) {
			t.Fatalf("declared, gzip preferred: %d bytes do not hold the answer of %d", len(body), len(plain))
		}
	}
	for _, accepted := range []string{"", "gzip;q=0", "br"} {
		response, body := answer(declared, accepted, success(http.StatusOK))
		if response.Header.Get("Content-Encoding") != "" || response.Header.Get("Vary") != "Accept-Encoding" || body != plain {
			t.Fatalf("declared, Accept-Encoding %q: header %v, %d body bytes", accepted, response.Header, len(body))
		}
	}
	for name, write := range map[string]func(http.ResponseWriter, *http.Request) error{
		"another status": success(http.StatusCreated),
		"an error": func(w http.ResponseWriter, r *http.Request) error {
			return WriteError(w, r, http.StatusConflict, "fixture_conflict", "conflict", nil)
		},
	} {
		if response, _ := answer(declared, "gzip", write); response.Header.Get("Content-Encoding") != "" {
			t.Errorf("declared, %s: Content-Encoding %q", name, response.Header.Get("Content-Encoding"))
		}
	}
	if response, body := answer(undeclared, "gzip", success(http.StatusOK)); response.Header.Get("Content-Encoding") != "" || response.Header.Get("Vary") != "" || body != plain {
		t.Errorf("undeclared, gzip preferred: header %v, %d body bytes", response.Header, len(body))
	}

	// A payload that does not encode leaves no complete form behind.
	request := httptest.NewRequest(http.MethodGet, "/", nil)
	request.Header.Set("Accept-Encoding", "gzip")
	request = request.WithContext(context.WithValue(request.Context(), operationMetadataContextKey{}, declared))
	recorder := httptest.NewRecorder()
	if err := WriteSuccess(recorder, request, http.StatusOK, make(chan int)); err == nil {
		t.Fatal("a payload that JSON cannot hold was written")
	}
	if form, err := gzip.NewReader(recorder.Body); err == nil {
		if _, err := io.ReadAll(form); err == nil {
			t.Error("a payload that failed to encode was sent as a complete form")
		}
	}

	// Binding an operation carries its declaration to the writer, and these are
	// all that declare it: two of Network Flow, and none of Core.
	var coded []string
	for _, operation := range PublicRouteOperations() {
		operation.Security = nil // who asks does not decide the coding
		request := httptest.NewRequest(http.MethodGet, "/", nil)
		request.Header.Set("Accept-Encoding", "gzip")
		recorder := httptest.NewRecorder()
		withOperationMetadata(operation, func(w http.ResponseWriter, r *http.Request) {
			if err := WriteSuccess(w, r, http.StatusOK, data); err != nil {
				t.Errorf("%s: %v", operation.OperationID, err)
			}
		})(recorder, request)
		if recorder.Header().Get("Content-Encoding") != "" {
			coded = append(coded, operation.OperationID)
		}
	}
	slices.Sort(coded)
	if want := []string{"nf.graph_views.result", "nf.graphs.query"}; !slices.Equal(coded, want) {
		t.Errorf("operations with a coded answer: %q, want %q", coded, want)
	}
}

// Core 04 AC-713: a static file with a gzip form is answered with that form
// when the request prefers it, under the weak entity tag of the file's row,
// and with the file itself otherwise. Both answers tell a cache what they
// depend on.
func TestRegisterAssets_AnswersGzipFormWhenPreferred(t *testing.T) {
	t.Parallel()

	const script, license, face = "assets/app-3f9a1c.js", "assets/fonts/LICENSE", "assets/fonts/face.woff2"
	build := fixtureBuild{
		script:  numberedLines(65536),
		license: strings.Repeat("Fixture license text.\n", 400), // its type is read from its first bytes
		face:    "wOF2 a font file that gzip does not shorten",
	}
	mux := http.NewServeMux()
	if err := registerAssets(mux, build); err != nil {
		t.Fatalf("register assets: %v", err)
	}
	serve := func(method, target string, headers ...string) (*http.Response, string) {
		t.Helper()
		request := httptest.NewRequest(method, target, nil)
		for i := 0; i+1 < len(headers); i += 2 {
			request.Header.Set(headers[i], headers[i+1])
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
	// require compares the answer's fields; an empty value means no field.
	require := func(label string, response *http.Response, status int, want map[string]string) {
		t.Helper()
		if response.StatusCode != status {
			t.Fatalf("%s: status %d, want %d", label, response.StatusCode, status)
		}
		for name, value := range want {
			got := response.Header.Values(name)
			if (value == "" && len(got) != 0) || (value != "" && (len(got) != 1 || got[0] != value)) {
				t.Fatalf("%s: %s = %q, want %q", label, name, got, value)
			}
		}
	}

	for _, logicalPath := range []string{script, license} {
		content, target := build[logicalPath], "/"+logicalPath
		strong := `"sha256:` + fixtureDigest(logicalPath) + `"`
		weak := "W/" + strong
		form := gzipForm(content)
		plain, _ := serve(http.MethodGet, target)
		contentType := plain.Header.Get("Content-Type")
		if contentType == "" || strings.Contains(contentType, "gzip") {
			t.Fatalf("%s: Content-Type %q", target, contentType)
		}
		for _, method := range []string{http.MethodGet, http.MethodHead} {
			label := method + " " + target
			response, body := serve(method, target, "Accept-Encoding", "gzip, deflate, br, zstd")
			require(label+", gzip", response, http.StatusOK, map[string]string{
				"Content-Encoding": "gzip", "Vary": "Accept-Encoding", "ETag": weak, "Cache-Control": "no-cache",
				"Content-Type": contentType, "Content-Length": strconv.Itoa(len(form)), "Last-Modified": "",
			})
			if method == http.MethodGet && gunzip(t, body) != content || method == http.MethodHead && body != "" {
				t.Fatalf("%s: the gzip form does not hold the file", label)
			}

			for _, kept := range []string{strong, weak} {
				response, body := serve(method, target, "Accept-Encoding", "gzip", "If-None-Match", kept)
				require(label+", gzip, kept "+kept, response, http.StatusNotModified, map[string]string{
					"ETag": weak, "Vary": "Accept-Encoding", "Cache-Control": "no-cache", "Content-Encoding": "", "Content-Length": "", "Last-Modified": "",
				})
				if body != "" {
					t.Fatalf("%s: a 304 with %d body bytes", label, len(body))
				}
			}
			// A strong comparison never matches a weak tag. The refusal has no
			// body, so it must not announce one.
			refused, body := serve(method, target, "Accept-Encoding", "gzip", "If-Match", weak)
			require(label+", gzip, If-Match", refused, http.StatusPreconditionFailed, map[string]string{"Content-Encoding": "", "Content-Length": ""})
			if body != "" {
				t.Fatalf("%s: a 412 with %d body bytes", label, len(body))
			}

			for _, accepted := range []string{"", "gzip;q=0", "gzip;q=0.5, identity", "br", "gzip;q=high"} {
				response, body := serve(method, target, "Accept-Encoding", accepted)
				require(label+", not gzip: "+accepted, response, http.StatusOK, map[string]string{
					"Content-Encoding": "", "Vary": "Accept-Encoding", "ETag": strong, "Cache-Control": "no-cache",
					"Content-Type": contentType, "Content-Length": strconv.Itoa(len(content)),
				})
				if method == http.MethodGet && body != content {
					t.Fatalf("%s, Accept-Encoding %q: %d body bytes, want the file", label, accepted, len(body))
				}
			}
		}
		response, body := serve(http.MethodGet, target, "Accept-Encoding", "gzip", "Range", "bytes=8000-8099")
		require("a range of "+target, response, http.StatusPartialContent, map[string]string{
			"Content-Encoding": "", "Vary": "Accept-Encoding", "ETag": strong, "Content-Range": "bytes 8000-8099/" + strconv.Itoa(len(content)),
		})
		if body != content[8000:8100] {
			t.Fatalf("a range of %s: %d body bytes, want the file's part", target, len(body))
		}
	}

	response, body := serve(http.MethodGet, "/"+face, "Accept-Encoding", "gzip")
	require("a file without a gzip form", response, http.StatusOK, map[string]string{
		"Content-Encoding": "", "Vary": "", "ETag": `"sha256:` + fixtureDigest(face) + `"`, "Content-Length": strconv.Itoa(len(build[face])),
	})
	if body != build[face] {
		t.Fatalf("a file without a gzip form: %d body bytes", len(body))
	}
	response, _ = serve(http.MethodGet, "/assets/missing.js", "Accept-Encoding", "gzip")
	require("an address without a file", response, http.StatusNotFound, map[string]string{"Content-Encoding": ""})
}
