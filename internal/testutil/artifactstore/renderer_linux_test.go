//go:build linux

package artifactstore

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

// TH-HARNESS-AC-228: the producer keeps each pinned system package under its
// digest. It requests nothing for an archive it holds, downloads a missing
// one, replaces an altered one, and keeps nothing whose bytes are not the
// pinned ones.
func TestSystemPackagesAreAcquiredByDigest(t *testing.T) {
	downloadRetryDelay = 0
	content := []byte("a pinned package archive")
	sum := sha256.Sum256(content)
	digest := hex.EncodeToString(sum[:])
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.URL.Path != "/20261202T000000Z/pool/main/f/fixture/fixture_1.0-1_amd64.deb" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(content)
	}))
	defer server.Close()
	pin := func(archivePath, sha string) SystemPackages {
		return SystemPackages{Archive: server.URL, Snapshot: "20261202T000000Z",
			Packages: []SystemPackage{{Package: "fixture", Path: archivePath, SHA256: sha}}}
	}
	good := pin("pool/main/f/fixture/fixture_1.0-1_amd64.deb", digest)
	directory := filepath.Join(t.TempDir(), "archives")
	archive := filepath.Join(directory, "fixture_1.0-1_amd64.deb")

	if err := good.acquire(directory); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(archive); err != nil || string(got) != string(content) || requests.Load() != 1 {
		t.Fatalf("a missing archive: %q, %v, %d requests", got, err, requests.Load())
	}
	if err := good.acquire(directory); err != nil || requests.Load() != 1 {
		t.Fatalf("an archive that is held was requested again: %v, %d requests", err, requests.Load())
	}
	if err := os.WriteFile(archive, []byte("altered"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := good.acquire(directory); err != nil || requests.Load() != 2 {
		t.Fatalf("an altered archive: %v, %d requests", err, requests.Load())
	}
	if got, _ := os.ReadFile(archive); string(got) != string(content) {
		t.Fatalf("an altered archive was kept: %q", got)
	}

	other := filepath.Join(t.TempDir(), "archives")
	err := pin("pool/main/f/fixture/fixture_1.0-1_amd64.deb", strings.Repeat("0", 64)).acquire(other)
	if err == nil || !strings.Contains(err.Error(), "system package fixture") || !strings.Contains(err.Error(), "was not kept") {
		t.Fatalf("bytes of another digest: %v", err)
	}
	if entries, _ := os.ReadDir(other); len(entries) != 0 {
		t.Fatalf("bytes of another digest left %d entries", len(entries))
	}
	for _, invalid := range []string{"../fixture_1.0-1_amd64.deb", "/pool/fixture_1.0-1_amd64.deb", "pool/main/f/fixture/fixture.tar", "pool//fixture_1.0-1_amd64.deb", "pool/main/.hidden.deb"} {
		if err := pin(invalid, digest).acquire(other); err == nil || !strings.Contains(err.Error(), "invalid archive path") {
			t.Fatalf("archive path %q: %v", invalid, err)
		}
	}
	if err := (SystemPackages{}).acquire(other); err == nil {
		t.Fatal("an empty pin was accepted")
	}
}
