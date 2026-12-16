package reportcomposition

import (
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

type routeService struct {
	store          *compositionStore
	incidentAccess *admission.Checker
	authStore      *authn.Store
	cursorCodec    *pagination.Codec
	now            func() time.Time
	previewJobs    PreviewJobPort
}

type RouteOptions struct {
	PreviewJobs PreviewJobPort
}

// RegisterRoutes binds the composition routes for central admission (Core 01
// REQ-01-707): the registry authenticates by each operation's declared
// security and admits incident_id, composition_id and composition_version
// before a handler runs. A malformed value receives the parameter's declared
// not-found response, which carries its validation_code.
func RegisterRoutes(options RouteOptions) httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		service, err := newService(deps, options)
		if err != nil {
			return err
		}
		return httpapi.BindAdmittedOwnerRoutes(mux, deps, "module.reportcomposition", map[string]http.HandlerFunc{
			"createReportComposition":        service.handleCreate,
			"freezeReportCompositionVersion": service.handleFreeze,
			"getReportComposition":           service.handleGet,
			"getReportCompositionVersion":    service.handleVersion,
			"listReportCompositions":         service.handleList,
			"previewReportComposition":       service.handlePreview,
			"retireReportComposition":        service.handleRetire,
			"updateReportCompositionDraft":   service.handleUpdate,
			"validateReportComposition":      service.handleValidate,
		})
	}
}

func newService(deps httpapi.DependencySet, options RouteOptions) (*routeService, error) {
	if options.PreviewJobs == nil {
		return nil, errors.New("report composition routes require Reporting preview job port")
	}
	if deps.CursorCodec == nil {
		return nil, errors.New("report composition routes require the pagination cursor codec")
	}
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	return &routeService{
		store:          newCompositionStore(deps.PostgresHandle()),
		incidentAccess: admission.NewChecker(deps.PostgresHandle()),
		authStore:      authn.NewStore(deps.PostgresHandle()),
		cursorCodec:    deps.CursorCodec,
		now:            now,
		previewJobs:    options.PreviewJobs,
	}, nil
}

// admittedIncident returns the principal and incident_id central admission
// established (REQ-01-707 steps 2 and 3); their absence is a binding error.
func admittedIncident(r *http.Request) (httpauth.Principal, uuid.UUID, *httpapi.APIError) {
	principal, authenticated := httpauth.AdmittedPrincipal(r)
	incidentID, identified := httpapi.PathUUID(r, "incident_id")
	if !authenticated || !identified {
		return httpauth.Principal{}, uuid.UUID{}, httpapi.InternalAPIError(errors.New("report composition route was not admitted centrally"))
	}
	return principal, incidentID, nil
}

// admittedComposition additionally returns the admitted composition_id.
func admittedComposition(r *http.Request) (httpauth.Principal, uuid.UUID, uuid.UUID, *httpapi.APIError) {
	principal, incidentID, apiErr := admittedIncident(r)
	if apiErr != nil {
		return httpauth.Principal{}, uuid.UUID{}, uuid.UUID{}, apiErr
	}
	compositionID, ok := httpapi.PathUUID(r, "composition_id")
	if !ok {
		return httpauth.Principal{}, uuid.UUID{}, uuid.UUID{}, httpapi.InternalAPIError(errors.New("report composition route did not admit composition_id"))
	}
	return principal, incidentID, compositionID, nil
}

func (s *routeService) handleList(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, apiErr := admittedIncident(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentMembership(r, incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-704 and REQ-01-707 step 5: the query is route handling, decided
	// after the incident's visibility.
	if apiErr := validateCompositionListQuery(r); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	binding, cursor, reason := s.cursorCodec.ResolveListRequest(r.URL.Query(), "report_compositions.list", principal.User.ID.String(), map[string]string{"incident_id": incidentID.String()})
	if reason != "" {
		writeAPIError(w, r, invalidPaginationRequest(reason))
		return
	}
	var after *listPosition
	if cursor != nil {
		position, ok := listPositionFromCursor(*cursor)
		if !ok {
			writeAPIError(w, r, invalidPaginationRequest(pagination.ReasonInvalidCursorToken))
			return
		}
		after = &position
	}
	// One row past the page says whether another page follows.
	views, positions, err := s.store.listResourcePage(r.Context(), incidentID, after, binding.Limit+1)
	if err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	var nextToken *string
	if len(views) > binding.Limit {
		views = views[:binding.Limit]
		token, err := s.cursorCodec.Encode(pagination.Cursor{
			Version:     pagination.CursorVersion,
			Mode:        pagination.ModeKeyset,
			Route:       binding.Route,
			ActorUserID: binding.ActorUserID,
			Limit:       binding.Limit,
			Scope:       binding.Scope,
			Position:    positions[binding.Limit-1].cursorPosition(),
		})
		if err != nil {
			writeAPIError(w, r, httpapi.InternalAPIError(err))
			return
		}
		nextToken = &token
	}
	if err := s.slideSessionIfNeeded(r, &principal); err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccessWithPaging(w, r, http.StatusOK, map[string]any{"composition_resources": views}, httpapi.PagingMeta{
		Limit:      binding.Limit,
		HasMore:    nextToken != nil,
		NextCursor: nextToken,
	})
}

func (s *routeService) handleCreate(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, apiErr := admittedIncident(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r, incidentID, principal.User.ID, admission.RolesEditorAdmin, "editor|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeCreateDraftRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	result, err := s.store.createDraft(r.Context(), incidentID, principal.User.ID, request, s.now())
	s.writeMutationResult(w, r, &principal, request.ClientTxnID, result, err)
}

func (s *routeService) handleGet(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentMembership(r, incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-704 and REQ-01-707 step 5: the singleton-query check is route
	// handling, decided after the incident's visibility (REQ-RC-031a).
	if apiErr := httpapi.ValidateSingletonReadQuery(r.URL.Query()); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	payload, err := s.store.readResourceView(r.Context(), incidentID, compositionID)
	if err != nil {
		s.writeReadError(w, r, err)
		return
	}
	if err := s.slideSessionIfNeeded(r, &principal); err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, payload)
}

func (s *routeService) handleUpdate(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r, incidentID, principal.User.ID, admission.RolesEditorAdmin, "editor|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeUpdateDraftRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	result, err := s.store.updateDraft(r.Context(), incidentID, compositionID, principal.User.ID, request, s.now())
	s.writeMutationResult(w, r, &principal, request.ClientTxnID, result, err)
}

func (s *routeService) handleRetire(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r, incidentID, principal.User.ID, admission.RolesEditorAdmin, "editor|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeDraftVersionRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	result, err := s.store.retireResource(r.Context(), incidentID, compositionID, principal.User.ID, request, s.now())
	s.writeMutationResult(w, r, &principal, request.ClientTxnID, result, err)
}

func (s *routeService) handleFreeze(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r, incidentID, principal.User.ID, admission.RolesEditorAdmin, "editor|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeDraftVersionRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	result, err := s.store.freezeVersion(r.Context(), incidentID, compositionID, principal.User.ID, request, s.now())
	s.writeMutationResult(w, r, &principal, request.ClientTxnID, result, err)
}

func (s *routeService) handleVersion(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	versionText, ok := httpapi.PathString(r, "composition_version")
	if !ok {
		writeAPIError(w, r, httpapi.InternalAPIError(errors.New("report composition route did not admit composition_version")))
		return
	}
	if _, apiErr := s.requireIncidentMembership(r, incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-704 and REQ-01-707 step 5: the singleton-query check is route
	// handling, decided after the incident's visibility (REQ-RC-031a).
	if apiErr := httpapi.ValidateSingletonReadQuery(r.URL.Query()); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// Central admission checked the declared syntax (REQ-RC-033).
	version, _ := selectedCompositionVersion(versionText)
	record, err := s.store.readIncidentVersion(r.Context(), incidentID, compositionID, version)
	if err != nil {
		s.writeReadError(w, r, err)
		return
	}
	if err := s.slideSessionIfNeeded(r, &principal); err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, newVersionView(record))
}

func (s *routeService) handleValidate(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentMembership(r, incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodeValidateRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	record, err := s.store.readResource(r.Context(), incidentID, compositionID)
	if err != nil {
		s.writeReadError(w, r, err)
		return
	}
	var summary validationSummary
	switch request.SourceKind {
	case sourceKindDraft:
		summary = validationSummaryForResource(record)
	case sourceKindVersion:
		version, err := s.store.readIncidentVersion(r.Context(), incidentID, compositionID, *request.CompositionVersion)
		if err != nil {
			s.writeReadError(w, r, err)
			return
		}
		summary = validationSummaryForVersion(record, version)
	case sourceKindInline:
		summary = validateInlineComposition(record, *request.InlineComposition)
	}
	if err := s.slideSessionIfNeeded(r, &principal); err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, summary)
}

func (s *routeService) handlePreview(w http.ResponseWriter, r *http.Request) {
	principal, incidentID, compositionID, apiErr := admittedComposition(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentMembership(r, incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	raw, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := decodePreviewRequest(raw)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	result, admitted, err := s.store.createPreviewAttempt(r.Context(), incidentID, compositionID, principal.User.ID, request, s.previewJobs, s.now())
	if err == nil && admitted != uuid.Nil {
		s.previewJobs.DispatchPreviewJob(admitted)
	}
	s.writeMutationResult(w, r, &principal, request.ClientTxnID, result, err)
}

func (s *routeService) requireIncidentMembership(r *http.Request, incidentID uuid.UUID, userID uuid.UUID) (admission.Grant, *httpapi.APIError) {
	grant, err := s.incidentAccess.Check(r.Context(), incidentID, userID, admission.Requirement{
		AllowedRoles: admission.RolesMember,
		Lifecycle:    admission.LifecycleAny,
	})
	return reportCompositionAdmissionResult(grant, err, "member")
}

func (s *routeService) requireIncidentRole(r *http.Request, incidentID uuid.UUID, userID uuid.UUID, roles admission.RoleSet, requiredRole string) (admission.Grant, *httpapi.APIError) {
	grant, err := s.incidentAccess.Check(r.Context(), incidentID, userID, admission.Requirement{
		AllowedRoles: roles,
		Lifecycle:    admission.LifecycleAny,
	})
	return reportCompositionAdmissionResult(grant, err, requiredRole)
}

func reportCompositionAdmissionResult(grant admission.Grant, err error, requiredRole string) (admission.Grant, *httpapi.APIError) {
	switch {
	case admission.IsDenied(err, admission.DenialNotVisible):
		return admission.Grant{}, httpapi.NotFound("incident_not_found")
	case admission.IsDenied(err, admission.DenialInsufficientRole):
		return admission.Grant{}, &httpapi.APIError{Status: http.StatusForbidden, Code: "authorization_denied", Details: map[string]any{"required_role": requiredRole}}
	case err != nil:
		return admission.Grant{}, httpapi.InternalAPIError(err)
	default:
		return grant, nil
	}
}

func (s *routeService) slideSessionIfNeeded(r *http.Request, principal *httpauth.Principal) error {
	return httpauth.SlideSessionIfNeeded(r.Context(), s.authStore, principal, s.now)
}

func (s *routeService) writeMutationResult(w http.ResponseWriter, r *http.Request, principal *httpauth.Principal, clientTxnID string, result mutationResult, err error) {
	if s.writeStoreError(w, r, err, clientTxnID) {
		return
	}
	if err := s.slideSessionIfNeeded(r, principal); err != nil {
		writeAPIError(w, r, httpapi.InternalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, result.status, result.payload)
}

// notFoundError is the one mapping of the store's two misses (Table 12-E):
// a composition the incident does not hold, and a version its composition
// does not hold. It is nil for any other error.
func notFoundError(err error) *httpapi.APIError {
	switch {
	case errors.Is(err, errVersionNotFound):
		return validationCodeError(http.StatusNotFound, "not_found", CodeVersionNotFound)
	case errors.Is(err, ErrNotFound):
		return validationCodeError(http.StatusNotFound, "not_found", CodeNotFound)
	}
	return nil
}

func (s *routeService) writeReadError(w http.ResponseWriter, r *http.Request, err error) {
	if apiErr := notFoundError(err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	writeAPIError(w, r, httpapi.InternalAPIError(err))
}

func (s *routeService) writeStoreError(w http.ResponseWriter, r *http.Request, err error, clientTxnID string) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, authn.ErrClientTxnConflict) {
		writeAPIError(w, r, httpapi.ClientTxnConflictError(clientTxnID))
		return true
	}
	if apiErr := notFoundError(err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return true
	}
	if errors.Is(err, errDraftVersionConflict) {
		writeAPIError(w, r, validationCodeError(http.StatusConflict, "conflict", CodeDraftVersionConflict))
		return true
	}
	if errors.Is(err, errResourceRetired) {
		writeAPIError(w, r, validationCodeError(http.StatusConflict, "conflict", CodeResourceRetired))
		return true
	}
	if errors.Is(err, errVersionBound) {
		writeAPIError(w, r, validationCodeError(http.StatusConflict, "conflict", CodeVersionBound))
		return true
	}
	if errors.Is(err, ErrPreviewInputRejected) {
		writeAPIError(w, r, validationCodeError(http.StatusBadRequest, "invalid_request", CodePreviewInputInvalid))
		return true
	}
	var validationErr *validationStoreError
	if errors.As(err, &validationErr) {
		if validationErr.Summary != nil {
			writeAPIError(w, r, validationSummaryError(validationErr.Status, validationErr.Code, *validationErr.Summary))
			return true
		}
		writeAPIError(w, r, validationCodeError(validationErr.Status, validationErr.Code, validationErr.ValidationCode))
		return true
	}
	writeAPIError(w, r, httpapi.InternalAPIError(err))
	return true
}

func validateCompositionListQuery(r *http.Request) *httpapi.APIError {
	for key := range r.URL.Query() {
		switch key {
		case "limit", "cursor_token", "page", "offset", "page_size", "block_size":
		default:
			return schemaFieldError(key, "unknown_query_member")
		}
	}
	return nil
}

func invalidPaginationRequest(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_pagination_request",
		Message: "invalid pagination request",
		Details: map[string]any{"reason_code": reasonCode},
	}
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError) {
	httpapi.WriteAPIError(w, r, apiErr)
}
