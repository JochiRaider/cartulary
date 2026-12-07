package recovery_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestVERISProducedPackRestoresExactProvenance_Integration(t *testing.T) {
	expected := referencefixture.OwnerFixture(t, "veris_recovery")
	if expected.Condition == nil || *expected.Condition != "verified_available" {
		t.Fatal("VERIS owner expectation")
	}
	keys, err := referencepackfixture.NewSigningContext("fixture.veris.dataset.v1", "framework.veris")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	a := referencefixture.VERISFixture(t, "fixture-a", now, keys, 1)
	f := referencefixture.VERISFixture(t, "fixture-b", now, keys, 2)
	runBackingStorageMetadataRestore(t, &recoveryPackFixture{f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256, referencefixture.VERISSetDigest(t, f)}, &recoveryPackFixture{a.PortablePackFixture, a.ManifestSHA256, a.PayloadSHA256, referencefixture.VERISSetDigest(t, a)})
}
