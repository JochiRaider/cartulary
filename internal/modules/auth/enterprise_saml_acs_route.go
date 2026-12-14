package auth

import (
	"errors"
	"net/http"
	"strings"

	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/enterpriseauth"
)

// handleEnterpriseSAMLACS serves completeEnterpriseSAML, a browser protocol
// endpoint whose body is the identity provider's SAML HTTP-POST form, not
// JSON (Core 01 §3.3). It parses that form itself; this file is its only
// exemption from the backend-boundary request-body rule.
func (s *service) handleEnterpriseSAMLACS(w http.ResponseWriter, r *http.Request) {
	providerKey, ok := admittedProviderKey(w, r)
	if !ok {
		return
	}
	provider, apiErr := s.admitEnterpriseProvider(r.Context(), providerKey, "saml", false)
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	if err := r.ParseForm(); err != nil {
		writeAPIError(w, r, providerResponseRejected("missing_required_field"))
		return
	}
	relayState := strings.TrimSpace(r.Form.Get("RelayState"))
	if relayState == "" {
		writeAPIError(w, r, enterpriseTransactionRejected("not_found"))
		return
	}
	transaction, err := s.enterpriseStore.GetSAMLEnterpriseAuthTransactionForACS(r.Context(), providerKey, relayState, s.now())
	if err != nil {
		if errors.Is(err, authn.ErrEnterpriseTransactionNotFound) {
			writeAPIError(w, r, providerResponseRejected("relay_state_mismatch"))
			return
		}
		writeAPIError(w, r, s.enterpriseCompletionError(err))
		return
	}
	verified, apiErr := s.protocol.SAML.VerifyACS(r.Context(), enterpriseauth.SAMLACSVerificationRequest{
		Provider:     provider,
		Transaction:  transaction,
		Values:       r.Form,
		PublicOrigin: s.publicOrigin,
		Now:          s.now(),
	})
	if apiErr != nil {
		writeAPIError(w, r, apiErr)
		return
	}
	completionToken, err := authn.GenerateOpaqueToken()
	if err != nil {
		writeAPIError(w, r, internalAPIError(err))
		return
	}
	completionHash := authn.FingerprintToken(s.keys, completionToken)
	if _, err := s.enterpriseStore.StageSAMLEnterpriseAuthTransaction(r.Context(), providerKey, relayState, verified.ProviderSubject, completionHash, s.now()); err != nil {
		if errors.Is(err, authn.ErrEnterpriseTransactionNotFound) {
			writeAPIError(w, r, providerResponseRejected("relay_state_mismatch"))
			return
		}
		writeAPIError(w, r, s.enterpriseCompletionError(err))
		return
	}
	http.Redirect(w, r, enterpriseSAMLCompletionURL(providerKey, completionToken), http.StatusSeeOther)
}
