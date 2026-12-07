package packformat

import (
	"bytes"
	"encoding/json"
	"math"
)

// loadCatalog decodes a compiled owner catalog into its complete typed
// declaration. A catalog is a build artifact: a member that the type does not
// declare, another schema ID, or data after the document is a build defect,
// and each fails initialization.
func loadCatalog(name, schemaID string, catalog any) {
	data := projection(name)
	var header struct {
		SchemaID string `json:"schema_id"`
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(catalog); err != nil || decoder.More() || json.Unmarshal(data, &header) != nil || header.SchemaID != schemaID {
		panic("invalid reference pack catalog: " + name)
	}
}

// limitsCatalog is the compiled limits.v3.json: the one declaration of every
// bound that the Reference Pack contract fixes, and of the range of every
// limit that a deployment configures.
var limitsCatalog = loadLimitsCatalog()

type limitsDocument struct {
	SchemaID      string             `json:"schema_id"`
	Defaults      map[string]any     `json:"defaults"`
	Fixed         map[string]int     `json:"fixed"`
	Ranges        map[string][]int64 `json:"ranges"`
	ProfileScoped []string           `json:"profile_scoped"`
}

func loadLimitsCatalog() limitsDocument {
	var catalog limitsDocument
	loadCatalog("limits.v3.json", "cartulary.reference_pack_limits.v3", &catalog)
	return catalog
}

// fixedShapeLimits binds the x-limitId declarations of the compiled shapes.
var fixedShapeLimits = limitsCatalog.Fixed

func fixedLimit(id string) int {
	value, declared := limitsCatalog.Fixed[id]
	if !declared {
		panic("reference pack limits catalog fixes no " + id)
	}
	return value
}

// Range is the inclusive range that the limits catalog declares for a
// configured limit.
type Range struct{ Min, Max int64 }

func (r Range) Admits(value int64) bool { return value >= r.Min && value <= r.Max }

func limitRange(id string) Range {
	bounds := limitsCatalog.Ranges[id]
	if len(bounds) != 2 || bounds[0] > bounds[1] {
		panic("reference pack limits catalog declares no range for " + id)
	}
	return Range{Min: bounds[0], Max: bounds[1]}
}

// Bounds that the limits catalog fixes. Each is read from the catalog, so the
// catalog entry is its only declaration. The format library enforces the
// member bounds privately as well.
var (
	ManifestMaxBytes              = fixedLimit("max_manifest_json_bytes")
	BundleHintMaxBytes            = fixedLimit("max_bundle_json_bytes")
	MetadataFileMaxBytes          = fixedLimit("max_metadata_file_bytes")
	MetadataTotalMaxBytes         = fixedLimit("max_metadata_total_bytes")
	TrustBootstrapMaxBytes        = fixedLimit("max_trust_bootstrap_bytes")
	AdministrativeRequestMaxBytes = fixedLimit("max_administrative_request_bytes")
	PortableSetLimit              = fixedLimit("max_portable_sets")
	PortableVersionLimit          = fixedLimit("max_portable_versions")

	successfulEnvelopeMaxBytes = fixedLimit("max_successful_envelope_bytes")
	preparedMaxBytes           = fixedLimit("max_prepared_result_bytes")
	portableReferencesMaxBytes = fixedLimit("max_portable_reference_bytes")
	portableContentMaxBytes    = fixedLimit("max_portable_content_bytes")
	portableContextMaxBytes    = fixedLimit("max_portable_verification_context_bytes")
	attemptResultMaxBytes      = fixedLimit("max_attempt_result_bytes")
	validationSummaryMaxBytes  = fixedLimit("max_validation_summary_bytes")
	diagnosticRetained         = fixedLimit("max_issues")
	setMemberLimit             = fixedLimit("max_set_members")
	entryLimit                 = fixedLimit("max_entries")
	objectLimit                = fixedLimit("max_objects")
	relationshipLimit          = fixedLimit("max_relationships")
)

// defaultLimit reads the value that the catalog gives a limit when the
// caller names none.
func defaultLimit(id string) int {
	value, declared := limitsCatalog.Defaults[id].(float64)
	if !declared || value < 1 || value != math.Trunc(value) {
		panic("reference pack limits catalog declares no default for " + id)
	}
	return int(value)
}

// Ranges of the limits that a deployment configures or a request chooses.
var (
	VerificationSeconds = limitRange("max_verification_seconds")
	CompressionRatio    = limitRange("max_compression_ratio")
	LookupLimit         = limitRange("lookup_limit")
)

// LookupLimitDefault is the page size of a lookup that names none.
var LookupLimitDefault = defaultLimit("lookup_limit")

// attestationMaxBytes bounds one historical attestation. The limits catalog
// has no entry for it.
const attestationMaxBytes = 65536
