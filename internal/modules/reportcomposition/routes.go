package reportcomposition

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/JochiRaider/cartulary/internal/platform/listquery"
	"github.com/JochiRaider/cartulary/internal/platform/pagination"
)

// Route keys: each names a route's idempotency scope, or the list's cursor
// binding.
const (
	routeKeyList   = "report_compositions.list"
	routeKeyCreate = "report_compositions.create"
	routeKeyUpdate = "report_compositions.update"
	routeKeyRetire = "report_compositions.retire"
	routeKeyFreeze = "report_compositions.freeze"
	// PreviewRouteKey is the preview route's idempotency key, which Reporting's
	// preview Jobs and their receipt reconciliation carry.
	PreviewRouteKey = "report_compositions.preview"
)

// minimumRole is a Table 6-A minimum incident role.
type minimumRole struct {
	roles admission.RoleSet
	name  string
}

var (
	viewerRole = minimumRole{roles: admission.RolesMember, name: "member"}
	editorRole = minimumRole{roles: admission.RolesEditorAdmin, name: "editor|admin"}
)

// operation is one Table 6-A route: its minimum role, whether its path names
// a composition, whether it takes a JSON body, and what it does once
// admitted. serve takes every operation through the same steps.
type operation struct {
	role        minimumRole
	composition bool
	body        bool
	run         func(*routeService, *call) (answer, error)
}

var operations = map[string]operation{
	"listReportCompositions":         {role: viewerRole, run: (*routeService).list},
	"createReportComposition":        {role: editorRole, body: true, run: (*routeService).create},
	"getReportComposition":           {role: viewerRole, composition: true, run: (*routeService).get},
	"updateReportCompositionDraft":   {role: editorRole, composition: true, body: true, run: (*routeService).update},
	"retireReportComposition":        {role: editorRole, composition: true, body: true, run: (*routeService).retire},
	"freezeReportCompositionVersion": {role: editorRole, composition: true, body: true, run: (*routeService).freeze},
	"getReportCompositionVersion":    {role: viewerRole, composition: true, run: (*routeService).version},
	"validateReportComposition":      {role: viewerRole, composition: true, body: true, run: (*routeService).validate},
	"previewReportComposition":       {role: viewerRole, composition: true, body: true, run: (*routeService).preview},
}

// call is an admitted request.
type call struct {
	request       *http.Request
	actor         uuid.UUID
	incidentID    uuid.UUID
	compositionID uuid.UUID
	body          map[string]json.RawMessage
	// clientTxnID is a mutation's idempotency key, which its decoder sets,
	// for a client_txn_conflict answer.
	clientTxnID string
}

func (c *call) context() context.Context { return c.request.Context() }

// answer is an operation's success: its status and payload, and the list's
// paging.
type answer struct {
	status  int
	payload any
	paging  *httpapi.PagingMeta
}

func mutated(result mutationResult, err error) (answer, error) {
	return answer{status: result.status, payload: result.payload}, err
}

type routeService struct {
	store          *compositionStore
	incidentAccess *admission.Checker
	authStore      *authn.Store
	cursorCodec    *pagination.Codec
	now            func() time.Time
	previewJobs    PreviewJobPort
}

// RegisterRoutes binds the composition routes for central admission (Core 01
// REQ-01-707): the registry authenticates by each operation's declared
// security and admits incident_id, composition_id and composition_version
// before a handler runs. A malformed value receives the parameter's declared
// not-found response, which carries its validation_code. Preview hands its
// Jobs to Reporting through previewJobs, which the routes require.
func RegisterRoutes(previewJobs PreviewJobPort) httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		if previewJobs == nil {
			return errors.New("report composition routes require Reporting preview job port")
		}
		if deps.CursorCodec == nil {
			return errors.New("report composition routes require the pagination cursor codec")
		}
		now := deps.Now
		if now == nil {
			now = func() time.Time { return time.Now().UTC() }
		}
		service := &routeService{
			store:          newCompositionStore(deps.PostgresHandle()),
			incidentAccess: admission.NewChecker(deps.PostgresHandle()),
			authStore:      authn.NewStore(deps.PostgresHandle()),
			cursorCodec:    deps.CursorCodec,
			now:            now,
			previewJobs:    previewJobs,
		}
		handlers := make(map[string]http.HandlerFunc, len(operations))
		for operationID, op := range operations {
			handlers[operationID] = service.handler(op)
		}
		return httpapi.BindAdmittedOwnerRoutes(mux, deps, "module.reportcomposition", handlers)
	}
}

func (s *routeService) handler(op operation) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := s.serve(r, op)
		switch {
		case err != nil:
			httpapi.WriteAPIError(w, r, failure(err))
		case result.paging != nil:
			_ = httpapi.WriteSuccessWithPaging(w, r, result.status, result.payload, *result.paging)
		default:
			_ = httpapi.WriteSuccess(w, r, result.status, result.payload)
		}
	}
}

// serve runs an operation. Central admission has authenticated the caller
// and admitted the path (REQ-01-707 steps 2 and 3); their absence is a
// binding error. The incident's visibility and the route's minimum role come
// next, then the body, then the operation, and a success slides the session.
func (s *routeService) serve(r *http.Request, op operation) (answer, error) {
	principal, authenticated := httpauth.AdmittedPrincipal(r)
	incidentID, identified := httpapi.PathUUID(r, "incident_id")
	c := &call{request: r, actor: principal.User.ID, incidentID: incidentID}
	if op.composition {
		var named bool
		c.compositionID, named = httpapi.PathUUID(r, "composition_id")
		identified = identified && named
	}
	if !authenticated || !identified {
		return answer{}, errors.New("report composition route was not admitted centrally")
	}
	if err := s.requireRole(c, op.role); err != nil {
		return answer{}, err
	}
	if op.body {
		raw, apiErr := httpapi.AdmitJSONBody(r)
		if apiErr != nil {
			return answer{}, core(apiErr)
		}
		if rejected := nulFreeBody(raw); rejected != nil {
			return answer{}, rejected
		}
		c.body = raw
	}
	result, err := op.run(s, c)
	if errors.Is(err, authn.ErrClientTxnConflict) {
		return answer{}, core(httpapi.ClientTxnConflictError(c.clientTxnID))
	}
	if err != nil {
		return answer{}, err
	}
	if err := httpauth.SlideSessionIfNeeded(r.Context(), s.authStore, &principal, s.now); err != nil {
		return answer{}, err
	}
	return result, nil
}

// requireRole is the incident gate (Core 01 REQ-01-704): an incident the
// caller cannot see is not found, and a role below the route's minimum is
// denied.
func (s *routeService) requireRole(c *call, role minimumRole) error {
	_, err := s.incidentAccess.Check(c.context(), c.incidentID, c.actor, admission.Requirement{
		AllowedRoles: role.roles,
		Lifecycle:    admission.LifecycleAny,
	})
	switch {
	case admission.IsDenied(err, admission.DenialNotVisible):
		return core(httpapi.NotFound("incident_not_found"))
	case admission.IsDenied(err, admission.DenialInsufficientRole):
		return core(&httpapi.APIError{Status: http.StatusForbidden, Code: "authorization_denied", Details: map[string]any{"required_role": role.name}})
	}
	return err
}

// readQuery checks a singleton read's query. REQ-01-704 and REQ-01-707 step 5
// make it route handling, decided after the incident's visibility
// (REQ-RC-031a).
func readQuery(c *call) error {
	return core(httpapi.ValidateSingletonReadQuery(c.request.URL.Query()))
}

func (s *routeService) list(c *call) (answer, error) {
	// Core 01 REQ-01-583: the list query is the platform's, checked after
	// the incident's visibility like any route handling.
	query, queryErr := listquery.Parse(c.request.URL.RawQuery, listquery.Config{})
	if queryErr != nil {
		if queryErr.Kind == listquery.ErrorKindPagination {
			return answer{}, core(invalidPaginationRequest(queryErr.ReasonCode))
		}
		return answer{}, core(&httpapi.APIError{Status: http.StatusBadRequest, Code: "invalid_list_query", Message: "invalid list query", Details: map[string]any{"reason_code": queryErr.ReasonCode}})
	}
	binding, cursor, reason := s.cursorCodec.ResolveListRequest(query.Values, routeKeyList, c.actor.String(), map[string]string{"incident_id": c.incidentID.String()})
	if reason != "" {
		return answer{}, core(invalidPaginationRequest(reason))
	}
	var after *listPosition
	if cursor != nil {
		position, ok := listPositionFromCursor(*cursor)
		if !ok {
			return answer{}, core(invalidPaginationRequest(pagination.ReasonInvalidCursorToken))
		}
		after = &position
	}
	// One row past the page says whether another page follows.
	views, positions, err := s.store.listResourcePage(c.context(), c.incidentID, after, binding.Limit+1)
	if err != nil {
		return answer{}, err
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
			return answer{}, err
		}
		nextToken = &token
	}
	return answer{
		status:  http.StatusOK,
		payload: map[string]any{"composition_resources": views},
		paging:  &httpapi.PagingMeta{Limit: binding.Limit, HasMore: nextToken != nil, NextCursor: nextToken},
	}, nil
}

func (s *routeService) create(c *call) (answer, error) {
	request, err := decodeCreateDraftRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.createDraft(c.context(), c.incidentID, c.actor, request, s.now()))
}

func (s *routeService) get(c *call) (answer, error) {
	if err := readQuery(c); err != nil {
		return answer{}, err
	}
	view, err := s.store.readResourceView(c.context(), c.incidentID, c.compositionID)
	return answer{status: http.StatusOK, payload: view}, err
}

func (s *routeService) update(c *call) (answer, error) {
	request, err := decodeUpdateDraftRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.updateDraft(c.context(), c.incidentID, c.compositionID, c.actor, request, s.now()))
}

func (s *routeService) retire(c *call) (answer, error) {
	request, err := decodeDraftVersionRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.retireResource(c.context(), c.incidentID, c.compositionID, c.actor, request, s.now()))
}

func (s *routeService) freeze(c *call) (answer, error) {
	request, err := decodeDraftVersionRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	return mutated(s.store.freezeVersion(c.context(), c.incidentID, c.compositionID, c.actor, request, s.now()))
}

func (s *routeService) version(c *call) (answer, error) {
	versionText, ok := httpapi.PathString(c.request, "composition_version")
	if !ok {
		return answer{}, errors.New("report composition route did not admit composition_version")
	}
	if err := readQuery(c); err != nil {
		return answer{}, err
	}
	// Central admission checked the declared syntax (REQ-RC-033).
	version, _ := selectedCompositionVersion(versionText)
	view, err := s.store.readVersionView(c.context(), c.incidentID, c.compositionID, version)
	return answer{status: http.StatusOK, payload: view}, err
}

func (s *routeService) validate(c *call) (answer, error) {
	request, err := decodeValidateRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	record, err := s.store.readResource(c.context(), c.incidentID, c.compositionID)
	if err != nil {
		return answer{}, err
	}
	var summary validationSummary
	switch request.SourceKind {
	case sourceKindDraft:
		summary = validationSummaryForResource(record)
	case sourceKindVersion:
		version, err := s.store.readIncidentVersion(c.context(), c.incidentID, c.compositionID, *request.CompositionVersion)
		if err != nil {
			return answer{}, err
		}
		if summary, err = validationSummaryForVersion(record, version); err != nil {
			return answer{}, err
		}
	case sourceKindInline:
		if summary, err = validateInlineComposition(record, *request.InlineComposition); err != nil {
			return answer{}, err
		}
	}
	return answer{status: http.StatusOK, payload: summary}, nil
}

func (s *routeService) preview(c *call) (answer, error) {
	request, err := decodePreviewRequest(c.body)
	if err != nil {
		return answer{}, err
	}
	c.clientTxnID = request.ClientTxnID
	result, admitted, err := s.store.createPreviewAttempt(c.context(), c.incidentID, c.compositionID, c.actor, request, s.previewJobs, s.now())
	if err == nil && admitted != uuid.Nil {
		s.previewJobs.DispatchPreviewJob(admitted)
	}
	return mutated(result, err)
}

func invalidPaginationRequest(reasonCode string) *httpapi.APIError {
	return &httpapi.APIError{
		Status:  http.StatusBadRequest,
		Code:    "invalid_pagination_request",
		Message: "invalid pagination request",
		Details: map[string]any{"reason_code": reasonCode},
	}
}
