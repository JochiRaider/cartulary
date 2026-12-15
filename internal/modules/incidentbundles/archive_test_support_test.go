package incidentbundles

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"io"
	"os"
	"slices"
	"sort"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

// testLimits are the deployment defaults of limits.archives and
// limits.incident_bundles. NewModule and NewPortabilityOrchestrator admit only
// positive limits, so a test narrows one ceiling from these values.
func testLimits() Limits {
	return Limits{
		Archives:        ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 10000},
		IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30},
	}
}

// testAttemptOperationTimeout is the production Jobs attempt-operation timeout.
const testAttemptOperationTimeout = 10 * time.Second

type verificationBytesInput struct {
	Bundle []byte
	Limits Limits
}

func verifyBundleBytes(t testing.TB, input verificationBytesInput) (verifiedBundle, error) {
	t.Helper()
	members := newArchiveTestMembers(t, input.Limits)
	ctx := context.Background()
	if err := stageBundleArchive(ctx, bytes.NewReader(input.Bundle), int64(len(input.Bundle)), members); err != nil {
		return verifiedBundle{}, err
	}
	members.Seal()
	return verifyBundle(ctx, members)
}
func archiveBytes(t testing.TB, archive bundleArchive) []byte {
	t.Helper()
	var output bytes.Buffer
	if err := writeZIPMembers(context.Background(), &output, archive.members); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}

type testArchiveSource struct{ *bytes.Reader }

func (testArchiveSource) Close() error { return nil }

func buildFixtureBundleArchive(t testing.TB, input manifestInput, files map[string][]byte) (bundleArchive, error) {
	t.Helper()
	return buildFixtureBundleArchiveWithin(t, testLimits(), input, files)
}

func buildFixtureBundleArchiveWithin(t testing.TB, limits Limits, input manifestInput, files map[string][]byte) (bundleArchive, error) {
	t.Helper()
	members := newArchiveTestMembers(t, limits)
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	for _, path := range paths {
		if _, err := members.WriteMember(context.Background(), path, bytes.NewReader(files[path])); err != nil {
			return bundleArchive{}, err
		}
	}
	return buildBundleArchive(context.Background(), input, members)
}
func fixtureMembers(t testing.TB, files map[string][]byte) *memberStore {
	t.Helper()
	members := newArchiveTestMembers(t, testLimits())
	for path, data := range files {
		if _, err := members.WriteMember(context.Background(), path, bytes.NewReader(data)); err != nil {
			t.Fatal(err)
		}
	}
	return members
}

// The worker uses the same disk-backed fake through the full staged-object port.
// The fake owns only test-directory bytes; production lifecycle has its own
// real repository and janitor qualification.
type workerArchiveStaging struct{ disk *archiveTestStaging }

func newWorkerArchiveStaging(t testing.TB) *workerArchiveStaging {
	t.Helper()
	return &workerArchiveStaging{disk: &archiveTestStaging{root: t.TempDir(), refs: map[string]string{}}}
}
func (s *workerArchiveStaging) AllocateStream(ctx context.Context, operation, profile string, source io.Reader, maximum int64) (stagedobjects.SealedReference, error) {
	if operation == "" || profile == "" {
		return stagedobjects.SealedReference{}, stagedobjects.ErrScopeDenied
	}
	return s.disk.AllocateStream(ctx, "archive-test", source, maximum)
}
func (s *workerArchiveStaging) OpenSealed(ctx context.Context, operation, profile string, ref stagedobjects.SealedReference) (io.ReadCloser, error) {
	if operation == "" || profile == "" {
		return nil, stagedobjects.ErrScopeDenied
	}
	return s.disk.OpenSealed(ctx, "archive-test", ref)
}
func (s *workerArchiveStaging) Allocate(ctx context.Context, operation, profile string, payload []byte) (stagedobjects.Reference, error) {
	ref, err := s.AllocateStream(ctx, operation, profile, bytes.NewReader(payload), 64<<20)
	return ref.Reference, err
}
func (s *workerArchiveStaging) Abandon(_ context.Context, ref stagedobjects.Reference) error {
	if name := s.disk.refs[ref.StagingID]; name != "" {
		delete(s.disk.refs, ref.StagingID)
		return os.Remove(name)
	}
	return nil
}

func minimalRequiredBundleFiles() map[string][]byte {
	files := make(map[string][]byte, len(requiredStructuredFiles))
	for _, path := range requiredStructuredFiles {
		switch path {
		case "data/incident.json":
			files[path] = []byte(`{"id":"11111111-1111-1111-1111-111111111111"}` + "\n")
		case "data/reference_pack_refs.json":
			files[path] = []byte(`{"schema_id":"reference_pack_refs.v3","sets":[],"versions":[]}` + "\n")
		default:
			files[path] = []byte{}
		}
	}
	return files
}

func withAdditionalBundleFiles(files map[string][]byte, additional map[string][]byte) map[string][]byte {
	for path, payload := range additional {
		files[path] = payload
	}
	return files
}

func replaceManifestFields(t testing.TB, bundle []byte, update func(map[string]any)) []byte {
	t.Helper()
	files := portabilitysupport.ZipFiles(t, bundle)
	var manifest map[string]any
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatalf("decode manifest: %v", err)
	}
	update(manifest)
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("encode manifest: %v", err)
	}
	files["manifest.json"] = manifestBytes
	return portabilitysupport.FilesZip(t, files)
}

func removeZipMember(t testing.TB, bundle []byte, memberPath string) []byte {
	t.Helper()
	found := false
	rewritten := portabilitysupport.RewriteZip(t, bundle, func(name string, data []byte) ([]byte, bool) {
		found = found || name == memberPath
		return data, name != memberPath
	})
	if !found {
		t.Fatalf("zip member %s not found", memberPath)
	}
	return rewritten
}

func appendZipSymlink(t testing.TB, bundle []byte, memberPath string, target string) []byte {
	t.Helper()
	return portabilitysupport.AppendZip(t, bundle, portabilitysupport.ZipMember{Name: memberPath, Data: []byte(target), Mode: os.ModeSymlink | 0o777})
}

func newTarGzip(t testing.TB, directories []string, files map[string][]byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, dir := range directories {
		if err := tw.WriteHeader(&tar.Header{Name: dir, Typeflag: tar.TypeDir, Mode: 0o700}); err != nil {
			t.Fatalf("write tar directory %s: %v", dir, err)
		}
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	for _, path := range paths {
		data := files[path]
		if err := tw.WriteHeader(&tar.Header{Name: path, Typeflag: tar.TypeReg, Mode: 0o600, Size: int64(len(data))}); err != nil {
			t.Fatalf("write tar header %s: %v", path, err)
		}
		if _, err := tw.Write(data); err != nil {
			t.Fatalf("write tar member %s: %v", path, err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatalf("close tar: %v", err)
	}
	if err := gz.Close(); err != nil {
		t.Fatalf("close gzip: %v", err)
	}
	return buf.Bytes()
}
