package reporting_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestEntraSnapshotAdmissionRetainsProducedSet_Integration(t *testing.T) {
	now := time.Now().UTC()
	keys, err := referencepackfixture.NewSigningContext("fixture.entra.dataset.v1", "enrichment.entra_app_ids")
	if err != nil {
		t.Fatal(err)
	}
	a := referencefixture.EntraFixture(t, "fixture-a", now, keys, 2)
	b := referencefixture.EntraFixture(t, "fixture-b", now, keys, 3)
	previous := bindingFixture{a.PortablePackFixture, a.ManifestSHA256, referencefixture.EntraSetDigest(t, a)}
	fixture := bindingFixture{b.PortablePackFixture, b.ManifestSHA256, referencefixture.EntraSetDigest(t, b)}
	runSnapshotReferenceBinding(t, referencefixture.OwnerFixture(t, "entra_snapshot_binding"), previous, fixture)
}
