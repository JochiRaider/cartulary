package reference_data

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io"
	"io/fs"
	"slices"
	"strconv"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/jackc/pgx/v5"
)

// A retained container is an input envelope, not permission to silently repair
// missing or altered logical content. Reverify reports loss of any member.
type retainedContentQuery interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
	QueryRow(context.Context, string, ...any) pgx.Row
}

func (c *referenceDependencies) checkRetainedMembers(ctx context.Context, m frozenMember) error {
	return checkRetainedVersion(ctx, c.pool, c.storage, m.Key, m.Version)
}

// checkRetainedVersion inspects a retained version at every rank, in rank
// order, and returns the first rejection. A storage failure, including one
// that releases an object, is returned as it is and never as a rejection.
func checkRetainedVersion(ctx context.Context, db retainedContentQuery, storage VerificationStorage, key, version string) (resultErr error) {
	inspection := newRetainedInspection(db, storage, key, version)
	defer func() { resultErr = verificationCleanupError(resultErr, inspection.Close()) }()
	for _, check := range []retainedCheck{retainedPresence, retainedLengths, retainedHashes} {
		if err := inspection.check(ctx, check); err != nil {
			return err
		}
	}
	return nil
}

type retainedCheck uint8

const (
	retainedPresence retainedCheck = iota
	retainedLengths
	retainedHashes
)

// retainedObject is the object that the database binds to one logical path.
type retainedObject struct {
	reference string
	digest    string
	size      int64
	available bool
}

// retainedInspection inspects one retained version at the three registry
// ranks: presence, length and digest. Each rank is a separate check, and an
// earlier check never reads the content that a later one judges. Every caller
// runs the checks in the order that live verification uses, so traversal order
// cannot select the verdict.
//
// The first check reads the recorded inventory and opens each object once.
// The objects stay open until the hash rank, the last, ends or Close is
// called, so the three checks share one read of the inventory and one open of
// each object, and nothing stays open through the checks and work that follow
// them. A later rank may judge the inventory that the first one read: a loss
// published meanwhile changes the key revision, which publication rechecks
// under its locks. A nil inspection has nothing to inspect, and every check of
// it passes.
type retainedInspection struct {
	db           retainedContentQuery
	storage      VerificationStorage
	key, version string

	loaded bool
	// paths are the manifest and the files that it declares, in path order.
	// The admitted manifest bounds them to 67 logical objects.
	paths []string
	// expected is what the manifest declares for each path, and objects is
	// what the database binds to it.
	expected map[string]packformat.Member
	objects  map[string]retainedObject
	// readers and stored are indexed like paths. A nil reader marks an object
	// that is not bound, not available or not in storage.
	readers []ContainerReader
	stored  []int64
}

func newRetainedInspection(db retainedContentQuery, storage VerificationStorage, key, version string) *retainedInspection {
	return &retainedInspection{db: db, storage: storage, key: key, version: version}
}

// load reads the inventory and opens the objects. It leaves nothing open when
// it fails.
func (i *retainedInspection) load(ctx context.Context) (resultErr error) {
	if i.loaded {
		return nil
	}
	var manifest []byte
	var distribution packformat.DistributionKind
	if err := i.db.QueryRow(ctx, `SELECT manifest_bytes,distribution_kind FROM reference_pack_versions JOIN reference_pack_candidates USING(pack_key,pack_version) WHERE pack_key=$1 AND pack_version=$2`, i.key, i.version).Scan(&manifest, &distribution); err != nil {
		return err
	}
	decoded, err := distribution.DecodeManifest(manifest)
	if err != nil {
		return err
	}
	expected := map[string]packformat.Member{"manifest.json": {SHA256: packformat.Digest(manifest), Size: int64(len(manifest))}}
	paths := []string{"manifest.json"}
	for _, file := range decoded.Files {
		expected[file.Path] = packformat.Member{SHA256: file.SHA256, Size: file.Size}
		paths = append(paths, file.Path)
	}
	slices.Sort(paths)
	objects := make(map[string]retainedObject, len(paths))
	rows, err := i.db.Query(ctx, `SELECT f.logical_path,o.storage_ref,o.sha256,o.size_bytes,o.available FROM reference_pack_object_refs f JOIN reference_pack_objects o USING(object_id) WHERE f.owner_kind='version' AND f.owner_id=$1 ORDER BY f.logical_path COLLATE "C"`, versionObjectID(i.key, i.version))
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var path string
		var object retainedObject
		if err := rows.Scan(&path, &object.reference, &object.digest, &object.size, &object.available); err != nil {
			return err
		}
		if _, ok := expected[path]; !ok {
			return errors.New("reference pack: unexpected retained logical binding")
		}
		if _, duplicate := objects[path]; duplicate {
			return errors.New("reference pack: duplicate retained logical binding")
		}
		objects[path] = object
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()
	readers := make([]ContainerReader, len(paths))
	stored := make([]int64, len(paths))
	defer func() {
		if resultErr != nil {
			for _, reader := range readers {
				if reader != nil {
					resultErr = errors.Join(resultErr, reader.Close())
				}
			}
		}
	}()
	for index, path := range paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		object, bound := objects[path]
		if !bound || !object.available {
			continue
		}
		ref, err := ParseStorageRef(object.reference)
		if err != nil {
			return err
		}
		reader, size, err := i.storage.OpenPublished(ctx, ref)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if errors.Is(err, fs.ErrNotExist) || errors.Is(err, ErrArtifactUnavailable) {
				continue
			}
			return err
		}
		readers[index], stored[index] = reader, size
	}
	i.paths, i.expected, i.objects, i.readers, i.stored, i.loaded = paths, expected, objects, readers, stored, true
	return nil
}

// check runs one rank over the inventory. It keeps every finding of the rank,
// with ordinals over the trusted logical paths, and returns them as one
// rejection. A storage execution failure still aborts after a content finding.
func (i *retainedInspection) check(ctx context.Context, check retainedCheck) (resultErr error) {
	if i == nil {
		return nil
	}
	switch check {
	case retainedPresence, retainedLengths:
	case retainedHashes:
		// The hash rank is the last one; nothing reads the objects after it.
		defer func() { resultErr = verificationCleanupError(resultErr, i.Close()) }()
	default:
		return errors.New("reference pack: unknown retained check")
	}
	if err := i.load(ctx); err != nil {
		return err
	}
	findings := map[string][]packformat.Finding{}
	report := func(id string, index int) {
		findings[id] = append(findings[id], packformat.Finding{Path: "$.objects[" + strconv.Itoa(index) + "]"})
	}
	for index, path := range i.paths {
		if err := ctx.Err(); err != nil {
			return err
		}
		reader := i.readers[index]
		if reader == nil {
			report("retained_payload", index)
			continue
		}
		wanted, object, stored := i.expected[path], i.objects[path], i.stored[index]
		switch check {
		case retainedPresence:
			// An object with a reader is present; the rank judges nothing more.
		case retainedLengths:
			if stored != wanted.Size || object.size != wanted.Size {
				report("member_length", index)
			}
		case retainedHashes:
			hash := sha256.New()
			_, err := io.CopyBuffer(hash, &attemptReader{ctx: ctx, source: io.NewSectionReader(reader, 0, wanted.Size)}, make([]byte, 32768))
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				return err
			}
			if stored != object.size || object.size != wanted.Size || object.digest != wanted.SHA256 || hex.EncodeToString(hash.Sum(nil)) != wanted.SHA256 {
				report("member_hash", index)
			}
		}
	}
	for _, id := range []string{"retained_payload", "member_length", "member_hash"} {
		if len(findings[id]) == 0 {
			continue
		}
		summary, err := packformat.CheckSummary(ctx, id, func(_ context.Context, emit packformat.FindingSink) error {
			for _, finding := range findings[id] {
				if err := emit(finding); err != nil {
					return err
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
		return &ContentRejection{Code: summary.Issues[0].Code, CheckID: id, Summary: summaryFromFormat(summary)}
	}
	return nil
}

// Close releases the objects that the inspection opened. It may be called on
// a nil inspection, before any check and more than once. A later check loads
// the inventory again.
func (i *retainedInspection) Close() error {
	if i == nil {
		return nil
	}
	var err error
	for index, reader := range i.readers {
		if reader != nil {
			err = errors.Join(err, reader.Close())
			i.readers[index] = nil
		}
	}
	i.loaded = false
	return err
}
