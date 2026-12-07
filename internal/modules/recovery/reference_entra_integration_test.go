package recovery_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestEntraProducedPackRestoresExactProvenance_Integration(t *testing.T) {
	expected := referencefixture.OwnerFixture(t, "entra_recovery")
	if expected.Condition == nil || *expected.Condition != "verified_available" {
		t.Fatal("Entra owner expectation")
	}
	keys, err := referencepackfixture.NewSigningContext("fixture.entra.dataset.v1", "enrichment.entra_app_ids")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := referencefixture.EntraFixture(t, "fixture-a", now, keys, 1)
	f := referencefixture.EntraFixture(t, "fixture-b", now, keys, 2)
	runBackingStorageMetadataRestore(t, &recoveryPackFixture{f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256, referencefixture.EntraSetDigest(t, f)}, &recoveryPackFixture{a.PortablePackFixture, a.ManifestSHA256, a.PayloadSHA256, referencefixture.EntraSetDigest(t, a)})
}
