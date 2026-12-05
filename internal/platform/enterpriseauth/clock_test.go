package enterpriseauth

import (
	"bytes"
	"compress/flate"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/beevik/etree"

	"github.com/JochiRaider/cartulary/internal/platform/httpapi"
)

// pastSAMLCertificate is valid only on 2020-01-01 (UTC), so the wall clock
// always lies after it and only an injected clock can admit it.
func pastSAMLCertificate(t *testing.T) *x509.Certificate {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	template := &x509.Certificate{
		SerialNumber: big.NewInt(2020),
		NotBefore:    time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC),
		NotAfter:     time.Date(2020, 1, 2, 0, 0, 0, 0, time.UTC),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certificate, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return certificate
}

// samlRequestIssueInstant decodes the AuthnRequest a redirect-binding URL
// carries and returns its IssueInstant.
func samlRequestIssueInstant(t *testing.T, redirect string) time.Time {
	t.Helper()
	parsed, err := url.Parse(redirect)
	if err != nil {
		t.Fatal(err)
	}
	deflated, err := base64.StdEncoding.DecodeString(parsed.Query().Get("SAMLRequest"))
	if err != nil {
		t.Fatal(err)
	}
	inflated, err := io.ReadAll(flate.NewReader(bytes.NewReader(deflated)))
	if err != nil {
		t.Fatal(err)
	}
	document := etree.NewDocument()
	if err := document.ReadFromBytes(inflated); err != nil || document.Root() == nil {
		t.Fatalf("parse AuthnRequest: %v", err)
	}
	issued, err := time.Parse(time.RFC3339Nano, document.Root().SelectAttrValue("IssueInstant", ""))
	if err != nil {
		t.Fatalf("AuthnRequest IssueInstant: %v", err)
	}
	return issued
}

func requireMissingClock(t *testing.T, apiErr *httpapi.APIError) {
	t.Helper()
	if apiErr == nil || apiErr.Status != http.StatusInternalServerError || apiErr.Code != "internal_error" {
		t.Fatalf("zero request time = %#v, want the fail-closed internal error", apiErr)
	}
}

// TestEnterpriseAuthReadsOneInjectedClock pins that enterprise authentication
// takes now from its caller's injected clock: certificate validity, the
// AuthnRequest issue instant and manifest admission all follow it, and a
// caller that supplies none fails closed instead of reading the wall clock.
func TestEnterpriseAuthReadsOneInjectedClock(t *testing.T) {
	certificate := pastSAMLCertificate(t)
	inside := time.Date(2020, 1, 1, 12, 0, 0, 0, time.UTC)

	t.Run("signing certificate validity follows the injected clock", func(t *testing.T) {
		provider, _ := samlVerifierFixture(t)
		provider.SAMLIDPSigningCertificate = []string{base64.StdEncoding.EncodeToString(certificate.Raw)}
		if err := admitSAMLSigningCertificate(certificate, inside); err != nil {
			t.Fatalf("certificate refused inside its validity on the injected clock: %v", err)
		}
		if _, err := samlServiceProvider(provider, "https://cartulary.example.test", inside); err != nil {
			t.Fatalf("service provider refused a certificate valid on the injected clock: %v", err)
		}
		for name, at := range map[string]time.Time{
			"before NotBefore": certificate.NotBefore.Add(-time.Second),
			"at NotAfter":      certificate.NotAfter,
			"wall clock":       time.Now(),
			"zero":             {},
		} {
			if admitSAMLSigningCertificate(certificate, at) == nil {
				t.Fatalf("certificate admitted %s (%v)", name, at)
			}
			if _, err := samlServiceProvider(provider, "https://cartulary.example.test", at); err == nil {
				t.Fatalf("service provider admitted the certificate %s (%v)", name, at)
			}
		}
	})

	t.Run("the SAML redirect is issued at the injected instant", func(t *testing.T) {
		provider, transaction := samlVerifierFixture(t)
		provider.SAMLIDPSigningCertificate = []string{base64.StdEncoding.EncodeToString(certificate.Raw)}
		begin, err := BuildBeginRedirect(provider, "https://cartulary.example.test", transaction, "", inside)
		if err != nil {
			t.Fatalf("build SAML redirect on the injected clock: %v", err)
		}
		if issued := samlRequestIssueInstant(t, begin.URL); !issued.Equal(inside) {
			t.Fatalf("AuthnRequest IssueInstant = %v, want the injected %v", issued, inside)
		}
	})

	t.Run("a zero request time fails closed everywhere", func(t *testing.T) {
		provider, transaction := samlVerifierFixture(t)
		if _, err := BuildBeginRedirect(provider, "https://cartulary.example.test", transaction, "", time.Time{}); !errors.Is(err, errMissingClock) {
			t.Fatalf("redirect without a clock = %v", err)
		}
		saml := signedSAMLFixture(t)
		saml.Now = time.Time{}
		_, apiErr := (ProductionSAMLVerifier{}).VerifyACS(context.Background(), saml)
		requireMissingClock(t, apiErr)
		// The OIDC check precedes every field and network step.
		_, apiErr = (ProductionOIDCVerifier{}).VerifyCallback(context.Background(), OIDCCallbackVerificationRequest{})
		requireMissingClock(t, apiErr)
		reads := 0
		_, err := LoadProviderManifest(providerManifestConfig("/operator/private/providers.json"), nil, documentReadFunc(func(string, int64) ([]byte, DocumentReadFailure) {
			reads++
			return nil, DocumentUnavailable
		}), time.Time{})
		if !errors.Is(err, errMissingClock) || reads != 0 {
			t.Fatalf("manifest without a clock = %v after %d reads", err, reads)
		}
	})
}
