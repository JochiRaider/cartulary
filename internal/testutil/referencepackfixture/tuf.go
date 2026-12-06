package referencepackfixture

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"slices"
	"strconv"
	"strings"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

// TUFKey is a test-only TUF ed25519 key. Its ID is the SHA-256 of the
// canonical public-key object, as TUF 1.0.35 key IDs are.
type TUFKey struct {
	ID      string
	Public  map[string]any
	private ed25519.PrivateKey
}

// DeterministicTUFKey derives a key from a fixed seed, so fixture metadata and
// its digests are reproducible. Seeds name test-only keys; they can never
// authorize a production repository.
func DeterministicTUFKey(seed [ed25519.SeedSize]byte) (TUFKey, error) {
	private := ed25519.NewKeyFromSeed(seed[:])
	public := map[string]any{"keytype": "ed25519", "scheme": "ed25519", "keyval": map[string]any{"public": hex.EncodeToString(private.Public().(ed25519.PublicKey))}}
	encoded, err := canonicaljson.Marshal(public)
	if err != nil {
		return TUFKey{}, err
	}
	sum := sha256.Sum256(encoded)
	return TUFKey{ID: hex.EncodeToString(sum[:]), Public: public, private: private}, nil
}

// LabelledTUFKey derives the key whose seed is SHA-256(label + ordinal).
func LabelledTUFKey(label string, ordinal int) (TUFKey, error) {
	return DeterministicTUFKey(sha256.Sum256([]byte(label + strconv.Itoa(ordinal))))
}

// SignTUF returns the canonical TUF envelope of signed with one signature per
// key, ordered by key ID. Callers choose the keys, so a fixture can produce
// under-signed or over-signed metadata deliberately.
func SignTUF(signed map[string]any, keys ...TUFKey) ([]byte, error) {
	payload, err := canonicaljson.Marshal(signed)
	if err != nil {
		return nil, err
	}
	ordered := slices.Clone(keys)
	slices.SortFunc(ordered, func(a, b TUFKey) int { return strings.Compare(a.ID, b.ID) })
	signatures := make([]any, 0, len(ordered))
	for _, key := range ordered {
		if len(key.private) != ed25519.PrivateKeySize {
			return nil, errors.New("fixture TUF key has no private key")
		}
		signatures = append(signatures, map[string]any{"keyid": key.ID, "sig": hex.EncodeToString(ed25519.Sign(key.private, payload))})
	}
	return canonicaljson.Marshal(map[string]any{"signed": signed, "signatures": signatures})
}
