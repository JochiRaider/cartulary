package reference_data

import "github.com/google/uuid"

// Frozen persisted identifiers and policy values (tracker §11 D-7). Each value
// is written by hand and is already stored in rows, Jobs, attestations or
// backups that outlive a release. None may be produced by the code under test:
// a mismatch is a compatibility break for retained state, never a reason to
// refresh the vector.
const (
	// FrozenIncidentRetentionNamespace is the name hashed with a portability
	// source operation ID to derive the retained Reference Pack operation ID.
	FrozenIncidentRetentionNamespace = "reference_pack:incident_retention"
	// FrozenPortableRetentionKind is the reference_pack_operations.kind of
	// incident retention.
	FrozenPortableRetentionKind = "portable_retention"
	// FrozenContractID is the pack contract named by persisted documents.
	FrozenContractID = "cartulary.reference_pack_contract.v3"
	// FrozenPortabilityInputSchemaID names the frozen incident retention input.
	FrozenPortabilityInputSchemaID = "cartulary.reference_pack_portability_input.v3"
	// FrozenReconciliationSchemaID names the frozen Base reconciliation input.
	FrozenReconciliationSchemaID = "cartulary.reference_pack_reconciliation.v2"
	// FrozenPackagedBuiltin and FrozenOperatorImported are the two persisted
	// distribution kinds (rp_candidates_ck1).
	FrozenPackagedBuiltin  = "packaged_builtin"
	FrozenOperatorImported = "operator_imported"
	// FrozenPackagedMethod and FrozenTUFMethod are the verification methods
	// that attestations and provenance record for those kinds.
	FrozenPackagedMethod = "packaged_release_manifest_v1"
	FrozenTUFMethod      = "tuf_1_0_35_offline_bundle_v1"
	// FrozenImportProofOperation and FrozenReverifyProofOperation are the
	// operation kinds that the extension Job commit proof records for the two
	// Job kinds. The extension contract declares them, not this package.
	FrozenImportProofOperation   = "reference_pack.import"
	FrozenReverifyProofOperation = "reference_pack.reverify"

	// Admission bounds in bytes. Retained documents were admitted under them.
	FrozenManifestMaxBytes    = 1048576
	FrozenBundleHintMaxBytes  = 16384
	FrozenTUFMetadataMaxBytes = 2097152
	// FrozenPortableVersionLimit bounds the versions of one portable catalog.
	FrozenPortableVersionLimit = 16384
)

// frozenIncidentRetentionVector pairs a source operation ID with the retained
// operation ID derived from it. The expected value was computed outside Go,
// with Python's uuid.uuid5(source, FrozenIncidentRetentionNamespace): SHA-1
// over the source UUID bytes followed by the namespace text, version 5.
var frozenIncidentRetentionVector = [2]string{"0d9c8b7a-6e5f-4a3b-8c2d-1e0f9a8b7c6d", "7e9fa396-e1c5-5aae-90b2-c42c01456fb0"}

// FrozenMandatoryRegistryKeys are the Base registries every current set holds,
// in publication order.
var FrozenMandatoryRegistryKeys = []string{"type_registry.evidence", "type_registry.host", "type_registry.indicator"}

// FrozenOperationNames and FrozenResultTokens are the closed telemetry
// vocabularies for Reference Pack operations.
var (
	FrozenOperationNames = []string{"reference_pack.import", "reference_pack.verify", "reference_pack.reverify", "reference_pack.activate", "reference_pack.disable", "reference_pack.refresh", "reference_pack.reconcile", "reference_pack.remove", "reference_pack.invalidate", "reference_pack.collection", "reference_pack.lookup", "reference_pack.integrity_scan"}
	FrozenResultTokens   = []string{"success", "rejected", "conflict", "canceled", "failed", "timeout"}
)

// FrozenIncidentRetentionOperationID derives the retained operation ID from a
// portability source operation ID with the frozen namespace. The unit golden
// pins this derivation to frozenIncidentRetentionVector.
func FrozenIncidentRetentionOperationID(source uuid.UUID) uuid.UUID {
	return uuid.NewSHA1(source, []byte(FrozenIncidentRetentionNamespace))
}

// FrozenVerificationMethod returns the method recorded for a distribution kind.
func FrozenVerificationMethod(distributionKind string) (string, bool) {
	switch distributionKind {
	case FrozenPackagedBuiltin:
		return FrozenPackagedMethod, true
	case FrozenOperatorImported:
		return FrozenTUFMethod, true
	}
	return "", false
}
