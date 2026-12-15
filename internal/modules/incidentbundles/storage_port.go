package incidentbundles

import (
	"context"
	"errors"
	"fmt"
	"io"
	pathpkg "path"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"golang.org/x/text/unicode/norm"
)

var errInvalidStorageReference = errors.New("incident bundle: invalid storage reference")
var ErrArchiveBytesExceeded = errors.New("incident bundle: archive byte limit exceeded")

// BundleStorageRef is an opaque logical reference to a published incident
// bundle. It never contains a host filesystem root.
type BundleStorageRef struct {
	value string
}

// BundleStagingRef is an opaque logical reference to a staged incident bundle.
// It never contains a host filesystem root.
type BundleStagingRef struct {
	value string
}

func ParseBundleStorageRef(raw string) (BundleStorageRef, error) {
	if err := validateStorageReference(raw); err != nil {
		return BundleStorageRef{}, err
	}
	return BundleStorageRef{value: raw}, nil
}

func ParseBundleStagingRef(raw string) (BundleStagingRef, error) {
	if err := validateStorageReference(raw); err != nil {
		return BundleStagingRef{}, err
	}
	return BundleStagingRef{value: raw}, nil
}

func (reference BundleStorageRef) String() string {
	return reference.value
}

func (reference BundleStagingRef) String() string {
	return reference.value
}

// BundleStorage is the incident-bundle owner's root-free persistence boundary.
// Application assembly provides an implementation backed by an admitted
// deployment capability. Only the implementation derives or parses a
// reference; the module stores and compares references it was given.
// UnexpectedStoredObjectsError names the entries of a storage namespace that
// the storage did not write. A visit that returns it still reported every
// entry it did write.
type UnexpectedStoredObjectsError struct{ Keys []string }

func (e *UnexpectedStoredObjectsError) Error() string {
	return fmt.Sprintf("incident bundle storage holds %d unexpected objects, the first %s", len(e.Keys), e.Keys[0])
}

type BundleStorage interface {
	Stage(context.Context, io.Reader, int64) (StagedBundle, error)
	// Publish writes the archive of one export attempt under a name no other
	// attempt uses, and refuses an existing one.
	Publish(context.Context, uuid.UUID, int64, func(io.Writer) error) (PublishedBundle, error)
	OpenStaged(context.Context, BundleStagingRef, int64) (ArchiveSource, int64, error)
	// OpenPublished verifies that the reference names the bundle's archive and
	// that the archive still has the recorded content. An absent archive is an
	// error matching fs.ErrNotExist.
	OpenPublished(context.Context, uuid.UUID, BundleStorageRef, ArchiveContent) (io.ReadCloser, error)
	// RemoveStaged and RemovePublished succeed when the object is already gone.
	RemoveStaged(context.Context, BundleStagingRef) error
	RemovePublished(context.Context, BundleStorageRef) error
	// VisitStaged and VisitPublished report every object in their namespace,
	// in no particular order. The visitor may remove the object it is given.
	// An entry the storage did not write is not visited: the walk goes on and
	// then returns an *UnexpectedStoredObjectsError naming every such entry.
	VisitStaged(context.Context, func(StoredStaging) error) error
	VisitPublished(context.Context, func(StoredBundle) error) error
}

// StoredStaging is one object of the staged-upload namespace. Unfinished
// marks a write that has not completed: its writer is still running, or
// stopped without completing it.
type StoredStaging struct {
	Ref        BundleStagingRef
	Unfinished bool
}

// StoredBundle is one object of the published-bundle namespace. A finished
// archive names the export bundle it holds. Unfinished marks a write that has
// not completed, as for StoredStaging; it names no bundle.
type StoredBundle struct {
	Ref        BundleStorageRef
	BundleID   uuid.UUID
	Unfinished bool
}

type ArchiveSource interface {
	io.ReaderAt
	io.Closer
}

type ArchiveContent struct {
	ByteSize int64
	SHA256   string
}

type StagedBundle struct {
	BundleStagingRef
	ArchiveContent
}

type PublishedBundle struct {
	BundleStorageRef
	ArchiveContent
}

func validateStorageReference(raw string) error {
	switch {
	case raw == "":
		return fmt.Errorf("%w: empty", errInvalidStorageReference)
	case !utf8.ValidString(raw):
		return fmt.Errorf("%w: invalid UTF-8", errInvalidStorageReference)
	case strings.IndexByte(raw, 0) >= 0:
		return fmt.Errorf("%w: NUL", errInvalidStorageReference)
	case strings.Contains(raw, `\`):
		return fmt.Errorf("%w: backslash", errInvalidStorageReference)
	case strings.HasPrefix(raw, "/") || pathpkg.IsAbs(raw):
		return fmt.Errorf("%w: absolute", errInvalidStorageReference)
	case norm.NFC.String(raw) != raw:
		return fmt.Errorf("%w: non-canonical Unicode", errInvalidStorageReference)
	case pathpkg.Clean(raw) != raw:
		return fmt.Errorf("%w: non-canonical path", errInvalidStorageReference)
	}
	for _, component := range strings.Split(raw, "/") {
		if component == "" || component == "." || component == ".." {
			return fmt.Errorf("%w: invalid component", errInvalidStorageReference)
		}
	}
	return nil
}
