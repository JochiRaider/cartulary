package recoveryassembly

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"sort"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

// managedObjects is the part of the S3 object-store adapter that managed
// backup storage uses.
type managedObjects interface {
	Put(ctx context.Context, request objectstore.PutObjectRequest) (objectstore.PutObjectResult, error)
	Head(ctx context.Context, request objectstore.HeadObjectRequest) (objectstore.ObjectInfo, error)
	Get(ctx context.Context, request objectstore.GetObjectRequest) (io.ReadCloser, objectstore.ObjectInfo, error)
	ListPrefix(ctx context.Context, request objectstore.ListPrefixRequest) (objectstore.ListPrefixResult, error)
	Delete(ctx context.Context, request objectstore.DeleteObjectRequest) error
	Close() error
}

// ManagedStorage is the managed_service realization of roots.backup_storage
// (Core 04 REQ-04-108): a bucket that holds only backup artifacts and
// restore-verification extracts, one object per artifact, keyed by the
// artifact's logical reference. Plaintext read spools and private staging
// stay in roots.temporary_work. Envelope encryption stays above it.
//
// A write publishes only a complete object: a single upload, or a multipart
// upload that the adapter aborts when its input fails. An artifact larger
// than the adapter's per-object upload bound fails that way, before the
// capture publishes its backup set.
type ManagedStorage struct {
	objects managedObjects
	spool   *rootedfs.Root
}

var (
	errManagedStorageUnavailable = errors.New("managed backup storage is unavailable")
	errUploadStopped             = errors.New("backup artifact upload stopped")
)

// openManagedStorage connects to the resolved backup bucket. Setup checks that
// the bucket exists and is readable; it writes nothing.
func openManagedStorage(ctx context.Context, settings objectstore.Settings, temporaryWork string) (*ManagedStorage, error) {
	if settings.BindingKind != "managed_service" {
		return nil, errors.New("open managed backup storage: managed_service settings are not resolved")
	}
	spool, err := rootedfs.Open(temporaryWork)
	if err != nil {
		return nil, fmt.Errorf("open backup read spool: %w", err)
	}
	store, err := objectstore.Setup(ctx, settings, objectstore.Instrumentation{})
	if err != nil {
		_ = spool.Close()
		return nil, fmt.Errorf("open managed backup storage: %w", err)
	}
	objects, ok := store.(managedObjects)
	if !ok {
		_ = store.Close()
		_ = spool.Close()
		return nil, errors.New("open managed backup storage: adapter has no typed object operations")
	}
	return &ManagedStorage{objects: objects, spool: spool}, nil
}

func (storage *ManagedStorage) WriteArtifact(ctx context.Context, key string, body []byte, contentType string) (recovery.BackupArtifactProof, error) {
	reference, err := storage.writableReference(ctx, key)
	if err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write backup artifact: %w", err)
	}
	if len(body) == 0 {
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: artifact body is empty", recovery.ErrInvalidBackupArtifact)
	}
	contentType = artifactContentType(contentType)
	result, err := storage.objects.Put(ctx, objectstore.PutObjectRequest{
		Key: reference, Body: bytes.NewReader(body), Size: int64(len(body)), ContentType: contentType, Purpose: objectstore.PurposeBackupArtifact,
	})
	if err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write backup artifact: %w", err)
	}
	if result.SizeBytes != int64(len(body)) {
		storage.discard(ctx, reference)
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: artifact size mismatch", recovery.ErrInvalidBackupArtifact)
	}
	digest := sha256.Sum256(body)
	return recovery.BackupArtifactProof{Key: reference, SHA256: hex.EncodeToString(digest[:]), SizeBytes: result.SizeBytes, ContentType: contentType}, nil
}

func (storage *ManagedStorage) ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 {
		return nil, fmt.Errorf("read backup artifact: %w: read bound must be positive", recovery.ErrInvalidBackupArtifact)
	}
	reader, size, err := storage.open(ctx, key)
	if err != nil {
		return nil, fmt.Errorf("read backup artifact: %w", err)
	}
	defer reader.Close()
	if size > maxBytes {
		return nil, fmt.Errorf("read backup artifact: %w: artifact exceeds its read bound", recovery.ErrInvalidBackupArtifact)
	}
	body, err := io.ReadAll(io.LimitReader(reader, maxBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read backup artifact: %w", err)
	}
	if int64(len(body)) != size {
		return nil, fmt.Errorf("read backup artifact: %w: artifact size changed while read", recovery.ErrInvalidBackupArtifact)
	}
	return body, nil
}

func (storage *ManagedStorage) WriteStoredArtifact(
	ctx context.Context,
	key string,
	contentType string,
	write func(io.Writer) error,
) (recovery.BackupArtifactProof, error) {
	if write == nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: stored artifact writer is required", recovery.ErrInvalidBackupArtifact)
	}
	reference, err := storage.writableReference(ctx, key)
	if err != nil {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write stored backup artifact: %w", err)
	}
	contentType = artifactContentType(contentType)
	// The callback writes into the upload's input. A callback error, or an
	// empty artifact, ends that input with an error, so the adapter publishes
	// nothing.
	input, output := io.Pipe()
	hasher := sha256.New()
	counted := &storedArtifactWriter{writer: io.MultiWriter(output, hasher)}
	written := make(chan error, 1)
	go func() {
		writeErr := write(counted)
		if writeErr == nil && counted.size <= 0 {
			writeErr = fmt.Errorf("%w: stored artifact is empty", recovery.ErrInvalidBackupArtifact)
		}
		_ = output.CloseWithError(writeErr)
		written <- writeErr
	}()
	result, putErr := storage.objects.Put(ctx, objectstore.PutObjectRequest{
		Key: reference, Body: input, Size: -1, ContentType: contentType, Purpose: objectstore.PurposeBackupArtifact,
	})
	// An upload that stops early must not leave the callback blocked. The
	// callback then fails with errUploadStopped, and the upload's error is the
	// cause.
	_ = input.CloseWithError(errUploadStopped)
	writeErr := <-written
	// The upload's failure is the cause when the callback succeeded or when
	// the upload refused one of its writes, whatever error the callback then
	// returned. Otherwise the callback failed on its own. An object that a
	// failed write published is removed.
	if putErr != nil && (writeErr == nil || counted.failed || errors.Is(writeErr, errUploadStopped)) {
		return recovery.BackupArtifactProof{}, fmt.Errorf("write stored backup artifact: %w", putErr)
	}
	if writeErr != nil {
		if putErr == nil {
			storage.discard(ctx, reference)
		}
		return recovery.BackupArtifactProof{}, fmt.Errorf("write stored backup artifact: %w", writeErr)
	}
	if result.SizeBytes != counted.size {
		storage.discard(ctx, reference)
		return recovery.BackupArtifactProof{}, fmt.Errorf("%w: stored artifact size mismatch", recovery.ErrInvalidBackupArtifact)
	}
	return recovery.BackupArtifactProof{
		Key:         reference,
		SHA256:      hex.EncodeToString(hasher.Sum(nil)),
		SizeBytes:   counted.size,
		ContentType: contentType,
	}, nil
}

func (storage *ManagedStorage) OpenStoredArtifact(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	reader, size, err := storage.open(ctx, key)
	if err != nil {
		return nil, 0, fmt.Errorf("open stored backup artifact: %w", err)
	}
	return reader, size, nil
}

func (storage *ManagedStorage) StageArtifact(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error) {
	if storage == nil || storage.spool == nil {
		return nil, fmt.Errorf("stage backup artifact: %w", errManagedStorageUnavailable)
	}
	return storage.spool.Stage(ctx, maxBytes, write)
}

// ListArtifactChildren returns the distinct key segments that directly follow
// parent, in ascending order.
func (storage *ManagedStorage) ListArtifactChildren(ctx context.Context, parent string) ([]string, error) {
	keys, prefix, err := storage.listTree(ctx, parent)
	if err != nil {
		return nil, fmt.Errorf("list backup artifacts: %w", err)
	}
	seen := map[string]struct{}{}
	names := []string{}
	for _, key := range keys {
		name, _, _ := strings.Cut(strings.TrimPrefix(key, prefix), "/")
		if name == "" {
			return nil, fmt.Errorf("list backup artifacts: %w: stored key has an empty segment", recovery.ErrInvalidBackupArtifact)
		}
		if _, ok := seen[name]; !ok {
			seen[name] = struct{}{}
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names, nil
}

// DeleteArtifactTree deletes the object whose key is parent, if any, and
// every object whose key lies under parent.
func (storage *ManagedStorage) DeleteArtifactTree(ctx context.Context, parent string) error {
	keys, prefix, err := storage.listTree(ctx, parent)
	if err != nil {
		return fmt.Errorf("delete backup artifacts: %w", err)
	}
	for _, key := range append(keys, strings.TrimSuffix(prefix, "/")) {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := storage.objects.Delete(ctx, objectstore.DeleteObjectRequest{Key: key, Purpose: objectstore.PurposeBackupArtifact}); err != nil && !objectstore.IsObjectNotFound(err) {
			return fmt.Errorf("delete backup artifacts: %w", err)
		}
	}
	return nil
}

func (storage *ManagedStorage) Close() error {
	if storage == nil || storage.objects == nil {
		return nil
	}
	err := storage.objects.Close()
	if storage.spool != nil {
		err = errors.Join(err, storage.spool.Close())
	}
	storage.objects, storage.spool = nil, nil
	return err
}

// writableReference validates key and proves that no object holds it. Keys
// are allocated per backup set or verification run, and the Recovery
// operation lock serializes writers, so this makes a write exclusive without
// a conditional request.
func (storage *ManagedStorage) writableReference(ctx context.Context, key string) (string, error) {
	reference, err := storage.reference(ctx, key)
	if err != nil {
		return "", err
	}
	_, err = storage.objects.Head(ctx, objectstore.HeadObjectRequest{Key: reference, Purpose: objectstore.PurposeBackupArtifact})
	switch {
	case err == nil:
		return "", fs.ErrExist
	case objectstore.IsObjectNotFound(err):
		return reference, nil
	default:
		return "", err
	}
}

func (storage *ManagedStorage) open(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	reference, err := storage.reference(ctx, key)
	if err != nil {
		return nil, 0, err
	}
	reader, info, err := storage.objects.Get(ctx, objectstore.GetObjectRequest{Key: reference, Purpose: objectstore.PurposeBackupArtifact})
	if err != nil {
		return nil, 0, err
	}
	if info.Size <= 0 {
		_ = reader.Close()
		return nil, 0, fmt.Errorf("%w: stored artifact is empty", recovery.ErrInvalidBackupArtifact)
	}
	return reader, info.Size, nil
}

func (storage *ManagedStorage) listTree(ctx context.Context, parent string) ([]string, string, error) {
	reference, err := storage.reference(ctx, parent)
	if err != nil {
		return nil, "", err
	}
	prefix := reference + "/"
	listed, err := storage.objects.ListPrefix(ctx, objectstore.ListPrefixRequest{Prefix: prefix, Purpose: objectstore.PurposeBackupArtifact})
	if err != nil {
		return nil, "", err
	}
	keys := make([]string, 0, len(listed.Objects))
	for _, object := range listed.Objects {
		if !strings.HasPrefix(object.Key, prefix) {
			return nil, "", fmt.Errorf("%w: listing returned a key outside its prefix", recovery.ErrInvalidBackupArtifact)
		}
		keys = append(keys, object.Key)
	}
	return keys, prefix, nil
}

// reference applies the logical-reference grammar that filesystem backup
// storage applies, so both realizations accept the same keys.
func (storage *ManagedStorage) reference(ctx context.Context, key string) (string, error) {
	if storage == nil || storage.objects == nil {
		return "", errManagedStorageUnavailable
	}
	if err := ctx.Err(); err != nil {
		return "", err
	}
	reference, err := rootedfs.ParseReference(key)
	if err != nil {
		return "", fmt.Errorf("invalid logical reference: %w", err)
	}
	return reference.String(), nil
}

// discard removes, as far as it can, an object that a failed write
// published.
func (storage *ManagedStorage) discard(ctx context.Context, key string) {
	_ = storage.objects.Delete(context.WithoutCancel(ctx), objectstore.DeleteObjectRequest{Key: key, Purpose: objectstore.PurposeBackupArtifact})
}

func artifactContentType(contentType string) string {
	if strings.TrimSpace(contentType) == "" {
		return "application/octet-stream"
	}
	return contentType
}
