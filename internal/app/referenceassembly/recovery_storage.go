package referenceassembly

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"

	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/recovery"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

// RecoverySource reads the retained objects of a Reference Pack root for a
// recovery capture. It holds only the published root and has no operation
// that changes it.
type RecoverySource struct{ published *rootedfs.Root }

var _ recovery.VNextObjectSource = (*RecoverySource)(nil)

// NewRecoverySource opens the published-pack root. The caller owns the
// returned source and must close it.
func NewRecoverySource(publishedRoot string) (*RecoverySource, error) {
	published, err := rootedfs.OpenOrCreate(publishedRoot)
	if err != nil {
		return nil, fmt.Errorf("open reference pack storage capability: %w", err)
	}
	return &RecoverySource{published: published}, nil
}

func (s *RecoverySource) Close() { _ = s.published.Close() }

// RecoveryStorage is a restore target. It restores retained objects into the
// published root and validates the restored state, which needs the limits and
// a verification lifetime. It also reads what it holds: a backup taken by the
// operator and the verification of a restore read through the same value.
type RecoveryStorage struct {
	RecoverySource
	storage  *RootStorage
	limits   reference_data.Limits
	lifetime *reference_data.VerificationLifetime
}

var _ recovery.ReferencePackStorage = (*RecoveryStorage)(nil)

func NewRecoveryStorage(temporaryRoot, publishedRoot string, limits reference_data.Limits, lifetime *reference_data.VerificationLifetime) (*RecoveryStorage, error) {
	if lifetime == nil {
		return nil, errors.New("reference pack: recovery verification lifetime required")
	}
	storage, err := NewRootStorage(temporaryRoot, publishedRoot)
	if err != nil {
		return nil, err
	}
	return &RecoveryStorage{RecoverySource: RecoverySource{published: storage.published}, storage: storage, limits: limits, lifetime: lifetime}, nil
}

// Close closes both roots of the target; the embedded source shares its
// published root.
func (s *RecoveryStorage) Close() { s.storage.Close() }

type recoveryMemberReader struct {
	io.Reader
	io.Closer
}

func (s *RecoverySource) OpenRecoveryObject(ctx context.Context, key string) (io.ReadCloser, error) {
	ref, err := reference_data.ParseStorageRef(key)
	if err != nil {
		return nil, err
	}
	r, size, err := openContainer(ctx, s.published, ref.String())
	if err != nil {
		return nil, err
	}
	return &recoveryMemberReader{io.NewSectionReader(r, 0, size), r}, nil
}

func (s *RecoverySource) StatRecoveryObject(ctx context.Context, key string) (recovery.VNextObjectSourceInfo, error) {
	ref, err := reference_data.ParseStorageRef(key)
	if err != nil {
		return recovery.VNextObjectSourceInfo{}, err
	}
	r, size, err := openContainer(ctx, s.published, ref.String())
	if err != nil {
		return recovery.VNextObjectSourceInfo{}, err
	}
	if err := r.Close(); err != nil {
		return recovery.VNextObjectSourceInfo{}, err
	}
	return recovery.VNextObjectSourceInfo{PlaintextBytes: size, ContentType: "application/octet-stream"}, nil
}

func (s *RecoveryStorage) RestoreMember(ctx context.Context, key, digest string, size int64, source io.Reader) error {
	if size < 0 || size > max(s.limits.ReferencePacks.MaxExtractedBytes, s.limits.ReferencePacks.MaxContainerBytes, s.limits.Archives.DefaultMaxExtractedBytes) || !referencePackSHA256Pattern.MatchString(digest) || source == nil {
		return errArtifactIntegrity
	}
	// The retained opaque identity is restored exactly. It is a name that
	// publication produces for these bytes, never an archive path.
	if named, ok := parsePublishedObject(key); !ok || named != digest {
		return errArtifactIntegrity
	}
	ref, err := rootedfs.ParseReference(key)
	if err != nil {
		return err
	}
	if err := s.storage.published.MakePrivateDir(PublishedNamespace); err != nil {
		return err
	}
	return s.storage.published.CreateExclusive(ctx, ref, func(w io.Writer) error {
		h := sha256.New()
		n, err := copyArtifact(ctx, io.MultiWriter(w, h), source, size)
		if err != nil {
			return err
		}
		if n != size || hex.EncodeToString(h.Sum(nil)) != digest {
			return errArtifactIntegrity
		}
		return nil
	})
}

func (s *RecoveryStorage) RequireEmpty(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	files, err := s.storage.published.ListRegular()
	if err != nil {
		return err
	}
	if len(files) != 0 {
		return errors.New("reference pack restore target is not empty")
	}
	return nil
}

// The caller owns Recovery's exclusive disposable-target admission. No path
// recursion or deletion outside the admitted root is available here.
func (s *RecoveryStorage) ResetVerificationTarget(ctx context.Context) error {
	files, err := s.storage.published.ListRegular()
	if err != nil {
		return err
	}
	for _, file := range files {
		if err := ctx.Err(); err != nil {
			return err
		}
		if err := s.storage.published.RemoveRegular(file.Reference); err != nil {
			return err
		}
	}
	return nil
}

func (s *RecoveryStorage) ValidateHistoricalState(ctx context.Context, db dbport.DB) error {
	return reference_data.RestoreHistoricalState(ctx, db, s.storage, s.limits, s.lifetime)
}

func (s *RecoveryStorage) AdmitRestoredState(ctx context.Context, tx pgx.Tx) error {
	return reference_data.AdmitRestoredState(ctx, tx, s.storage)
}
