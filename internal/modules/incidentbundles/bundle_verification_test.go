package incidentbundles

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

func TestBundleManifestChecksumDeterministic_Unit(t *testing.T) {
	requireClosedRequiredSourceFileRegistry(t)

	files := minimalRequiredBundleFiles()
	files["data/records.ndjson"] = []byte("{}\n")
	files["data/artifacts.ndjson"] = []byte("{\"record_id\":\"33333333-3333-4333-8333-333333333333\"}\n")
	first, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:             "22222222-2222-2222-2222-222222222222",
		IncidentID:           "11111111-1111-1111-1111-111111111111",
		IncidentKey:          "INC-1",
		ExportedAt:           "2026-05-25T00:00:00Z",
		ReferencePackMode:    referencePackModeRefsOnly,
		OptionalSections:     []string{},
		RequiredCapabilities: []string{},
	}, files)
	if err != nil {
		t.Fatalf("buildBundleArchive first: %v", err)
	}
	secondFiles := minimalRequiredBundleFiles()
	secondFiles["data/records.ndjson"] = []byte("{}\n")
	secondFiles["data/artifacts.ndjson"] = []byte("{\"record_id\":\"33333333-3333-4333-8333-333333333333\"}\n")
	second, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:             "22222222-2222-2222-2222-222222222222",
		IncidentID:           "11111111-1111-1111-1111-111111111111",
		IncidentKey:          "INC-1",
		ExportedAt:           "2026-05-25T00:00:00Z",
		ReferencePackMode:    referencePackModeRefsOnly,
		OptionalSections:     []string{},
		RequiredCapabilities: []string{},
	}, secondFiles)
	if err != nil {
		t.Fatalf("buildBundleArchive second: %v", err)
	}
	if !bytes.Equal(archiveBytes(t, first), archiveBytes(t, second)) {
		t.Fatal("repeated construction from the same fixture changed archive bytes")
	}
	archiveFiles := portabilitysupport.ZipFiles(t, archiveBytes(t, first))
	manifestBytes := archiveFiles["manifest.json"]
	decoder := json.NewDecoder(bytes.NewReader(manifestBytes))
	decoder.UseNumber()
	var manifestValue map[string]any
	if err := decoder.Decode(&manifestValue); err != nil {
		t.Fatal(err)
	}
	// This independently orders the ASCII-key fixture, including nested file
	// objects. It is a byte-format oracle, not an expected semantic manifest.
	orderedBytes, err := json.Marshal(manifestValue)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(manifestBytes, append(orderedBytes, '\n')) {
		t.Fatal("manifest object keys must be lexicographically ordered with one final LF")
	}
	manifestDigest := sha256.Sum256(manifestBytes)
	if first.ManifestSHA256 != fmt.Sprintf("%x", manifestDigest) {
		t.Fatal("manifest digest does not bind the emitted bytes")
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		paths = append(paths, path)
	}
	slices.Sort(paths)
	wantFiles := make([]manifestFile, 0, len(paths))
	wantChecksums := make([]string, 0, len(paths))
	for _, path := range paths {
		payload := files[path]
		digest := fmt.Sprintf("%x", sha256.Sum256(payload))
		wantFiles = append(wantFiles, manifestFile{Path: path, SHA256: "sha256:" + digest, SizeBytes: int64(len(payload)), Required: true})
		wantChecksums = append(wantChecksums, digest+"  "+path)
	}
	var emittedManifest bundleManifest
	if err := json.Unmarshal(manifestBytes, &emittedManifest); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(first.Manifest.Files, wantFiles) || !slices.Equal(emittedManifest.Files, wantFiles) {
		t.Fatalf("returned and emitted inventories must exactly describe fixture bytes:\nreturned %#v\nemitted %#v\nwant %#v", first.Manifest.Files, emittedManifest.Files, wantFiles)
	}
	if string(archiveFiles["integrity/checksums.sha256"]) != strings.Join(wantChecksums, "\n")+"\n" {
		t.Fatal("emitted checksums must exactly describe the sorted fixture inventory")
	}
	if first.Manifest.BundleVersion != 8 {
		t.Fatalf("manifest bundle_version must be numeric 8, got %#v", first.Manifest.BundleVersion)
	}
	if !regexp.MustCompile(`^cartulary\.source_boundary\.v1:[0-9a-f]{64}$`).MatchString(first.Manifest.SourceChangeSetHighWatermark) {
		t.Fatalf("manifest must expose the exact source-boundary token form: %q", first.Manifest.SourceChangeSetHighWatermark)
	}
}

func requireClosedRequiredSourceFileRegistry(t testing.TB) {
	t.Helper()

	files := minimalRequiredBundleFiles()
	delete(files, "data/parties.ndjson")
	_, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "55555555-5555-5555-5555-555555555555",
		IncidentID:        "11111111-1111-1111-1111-111111111111",
		IncidentKey:       "INC-1",
		ExportedAt:        "2026-05-25T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, files)
	if err == nil || !strings.Contains(err.Error(), "data/parties.ndjson is required") {
		t.Fatalf("buildBundleArchive must reject missing required source files, got %v", err)
	}
	files = minimalRequiredBundleFiles()
	delete(files, "data/saved_views.ndjson")
	_, err = buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "55555555-5555-5555-5555-555555555556",
		IncidentID:        "11111111-1111-1111-1111-111111111111",
		IncidentKey:       "INC-1",
		ExportedAt:        "2026-05-25T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, files)
	if err == nil || !strings.Contains(err.Error(), "data/saved_views.ndjson is required") {
		t.Fatalf("buildBundleArchive must reject missing saved views source file, got %v", err)
	}
}

func TestVerifyBundleRejectsUnsafeAndCapabilityFailures_Unit(t *testing.T) {
	unsafe := portabilitysupport.FilesZip(t, map[string][]byte{"../manifest.json": []byte("{}")})
	_, err := verifyBundleBytes(t, verificationBytesInput{
		Bundle: unsafe,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024}},
	})
	if !isVerificationReason(err, "invalid_member_path") {
		t.Fatalf("unsafe path reason mismatch: %v", err)
	}

	files := minimalRequiredBundleFiles()
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:             "22222222-2222-2222-2222-222222222222",
		IncidentID:           "11111111-1111-1111-1111-111111111111",
		IncidentKey:          "INC-1",
		ExportedAt:           "2026-05-25T00:00:00Z",
		ReferencePackMode:    referencePackModeRefsOnly,
		RequiredCapabilities: []string{"snapshots"},
	}, files)
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: archiveBytes(t, bundle),
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !errors.Is(err, errExtensionCapabilityNotSupported) {
		t.Fatalf("required capability reason mismatch: %v", err)
	}

	validBundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "33333333-3333-3333-3333-333333333333",
		IncidentID:        "11111111-1111-1111-1111-111111111111",
		IncidentKey:       "INC-1",
		ExportedAt:        "2026-05-25T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, files)
	if err != nil {
		t.Fatalf("buildBundleArchive valid bundle: %v", err)
	}
	t.Run("original source namespace reaches owner admission", func(t *testing.T) {
		original := []byte("source header\noriginal source record\n")
		sourcePath := fmt.Sprintf("sources/sha256/%x", sha256.Sum256(original))
		sourceFiles := minimalRequiredBundleFiles()
		sourceFiles[sourcePath] = original
		withSource, err := buildFixtureBundleArchive(t, manifestInput{
			BundleID: "33333333-3333-3333-3333-333333333333", IncidentID: "11111111-1111-1111-1111-111111111111",
			IncidentKey: "INC-1", ExportedAt: "2026-05-25T00:00:00Z", ReferencePackMode: referencePackModeRefsOnly,
		}, sourceFiles)
		if err != nil {
			t.Fatal(err)
		}
		verified, err := verifyBundleBytes(t, verificationBytesInput{Bundle: archiveBytes(t, withSource), Limits: testLimits()})
		if err != nil {
			t.Fatalf("archive gate rejected the owned original-source namespace: %v", err)
		}
		actual, err := incidentportability.ReadControl(t.Context(), verified.Members, sourcePath, int64(len(original)))
		if err != nil || !bytes.Equal(actual, original) {
			t.Fatalf("verified original source = %q, error=%v", actual, err)
		}
	})
	t.Run("several defects report the first in path order", func(t *testing.T) {
		// Each bundle has two defects whose reasons differ. Verification
		// must report the first in path order every time: 64 runs make a
		// reason chosen by map iteration all but certain to vary.
		logical := portabilitysupport.ZipFiles(t, archiveBytes(t, validBundle))
		listed, err := parseChecksumInventory(string(logical["integrity/checksums.sha256"]))
		if err != nil {
			t.Fatal(err)
		}
		bundleWith := func(files map[string][]byte, listed map[string]string) map[string][]byte {
			var inventory strings.Builder
			for _, path := range slices.Sorted(maps.Keys(listed)) {
				fmt.Fprintf(&inventory, "%s  %s\n", listed[path], path)
			}
			files["integrity/checksums.sha256"] = []byte(inventory.String())
			return files
		}
		// A blob named for another digest, and a tampered record member.
		blob := []byte("blob")
		blobDigest := fmt.Sprintf("%x", sha256.Sum256(blob))
		misnamed := "blobs/sha256/" + strings.Repeat("0", 64)
		tampered := maps.Clone(logical)
		tampered[misnamed] = blob
		tampered["data/records.ndjson"] = append(slices.Clone(logical["data/records.ndjson"]), "{}\n"...)
		tamperedListed := maps.Clone(listed)
		tamperedListed[misnamed] = blobDigest
		// A listed blob and a listed source, both absent.
		absentListed := maps.Clone(listed)
		absentListed["blobs/sha256/"+blobDigest] = blobDigest
		absentListed["sources/sha256/"+blobDigest] = blobDigest
		for _, tc := range []struct {
			name   string
			files  map[string][]byte
			listed map[string]string
			reason string
		}{
			{"misnamed blob before tampered member", tampered, tamperedListed, "blob_hash_mismatch"},
			{"absent blob before absent source", maps.Clone(logical), absentListed, "missing_required_blob"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				for run := range 64 {
					members := fixtureMembers(t, bundleWith(maps.Clone(tc.files), tc.listed))
					members.Seal()
					if _, err := verifyBundle(t.Context(), members); !isVerificationReason(err, tc.reason) {
						t.Fatalf("run %d: %v, want %s", run, err, tc.reason)
					}
				}
			})
		}
	})
	for _, unexpectedPath := range []string{"extra.json", "blobs/extra.bin", "sources/extra.bin", "integrity/extra.sha256"} {
		t.Run("unknown logical member/"+unexpectedPath, func(t *testing.T) {
			var malformed []byte
			if strings.HasPrefix(unexpectedPath, "integrity/") {
				malformed = portabilitysupport.AppendZipFile(t, archiveBytes(t, validBundle), unexpectedPath, []byte("extra"))
			} else {
				unexpectedFiles := minimalRequiredBundleFiles()
				unexpectedFiles[unexpectedPath] = []byte("extra")
				withUnknownMember, buildErr := buildFixtureBundleArchive(t, manifestInput{
					BundleID: "33333333-3333-3333-3333-333333333333", IncidentID: "11111111-1111-1111-1111-111111111111",
					IncidentKey: "INC-1", ExportedAt: "2026-05-25T00:00:00Z", ReferencePackMode: referencePackModeRefsOnly,
				}, unexpectedFiles)
				if buildErr != nil {
					t.Fatal(buildErr)
				}
				malformed = archiveBytes(t, withUnknownMember)
			}
			_, verifyErr := verifyBundleBytes(t, verificationBytesInput{Bundle: malformed, Limits: testLimits()})
			if !isVerificationReason(verifyErr, "malformed_manifest") {
				t.Fatalf("unknown logical member was admitted: %v", verifyErr)
			}
		})
	}
	for name, token := range map[string]string{
		"empty digest":     "cartulary.source_boundary.v1:",
		"short digest":     "cartulary.source_boundary.v1:" + strings.Repeat("a", 63),
		"long digest":      "cartulary.source_boundary.v1:" + strings.Repeat("a", 65),
		"non-hex digest":   "cartulary.source_boundary.v1:" + strings.Repeat("g", 64),
		"uppercase digest": "cartulary.source_boundary.v1:" + strings.Repeat("A", 64),
		"trailing space":   "cartulary.source_boundary.v1:" + strings.Repeat("a", 64) + " ",
	} {
		t.Run("malformed source boundary/"+name, func(t *testing.T) {
			malformed := replaceManifestFields(t, archiveBytes(t, validBundle), func(manifest map[string]any) {
				manifest["source_change_set_high_watermark"] = token
			})
			_, verifyErr := verifyBundleBytes(t, verificationBytesInput{Bundle: malformed, Limits: testLimits()})
			if !isVerificationReason(verifyErr, "malformed_manifest") {
				t.Fatalf("invalid source-boundary token was admitted: %v", verifyErr)
			}
		})
	}
	for _, conflicting := range []bool{false, true} {
		t.Run(fmt.Sprintf("duplicate_checksum_path/conflicting=%t", conflicting), func(t *testing.T) {
			members := portabilitysupport.ZipFiles(t, archiveBytes(t, validBundle))
			inventory := string(members["integrity/checksums.sha256"])
			firstLine, _, _ := strings.Cut(inventory, "\n")
			if conflicting {
				_, memberPath, _ := strings.Cut(firstLine, "  ")
				firstLine = strings.Repeat("0", 64) + "  " + memberPath
			}
			members["integrity/checksums.sha256"] = []byte(firstLine + "\n" + inventory)
			_, verifyErr := verifyBundleBytes(t, verificationBytesInput{
				Bundle: portabilitysupport.FilesZip(t, members),
				Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
			})
			if !isVerificationReason(verifyErr, "checksum_mismatch") {
				t.Fatalf("duplicate checksum paths must fail before digest overwrite: %v", verifyErr)
			}
		})
	}
	missingRequired := removeZipMember(t, archiveBytes(t, validBundle), "data/records.ndjson")
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: missingRequired,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "missing_required_file") {
		t.Fatalf("missing required file reason mismatch: %v", err)
	}

	withZipDirectories := portabilitysupport.AppendZipFile(t, portabilitysupport.AppendZipFile(t, archiveBytes(t, validBundle), "data/", nil), "integrity/", nil)
	if _, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: withZipDirectories,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	}); err != nil {
		t.Fatalf("safe ZIP directory members must be ignored as structural entries: %v", err)
	}
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: withZipDirectories,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: int64(len(portabilitysupport.ZipFiles(t, archiveBytes(t, validBundle))) + 1), MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "archive_member_count_exceeded") {
		t.Fatalf("ZIP directory entries must count against member limits: %v", err)
	}
	unsafeDirectory := portabilitysupport.AppendZipFile(t, archiveBytes(t, validBundle), "../data/", nil)
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: unsafeDirectory,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "invalid_member_path") {
		t.Fatalf("unsafe ZIP directory reason mismatch: %v", err)
	}
	unsupportedZipMember := appendZipSymlink(t, archiveBytes(t, validBundle), "data/member-link", "manifest.json")
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: unsupportedZipMember,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "unsupported_member_type") {
		t.Fatalf("unsupported ZIP member reason mismatch: %v", err)
	}
	withTarDirectories := testStreamContainer(t, "tar.gz", archiveMembers([]string{"data", "integrity/"}, portabilitysupport.ZipFiles(t, archiveBytes(t, validBundle))))
	if _, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: withTarDirectories,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	}); err != nil {
		t.Fatalf("safe TAR directory members must be ignored as structural entries: %v", err)
	}
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: withTarDirectories,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: int64(len(portabilitysupport.ZipFiles(t, archiveBytes(t, validBundle))) + 1), MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "archive_member_count_exceeded") {
		t.Fatalf("TAR directory entries must count against member limits: %v", err)
	}

	withSignature := portabilitysupport.AppendZipFile(t, archiveBytes(t, validBundle), "integrity/signature.ed25519", []byte("not-a-supported-signature"))
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: withSignature,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "signature_mismatch") {
		t.Fatalf("signature reason mismatch: %v", err)
	}

	malformedMode := replaceManifestFields(t, archiveBytes(t, validBundle), func(manifest map[string]any) {
		manifest["reference_pack_mode"] = "floating"
	})
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: malformedMode,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "malformed_manifest") {
		t.Fatalf("invalid reference_pack_mode reason mismatch: %v", err)
	}

	malformedOptionalSection := replaceManifestFields(t, archiveBytes(t, validBundle), func(manifest map[string]any) {
		manifest["optional_sections"] = []any{"unknown_section"}
	})
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: malformedOptionalSection,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "malformed_manifest") {
		t.Fatalf("unknown optional_sections token reason mismatch: %v", err)
	}

	unsupportedRequired := replaceManifestFields(t, archiveBytes(t, validBundle), func(manifest map[string]any) {
		manifest["required_capabilities"] = []any{"snapshots"}
	})
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: unsupportedRequired,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !errors.Is(err, errExtensionCapabilityNotSupported) {
		t.Fatalf("unsupported required capability reason mismatch: %v", err)
	}
	malformedRequired := replaceManifestFields(t, archiveBytes(t, validBundle), func(manifest map[string]any) {
		manifest["required_capabilities"] = []any{1}
	})
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: malformedRequired,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "malformed_manifest") {
		t.Fatalf("structurally invalid required capability reason mismatch: %v", err)
	}
	capabilityFiles := portabilitysupport.ZipFiles(t, unsupportedRequired)
	capabilityFiles["data/records.ndjson"] = append(capabilityFiles["data/records.ndjson"], []byte("{}\n")...)
	capabilityWithBadChecksum := portabilitysupport.FilesZip(t, capabilityFiles)
	_, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: capabilityWithBadChecksum,
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	})
	if !isVerificationReason(err, "checksum_mismatch") {
		t.Fatalf("archive integrity must precede capability rejection: %v", err)
	}

	withKnownOptionalSection, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:             "44444444-4444-4444-4444-444444444444",
		IncidentID:           "11111111-1111-1111-1111-111111111111",
		IncidentKey:          "INC-1",
		ExportedAt:           "2026-05-25T00:00:00Z",
		ReferencePackMode:    referencePackModeRefsOnly,
		OptionalSections:     []string{"snapshots"},
		RequiredCapabilities: []string{},
	}, withAdditionalBundleFiles(minimalRequiredBundleFiles(), map[string][]byte{
		"ext/snapshots/snapshot.json": []byte(`{"snapshot_id":"snap-1"}` + "\n"),
	}))
	if err != nil {
		t.Fatalf("buildBundleArchive optional section: %v", err)
	}
	if _, err = verifyBundleBytes(t, verificationBytesInput{
		Bundle: archiveBytes(t, withKnownOptionalSection),
		Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
	}); err != nil {
		t.Fatalf("known unsupported optional embedded section must not block core verification: %v", err)
	}
}

func TestVerifyBundleRejectsMalformedManifestVersion_Unit(t *testing.T) {
	files := minimalRequiredBundleFiles()
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "22222222-2222-4222-8222-222222222222",
		IncidentID:        "11111111-1111-4111-8111-111111111111",
		IncidentKey:       "INC-VERSION-MALFORMED",
		ExportedAt:        "2026-07-27T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, files)
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	cases := map[string]func(map[string]any){
		"omitted":     func(manifest map[string]any) { delete(manifest, "bundle_version") },
		"null":        func(manifest map[string]any) { manifest["bundle_version"] = nil },
		"string":      func(manifest map[string]any) { manifest["bundle_version"] = "3" },
		"non_integer": func(manifest map[string]any) { manifest["bundle_version"] = 3.5 },
	}
	for name, mutate := range cases {
		t.Run(name, func(t *testing.T) {
			_, verifyErr := verifyBundleBytes(t, verificationBytesInput{
				Bundle: replaceManifestFields(t, archiveBytes(t, bundle), mutate),
				Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
			})
			if !isVerificationReason(verifyErr, "malformed_manifest") {
				t.Fatalf("version form must fail as malformed_manifest, got %v", verifyErr)
			}
		})
	}
}

// TestVerifyBundleAdmitsOnlyTheClosedManifest_Unit proves Core 01 REQ-01-433
// and AC-675: the manifest is a closed object with one form per member.
func TestVerifyBundleAdmitsOnlyTheClosedManifest_Unit(t *testing.T) {
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "22222222-2222-4222-8222-222222222222",
		IncidentID:        "11111111-1111-4111-8111-111111111111",
		IncidentKey:       "INC-CLOSED-MANIFEST",
		ExportedAt:        "2026-07-27T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, minimalRequiredBundleFiles())
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	valid := archiveBytes(t, bundle)
	limits := Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}}
	verify := func(t *testing.T, archive []byte) error {
		t.Helper()
		_, verifyErr := verifyBundleBytes(t, verificationBytesInput{Bundle: archive, Limits: limits})
		return verifyErr
	}
	withManifestBytes := func(t *testing.T, edit func([]byte) []byte) []byte {
		t.Helper()
		files := portabilitysupport.ZipFiles(t, valid)
		files["manifest.json"] = edit(bytes.Clone(files["manifest.json"]))
		return portabilitysupport.FilesZip(t, files)
	}
	if err := verify(t, valid); err != nil {
		t.Fatalf("the exported manifest form must verify: %v", err)
	}
	t.Run("a nonzero fractional second in export's form verifies", func(t *testing.T) {
		fractional := replaceManifestFields(t, valid, func(manifest map[string]any) { manifest["exported_at"] = "2026-07-27T00:00:00.1234Z" })
		if err := verify(t, fractional); err != nil {
			t.Fatalf("export's fractional timestamp form was refused: %v", err)
		}
	})
	malformed := map[string]func(map[string]any){
		"unknown member":           func(manifest map[string]any) { manifest["exported_by"] = "someone" },
		"signing key named":        func(manifest map[string]any) { manifest["signing_key_id"] = "key-1" },
		"member absent":            func(manifest map[string]any) { delete(manifest, "history_mode") },
		"incident key absent":      func(manifest map[string]any) { delete(manifest, "incident_key") },
		"incident key not text":    func(manifest map[string]any) { manifest["incident_key"] = 7 },
		"bundle id uppercase":      func(manifest map[string]any) { manifest["bundle_id"] = "22222222-2222-4222-8222-22222222222A" },
		"bundle id unhyphenated":   func(manifest map[string]any) { manifest["bundle_id"] = "22222222222242228222222222222222" },
		"bundle id nil":            func(manifest map[string]any) { manifest["bundle_id"] = "00000000-0000-0000-0000-000000000000" },
		"bundle id braced":         func(manifest map[string]any) { manifest["bundle_id"] = "{22222222-2222-4222-8222-222222222222}" },
		"incident id not a uuid":   func(manifest map[string]any) { manifest["incident_id"] = "incident-1" },
		"exported at offset":       func(manifest map[string]any) { manifest["exported_at"] = "2026-07-27T00:00:00+00:00" },
		"exported at nonzero zone": func(manifest map[string]any) { manifest["exported_at"] = "2026-07-27T01:00:00+01:00" },
		"exported at zero fraction": func(manifest map[string]any) {
			manifest["exported_at"] = "2026-07-27T00:00:00.000Z"
		},
		"exported at trailing zero": func(manifest map[string]any) { manifest["exported_at"] = "2026-07-27T00:00:00.10Z" },
		"exported at no zone":       func(manifest map[string]any) { manifest["exported_at"] = "2026-07-27T00:00:00" },
		"files entry extra member": func(manifest map[string]any) {
			manifest["files"].([]any)[0].(map[string]any)["mode"] = "0644"
		},
		"files entry member absent": func(manifest map[string]any) {
			delete(manifest["files"].([]any)[0].(map[string]any), "required")
		},
		"files entry not an object": func(manifest map[string]any) {
			manifest["files"] = append(manifest["files"].([]any), "data/extra.json")
		},
		"files entry size fractional": func(manifest map[string]any) {
			manifest["files"].([]any)[0].(map[string]any)["size_bytes"] = 1.5
		},
		"files entry size negative": func(manifest map[string]any) {
			manifest["files"].([]any)[0].(map[string]any)["size_bytes"] = -1
		},
		"optional section null":    func(manifest map[string]any) { manifest["optional_sections"] = []any{nil} },
		"required capability null": func(manifest map[string]any) { manifest["required_capabilities"] = []any{nil} },
	}
	for _, member := range manifestMembers {
		malformed["null "+member] = func(manifest map[string]any) { manifest[member] = nil }
	}
	for _, member := range manifestFileMembers {
		malformed["null files entry "+member] = func(manifest map[string]any) {
			manifest["files"].([]any)[0].(map[string]any)[member] = nil
		}
	}
	for name, mutate := range malformed {
		t.Run("malformed/"+name, func(t *testing.T) {
			if err := verify(t, replaceManifestFields(t, valid, mutate)); !isVerificationReason(err, "malformed_manifest") {
				t.Fatalf("manifest form was admitted or misreported: %v", err)
			}
		})
	}
	for name, edit := range map[string]func([]byte) []byte{
		"repeated member": func(manifest []byte) []byte {
			return append([]byte(`{"history_mode":"full",`), manifest[1:]...)
		},
		"repeated files entry member": func(manifest []byte) []byte {
			return bytes.Replace(manifest, []byte(`"required":`), []byte(`"required":true,"required":`), 1)
		},
		"invalid utf-8": func(manifest []byte) []byte {
			return bytes.Replace(manifest, []byte(`"INC-CLOSED-MANIFEST"`), []byte("\"INC-\xff\""), 1)
		},
		"two documents": func(manifest []byte) []byte { return append(manifest, []byte("{}")...) },
	} {
		t.Run("malformed/"+name, func(t *testing.T) {
			if err := verify(t, withManifestBytes(t, edit)); !isVerificationReason(err, "malformed_manifest") {
				t.Fatalf("manifest bytes were admitted or misreported: %v", err)
			}
		})
	}
	t.Run("a later version reports its version before its members", func(t *testing.T) {
		later := replaceManifestFields(t, valid, func(manifest map[string]any) {
			manifest["bundle_version"] = 9
			manifest["signing_key_id"] = "key-1"
			delete(manifest, "history_mode")
		})
		if err := verify(t, later); !isVerificationReason(err, "unsupported_bundle_version") {
			t.Fatalf("later version = %v, want unsupported_bundle_version", err)
		}
	})
	t.Run("null where a zero value would match the archive", func(t *testing.T) {
		// Decoded as Go zero values, required: null on an ext/ entry reads as
		// false and size_bytes: null on an empty member as 0, both the true
		// values, so only the null rule refuses them (Core 01 REQ-01-433).
		withSnapshot, err := buildFixtureBundleArchive(t, manifestInput{
			BundleID: "22222222-2222-4222-8222-222222222222", IncidentID: "11111111-1111-4111-8111-111111111111",
			IncidentKey: "INC-CLOSED-MANIFEST", ExportedAt: "2026-07-27T00:00:00Z",
			ReferencePackMode: referencePackModeRefsOnly, OptionalSections: []string{"snapshots"},
		}, withAdditionalBundleFiles(minimalRequiredBundleFiles(), map[string][]byte{
			"ext/snapshots/snapshot.json": []byte(`{"snapshot_id":"snap-1"}` + "\n"),
		}))
		if err != nil {
			t.Fatalf("buildBundleArchive: %v", err)
		}
		archive := archiveBytes(t, withSnapshot)
		if err := verify(t, archive); err != nil {
			t.Fatalf("the exported manifest form must verify: %v", err)
		}
		for name, match := range map[string]func(map[string]any) (string, bool){
			"required on an ext entry": func(entry map[string]any) (string, bool) {
				return "required", strings.HasPrefix(entry["path"].(string), "ext/")
			},
			"size of an empty member": func(entry map[string]any) (string, bool) {
				return "size_bytes", entry["size_bytes"] == float64(0)
			},
		} {
			t.Run(name, func(t *testing.T) {
				nulled := 0
				mutated := replaceManifestFields(t, archive, func(manifest map[string]any) {
					for _, item := range manifest["files"].([]any) {
						entry := item.(map[string]any)
						if member, ok := match(entry); ok && nulled == 0 {
							entry[member] = nil
							nulled++
						}
					}
				})
				if nulled != 1 {
					t.Fatalf("fixture has no entry for %s", name)
				}
				if err := verify(t, mutated); !isVerificationReason(err, "malformed_manifest") {
					t.Fatalf("null %s was admitted or misreported: %v", name, err)
				}
			})
		}
	})
	// The capability and version rules decide before any other member
	// wherever they sit in the manifest's bytes.
	for name, tc := range map[string]struct{ manifest, want string }{
		"a later version after a malformed body": {
			manifest: `{"required_capabilities":[],"incident_key":null,"files":7,"optional_sections":[null],"exported_by":{},"bundle_version":9}`,
			want:     "unsupported_bundle_version",
		},
		"malformed capabilities after a later version": {
			manifest: `{"bundle_version":9,"files":[],"required_capabilities":[null]}`,
			want:     "malformed_manifest",
		},
		"a version in text after the body": {
			manifest: `{"required_capabilities":[],"files":[],"bundle_version":"9"}`,
			want:     "malformed_manifest",
		},
		"capabilities absent": {
			manifest: `{"bundle_version":9}`,
			want:     "malformed_manifest",
		},
	} {
		t.Run("precedence/"+name, func(t *testing.T) {
			archive := withManifestBytes(t, func([]byte) []byte { return []byte(tc.manifest) })
			if err := verify(t, archive); !isVerificationReason(err, tc.want) {
				t.Fatalf("manifest %s = %v, want %s", tc.manifest, err, tc.want)
			}
		})
	}
	t.Run("decoding holds only the members version 8 defines", func(t *testing.T) {
		// Values a manifest may not carry are read and dropped: an unknown
		// member and files[] entries past the archive's member count leave
		// nothing behind, so the decoder's memory is bounded by its limits,
		// not by the manifest's bytes.
		const maxFiles, elements = 4, 1 << 18
		var manifest bytes.Buffer
		manifest.WriteString(`{"required_capabilities":[],"bundle_version":8,"exported_by":[`)
		manifest.WriteString(strings.Repeat(`{},`, elements-1) + `{}],"files":[`)
		manifest.WriteString(strings.Repeat(`{},`, elements-1) + `{}]}`)
		var decoder *manifestDecoder
		allocations := testing.AllocsPerRun(1, func() {
			tokens := json.NewDecoder(bytes.NewReader(manifest.Bytes()))
			tokens.UseNumber()
			decoder = &manifestDecoder{tokens: tokens, maxFiles: maxFiles, members: map[string]struct{}{}}
			if err := decoder.decode(); err != nil {
				t.Fatalf("decode: %v", err)
			}
		})
		if len(decoder.manifest.Files) != maxFiles || !decoder.misshapen {
			t.Fatalf("decoder kept %d files[] entries (misshapen %t), want %d and misshapen", len(decoder.manifest.Files), decoder.misshapen, maxFiles)
		}
		if allocations > 1024 {
			t.Fatalf("decoding %d dropped values made %.0f allocations, want at most 1024", 2*elements, allocations)
		}
		if _, _, err := decodeManifest(manifest.Bytes(), maxFiles); !isVerificationReason(err, "malformed_manifest") {
			t.Fatalf("manifest past its limits = %v, want malformed_manifest", err)
		}
	})
}

// TestVerifyBundleAdmitsOnlyTheChecksumLineForm_Unit proves Core 01
// REQ-01-436 and AC-675: the checksum inventory has one line form.
func TestVerifyBundleAdmitsOnlyTheChecksumLineForm_Unit(t *testing.T) {
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "22222222-2222-4222-8222-222222222222",
		IncidentID:        "11111111-1111-4111-8111-111111111111",
		IncidentKey:       "INC-CHECKSUM-FORM",
		ExportedAt:        "2026-07-27T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, minimalRequiredBundleFiles())
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	valid := archiveBytes(t, bundle)
	inventory := portabilitysupport.ZipFiles(t, valid)["integrity/checksums.sha256"]
	if !bytes.HasSuffix(inventory, []byte("\n")) || bytes.Contains(inventory, []byte("\n\n")) {
		t.Fatalf("export's checksum inventory is not in the line form: %q", inventory)
	}
	firstDigest := string(inventory[:64])
	for name, form := range map[string][]byte{
		"no final line feed":      bytes.TrimSuffix(inventory, []byte("\n")),
		"carriage returns":        bytes.ReplaceAll(inventory, []byte("\n"), []byte("\r\n")),
		"blank line":              bytes.Replace(inventory, []byte("\n"), []byte("\n\n"), 1),
		"trailing blank line":     append(bytes.Clone(inventory), '\n'),
		"leading blank line":      append([]byte("\n"), inventory...),
		"uppercase digest":        bytes.Replace(inventory, []byte(firstDigest), []byte(strings.ToUpper(firstDigest)), 1),
		"one separating space":    bytes.Replace(inventory, []byte(firstDigest+"  "), []byte(firstDigest+" "), 1),
		"three separating spaces": bytes.Replace(inventory, []byte(firstDigest+"  "), []byte(firstDigest+"   "), 1),
		"leading space":           append([]byte(" "), inventory...),
		"empty path":              append(bytes.Clone(inventory), []byte(firstDigest+"  \n")...),
		"empty inventory":         {},
	} {
		t.Run(name, func(t *testing.T) {
			files := portabilitysupport.ZipFiles(t, valid)
			files["integrity/checksums.sha256"] = form
			_, verifyErr := verifyBundleBytes(t, verificationBytesInput{
				Bundle: portabilitysupport.FilesZip(t, files),
				Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
			})
			if !isVerificationReason(verifyErr, "checksum_mismatch") {
				t.Fatalf("checksum form was admitted or misreported: %v", verifyErr)
			}
		})
	}
}

func TestVerifyBundleRejectsUnsupportedAndMixedTimelineVersions_Unit(t *testing.T) {
	bundle, err := buildFixtureBundleArchive(t, manifestInput{
		BundleID:          "22222222-2222-4222-8222-222222222223",
		IncidentID:        "11111111-1111-4111-8111-111111111111",
		IncidentKey:       "INC-VERSION-CLOSED",
		ExportedAt:        "2026-07-27T00:00:00Z",
		ReferencePackMode: referencePackModeRefsOnly,
	}, minimalRequiredBundleFiles())
	if err != nil {
		t.Fatalf("buildBundleArchive: %v", err)
	}
	for _, version := range []int{8} {
		original := replaceManifestFields(t, archiveBytes(t, bundle), func(manifest map[string]any) { manifest["bundle_version"] = version })
		verified, err := verifyBundleBytes(t, verificationBytesInput{Bundle: original, Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}}})
		if err != nil || verified.Manifest.BundleVersion != version {
			t.Fatalf("original version %d integrity admission: %v", version, err)
		}
	}

	for _, version := range []int{1, 2, 3, 4, 5, 6, 7, 9} {
		t.Run(fmt.Sprintf("unsupported_version_%d", version), func(t *testing.T) {
			unsupported := replaceManifestFields(t, archiveBytes(t, bundle), func(manifest map[string]any) {
				manifest["bundle_version"] = version
			})
			if _, verifyErr := verifyBundleBytes(t, verificationBytesInput{
				Bundle: unsupported,
				Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
			}); !isVerificationReason(verifyErr, "unsupported_bundle_version") {
				t.Fatalf("unsupported integer version %d reason mismatch: %v", version, verifyErr)
			}
		})
	}

	for name, additionalPaths := range map[string][]string{
		"retired timeline profile": {"data/timeline_time_conversion_profiles.ndjson"},
		"retired timeline records": {"data/timeline_events.ndjson"},
		"both retired paths":       {"data/timeline_time_conversion_profiles.ndjson", "data/timeline_events.ndjson"},
		"unknown core member":      {"data/unknown.ndjson"},
	} {
		t.Run(name, func(t *testing.T) {
			mixedFiles := portabilitysupport.ZipFiles(t, archiveBytes(t, bundle))
			for _, path := range additionalPaths {
				mixedFiles[path] = []byte{}
			}
			if _, verifyErr := verifyBundleBytes(t, verificationBytesInput{
				Bundle: portabilitysupport.FilesZip(t, mixedFiles),
				Limits: Limits{Archives: ArchiveLimits{MaxMembers: 100, MaxCompressionRatio: 100}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1024 * 1024}},
			}); !isVerificationReason(verifyErr, "malformed_manifest") {
				t.Fatalf("closed path classification mismatch: %v", verifyErr)
			}
		})
	}
}

func TestCompressionRatioBoundaryUsesThresholdComparison_Unit(t *testing.T) {
	limits := Limits{Archives: ArchiveLimits{MaxCompressionRatio: 3, MaxMembers: 10}, IncidentBundles: IncidentBundleLimits{MaxExtractedBytes: 1 << 20}}
	entries := newContainerEntries(limits, 100)
	if err := entries.addEntry(300); err != nil {
		t.Fatalf("exact compression ratio limit must pass: %v", err)
	}
	if err := entries.addEntry(1); !isVerificationReason(err, "archive_compression_ratio_exceeded") {
		t.Fatalf("one byte over compression ratio limit reason mismatch: %v", err)
	}
	// The lower ceiling is the one any order crosses first; on a tie the
	// extracted-byte ceiling's reason is reported.
	limits.IncidentBundles.MaxExtractedBytes = 300
	if err := newContainerEntries(limits, 100).addEntry(301); !isVerificationReason(err, "archive_extracted_bytes_exceeded") {
		t.Fatalf("tied ceilings reason mismatch: %v", err)
	}
	limits.IncidentBundles.MaxExtractedBytes = 299
	if err := newContainerEntries(limits, 100).addEntry(300); !isVerificationReason(err, "archive_extracted_bytes_exceeded") {
		t.Fatalf("lower extracted-byte ceiling reason mismatch: %v", err)
	}
}

func isVerificationReason(err error, reason string) bool {
	if err == nil {
		return false
	}
	verificationErr, ok := err.(*verificationError)
	return ok && verificationErr.ReasonCode == reason
}
