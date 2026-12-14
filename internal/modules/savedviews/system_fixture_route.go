package savedviews

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// handleTestSystemCreate serves the test-only saved-view system fixture route
// (Testing Harness NLSpec TH-HARNESS-REQ-450). A test route is not a public
// operation, so it decodes its own body; this file is its only exemption from
// the backend-boundary request-body rule.
func (s *service) handleTestSystemCreate(w http.ResponseWriter, r *http.Request) {
	incidentID, err := uuid.Parse(r.PathValue("incident_id"))
	if err != nil {
		writeAPIError(w, r, httpapi.NotFound("incident_not_found"))
		return
	}
	request, apiErr := decodeSystemFixtureRequest(r.Body)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	record, err := s.application.createSystemFixture(r.Context(), incidentID, request, s.now())
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	_ = httpapi.WriteSuccess(w, r, http.StatusCreated, buildResource(record))
}
