package reference_data

import "crypto/sha256"

const (
	ProfileID = "reference_pack"

	PacksRouteContributionID = "reference_pack.packs_route"
	LifecycleWorkerKind      = "reference_pack.lifecycle_worker_v2"

	ImportJobKind     = "reference_pack.import_v2"
	reverifyJobKind   = "reference_pack.reverify_v2"
	refreshJobKind    = "reference_pack.refresh_v2"
	importOperation   = "reference_pack.import"
	reverifyOperation = "reference_pack.reverify"
	refreshOperation  = "reference_pack.refresh"

	mediaTypeZip         = "application/zip"
	mediaTypeTar         = "application/x-tar"
	mediaTypeGzip        = "application/gzip"
	mediaTypeXGzip       = "application/x-gzip"
	mediaTypeOctetStream = "application/octet-stream"

	conditionStaged            = "staged"
	conditionVerifiedAvailable = "verified_available"
	conditionDisabled          = "disabled"
	conditionFailed            = "failed"
	conditionMissing           = "missing"

	resultReferencePackImported   = "reference_pack_imported"
	resultReferencePackReverified = "reference_pack_reverified"
	resultReferencePacksRefreshed = "reference_packs_refreshed"
)

// referencePackFileContentTypes returns the import route's exact file part
// media types (REQ-01-552) as a fresh slice, so no caller can alter the policy.
func referencePackFileContentTypes() []string {
	return []string{
		mediaTypeZip,
		mediaTypeTar,
		mediaTypeGzip,
		mediaTypeXGzip,
		mediaTypeOctetStream,
	}
}

// ActionRequest is an admitted activate, disable or remove request. Reason is
// already normalized; nil means the reason was omitted, null or blank. The
// application derives the durable identity from these fields alone.
type ActionRequest struct {
	ClientTxnID string
	Reason      *string
}

func hashBytes(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}

func referencePackRoute(packKey string, packVersion string) string {
	return "/api/v1/reference-packs/" + packKey + "/" + packVersion
}

// requestRejection identifies an invalid semantic request without selecting a transport response.
type requestRejection struct{ Field, Reason string }

func (r *requestRejection) Error() string { return "reference pack request: " + r.Reason }

// activationRejection retains the distinct activation failure contract.
type activationRejection struct{ Reason string }

func (r *activationRejection) Error() string { return "reference pack activation: " + r.Reason }
