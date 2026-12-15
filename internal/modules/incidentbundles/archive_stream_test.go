package incidentbundles

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/google/uuid"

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
	return newBoundTestMembers(t, archiveBound{limits})
}

func newBoundTestMembers(t testing.TB, bound memberBound) *memberStore {
	t.Helper()
	staging := &archiveTestStaging{root: t.TempDir(), refs: map[string]string{}}
	members, err := newMemberStore("archive-test", staging, bound)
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
	directory   bool
	compressed  bool
	// sparseSize, when set, makes a TAR entry a PAX GNU sparse 0.1 member
	// whose one data fragment spans sparseSize logical bytes: equal to the
	// value's length it reads back whole, longer it reads short.
	sparseSize int
	// paxPadding, when set, adds a PAX record of that many bytes to a TAR
	// entry's extended header.
	paxPadding int
}

// sparseTestKey is written in place of "GNU.sparse.", which archive/tar's
// writer drops from caller records, and renamed in the finished stream. The
// two have the same length, so the records' length prefixes stay exact.
const sparseTestKey = "GNU.sparsX."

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
			if entry.directory {
				header.SetMode(os.ModeDir | 0700)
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
		var stream bytes.Buffer
		writer := tar.NewWriter(&stream)
		for _, entry := range entries {
			header := &tar.Header{Name: entry.name, Size: int64(len(entry.value)), Mode: 0600, Typeflag: tar.TypeReg}
			if entry.sparseSize > 0 || entry.paxPadding > 0 {
				header.Format = tar.FormatPAX
				header.PAXRecords = map[string]string{}
			}
			if entry.sparseSize > 0 {
				header.PAXRecords[sparseTestKey+"major"] = "0"
				header.PAXRecords[sparseTestKey+"minor"] = "1"
				header.PAXRecords[sparseTestKey+"numblocks"] = "1"
				header.PAXRecords[sparseTestKey+"map"] = fmt.Sprintf("0,%d", entry.sparseSize)
				header.PAXRecords[sparseTestKey+"realsize"] = fmt.Sprint(entry.sparseSize)
			}
			if entry.paxPadding > 0 {
				header.PAXRecords["cartulary.padding"] = strings.Repeat("p", entry.paxPadding)
			}
			if entry.link {
				header.Typeflag = tar.TypeSymlink
				header.Size = 0
				header.Linkname = "target"
			}
			if entry.directory {
				header.Typeflag = tar.TypeDir
				header.Size = 0
				header.Mode = 0700
			}
			if err := writer.WriteHeader(header); err != nil {
				t.Fatal(err)
			}
			if !entry.link && !entry.directory {
				if _, err := io.WriteString(writer, entry.value); err != nil {
					t.Fatal(err)
				}
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		raw := bytes.ReplaceAll(stream.Bytes(), []byte(sparseTestKey), []byte("GNU.sparse."))
		if kind != "tar.gz" {
			return raw
		}
		gz := gzip.NewWriter(&out)
		if _, err := gz.Write(raw); err != nil {
			t.Fatal(err)
		}
		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}
	}
	return out.Bytes()
}

func TestArchiveStream_Unit_AllContainersAndRejections(t *testing.T) {
	// A container exactly at the member and extracted-byte limits is admitted
	// in every format; one entry or one byte more is refused, as
	// TestArchiveStream_Unit_VerdictIgnoresEntryOrder shows.
	// Preparation admits the payload members it verified. Admission closes
	// before the final transaction, which reads only what was admitted
	// (Core 01 REQ-01-641).
	t.Run("payload admission closes before the final transaction", func(t *testing.T) {
		members := newArchiveTestMembers(t, testLimits())
		for _, path := range []string{"blobs/sha256/admitted", "blobs/sha256/late"} {
			if _, err := members.WriteMember(t.Context(), path, strings.NewReader(path)); err != nil {
				t.Fatal(err)
			}
		}
		members.Seal()
		payloads := newPayloadMembers(members)
		admitted, err := payloads.AdmitPayload(t.Context(), "blobs/sha256/admitted")
		if err != nil {
			t.Fatal(err)
		}
		if _, err := payloads.AdmitPayload(t.Context(), "blobs/sha256/absent"); !isVerificationReason(err, "missing_required_file") {
			t.Fatalf("an absent payload was admitted: %v", err)
		}
		late, _ := members.Member("blobs/sha256/late")
		payloads.closeAdmission()
		if _, err := payloads.AdmitPayload(t.Context(), late.Path); !errors.Is(err, errPayloadAdmissionClosed) {
			t.Fatalf("admission after closing returned %v", err)
		}
		if _, err := payloads.OpenPayload(t.Context(), late); !errors.Is(err, incidentportability.ErrPayloadNotAdmitted) {
			t.Fatalf("a payload never admitted opened: %v", err)
		}
		reader, err := payloads.OpenPayload(t.Context(), admitted)
		if err != nil {
			t.Fatal("an admitted payload no longer opens", err)
		}
		defer reader.Close()
		if content, err := io.ReadAll(reader); err != nil || string(content) != admitted.Path {
			t.Fatalf("admitted payload read %q: %v", content, err)
		}
	})
	t.Run("each format admits a container exactly at its limits", func(t *testing.T) {
		limits := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 2}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 5}}
		entries := []archiveTestMember{{name: "data/a", value: "abc"}, {name: "data/b", value: "de"}}
		for _, kind := range []string{"zip", "tar", "tar.gz"} {
			raw := testStreamContainer(t, kind, entries)
			members := newArchiveTestMembers(t, limits)
			if err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), limits, members); err != nil {
				t.Fatalf("%s at its limits: %v", kind, err)
			}
			if got := members.Members(); len(got) != 2 || got[0].ByteSize+got[1].ByteSize != 5 {
				t.Fatalf("%s at its limits staged %+v", kind, got)
			}
		}
	})
	// A TAR's names reach the member catalog through PAX records of up to
	// 1 MiB each. Their bytes share the control bound a ZIP's central
	// directory has, so the catalog never holds more (Core 01 REQ-01-686).
	t.Run("a TAR member catalog past its control bound", func(t *testing.T) {
		const nameBytes = 1_000_000
		entries := make([]archiveTestMember, incidentportability.MaxControlMemberBytes/nameBytes+1)
		for index := range entries {
			entries[index] = archiveTestMember{name: fmt.Sprintf("data/%0*d", nameBytes-len("data/"), index)}
		}
		raw := testStreamContainer(t, "tar", entries)
		err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), testLimits(), newArchiveTestMembers(t, testLimits()))
		if !isVerificationReason(err, "malformed_manifest") {
			t.Fatalf("%d names of %d bytes: %v, want malformed_manifest", len(entries), nameBytes, err)
		}
	})
	// archive/tar may return a name that shares the memory of its entry's
	// whole PAX block. The catalog keeps copies, so no staged member keeps
	// its block alive.
	t.Run("the TAR member catalog keeps no PAX block", func(t *testing.T) {
		const count, padding = 32, 1_000_000
		members := newArchiveTestMembers(t, testLimits())
		before := liveHeapBytes()
		func() {
			entries := make([]archiveTestMember, count)
			for index := range entries {
				// A name longer than 100 bytes travels in the PAX block.
				entries[index] = archiveTestMember{name: fmt.Sprintf("data/%0120d", index), value: "x", paxPadding: padding}
			}
			raw := testStreamContainer(t, "tar", entries)
			if err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), testLimits(), members); err != nil {
				t.Fatal(err)
			}
		}()
		if retained := liveHeapBytes() - before; retained > count*padding/4 {
			t.Fatalf("%d staged members retain %d heap bytes", count, retained)
		}
		if got := len(members.Members()); got != count {
			t.Fatalf("staged %d members, want %d", got, count)
		}
	})
	t.Run("preparation shares ceilings and confines profile paths", func(t *testing.T) {
		// Participants' preparation stores share one allowance and, past it,
		// fail the participant's limit, which the orchestrator attributes to
		// the participant's profile.
		shared := &memberBudget{bytes: 5, members: 2}
		a := newBoundTestMembers(t, &participantBudget{shared: shared, items: 10})
		b := newBoundTestMembers(t, &participantBudget{shared: shared, items: 10})
		a.pathPrefix, b.pathPrefix = "prepared/a/", "prepared/b/"
		if _, err := a.WriteMember(t.Context(), "prepared/b/foreign", bytes.NewReader(nil)); !errors.Is(err, stagedobjects.ErrScopeDenied) {
			t.Fatal("foreign preparation path admitted")
		}
		if _, err := a.WriteMember(t.Context(), "prepared/a/first", bytes.NewBufferString("12345")); err != nil {
			t.Fatal(err)
		}
		if _, err := b.WriteMember(t.Context(), "prepared/b/overflow", bytes.NewBufferString("6")); !errors.Is(err, ErrPortabilityLimit) {
			t.Fatalf("aggregate preparation byte limit: %v", err)
		}
		if _, err := b.WriteMember(t.Context(), "prepared/b/empty", bytes.NewReader(nil)); err != nil {
			t.Fatal(err)
		}
		if _, err := a.WriteMember(t.Context(), "prepared/a/third", bytes.NewReader(nil)); !errors.Is(err, ErrPortabilityLimit) {
			t.Fatalf("aggregate preparation member limit: %v", err)
		}
		if shared.bytes != 0 || shared.members != 0 {
			t.Fatal("preparation accounting changed")
		}
		a.Seal()
		if _, err := a.WriteMember(t.Context(), "prepared/a/after", bytes.NewReader(nil)); !errors.Is(err, stagedobjects.ErrScopeDenied) {
			t.Fatal("sealed preparation accepted writes")
		}
	})
	t.Run("a store derived from the archive keeps the archive reasons", func(t *testing.T) {
		core := newArchiveTestMembers(t, Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 2}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 5}})
		core.pathPrefix = "prepared/core/"
		write := func(path, body string) error {
			_, err := core.WriteMember(t.Context(), path, strings.NewReader(body))
			return err
		}
		reason := func(err error) string {
			var verdict *verificationError
			if errors.As(err, &verdict) {
				return verdict.ReasonCode
			}
			return fmt.Sprint(err)
		}
		if err := write("prepared/core/first", "1234"); err != nil {
			t.Fatal(err)
		}
		if got := reason(write("prepared/core/over", "12")); got != "archive_extracted_bytes_exceeded" {
			t.Fatalf("core preparation past the extracted ceiling = %s", got)
		}
		if err := write("prepared/core/second", "5"); err != nil {
			t.Fatalf("core preparation exactly at both ceilings: %v", err)
		}
		if got := reason(write("prepared/core/third", "")); got != "archive_member_count_exceeded" {
			t.Fatalf("core preparation past the member ceiling = %s", got)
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
					err := stageBundleArchive(t.Context(), source, size, testLimits(), newArchiveTestMembers(t, testLimits()))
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
				ratioLimits := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 2, MaxMembers: 10000}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30}}
				members := newArchiveTestMembers(t, ratioLimits)
				err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), ratioLimits, members)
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
					err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), tc.limits, members)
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
	t.Run("zip_layout", func(t *testing.T) {
		// Admission accepts only the exporter's ZIP layout, so archive/zip
		// walks the directory admission counted. Each crafted layout is one
		// archive/zip would read differently, and admission must refuse it
		// before archive/zip runs: the post-read count check reports
		// malformed_manifest instead.
		valid := testStreamContainer(t, "zip", []archiveTestMember{{name: "data/value.ndjson", value: "{\"value\":1}\n"}})
		endOffset := len(valid) - 22
		directoryBytes := int(binary.LittleEndian.Uint32(valid[endOffset+12:]))
		directoryOffset := int(binary.LittleEndian.Uint32(valid[endOffset+16:]))
		if directoryOffset+directoryBytes != endOffset {
			t.Fatal("the exporter's own layout changed")
		}
		withComment := func(comment []byte) []byte {
			raw := slices.Clone(valid)
			binary.LittleEndian.PutUint16(raw[endOffset+20:], uint16(len(comment)))
			return append(raw, comment...)
		}
		// An end record inside the real one's comment, whose own empty comment
		// fits: archive/zip takes it and reads the directory it names.
		inner := make([]byte, 22)
		binary.LittleEndian.PutUint32(inner, 0x06054b50)
		// Headers past the declared directory: the end record declares the
		// one real header and its bytes, and 65,536 more headers follow it.
		// archive/zip reads headers until the first non-header and compares
		// the count only modulo 65,536.
		extra := make([]byte, 0, 65536*47)
		for range 65536 {
			header := make([]byte, 47)
			binary.LittleEndian.PutUint32(header, 0x02014b50)
			binary.LittleEndian.PutUint16(header[28:], 1)
			header[46] = 'x'
			extra = append(extra, header...)
		}
		trailing := slices.Concat(valid[:endOffset], extra, valid[endOffset:])
		gap := slices.Concat(valid[:endOffset], make([]byte, 8), valid[endOffset:])
		leading := slices.Concat([]byte("PK\x07\x08"), make([]byte, 60), valid)
		for _, tc := range []struct {
			name string
			raw  []byte
		}{
			{"comment", withComment([]byte("note"))},
			{"end record inside the comment", withComment(append(slices.Clone(inner), 0))},
			{"headers past the declared directory", trailing},
			{"gap before the end record", gap},
			{"leading data", leading},
		} {
			t.Run(tc.name, func(t *testing.T) {
				err := stageBundleArchive(t.Context(), bytes.NewReader(tc.raw), int64(len(tc.raw)), testLimits(), newArchiveTestMembers(t, testLimits()))
				if !isVerificationReason(err, "unsupported_member_type") {
					t.Fatalf("layout admission: %v, want unsupported_member_type", err)
				}
			})
		}
		t.Run("zip64", func(t *testing.T) {
			// 65,535 entries make archive/zip's writer add the ZIP64 end
			// record and locator.
			var out bytes.Buffer
			writer := zip.NewWriter(&out)
			for i := range 65535 {
				if _, err := writer.CreateHeader(&zip.FileHeader{Name: strconv.Itoa(i), Method: zip.Store}); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			raw := out.Bytes()
			limits := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 65535}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30}}
			count, err := admitZIPDirectory(bytes.NewReader(raw), int64(len(raw)), limits)
			if err != nil || count != 65535 {
				t.Fatalf("ZIP64 admission = %d, %v", count, err)
			}
			archive, err := zip.NewReader(bytes.NewReader(raw), int64(len(raw)))
			if err != nil || len(archive.File) != count {
				t.Fatalf("archive/zip read %v entries: %v", len(archive.File), err)
			}
			// Bytes between the ZIP64 end record and its locator: the locator
			// still names the record, and archive/zip still reads it.
			locator := len(raw) - 22 - 20
			apart := slices.Concat(raw[:locator], make([]byte, 8), raw[locator:])
			if _, err := admitZIPDirectory(bytes.NewReader(apart), int64(len(apart)), limits); !isVerificationReason(err, "unsupported_member_type") {
				t.Fatalf("separated ZIP64 records: %v, want unsupported_member_type", err)
			}
		})
	})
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

// TestArchiveStream_Unit_VerdictIgnoresEntryOrder proves Core 01
// REQ-01-642 and Core 04 AC-503 for the container stage: every order of a
// container's entries gives one reason. Limits come before entry defects, and
// of the entry defects the one at the smallest path is reported.
func TestArchiveStream_Unit_VerdictIgnoresEntryOrder(t *testing.T) {
	unsafe := archiveTestMember{name: "../escape", value: "x"}
	laterUnsafe := archiveTestMember{name: "data/z/../escape", value: "x"}
	link := archiveTestMember{name: "data/link", link: true}
	linkAtValue := archiveTestMember{name: "data/value", link: true}
	value := archiveTestMember{name: "data/value", value: "a"}
	repeat := archiveTestMember{name: "data/value", value: "b"}
	valid := archiveTestMember{name: "data/ok", value: "ok"}
	large := archiveTestMember{name: "data/large", value: "123456"}
	twoMembers := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 2}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 64 << 30}}
	fiveBytes := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 10000}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 5}}
	both := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 2}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 5}}
	cases := []struct {
		name    string
		entries []archiveTestMember
		limits  Limits
		// reasons maps a container kind to its reason; "" is every kind's.
		reasons map[string]string
	}{
		{"an unsafe path at a smaller path than a link", []archiveTestMember{unsafe, link, valid}, testLimits(), map[string]string{"": "invalid_member_path"}},
		{"a link at a smaller path than an unsafe path", []archiveTestMember{link, laterUnsafe, valid}, testLimits(), map[string]string{"": "unsupported_member_type"}},
		{"a link at a smaller path than a repeat", []archiveTestMember{link, value, repeat}, testLimits(), map[string]string{"": "unsupported_member_type"}},
		{"a type defect before a repeat at one path", []archiveTestMember{linkAtValue, value, valid}, testLimits(), map[string]string{"": "unsupported_member_type"}},
		{"the member count before an entry defect", []archiveTestMember{link, valid, value}, twoMembers, map[string]string{"": "archive_member_count_exceeded"}},
		{"the extracted bytes before an entry defect", []archiveTestMember{link, large, valid}, fiveBytes, map[string]string{"": "archive_extracted_bytes_exceeded"}},
		// A ZIP declares its count before its sizes; a TAR declares each size
		// as its stream reaches the entry.
		{"each format's limit order", []archiveTestMember{large, valid, value}, both, map[string]string{"zip": "archive_member_count_exceeded", "tar": "archive_extracted_bytes_exceeded", "tar.gz": "archive_extracted_bytes_exceeded"}},
	}
	for _, kind := range []string{"zip", "tar", "tar.gz"} {
		for _, tc := range cases {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				want, ok := tc.reasons[kind]
				if !ok {
					want = tc.reasons[""]
				}
				for _, order := range entryOrders(len(tc.entries)) {
					entries := make([]archiveTestMember, 0, len(order))
					for _, index := range order {
						entries = append(entries, tc.entries[index])
					}
					raw := testStreamContainer(t, kind, entries)
					err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), tc.limits, newArchiveTestMembers(t, tc.limits))
					if !isVerificationReason(err, want) {
						t.Fatalf("entry order %v: %v, want %s", order, err, want)
					}
				}
			})
		}
	}
	t.Run("tar.gz/the stream's end before an entry defect", func(t *testing.T) {
		raw := append(testStreamContainer(t, "tar.gz", []archiveTestMember{value, repeat}), "trailing"...)
		err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), testLimits(), newArchiveTestMembers(t, testLimits()))
		if !isVerificationReason(err, "unsupported_member_type") {
			t.Fatalf("trailing bytes after a repeat: %v, want unsupported_member_type", err)
		}
	})
	// archive/tar reads a PAX GNU sparse member as a regular file and raises
	// its data faults only when the member is read. Refused by its records, a
	// sparse member that reads whole is a type defect, and one that reads
	// short is the same defect at its path whether or not an entry with a
	// defect at a larger path comes first.
	whole := archiveTestMember{name: "data/sparse", value: "abc", sparseSize: 3}
	short := archiveTestMember{name: "data/sparse", value: "abc", sparseSize: 9}
	laterLink := archiveTestMember{name: "data/z", link: true}
	for _, kind := range []string{"tar", "tar.gz"} {
		for _, tc := range []struct {
			name    string
			entries []archiveTestMember
		}{
			{"a sparse member that reads whole", []archiveTestMember{whole, valid}},
			{"a sparse member that reads short, with a later link", []archiveTestMember{short, laterLink, valid}},
		} {
			t.Run(kind+"/"+tc.name, func(t *testing.T) {
				for _, order := range entryOrders(len(tc.entries)) {
					entries := make([]archiveTestMember, 0, len(order))
					for _, index := range order {
						entries = append(entries, tc.entries[index])
					}
					raw := testStreamContainer(t, kind, entries)
					err := stageBundleArchive(t.Context(), bytes.NewReader(raw), int64(len(raw)), testLimits(), newArchiveTestMembers(t, testLimits()))
					if !isVerificationReason(err, "unsupported_member_type") {
						t.Fatalf("entry order %v: %v, want unsupported_member_type", order, err)
					}
				}
			})
		}
	}
}

// entryOrders returns every order of n entries.
func entryOrders(n int) [][]int {
	if n == 0 {
		return [][]int{{}}
	}
	var orders [][]int
	for _, shorter := range entryOrders(n - 1) {
		for at := 0; at <= len(shorter); at++ {
			order := append(append(append([]int{}, shorter[:at]...), n-1), shorter[at:]...)
			orders = append(orders, order)
		}
	}
	return orders
}

// TestArchiveStream_Unit_StreamStopsAtItsReadBound proves that a TAR read on
// past the member limit stops at the read bound, which no admissible
// container of its size reaches, and reports the byte ceiling: an endless
// stream of empty entries is read no further than that bound.
func TestArchiveStream_Unit_StreamStopsAtItsReadBound(t *testing.T) {
	limits := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 100, MaxMembers: 2}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024}}
	reader, writer := io.Pipe()
	done := make(chan struct{})
	go func() {
		defer close(done)
		archive := tar.NewWriter(writer)
		for index := 0; ; index++ {
			if err := archive.WriteHeader(&tar.Header{Name: fmt.Sprintf("data/fill-%d", index), Mode: 0600, Typeflag: tar.TypeReg}); err != nil {
				return
			}
		}
	}()
	const containerSize = int64(1) << 40
	source := &countingArchiveReader{source: reader}
	err := stageTAR(t.Context(), source, containerSize, limits, newArchiveTestMembers(t, limits), nil)
	_ = reader.CloseWithError(io.ErrClosedPipe)
	<-done
	bound := newContainerEntries(limits, containerSize).readBound()
	if !isVerificationReason(err, "archive_extracted_bytes_exceeded") || source.read > bound {
		t.Fatalf("endless stream: %v after %d bytes, want the byte ceiling within %d", err, source.read, bound)
	}
}

type countingArchiveReader struct {
	source io.Reader
	read   int64
}

func (r *countingArchiveReader) Read(p []byte) (int, error) {
	n, err := r.source.Read(p)
	r.read += int64(n)
	return n, err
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
	if err := stageBundleArchive(t.Context(), archive, stat.Size(), testLimits(), imported); err != nil {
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
			// The server computed the digest at receipt, so a staged upload
			// unlike it is a storage fault, not a verdict on the bundle.
			if !errors.Is(err, errStagedDigestMismatch) {
				t.Fatalf("invalid upload returned %v", err)
			}
			if code := classifyFailure(importJob, uuid.Nil, err, timedCoordinatorFake{}).completion.ErrorSummary.Code; code != "internal_error" {
				t.Fatalf("staged digest mismatch classified as %s", code)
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
		err := stageBundleArchive(context.Background(), bytes.NewReader(nil), 0, testLimits(), newArchiveTestMembers(t, testLimits()))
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

// liveHeapBytes is the heap still reachable after a full collection.
func liveHeapBytes() int64 {
	runtime.GC()
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return int64(stats.HeapAlloc)
}
