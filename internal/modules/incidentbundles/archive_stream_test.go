package incidentbundles

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/stagedobjects"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

// Disk-backed test staging exercises the archive boundary without hiding an
// archive-sized buffer in a fake. Staged-object lifecycle has its own tests.
type archiveTestStaging struct {
	root string
	next int
	refs map[string]string
}

func newArchiveTestMembers(t testing.TB, limits Limits) *memberStore {
	t.Helper()
	staging := &archiveTestStaging{root: t.TempDir(), refs: map[string]string{}}
	members, err := newMemberStore("archive-test", staging, limits)
	if err != nil {
		t.Fatal(err)
	}
	return members
}
func (s *archiveTestStaging) AllocateStream(ctx context.Context, operation string, source io.Reader, maximum int64) (stagedobjects.SealedReference, error) {
	if operation != "archive-test" {
		return stagedobjects.SealedReference{}, stagedobjects.ErrScopeDenied
	}
	s.next++
	id := fmt.Sprint(s.next)
	name := filepath.Join(s.root, id)
	file, err := os.Create(name)
	if err != nil {
		return stagedobjects.SealedReference{}, err
	}
	digest := sha256.New()
	n, err := io.CopyBuffer(io.MultiWriter(file, digest), io.LimitReader(source, maximum+1), make([]byte, 32*1024))
	closeErr := file.Close()
	if err != nil {
		return stagedobjects.SealedReference{}, err
	}
	if closeErr != nil {
		return stagedobjects.SealedReference{}, closeErr
	}
	if n > maximum {
		return stagedobjects.SealedReference{}, stagedobjects.NewFailure(stagedobjects.FailureIntegrity, "member_bytes_exceeded", nil)
	}
	s.refs[id] = name
	return stagedobjects.SealedReference{Reference: stagedobjects.Reference{StagingID: id}, ContentBinding: stagedobjects.ContentBinding{ByteSize: n, SHA256: hex.EncodeToString(digest.Sum(nil))}}, ctx.Err()
}
func (s *archiveTestStaging) OpenSealed(_ context.Context, operation string, ref stagedobjects.SealedReference) (io.ReadCloser, error) {
	if operation != "archive-test" || s.refs[ref.StagingID] == "" {
		return nil, stagedobjects.ErrScopeDenied
	}
	return os.Open(s.refs[ref.StagingID])
}

type archiveTestMember struct {
	name, value string
	link        bool
	compressed  bool
}

func testStreamContainer(t testing.TB, kind string, entries []archiveTestMember) []byte {
	t.Helper()
	var out bytes.Buffer
	if kind == "zip" {
		writer := zip.NewWriter(&out)
		for _, entry := range entries {
			header := &zip.FileHeader{Name: entry.name, Method: zip.Store}
			if entry.compressed {
				header.Method = zip.Deflate
			}
			if entry.link {
				header.SetMode(os.ModeSymlink | 0600)
			}
			destination, err := writer.CreateHeader(header)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(destination, entry.value); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
	} else {
		var destination io.Writer = &out
		var gz *gzip.Writer
		if kind == "tar.gz" {
			gz = gzip.NewWriter(&out)
			destination = gz
		}
		writer := tar.NewWriter(destination)
		for _, entry := range entries {
			header := &tar.Header{Name: entry.name, Size: int64(len(entry.value)), Mode: 0600, Typeflag: tar.TypeReg}
			if entry.link {
				header.Typeflag = tar.TypeSymlink
				header.Size = 0
				header.Linkname = "target"
			}
			if err := writer.WriteHeader(header); err != nil {
				t.Fatal(err)
			}
			if !entry.link {
				if _, err := io.WriteString(writer, entry.value); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if gz != nil {
			if err := gz.Close(); err != nil {
				t.Fatal(err)
			}
		}
	}
	return out.Bytes()
}

func TestArchiveStream_Unit_AllContainersAndRejections(t *testing.T) {
	t.Run("preparation shares ceilings and confines profile paths", func(t *testing.T) {
		budget := &memberBudget{bytes: 5, members: 2}
		a, b := newArchiveTestMembers(t, testLimits()), newArchiveTestMembers(t, testLimits())
		a.sharedBudget, b.sharedBudget = budget, budget
		a.pathPrefix, b.pathPrefix = "prepared/a/", "prepared/b/"
		if _, err := a.WriteMember(t.Context(), "prepared/b/foreign", bytes.NewReader(nil)); !errors.Is(err, stagedobjects.ErrScopeDenied) {
			t.Fatal("foreign preparation path admitted")
		}
		if _, err := a.WriteMember(t.Context(), "prepared/a/first", bytes.NewBufferString("12345")); err != nil {
			t.Fatal(err)
		}
		if _, err := b.WriteMember(t.Context(), "prepared/b/overflow", bytes.NewBufferString("6")); err == nil {
			t.Fatal("aggregate preparation byte limit bypassed")
		}
		if _, err := b.WriteMember(t.Context(), "prepared/b/empty", bytes.NewReader(nil)); err != nil {
			t.Fatal(err)
		}
		if _, err := a.WriteMember(t.Context(), "prepared/a/third", bytes.NewReader(nil)); err == nil {
			t.Fatal("aggregate preparation member limit bypassed")
		}
		if budget.bytes != 0 || budget.members != 0 {
			t.Fatal("preparation accounting changed")
		}
		a.Seal()
		if _, err := a.WriteMember(t.Context(), "prepared/a/after", bytes.NewReader(nil)); !errors.Is(err, stagedobjects.ErrScopeDenied) {
			t.Fatal("sealed preparation accepted writes")
		}
	})
	base, err := buildFixtureBundleArchive(t, manifestInput{BundleID: "33333333-3333-4333-8333-333333333333", IncidentID: "11111111-1111-4111-8111-111111111111", IncidentKey: "CONTAINERS", ExportedAt: "2026-10-03T00:00:00Z", ReferencePackMode: referencePackModeRefsOnly}, minimalRequiredBundleFiles())
	if err != nil {
		t.Fatal(err)
	}
	logical := portabilitysupport.ZipFiles(t, archiveBytes(t, base))
	for _, kind := range []string{"zip", "tar", "tar.gz"} {
		t.Run(kind, func(t *testing.T) {
			for _, variant := range []struct{ name, reason string }{{"valid_bundle", ""}, {"missing_member", "missing_required_file"}, {"tampered_member", "checksum_mismatch"}, {"undeclared_member", "malformed_manifest"}} {
				t.Run(variant.name, func(t *testing.T) {
					paths := make([]string, 0, len(logical))
					for name := range logical {
						paths = append(paths, name)
					}
					sort.Strings(paths)
					entries := make([]archiveTestMember, 0, len(paths)+1)
					for _, name := range paths {
						if variant.name == "missing_member" && name == "data/records.ndjson" {
							continue
						}
						value := string(logical[name])
						if variant.name == "tampered_member" && name == "data/records.ndjson" {
							value += "{}\n"
						}
						entries = append(entries, archiveTestMember{name: name, value: value})
					}
					if variant.name == "undeclared_member" {
						entries = append(entries, archiveTestMember{name: "data/undeclared.ndjson", value: "{}\n"})
					}
					_, err := verifyBundleBytes(t, verificationBytesInput{Bundle: testStreamContainer(t, kind, entries), Limits: testLimits()})
					if variant.reason == "" {
						if err != nil {
							t.Fatal(err)
						}
					} else if !isVerificationReason(err, variant.reason) {
						t.Fatalf("logical member rejection: %v, want %s", err, variant.reason)
					}
				})
			}
			t.Run("staged read fault is operational", func(t *testing.T) {
				// A failure to read the staged upload is a storage fault. No
				// decoder may turn it into a verdict on the submitted bundle.
				// The member outgrows the 64 KiB ZIP tail read, so faults also
				// reach the member headers and data after directory admission.
				var content strings.Builder
				for line := 0; content.Len() < 192*1024; line++ {
					digest := sha256.Sum256([]byte(fmt.Sprint(line)))
					content.WriteString(hex.EncodeToString(digest[:]) + "\n")
				}
				raw := testStreamContainer(t, kind, []archiveTestMember{{name: "data/value.ndjson", value: content.String(), compressed: true}})
				size := int64(len(raw))
				fault := errors.New("staged storage read failed")
				reached := 0
				// Every 512-byte block, the bytes of the first member header and
				// the container's last byte.
				faultOffsets := []int64{4, 16, 40, size - 1}
				for offset := int64(0); offset < size; offset += 512 {
					faultOffsets = append(faultOffsets, offset)
				}
				for _, faultAt := range faultOffsets {
					source := faultingReaderAt{data: raw, faultAt: faultAt, fault: fault}
					err := stageBundleArchive(t.Context(), source, size, newArchiveTestMembers(t, testLimits()))
					var verdict *verificationError
					if errors.As(err, &verdict) {
						t.Fatalf("read fault at %d of %d reported as verdict %q: %v", faultAt, size, verdict.ReasonCode, err)
					}
					if err != nil && !errors.Is(err, fault) {
						t.Fatalf("read fault at %d of %d lost its cause: %v", faultAt, size, err)
					}
					if err != nil {
						reached++
					}
				}
				if reached == 0 {
					t.Fatal("no read fault reached staging")
				}
				digest := sha256.Sum256(raw)
				err := verifyStagedArchiveDigest(t.Context(), faultingReaderAt{data: raw, faultAt: size / 2, fault: fault}, size, hex.EncodeToString(digest[:]))
				var verdict *verificationError
				if !errors.Is(err, fault) || errors.As(err, &verdict) {
					t.Fatalf("digest read fault = %v, want the operational cause", err)
				}
			})
			t.Run("compression_limit", func(t *testing.T) {
				raw := testStreamContainer(t, kind, []archiveTestMember{{name: "data/large", value: strings.Repeat("z", 128*1024), compressed: true}})
				members := newArchiveTestMembers(t, Limits{Archives: ArchiveLimits{MaxCompressionRatio: 2, MaxMembers: 10000}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30}})
				err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), members)
				if kind == "tar" {
					if err != nil {
						t.Fatal(err)
					}
					return
				}
				if !isVerificationReason(err, "archive_compression_ratio_exceeded") {
					t.Fatalf("compression admission: %v", err)
				}
			})
			for _, tc := range []struct {
				name    string
				entries []archiveTestMember
				limits  Limits
				reason  string
			}{
				{"valid", []archiveTestMember{{name: "data/value.ndjson", value: "{\"value\":1}\n"}}, testLimits(), ""},
				{"traversal", []archiveTestMember{{name: "../escape", value: "x"}}, testLimits(), "invalid_member_path"},
				{"link", []archiveTestMember{{name: "data/link", link: true}}, testLimits(), "unsupported_member_type"},
				{"duplicate", []archiveTestMember{{name: "data/value", value: "a"}, {name: "data/value", value: "b"}}, testLimits(), "malformed_manifest"},
				{"extracted bytes", []archiveTestMember{{name: "data/value", value: "123456"}}, Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 10000}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 5}}, "archive_extracted_bytes_exceeded"},
				{"member count", []archiveTestMember{{name: "a", value: "a"}, {name: "b", value: "b"}}, Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 1}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30}}, "archive_member_count_exceeded"},
			} {
				t.Run(tc.name, func(t *testing.T) {
					raw := testStreamContainer(t, kind, tc.entries)
					members := newArchiveTestMembers(t, tc.limits)
					err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), members)
					if tc.reason != "" {
						var failure *verificationError
						if !errors.As(err, &failure) || failure.ReasonCode != tc.reason {
							t.Fatalf("rejection: %v, want %s", err, tc.reason)
						}
						return
					}
					if err != nil {
						t.Fatal(err)
					}
					members.Seal()
					got, err := readControl(t.Context(), members, "data/value.ndjson")
					if err != nil || string(got) != tc.entries[0].value {
						t.Fatalf("retained bytes %q: %v", got, err)
					}
					if _, err := members.WriteMember(t.Context(), "later", bytes.NewReader(nil)); err == nil {
						t.Fatal("sealed catalog was mutable")
					}
				})
			}
		})
	}
}

type boundedZeroSource struct {
	remaining   int64
	maximumRead int
}

func (s *boundedZeroSource) Read(p []byte) (int, error) {
	if len(p) > s.maximumRead {
		s.maximumRead = len(p)
	}
	if s.remaining == 0 {
		return 0, io.EOF
	}
	n := min(int64(len(p)), s.remaining)
	clear(p[:n])
	s.remaining -= n
	return int(n), nil
}

func TestArchiveStream_Unit_BulkExceedsControlCeiling(t *testing.T) {
	const size = 65 * 1024 * 1024
	original := newArchiveTestMembers(t, testLimits())
	source := &boundedZeroSource{remaining: size}
	member, err := original.WriteMember(t.Context(), "blobs/bulk", source)
	if err != nil {
		t.Fatal(err)
	}
	original.Seal()
	archive, err := os.CreateTemp(t.TempDir(), "bundle-*.zip")
	if err != nil {
		t.Fatal(err)
	}
	defer archive.Close()
	if err := writeZIPMembers(t.Context(), archive, original); err != nil {
		t.Fatal(err)
	}
	stat, err := archive.Stat()
	if err != nil {
		t.Fatal(err)
	}
	imported := newArchiveTestMembers(t, testLimits())
	if err := stageBundleArchive(t.Context(), archive, stat.Size(), imported); err != nil {
		t.Fatal(err)
	}
	// Independent SHA-256 of exactly 65 MiB of zero bytes.
	wantMember := incidentportability.Member{Path: "blobs/bulk", ByteSize: size, SHA256: "25631f11bd18756ec0029380ec886af0c8824dc6b2706bbdb1d9451c7cf45f42"}
	if member != wantMember || !slices.Equal(imported.Members(), []incidentportability.Member{wantMember}) {
		t.Fatalf("original=%+v imported=%+v want=%+v", member, imported.Members(), wantMember)
	}
	reader, opened, err := imported.OpenMember(t.Context(), "blobs/bulk")
	if err != nil {
		t.Fatal(err)
	}
	defer reader.Close()
	actualDigest := sha256.New()
	if n, err := io.CopyBuffer(actualDigest, reader, make([]byte, 32<<10)); err != nil || n != size || opened != wantMember || hex.EncodeToString(actualDigest.Sum(nil)) != wantMember.SHA256 {
		t.Fatalf("imported bytes=%d member=%+v digest=%x error=%v", n, opened, actualDigest.Sum(nil), err)
	}
	if source.maximumRead > 32*1024 {
		t.Fatal("bulk stream read an unbounded buffer")
	}
	if _, err := readControl(t.Context(), imported, "blobs/bulk"); err == nil {
		t.Fatal("bulk member admitted as control metadata")
	}
}

func TestArchiveStream_Unit_AdmittedUploadDigest(t *testing.T) {
	data := []byte("immutable admitted archive bytes")
	digest := fmt.Sprintf("%x", sha256.Sum256(data))
	for _, tc := range []struct {
		name   string
		data   []byte
		size   int64
		digest string
		valid  bool
	}{
		{"exact", data, int64(len(data)), digest, true},
		{"replacement", []byte("otherwise valid replacement"), 27, digest, false},
		{"truncated", data[:len(data)-1], int64(len(data)), digest, false},
		{"missing digest", data, int64(len(data)), "", false},
		{"extended size", data, int64(len(data) + 1), digest, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := verifyStagedArchiveDigest(context.Background(), bytes.NewReader(tc.data), tc.size, tc.digest)
			if tc.valid {
				if err != nil {
					t.Fatal(err)
				}
				return
			}
			var failure *verificationError
			if !errors.As(err, &failure) || failure.ReasonCode != "checksum_mismatch" {
				t.Fatalf("invalid upload returned %v", err)
			}
		})
	}
	t.Run("empty upload", func(t *testing.T) {
		// An empty upload matches its admitted digest. Staging then finds no
		// member, so the verdict names the missing files, not the checksum.
		empty := fmt.Sprintf("%x", sha256.Sum256(nil))
		if err := verifyStagedArchiveDigest(context.Background(), bytes.NewReader(nil), 0, empty); err != nil {
			t.Fatalf("empty upload digest: %v", err)
		}
		err := stageBundleArchive(context.Background(), bytes.NewReader(nil), 0, newArchiveTestMembers(t, testLimits()))
		var failure *verificationError
		if !errors.As(err, &failure) || failure.ReasonCode != "missing_required_file" {
			t.Fatalf("empty upload staging returned %v, want missing_required_file", err)
		}
	})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := verifyStagedArchiveDigest(ctx, bytes.NewReader(data), int64(len(data)), digest); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancellation: %v", err)
	}
}

// faultingReaderAt is a staged upload with one unreadable byte, faultAt. A
// read that covers it returns the bytes before it and fault; every other
// read succeeds.
type faultingReaderAt struct {
	data    []byte
	faultAt int64
	fault   error
}

func (r faultingReaderAt) ReadAt(p []byte, offset int64) (int, error) {
	if offset >= int64(len(r.data)) {
		return 0, io.EOF
	}
	end := min(offset+int64(len(p)), int64(len(r.data)))
	if offset <= r.faultAt && r.faultAt < end {
		return copy(p, r.data[offset:r.faultAt]), r.fault
	}
	n := copy(p, r.data[offset:end])
	if n < len(p) {
		return n, io.EOF
	}
	return n, nil
}
