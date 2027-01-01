package serverprocess

import (
	"bytes"
	"compress/gzip"
	"io"
	"net/http"
	"regexp"
	"strings"
	"testing"
	"time"
)

var processEmbeddedAssetPathPattern = regexp.MustCompile(`(?:src|href)="(/assets/[^"]+)"`)

func TestServerEmbeddedFrontendAssets_ProcessSmoke(t *testing.T) {
	t.Parallel()

	server := startServerProcess(t, "authentication-e-1-09")
	client := *server.Client
	client.Timeout = 2 * time.Second

	rootResp, err := client.Get(server.BaseURL + "/")
	if err != nil {
		t.Fatalf("request root: %v", err)
	}
	defer rootResp.Body.Close()

	if rootResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected root status: got %d want %d", rootResp.StatusCode, http.StatusOK)
	}
	if contentType := rootResp.Header.Get("Content-Type"); !strings.Contains(contentType, "text/html") {
		t.Fatalf("unexpected root content type: %q", contentType)
	}

	rootBody, err := io.ReadAll(rootResp.Body)
	if err != nil {
		t.Fatalf("read root body: %v", err)
	}
	if !strings.Contains(string(rootBody), `<div id="root"></div>`) {
		t.Fatalf("expected embedded app shell in root response, got %q", string(rootBody))
	}

	if !strings.Contains(string(rootBody), `id="cartulary-client-extension-support-registry"`) || !strings.Contains(string(rootBody), `"client_build_id":"cartulary.web.standard.sha256:`) {
		t.Fatal("final build support is absent from bootstrap")
	}
	for _, private := range []string{"/index.html", "/_contracts/extension-registry-integrity.json", "/assets/generated/client-extension-support-registry.json", "/assets/_contracts/client-bootstrap-template.json"} {
		response, err := client.Get(server.BaseURL + private)
		if err != nil {
			t.Fatal(err)
		}
		response.Body.Close()
		if response.StatusCode != http.StatusNotFound {
			t.Fatalf("private package entry is served at %s: %d", private, response.StatusCode)
		}
	}
	assetMatch := processEmbeddedAssetPathPattern.FindStringSubmatch(string(rootBody))
	if len(assetMatch) < 2 {
		t.Fatalf("expected embedded asset reference in root response, got %q", string(rootBody))
	}

	assetResp, err := client.Get(server.BaseURL + assetMatch[1])
	if err != nil {
		t.Fatalf("request embedded asset %s: %v", assetMatch[1], err)
	}
	defer assetResp.Body.Close()

	if assetResp.StatusCode != http.StatusOK {
		t.Fatalf("unexpected asset status for %s: got %d want %d", assetMatch[1], assetResp.StatusCode, http.StatusOK)
	}

	assetBody, err := io.ReadAll(assetResp.Body)
	if err != nil {
		t.Fatalf("read embedded asset body: %v", err)
	}
	if len(assetBody) == 0 {
		t.Fatalf("expected non-empty embedded asset body for %s", assetMatch[1])
	}

	// The build's entry script arrives in the gzip form its packaging made when
	// the request accepts it, and as itself when it does not (Core 01
	// REQ-01-726). Naming the field keeps the client from decoding by itself.
	script := regexp.MustCompile(`src="(/assets/[^"]+\.js)"`).FindStringSubmatch(string(rootBody))
	if len(script) < 2 {
		t.Fatal("the root names no script")
	}
	bodies := map[string][]byte{}
	for _, accepted := range []string{"gzip", "identity"} {
		request, err := http.NewRequestWithContext(t.Context(), http.MethodGet, server.BaseURL+script[1], nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("Accept-Encoding", accepted)
		response, err := client.Do(request)
		if err != nil {
			t.Fatalf("request %s as %s: %v", script[1], accepted, err)
		}
		body, err := io.ReadAll(response.Body)
		_ = response.Body.Close()
		if err != nil || response.StatusCode != http.StatusOK || response.ContentLength != int64(len(body)) {
			t.Fatalf("%s as %s: status %d, length %d of %d: %v", script[1], accepted, response.StatusCode, len(body), response.ContentLength, err)
		}
		if coded := response.Header.Get("Content-Encoding") == "gzip"; coded != (accepted == "gzip") || response.Header.Get("Vary") != "Accept-Encoding" {
			t.Fatalf("%s as %s: Content-Encoding %q, Vary %q", script[1], accepted, response.Header.Get("Content-Encoding"), response.Header.Get("Vary"))
		}
		bodies[accepted] = body
	}
	member, err := gzip.NewReader(bytes.NewReader(bodies["gzip"]))
	if err != nil {
		t.Fatalf("read the script's gzip form: %v", err)
	}
	if decoded, err := io.ReadAll(member); err != nil || !bytes.Equal(decoded, bodies["identity"]) || len(bodies["gzip"]) >= len(decoded) {
		t.Fatalf("the script's gzip form of %d bytes decodes to %d, want the file's %d: %v", len(bodies["gzip"]), len(decoded), len(bodies["identity"]), err)
	}
}
