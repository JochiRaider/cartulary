package incidentbundles_test

// Servers and storage: isolated server startup and the storage roots a test
// inspects.

import (
	"context"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/app/extensionassembly"
	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/app/server"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/platform/extensionstore"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/testutil/appserver"
	"github.com/JochiRaider/cartulary/internal/testutil/appsupport"
)

func startIsolatedIncidentBundleServer(t testing.TB, runtime *appsupport.Runtime, prefix string) *appsupport.ServerHarness {
	t.Helper()
	return startIsolatedIncidentBundleServerWithEnv(t, runtime, prefix, nil)
}

func startIsolatedIncidentBundleServerWithEnv(t testing.TB, runtime *appsupport.Runtime, prefix string, extraEnv map[string]string) *appsupport.ServerHarness {
	return startIsolatedIncidentBundleServerConfigured(t, runtime, prefix, extraEnv, nil)
}

func startIsolatedIncidentBundleServerConfigured(t testing.TB, runtime *appsupport.Runtime, prefix string, extraEnv map[string]string, configure func(*server.Options)) *appsupport.ServerHarness {
	t.Helper()
	return runtime.StartServer(t, appsupport.ServerOptions{
		ConfigureRuntime: configure,
		Prefix:           prefix,
		Env:              extraEnv,
		TestRouteMode:    appserver.TestRouteModeDisabled,
	})
}

func exportedBundleTestPath(t testing.TB, server *appserver.Server, rawReference string) string {
	t.Helper()
	reference, err := incidentbundles.ParseBundleStorageRef(rawReference)
	if err != nil {
		t.Fatalf("database export storage reference %q is invalid: %v", rawReference, err)
	}
	if filepath.IsAbs(rawReference) || strings.Contains(rawReference, server.Config.Roots.ExportOutputs.Path) {
		t.Fatalf("database export storage reference disclosed a host root: %q", rawReference)
	}
	return filepath.Join(server.Config.Roots.ExportOutputs.Path, filepath.FromSlash(reference.String()))
}

func stagedBundleTestPath(t testing.TB, server *appserver.Server, rawReference string) string {
	t.Helper()
	reference, err := incidentbundles.ParseBundleStagingRef(rawReference)
	if err != nil {
		t.Fatalf("database staging reference %q is invalid: %v", rawReference, err)
	}
	if filepath.IsAbs(rawReference) || strings.Contains(rawReference, server.Config.Roots.TemporaryWork.Path) {
		t.Fatalf("database staging reference disclosed a host root: %q", rawReference)
	}
	return filepath.Join(server.Config.Roots.TemporaryWork.Path, filepath.FromSlash(reference.String()))
}

// Abandonment is the failure transaction's cleanup decision. Physical deletion
// belongs to the staged-object janitor, which we drain explicitly before
// comparing the isolated object store; no application object is deleted here.
func reclaimAbandonedBundleMembers(t testing.TB, harness *appsupport.ServerHarness) {
	t.Helper()
	physical, err := extensionstore.New(harness.Pool, nil)
	if err != nil {
		t.Fatal(err)
	}
	repository, err := extensionassembly.NewStagedObjectRepository(physical)
	if err != nil {
		t.Fatal(err)
	}
	objectBytes, err := extensionassembly.NewStagedObjectBytes(harness.ObjectStore)
	if err != nil {
		t.Fatal(err)
	}
	janitor, err := stagedobjects.NewJanitor(stagedobjects.JanitorOptions{
		Repository: repository, Bytes: objectBytes,
		BatchLimit: 100, OperationTimeout: 30 * time.Second,
		FatalSink: func(err error) { t.Errorf("staged-object cleanup invariant: %v", err) },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := janitor.Sweep(t.Context()); err != nil {
		t.Fatal(err)
	}
}

func objectKeysWithPrefix(t testing.TB, store objectstore.Store, prefix string) []string {
	t.Helper()
	objects, err := store.ListObjects(context.Background(), prefix)
	if err != nil {
		t.Fatalf("list object store prefix %s: %v", prefix, err)
	}
	keys := make([]string, 0, len(objects))
	for _, object := range objects {
		keys = append(keys, object.Key)
	}
	slices.Sort(keys)
	return keys
}

func assertNoIncidentBundleStaging(t testing.TB, server *appserver.Server) {
	t.Helper()
	// The production storage walks its own staged namespace, so the check
	// follows that namespace wherever it is kept, and a foreign entry in it
	// fails the walk.
	storage, err := incidentportabilityassembly.NewRootStorage(server.Config.Roots.TemporaryWork.Path, server.Config.Roots.ExportOutputs.Path)
	if err != nil {
		t.Fatalf("open incident bundle storage: %v", err)
	}
	defer storage.Close()
	deadline := time.Now().Add(30 * time.Second)
	for {
		var staged []string
		err := storage.VisitStaged(t.Context(), func(entry incidentbundles.StoredStaging) error {
			staged = append(staged, entry.Ref.String())
			return nil
		})
		if err == nil && len(staged) == 0 {
			return
		}
		if err != nil {
			t.Fatalf("walk staged incident bundles: %v", err)
		}
		if !time.Now().Before(deadline) {
			t.Fatalf("incident bundle input cleanup incomplete: %v", staged)
		}
		select {
		case <-t.Context().Done():
			t.Fatal(t.Context().Err())
		case <-time.After(10 * time.Millisecond):
		}
	}
}
