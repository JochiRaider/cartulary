package recovery

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"slices"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// PrivateStaging creates unnamed private files on one filesystem, the target's
// roots.temporary_work. A staged file has no name, so nothing can open, link or
// publish it, and the kernel reclaims it when its reader is closed or the
// process exits. Staging therefore leaves nothing behind for a later sweep.
type PrivateStaging interface {
	// Stage runs write against a private file of at most maxBytes and returns
	// its read capability only after write succeeds.
	Stage(ctx context.Context, maxBytes int64, write func(io.Writer) error) (StagedFile, error)
}

// StagedFile reads one sealed staged file. Close discards it.
type StagedFile interface {
	io.ReadSeekCloser
	io.ReaderAt
}

// TemporaryWork is a deployment's roots.temporary_work, open for unnamed
// staging. Its staged files need no cleanup; Close releases only the root.
type TemporaryWork interface {
	PrivateStaging
	Close() error
}

var ErrCapturedTransferReadOnly = errors.New("recovery: captured transfer is read-only")

// CapturedTransfer is the private copy of an authenticated transfer: the exact
// encrypted bytes of every member in one staged file, and each member's extent
// in it. It is read-only, and its plaintext read spools are staged files of
// their own. Close discards the copy.
type CapturedTransfer struct {
	staging PrivateStaging
	body    StagedFile
	members map[string]transferExtent
	names   []string
	backup  *VerifiedBackup
}

// Backup returns the backup the capture verified in the staged copy. A restore
// takes it as it is and reads the copy only to consume it.
func (captured *CapturedTransfer) Backup() *VerifiedBackup {
	return captured.backup
}

type transferExtent struct {
	offset int64
	size   int64
}

// CaptureTransfer authenticates the external input's manifest, copies each
// member's exact encrypted bytes once into one staged file while requiring the
// size and digest the manifest records, and then verifies the backup in the
// copy. Restore reads only the copy, so a later change to the input cannot
// reach it, and the input is read once.
func (catalog *BackupCatalog) CaptureTransfer(ctx context.Context, input TransferSource, staging PrivateStaging, key RecoveryEncryptionKey, release string) (*CapturedTransfer, TransferManifest, string, error) {
	if input == nil || staging == nil {
		return nil, TransferManifest{}, "", ErrInvalidTransfer
	}
	manifest, sealed, err := readTransferManifest(ctx, input, key, release)
	if err != nil {
		return nil, TransferManifest{}, "", err
	}
	total := int64(len(sealed))
	for _, artifact := range manifest.Artifacts {
		if artifact.SizeBytes <= 0 || artifact.SizeBytes > math.MaxInt64-total {
			return nil, TransferManifest{}, "", ErrInvalidTransfer
		}
		total += artifact.SizeBytes
	}
	members := make(map[string]transferExtent, len(manifest.Artifacts)+1)
	var offset int64
	body, err := staging.Stage(ctx, total, func(w io.Writer) error {
		for _, artifact := range manifest.Artifacts {
			reader, size, err := input.OpenStoredArtifact(ctx, artifact.Reference)
			if err != nil {
				return err
			}
			copyErr := error(ErrInvalidTransfer)
			if size == artifact.SizeBytes {
				copyErr = copyTransferArtifact(ctx, w, reader, size, artifact.SHA256)
			}
			if err := errors.Join(copyErr, reader.Close()); err != nil {
				return err
			}
			members[artifact.Reference] = transferExtent{offset: offset, size: size}
			offset += size
		}
		if _, err := w.Write(sealed); err != nil {
			return err
		}
		members[TransferManifestName] = transferExtent{offset: offset, size: int64(len(sealed))}
		return nil
	})
	if err != nil {
		return nil, TransferManifest{}, "", err
	}
	names := make([]string, 0, len(members))
	for name := range members {
		names = append(names, name)
	}
	slices.Sort(names)
	captured := &CapturedTransfer{staging: staging, body: body, members: members, names: names}
	copied, backup, err := catalog.validateTransfer(ctx, captured, key, release)
	if err == nil {
		first, firstErr := canonicaljson.Marshal(manifest)
		second, secondErr := canonicaljson.Marshal(copied)
		if firstErr != nil || secondErr != nil || !bytes.Equal(first, second) {
			err = ErrInvalidTransfer
		}
	}
	if err != nil {
		return nil, TransferManifest{}, "", errors.Join(err, captured.Close())
	}
	captured.backup = backup
	digest := sha256.Sum256(sealed)
	return captured, copied, hex.EncodeToString(digest[:]), nil
}

func (captured *CapturedTransfer) member(ctx context.Context, key string) (transferExtent, error) {
	if err := ctx.Err(); err != nil {
		return transferExtent{}, err
	}
	if captured == nil || captured.body == nil {
		return transferExtent{}, fs.ErrClosed
	}
	extent, ok := captured.members[key]
	if !ok {
		return transferExtent{}, fmt.Errorf("captured transfer member %q: %w", key, fs.ErrNotExist)
	}
	return extent, nil
}

func (captured *CapturedTransfer) ReadArtifact(ctx context.Context, key string, maxBytes int64) ([]byte, error) {
	extent, err := captured.member(ctx, key)
	if err != nil {
		return nil, err
	}
	if maxBytes <= 0 || extent.size > maxBytes {
		return nil, fmt.Errorf("%w: captured transfer member %q exceeds %d bytes", ErrInvalidBackupArtifact, key, maxBytes)
	}
	body := make([]byte, extent.size)
	if _, err := io.ReadFull(io.NewSectionReader(captured.body, extent.offset, extent.size), body); err != nil {
		return nil, err
	}
	return body, nil
}

func (captured *CapturedTransfer) OpenStoredArtifact(ctx context.Context, key string) (io.ReadCloser, int64, error) {
	extent, err := captured.member(ctx, key)
	if err != nil {
		return nil, 0, err
	}
	return io.NopCloser(io.NewSectionReader(captured.body, extent.offset, extent.size)), extent.size, nil
}

// ListArtifacts returns every member and rejects a request for fewer.
func (captured *CapturedTransfer) ListArtifacts(ctx context.Context, maximum int) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if captured == nil || captured.body == nil {
		return nil, fs.ErrClosed
	}
	if len(captured.names) > maximum {
		return nil, ErrInvalidTransfer
	}
	return slices.Clone(captured.names), nil
}

// StageArtifact spools plaintext into a staged file of its own.
func (captured *CapturedTransfer) StageArtifact(ctx context.Context, maxBytes int64, write func(io.Writer) error) (io.ReadCloser, error) {
	if captured == nil || captured.body == nil {
		return nil, fs.ErrClosed
	}
	file, err := captured.staging.Stage(ctx, maxBytes, write)
	if err != nil {
		return nil, err
	}
	return file, nil
}

func (*CapturedTransfer) WriteArtifact(context.Context, string, []byte, string) (BackupArtifactProof, error) {
	return BackupArtifactProof{}, ErrCapturedTransferReadOnly
}

func (*CapturedTransfer) WriteStoredArtifact(context.Context, string, string, func(io.Writer) error) (BackupArtifactProof, error) {
	return BackupArtifactProof{}, ErrCapturedTransferReadOnly
}

// Close discards the copy. Readers opened from it fail afterwards.
func (captured *CapturedTransfer) Close() error {
	if captured == nil || captured.body == nil {
		return nil
	}
	err := captured.body.Close()
	captured.body = nil
	return err
}
