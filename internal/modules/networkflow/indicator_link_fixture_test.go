package networkflow

import (
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// Exercise the same object framing and admission sequence as the HTTP adapter:
// platform body admission under the operation's declaration, then member
// admission.
func decodeIndicatorLinkFixture(r *http.Request, limits EffectiveLimits) (indicatorLinkRequest, *httpapi.APIError) {
	resolved, err := operationRequest("nf.indicator_links.create", r.Body)
	if err != nil {
		panic(err)
	}
	raw, apiErr := httpapi.AdmitJSONBody(resolved)
	if apiErr != nil {
		return indicatorLinkRequest{}, apiErr
	}
	request, failure := decodeIndicatorLinkObject(raw, limits)
	return request, semanticHTTPError(failure)
}
