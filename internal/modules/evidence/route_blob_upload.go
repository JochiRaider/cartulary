package evidence

import (
	"bytes"
	"crypto/hmac"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
	"time"

	evidencepolicy "github.com/JochiRaider/cartulary/internal/modules/evidence/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/objectstore"
	"github.com/google/uuid"
)

// handleUploadTarget serves uploadObjectBlobContent, the one octet-stream
// operation, which REQ-01-715 does not cover. It streams the body under the
// blob's declared size; this file is its only exemption from the
// backend-boundary request-body rule.
func (s *service) handleUploadTarget(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// Central admission checked only the token's syntax; whether it is a live
	// capability is route handling (REQ-01-707). The request body is streamed
	// only after every capability, role and contract check below.
	token, apiErr := admittedPathString(r, "upload_token")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	claims, err := decodeObjectUploadToken(s.keys, token)
	if err != nil {
		writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		return
	}
	// Only an incident the caller cannot see is concealed as a revoked
	// capability; any other admission failure stays internal_error
	// (REQ-01-706). One read decides visibility and then the role.
	incident, apiErr := s.admission.concealedRole(r.Context(), claims.IncidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin", objectUploadNotFoundOrRevoked)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	lease, err := s.operations.GetUploadLease(r.Context(), claims.LeaseID)
	if errors.Is(err, errUploadLeaseNotFound) || errors.Is(err, ErrBlobNotFound) {
		writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	now := s.now().UTC()
	capabilityHash := objectUploadTokenDigest(token)
	if !uploadLeaseBindingsMatch(lease, claims, capabilityHash, principal.User.ID, principal.Session.ID) {
		writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		return
	}
	if !lease.ExpiresAt.After(now) || !time.Unix(0, claims.ExpiresAtUnixNano).After(now) {
		writeAPIError(w, r, objectUploadExpired("target_expired"))
		return
	}
	if lease.LeaseState != "issued" {
		writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		return
	}
	blob := lease.Blob
	storageBinding, err := objectUploadStorageBinding(s.keys, blob.StorageKey)
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if blob.IncidentID != claims.IncidentID || !hmac.Equal([]byte(storageBinding), []byte(claims.StorageKeyBinding)) || blob.ByteSize != claims.ByteSize {
		writeAPIError(w, r, objectUploadRejected("upload_contract_mismatch"))
		return
	}
	acceptedContract := map[string]any{
		"incident_id": blob.IncidentID.String(), "byte_size": blob.ByteSize,
		"filename_hint": nullableString(blob.FilenameHint), "content_type_hint": nullableString(blob.ContentTypeHint),
		"sha256_hex": nullableString(blob.ExpectedSHA256Hex),
	}
	_, acceptedDigestHex, digestErr := objectUploadBindingDigest(acceptedContract)
	if digestErr != nil || acceptedDigestHex != claims.AcceptedContractSHA256 {
		writeAPIError(w, r, objectUploadRejected("upload_contract_mismatch"))
		return
	}
	_, headerDigestHex, digestErr := objectUploadBindingDigest(lease.RequiredHeaders)
	if digestErr != nil || headerDigestHex != claims.RequiredHeadersSHA256 {
		writeAPIError(w, r, objectUploadRejected("upload_contract_mismatch"))
		return
	}
	if blob.UploadState != "pending" {
		writeAPIError(w, r, objectUploadRejected("blob_not_pending"))
		return
	}
	if !blob.TargetExpiresAt.After(now) || !blob.PendingExpiresAt.After(now) {
		writeAPIError(w, r, objectUploadExpired("slot_expired"))
		return
	}
	if r.ContentLength < 0 {
		writeAPIError(w, r, objectUploadLengthRequired())
		return
	}
	if r.ContentLength != blob.ByteSize {
		details := map[string]any{
			"requested_byte_size":  r.ContentLength,
			"contracted_byte_size": blob.ByteSize,
		}
		if r.ContentLength > blob.ByteSize {
			writeAPIError(w, r, objectUploadTooLarge(details))
		} else {
			writeAPIError(w, r, objectUploadInvalid("byte_size_mismatch", details))
		}
		return
	}
	for name, required := range lease.RequiredHeaders {
		if strings.TrimSpace(r.Header.Get(name)) != required {
			writeAPIError(w, r, objectUploadInvalid("upload_contract_mismatch", nil))
			return
		}
	}
	if incident.IncidentStatus == admission.IncidentStatusClosed {
		writeAPIError(w, r, incidentClosedError())
		return
	}
	// Core 04 Table 2-B gate 11: building the object-store request is the last
	// check, after every request and lifecycle gate and before the lease claim
	// and any object-store access (Core 01 REQ-01-246).
	if err := evidencepolicy.ValidatePersistedObjectBlobStorageKey(blob.StorageKey, blob.IncidentID, blob.ObjectBlobID); err != nil {
		writeAPIError(w, r, objectStoreDependencyAPIError(err))
		return
	}
	if err := s.operations.ClaimUploadLease(r.Context(), claims.LeaseID, capabilityHash, now); err != nil {
		switch {
		case admission.IsDenied(err, admission.DenialIncidentClosed):
			writeAPIError(w, r, incidentClosedError())
		case errors.Is(err, errUploadLeaseNotFound):
			writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		case errors.Is(err, errUploadLeaseUnavailable):
			writeAPIError(w, r, objectUploadNotFoundOrRevoked())
		default:
			writeAPIError(w, r, internalAPIError(err))
		}
		return
	}
	contentType := lease.RequiredHeaders["Content-Type"]
	body := http.MaxBytesReader(w, r.Body, blob.ByteSize)
	defer body.Close()
	if err := s.objects.put(r.Context(), blob.StorageKey, body, blob.ByteSize, contentType, objectstore.PurposeProductUpload); err != nil {
		if apiErr := objectStoreDependencyAPIError(err); apiErr != nil {
			writeAPIError(w, r, apiErr)
			return
		}
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if err := s.operations.CompleteUploadLease(r.Context(), claims.LeaseID, s.now().UTC()); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if err := s.admission.slide(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func uploadLeaseBindingsMatch(
	lease uploadLeaseRecord,
	claims objectUploadTokenClaims,
	capabilityHash []byte,
	currentUserID uuid.UUID,
	currentSessionID uuid.UUID,
) bool {
	if claims.IssuingUserID != currentUserID || claims.IssuingSessionID != currentSessionID ||
		lease.LeaseID != claims.LeaseID || lease.ObjectBlobID != claims.ObjectBlobID ||
		lease.IncidentID != claims.IncidentID || lease.IssuingUserID != claims.IssuingUserID ||
		lease.IssuingSessionID != claims.IssuingSessionID || lease.RequiredMethod != claims.RequiredMethod ||
		lease.IssuedAt.UnixNano() != claims.IssuedAtUnixNano || lease.ExpiresAt.UnixNano() != claims.ExpiresAtUnixNano ||
		!bytes.Equal(lease.CapabilityHash, capabilityHash) ||
		!digestHexEquals(lease.AcceptedContractSHA256, claims.AcceptedContractSHA256) {
		return false
	}
	expectedHash := ""
	if lease.Blob.ExpectedSHA256Hex != nil {
		expectedHash = *lease.Blob.ExpectedSHA256Hex
	}
	return expectedHash == claims.ExpectedSHA256Hex
}

func digestHexEquals(digest []byte, encoded string) bool {
	decoded, err := hex.DecodeString(encoded)
	return err == nil && bytes.Equal(digest, decoded)
}
