package workbook

import (
	"net/http"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func (s *service) handleBulkMutations(w http.ResponseWriter, r *http.Request) {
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
	viewSchemaID, apiErr := admittedPathString(r, "view_schema_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(
		r.Context(), incidentID, principal.User.ID,
		admission.RolesEditorReviewerAdmin, "editor|reviewer|admin",
	); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	provider, registered := s.contributions.BulkFor(viewSchemaID)
	if !registered {
		writeAPIError(w, r, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.UnsupportedViewSchema))
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	operation, failure, err := provider.DecodeBulk(members)
	if apiErr := decodeMutationAPIError(operation.execute != nil, failure, err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	outcome, err := operation.Execute(r.Context(), BulkCommand{
		Actor: principal.User, IncidentID: incidentID, ViewSchemaID: viewSchemaID,
		RequestID: httpapi.RequestIDFromContext(r.Context()), Now: s.now(),
	})
	result, outcomeErr := resolveMutationOutcome(outcome, err)
	writeResolvedMutationResult(w, r, s, &principal, result, outcomeErr)
}

func (s *service) handleClipboardPaste(w http.ResponseWriter, r *http.Request) {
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
	viewSchemaID, apiErr := admittedPathString(r, "view_schema_id")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(
		r.Context(), incidentID, principal.User.ID,
		admission.RolesEditorReviewerAdmin, "editor|reviewer|admin",
	); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	provider, registered := s.contributions.ClipboardFor(viewSchemaID)
	if !registered {
		writeAPIError(w, r, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.UnsupportedViewSchema))
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	operation, failure, err := provider.DecodeClipboard(members)
	if apiErr := decodeMutationAPIError(operation.execute != nil, failure, err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	outcome, err := operation.Execute(r.Context(), ClipboardCommand{
		Actor: principal.User, IncidentID: incidentID, ViewSchemaID: viewSchemaID,
		RequestID: httpapi.RequestIDFromContext(r.Context()), Now: s.now(),
	})
	result, outcomeErr := resolveMutationOutcome(outcome, err)
	writeResolvedMutationResult(w, r, s, &principal, result, outcomeErr)
}
