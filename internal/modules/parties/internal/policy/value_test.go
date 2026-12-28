package policy_test

import (
	"encoding/json"
	"slices"
	"testing"

	contractparties "github.com/JochiRaider/cartulary/internal/gen/contractparties"
	"github.com/JochiRaider/cartulary/internal/modules/parties/internal/policy"
)

func TestNormalizationCorpus(t *testing.T) {
	t.Parallel()
	var corpus struct {
		SchemaID string `json:"schema_id"`
		Cases    []struct {
			CaseID             string  `json:"case_id"`
			FieldKey           string  `json:"field_key"`
			Input              *string `json:"input"`
			Accepted           bool    `json:"accepted"`
			ReasonCode         string  `json:"reason_code"`
			StoredValue        *string `json:"stored_value"`
			EqualityValue      *string `json:"equality_value"`
			ClaimValue         *string `json:"claim_value"`
			CanonicalHashValue any     `json:"canonical_hash_value"`
		} `json:"cases"`
	}
	artifact, ok := contractparties.Index["contracts/parties/normalization_corpus.v1.json"]
	if !ok {
		t.Fatal("generated Party normalization corpus is missing")
	}
	if err := json.Unmarshal([]byte(artifact.JSON), &corpus); err != nil {
		t.Fatalf("decode generated Party normalization corpus: %v", err)
	}
	if corpus.SchemaID != "cartulary.parties.normalization_corpus.v1" || len(corpus.Cases) == 0 {
		t.Fatalf("Party normalization corpus schema=%q cases=%d; want the v1 corpus with cases", corpus.SchemaID, len(corpus.Cases))
	}
	for _, testCase := range corpus.Cases {
		testCase := testCase
		t.Run(testCase.CaseID, func(t *testing.T) {
			t.Parallel()
			value, admissionErr := policy.Admit(testCase.FieldKey, testCase.Input)
			if !testCase.Accepted {
				if admissionErr == nil || admissionErr.ReasonCode.String() != testCase.ReasonCode {
					t.Fatalf("admission error = %#v, want reason %q", admissionErr, testCase.ReasonCode)
				}
				return
			}
			if admissionErr != nil {
				t.Fatalf("admit: %v", admissionErr)
			}
			requireOptional(t, "stored", value.StoredValue, testCase.StoredValue)
			requireOptional(t, "equality", value.EqualityValue, testCase.EqualityValue)
			requireOptional(t, "claim", value.ExactMatchClaimValue, testCase.ClaimValue)
			if got, want := value.CanonicalHashValue(), testCase.CanonicalHashValue; got != want {
				t.Fatalf("canonical hash value = %#v, want %#v", got, want)
			}
		})
	}
}

func requireOptional(t *testing.T, name string, getter func() (string, bool), want *string) {
	t.Helper()
	got, present := getter()
	if want == nil {
		if present {
			t.Fatalf("%s value = %q, want null", name, got)
		}
		return
	}
	if !present || got != *want {
		t.Fatalf("%s value = %q/%t, want %q", name, got, present, *want)
	}
}

// TestClaimFieldsFollowRegistry ties the registry's claim roles to the closed
// database key kinds of party_active_key_claims (REQ-02-271). A registry claim
// role without a matching database key kind must fail here, not at runtime.
func TestClaimFieldsFollowRegistry(t *testing.T) {
	t.Parallel()
	want := []policy.ClaimField{
		{FieldKey: "party.external_ref", KeyKind: "external_ref"},
		{FieldKey: "party.primary_email", KeyKind: "primary_email"},
	}
	if got := policy.ClaimFields(); !slices.Equal(got, want) {
		t.Fatalf("claim fields = %#v, want %#v", got, want)
	}
	for _, claim := range policy.ClaimFields() {
		raw := "Claim@Example.Test"
		value, err := policy.Admit(claim.FieldKey, &raw)
		if err != nil {
			t.Fatalf("admit %s: %v", claim.FieldKey, err)
		}
		if _, present := value.ExactMatchClaimValue(); !present {
			t.Fatalf("%s produced no claim value", claim.FieldKey)
		}
	}
}
