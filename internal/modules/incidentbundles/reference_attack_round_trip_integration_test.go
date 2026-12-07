package incidentbundles_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestATTACKSnapshotReferencesSurviveBundleRoundTrip_Integration(t *testing.T) {
	t.Run("production MITRE license permits exact embedding", func(t *testing.T) {
		f := referencefixture.ATTACKRelease(t)
		runNativeSnapshotRoundTripAt(t, roundTripPackFixture{f.PortablePackFixture, f.SetSHA256}, true, referencefixture.RetainedReleaseClock(t, f.ReleaseIssuedAt))
	})
	t.Run("restricted fixture stays references-only", func(t *testing.T) {
		keys, err := referencepackfixture.NewSigningContext("fixture.attack.dataset.v1", "framework.attack")
		if err != nil {
			t.Fatal(err)
		}
		f := referencefixture.AuthenticATTACKFixture(t, "20.1", time.Now().UTC(), keys, 3)
		runNativeSnapshotRoundTrip(t, roundTripPackFixture{f.PortablePackFixture, f.SetSHA256}, false)
	})
}
