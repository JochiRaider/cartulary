package reportcomposition

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// storedDocument is a deck document as Report Composition stores it: the
// canonical bytes and their digest.
type storedDocument struct {
	canonical []byte
	sha256    string
}

// admitDocument reads a decoded document member at path: its structure
// (§7), then the Table 13-A limits a document holds to, then the canonical
// bound, and returns the first failure (REQ-RC-170). A document it admits
// returns its canonical bytes and digest; an encoding failure of an admitted
// document is a server fault.
func admitDocument(value any, path string) (storedDocument, error) {
	deck, rejected := decodeDeck(value, path)
	if rejected != nil {
		return storedDocument{}, rejected
	}
	if rejected := checkLimits(deck, path); rejected != nil {
		return storedDocument{}, rejected
	}
	return storeDeck(deck)
}

// storeDeck encodes a deck that the decoder and the limits admitted. No
// single member holds the excess of the canonical bound, so its refusal names
// no field (REQ-RC-150).
func storeDeck(deck Deck) (storedDocument, error) {
	canonical, err := canonicalDocument(deck)
	if err != nil {
		return storedDocument{}, err
	}
	if len(canonical) > maxDocumentBytes {
		return storedDocument{}, limitRejection("", maxDocumentBytes)
	}
	return storedDocument{canonical: canonical, sha256: documentDigest(canonical)}, nil
}

// canonicalDocument is the reporting_canonical_json_v1 serialization of a
// deck (REQ-RC-040): UTF-8 byte order of member names, integers only and no
// insignificant whitespace. For integers of at most 2^53-1 in magnitude,
// which are the only numbers a deck holds, the platform's
// extension_registry_canonical_json_v1 writes exactly those bytes and one
// final LF, which is removed.
func canonicalDocument(deck Deck) ([]byte, error) {
	encoded, err := canonicaljson.MarshalExtension(deck)
	if err != nil {
		return nil, err
	}
	canonical, terminated := bytes.CutSuffix(encoded, []byte("\n"))
	if !terminated {
		return nil, errors.New("reportcomposition: canonical encoding has no final line feed")
	}
	return canonical, nil
}

// documentDigest is REQ-RC-041's document_sha256: the plain SHA-256 of the
// canonical bytes, in lowercase hexadecimal.
func documentDigest(canonical []byte) string {
	return hex.EncodeToString(sha256Sum(canonical))
}

// sha256Sum is the one SHA-256 step: a request hash as the receipt stores
// it, and in hex every document digest.
func sha256Sum(data []byte) []byte {
	sum := sha256.Sum256(data)
	return sum[:]
}
