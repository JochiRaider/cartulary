package httpapi

import (
	"context"
	"errors"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/historycontract"
	"mime"
	"net/http"
	"strings"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	platformhttpapi "github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
	"github.com/google/uuid"
)

type commandApplication interface {
	GetHistory(context.Context, revisions.HistoryQuery) (revisions.HistoryResult, error)
	RollbackRecord(context.Context, revisions.RollbackCommand) (revisions.RollbackReceipt, error)
	SoftDeleteRecord(context.Context, revisions.DeleteRestoreCommand) (revisions.DeleteRestoreReceipt, error)
	RestoreRecord(context.Context, revisions.DeleteRestoreCommand) (revisions.DeleteRestoreReceipt, error)
}

type service struct {
	commands       commandApplication
	incidentAccess *admission.Checker
	records        revisions.RecordEnvelopeReader
	authStore      *authn.Store
	cursorCodec    *pagination.Codec
	now            func() time.Time
}

// RegisterRoutes binds the record history, delete, restore and rollback routes
// for central admission (Core 01 REQ-01-707): the registry authenticates by
// each operation's declared security and admits record_id before a handler
// runs.
func RegisterRoutes(commands commandApplication, records revisions.RecordEnvelopeReader) platformhttpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps platformhttpapi.DependencySet) error {
		handlers, err := newService(deps, commands, records)
		if err != nil {
			return err
		}
		return platformhttpapi.BindAdmittedOwnerRoutes(mux, deps, "module.revisions", map[string]http.HandlerFunc{
			"deleteRecord":     handlers.handleRecordDelete,
			"getRecordHistory": handlers.handleRecordHistory,
			"restoreRecord":    handlers.handleRecordRestore,
			"rollbackRecord":   handlers.handleRecordRollback,
		})
	}
}

func newService(deps platformhttpapi.DependencySet, commands commandApplication, records revisions.RecordEnvelopeReader) (*service, error) {
	if commands == nil {
		return nil, errors.New("revisions routes: command service is required")
	}
	if records == nil {
		return nil, errors.New("revisions routes: record envelope reader is required")
	}
	keys, err := authn.LoadMasterKeys(deps.Env)
	if err != nil {
		return nil, err
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	cursorCodec := deps.CursorCodec
	if cursorCodec == nil {
		cursorKey, err := authn.DerivePurposeKey(keys, "pagination-cursor-v2")
		if err != nil {
			return nil, err
		}
		cursorCodec = pagination.NewCodec(cursorKey)
	}
	return &service{
		commands:       commands,
		incidentAccess: admission.NewChecker(deps.PostgresHandle()),
		records:        records,
		authStore:      authn.NewStore(deps.PostgresHandle()),
		cursorCodec:    cursorCodec,
		now:            now,
	}, nil
}

// admittedRecord returns the principal and record_id central admission
// established (REQ-01-707 steps 2 and 3); their absence is a binding error.
func admittedRecord(r *http.Request) (httpauth.Principal, uuid.UUID, *platformhttpapi.APIError) {
	principal, authenticated := httpauth.AdmittedPrincipal(r)
	recordID, identified := platformhttpapi.PathUUID(r, "record_id")
	if !authenticated || !identified {
		return httpauth.Principal{}, uuid.UUID{}, platformhttpapi.InternalAPIError(errors.New("revisions route was not admitted centrally"))
	}
	return principal, recordID, nil
}

func (s *service) handleRecordHistory(w http.ResponseWriter, r *http.Request) {
	principal, recordID, apiErr := admittedRecord(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}

	envelope, err := s.records.LoadEnvelope(r.Context(), recordID)
	if errors.Is(err, revisions.ErrEnvelopeNotFound) {
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	if _, apiErr := s.requireIncidentMembership(r.Context(), envelope.IncidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}

	binding, cursor, reasonCode := s.cursorCodec.ResolveRequest(
		r.URL.Query(), "records.history", principal.User.ID.String(),
		map[string]string{"record_id": recordID.String()},
	)
	if reasonCode != "" {
		writeAPIError(w, r, invalidPaginationRequest(reasonCode))
		return
	}
	position, err := historyPosition(cursor)
	if err != nil {
		writeAPIError(w, r, invalidPaginationRequest(pagination.ReasonInvalidCursorToken))
		return
	}
	history, err := s.commands.GetHistory(r.Context(), revisions.HistoryQuery{RecordID: recordID, Limit: binding.Limit, After: position})
	if errors.Is(err, revisions.ErrRecordNotFound) {
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	record := history.Record
	rows := historyResources(history.Items)
	nextCursor := historyCursor(binding, history.Next)

	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	var nextToken *string
	if nextCursor != nil {
		token, err := s.cursorCodec.Encode(*nextCursor)
		if err != nil {
			writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
			return
		}
		nextToken = &token
	}
	_ = platformhttpapi.WriteSuccessWithPaging(w, r, http.StatusOK, map[string]any{
		"incident_id":               record.IncidentID.String(),
		"record_id":                 record.RecordID.String(),
		"row_version":               record.RowVersion,
		"deleted":                   record.Deleted,
		"items":                     rows,
		"representation_generation": historycontract.RepresentationGeneration,
	}, platformhttpapi.PagingMeta{
		Limit:      binding.Limit,
		HasMore:    nextToken != nil,
		NextCursor: nextToken,
	})
}

func (s *service) handleRecordDelete(w http.ResponseWriter, r *http.Request) {
	s.handleDeleteRestore(w, r, true)
}

func (s *service) handleRecordRestore(w http.ResponseWriter, r *http.Request) {
	s.handleDeleteRestore(w, r, false)
}

func (s *service) handleRecordRollback(w http.ResponseWriter, r *http.Request) {
	principal, recordID, apiErr := admittedRecord(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	record, err := s.records.LoadEnvelope(r.Context(), recordID)
	if errors.Is(err, revisions.ErrEnvelopeNotFound) {
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	membership, apiErr := s.requireIncidentMembership(r.Context(), record.IncidentID, principal.User.ID)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if !roleIn(membership.Role.String(), "reviewer", "admin") {
		writeAPIError(w, r, forbiddenError("reviewer|admin"))
		return
	}
	if apiErr := requireJSONContentType(r, invalidRollbackRequest); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	members, apiErr := platformhttpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeRollbackRequest(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}

	result, err := s.commands.RollbackRecord(r.Context(), revisions.RollbackCommand{
		Actor:       revisions.NewActorID(principal.User.ID),
		RecordID:    recordID,
		Request:     request,
		RequestHash: revisions.RollbackRequestHash(request),
		RequestID:   platformhttpapi.RequestIDFromContext(r.Context()),
	})
	switch {
	case errors.Is(err, revisions.ErrRecordNotFound), errors.Is(err, revisions.ErrCommandTargetNotFound):
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	case errors.Is(err, revisions.ErrClientTxnConflict):
		writeAPIError(w, r, clientTxnConflictError(request.ClientTxnID))
		return
	case errors.Is(err, revisions.ErrCommandIncidentClosed):
		writeAPIError(w, r, incidentClosedError())
		return
	case errors.Is(err, revisions.ErrCommandRoleDenied):
		writeAPIError(w, r, forbiddenError("reviewer|admin"))
		return
	case errors.Is(err, revisions.ErrRecordDeletedUseRestore):
		writeAPIError(w, r, recordDeletedUseRestoreError())
		return
	case errors.Is(err, revisions.ErrRowVersionConflict):
		var conflict *revisions.RowVersionConflictError
		if errors.As(err, &conflict) {
			writeAPIError(w, r, rowVersionConflictError(conflict.Details()))
			return
		}
		writeAPIError(w, r, rowVersionConflictError(map[string]any{}))
		return
	case errors.Is(err, revisions.ErrRecordLocked):
		var locked *revisions.RecordLockedError
		recordIDText := recordID.String()
		if errors.As(err, &locked) {
			recordIDText = locked.RecordID.String()
		}
		writeAPIError(w, r, recordLockedError(recordIDText))
		return
	case errors.Is(err, revisions.ErrRollbackTargetNotFound):
		writeAPIError(w, r, rollbackTargetNotFoundError(request.Target))
		return
	case errors.Is(err, revisions.ErrRollbackPreconditionFailed):
		var precondition *revisions.RollbackPreconditionError
		if errors.As(err, &precondition) {
			writeAPIError(w, r, rollbackPreconditionFailedError(precondition.ReasonCode))
			return
		}
		writeAPIError(w, r, rollbackPreconditionFailedError("target_not_reversible"))
		return
	case err != nil:
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	_ = platformhttpapi.WriteSuccess(w, r, http.StatusOK, result)
}

func (s *service) handleDeleteRestore(w http.ResponseWriter, r *http.Request, deleting bool) {
	principal, recordID, apiErr := admittedRecord(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	record, err := s.records.LoadEnvelope(r.Context(), recordID)
	if errors.Is(err, revisions.ErrEnvelopeNotFound) {
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	}
	if err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	membership, apiErr := s.requireIncidentMembership(r.Context(), record.IncidentID, principal.User.ID)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if deleting {
		if !roleIn(membership.Role.String(), "editor", "reviewer", "admin") {
			writeAPIError(w, r, forbiddenError("editor|reviewer|admin"))
			return
		}
	} else if !roleIn(membership.Role.String(), "reviewer", "admin") {
		writeAPIError(w, r, forbiddenError("reviewer|admin"))
		return
	}
	if apiErr := requireJSONContentType(r, invalidMutationPayload); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	members, apiErr := platformhttpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeDeleteRestoreRequest(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}

	command := revisions.DeleteRestoreCommand{
		Actor:       revisions.NewActorID(principal.User.ID),
		RecordID:    recordID,
		Request:     request,
		RequestHash: revisions.DeleteRestoreRequestHash(request),
		RequestID:   platformhttpapi.RequestIDFromContext(r.Context()),
	}
	var result revisions.DeleteRestoreReceipt
	if deleting {
		result, err = s.commands.SoftDeleteRecord(r.Context(), command)
	} else {
		result, err = s.commands.RestoreRecord(r.Context(), command)
	}
	switch {
	case errors.Is(err, revisions.ErrRecordNotFound), errors.Is(err, revisions.ErrCommandTargetNotFound):
		writeAPIError(w, r, platformhttpapi.NotFound("incident_not_found"))
		return
	case errors.Is(err, revisions.ErrClientTxnConflict):
		writeAPIError(w, r, clientTxnConflictError(request.ClientTxnID))
		return
	case errors.Is(err, revisions.ErrCommandIncidentClosed):
		writeAPIError(w, r, incidentClosedError())
		return
	case errors.Is(err, revisions.ErrCommandRoleDenied):
		requiredRole := "reviewer|admin"
		if deleting {
			requiredRole = "editor|reviewer|admin"
		}
		writeAPIError(w, r, forbiddenError(requiredRole))
		return
	case errors.Is(err, revisions.ErrRowVersionConflict):
		var conflict *revisions.RowVersionConflictError
		if errors.As(err, &conflict) {
			writeAPIError(w, r, rowVersionConflictError(conflict.Details()))
			return
		}
		writeAPIError(w, r, rowVersionConflictError(map[string]any{}))
		return
	case errors.Is(err, revisions.ErrRecordAlreadyDeleted):
		writeAPIError(w, r, recordAlreadyDeletedError())
		return
	case errors.Is(err, revisions.ErrRecordDeleteBlocked):
		var blocked *revisions.RecordDeleteBlockedError
		if errors.As(err, &blocked) {
			writeAPIError(w, r, recordDeleteBlockedError(blocked.Details()))
			return
		}
		writeAPIError(w, r, recordDeleteBlockedError(nil))
		return
	case errors.Is(err, revisions.ErrRecordRestoreBlocked):
		var blocked *revisions.RecordRestoreBlockedError
		if errors.As(err, &blocked) {
			writeAPIError(w, r, recordRestoreBlockedError(blocked.Details()))
			return
		}
		writeAPIError(w, r, recordRestoreBlockedError(nil))
		return
	case errors.Is(err, revisions.ErrRecordNotDeleted):
		writeAPIError(w, r, recordNotDeletedError())
		return
	case errors.Is(err, revisions.ErrRecordLocked):
		var locked *revisions.RecordLockedError
		recordIDText := recordID.String()
		if errors.As(err, &locked) {
			recordIDText = locked.RecordID.String()
		}
		writeAPIError(w, r, recordLockedError(recordIDText))
		return
	case err != nil:
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, platformhttpapi.InternalAPIError(err))
		return
	}
	_ = platformhttpapi.WriteSuccess(w, r, http.StatusOK, result)
}

func (s *service) requireIncidentMembership(ctx context.Context, incidentID uuid.UUID, userID uuid.UUID) (admission.Grant, *platformhttpapi.APIError) {
	grant, err := s.incidentAccess.Check(ctx, incidentID, userID, admission.Requirement{
		AllowedRoles: admission.RolesMember,
		Lifecycle:    admission.LifecycleAny,
	})
	switch {
	case admission.IsDenied(err, admission.DenialNotVisible):
		return admission.Grant{}, platformhttpapi.NotFound("incident_not_found")
	case err != nil:
		return admission.Grant{}, platformhttpapi.InternalAPIError(err)
	default:
		return grant, nil
	}
}

func roleIn(role string, allowed ...string) bool {
	for _, candidate := range allowed {
		if role == candidate {
			return true
		}
	}
	return false
}

func requireJSONContentType(r *http.Request, failure func(string, string) *platformhttpapi.APIError) *platformhttpapi.APIError {
	mediaType, _, err := mime.ParseMediaType(strings.TrimSpace(r.Header.Get("Content-Type")))
	if err != nil || !strings.EqualFold(mediaType, "application/json") {
		return failure("", "invalid_content_type")
	}
	return nil
}

func (s *service) slideSessionIfNeeded(ctx context.Context, principal *httpauth.Principal) error {
	return httpauth.SlideSessionIfNeeded(ctx, s.authStore, principal, s.now)
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *platformhttpapi.APIError) {
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = platformhttpapi.WriteErrorWithConflict(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details, apiErr.Conflict)
}

func invalidPaginationRequest(reasonCode string) *platformhttpapi.APIError {
	return &platformhttpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_pagination_request",
		Message: "invalid pagination request",
		Details: map[string]any{
			"reason_code": reasonCode,
		},
	}
}

func incidentClosedError() *platformhttpapi.APIError {
	return &platformhttpapi.APIError{Status: http.StatusConflict, Code: "incident_closed", Message: "incident closed", Details: map[string]any{}}
}
