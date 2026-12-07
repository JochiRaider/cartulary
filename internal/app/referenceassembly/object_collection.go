package referenceassembly

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

// publicationTemporaryName is the name of a publication that has not
// completed. Collection may meet one and removes it like any other object
// that nothing references.
var publicationTemporaryName = regexp.MustCompile(`^\.cartulary-tmp-[a-f0-9]{32}$`)

// Filesystem ownership precedes database retention guards throughout the
// publication/collection path. The namespace directory is never replaced.
func (s *RootStorage) WithPublishedCollection(ctx context.Context, run func(reference_data.PublishedObjects) error) (resultErr error) {
	if s == nil || s.published == nil || run == nil {
		return errors.New("reference pack: incomplete collection dependencies")
	}
	if err := s.published.MakePrivateDir(PublishedNamespace); err != nil {
		return err
	}
	lease, err := s.published.LockDirectory(ctx, PublishedNamespace)
	if err != nil {
		return err
	}
	defer func() { resultErr = errors.Join(resultErr, lease.Close()) }()
	return run(publishedObjects{s})
}

type publishedObjects struct{ storage *RootStorage }

func (p publishedObjects) Visit(ctx context.Context, visit func(reference_data.StorageRef) error) error {
	return p.storage.published.VisitDirectory(ctx, PublishedNamespace, func(entry rootedfs.DirectoryEntry) error {
		name := strings.TrimPrefix(entry.Reference.String(), PublishedNamespace.String()+"/")
		if entry.Directory {
			return errors.New("reference pack: unexpected published object")
		}
		if !publicationTemporaryName.MatchString(name) {
			if _, ok := parsePublishedObject(entry.Reference.String()); !ok {
				return errors.New("reference pack: unexpected published object")
			}
		}
		ref, err := reference_data.ParseStorageRef(entry.Reference.String())
		if err != nil {
			return err
		}
		return visit(ref)
	})
}
func (p publishedObjects) Remove(ref reference_data.StorageRef) error {
	return p.storage.RemovePublished(ref)
}
