package evidence

import (
	"errors"
	"fmt"
	"net/http"
	"time"

	evidencepolicy "github.com/JochiRaider/cartulary/internal/modules/evidence/internal/policy"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func (s *service) handleCreateBlob(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// The body-carried incident_id addresses the incident, so admitting the
	// body under its declared bound precedes visibility (Core 04 REQ-04-156,
	// Table 2-B gate 4; REQ-01-704). The full body is validated only after the
	// role gate.
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	incidentID, apiErr := decodeBlobCreateIncidentID(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	incident, apiErr := s.admission.visibleIncident(r.Context(), incidentID, principal.User.ID)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.admission.requireRole(r.Context(), incidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeBlobCreateRequest(members, s.maxBlobBytes)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if incident.IncidentStatus == admission.IncidentStatusClosed {
		writeAPIError(w, r, incidentClosedError())
		return
	}
	now := s.now().UTC().Truncate(time.Microsecond)
	objectBlobID := uuid.New()
	leaseID := uuid.New()
	storageKey, err := s.objectBlobStorageKey(request.IncidentID, objectBlobID)
	if err != nil {
		writeAPIError(w, r, internalAPIError(fmt.Errorf("build object blob storage key: %w", err)))
		return
	}
	// Core 01 REQ-01-246: a generated physical key is validated where it is
	// made, so a malformed key fails before any slot is persisted or any
	// capability is minted for it.
	if err := evidencepolicy.ValidatePersistedObjectBlobStorageKey(storageKey, request.IncidentID, objectBlobID); err != nil {
		writeAPIError(w, r, objectStoreDependencyAPIError(err))
		return
	}
	targetExpiresAt := now.Add(60 * time.Minute)
	pendingExpiresAt := now.Add(24 * time.Hour)
	requiredHeaders := map[string]string{
		"Content-Type": firstNonEmptyPtr(request.ContentTypeHint, nil, "application/octet-stream"),
	}
	requiredHeadersDigest, requiredHeadersDigestHex, err := objectUploadBindingDigest(requiredHeaders)
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = requiredHeadersDigest
	acceptedContractDigest, acceptedContractDigestHex, err := objectUploadBindingDigest(request.AcceptedContract)
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	expectedSHA256Hex := ""
	if request.SHA256Hex != nil {
		expectedSHA256Hex = *request.SHA256Hex
	}
	createdTarget, err := s.uploads.createTarget(objectUploadTokenClaims{
		Version:                objectUploadTokenVersion,
		LeaseID:                leaseID,
		ObjectBlobID:           objectBlobID,
		IncidentID:             request.IncidentID,
		IssuingUserID:          principal.User.ID,
		IssuingSessionID:       principal.Session.ID,
		ByteSize:               request.ByteSize,
		ExpectedSHA256Hex:      expectedSHA256Hex,
		RequiredMethod:         http.MethodPut,
		RequiredHeadersSHA256:  requiredHeadersDigestHex,
		AcceptedContractSHA256: acceptedContractDigestHex,
		IssuedAtUnixNano:       now.UnixNano(),
		ExpiresAtUnixNano:      targetExpiresAt.UnixNano(),
	}, storageKey)
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	target := createdTarget.Target
	target.Headers = copyUploadTargetHeaders(requiredHeaders)
	result, err := s.operations.CreateBlobSlot(r.Context(), blobSlotParams{
		ObjectBlobID: objectBlobID, IncidentID: request.IncidentID, ActorUserID: principal.User.ID,
		StorageKey: storageKey, ByteSize: request.ByteSize, FilenameHint: request.FilenameHint,
		ContentTypeHint: request.ContentTypeHint, ExpectedSHA256Hex: request.SHA256Hex,
		TargetExpiresAt: targetExpiresAt, PendingExpiresAt: pendingExpiresAt,
		UploadTarget: map[string]any{
			"href":       target.Href,
			"method":     target.Method,
			"expires_at": formatHTTPTime(targetExpiresAt),
			"headers":    target.Headers,
		},
		AcceptedContract: request.AcceptedContract,
		RequestHash:      blobCreateRequestHash(request),
		ClientTxnID:      request.ClientTxnID,
		UploadLease: uploadLeaseCreateParams{
			LeaseID: leaseID, CapabilityHash: objectUploadTokenDigest(createdTarget.Token),
			IssuingUserID: principal.User.ID, IssuingSessionID: principal.Session.ID,
			IssuedAt: now, ExpiresAt: targetExpiresAt, RequiredMethod: http.MethodPut,
			RequiredHeaders: requiredHeaders, AcceptedContractSHA256: acceptedContractDigest,
		},
	})
	switch {
	case errors.Is(err, ErrClientTxnConflict):
		writeAPIError(w, r, clientTxnConflict(request.ClientTxnID))
		return
	case errors.Is(err, pgx.ErrNoRows):
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	case admission.IsDenied(err, admission.DenialIncidentClosed):
		writeAPIError(w, r, incidentClosedError())
		return
	case err != nil:
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if err := s.admission.slide(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, result.StatusCode, result.Payload)
}

func copyUploadTargetHeaders(source map[string]string) map[string]string {
	result := make(map[string]string, len(source)+1)
	for name, value := range source {
		result[name] = value
	}
	return result
}

func (s *service) handleAttachBlob(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	recordID, apiErr := admittedPathUUID(r, "record_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-704: the addressed record's incident decides visibility before its
	// type or deleted state is classified, so the target read includes
	// soft-deleted records of every type.
	target, err := s.operations.LoadAttachTarget(r.Context(), recordID)
	if errors.Is(err, ErrEvidenceNotFound) {
		writeAPIError(w, r, evidenceRecordNotFound())
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	// Only an incident the caller cannot see is concealed as the missing
	// record; any other admission failure stays internal_error (REQ-01-706).
	// One read decides visibility and then the role.
	if _, apiErr := s.admission.concealedRole(r.Context(), target.IncidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin", evidenceRecordNotFound); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeAttachBlobRequest(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-705: a record of another type can hold no attach receipt, so it is
	// classified here, deleted before type. Under an Evidence record's lock an
	// exact committed replay returns its original receipt before the deleted
	// state, incident lifecycle, Blob eligibility and base version, which a
	// fresh request meets in that order (REQ-01-245).
	if target.RecordType != "evidence" {
		if target.Deleted {
			writeAPIError(w, r, recordDeletedUseRestore())
			return
		}
		writeAPIError(w, r, evidenceRecordNotFound())
		return
	}
	now := s.now().UTC()
	requestHash := attachBlobRequestHash(request)
	preflight, err := s.operations.PreflightAttachBlob(r.Context(), principal.User, recordID, request, requestHash, now)
	if apiErr := translateAttachError(err, request.ClientTxnID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if preflight.Replay != nil {
		if err := s.admission.slide(r.Context(), &principal); err != nil {
			writeAPIError(w, r, internalAPIError(err))
			return
		}
		_ = httpapi.WriteSuccess(w, r, preflight.Replay.StatusCode, preflight.Replay.Payload)
		return
	}

	result, err := s.operations.AttachBlob(r.Context(), principal.User, recordID, request, requestHash, httpapi.RequestIDFromContext(r.Context()), now)
	if apiErr := translateAttachError(err, request.ClientTxnID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if err := s.admission.slide(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, result.StatusCode, result.Payload)
}
