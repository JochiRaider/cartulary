package httpapi

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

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
	if err := registerAssets(mux, fstest.MapFS{
		"assets/report-builder/diagram-frame.html":         {Data: []byte(frame)},
		"assets/report-builder/diagram-frame.headers.json": {Data: []byte(`{"Content-Security-Policy":"` + policy + `","X-Content-Type-Options":"` + options + `"}` + "\n")},
		"assets/app.js": {Data: []byte("console.log('fixture');")},
	}); err != nil {
		t.Fatalf("register assets: %v", err)
	}
	serve := func(method, target string) *http.Response {
		recorder := httptest.NewRecorder()
		mux.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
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
	refused := map[string]fstest.MapFS{
		"frame without headers": {frame: {Data: []byte("<!doctype html>")}},
		"headers without frame": {headers: {Data: []byte(`{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff"}`)}},
		"headers not JSON":      {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte("sandbox")}},
		"an unknown header":     {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte(`{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff","X-Frame-Options":"DENY"}`)}},
		"a missing header":      {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte(`{"Content-Security-Policy":"sandbox"}`)}},
		"an empty policy":       {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte(`{"Content-Security-Policy":"","X-Content-Type-Options":"nosniff"}`)}},
		"a line break":          {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte(`{"Content-Security-Policy":"sandbox\r\nX-Other: 1","X-Content-Type-Options":"nosniff"}`)}},
		"two objects":           {frame: {Data: []byte("<!doctype html>")}, headers: {Data: []byte(`{"Content-Security-Policy":"sandbox","X-Content-Type-Options":"nosniff"}{}`)}},
	}
	for name, files := range refused {
		if err := registerAssets(http.NewServeMux(), files); err == nil {
			t.Errorf("%s: the build was admitted", name)
		}
	}

	mux := http.NewServeMux()
	if err := registerAssets(mux, fstest.MapFS{"assets/app.js": {Data: []byte("console.log('fixture');")}}); err != nil {
		t.Fatalf("a build without the frame: %v", err)
	}
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/assets/report-builder/diagram-frame.html", nil))
	if recorder.Code != http.StatusNotFound {
		t.Fatalf("a build without the frame served it: status %d", recorder.Code)
	}
}
