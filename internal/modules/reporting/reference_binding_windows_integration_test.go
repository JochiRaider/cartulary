package reporting_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestWindowsSnapshotAdmissionRetainsProducedSet_Integration(t *testing.T) {
	now := time.Now().UTC()
	keys, err := referencepackfixture.NewSigningContext("fixture.windows.dataset.v1", "enrichment.windows_event_ids")
	if err != nil {
		t.Fatal(err)
	}
	a := referencefixture.WindowsFixture(t, "fixture-a", now, keys, 2)
	b := referencefixture.WindowsFixture(t, "fixture-b", now, keys, 3)
	previous := bindingFixture{a.PortablePackFixture, a.ManifestSHA256, referencefixture.WindowsSetDigest(t, a)}
	fixture := bindingFixture{b.PortablePackFixture, b.ManifestSHA256, referencefixture.WindowsSetDigest(t, b)}
	runSnapshotReferenceBinding(t, referencefixture.OwnerFixture(t, "windows_snapshot_binding"), previous, fixture)
}
