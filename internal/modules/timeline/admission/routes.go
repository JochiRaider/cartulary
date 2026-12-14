package admission

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/modules/timeline/valuecodec"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
	"github.com/JochiRaider/cartulary/internal/platform/httpauth"
	"github.com/google/uuid"
)

type Service struct {
	owner          RouteOwner
	incidentAccess incidentAdmissionChecker
	authStore      *authn.Store
	now            func() time.Time
}

// RouteOwner is the exact Timeline capability used by Timeline HTTP routes.
// Keeping the interface with the consumer prevents transport composition from
// acquiring unrelated Timeline mutation authority.
type RouteOwner interface {
	RecordIncident(context.Context, uuid.UUID) (uuid.UUID, error)
	GetTimeConversionProfile(context.Context, uuid.UUID, time.Time) (timeline.TimeConversionProfile, error)
	PutTimeConversionProfile(context.Context, authn.UserRecord, uuid.UUID, timeline.TimeConversionProfilePutRequest, time.Time) (timeline.TimeConversionProfile, error)
	MarkReviewedRow(context.Context, timeline.MarkReviewedCommand) (timeline.MutationResult, error)
}

var _ RouteOwner = (*timeline.Facade)(nil)

type incidentAdmissionChecker interface {
	Check(context.Context, uuid.UUID, uuid.UUID, admission.Requirement) (admission.Grant, error)
}

type RouteOptions struct {
	Owner RouteOwner
}

// RegisterRoutes binds the Timeline routes for central admission (Core 01
// REQ-01-707): the registry authenticates by each operation's declared
// security and admits incident_id or record_id before a handler runs.
func RegisterRoutes(options RouteOptions) httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		service, err := newService(deps, options.Owner)
		if err != nil {
			return err
		}
		return httpapi.BindAdmittedOwnerRoutes(mux, deps, "module.timeline", map[string]http.HandlerFunc{
			"getTimelineTimeConversionProfile": service.handleGetTimeConversionProfile,
			"markTimelineRecordReviewed":       service.handleMarkReviewed,
			"putTimelineTimeConversionProfile": service.handlePutTimeConversionProfile,
		})
	}
}

func newService(deps httpapi.DependencySet, owner RouteOwner) (*Service, error) {
	now := deps.Now
	if now == nil {
		now = func() time.Time { return time.Now().UTC() }
	}
	if owner == nil {
		return nil, errors.New("timeline route composition requires a façade")
	}
	return &Service{
		owner:          owner,
		incidentAccess: admission.NewChecker(deps.PostgresHandle()),
		authStore:      authn.NewStore(deps.PostgresHandle()),
		now:            now,
	}, nil
}

func (s *Service) handleMarkReviewed(w http.ResponseWriter, r *http.Request) {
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
	if _, apiErr := s.requireTimelineRole(r.Context(), recordID, principal.User.ID, admission.RolesReviewerAdmin, "reviewer|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := DecodeTimelineActionRequest(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}

	result, err := s.owner.MarkReviewedRow(r.Context(), timeline.MarkReviewedCommand{
		Actor:    principal.User,
		RecordID: recordID,
		Request:  request,
		RequestHash: ActionRequestHash(
			request.BaseRowVersion,
			request.ClientTxnID,
			request.Reason,
			nil,
		),
		RequestID: httpapi.RequestIDFromContext(r.Context()),
		Now:       s.now(),
	})
	if apiErr, ok := ClassifyMutationAPIError(err, MutationAPIErrorContext{
		ClientTxnID: request.ClientTxnID,
	}); ok {
		writeAPIError(w, r, apiErr)
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}

	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, result.Payload)
}

func (s *Service) handleGetTimeConversionProfile(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	incidentID, apiErr := admittedPathUUID(r, "incident_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentMembership(r.Context(), incidentID, principal.User.ID); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-611 and REQ-01-707 step 5: the singleton-read query check is
	// route handling, decided after the incident's visibility.
	if apiErr := httpapi.ValidateSingletonReadQuery(r.URL.Query()); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	profile, err := s.owner.GetTimeConversionProfile(r.Context(), incidentID, s.now())
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, buildTimeConversionProfilePayload(profile))
}

func (s *Service) handlePutTimeConversionProfile(w http.ResponseWriter, r *http.Request) {
	principal, apiErr := admittedPrincipal(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	incidentID, apiErr := admittedPathUUID(r, "incident_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r.Context(), incidentID, principal.User.ID, admission.RolesAdmin, "admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	request, apiErr := DecodeTimelineTimeConversionProfilePutRequest(members)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	profile, err := s.owner.PutTimeConversionProfile(r.Context(), principal.User, incidentID, request, s.now())
	if apiErr, ok := ClassifyMutationAPIError(err, MutationAPIErrorContext{}); ok {
		writeAPIError(w, r, apiErr)
		return
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if err := s.slideSessionIfNeeded(r.Context(), &principal); err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusOK, buildTimeConversionProfilePayload(profile))
}

func buildTimeConversionProfilePayload(profile timeline.TimeConversionProfile) map[string]any {
	return map[string]any{
		"incident_id":          profile.IncidentID.String(),
		"enabled":              profile.Enabled,
		"local_offset_minutes": derefInt(profile.LocalOffsetMinutes),
		"local_label":          valuecodec.OptionalString(profile.LocalLabel),
		"profile_version":      profile.ProfileVersion,
		"updated_at":           valuecodec.Timestamp(profile.UpdatedAt),
		"updated_by_user_id":   valuecodec.OptionalUUID(profile.UpdatedByUserID),
	}
}

func derefInt(value *int) any {
	if value == nil {
		return nil
	}
	return *value
}

func (s *Service) requireIncidentMembership(ctx context.Context, incidentID uuid.UUID, userID uuid.UUID) (admission.Grant, *httpapi.APIError) {
	return s.requireIncidentRole(ctx, incidentID, userID, admission.RolesMember, "")
}

func (s *Service) requireIncidentRole(ctx context.Context, incidentID uuid.UUID, userID uuid.UUID, roles admission.RoleSet, requiredRole string) (admission.Grant, *httpapi.APIError) {
	grant, err := s.incidentAccess.Check(ctx, incidentID, userID, admission.Requirement{AllowedRoles: roles, Lifecycle: admission.LifecycleAny})
	switch {
	case admission.IsDenied(err, admission.DenialNotVisible):
		return admission.Grant{}, httpapi.NotFound("incident_not_found")
	case admission.IsDenied(err, admission.DenialInsufficientRole):
		return admission.Grant{}, &httpapi.APIError{Status: http.StatusForbidden, Code: "authorization_denied", Message: "authorization denied", Details: map[string]any{"required_role": requiredRole}}
	case err != nil:
		return admission.Grant{}, internalAPIError(err)
	default:
		return grant, nil
	}
}

func (s *Service) requireTimelineRole(ctx context.Context, recordID uuid.UUID, userID uuid.UUID, roles admission.RoleSet, requiredRole string) (uuid.UUID, *httpapi.APIError) {
	incidentID, err := s.owner.RecordIncident(ctx, recordID)
	if errors.Is(err, timeline.ErrRecordNotFound) {
		return uuid.UUID{}, httpapi.NotFound("incident_not_found")
	}
	if err != nil {
		return uuid.UUID{}, internalAPIError(err)
	}
	if _, apiErr := s.requireIncidentRole(ctx, incidentID, userID, roles, requiredRole); apiErr != nil {
		return uuid.UUID{}, apiErr
	}
	return incidentID, nil
}

func (s *Service) slideSessionIfNeeded(ctx context.Context, principal *httpauth.Principal) error {
	return httpauth.SlideSessionIfNeeded(ctx, s.authStore, principal, s.now)
}

func writeAPIError(w http.ResponseWriter, r *http.Request, apiErr *httpapi.APIError) {
	message := apiErr.Message
	if message == "" {
		message = apiErr.Code
	}
	_ = httpapi.WriteErrorWithConflict(w, r, apiErr.Status, apiErr.Code, message, apiErr.Details, apiErr.Conflict)
}

// admittedPrincipal returns the principal central admission established
// (Core 01 REQ-01-707 step 2); its absence is a binding error.
func admittedPrincipal(r *http.Request) (httpauth.Principal, *httpapi.APIError) {
	principal, ok := httpauth.AdmittedPrincipal(r)
	if !ok {
		return httpauth.Principal{}, internalAPIError(errors.New("timeline route was not admitted centrally"))
	}
	return principal, nil
}

// admittedPathUUID returns a uuid path parameter central admission admitted
// (REQ-01-707 step 3); its absence is a binding error.
func admittedPathUUID(r *http.Request, name string) (uuid.UUID, *httpapi.APIError) {
	value, ok := httpapi.PathUUID(r, name)
	if !ok {
		return uuid.UUID{}, internalAPIError(fmt.Errorf("timeline route did not admit %s", name))
	}
	return value, nil
}
