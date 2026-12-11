package recoveryassembly

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	pathpkg "path"
	"sort"
	"strings"
	"syscall"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

type FilesystemStorage struct {
	root *rootedfs.Root
	// spool, when set, holds plaintext read spools instead of root. Backup
	// storage spools under roots.temporary_work, never on the backup volume;
	// a transfer directory spools within its own root.
	spool *rootedfs.Root
}

type storedArtifactWriter struct {
	writer io.Writer
	size   int64
	// failed records that the destination refused a write.
	failed bool
}

func (writer *storedArtifactWriter) Write(body []byte) (int, error) {
	written, err := writer.writer.Write(body)
	writer.size += int64(written)
	if err != nil {
		writer.failed = true
	}
	return written, err
}

func NewFilesystemStorage(rootPath string) (*FilesystemStorage, error) {
	if strings.TrimSpace(rootPath) == "" {
		return nil, errors.New("open backup storage: root path is required")
	}
	root, err := rootedfs.OpenOrCreate(rootPath)
	if err != nil {
		return nil, fmt.Errorf("open backup storage capability: %w", err)
	}
	return &FilesystemStorage{root: root}, nil
}

// ResolveBackupSettings resolves a managed_service roots.backup_storage binding
// from its CARTULARY_S3_<REF>_* variables, and returns zero settings for
// filesystem_root. Only Recovery operator commands call it, so the server
// never reads these variables. When objects, the resolved
// roots.object_storage, is also a managed service, the backup endpoint and
// bucket pair and the access key ID must each differ from its own (Core 04
// REQ-04-108). It accesses no storage. A nil env reads the process
// environment.
func ResolveBackupSettings(binding recovery.RootBinding, objects objectstore.Settings, env map[string]string) (objectstore.Settings, error) {
	if binding.BindingKind != "managed_service" {
		return objectstore.Settings{}, nil
	}
	settings, err := objectstore.ResolveSettings(objectstore.Binding{BindingKind: "managed_service", ServiceRef: binding.ServiceRef}, env)
	if err != nil {
		return objectstore.Settings{}, fmt.Errorf("resolve backup storage binding: %w", err)
	}
	if objects.BindingKind == "managed_service" {
		if sameEndpoint(settings.Endpoint, objects.Endpoint) && settings.Bucket == objects.Bucket {
			return objectstore.Settings{}, errors.New("resolve backup storage binding: the backup bucket must differ from the object-storage bucket")
		}
		if settings.AccessKey == objects.AccessKey {
			return objectstore.Settings{}, errors.New("resolve backup storage binding: the backup access key ID must differ from the object-storage access key ID")
		}
	}
	return settings, nil
}

func sameEndpoint(left, right string) bool {
	return strings.EqualFold(strings.TrimRight(strings.TrimSpace(left), "/"), strings.TrimRight(strings.TrimSpace(right), "/"))
}

// NewBackupStorage opens roots.backup_storage with envelope encryption. For
// managed_service, service holds the settings ResolveBackupSettings resolved;
// filesystem_root ignores it. Plaintext read spools and private staging go to
// temporaryWork, the deployment's roots.temporary_work.
func NewBackupStorage(ctx context.Context, binding recovery.RootBinding, service objectstore.Settings, temporaryWork string, env map[string]string) (recovery.BackupStorage, error) {
	var raw interface {
		recovery.BackupStorage
		Close() error
	}
	switch binding.BindingKind {
	case "filesystem_root":
		filesystem, err := NewFilesystemStorage(binding.Path)
		if err != nil {
			return nil, err
		}
		if filesystem.spool, err = rootedfs.Open(temporaryWork); err != nil {
			_ = filesystem.Close()
			return nil, fmt.Errorf("open backup read spool: %w", err)
		}
		raw = filesystem
	case "managed_service":
		managed, err := openManagedStorage(ctx, service, temporaryWork)
		if err != nil {
			return nil, err
		}
		raw = managed
	default:
		return nil, errors.New("open backup storage: binding_kind must be configured")
	}
	encrypted, err := recovery.NewEncryptedBackupStorageFromEnv(raw, env)
	if err != nil {
		_ = raw.Close()
		return nil, err
	}
	return encrypted, nil
}

func (storage *FilesystemStorage) WriteArtifact(ctx context.Context, key string, body []byte, contentType string) (recovery.BackupArtifactProof, error) {
	if storage == nil || storage.root == nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write backup artifact: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return recovery.BackupArtifactProof{}, err
	}
	reference, err := rootedfs.ParseReference(key)
	if err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write backup artifact: invalid logical reference: %w", err)
	}
	if len(body) == 0 {
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: artifact body is empty", recovery.ErrInvalidBackupArtifact)
	}
	if err := makeParent(storage.root, reference); err != nil {
		return recovery.BackupArtifactProof{}, err
	}
	if err := storage.root.CreateExclusive(ctx, reference, func(writer io.Writer) error {
		_, writeErr := writer.Write(body)
		return writeErr
	}); err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write backup artifact: %w", err)
	}
	written, metadata, err := storage.root.ReadRegular(reference, int64(len(body)))
	if err != nil {
		_ = storage.root.RemoveRegular(reference)
		return recovery.BackupArtifactProof{}, fmt.Errorf("verify backup artifact: %w", err)
	}
	if len(written) != len(body) || metadata.Size != int64(len(body)) {
		_ = storage.root.RemoveRegular(reference)
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: artifact size mismatch", recovery.ErrInvalidBackupArtifact)
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	digest := sha256.Sum256(body)
	return recovery.BackupArtifactProof{
		Key:         reference.String(),
		SHA256:      hex.EncodeToString(digest[:]),
		SizeBytes:   metadata.Size,
		ContentType: contentType,
	}, nil
}

func (storage *FilesystemStorage) ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	if storage == nil || storage.root == nil {
		return nil, fmt.Errorf("read backup artifact: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reference, err := rootedfs.ParseReference(key)
	if err != nil {
		return nil, fmt.Errorf("read backup artifact: invalid logical reference: %w", err)
	}
	body, _, err := storage.root.ReadRegular(reference, maxBytes)
	if err != nil {
		return nil, fmt.Errorf("read backup artifact: %w", err)
	}
	return body, nil
}

func (storage *FilesystemStorage) WriteStoredArtifact(
	ctx context.Context,
	key string,
	contentType string,
	write func(io.Writer) error,
) (recovery.BackupArtifactProof, error) {
	if storage == nil || storage.root == nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write stored backup artifact: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return recovery.BackupArtifactProof{}, err
	}
	if write == nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf(
			"%w: stored artifact writer is required",
			recovery.ErrInvalidBackupArtifact,
		)
	}
	reference, err := rootedfs.ParseReference(key)
	if err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf(
			"write stored backup artifact: invalid logical reference: %w",
			err,
		)
	}
	if err := makeParent(storage.root, reference); err != nil {
		return recovery.BackupArtifactProof{}, err
	}
	hasher := sha256.New()
	var size int64
	if err := storage.root.CreateExclusive(ctx, reference, func(destination io.Writer) error {
		counted := &storedArtifactWriter{writer: io.MultiWriter(destination, hasher)}
		if err := write(counted); err != nil {
			return err
		}
		if counted.size <= 0 {
			return fmt.Errorf("%w: stored artifact is empty", recovery.ErrInvalidBackupArtifact)
		}
		size = counted.size
		return nil
	}); err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write stored backup artifact: %w", err)
	}
	if strings.TrimSpace(contentType) == "" {
		contentType = "application/octet-stream"
	}
	return recovery.BackupArtifactProof{
		Key:         reference.String(),
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
		SizeBytes:   size,
		ContentType: contentType,
	}, nil
}

func (storage *FilesystemStorage) OpenStoredArtifact(
	ctx context.Context,
	key string,
) (io.ReadCloser, int64, error) {
	if storage == nil || storage.root == nil {
		return nil, 0, fmt.Errorf("open stored backup artifact: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	reference, err := rootedfs.ParseReference(key)
	if err != nil {
		return nil, 0, fmt.Errorf("open stored backup artifact: invalid logical reference: %w", err)
	}
	reader, metadata, err := storage.root.OpenRegular(reference)
	if err != nil {
		return nil, 0, fmt.Errorf("open stored backup artifact: %w", err)
	}
	if metadata.Size <= 0 {
		_ = reader.Close()
		return nil, 0, fmt.Errorf("%w: stored artifact is empty", recovery.ErrInvalidBackupArtifact)
	}
	return reader, metadata.Size, nil
}

func (storage *FilesystemStorage) StageArtifact(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error) {
	if storage == nil || storage.root == nil {
		return nil, fmt.Errorf("stage backup artifact: storage is unavailable")
	}
	if storage.spool != nil {
		return storage.spool.Stage(ctx, maxBytes, write)
	}
	return storage.root.Stage(ctx, maxBytes, write)
}

// ListArtifactChildren lists the entries of one directory under the root. It
// follows no link: a link or other non-regular entry fails the listing.
func (storage *FilesystemStorage) ListArtifactChildren(ctx context.Context, parent string) ([]string, error) {
	if storage == nil || storage.root == nil {
		return nil, fmt.Errorf("list backup artifacts: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	reference, err := rootedfs.ParseReference(parent)
	if err != nil {
		return nil, fmt.Errorf("list backup artifacts: invalid logical reference: %w", err)
	}
	entries, err := storage.directoryEntries(ctx, reference)
	if err != nil {
		return nil, fmt.Errorf("list backup artifacts: %w", err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, pathpkg.Base(entry.Reference.String()))
	}
	sort.Strings(names)
	return names, nil
}

// DeleteArtifactTree removes parent when it is a regular file. When it is a
// directory, it removes the regular files under it, then each emptied
// directory, parent included. It follows no link: a link or other
// non-regular entry stops the deletion before that entry.
func (storage *FilesystemStorage) DeleteArtifactTree(ctx context.Context, parent string) error {
	if storage == nil || storage.root == nil {
		return fmt.Errorf("delete backup artifacts: storage is unavailable")
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	reference, err := rootedfs.ParseReference(parent)
	if err != nil {
		return fmt.Errorf("delete backup artifacts: invalid logical reference: %w", err)
	}
	if err := storage.deleteEntry(ctx, reference); err != nil {
		return fmt.Errorf("delete backup artifacts: %w", err)
	}
	return nil
}

// deleteEntry removes the entry at reference: a directory tree, or a regular
// file alone when reference is not a directory. RemoveRegular refuses a link
// or any other non-regular entry, as the tree walk does.
func (storage *FilesystemStorage) deleteEntry(ctx context.Context, reference rootedfs.Reference) error {
	err := storage.deleteTree(ctx, reference)
	if errors.Is(err, syscall.ENOTDIR) {
		return storage.root.RemoveRegular(reference)
	}
	return err
}

func (storage *FilesystemStorage) deleteTree(ctx context.Context, reference rootedfs.Reference) error {
	entries, err := storage.directoryEntries(ctx, reference)
	if err != nil || entries == nil {
		return err
	}
	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return err
		}
		if entry.Directory {
			err = storage.deleteTree(ctx, entry.Reference)
		} else {
			err = storage.root.RemoveRegular(entry.Reference)
		}
		if err != nil {
			return err
		}
	}
	return storage.root.RemoveEmptyDir(reference)
}

// directoryEntries reads a whole directory before any caller mutates it. A
// missing directory returns nil entries; an existing empty one returns an
// empty, non-nil slice.
func (storage *FilesystemStorage) directoryEntries(ctx context.Context, reference rootedfs.Reference) ([]rootedfs.DirectoryEntry, error) {
	entries := []rootedfs.DirectoryEntry{}
	err := storage.root.VisitDirectory(ctx, reference, func(entry rootedfs.DirectoryEntry) error {
		entries = append(entries, entry)
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) && len(entries) == 0 {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return entries, nil
}

func (storage *FilesystemStorage) Close() error {
	if storage == nil || storage.root == nil {
		return nil
	}
	err := storage.root.Close()
	if storage.spool != nil {
		err = errors.Join(err, storage.spool.Close())
	}
	storage.root, storage.spool = nil, nil
	return err
}

func makeParent(root *rootedfs.Root, reference rootedfs.Reference) error {
	parent := pathpkg.Dir(reference.String())
	if parent == "." {
		return nil
	}
	parentReference, err := rootedfs.ParseReference(parent)
	if err != nil {
		return fmt.Errorf("resolve backup artifact parent: %w", err)
	}
	if err := root.MakePrivateDir(parentReference); err != nil {
		return fmt.Errorf("create backup artifact parent: %w", err)
	}
	return nil
}
