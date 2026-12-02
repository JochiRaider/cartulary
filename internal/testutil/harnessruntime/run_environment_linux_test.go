//go:build linux

package harnessruntime

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/harnessschema"
	"github.com/JochiRaider/cartulary/internal/testutil/schemaids/harnessrunenvironment"
)

func TestRuntimeRunEnvironment(t *testing.T) {
	root := t.TempDir()
	results := filepath.Join(root, "results")
	archives := filepath.Join(root, ".cartulary/release-artifacts/packages")
	for _, directory := range []string{filepath.Join(results, "run"), filepath.Join(results, "bare"), archives} {
		if err := os.MkdirAll(directory, 0700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(archives, "archive.tar"), []byte("bytes"), 0600); err != nil {
		t.Fatal(err)
	}
	publish := func(t *testing.T, run, goTemp string) map[string]any {
		t.Helper()
		e := startRunEnvironment(context.Background(), root, results, goTemp)
		// The engine answers in the background; the test waits for it.
		e.docker <- <-e.docker
		e.publish(filepath.Join(results, run))
		data, err := os.ReadFile(filepath.Join(results, run, runEnvironmentFile))
		if err != nil {
			t.Fatal(err)
		}
		value, err := harnessschema.Decode(data)
		if err != nil || harnessschema.Validate(harnessrunenvironment.ID, value) != nil {
			t.Fatalf("the record does not validate: %s", data)
		}
		var document map[string]any
		if err := json.Unmarshal(data, &document); err != nil {
			t.Fatal(err)
		}
		return document
	}
	prior := dockerSocket
	t.Cleanup(func() { dockerSocket = prior })

	t.Run("an engine's version, driver and object counts are recorded", func(t *testing.T) {
		// A socket's path is bounded at 108 bytes, and a test's temporary
		// directory under the harness is longer: the socket is named
		// relative to it.
		t.Chdir(t.TempDir())
		dockerSocket = "engine.sock"
		listener, err := net.Listen("unix", dockerSocket)
		if err != nil {
			t.Fatal(err)
		}
		answers := map[string]string{
			"/version":     `{"Version":"29.9.3"}`,
			"/info":        `{"Driver":"overlayfs","Images":3}`,
			"/images/json": `[{"RepoTags":["cartulary/local:sha256-a"]},{"RepoTags":["cartulary-postgres-seed:x","other:y"]},{"RepoTags":null}]`,
			"/volumes":     `{"Volumes":[{},{}]}`,
			"/system/df":   `{"BuildCache":[{},{},{}]}`,
		}
		server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			answer, ok := answers[r.URL.Path]
			if !ok {
				http.NotFound(w, r)
				return
			}
			_, _ = w.Write([]byte(answer))
		})}
		go func() { _ = server.Serve(listener) }()
		t.Cleanup(func() { _ = server.Close() })
		got := publish(t, "run", goTempMemoryParent+"/cartulary-go-tmp-1/work")
		docker, _ := got["docker"].(map[string]any)
		want := map[string]any{"server_version": "29.9.3", "storage_driver": "overlayfs", "images": float64(3), "application_images": float64(1), "seed_images": float64(1), "volumes": float64(2), "build_cache_entries": float64(3)}
		for name, value := range want {
			if docker[name] != value {
				t.Fatalf("docker %s = %v, want %v (%v)", name, docker[name], value, docker)
			}
		}
		stores, temporary := got["stores"].(map[string]any), got["go_temporary"].(map[string]any)
		if stores["package_archives"] != float64(1) || stores["package_archive_bytes"] != float64(5) || stores["retained_runs"] != float64(2) || temporary["base"] != "memory" {
			t.Fatal(stores, temporary)
		}
		if got["kernel_release"] == "" {
			t.Fatal("no kernel release", got)
		}
	})
	t.Run("an absent engine is recorded as absent", func(t *testing.T) {
		t.Chdir(t.TempDir())
		dockerSocket = "absent.sock"
		got := publish(t, "bare", "")
		if docker, present := got["docker"]; !present || docker != nil || got["go_temporary"].(map[string]any)["base"] != "none" {
			t.Fatal(got)
		}
	})
}
