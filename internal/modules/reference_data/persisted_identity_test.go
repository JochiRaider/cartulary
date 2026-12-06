package reference_data

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/google/uuid"
)

// testPersistedIdentity checks the hand-written persisted identifiers against
// the production values that are reachable without storage. Stored operation
// IDs, attestations and frozen inputs are checked by the integration tests.
func testPersistedIdentity(t *testing.T) {
	t.Run("incident retention operation ID", func(t *testing.T) {
		source, want := uuid.MustParse(frozenIncidentRetentionVector[0]), uuid.MustParse(frozenIncidentRetentionVector[1])
		if got := FrozenIncidentRetentionOperationID(source); got != want {
			t.Fatalf("frozen incident retention operation ID = %s, want %s", got, want)
		}
		if got := incidentRetentionOperationID(source); got != want {
			t.Fatalf("incident retention operation ID = %s, want %s", got, want)
		}
	})
	t.Run("contract and frozen input identifiers", func(t *testing.T) {
		for _, id := range []struct{ name, got, want string }{
			{"contract", packformat.ContractID, FrozenContractID},
			{"portability input", packformat.PortabilityInputSchemaID, FrozenPortabilityInputSchemaID},
			{"reconciliation input", packformat.ReconciliationSchemaID, FrozenReconciliationSchemaID},
		} {
			if id.got != id.want {
				t.Errorf("%s ID = %q, want %q", id.name, id.got, id.want)
			}
		}
	})
	t.Run("admission bounds", func(t *testing.T) {
		// Each bound is declared once (S8); the frozen values pin it.
		for _, bound := range []struct {
			name      string
			got, want int
		}{
			{"manifest", packformat.ManifestMaxBytes, FrozenManifestMaxBytes},
			{"bundle hint", packformat.BundleHintMaxBytes, FrozenBundleHintMaxBytes},
			{"TUF metadata file", packformat.MetadataFileMaxBytes, FrozenTUFMetadataMaxBytes},
			{"portable versions", portableVersionLimit, FrozenPortableVersionLimit},
		} {
			if bound.got != bound.want {
				t.Errorf("%s bound drifted: got %d, want %d", bound.name, bound.got, bound.want)
			}
		}
	})
	t.Run("mandatory registries", func(t *testing.T) {
		if !slices.Equal(mandatoryRegistryKeys, FrozenMandatoryRegistryKeys) {
			t.Fatalf("mandatory registries = %v, want %v", mandatoryRegistryKeys, FrozenMandatoryRegistryKeys)
		}
	})
	t.Run("verification methods", func(t *testing.T) {
		for kind, want := range map[string]string{FrozenPackagedBuiltin: FrozenPackagedMethod, FrozenOperatorImported: FrozenTUFMethod} {
			if got, ok := FrozenVerificationMethod(kind); !ok || got != want {
				t.Fatalf("method for %s = %q, want %q", kind, got, want)
			}
		}
		if _, ok := FrozenVerificationMethod("renewal"); ok {
			t.Fatal("unknown distribution kind has a method")
		}
		for kind, want := range map[packformat.DistributionKind]string{packformat.PackagedBuiltin: FrozenPackagedBuiltin, packformat.OperatorImported: FrozenOperatorImported} {
			if string(kind) != want {
				t.Fatalf("distribution kind = %q, want %q", kind, want)
			}
			got, ok := kind.VerificationMethod()
			frozen, _ := FrozenVerificationMethod(want)
			if !ok || got != frozen {
				t.Fatalf("method for %s = %q, want %q", kind, got, frozen)
			}
		}
		if _, ok := packformat.DistributionKind("renewal").VerificationMethod(); ok {
			t.Fatal("unknown distribution kind has a production method")
		}
	})
	t.Run("telemetry vocabulary", func(t *testing.T) {
		if got := ReferenceOperationNames(); !slices.Equal(got, FrozenOperationNames) {
			t.Fatalf("operation names = %v, want %v", got, FrozenOperationNames)
		}
		if got := ReferenceOperationResults(); !slices.Equal(got, FrozenResultTokens) {
			t.Fatalf("operation results = %v, want %v", got, FrozenResultTokens)
		}
		for _, tc := range []struct {
			err  error
			want string
		}{
			{nil, "success"},
			{context.DeadlineExceeded, "timeout"},
			{context.Canceled, "canceled"},
			{&OperationRejection{Reason: "stale_state"}, "rejected"},
			{&ConsumerError{Code: "invalid_pack_request"}, "rejected"},
			{&ConsumerError{Code: "pack_unavailable"}, "failed"},
			{fmt.Errorf("wrapped: %w", errors.New("storage")), "failed"},
		} {
			got := referenceOutcome(tc.err)
			if got != tc.want || !slices.Contains(FrozenResultTokens, got) {
				t.Fatalf("outcome for %v = %q, want %q in %v", tc.err, got, tc.want, FrozenResultTokens)
			}
		}
	})
}
