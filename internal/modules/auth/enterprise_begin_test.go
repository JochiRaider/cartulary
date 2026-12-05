package auth

import (
	"context"
	"crypto/sha256"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/enterpriseauthtest"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/enterpriseauth"
)

// TestEnterpriseBeginStoresItsTransactionAfterTheRedirect_Unit proves the
// enterprise sign-in begin order: the provider redirect is built from the new
// transaction before the transaction is stored. A begin whose redirect cannot
// be built answers internal_error, stores no transaction and sets no
// browser-binding cookie. A begin that succeeds stores exactly the transaction
// its redirect was built from, and answers with the stored expiry.
func TestEnterpriseBeginStoresItsTransactionAfterTheRedirect_Unit(t *testing.T) {
	keys := loadUnitMasterKeys(t)
	now := time.Date(2026, time.December, 4, 23, 0, 0, 123456789, time.UTC)
	provider := authn.EnterpriseAuthProviderRecord{
		ID:            uuid.MustParse("40000000-0000-0000-0000-000000000001"),
		ProviderKey:   "corp-oidc",
		ProviderType:  "oidc",
		IsEnabled:     true,
		IsInteractive: true,
	}
	type outcome struct {
		recorder *httptest.ResponseRecorder
		built    []authn.EnterpriseAuthTransactionRecord
		stored   []authn.EnterpriseAuthTransactionRecord
	}
	// persisted is the transaction as the store returns it: PostgreSQL keeps
	// microseconds.
	persisted := func(transaction authn.EnterpriseAuthTransactionRecord) authn.EnterpriseAuthTransactionRecord {
		transaction.CreatedAt = transaction.CreatedAt.Truncate(time.Microsecond)
		transaction.ExpiresAt = transaction.ExpiresAt.Truncate(time.Microsecond)
		return transaction
	}
	begin := func(t *testing.T, redirect enterpriseauth.BeginRedirectBuilder, storeErr error) outcome {
		t.Helper()
		var result outcome
		store := &authStoreStub{
			getEnterpriseAuthProviderByKeyFunc: func(_ context.Context, providerKey string) (authn.EnterpriseAuthProviderRecord, error) {
				if providerKey != provider.ProviderKey {
					return authn.EnterpriseAuthProviderRecord{}, authn.ErrAuthProviderNotFound
				}
				return provider, nil
			},
			createEnterpriseAuthTxnFunc: func(_ context.Context, transaction authn.EnterpriseAuthTransactionRecord, pkceVerifierHash []byte) (authn.EnterpriseAuthTransactionRecord, error) {
				if len(pkceVerifierHash) != sha256.Size {
					t.Errorf("stored PKCE verifier hash has %d bytes, want %d", len(pkceVerifierHash), sha256.Size)
				}
				result.stored = append(result.stored, transaction)
				if storeErr != nil {
					return authn.EnterpriseAuthTransactionRecord{}, storeErr
				}
				return persisted(transaction), nil
			},
		}
		service := newUnitService(t, store, &hubStub{}, keys, now)
		service.protocol = enterpriseauthtest.DeterministicProtocol()
		service.protocol.BeginRedirect = func(provider authn.EnterpriseAuthProviderRecord, publicOrigin string, transaction authn.EnterpriseAuthTransactionRecord, pkceVerifier string, at time.Time) (enterpriseauth.BeginRedirect, error) {
			if len(result.stored) != 0 {
				t.Error("the transaction was stored before its redirect was built")
			}
			result.built = append(result.built, transaction)
			return redirect(provider, publicOrigin, transaction, pkceVerifier, at)
		}
		result.recorder = httptest.NewRecorder()
		serveAuth(t, service, result.recorder, newJSONRequest(t, http.MethodPost, "/api/v1/auth/providers/corp-oidc/begin", `{"return_to":"/incidents"}`))
		return result
	}
	requireNoBindingCookie := func(t *testing.T, recorder *httptest.ResponseRecorder) {
		t.Helper()
		for _, cookie := range recorder.Result().Cookies() {
			if cookie.Name == enterpriseAuthCookieName {
				t.Fatalf("a failed begin set the browser-binding cookie %q", cookie.Name)
			}
		}
	}

	t.Run("a redirect that cannot be built stores nothing", func(t *testing.T) {
		got := begin(t, func(authn.EnterpriseAuthProviderRecord, string, authn.EnterpriseAuthTransactionRecord, string, time.Time) (enterpriseauth.BeginRedirect, error) {
			return enterpriseauth.BeginRedirect{}, errors.New("signing certificate no longer valid")
		}, nil)
		requireErrorEnvelope(t, got.recorder, http.StatusInternalServerError, "internal_error", "")
		if len(got.built) != 1 || len(got.stored) != 0 {
			t.Fatalf("redirects built = %d, transactions stored = %d; want 1 and 0", len(got.built), len(got.stored))
		}
		requireNoBindingCookie(t, got.recorder)
	})

	t.Run("a store failure after the redirect answers internal_error", func(t *testing.T) {
		got := begin(t, enterpriseauthtest.DeterministicProtocol().BeginRedirect, errors.New("database unavailable"))
		requireErrorEnvelope(t, got.recorder, http.StatusInternalServerError, "internal_error", "")
		if len(got.built) != 1 || len(got.stored) != 1 {
			t.Fatalf("redirects built = %d, transactions stored = %d; want 1 and 1", len(got.built), len(got.stored))
		}
		requireNoBindingCookie(t, got.recorder)
	})

	t.Run("a successful begin stores the transaction its redirect was built from", func(t *testing.T) {
		got := begin(t, enterpriseauthtest.DeterministicProtocol().BeginRedirect, nil)
		if got.recorder.Code != http.StatusOK {
			t.Fatalf("begin status = %d, want 200: %s", got.recorder.Code, got.recorder.Body.String())
		}
		if len(got.built) != 1 || len(got.stored) != 1 {
			t.Fatalf("redirects built = %d, transactions stored = %d; want 1 and 1", len(got.built), len(got.stored))
		}
		transaction := got.stored[0]
		if !reflect.DeepEqual(got.built[0], transaction) {
			t.Fatalf("stored transaction differs from the one the redirect was built from:\nbuilt  %#v\nstored %#v", got.built[0], transaction)
		}
		if transaction.ProviderID != provider.ID || transaction.ProviderKey != provider.ProviderKey || transaction.ProviderType != provider.ProviderType ||
			transaction.ReturnTo != "/incidents" || transaction.State == nil || transaction.Nonce == nil || len(transaction.PKCEVerifierEnvelope) == 0 ||
			len(transaction.BrowserBindingHash) == 0 || transaction.RelayState != nil || transaction.SAMLRequestID != nil || transaction.ConsumedAt != nil {
			t.Fatalf("stored transaction does not open an OIDC sign-in for the provider: %#v", transaction)
		}
		if !transaction.CreatedAt.Equal(now) || !transaction.ExpiresAt.Equal(now.Add(authn.EnterpriseAuthTransactionTTL)) {
			t.Fatalf("stored transaction times = %s to %s, want %s plus %s", transaction.CreatedAt, transaction.ExpiresAt, now, authn.EnterpriseAuthTransactionTTL)
		}

		data := decodeSuccessData(t, got.recorder)
		redirectURL, err := url.Parse(data["redirect_url"].(string))
		if err != nil || redirectURL.Query().Get("state") != *transaction.State || redirectURL.Query().Get("nonce") != *transaction.Nonce {
			t.Fatalf("redirect_url %v does not carry the stored state and nonce (%v)", data["redirect_url"], err)
		}
		expiresAt, err := time.Parse(time.RFC3339Nano, data["expires_at"].(string))
		if err != nil || !expiresAt.Equal(persisted(transaction).ExpiresAt) {
			t.Fatalf("expires_at = %v, want the stored %s (%v)", data["expires_at"], persisted(transaction).ExpiresAt, err)
		}
		var bindingCookie *http.Cookie
		for _, cookie := range got.recorder.Result().Cookies() {
			if cookie.Name == enterpriseAuthCookieName {
				bindingCookie = cookie
			}
		}
		if bindingCookie == nil || bindingCookie.Value == "" {
			t.Fatal("a successful begin set no browser-binding cookie")
		}
	})
}
