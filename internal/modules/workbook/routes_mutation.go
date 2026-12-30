package workbook

import (
	"net/http"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

func (s *service) handleCreate(w http.ResponseWriter, r *http.Request) {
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
	schema, apiErr := admittedPathViewSchema(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if _, apiErr := s.requireIncidentRole(r.Context(), incidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	provider, registered := s.contributions.CreateFor(schema.ViewSchemaID)
	if !registered {
		writeAPIError(w, r, httpapi.InvalidMutationPayload("view_schema_id", mutationreason.UnsupportedViewSchema))
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	operation, failure, err := provider.DecodeCreate(members)
	if apiErr := decodeMutationAPIError(operation.execute != nil, failure, err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	ctx, finishTelemetry := s.startWorkbookMutation(r.Context(), schema.ViewSchemaID, "create")
	outcome, err := operation.Execute(ctx, CreateCommand{
		Actor:        principal.User,
		IncidentID:   incidentID,
		ViewSchemaID: schema.ViewSchemaID,
		RequestID:    httpapi.RequestIDFromContext(ctx),
		Now:          s.now(),
	})
	result, outcomeErr := resolveMutationOutcome(outcome, err)
	telemetryResult, telemetryErrorCode := workbookAPIErrorTelemetry(outcomeErr)
	finishTelemetry(telemetryResult, telemetryErrorCode)
	writeResolvedMutationResult(w, r, s, &principal, result, outcomeErr)
}

func (s *service) handlePatch(w http.ResponseWriter, r *http.Request) {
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
	target, err := s.recordTargets.ResolveRecordTarget(r.Context(), recordID)
	switch {
	case isRecordTargetNotFound(err):
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	case err != nil:
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if _, apiErr := s.requireIncidentRole(r.Context(), target.IncidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	provider, registered := s.contributions.PatchFor(target.RecordType)
	if !registered {
		// REQ-01-705: a soft-deleted record is classified before its type, so a
		// deleted record of a type without a patch owner must be restored first.
		if target.LifecycleState == RecordLifecycleDeleted {
			writeAPIError(w, r, recordDeletedAPIError())
			return
		}
		// A type that views serve without a patch-writable field is handled
		// here: its patch is rejected by field under REQ-01-310. Only a type
		// that no view serves is one this route does not handle.
		views, served := s.contributions.ReadOnlyViewsFor(target.RecordType)
		if !served {
			writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
			return
		}
		members, apiErr := httpapi.AdmitJSONBody(r)
		if apiErr != nil {
			writeAPIError(w, r, apiErr)
			return
		}
		writeAPIError(w, r, rejectReadOnlyPatch(views, members))
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	operation, failure, err := provider.DecodePatch(members)
	if apiErr := decodeMutationAPIError(operation.execute != nil, failure, err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	ctx, finishTelemetry := s.startWorkbookMutation(r.Context(), operation.AdmittedViewSchemaID(), "patch")
	outcome, err := operation.Execute(ctx, PatchCommand{
		Actor:                   principal.User,
		RecordID:                recordID,
		AuthoritativeRecordType: target.RecordType,
		RequestID:               httpapi.RequestIDFromContext(ctx),
		Now:                     s.now(),
	})
	result, outcomeErr := resolveMutationOutcome(outcome, err)
	telemetryResult, telemetryErrorCode := workbookAPIErrorTelemetry(outcomeErr)
	finishTelemetry(telemetryResult, telemetryErrorCode)
	writeResolvedMutationResult(w, r, s, &principal, result, outcomeErr)
}

func (s *service) handleConflictResolve(w http.ResponseWriter, r *http.Request) {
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
	target, err := s.recordTargets.ResolveRecordTarget(r.Context(), recordID)
	switch {
	case isRecordTargetNotFound(err):
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	case err != nil:
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	if _, apiErr := s.requireIncidentRole(r.Context(), target.IncidentID, principal.User.ID, admission.RolesEditorReviewerAdmin, "editor|reviewer|admin"); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	// REQ-01-707: admission checked the token's syntax only; whether it
	// names this record's conflict is route handling, after the role gate.
	token, apiErr := admittedPathString(r, "conflict_token")
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	claims, valid := s.conflictTokens.DecodeConflictToken(token)
	if !valid || claims.RecordID != recordID {
		writeAPIError(w, r, httpapi.InvalidMutationPayload("conflict_token", mutationreason.InvalidValue))
		return
	}
	provider, registered := s.contributions.ConflictFor(target.RecordType)
	if !registered {
		writeAPIError(w, r, httpapi.InvalidMutationPayload("conflict_token", mutationreason.InvalidValue))
		return
	}
	// REQ-03-075: the provider verifies the token's route and view binding
	// before the body is decoded.
	decoder, failure := provider.AdmitConflictToken(token, claims)
	if failure != nil {
		writeAPIError(w, r, mutationFailureAPIError(failure))
		return
	}
	members, apiErr := httpapi.AdmitJSONBody(r)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	operation, failure, err := decoder.DecodeConflict(members)
	if apiErr := decodeMutationAPIError(operation.execute != nil, failure, err); apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	outcome, err := operation.Execute(r.Context(), ConflictCommand{
		Actor:                   principal.User,
		RecordID:                recordID,
		AuthoritativeRecordType: target.RecordType,
		Claims:                  claims,
		RequestID:               httpapi.RequestIDFromContext(r.Context()),
		Now:                     s.now(),
	})
	result, outcomeErr := resolveMutationOutcome(outcome, err)
	writeResolvedMutationResult(w, r, s, &principal, result, outcomeErr)
}
