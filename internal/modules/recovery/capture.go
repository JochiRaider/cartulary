package recovery

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"path"
	"strings"
	"time"
)

const backupStorageAnchorScheme = "backup-storage://"

var ErrInvalidBackupArtifact = errors.New("recovery: invalid backup artifact")

type BackupStorage interface {
	WriteArtifact(ctx context.Context, key string, body []byte, contentType string) (BackupArtifactProof, error)
	ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error)
}

// BackupArtifactInventory lists and deletes stored backup artifacts through
// their key hierarchy, where "/" separates segments. It never reads artifact
// contents, so encrypted backup storage exposes its backend's inventory as is.
type BackupArtifactInventory interface {
	// ListArtifactChildren returns, in ascending order, the distinct segments
	// that directly follow parent in stored keys. A parent with no stored
	// artifacts lists nothing.
	ListArtifactChildren(ctx context.Context, parent string) ([]string, error)
	// DeleteArtifactTree deletes the stored artifact whose key is parent, if
	// there is one, and every stored artifact whose key lies under parent. A
	// parent with no stored artifacts is not an error.
	DeleteArtifactTree(ctx context.Context, parent string) error
}

var ErrBackupArtifactInventory = errors.New("recovery: backup storage cannot list or delete artifacts")

// RequireBackupArtifactInventory returns the inventory of a backup storage
// backend, looking through the encryption layer.
func RequireBackupArtifactInventory(storage BackupStorage) (BackupArtifactInventory, error) {
	var candidate any = storage
	if encrypted, ok := storage.(encryptedBackupStorage); ok {
		candidate = encrypted.backend
	}
	inventory, ok := candidate.(BackupArtifactInventory)
	if !ok {
		return nil, ErrBackupArtifactInventory
	}
	return inventory, nil
}

type BackupArtifactProof struct {
	Key         string `json:"key"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
	ContentType string `json:"content_type"`
}

func CloseBackupStorage(storage BackupStorage) error {
	if closer, ok := storage.(io.Closer); ok {
		return closer.Close()
	}
	return nil
}

func backupTimestamp(value time.Time) time.Time {
	return value.UTC().Truncate(time.Microsecond)
}

func normalizeArtifactKey(key string) (string, error) {
	trimmed := strings.TrimSpace(key)
	if trimmed == "" {
		return "", fmt.Errorf("%w: artifact key is required", ErrInvalidBackupArtifact)
	}
	if path.IsAbs(trimmed) {
		return "", fmt.Errorf("%w: artifact key must be relative", ErrInvalidBackupArtifact)
	}
	normalized := path.Clean(trimmed)
	if normalized == "." || normalized == ".." || strings.HasPrefix(normalized, "../") || strings.Contains(normalized, "/../") {
		return "", fmt.Errorf("%w: artifact key escapes backup storage root", ErrInvalidBackupArtifact)
	}
	return normalized, nil
}

func sha256Hex(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}
