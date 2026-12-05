package incidentbundle

import (
	"crypto/sha256"
	"encoding/json"
	"hash"
	"slices"
	"strings"

	"github.com/google/uuid"
)

// partyPortableClaims are the claim-bearing registry fields in key-kind order,
// the order in which the claim inventory query returns one record's claims.
var partyPortableClaims = partyPortableClaimFields()

type partyPortableClaim struct {
	position int
	fieldKey string
	keyKind  string
}

func partyPortableClaimFields() []partyPortableClaim {
	var claims []partyPortableClaim
	for position, field := range partyFields {
		if field.ClaimRole != "" {
			claims = append(claims, partyPortableClaim{position: position, fieldKey: field.FieldKey, keyKind: field.ClaimRole})
		}
	}
	slices.SortFunc(claims, func(left, right partyPortableClaim) int {
		return strings.Compare(left.keyKind, right.keyKind)
	})
	return claims
}

type partyClaimInventory struct {
	count  uint64
	digest hash.Hash
}

func newPartyClaimInventory() *partyClaimInventory { return &partyClaimInventory{digest: sha256.New()} }

func (i *partyClaimInventory) add(incidentID, recordID uuid.UUID, key, value string) {
	encoded, _ := json.Marshal([]string{incidentID.String(), recordID.String(), key, value})
	_, _ = i.digest.Write(encoded)
	_, _ = i.digest.Write([]byte{'\n'})
	i.count++
}
