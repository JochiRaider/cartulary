package reporting_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestVERISSnapshotAdmissionRetainsProducedSet_Integration(t *testing.T) {
	now := time.Now().UTC()
	keys, err := referencepackfixture.NewSigningContext("fixture.veris.dataset.v1", "framework.veris")
	if err != nil {
		t.Fatal(err)
	}
	a := referencefixture.VERISFixture(t, "fixture-a", now, keys, 2)
	b := referencefixture.VERISFixture(t, "fixture-b", now, keys, 3)
	previous := bindingFixture{a.PortablePackFixture, a.ManifestSHA256, referencefixture.VERISSetDigest(t, a)}
	fixture := bindingFixture{b.PortablePackFixture, b.ManifestSHA256, referencefixture.VERISSetDigest(t, b)}
	runSnapshotReferenceBinding(t, referencefixture.OwnerFixture(t, "veris_snapshot_binding"), previous, fixture)
}
