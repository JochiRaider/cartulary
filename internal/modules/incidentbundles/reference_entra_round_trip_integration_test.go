package incidentbundles_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestEntraProducedPackSurvivesBundleRoundTrip_Integration(t *testing.T) {
	expected := referencefixture.OwnerFixture(t, "entra_portability")
	if expected.Condition == nil || *expected.Condition != "verified_available" {
		t.Fatal("Entra owner expectation")
	}
	keys, err := referencepackfixture.NewSigningContext("fixture.entra.dataset.v1", "enrichment.entra_app_ids")
	if err != nil {
		t.Fatal(err)
	}
	f := referencefixture.EntraFixture(t, "fixture-a", time.Now().UTC(), keys, 3)
	runNativeSnapshotRoundTrip(t, roundTripPackFixture{f.PortablePackFixture, referencefixture.EntraSetDigest(t, f)}, true)
}
