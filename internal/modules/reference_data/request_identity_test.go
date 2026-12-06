package reference_data

import (
	"encoding/hex"
	"errors"
	"strings"
	"testing"

	"github.com/google/uuid"
)

// testDurableRequestIdentity proves that the application identity reproduces
// the hand-written frozen vectors byte for byte, so retained receipts and Job
// admissions keep replaying, and that selector rejections stay request
// statements. The decoder-to-identity cases show the transport supplies
// semantic values only.
func testDurableRequestIdentity(t *testing.T) {
	actor := uuid.MustParse("6f3e2a8c-1d4b-4c55-9a7e-0b1c2d3e4f50")
	operation := uuid.MustParse("0d9c8b7a-6e5f-4a3b-8c2d-1e0f9a8b7c6d")
	digest := strings.Repeat("0123456789abcdef", 4)
	reason := "retire <old> & \"draft\" café\nsecond line"
	refresh := "refresh"

	t.Run("verification", func(t *testing.T) {
		for _, tc := range []struct {
			name      string
			request   VerificationRequest
			container *string
			want      string
			scope     string
		}{
			{"user import", VerificationRequest{Kind: "import", ActorUserID: actor, ClientTxnID: "txn-import"}, &digest, FrozenImportIdentity(digest), "deployment"},
			{"local operator import", VerificationRequest{Kind: "import", OperatorOperationID: operation, ClientTxnID: operation.String()}, &digest, FrozenImportIdentity(digest), "deployment"},
			{"reverify", VerificationRequest{Kind: "reverify", ActorUserID: actor, ClientTxnID: "txn-rp-reverify-v2", PackKeys: []string{"type_registry.host"}, KeysProvided: true, PackVersion: "2"}, nil, FrozenReverifyIdentity, "type_registry.host:2"},
			{"reverify with reason", VerificationRequest{Kind: "reverify", ActorUserID: actor, ClientTxnID: "txn-reason", PackKeys: []string{"type_registry.host"}, KeysProvided: true, PackVersion: "2", Reason: &reason}, nil, `{"container_sha256":null,"kind":"reverify","pack_keys":["type_registry.host"],"pack_version":"2","reason":"retire <old> & \"draft\" café\nsecond line","schema_id":"cartulary.reference_pack_verification_request.v2"}`, "type_registry.host:2"},
			{"refresh duplicate selector", VerificationRequest{Kind: refresh, ActorUserID: actor, ClientTxnID: "txn-rp-refresh", PackKeys: []string{"type_registry.host", "type_registry.host"}, KeysProvided: true}, nil, FrozenRefreshIdentity, "deployment"},
			{"refresh unsorted selector", VerificationRequest{Kind: refresh, ActorUserID: actor, ClientTxnID: "txn-sorted", PackKeys: []string{"type_registry.host", "type_registry.evidence", "type_registry.host"}, KeysProvided: true}, nil, `{"container_sha256":null,"kind":"refresh","pack_keys":["type_registry.evidence","type_registry.host"],"pack_version":"","reason":null,"schema_id":"cartulary.reference_pack_verification_request.v2"}`, "deployment"},
			{"refresh omitted selector", VerificationRequest{Kind: refresh, ActorUserID: actor, ClientTxnID: "txn-rp-refresh-omitted"}, nil, FrozenOmittedRefreshIdentity, "deployment"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				identity, err := verificationRequestIdentity(tc.request, tc.container)
				if err != nil {
					t.Fatal(err)
				}
				if string(identity.Canonical) != tc.want {
					t.Fatalf("identity changed:\n got %s\nwant %s", identity.Canonical, tc.want)
				}
				if got := hex.EncodeToString(hashBytes(identity.Canonical)); got != FrozenIdentityHash(tc.want) {
					t.Fatalf("request hash = %s, want %s", got, FrozenIdentityHash(tc.want))
				}
				want := receiptKey{RouteKey: "reference_packs." + tc.request.Kind, ActorUserID: tc.request.ActorUserID, ScopeKey: tc.scope, ClientTxnID: tc.request.ClientTxnID}
				if identity.Receipt != want {
					t.Fatalf("receipt key = %#v, want %#v", identity.Receipt, want)
				}
			})
		}
	})

	t.Run("selector rejections", func(t *testing.T) {
		assertSelectorRejection := func(t *testing.T, err error, reason string) {
			t.Helper()
			var rejected *requestRejection
			if !errors.As(err, &rejected) || rejected.Field != "pack_keys" || rejected.Reason != reason {
				t.Fatalf("rejection = %v, want pack_keys/%s", err, reason)
			}
		}
		_, err := verificationRequestIdentity(VerificationRequest{Kind: refresh, ActorUserID: actor, ClientTxnID: "txn", PackKeys: []string{}, KeysProvided: true}, nil)
		assertSelectorRejection(t, err, "empty_pack_keys")
		for _, key := range []string{"", " ", "TYPE_REGISTRY.HOST", "type_registry", "type_registry."} {
			_, err := verificationRequestIdentity(VerificationRequest{Kind: refresh, ActorUserID: actor, ClientTxnID: "txn", PackKeys: []string{"type_registry.host", key}, KeysProvided: true}, nil)
			assertSelectorRejection(t, err, "invalid_pack_keys")
		}
		if _, err := verificationRequestIdentity(VerificationRequest{Kind: "reverify", ActorUserID: actor, ClientTxnID: "txn", PackKeys: []string{"TYPE_REGISTRY.HOST"}, KeysProvided: true, PackVersion: "1"}, nil); !errors.Is(err, errNotFound) {
			t.Fatalf("malformed reverify key = %v, want not found", err)
		}
		var invalid *ConsumerError
		if _, err := verificationRequestIdentity(VerificationRequest{Kind: "reverify", ActorUserID: actor, ClientTxnID: "txn", PackKeys: []string{"type_registry.host", "type_registry.evidence"}, KeysProvided: true, PackVersion: "1"}, nil); !errors.As(err, &invalid) || invalid.Code != "invalid_pack_request" {
			t.Fatalf("multi-key reverify = %v", err)
		}
		if _, err := verificationRequestIdentity(VerificationRequest{Kind: "activate", ActorUserID: actor, ClientTxnID: "txn"}, nil); err == nil {
			t.Fatal("unknown verification kind admitted")
		}
	})

	t.Run("actions", func(t *testing.T) {
		for _, tc := range []struct {
			name, kind, key, version string
			request                  ActionRequest
			want                     string
		}{
			{"activate with reason", "activate", "type_registry.host", "1", ActionRequest{ClientTxnID: "txn-rp-activate-v1", Reason: stringPointer("initial")}, FrozenActivateIdentity},
			{"disable without reason", "disable", "type_registry.host", "2", ActionRequest{ClientTxnID: "txn-rp-disable-v2"}, FrozenDisableIdentity},
			{"remove with escaped and non-ASCII reason", "remove", "type_registry.host", "3", ActionRequest{ClientTxnID: "txn-rp-remove-v3", Reason: &reason}, `{"kind":"remove","pack_key":"type_registry.host","pack_version":"3","request":{"client_txn_id":"txn-rp-remove-v3","reason":"retire <old> & \"draft\" café\nsecond line"}}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				identity, err := actionRequestIdentity(tc.kind, tc.key, tc.version, tc.request)
				if err != nil {
					t.Fatal(err)
				}
				if string(identity) != tc.want {
					t.Fatalf("identity changed:\n got %s\nwant %s", identity, tc.want)
				}
				if got := hex.EncodeToString(hashBytes(identity)); got != FrozenIdentityHash(tc.want) {
					t.Fatalf("request hash = %s, want %s", got, FrozenIdentityHash(tc.want))
				}
			})
		}
	})

	t.Run("decoded action reaches the frozen identity", func(t *testing.T) {
		decoded, apiErr := decodeActionRequest(strings.NewReader(`{"client_txn_id":"txn-rp-remove-v3","reason":"  retire <old> & \"draft\" café\r\nsecond line  "}`), true)
		if apiErr != nil {
			t.Fatal(apiErr)
		}
		identity, err := actionRequestIdentity("remove", "type_registry.host", "3", decoded)
		if err != nil {
			t.Fatal(err)
		}
		if want := `{"kind":"remove","pack_key":"type_registry.host","pack_version":"3","request":{"client_txn_id":"txn-rp-remove-v3","reason":"retire <old> & \"draft\" café\nsecond line"}}`; string(identity) != want {
			t.Fatalf("decoded identity changed:\n got %s\nwant %s", identity, want)
		}
	})
}

func stringPointer(value string) *string { return &value }
