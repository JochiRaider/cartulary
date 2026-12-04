package harnesscontrol

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"sync/atomic"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

const custodyFaultPath = "/api/v1/test/incidents/{incident_id}/evidence/{record_id}/custody-state"

// maxCustodyFaultBody bounds the two-member request body.
const maxCustodyFaultBody = 4096

// Controls carries the custody fault route's Evidence projection refresher.
// Routes are composed before the projection runtime exists, so the harness
// server profile passes the refresher once the runtime is built and before
// the server accepts requests.
type Controls struct {
	projections atomic.Pointer[projectionRefresherBox]
}

type projectionRefresherBox struct{ refresher ProjectionRefresher }

func NewControls() *Controls {
	return &Controls{}
}

// ObserveProjections receives the refresher every Evidence product write uses.
func (controls *Controls) ObserveProjections(projections ProjectionRefresher) {
	controls.projections.Store(&projectionRefresherBox{refresher: projections})
}

func (controls *Controls) refresher() ProjectionRefresher {
	if box := controls.projections.Load(); box != nil {
		return box.refresher
	}
	return nil
}

// RegisterTestRoutes contributes the Evidence custody fault route. The test
// route guard checks host, origin and the test-route token before the
// handler decodes the body or reads the record.
func (controls *Controls) RegisterTestRoutes() httpapi.RouteRegistrar {
	return func(mux *http.ServeMux, deps httpapi.DependencySet) error {
		if !httpapi.TestRoutesEnabled(deps.Env) {
			return nil
		}
		guard, err := httpapi.NewTestRouteGuard(deps.Env)
		if err != nil {
			return err
		}
		db := deps.PostgresHandle()
		return httpapi.BindTestRoute(mux, deps, guard, http.MethodPost, custodyFaultPath, func(w http.ResponseWriter, r *http.Request) {
			incidentID, err := uuid.Parse(r.PathValue("incident_id"))
			if err != nil {
				httpapi.WriteAPIError(w, r, httpapi.NotFound("incident_not_found"))
				return
			}
			recordID, recordErr := uuid.Parse(r.PathValue("record_id"))
			lifecycleState, ok := decodeCustodyFaultRequest(r.Body)
			if !ok {
				writeInvalidCustodyFault(w, r)
				return
			}
			if recordErr != nil {
				httpapi.WriteAPIError(w, r, httpapi.NotFound("evidence_record_not_found"))
				return
			}
			result, err := SetCustodyFault(r.Context(), db, controls.refresher(), incidentID, recordID, lifecycleState)
			switch {
			case errors.Is(err, ErrIncidentNotFound):
				httpapi.WriteAPIError(w, r, httpapi.NotFound("incident_not_found"))
			case errors.Is(err, ErrEvidenceRecordNotFound):
				httpapi.WriteAPIError(w, r, httpapi.NotFound("evidence_record_not_found"))
			case errors.Is(err, ErrNotACustodyFault):
				writeInvalidCustodyFault(w, r)
			case err != nil:
				_ = httpapi.WriteError(w, r, http.StatusInternalServerError, "internal_error", "custody fault write failed", map[string]any{})
			default:
				_ = httpapi.WriteSuccess(w, r, http.StatusOK, result)
			}
		})
	}
}

// decodeCustodyFaultRequest admits exactly one strict JSON object holding
// schema_id and lifecycle_state as non-null strings, with the fixed schema_id.
func decodeCustodyFaultRequest(body io.Reader) (string, bool) {
	if body == nil {
		return "", false
	}
	object, err := httpapi.DecodeStrictJSONObject(io.LimitReader(body, maxCustodyFaultBody))
	if err != nil || len(object) != 2 {
		return "", false
	}
	var schemaID, lifecycleState *string
	if json.Unmarshal(object["schema_id"], &schemaID) != nil || json.Unmarshal(object["lifecycle_state"], &lifecycleState) != nil ||
		schemaID == nil || lifecycleState == nil || *schemaID != CustodyFaultSchemaID {
		return "", false
	}
	return *lifecycleState, true
}

func writeInvalidCustodyFault(w http.ResponseWriter, r *http.Request) {
	_ = httpapi.WriteError(w, r, http.StatusBadRequest, "invalid_mutation_payload", "invalid custody fault payload", map[string]any{})
}
