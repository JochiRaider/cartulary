package reporting

// Test hooks for building a release recorded before the REQ-RPT-039b step
// from a current one. They expose the digest domains and the digest helpers
// the digest-only path itself uses, so a test records digests exactly as
// readiness, recovery and export recompute them.
const (
	SupersededReleaseJobKindForTest          = supersededReleaseJobKind
	SupersededRenderAdmissionDomainForTest   = supersededRenderAdmissionDomain
	SupersededBundleManifestDomainForTest    = supersededBundleManifestDomain
	SupersededRedactionManifestDomainForTest = supersededRedactionManifestDomain
	SupersededRevealMapDomainForTest         = supersededRevealMapDomain
	RenderPreparationDomainForTest           = renderPreparationSchema
)

// ErrSupersededReleaseDigestForTest is the error the digest-only path returns
// when stored bytes differ from the digest recorded for them.
var ErrSupersededReleaseDigestForTest = errSupersededReleaseDigest

// RecordedDigestForTest is the digest of stored JSON in domain, as the
// digest-only path computes it.
func RecordedDigestForTest(domain string, stored []byte) (string, error) {
	return recordedDigest(domain, stored)
}

// CanonicalBytesForTest returns the canonical bytes Reporting stores and
// digests.
func CanonicalBytesForTest(raw []byte) ([]byte, error) { return canonicalReportingBytes(raw) }

// ObjectDigestForTest is the digest of exact canonical bytes in domain.
func ObjectDigestForTest(domain string, canonical []byte) string {
	return reportingObjectDigest(domain, canonical)
}
