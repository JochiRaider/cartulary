package recoveryassembly

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"golang.org/x/sys/unix"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

func TestRecoveryFilesystemStorageContainment_Unit(t *testing.T) {
	t.Run("plaintext spools and operation staging stay unnamed in temporary work", func(t *testing.T) {
		ctx := context.Background()
		backupRoot := filepath.Join(t.TempDir(), "backups")
		temporaryWork := filepath.Join(t.TempDir(), "work")
		if err := os.Mkdir(temporaryWork, 0o700); err != nil {
			t.Fatal(err)
		}
		storage, err := NewBackupStorage(ctx, recovery.RootBinding{BindingKind: "filesystem_root", Path: backupRoot}, objectstore.Settings{}, temporaryWork, map[string]string{
			recovery.RecoveryMasterKeyEnv: recoveryEvidenceTestKey,
		})
		if err != nil {
			t.Fatalf("NewBackupStorage: %v", err)
		}
		defer recovery.CloseBackupStorage(storage)
		proof, err := storage.WriteArtifact(ctx, "backup_sets/x/proof.json", []byte(`{"proof":true}`), "application/json")
		if err != nil {
			t.Fatalf("write encrypted artifact: %v", err)
		}
		if body, err := storage.ReadArtifact(ctx, proof.Key, proof.SizeBytes); err != nil || string(body) != `{"proof":true}` {
			t.Fatalf("read through the temporary-work spool = %q, %v", body, err)
		}
		// The verified plaintext is spooled in temporary work, never beside the
		// ciphertext. The spool is an unlinked file that stays open while it is
		// copied out, so its directory shows among the process's open files.
		streaming, err := recovery.RequireStreamingBackupStorage(storage)
		if err != nil {
			t.Fatal(err)
		}
		streamProof, err := streaming.WriteArtifactStream(ctx, recovery.BackupArtifactStreamWriteRequest{
			LogicalRef:  "backup_sets/x/stream.json",
			EnvelopeRef: "backup_sets/x/stream.json.envelope.json",
			ContentType: "application/json",
			Plaintext:   strings.NewReader(`{"stream":true}`),
		})
		if err != nil {
			t.Fatalf("write encrypted stream: %v", err)
		}
		spool := &openSpoolRecorder{directories: []string{temporaryWork, backupRoot}}
		if err := streaming.ReadArtifactStream(ctx, streamProof, spool); err != nil {
			t.Fatalf("read encrypted stream: %v", err)
		}
		if spool.body.String() != `{"stream":true}` || spool.open[temporaryWork] == 0 || spool.open[backupRoot] != 0 {
			t.Fatalf("plaintext spools by directory %v while reading %q", spool.open, spool.body.String())
		}

		// Operation staging is unnamed: while a staged file is open and after it
		// closes, temporary work holds no entry that could outlive the process.
		work, err := OpenTemporaryWork(temporaryWork)
		if err != nil {
			t.Fatalf("OpenTemporaryWork: %v", err)
		}
		staged, err := work.Stage(ctx, 6, func(w io.Writer) error {
			_, err := w.Write([]byte("staged"))
			return err
		})
		if err != nil {
			t.Fatalf("stage: %v", err)
		}
		requireNoEntries := func(when string) {
			t.Helper()
			if entries, err := os.ReadDir(temporaryWork); err != nil || len(entries) != 0 {
				t.Fatalf("temporary work %s holds %v, %v", when, entries, err)
			}
		}
		requireNoEntries("while a file is staged")
		if _, err := work.Stage(ctx, 5, func(w io.Writer) error {
			_, err := w.Write([]byte("staged"))
			return err
		}); err == nil {
			t.Fatal("stage beyond its bound succeeded")
		}
		if err := work.Close(); err != nil {
			t.Fatalf("close temporary work: %v", err)
		}
		body := make([]byte, 6)
		if _, err := staged.ReadAt(body, 0); err != nil || string(body) != "staged" {
			t.Fatalf("staged file after its root closed = %q, %v", body, err)
		}
		if err := staged.Close(); err != nil {
			t.Fatalf("close staged file: %v", err)
		}
		requireNoEntries("after staging")
		for _, bad := range []string{"work", temporaryWork + "/", filepath.Join(temporaryWork, "missing")} {
			if work, err := OpenTemporaryWork(bad); err == nil {
				_ = work.Close()
				t.Fatalf("temporary work opened for %q", bad)
			}
		}
	})
	t.Run("publishes private exclusive root-free artifacts and bounded reads", func(t *testing.T) {
		rootPath := filepath.Join(t.TempDir(), "backups")
		storage, err := NewFilesystemStorage(rootPath)
		if err != nil {
			t.Fatalf("NewFilesystemStorage: %v", err)
		}
		defer storage.Close()
		proof, err := storage.WriteArtifact(
			context.Background(),
			"backup_sets/00000000-0000-0000-0000-000000000001/proof.json",
			[]byte(`{"proof":true}`),
			"application/json",
		)
		if err != nil {
			t.Fatalf("WriteArtifact: %v", err)
		}
		if filepath.IsAbs(proof.Key) || strings.Contains(proof.Key, rootPath) {
			t.Fatalf("artifact proof disclosed host root: %#v", proof)
		}
		if _, err := storage.WriteArtifact(context.Background(), proof.Key, []byte("replacement"), "text/plain"); err == nil {
			t.Fatal("duplicate recovery artifact publication succeeded")
		}
		body, err := storage.ReadArtifact(context.Background(), proof.Key, proof.SizeBytes)
		if err != nil || string(body) != `{"proof":true}` {
			t.Fatalf("ReadArtifact = %q, %v", body, err)
		}
		if _, err := storage.ReadArtifact(context.Background(), proof.Key, proof.SizeBytes-1); err == nil {
			t.Fatal("undersized recovery read bound succeeded")
		}
		requireMode(t, filepath.Join(rootPath, filepath.FromSlash(proof.Key)), 0o600)
		requireMode(t, filepath.Dir(filepath.Join(rootPath, filepath.FromSlash(proof.Key))), 0o700)
	})

	t.Run("rejects hostile references symlinks hard links and special objects", func(t *testing.T) {
		rootPath := filepath.Join(t.TempDir(), "backups")
		storage, err := NewFilesystemStorage(rootPath)
		if err != nil {
			t.Fatalf("NewFilesystemStorage: %v", err)
		}
		defer storage.Close()
		for _, key := range []string{"../escape", "/absolute", `bad\path`, "bad//path", "bad/./path", "cafe\u0301/path", "bad/\x00path"} {
			if _, err := storage.WriteArtifact(context.Background(), key, []byte("unsafe"), "text/plain"); err == nil {
				t.Fatalf("hostile recovery key %q was accepted", key)
			}
		}
		if err := os.Mkdir(filepath.Join(rootPath, "linked-parent-target"), 0o700); err != nil {
			t.Fatalf("create target directory: %v", err)
		}
		if err := os.Symlink(filepath.Join(rootPath, "linked-parent-target"), filepath.Join(rootPath, "linked")); err != nil {
			t.Fatalf("create parent symlink: %v", err)
		}
		if _, err := storage.WriteArtifact(context.Background(), "linked/escape", []byte("unsafe"), "text/plain"); err == nil {
			t.Fatal("recovery write through a parent symlink succeeded")
		}
		proof, err := storage.WriteArtifact(context.Background(), "safe/proof", []byte("safe"), "text/plain")
		if err != nil {
			t.Fatalf("write safe fixture: %v", err)
		}
		path := filepath.Join(rootPath, filepath.FromSlash(proof.Key))
		hardLink := filepath.Join(rootPath, "safe", "hard-link")
		if err := os.Link(path, hardLink); err != nil {
			t.Fatalf("create hard link: %v", err)
		}
		if _, err := storage.ReadArtifact(context.Background(), proof.Key, proof.SizeBytes); err == nil {
			t.Fatal("hard-linked recovery artifact read succeeded")
		}
		if err := os.Remove(hardLink); err != nil {
			t.Fatalf("remove hard-link fixture: %v", err)
		}
		fifo := filepath.Join(rootPath, "safe", "fifo")
		if err := unix.Mkfifo(fifo, 0o600); err != nil {
			t.Fatalf("create FIFO: %v", err)
		}
		if _, err := storage.ReadArtifact(context.Background(), "safe/fifo", 1024); err == nil {
			t.Fatal("FIFO recovery artifact read succeeded")
		}
	})

	t.Run("cancellation and root replacement leave no partial publication or disclosure", func(t *testing.T) {
		rootPath := filepath.Join(t.TempDir(), "backups")
		storage, err := NewFilesystemStorage(rootPath)
		if err != nil {
			t.Fatalf("NewFilesystemStorage: %v", err)
		}
		defer storage.Close()
		canceled, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := storage.WriteArtifact(canceled, "canceled/proof", []byte("partial"), "text/plain"); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled recovery write error = %v", err)
		}
		if _, err := os.Stat(filepath.Join(rootPath, "canceled", "proof")); !os.IsNotExist(err) {
			t.Fatalf("canceled recovery write left partial output: %v", err)
		}
		moved := rootPath + "-original"
		if err := os.Rename(rootPath, moved); err != nil {
			t.Fatalf("move recovery root: %v", err)
		}
		if err := os.Mkdir(rootPath, 0o700); err != nil {
			t.Fatalf("create replacement recovery root: %v", err)
		}
		_, err = storage.WriteArtifact(context.Background(), "replacement/proof", []byte("unsafe"), "text/plain")
		if !errors.Is(err, rootedfs.ErrRootIdentityChanged) {
			t.Fatalf("root replacement error = %v", err)
		}
		if strings.Contains(err.Error(), rootPath) {
			t.Fatalf("root replacement error disclosed host root: %v", err)
		}
		if _, err := os.Stat(filepath.Join(rootPath, "replacement", "proof")); !os.IsNotExist(err) {
			t.Fatalf("replacement root contains a published artifact: %v", err)
		}
	})

	t.Run("lists and deletes artifact trees inside the root without following links", func(t *testing.T) {
		ctx := context.Background()
		rootPath := filepath.Join(t.TempDir(), "backups")
		storage, err := NewFilesystemStorage(rootPath)
		if err != nil {
			t.Fatalf("NewFilesystemStorage: %v", err)
		}
		defer storage.Close()
		for _, key := range []string{
			"backup_sets/b/postgres/table.ndjson.envelope.json",
			"backup_sets/b/integrity.json",
			"backup_sets/a/proof.json",
			"backup_sets/c",
			"backup_sets/d/keep.json",
			"backup_sets/f/keep.json",
		} {
			if _, err := storage.WriteArtifact(ctx, key, []byte("artifact"), "application/json"); err != nil {
				t.Fatalf("write %s: %v", key, err)
			}
		}
		requireChildren := func(parent string, want ...string) {
			t.Helper()
			got, err := storage.ListArtifactChildren(ctx, parent)
			if err != nil || !slices.Equal(got, want) {
				t.Fatalf("children of %s = %v, %v; want %v", parent, got, err, want)
			}
		}
		requireChildren("backup_sets", "a", "b", "c", "d", "f")
		requireChildren("backup_sets/b", "integrity.json", "postgres")
		requireChildren("absent")
		requireChildren("backup_sets/absent")
		for _, parent := range []string{"", "/backup_sets", "../backup_sets", "backup_sets/../a", "backup_sets/"} {
			if _, err := storage.ListArtifactChildren(ctx, parent); err == nil {
				t.Fatalf("listing accepted %q", parent)
			}
			if err := storage.DeleteArtifactTree(ctx, parent); err == nil {
				t.Fatalf("deletion accepted %q", parent)
			}
		}

		if err := storage.DeleteArtifactTree(ctx, "backup_sets/b"); err != nil {
			t.Fatalf("delete tree: %v", err)
		}
		if _, err := os.Lstat(filepath.Join(rootPath, "backup_sets", "b")); !os.IsNotExist(err) {
			t.Fatalf("deleted tree remains: %v", err)
		}
		requireChildren("backup_sets", "a", "c", "d", "f")
		if err := storage.DeleteArtifactTree(ctx, "backup_sets/b"); err != nil {
			t.Fatalf("deleting an absent tree: %v", err)
		}
		// A key that names one artifact is the tree of that artifact alone.
		if err := storage.DeleteArtifactTree(ctx, "backup_sets/c"); err != nil {
			t.Fatalf("delete one artifact: %v", err)
		}
		requireChildren("backup_sets", "a", "d", "f")

		outside := t.TempDir()
		outsideFile := filepath.Join(outside, "keep.json")
		if err := os.WriteFile(outsideFile, []byte("outside"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(rootPath, "backup_sets", "d", "link")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(rootPath, "backup_sets", "e")); err != nil {
			t.Fatal(err)
		}
		if err := os.Link(outsideFile, filepath.Join(rootPath, "backup_sets", "f", "hardlink.json")); err != nil {
			t.Fatal(err)
		}
		for _, parent := range []string{"backup_sets/d", "backup_sets/e", "backup_sets/f"} {
			if _, err := storage.ListArtifactChildren(ctx, parent); err == nil {
				t.Fatalf("listing %s followed or admitted a link", parent)
			}
			if err := storage.DeleteArtifactTree(ctx, parent); err == nil {
				t.Fatalf("deletion of %s followed or admitted a link", parent)
			}
		}
		for _, path := range []string{
			outsideFile,
			filepath.Join(rootPath, "backup_sets", "d", "keep.json"),
			filepath.Join(rootPath, "backup_sets", "f", "keep.json"),
		} {
			if _, err := os.Lstat(path); err != nil {
				t.Fatalf("refused deletion removed %s: %v", filepath.Base(path), err)
			}
		}

		canceled, cancel := context.WithCancel(ctx)
		cancel()
		if _, err := storage.ListArtifactChildren(canceled, "backup_sets"); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled listing error = %v", err)
		}
		if err := storage.DeleteArtifactTree(canceled, "backup_sets/a"); !errors.Is(err, context.Canceled) {
			t.Fatalf("canceled deletion error = %v", err)
		}
		requireChildren("backup_sets/a", "proof.json")
	})

	t.Run("encrypted storage exposes only its backend's inventory", func(t *testing.T) {
		ctx := context.Background()
		storage, err := NewBackupStorage(ctx, recovery.RootBinding{BindingKind: "filesystem_root", Path: filepath.Join(t.TempDir(), "backups")}, objectstore.Settings{}, t.TempDir(), map[string]string{
			recovery.RecoveryMasterKeyEnv: recoveryEvidenceTestKey,
		})
		if err != nil {
			t.Fatalf("NewBackupStorage: %v", err)
		}
		defer recovery.CloseBackupStorage(storage)
		if _, err := storage.WriteArtifact(ctx, "backup_sets/x/proof.json", []byte(`{"proof":true}`), "application/json"); err != nil {
			t.Fatalf("write encrypted artifact: %v", err)
		}
		inventory, err := recovery.RequireBackupArtifactInventory(storage)
		if err != nil {
			t.Fatalf("encrypted filesystem inventory: %v", err)
		}
		if children, err := inventory.ListArtifactChildren(ctx, "backup_sets/x"); err != nil || !slices.Equal(children, []string{"proof.json"}) {
			t.Fatalf("encrypted inventory children = %v, %v", children, err)
		}

		raw, err := NewFilesystemStorage(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		defer raw.Close()
		key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
		if err != nil {
			t.Fatal(err)
		}
		withoutInventory, err := recovery.NewEncryptedBackupStorage(inventorylessBackend{raw}, key)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := recovery.RequireBackupArtifactInventory(withoutInventory); !errors.Is(err, recovery.ErrBackupArtifactInventory) {
			t.Fatalf("inventoryless backend error = %v", err)
		}
	})

	t.Run("managed service never creates a filesystem fallback", func(t *testing.T) {
		rootPath := filepath.Join(t.TempDir(), "must-not-exist")
		binding := recovery.RootBinding{BindingKind: "managed_service", Path: rootPath, ServiceRef: "backup-vault"}
		if _, err := NewBackupStorage(t.Context(), binding, objectstore.Settings{}, t.TempDir(), nil); err == nil {
			t.Fatal("an unresolved managed-service backup binding opened")
		}
		if _, err := os.Stat(rootPath); !os.IsNotExist(err) {
			t.Fatalf("managed-service binding created a filesystem fallback: %v", err)
		}
	})

	t.Run("managed binding resolves its own variables and stays apart from object storage", func(t *testing.T) {
		backup := recovery.RootBinding{BindingKind: "managed_service", ServiceRef: "backup-vault"}
		objects := objectstore.Settings{BindingKind: "managed_service", Endpoint: "s3.example.test:8333", AccessKey: "object-key", Bucket: "objects", Secure: true}
		env := func(endpoint, accessKey, bucket string) map[string]string {
			keys, err := objectstore.EnvKeysForServiceRef(backup.ServiceRef)
			if err != nil {
				t.Fatal(err)
			}
			return map[string]string{keys.Endpoint: endpoint, keys.AccessKey: accessKey, keys.SecretKey: "backup-secret", keys.Bucket: bucket}
		}
		if settings, err := ResolveBackupSettings(recovery.RootBinding{BindingKind: "filesystem_root", Path: "/backups"}, objects, map[string]string{}); err != nil || settings != (objectstore.Settings{}) {
			t.Fatalf("filesystem binding resolved %#v, %v", settings, err)
		}
		if _, err := ResolveBackupSettings(backup, objects, map[string]string{}); err == nil || !strings.Contains(err.Error(), "CARTULARY_S3_BACKUP_VAULT_ENDPOINT") {
			t.Fatalf("missing backup variables error = %v", err)
		}
		settings, err := ResolveBackupSettings(backup, objects, env("s3.example.test:8333", "backup-key", "backups"))
		if err != nil || settings.BindingKind != "managed_service" || settings.Bucket != "backups" || settings.AccessKey != "backup-key" {
			t.Fatalf("separate backup binding resolved %#v, %v", settings, err)
		}
		if _, err := ResolveBackupSettings(backup, objects, env("other.example.test:8333", "backup-key", "objects")); err != nil {
			t.Fatalf("same bucket name on another endpoint: %v", err)
		}
		for name, variables := range map[string]map[string]string{
			"same endpoint and bucket": env("S3.EXAMPLE.test:8333/", "backup-key", "objects"),
			"same access key ID":       env("s3.example.test:8333", "object-key", "backups"),
		} {
			if _, err := ResolveBackupSettings(backup, objects, variables); err == nil {
				t.Fatalf("%s: backup binding resolved", name)
			}
		}
		filesystemObjects := objectstore.Settings{BindingKind: "filesystem_root", RootPath: "/objects"}
		if _, err := ResolveBackupSettings(backup, filesystemObjects, env("s3.example.test:8333", "object-key", "objects")); err != nil {
			t.Fatalf("filesystem object storage constrains the backup binding: %v", err)
		}
	})

	t.Run("managed storage publishes whole objects and spools in temporary work", func(t *testing.T) {
		ctx := t.Context()
		objects := &memoryObjects{objects: map[string][]byte{}}
		spoolPath := filepath.Join(t.TempDir(), "work")
		if err := os.Mkdir(spoolPath, 0o700); err != nil {
			t.Fatal(err)
		}
		spool, err := rootedfs.Open(spoolPath)
		if err != nil {
			t.Fatal(err)
		}
		raw := &ManagedStorage{objects: objects, spool: spool}
		key, err := recovery.ParseRecoveryEncryptionKey(recoveryEvidenceTestKey)
		if err != nil {
			t.Fatal(err)
		}
		storage, err := recovery.NewEncryptedBackupStorage(raw, key)
		if err != nil {
			t.Fatal(err)
		}
		defer recovery.CloseBackupStorage(storage)

		proof, err := storage.WriteArtifact(ctx, "backup_sets/b/proof.json", []byte(`{"incident":"zq-incident-marker"}`), "application/json")
		if err != nil {
			t.Fatalf("write encrypted artifact: %v", err)
		}
		stored := objects.snapshot()
		if len(stored) != 1 {
			t.Fatalf("one artifact stored %d objects", len(stored))
		}
		var envelopeKey string
		for key, body := range stored {
			envelopeKey = key
			if bytes.Contains(body, []byte("zq-incident-marker")) {
				t.Fatal("the stored envelope holds plaintext")
			}
		}
		if body, err := storage.ReadArtifact(ctx, proof.Key, proof.SizeBytes); err != nil || string(body) != `{"incident":"zq-incident-marker"}` {
			t.Fatalf("read encrypted artifact = %q, %v", body, err)
		}
		if _, err := raw.ReadArtifact(ctx, envelopeKey, 1); !errors.Is(err, recovery.ErrInvalidBackupArtifact) {
			t.Fatalf("read past its bound error = %v", err)
		}
		if _, err := raw.WriteArtifact(ctx, envelopeKey, []byte("again"), ""); !errors.Is(err, fs.ErrExist) {
			t.Fatalf("overwrite error = %v", err)
		}
		for _, hostile := range []string{"../escape", "/absolute", "backup_sets/../x", ""} {
			before := objects.callCount()
			if _, err := raw.WriteArtifact(ctx, hostile, []byte("x"), ""); err == nil {
				t.Fatalf("hostile key %q written", hostile)
			}
			if objects.callCount() != before {
				t.Fatalf("hostile key %q reached the object store", hostile)
			}
		}

		failure := errors.New("source stream failed")
		if _, err := raw.WriteStoredArtifact(ctx, "backup_sets/b/failed", "", func(writer io.Writer) error {
			_, _ = writer.Write([]byte("partial"))
			return failure
		}); !errors.Is(err, failure) {
			t.Fatalf("failed callback error = %v", err)
		}
		if _, err := raw.WriteStoredArtifact(ctx, "backup_sets/b/empty", "", func(io.Writer) error { return nil }); !errors.Is(err, recovery.ErrInvalidBackupArtifact) {
			t.Fatalf("empty artifact error = %v", err)
		}
		uploadFailure := errors.New("upload failed")
		objects.putFailure = uploadFailure
		if _, err := raw.WriteStoredArtifact(ctx, "backup_sets/b/interrupted", "", func(writer io.Writer) error {
			for range 64 {
				if _, err := writer.Write(bytes.Repeat([]byte{1}, 1024)); err != nil {
					return err
				}
			}
			return nil
		}); !errors.Is(err, uploadFailure) {
			t.Fatalf("interrupted upload error = %v", err)
		}
		objects.putFailure = nil
		if got := len(objects.snapshot()); got != 1 {
			t.Fatalf("failed writes published objects: %d stored", got)
		}
		streamed, err := raw.WriteStoredArtifact(ctx, "backup_sets/b/tables/t.ndjson", "", func(writer io.Writer) error {
			_, err := writer.Write([]byte("row\n"))
			return err
		})
		if err != nil || streamed.SizeBytes != 4 || streamed.ContentType != "application/octet-stream" {
			t.Fatalf("streamed proof = %#v, %v", streamed, err)
		}
		reader, size, err := raw.OpenStoredArtifact(ctx, streamed.Key)
		if err != nil || size != 4 {
			t.Fatalf("open stored artifact size=%d: %v", size, err)
		}
		_ = reader.Close()

		staged, err := raw.StageArtifact(ctx, 16, func(writer io.Writer) error {
			_, err := writer.Write([]byte("staged"))
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if body, err := io.ReadAll(staged); err != nil || string(body) != "staged" {
			t.Fatalf("staged body = %q, %v", body, err)
		}
		_ = staged.Close()

		for _, key := range []string{"backup_sets/a/one", "backup_sets/ab/two", "restore_verifications/r/result.json"} {
			if _, err := raw.WriteArtifact(ctx, key, []byte("x"), ""); err != nil {
				t.Fatal(err)
			}
		}
		inventory, err := recovery.RequireBackupArtifactInventory(storage)
		if err != nil {
			t.Fatal(err)
		}
		if names, err := inventory.ListArtifactChildren(ctx, "backup_sets"); err != nil || !slices.Equal(names, []string{"a", "ab", "b"}) {
			t.Fatalf("backup set children = %v, %v", names, err)
		}
		if names, err := inventory.ListArtifactChildren(ctx, "backup_sets/missing"); err != nil || len(names) != 0 {
			t.Fatalf("missing parent children = %v, %v", names, err)
		}
		if err := inventory.DeleteArtifactTree(ctx, "backup_sets/a"); err != nil {
			t.Fatal(err)
		}
		if err := inventory.DeleteArtifactTree(ctx, "backup_sets/missing"); err != nil {
			t.Fatalf("delete a missing tree: %v", err)
		}
		if names, err := inventory.ListArtifactChildren(ctx, "backup_sets"); err != nil || !slices.Equal(names, []string{"ab", "b"}) {
			t.Fatalf("children after deleting one tree = %v, %v", names, err)
		}
		// A key that names one object is the tree of that object alone.
		if err := inventory.DeleteArtifactTree(ctx, "backup_sets/ab/two"); err != nil {
			t.Fatal(err)
		}
		if names, err := inventory.ListArtifactChildren(ctx, "backup_sets"); err != nil || !slices.Equal(names, []string{"b"}) {
			t.Fatalf("children after deleting one object = %v, %v", names, err)
		}
		if _, ok := objects.snapshot()["restore_verifications/r/result.json"]; !ok {
			t.Fatal("tree deletion reached another prefix")
		}
	})
}

// memoryObjects is an in-memory object store with the adapter's publication
// rule: Put stores an object only after reading its whole input.
type memoryObjects struct {
	mu         sync.Mutex
	objects    map[string][]byte
	calls      int
	putFailure error
}

func (store *memoryObjects) Put(_ context.Context, request objectstore.PutObjectRequest) (objectstore.PutObjectResult, error) {
	store.count()
	if store.putFailure != nil {
		_, _ = request.Body.Read(make([]byte, 16))
		return objectstore.PutObjectResult{}, store.putFailure
	}
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return objectstore.PutObjectResult{}, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	store.objects[request.Key] = body
	return objectstore.PutObjectResult{SizeBytes: int64(len(body)), ContentType: request.ContentType}, nil
}

func (store *memoryObjects) Head(_ context.Context, request objectstore.HeadObjectRequest) (objectstore.ObjectInfo, error) {
	store.count()
	store.mu.Lock()
	defer store.mu.Unlock()
	body, ok := store.objects[request.Key]
	if !ok {
		return objectstore.ObjectInfo{}, &objectstore.AdapterError{Code: objectstore.ErrorCodeObjectNotFound}
	}
	return objectstore.ObjectInfo{Key: request.Key, Size: int64(len(body))}, nil
}

func (store *memoryObjects) Get(ctx context.Context, request objectstore.GetObjectRequest) (io.ReadCloser, objectstore.ObjectInfo, error) {
	info, err := store.Head(ctx, objectstore.HeadObjectRequest{Key: request.Key, Purpose: request.Purpose})
	if err != nil {
		return nil, objectstore.ObjectInfo{}, err
	}
	store.mu.Lock()
	defer store.mu.Unlock()
	return io.NopCloser(bytes.NewReader(slices.Clone(store.objects[request.Key]))), info, nil
}

func (store *memoryObjects) ListPrefix(_ context.Context, request objectstore.ListPrefixRequest) (objectstore.ListPrefixResult, error) {
	store.count()
	store.mu.Lock()
	defer store.mu.Unlock()
	result := objectstore.ListPrefixResult{}
	for key, body := range store.objects {
		if strings.HasPrefix(key, request.Prefix) {
			result.Objects = append(result.Objects, objectstore.ObjectInfo{Key: key, Size: int64(len(body))})
		}
	}
	slices.SortFunc(result.Objects, func(left, right objectstore.ObjectInfo) int { return strings.Compare(left.Key, right.Key) })
	return result, nil
}

func (store *memoryObjects) Delete(_ context.Context, request objectstore.DeleteObjectRequest) error {
	store.count()
	store.mu.Lock()
	defer store.mu.Unlock()
	delete(store.objects, request.Key)
	return nil
}

func (store *memoryObjects) Close() error { return nil }

func (store *memoryObjects) count() {
	store.mu.Lock()
	defer store.mu.Unlock()
	store.calls++
}

func (store *memoryObjects) callCount() int {
	store.mu.Lock()
	defer store.mu.Unlock()
	return store.calls
}

func (store *memoryObjects) snapshot() map[string][]byte {
	store.mu.Lock()
	defer store.mu.Unlock()
	return maps.Clone(store.objects)
}

// openSpoolRecorder collects a stream's plaintext. On its first write, while
// the reader's spool is still open, it counts this process's open unlinked
// temporary files in each of directories.
type openSpoolRecorder struct {
	directories []string
	open        map[string]int
	body        bytes.Buffer
}

func (recorder *openSpoolRecorder) Write(body []byte) (int, error) {
	if recorder.open == nil {
		recorder.open = map[string]int{}
		entries, err := os.ReadDir("/proc/self/fd")
		if err != nil {
			return 0, err
		}
		for _, entry := range entries {
			target, err := os.Readlink(filepath.Join("/proc/self/fd", entry.Name()))
			if err != nil || !strings.HasSuffix(target, " (deleted)") {
				continue
			}
			target = strings.TrimSuffix(target, " (deleted)")
			if !strings.HasPrefix(filepath.Base(target), "#") {
				continue
			}
			for _, directory := range recorder.directories {
				// Open-file links name the resolved path.
				if resolved, err := filepath.EvalSymlinks(directory); err == nil && filepath.Dir(target) == resolved {
					recorder.open[directory]++
				}
			}
		}
	}
	return recorder.body.Write(body)
}

// inventorylessBackend has only the raw streaming storage methods.
type inventorylessBackend struct {
	recovery.StoredStreamingBackupStorage
}

func requireMode(t testing.TB, path string, want os.FileMode) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatalf("stat %s: %v", filepath.Base(path), err)
	}
	if info.Mode().Perm() != want {
		t.Fatalf("%s mode = %o want %o", filepath.Base(path), info.Mode().Perm(), want)
	}
}
