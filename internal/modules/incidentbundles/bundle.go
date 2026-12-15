package incidentbundles

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

const (
	bundleFormat              = "cartulary.incident_bundle"
	bundleVersion             = 8
	sourceBoundaryTokenPrefix = "cartulary.source_boundary.v1:"
)

var incidentBundleOptionalSectionTokens = map[string]struct{}{
	"reference_packs": {},
	"snapshots":       {},
}

// requiredStructuredFiles is the closed set of structured files a current
// bundle must contain. It is the only copy: RequiredStructuredPathsByVersion
// publishes it to catalog composition.
var requiredStructuredFiles = []string{
	"data/incident.json",
	"data/actors.ndjson",
	"data/committed_sources.ndjson",
	"data/committed_source_records.ndjson",
	"data/records.ndjson",
	"data/timeline_time_profiles.ndjson",
	"data/timeline_records.ndjson",
	"data/timeline_source_provenance.ndjson",
	"data/parties.ndjson",
	"data/entity_mentions.ndjson",
	"data/hosts.ndjson",
	"data/identities.ndjson",
	"data/entity_preserved_identifiers.ndjson",
	"data/entity_aliases.ndjson",
	"data/indicators.ndjson",
	"data/indicator_observations.ndjson",
	"data/indicator_state_intervals.ndjson",
	"data/artifacts.ndjson",
	"data/artifact_findings.ndjson",
	"data/artifact_investigative_queries.ndjson",
	"data/artifact_forensic_keywords.ndjson",
	"data/handoff_risk_refs.ndjson",
	"data/task_requests.ndjson",
	"data/decisions.ndjson",
	"data/evidence_records.ndjson",
	"data/evidence_custody_events.ndjson",
	"data/object_blobs.ndjson",
	"data/compromise_assessments.ndjson",
	"data/record_links.ndjson",
	"data/tags.ndjson",
	"data/record_tags.ndjson",
	"data/change_sets.ndjson",
	"data/change_set_mutations.ndjson",
	"data/record_revisions.ndjson",
	"data/saved_views.ndjson",
	"data/reference_pack_refs.json",
}

type manifestInput struct {
	BundleID             string
	IncidentID           string
	IncidentKey          string
	ExportedAt           string
	ReferencePackMode    string
	OptionalSections     []string
	RequiredCapabilities []string
}

// bundleArchive is a built bundle's sealed members and manifest. It holds no
// context: whoever writes it passes the context of the phase that writes.
type bundleArchive struct {
	members        incidentportability.MemberReader
	ManifestSHA256 string
	Manifest       bundleManifest
}

type bundleManifest struct {
	BundleFormat                 string         `json:"bundle_format"`
	BundleVersion                int            `json:"bundle_version"`
	BundleID                     string         `json:"bundle_id"`
	IncidentID                   string         `json:"incident_id"`
	IncidentKey                  string         `json:"incident_key"`
	ExportedAt                   string         `json:"exported_at"`
	SourceChangeSetHighWatermark string         `json:"source_change_set_high_watermark"`
	HistoryMode                  string         `json:"history_mode"`
	BlobMode                     string         `json:"blob_mode"`
	ReferencePackMode            string         `json:"reference_pack_mode"`
	OptionalSections             []string       `json:"optional_sections"`
	RequiredCapabilities         []string       `json:"required_capabilities"`
	Files                        []manifestFile `json:"files"`
}

type manifestFile struct {
	Path      string `json:"path"`
	SHA256    string `json:"sha256"`
	SizeBytes int64  `json:"size_bytes"`
	Required  bool   `json:"required"`
}

var errExtensionCapabilityNotSupported = errors.New("extension_capability_not_supported")

type verifiedBundle struct {
	Manifest       bundleManifest
	ManifestSHA256 string
	Members        incidentportability.MemberReader
}

type verificationError struct {
	ReasonCode     string
	SourceFamilyID string
	InvariantID    string
}

func (e *verificationError) Error() string {
	return "incident bundle verification failed: " + e.ReasonCode
}

// archiveControlMembers counts the members buildBundleArchive adds after every
// other: manifest.json and integrity/checksums.sha256.
const archiveControlMembers = 2

func buildBundleArchive(ctx context.Context, input manifestInput, members *memberStore) (bundleArchive, error) {
	for _, required := range requiredStructuredFiles {
		if _, ok := members.members[required]; !ok {
			return bundleArchive{}, fmt.Errorf("%s is required", required)
		}
	}
	manifestFiles := make([]manifestFile, 0, len(members.members))
	checksumLines := make([]string, 0, len(members.members))
	for _, member := range members.Members() {
		if member.Path == "manifest.json" || strings.HasPrefix(member.Path, "integrity/") {
			return bundleArchive{}, &verificationError{ReasonCode: "malformed_manifest"}
		}
		manifestFiles = append(manifestFiles, manifestFile{Path: member.Path, SHA256: "sha256:" + member.SHA256, SizeBytes: member.ByteSize, Required: !strings.HasPrefix(member.Path, "ext/")})
		checksumLines = append(checksumLines, member.SHA256+"  "+member.Path)
	}
	boundary := sha256.New()
	_, _ = io.WriteString(boundary, "[")
	boundaryBytes := int64(2)
	checksumBytes := int64(0)
	for index, file := range manifestFiles {
		encodedFile, err := json.Marshal(file)
		if err != nil {
			return bundleArchive{}, err
		}
		if index > 0 {
			_, _ = io.WriteString(boundary, ",")
			boundaryBytes++
		}
		boundaryBytes += int64(len(encodedFile))
		checksumBytes += int64(64 + 2 + len(file.Path) + 1)
		if boundaryBytes > incidentportability.MaxControlMemberBytes || checksumBytes > incidentportability.MaxControlMemberBytes {
			return bundleArchive{}, &verificationError{ReasonCode: "malformed_manifest"}
		}
		_, _ = boundary.Write(encodedFile)
	}
	_, _ = io.WriteString(boundary, "]")
	manifest := bundleManifest{
		BundleFormat: bundleFormat, BundleVersion: bundleVersion,
		BundleID: input.BundleID, IncidentID: input.IncidentID, IncidentKey: input.IncidentKey, ExportedAt: input.ExportedAt,
		SourceChangeSetHighWatermark: sourceBoundaryTokenPrefix + hex.EncodeToString(boundary.Sum(nil)),
		HistoryMode:                  historyModeFull, BlobMode: blobModeFull, ReferencePackMode: input.ReferencePackMode,
		OptionalSections: canonicalStringSet(input.OptionalSections), RequiredCapabilities: canonicalStringSet(input.RequiredCapabilities), Files: manifestFiles,
	}
	header := manifest
	header.Files = nil
	encodedHeader, err := json.Marshal(header)
	if err != nil {
		return bundleArchive{}, err
	}
	// Replace the four-byte null Files value with its bounded array and LF.
	if int64(len(encodedHeader))-4+boundaryBytes+1 > incidentportability.MaxControlMemberBytes {
		return bundleArchive{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	encoded, err := canonicaljson.MarshalExtension(manifest)
	if err != nil {
		return bundleArchive{}, err
	}
	if int64(len(encoded)) > incidentportability.MaxControlMemberBytes {
		return bundleArchive{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if _, err := members.WriteMember(ctx, "manifest.json", bytes.NewReader(encoded)); err != nil {
		return bundleArchive{}, err
	}
	checksums := strings.Join(checksumLines, "\n") + "\n"
	if int64(len(checksums)) > incidentportability.MaxControlMemberBytes {
		return bundleArchive{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if _, err := members.WriteMember(ctx, "integrity/checksums.sha256", strings.NewReader(checksums)); err != nil {
		return bundleArchive{}, err
	}
	members.Seal()
	return bundleArchive{members: members, ManifestSHA256: hashHex(encoded), Manifest: manifest}, nil
}

// verifyBundle checks members and listed paths in path order, so the first
// defect in path order decides a bundle's reason, whatever the archive order
// or map iteration (REQ-01-642).
func verifyBundle(ctx context.Context, members incidentportability.MemberReader) (verifiedBundle, error) {
	ordered := members.Members()
	files := make(map[string]incidentportability.Member, len(ordered))
	for _, member := range ordered {
		if _, duplicate := files[member.Path]; duplicate {
			return verifiedBundle{}, &verificationError{ReasonCode: "malformed_manifest"}
		}
		files[member.Path] = member
	}
	manifestBytes, err := readControl(ctx, members, "manifest.json")
	if err != nil {
		return verifiedBundle{}, err
	}
	manifest, capabilityActivationRequested, err := decodeManifest(manifestBytes)
	if err != nil {
		return verifiedBundle{}, err
	}
	if manifest.BundleFormat != bundleFormat ||
		manifest.HistoryMode != historyModeFull ||
		manifest.BlobMode != blobModeFull {
		return verifiedBundle{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	boundaryDigest, hasBoundaryPrefix := strings.CutPrefix(manifest.SourceChangeSetHighWatermark, sourceBoundaryTokenPrefix)
	if !hasBoundaryPrefix || !isLowerHexSHA256(boundaryDigest) {
		return verifiedBundle{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if err := validateManifestVocabularies(manifest); err != nil {
		return verifiedBundle{}, err
	}
	// No signature scheme is admitted, so any signature member fails
	// verification (Core 01 REQ-01-437).
	if _, ok := files["integrity/signature.ed25519"]; ok {
		return verifiedBundle{}, &verificationError{ReasonCode: "signature_mismatch"}
	}
	if err := validateClosedBundlePaths(files, requiredStructuredFiles); err != nil {
		return verifiedBundle{}, err
	}
	for _, pathName := range requiredStructuredFiles {
		if _, ok := files[pathName]; !ok {
			return verifiedBundle{}, &verificationError{ReasonCode: "missing_required_file"}
		}
	}
	_, ok := files["integrity/checksums.sha256"]
	if !ok {
		return verifiedBundle{}, &verificationError{ReasonCode: "checksum_mismatch"}
	}
	checksumBytes, err := readControl(ctx, members, "integrity/checksums.sha256")
	if err != nil {
		return verifiedBundle{}, err
	}
	checksums, err := parseChecksumInventory(string(checksumBytes))
	if err != nil {
		return verifiedBundle{}, &verificationError{ReasonCode: "checksum_mismatch"}
	}
	for _, content := range ordered {
		pathName := content.Path
		if pathName == "manifest.json" || strings.HasPrefix(pathName, "integrity/") {
			continue
		}
		want, ok := checksums[pathName]
		if !ok {
			return verifiedBundle{}, &verificationError{ReasonCode: "checksum_mismatch"}
		}
		if content.SHA256 != want {
			return verifiedBundle{}, &verificationError{ReasonCode: "checksum_mismatch"}
		}
		if strings.HasPrefix(pathName, "blobs/sha256/") {
			if blobSHA := strings.TrimPrefix(pathName, "blobs/sha256/"); blobSHA != want {
				return verifiedBundle{}, &verificationError{ReasonCode: "blob_hash_mismatch"}
			}
		}
	}
	for _, listedPath := range slices.Sorted(maps.Keys(checksums)) {
		if listedPath == "manifest.json" || strings.HasPrefix(listedPath, "integrity/") {
			return verifiedBundle{}, &verificationError{ReasonCode: "checksum_mismatch"}
		}
		if _, ok := files[listedPath]; !ok {
			if strings.HasPrefix(listedPath, "blobs/sha256/") {
				return verifiedBundle{}, &verificationError{ReasonCode: "missing_required_blob"}
			}
			return verifiedBundle{}, &verificationError{ReasonCode: "missing_required_file"}
		}
	}
	if !canonicalManifestFilesMatch(files, manifest.Files) {
		return verifiedBundle{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if !bundleOptionalSectionsAllowed(files, manifest) {
		return verifiedBundle{}, &verificationError{ReasonCode: "malformed_manifest"}
	}
	if capabilityActivationRequested {
		return verifiedBundle{}, errExtensionCapabilityNotSupported
	}
	return verifiedBundle{
		Manifest:       manifest,
		ManifestSHA256: hashHex(manifestBytes),
		Members:        members,
	}, nil
}

// manifestMembers is the closed member set of a current manifest, and
// manifestFileMembers that of each files[] entry (Core 01 REQ-01-433).
var (
	manifestMembers = []string{
		"blob_mode", "bundle_format", "bundle_id", "bundle_version", "exported_at", "files", "history_mode",
		"incident_id", "incident_key", "optional_sections", "reference_pack_mode", "required_capabilities",
		"source_change_set_high_watermark",
	}
	manifestFileMembers = []string{"path", "required", "sha256", "size_bytes"}
)

// decodeManifest admits manifest.json as a closed object (Core 01
// REQ-01-433). It decodes strictly, so invalid Unicode and a repeated member at
// any depth fail, and never re-encodes the manifest. It checks the shape of
// required_capabilities and then the bundle version before any other member,
// so a later version's manifest reports its version, whatever else it holds.
// Then the manifest and each files[] entry must have exactly their members,
// and bundle_id, incident_id and exported_at their canonical forms. The
// incident family binds incident_key to data/incident.json. It also reports
// whether the manifest asks for any capability.
func decodeManifest(manifestBytes []byte) (bundleManifest, bool, error) {
	malformed := &verificationError{ReasonCode: "malformed_manifest"}
	value, err := canonicaljson.DecodeStrict(manifestBytes)
	members, ok := value.(map[string]any)
	if err != nil || !ok {
		return bundleManifest{}, false, malformed
	}
	capabilities, ok := members["required_capabilities"].([]any)
	if !ok {
		return bundleManifest{}, false, malformed
	}
	for _, capability := range capabilities {
		if _, ok := capability.(string); !ok {
			return bundleManifest{}, false, malformed
		}
	}
	versionNumber, ok := members["bundle_version"].(json.Number)
	if !ok {
		return bundleManifest{}, false, malformed
	}
	version, err := strconv.ParseInt(string(versionNumber), 10, 64)
	if err != nil {
		return bundleManifest{}, false, malformed
	}
	if version != bundleVersion {
		return bundleManifest{}, false, &verificationError{ReasonCode: "unsupported_bundle_version"}
	}
	if !exactObjectMembers(members, manifestMembers) {
		return bundleManifest{}, false, malformed
	}
	files, ok := members["files"].([]any)
	if !ok {
		return bundleManifest{}, false, malformed
	}
	for _, file := range files {
		entry, ok := file.(map[string]any)
		if !ok || !exactObjectMembers(entry, manifestFileMembers) {
			return bundleManifest{}, false, malformed
		}
	}
	var manifest bundleManifest
	if err := json.Unmarshal(manifestBytes, &manifest); err != nil {
		return bundleManifest{}, false, malformed
	}
	if !canonicalUUIDText(manifest.BundleID) || !canonicalUUIDText(manifest.IncidentID) || !canonicalUTCTimestamp(manifest.ExportedAt) {
		return bundleManifest{}, false, malformed
	}
	return manifest, len(capabilities) > 0, nil
}

func exactObjectMembers(object map[string]any, members []string) bool {
	if len(object) != len(members) {
		return false
	}
	for _, member := range members {
		if _, ok := object[member]; !ok {
			return false
		}
	}
	return true
}

// canonicalUUIDText reports whether text is a canonical lowercase hyphenated
// nonzero UUID.
func canonicalUUIDText(text string) bool {
	parsed, err := uuid.Parse(text)
	return err == nil && parsed != uuid.Nil && parsed.String() == text
}

// canonicalUTCTimestamp reports whether text is an RFC 3339 UTC timestamp in
// the form export writes: Z, and a fractional second only when it is nonzero,
// without trailing zeros.
func canonicalUTCTimestamp(text string) bool {
	parsed, err := time.Parse(time.RFC3339Nano, text)
	return err == nil && strings.HasSuffix(text, "Z") && parsed.UTC().Format(time.RFC3339Nano) == text
}

// RequiredStructuredPathsByVersion is the format owner's registry of the
// structured paths each admitted bundle version must contain. Application
// catalog composition consumes it, and the source ports' declared paths must
// cover it exactly.
func RequiredStructuredPathsByVersion() map[int][]string {
	return map[int][]string{bundleVersion: slices.Clone(requiredStructuredFiles)}
}

func validateClosedBundlePaths(files map[string]incidentportability.Member, requiredPaths []string) error {
	required := make(map[string]struct{}, len(requiredPaths))
	for _, filePath := range requiredPaths {
		required[filePath] = struct{}{}
	}
	for filePath := range files {
		if _, ok := required[filePath]; ok {
			continue
		}
		switch filePath {
		case "manifest.json", "integrity/checksums.sha256":
			continue
		}
		if strings.HasPrefix(filePath, "blobs/sha256/") || strings.HasPrefix(filePath, "sources/sha256/") || strings.HasPrefix(filePath, "ext/") {
			// Digest-addressed object/source identity and owner-specific
			// inventories are checked after this closed-root admission.
			continue
		}
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	return nil
}

func canonicalManifestFilesMatch(files map[string]incidentportability.Member, manifestFiles []manifestFile) bool {
	expected := make([]manifestFile, 0, len(files))
	for path, member := range files {
		if path == "manifest.json" || strings.HasPrefix(path, "integrity/") {
			continue
		}
		expected = append(expected, manifestFile{Path: path, SHA256: "sha256:" + member.SHA256, SizeBytes: member.ByteSize, Required: !strings.HasPrefix(path, "ext/")})
	}
	sort.Slice(expected, func(i, j int) bool { return expected[i].Path < expected[j].Path })
	if len(expected) != len(manifestFiles) {
		return false
	}
	for idx := range expected {
		if expected[idx] != manifestFiles[idx] {
			return false
		}
	}
	return true
}

func validateManifestVocabularies(manifest bundleManifest) error {
	if manifest.ReferencePackMode != referencePackModeRefsOnly && manifest.ReferencePackMode != referencePackModeEmbedded {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	if !canonicalKnownTokenSet(manifest.OptionalSections, incidentBundleOptionalSectionTokens) {
		return &verificationError{ReasonCode: "malformed_manifest"}
	}
	return nil
}

func canonicalKnownTokenSet(values []string, allowed map[string]struct{}) bool {
	previous := ""
	seen := map[string]struct{}{}
	for _, value := range values {
		if _, ok := allowed[value]; !ok {
			return false
		}
		if _, exists := seen[value]; exists {
			return false
		}
		if previous != "" && value < previous {
			return false
		}
		seen[value] = struct{}{}
		previous = value
	}
	return true
}

func bundleOptionalSectionsAllowed(files map[string]incidentportability.Member, manifest bundleManifest) bool {
	declared := map[string]struct{}{}
	for _, section := range manifest.OptionalSections {
		declared[section] = struct{}{}
	}
	if manifest.ReferencePackMode == referencePackModeEmbedded {
		declared["reference_packs"] = struct{}{}
	}
	for pathName := range files {
		if !strings.HasPrefix(pathName, "ext/") {
			continue
		}
		switch {
		case pathName == reference_data.IncidentPackContentPath:
			// Exact requirements are transport metadata, including refs-only exports.
			continue
		case strings.HasPrefix(pathName, "ext/reference_packs/"):
			if _, ok := declared["reference_packs"]; !ok {
				return false
			}
		case strings.HasPrefix(pathName, "ext/snapshots/"):
			if _, ok := declared["snapshots"]; !ok {
				return false
			}
		case strings.HasPrefix(pathName, "ext/extensions/"):
			// Extension payload admission is owned by the immutable
			// portability catalog after archive integrity verification.
			continue
		default:
			return false
		}
	}
	return true
}

func checkMemberCount(count int, limits Limits) error {
	if int64(count) > limits.Archives.MaxMembers {
		return &verificationError{ReasonCode: "archive_member_count_exceeded"}
	}
	return nil
}

// parseChecksumInventory admits only the line form export writes (Core 01
// REQ-01-436): per line, 64 lowercase hexadecimal digits, two spaces and the
// path, each line ended by one LF, sorted strictly by path, with no blank line.
func parseChecksumInventory(content string) (map[string]string, error) {
	body, ok := strings.CutSuffix(content, "\n")
	if !ok || body == "" {
		return nil, fmt.Errorf("checksum inventory is empty or does not end in LF")
	}
	checksums := map[string]string{}
	previous := ""
	for _, line := range strings.Split(body, "\n") {
		digest, path, ok := strings.Cut(line, "  ")
		if !ok || !isLowerHexSHA256(digest) || path == "" {
			return nil, fmt.Errorf("malformed checksum line")
		}
		if previous != "" && path <= previous {
			return nil, fmt.Errorf("checksum inventory not strictly sorted")
		}
		previous = path
		checksums[path] = digest
	}
	return checksums, nil
}

// safeBundlePath reports whether a member path is a valid storage reference,
// which is relative, canonical and free of empty, "." and ".." components,
// and holds no control character.
func safeBundlePath(pathName string) bool {
	return validateStorageReference(pathName) == nil && strings.IndexFunc(pathName, unicode.IsControl) < 0
}
