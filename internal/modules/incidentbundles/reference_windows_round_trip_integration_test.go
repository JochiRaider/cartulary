package incidentbundles_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestWindowsProducedPackSurvivesBundleRoundTrip_Integration(t *testing.T) {
	keys, err := referencepackfixture.NewSigningContext("fixture.windows.dataset.v1", "enrichment.windows_event_ids")
	if err != nil {
		t.Fatal(err)
	}
	f := referencefixture.WindowsFixture(t, "fixture-a", time.Now().UTC(), keys, 3)
	runNativeSnapshotRoundTrip(t, roundTripPackFixture{f.PortablePackFixture, referencefixture.WindowsSetDigest(t, f)}, true)
}
