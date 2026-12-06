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
	return producedSetDigest(t, f.PortablePackFixture, f.ManifestSHA256, f.PayloadSHA256, dataset.ProfileID)
}

func producedSetDigest(t testing.TB, f PortablePackFixture, manifestSHA, payloadSHA, profile string) string {
	t.Helper()
	repositoryRoot := checkout.Root(t)
	//cartulary:reads contracts/reference-packs/builtins/release.v3.json
	b, e := os.ReadFile(filepath.Join(repositoryRoot, "contracts/reference-packs/builtins/release.v3.json"))
	if e != nil {
		t.Fatal(e)
	}
	var release struct {
		Packs []struct {
			Binding packformat.SetMember `json:"binding"`
		} `json:"packs"`
	}
	if e = json.Unmarshal(b, &release); e != nil {
		t.Fatal(e)
	}
	if len(release.Packs) != 3 {
		t.Fatal("expected three Base registries")
	}
	members := []packformat.SetMember{}
	for _, p := range release.Packs {
		member := p.Binding
		member.Contract = packformat.ContractID
		members = append(members, member)
	}
	members = append(members, packformat.SetMember{Key: f.Key, Version: f.Version, ManifestSHA256: manifestSHA, PayloadSHA256: payloadSHA, Contract: packformat.ContractID, ProfileID: profile, ProfileVersion: "1"})
	set, e := packformat.BuildSet(members)
	if e != nil {
		t.Fatal(e)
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
