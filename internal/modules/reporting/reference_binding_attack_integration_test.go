package reporting_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestATTACKSnapshotAdmissionRetainsProducedSet_Integration(t *testing.T) {
	now := time.Now().UTC()
	keys, err := referencepackfixture.NewSigningContext("fixture.attack.dataset.v1", "framework.attack")
	if err != nil {
		t.Fatal(err)
	}
	a := referencefixture.AuthenticATTACKFixture(t, "20.0", now, keys, 2)
	b := referencefixture.AuthenticATTACKFixture(t, "20.1", now, keys, 3)
	previous := bindingFixture{a.PortablePackFixture, a.ManifestSHA256, a.SetSHA256}
	fixture := bindingFixture{b.PortablePackFixture, b.ManifestSHA256, b.SetSHA256}
	runSnapshotReferenceBinding(t, referencefixture.OwnerFixture(t, "snapshot_binding"), previous, fixture)
}
