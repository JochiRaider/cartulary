package testsupport

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
	"github.com/JochiRaider/cartulary/internal/testutil/checkout"
	"github.com/JochiRaider/cartulary/internal/testutil/referencepackfixture"
	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/dataset"
)

type ProducedWindowsPack struct {
	PortablePackFixture
	ManifestSHA256, PayloadSHA256 string
	Members                       map[string][]byte
	// ReleaseIssuedAt is the retained release envelope's issuance instant;
	// zero for a test-signed fixture. See RetainedReleaseClock.
	ReleaseIssuedAt time.Time
}

func WindowsSetDigest(t testing.TB, f ProducedWindowsPack) string {
	t.Helper()
	return producedSetDigest(t, f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256)
}

// producedSetDigest is the digest of the set a deployment selects when the
// fixture's pack joins the Base registries of the release. Each release
// binding is admitted by the production decoder, the pack's profile comes
// from the profile catalog, and BuildSet holds the members to that catalog
// and to the mandatory registries.
func producedSetDigest(t testing.TB, f PortablePackFixture, manifestSHA, payloadSHA string) string {
	t.Helper()
	//cartulary:reads contracts/reference-packs/builtins/release.v3.json
	b, err := os.ReadFile(filepath.Join(checkout.Root(t), "contracts/reference-packs/builtins/release.v3.json"))
	if err != nil {
		t.Fatal(err)
	}
	var release struct {
		Packs []struct {
			Binding json.RawMessage `json:"binding"`
		} `json:"packs"`
	}
	if err := json.Unmarshal(b, &release); err != nil {
		t.Fatal(err)
	}
	members := []packformat.SetMember{}
	for _, pack := range release.Packs {
		canonical, err := canonicaljson.Canonicalize(pack.Binding)
		if err != nil {
			t.Fatal(err)
		}
		binding, err := packformat.DecodeBuiltinReleaseBinding(canonical)
		if err != nil {
			t.Fatal(err)
		}
		members = append(members, packformat.SetMember{Key: binding.Key, Version: binding.Version, ManifestSHA256: binding.ManifestSHA256, PayloadSHA256: binding.PayloadSHA256, Contract: packformat.ContractID, ProfileID: binding.ProfileID, ProfileVersion: binding.ProfileVersion})
	}
	profile, ok := packformat.ProfileForKey(f.Key)
	if !ok {
		t.Fatal("fixture pack key has no profile", f.Key)
	}
	members = append(members, packformat.SetMember{Key: f.Key, Version: f.Version, ManifestSHA256: manifestSHA, PayloadSHA256: payloadSHA, Contract: packformat.ContractID, ProfileID: profile.ID, ProfileVersion: profile.Version})
	set, err := packformat.BuildSet(members)
	if err != nil {
		t.Fatal(err)
	}
	return set.SHA256
}

// WindowsFixture reads a small, authored canonical generic artifact. It covers
// provider ambiguity and absent/numeric versions without running a producer or
// parsing source documents. Exact real-release qualification is separate.
func WindowsFixture(t testing.TB, version string, now time.Time, keys *referencepackfixture.SigningContext, metadataVersion int64) ProducedWindowsPack {
	t.Helper()
	members := map[string][]byte{}
	for _, name := range []string{dataset.DescriptorPath, dataset.ObjectsPath, dataset.RelationshipsPath, "notices/fixture.txt"} {
		raw, err := os.ReadFile(checkout.Path(t, "fixtures/reference-packs/dataset-v1/windows-synthetic", name))
		if err != nil {
			t.Fatal(err)
		}
		members[name] = raw
	}
	f := signSyntheticDataset(t, "windows", version, now, keys, metadataVersion, members, 4, 0)
	return ProducedWindowsPack(f)
}
