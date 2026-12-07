package packformat

import (
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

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

// DistributionOfMethod returns the kind that records method. It is false for
// a method outside the closed set.
func DistributionOfMethod(method string) (DistributionKind, bool) {
	for _, k := range []DistributionKind{PackagedBuiltin, OperatorImported} {
		if k.RecordedMethod(method) {
			return k, true
		}
	}
	return "", false
}

// RecordedMethod reports whether method is the one recorded for k.
func (k DistributionKind) RecordedMethod(method string) bool {
	expected, known := k.VerificationMethod()
	return known && method == expected
}

// A manifest is decoded under the rules of its distribution, and through no
// other entry point: an operator import is held to the operator profile of
// the manifest schema, and a packaged built-in is not.

// DecodeManifest admits a manifest completely: its syntax and closed shape,
// then its contract, license, runtime compatibility, dependencies and
// conflicts.
func (k DistributionKind) DecodeManifest(data []byte) (Manifest, error) {
	m, err := k.DecodeManifestSchema(data)
	if err != nil {
		return m, err
	}
	for _, check := range []func(Manifest) error{validateProfileContract, envelope.ValidateManifestLicense, ValidateRuntimeCompatibility, validateManifestDependencies, validateManifestConflicts} {
		if err := check(m); err != nil {
			return m, err
		}
	}
	return m, nil
}

// DecodeManifestSchema admits syntax and the closed manifest shape only.
// Cross-phase checks are separate so the live verifier cannot let a later
// compatibility, license or dependency failure hide an earlier content check.
func (k DistributionKind) DecodeManifestSchema(data []byte) (Manifest, error) {
	if _, known := k.VerificationMethod(); !known {
		return Manifest{}, fail("contract_incompatible")
	}
	return envelope.DecodeManifestSchema(data, k == OperatorImported)
}

// distributionOf reads a distribution kind from a decoded JSON document.
func distributionOf(value any) DistributionKind {
	kind, _ := value.(string)
	return DistributionKind(kind)
}
