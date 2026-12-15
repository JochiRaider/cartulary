package incidentportabilityassembly_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/app/incidentportabilityassembly"
	"github.com/JochiRaider/cartulary/internal/modules/incidentbundles"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

func TestIncidentBundleRootStorageEnforcesReferencesAndLifecycle_Unit(t *testing.T) {
	temporaryRoot := filepath.Join(t.TempDir(), "temporary")
	exportRoot := filepath.Join(t.TempDir(), "exports")
	for _, root := range []string{temporaryRoot, exportRoot} {
		if err := os.Mkdir(root, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	storage, err := incidentportabilityassembly.NewRootStorage(temporaryRoot, exportRoot)
	if err != nil {
		t.Fatalf("NewRootStorage: %v", err)
	}
	t.Cleanup(storage.Close)

	staged, err := storage.Stage(context.Background(), strings.NewReader("staged bundle"), 1024)
	if err != nil {
		t.Fatalf("Stage: %v", err)
	}
	if filepath.IsAbs(staged.String()) || strings.Contains(staged.String(), temporaryRoot) {
		t.Fatalf("Stage returned host path %q", staged.String())
	}
	stagedPath := filepath.Join(temporaryRoot, filepath.FromSlash(staged.String()))
	assertPrivateRegularFile(t, stagedPath, []byte("staged bundle"))
	source, size, err := storage.OpenStaged(context.Background(), staged.BundleStagingRef, 1024)
	if err != nil {
		t.Fatalf("ReadStaged: %v", err)
	}
	data, err := io.ReadAll(io.NewSectionReader(source, 0, size))
	_ = source.Close()
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != "staged bundle" {
		t.Fatalf("ReadStaged = %q", data)
	}
	if err := storage.RemoveStaged(context.Background(), staged.BundleStagingRef); err != nil {
		t.Fatalf("RemoveStaged: %v", err)
	}
	if err := storage.RemoveStaged(context.Background(), staged.BundleStagingRef); err != nil {
		t.Fatalf("RemoveStaged idempotent retry: %v", err)
	}

	bundleID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	published, err := storage.Publish(context.Background(), bundleID, 1024, writeTestArchive("published bundle"))
	if err != nil {
		t.Fatalf("Publish: %v", err)
	}
	if filepath.IsAbs(published.String()) || strings.Contains(published.String(), exportRoot) {
		t.Fatalf("Publish returned host path %q", published.String())
	}
	publishedPath := filepath.Join(exportRoot, filepath.FromSlash(published.String()))
	assertPrivateRegularFile(t, publishedPath, []byte("published bundle"))
	if _, err := storage.Publish(context.Background(), bundleID, 1024, writeTestArchive("replacement")); !errors.Is(err, os.ErrExist) {
		t.Fatalf("duplicate Publish error = %v; want exclusive destination failure", err)
	}
	assertPrivateRegularFile(t, publishedPath, []byte("published bundle"))
	t.Run("recovery preserves confined published bytes", func(t *testing.T) {
		source, err := incidentportabilityassembly.NewRecoveryStorage(exportRoot)
		if err != nil {
			t.Fatal(err)
		}
		defer source.Close()
		targetRoot := t.TempDir()
		target, err := incidentportabilityassembly.NewRecoveryStorage(targetRoot)
		if err != nil {
			t.Fatal(err)
		}
		defer target.Close()
		ctx := context.Background()
		if err := target.RequireEmpty(ctx); err != nil {
			t.Fatal(err)
		}
		info, err := source.StatRecoveryObject(ctx, published.String())
		if err != nil || info.PlaintextBytes != int64(len("published bundle")) {
			t.Fatal(info, err)
		}
		hash := sha256.Sum256([]byte("published bundle"))
		digest := hex.EncodeToString(hash[:])
		for _, invalid := range []string{"../escape", "/outside", "evidence/blobs/test", "incident-bundles/not-a-uuid.zip"} {
			if target.RestoreMember(ctx, invalid, digest, info.PlaintextBytes, strings.NewReader("published bundle")) == nil {
				t.Fatal("unsafe reference admitted", invalid)
			}
		}
		if target.RestoreMember(ctx, published.String(), strings.Repeat("0", 64), info.PlaintextBytes, strings.NewReader("published bundle")) == nil {
			t.Fatal("corrupt bytes admitted")
		}
		if err := target.RequireEmpty(ctx); err != nil {
			t.Fatal("failed restore left partial bytes", err)
		}
		reader, err := source.OpenRecoveryObject(ctx, published.String())
		if err != nil {
			t.Fatal(err)
		}
		err = target.RestoreMember(ctx, published.String(), digest, info.PlaintextBytes, reader)
		reader.Close()
		if err != nil {
			t.Fatal(err)
		}
		if target.RequireEmpty(ctx) == nil {
			t.Fatal("populated root admitted as empty")
		}
		restored, err := target.OpenRecoveryObject(ctx, published.String())
		if err != nil {
			t.Fatal(err)
		}
		body, err := io.ReadAll(restored)
		restored.Close()
		if err != nil || string(body) != "published bundle" {
			t.Fatal("restore changed bytes", err)
		}
		if err := target.ResetVerificationTarget(ctx); err != nil {
			t.Fatal(err)
		}
		if err := target.RequireEmpty(ctx); err != nil {
			t.Fatal(err)
		}
		assertPrivateRegularFile(t, publishedPath, []byte("published bundle"))
	})
	t.Run("references are bound to their bundle and namespaces are visited", func(t *testing.T) {
		ctx := context.Background()
		fresh, err := incidentportabilityassembly.NewRootStorage(t.TempDir(), t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer fresh.Close()
		if err := fresh.VisitStaged(ctx, func(incidentbundles.StoredStaging) error { return errors.New("visited") }); err != nil {
			t.Fatal("namespace never created is not empty", err)
		}
		if err := fresh.VisitPublished(ctx, func(incidentbundles.StoredBundle) error { return errors.New("visited") }); err != nil {
			t.Fatal("namespace never created is not empty", err)
		}
		content := incidentbundles.ArchiveContent{ByteSize: int64(len("published bundle")), SHA256: sha256Hex("published bundle")}
		if reader, err := storage.OpenPublished(ctx, uuid.MustParse("33333333-3333-4333-8333-333333333333"), published.BundleStorageRef, content); err == nil {
			reader.Close()
			t.Fatal("a reference opened under another bundle")
		}
		reader, err := storage.OpenPublished(ctx, bundleID, published.BundleStorageRef, content)
		if err != nil {
			t.Fatal("bound reference did not open", err)
		}
		reader.Close()
		wrote := false
		if _, err := storage.Publish(ctx, uuid.Nil, 1024, func(w io.Writer) error { wrote = true; return writeTestArchive("no bundle")(w) }); err == nil || wrote {
			t.Fatal("published without a bundle", wrote, err)
		}
		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, _, err := storage.OpenStaged(canceled, staged.BundleStagingRef, 1024); !errors.Is(err, context.Canceled) {
			t.Fatal("canceled staged open", err)
		}
		if err := storage.RemovePublished(canceled, published.BundleStorageRef); !errors.Is(err, context.Canceled) {
			t.Fatal("canceled removal", err)
		}
		assertPrivateRegularFile(t, publishedPath, []byte("published bundle"))

		upload, err := storage.Stage(ctx, strings.NewReader("upload"), 1024)
		if err != nil {
			t.Fatal(err)
		}
		const unfinished = ".cartulary-tmp-0123456789abcdef0123456789abcdef"
		for _, path := range []string{
			filepath.Join(temporaryRoot, "incident-bundles", "imports", unfinished),
			filepath.Join(exportRoot, "incident-bundles", unfinished),
		} {
			if err := os.WriteFile(path, []byte("partial"), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		var stagedSeen []incidentbundles.StoredStaging
		if err := storage.VisitStaged(ctx, func(object incidentbundles.StoredStaging) error {
			stagedSeen = append(stagedSeen, object)
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		slices.SortFunc(stagedSeen, func(a, b incidentbundles.StoredStaging) int { return strings.Compare(a.Ref.String(), b.Ref.String()) })
		if len(stagedSeen) != 2 || !stagedSeen[0].Unfinished || stagedSeen[1].Unfinished || stagedSeen[1].Ref != upload.BundleStagingRef {
			t.Fatalf("staged namespace = %+v", stagedSeen)
		}
		var publishedSeen []incidentbundles.StoredBundle
		if err := storage.VisitPublished(ctx, func(object incidentbundles.StoredBundle) error {
			publishedSeen = append(publishedSeen, object)
			return storage.RemovePublished(ctx, object.Ref)
		}); err != nil {
			t.Fatal(err)
		}
		slices.SortFunc(publishedSeen, func(a, b incidentbundles.StoredBundle) int { return strings.Compare(a.Ref.String(), b.Ref.String()) })
		if len(publishedSeen) != 2 || !publishedSeen[0].Unfinished || publishedSeen[0].BundleID != uuid.Nil ||
			publishedSeen[1].Unfinished || publishedSeen[1].BundleID != bundleID || publishedSeen[1].Ref != published.BundleStorageRef {
			t.Fatalf("published namespace = %+v", publishedSeen)
		}
		if entries, err := os.ReadDir(filepath.Join(exportRoot, "incident-bundles")); err != nil || len(entries) != 0 {
			t.Fatal("visitor removals left objects", entries, err)
		}
		// A removed archive opens as absent, which the content read reports
		// as a bundle that is not found.
		if reader, err := storage.OpenPublished(ctx, bundleID, published.BundleStorageRef, content); !errors.Is(err, fs.ErrNotExist) {
			if reader != nil {
				reader.Close()
			}
			t.Fatal("removed archive did not open as absent", err)
		}
		// A foreign entry is skipped, not visited, and named after the walk has
		// reported every object the storage wrote.
		second, err := storage.Publish(ctx, uuid.New(), 1024, func(destination io.Writer) error {
			_, err := destination.Write([]byte("second"))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		for _, foreign := range []string{"notes.txt", "nested"} {
			path := filepath.Join(exportRoot, "incident-bundles", foreign)
			if foreign == "nested" {
				err = os.Mkdir(path, 0o700)
			} else {
				err = os.WriteFile(path, []byte("foreign"), 0o600)
			}
			if err != nil {
				t.Fatal(err)
			}
		}
		var visited []incidentbundles.BundleStorageRef
		err = storage.VisitPublished(ctx, func(object incidentbundles.StoredBundle) error {
			visited = append(visited, object.Ref)
			return nil
		})
		var unexpected *incidentbundles.UnexpectedStoredObjectsError
		if !errors.As(err, &unexpected) {
			t.Fatalf("visit with foreign entries = %v, want an UnexpectedStoredObjectsError", err)
		}
		slices.Sort(unexpected.Keys)
		if want := []string{"incident-bundles/nested", "incident-bundles/notes.txt"}; !slices.Equal(unexpected.Keys, want) {
			t.Fatalf("unexpected entries = %v, want %v", unexpected.Keys, want)
		}
		if len(visited) != 1 || visited[0] != second.BundleStorageRef {
			t.Fatalf("visited %v, want only the stored bundle %s", visited, second.BundleStorageRef)
		}
	})
}

func sha256Hex(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func TestIncidentBundleRootStorageFailsClosedOnCancellationSymlinkAndRootReplacement_Unit(t *testing.T) {
	t.Run("cancellation leaves no partial publication", func(t *testing.T) {
		temporaryRoot := filepath.Join(t.TempDir(), "temporary")
		exportRoot := filepath.Join(t.TempDir(), "exports")
		for _, root := range []string{temporaryRoot, exportRoot} {
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		storage, err := incidentportabilityassembly.NewRootStorage(temporaryRoot, exportRoot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(storage.Close)
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := storage.Stage(ctx, strings.NewReader("must not publish"), 1024); !errors.Is(err, context.Canceled) {
			t.Fatal("canceled Stage did not end with its cancellation", err)
		}
		entries, err := os.ReadDir(filepath.Join(temporaryRoot, "incident-bundles", "imports"))
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("canceled Stage retained files: %#v", entries)
		}
	})

	t.Run("symlinked component", func(t *testing.T) {
		temporaryRoot := filepath.Join(t.TempDir(), "temporary")
		exportRoot := filepath.Join(t.TempDir(), "exports")
		outside := t.TempDir()
		for _, root := range []string{temporaryRoot, exportRoot} {
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		if err := os.Mkdir(filepath.Join(temporaryRoot, "incident-bundles"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(temporaryRoot, "incident-bundles", "imports")); err != nil {
			t.Fatal(err)
		}
		storage, err := incidentportabilityassembly.NewRootStorage(temporaryRoot, exportRoot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(storage.Close)
		if _, err := storage.Stage(context.Background(), strings.NewReader("escape"), 1024); err == nil {
			t.Fatal("Stage followed a symlinked component")
		} else if strings.Contains(err.Error(), temporaryRoot) || strings.Contains(err.Error(), outside) {
			t.Fatalf("Stage error disclosed host root: %v", err)
		}
		entries, err := os.ReadDir(outside)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("symlink escape wrote outside root: %#v", entries)
		}
	})

	t.Run("root replacement", func(t *testing.T) {
		base := t.TempDir()
		temporaryRoot := filepath.Join(base, "temporary")
		originalRoot := filepath.Join(base, "temporary-original")
		exportRoot := filepath.Join(base, "exports")
		for _, root := range []string{temporaryRoot, exportRoot} {
			if err := os.Mkdir(root, 0o700); err != nil {
				t.Fatal(err)
			}
		}
		storage, err := incidentportabilityassembly.NewRootStorage(temporaryRoot, exportRoot)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(storage.Close)
		if err := os.Rename(temporaryRoot, originalRoot); err != nil {
			t.Fatal(err)
		}
		if err := os.Mkdir(temporaryRoot, 0o700); err != nil {
			t.Fatal(err)
		}
		if _, err := storage.Stage(context.Background(), strings.NewReader("replacement"), 1024); !errors.Is(err, rootedfs.ErrRootIdentityChanged) {
			t.Fatalf("Stage after root replacement error = %v; want ErrRootIdentityChanged", err)
		}
		entries, err := os.ReadDir(temporaryRoot)
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 0 {
			t.Fatalf("root replacement received writes: %#v", entries)
		}
	})
}

func assertPrivateRegularFile(t testing.TB, path string, want []byte) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if !info.Mode().IsRegular() || info.Mode().Perm() != 0o600 {
		t.Fatalf("%s mode = %v; want private regular file", path, info.Mode())
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(want) {
		t.Fatalf("%s bytes = %q want %q", path, data, want)
	}
}

func writeTestArchive(value string) func(io.Writer) error {
	return func(destination io.Writer) error { _, err := io.WriteString(destination, value); return err }
}
