package incidentbundles_test

// Archives: reading and rewriting bundle members, and resealing a manifest
// after a case replaces one.

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"maps"
	"slices"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/portabilitysupport"
)

type incidentBundleManifestMirror struct {
	BundleFormat                 string                     `json:"bundle_format"`
	BundleVersion                int                        `json:"bundle_version"`
	BundleID                     string                     `json:"bundle_id"`
	IncidentID                   string                     `json:"incident_id"`
	IncidentKey                  string                     `json:"incident_key"`
	ExportedAt                   string                     `json:"exported_at"`
	SourceChangeSetHighWatermark string                     `json:"source_change_set_high_watermark"`
	HistoryMode                  string                     `json:"history_mode"`
	BlobMode                     string                     `json:"blob_mode"`
	ReferencePackMode            string                     `json:"reference_pack_mode"`
	OptionalSections             []string                   `json:"optional_sections"`
	RequiredCapabilities         []string                   `json:"required_capabilities"`
	SigningKeyID                 *string                    `json:"signing_key_id,omitempty"`
	Files                        []incidentBundleFileMirror `json:"files"`
}

type incidentBundleFileMirror struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
	Required  bool   `json:"required"`
}

func corruptZipMember(t testing.TB, bundle []byte, memberPath string) []byte {
	t.Helper()
	return replaceZipMember(t, bundle, memberPath, func(data []byte) []byte { return append(data, "corrupt\n"...) })
}

func replaceZipMember(t testing.TB, bundle []byte, memberPath string, replace func([]byte) []byte) []byte {
	t.Helper()
	found := false
	rewritten := portabilitysupport.RewriteZip(t, bundle, func(path string, data []byte) ([]byte, bool) {
		if path != memberPath {
			return data, true
		}
		found = true
		return replace(data), true
	})
	if !found {
		t.Fatalf("zip member %s not found", memberPath)
	}
	return rewritten
}

// withMember returns an independent directory. Members of the pristine export are
// immutable; each variant replaces whole payloads.
type bundleMembers map[string][]byte

func (files bundleMembers) withMember(path string, value []byte) bundleMembers {
	variant := maps.Clone(files)
	variant[path] = value
	return variant
}

func (files bundleMembers) withoutMember(path string) bundleMembers {
	variant := maps.Clone(files)
	delete(variant, path)
	return variant
}

func replaceStructuredBundleMember(
	t testing.TB,
	bundle []byte,
	memberPath string,
	replacement []byte,
) []byte {
	t.Helper()
	files := zipMemberMap(t, bundle)
	files[memberPath] = replacement
	return writeStructuredBundle(t, files)
}

// writeStructuredBundle refreshes the manifest and checksums in a case-owned directory.
func writeStructuredBundle(t testing.TB, files bundleMembers) []byte {
	t.Helper()
	var manifest incidentBundleManifestMirror
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatalf("decode manifest for structured replacement: %v", err)
	}
	paths := make([]string, 0, len(files))
	for path := range files {
		if path == "manifest.json" || strings.HasPrefix(path, "integrity/") {
			continue
		}
		paths = append(paths, path)
	}
	slices.Sort(paths)
	manifest.Files = make([]incidentBundleFileMirror, 0, len(paths))
	checksumLines := make([]string, 0, len(paths))
	for _, path := range paths {
		digest := hashHexBytes(files[path])
		manifest.Files = append(manifest.Files, incidentBundleFileMirror{
			Path:      path,
			SHA256:    "sha256:" + digest,
			SizeBytes: int64(len(files[path])),
			Required:  !strings.HasPrefix(path, "ext/"),
		})
		checksumLines = append(checksumLines, digest+"  "+path)
	}
	sourceBoundary, err := json.Marshal(manifest.Files)
	if err != nil {
		t.Fatalf("encode structured replacement boundary: %v", err)
	}
	manifest.SourceChangeSetHighWatermark = "cartulary.source_boundary.v1:" +
		hashHexBytes(sourceBoundary)
	manifestBytes, err := json.Marshal(manifest)
	if err != nil {
		t.Fatalf("encode structured replacement manifest: %v", err)
	}
	files["manifest.json"] = append(manifestBytes, '\n')
	files["integrity/checksums.sha256"] = []byte(
		strings.Join(checksumLines, "\n") + "\n",
	)
	return portabilitysupport.FilesZip(t, files)
}

func encodeNDJSONRows(t testing.TB, rows []map[string]any) []byte {
	t.Helper()
	var payload bytes.Buffer
	for _, row := range rows {
		encoded, err := json.Marshal(row)
		if err != nil {
			t.Fatalf("encode NDJSON row: %v", err)
		}
		payload.Write(encoded)
		payload.WriteByte('\n')
	}
	return payload.Bytes()
}

func zipMemberMap(t testing.TB, bundle []byte) bundleMembers {
	t.Helper()
	return portabilitysupport.ZipFiles(t, bundle)
}

func decodeNDJSONRows(t testing.TB, payload []byte) []map[string]any {
	t.Helper()
	lines := bytes.Split(bytes.TrimSpace(payload), []byte("\n"))
	rows := make([]map[string]any, 0, len(lines))
	for _, line := range lines {
		if len(bytes.TrimSpace(line)) == 0 {
			continue
		}
		var row map[string]any
		if err := json.Unmarshal(line, &row); err != nil {
			t.Fatalf("decode NDJSON row: %v", err)
		}
		rows = append(rows, row)
	}
	return rows
}

func hashHexBytes(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
