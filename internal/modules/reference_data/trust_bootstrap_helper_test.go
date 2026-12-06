package reference_data

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"testing"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// testTrustBootstrap admits one repository root through the production
// bootstrap document path, AdmitTrustBootstrap, so tests bind the root to its
// repository exactly as deployment configuration does.
func testTrustBootstrap(t testing.TB, repository string, root []byte) TrustBootstrap {
	t.Helper()
	digest := sha256.Sum256(root)
	document, err := canonicaljson.Marshal(map[string]any{
		"schema_id": "cartulary.reference_pack_trust_bootstrap.v1",
		"repositories": []any{map[string]any{
			"repository_id":       repository,
			"trusted_root":        json.RawMessage(root),
			"trusted_root_sha256": hex.EncodeToString(digest[:]),
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	bootstrap, err := AdmitTrustBootstrap(document)
	if err != nil {
		t.Fatal("trust bootstrap rejected", err)
	}
	return bootstrap
}
