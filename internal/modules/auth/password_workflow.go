package auth

import (
	"bytes"
	"errors"
	"net/http"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// beginPasswordWorkflow admits bounded password work. A nil workflow means the
// response has been written: a retryable 503 when capacity is exhausted.
func beginPasswordWorkflow(w http.ResponseWriter, r *http.Request) *authn.PasswordWorkflow {
	workflow, err := authn.BeginPasswordWorkflow(r.Context())
	if errors.Is(err, authn.ErrAuthenticationCapacity) {
		w.Header().Set("Retry-After", "1")
		_ = httpapi.WriteErrorWithOptions(w, r, http.StatusServiceUnavailable, "authentication_capacity_exhausted", "authentication capacity exhausted", map[string]any{}, httpapi.ErrorOptions{Retryable: true})
		return nil
	}
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return nil
	}
	return workflow
}

// admitCredentialMutation is the one admission step for a password-bearing
// credential mutation that carries a client transaction. A completed receipt
// for the key is answered before capacity admission and password work: the
// stored response for an equal request, client_txn_conflict for a divergent
// one. Only a request without a completed receipt acquires password work, and
// the store still rechecks the receipt inside its transaction for concurrent
// races. A nil workflow means the response has been written.
func (s *service) admitCredentialMutation(w http.ResponseWriter, r *http.Request, key authn.RouteIdempotencyKey, requestHash []byte) *authn.PasswordWorkflow {
	existing, err := s.credentialStore.GetRouteIdempotency(r.Context(), key)
	switch {
	case errors.Is(err, authn.ErrNotFound):
		return beginPasswordWorkflow(w, r)
	case err != nil:
		writeAPIError(w, r, internalAPIError(err))
	case !bytes.Equal(existing.RequestHash, requestHash):
		writeAPIError(w, r, httpapi.ClientTxnConflictError(key.ClientTxnID))
	default:
		payload, err := decodeStoredResponse(existing.ResponseJSON)
		if err != nil {
			writeAPIError(w, r, internalAPIError(err))
			return nil
		}
		// Completed replay answers 200, including a first create that answered 201.
		_ = httpapi.WriteSuccess(w, r, http.StatusOK, payload)
	}
	return nil
}
