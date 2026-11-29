package testsupport

import (
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
)

type ProducedEntraPack struct {
	PortablePackFixture
	ManifestSHA256, PayloadSHA256 string
	Members                       map[string][]byte
	// ReleaseIssuedAt is zero for a test-signed fixture. See RetainedReleaseClock.
	ReleaseIssuedAt time.Time
}

func EntraSetDigest(t testing.TB, f ProducedEntraPack) string {
	t.Helper()
	return producedSetDigest(t, f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256, "cartulary.reference_pack.dataset.v1")
}

// EntraRelease reads only canonical public artifacts and the independent JSON
// baseline. Upstream source documents and research retention are never test inputs.
func EntraRelease(t testing.TB) ProducedEntraPack {
	t.Helper()
	f, m := retainedDataset(t, "entra", "enrichment.entra_app_ids", "cartulary.entra_app_ids", "release", 139, 0)
	if err := checkEntraBaseline(checkout.Root(t), m, f.Members["payload/objects.ndjson"]); err != nil {
		t.Fatal(err)
	}
	return ProducedEntraPack(f)
}

// EntraFixture signs a canonical generic corpus derivative with isolated test
// authority. Exact retained release qualification never calls this helper.
func EntraFixture(t testing.TB, version string, now time.Time, keys *referencepackfixture.SigningContext, metadataVersion int64) ProducedEntraPack {
	t.Helper()
	f := corpusDatasetFixture(t, "entra", version, now, keys, metadataVersion)
	return ProducedEntraPack(f)
}
