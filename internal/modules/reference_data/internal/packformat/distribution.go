package packformat

// DistributionKind names how a pack version entered the deployment. Its two
// values are persisted in candidates, successful envelopes, attestations and
// portable catalogs, whose schemas close the set, and each binds exactly one
// verification method.
type DistributionKind string

const (
	PackagedBuiltin  DistributionKind = "packaged_builtin"
	OperatorImported DistributionKind = "operator_imported"
)

// Verification methods that provenance, attestations and portable catalogs
// record for each distribution kind.
const (
	PackagedReleaseMethod = "packaged_release_manifest_v1"
	TUFBundleMethod       = "tuf_1_0_35_offline_bundle_v1"
)

// VerificationMethod returns the method recorded for k. It is false for a
// value outside the closed set.
func (k DistributionKind) VerificationMethod() (string, bool) {
	switch k {
	case PackagedBuiltin:
		return PackagedReleaseMethod, true
	case OperatorImported:
		return TUFBundleMethod, true
	}
	return "", false
}

// DecodeManifest admits a retained manifest under the rules of its
// distribution: operator imports are checked against the operator profile.
func (k DistributionKind) DecodeManifest(data []byte) (Manifest, error) {
	if _, known := k.VerificationMethod(); !known {
		return Manifest{}, fail("contract_incompatible")
	}
	return DecodeManifest(data, k == OperatorImported)
}

// recordedMethod reports whether method is the one recorded for k.
func (k DistributionKind) recordedMethod(method string) bool {
	expected, known := k.VerificationMethod()
	return known && method == expected
}

// distributionOf reads a distribution kind from a decoded JSON document.
func distributionOf(value any) DistributionKind {
	kind, _ := value.(string)
	return DistributionKind(kind)
}
