package recovery_test

import (
	"testing"
	"time"

	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

func TestWindowsProducedPackRestoresExactProvenance_Integration(t *testing.T) {
	keys, err := referencepackfixture.NewSigningContext("fixture.windows.dataset.v1", "enrichment.windows_event_ids")
	if err != nil {
		t.Fatal(err)
	}
	f := referencefixture.WindowsFixture(t, "fixture-a", time.Now().UTC(), keys, 1)
	runBackingStorageMetadataRestore(t, &recoveryPackFixture{f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256, referencefixture.WindowsSetDigest(t, f)})
}
