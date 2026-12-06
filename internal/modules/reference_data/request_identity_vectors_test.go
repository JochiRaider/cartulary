package reference_data

import (
	"crypto/sha256"
	"encoding/hex"
	"regexp"
)

// Frozen durable request identities. Each value is the literal RFC 8785 text
// whose SHA-256 is persisted as route_idempotency.request_hash and, for Job
// admissions, as jobs.extension_normalized_request_sha256. Committed receipts
// never expire and keep their original meaning (Core 01), so these strings are
// written by hand. They must never be produced by canonicaljson or by the code
// under test: a mismatch is a compatibility break for retained receipts and
// Jobs, never a reason to refresh the vector.
//
// The import identity represents the only admissible activation policy,
// staged_only, by omission (RP-REQ-177). A non-default policy, if one is ever
// admitted, must participate in the identity under a new schema_id.
const (
	// FrozenActivateIdentity is activate type_registry.host/1 with reason "initial".
	FrozenActivateIdentity = `{"kind":"activate","pack_key":"type_registry.host","pack_version":"1","request":{"client_txn_id":"txn-rp-activate-v1","reason":"initial"}}`
	// FrozenDisableIdentity is disable type_registry.host/2 with the reason omitted.
	FrozenDisableIdentity = `{"kind":"disable","pack_key":"type_registry.host","pack_version":"2","request":{"client_txn_id":"txn-rp-disable-v2","reason":null}}`
	// FrozenReverifyIdentity is reverify type_registry.host/2 with the reason omitted.
	FrozenReverifyIdentity = `{"container_sha256":null,"kind":"reverify","pack_keys":["type_registry.host"],"pack_version":"2","reason":null,"schema_id":"cartulary.reference_pack_verification_request.v2"}`
	// FrozenRefreshIdentity is refresh with an explicit selector naming
	// type_registry.host, including a duplicate member.
	FrozenRefreshIdentity = `{"container_sha256":null,"kind":"refresh","pack_keys":["type_registry.host"],"pack_version":"","reason":null,"schema_id":"cartulary.reference_pack_verification_request.v2"}`
	// FrozenOmittedRefreshIdentity is refresh with pack_keys omitted.
	FrozenOmittedRefreshIdentity = `{"container_sha256":null,"kind":"refresh","pack_keys":null,"pack_version":"","reason":null,"schema_id":"cartulary.reference_pack_verification_request.v2"}`
)

var frozenSHA256Hex = regexp.MustCompile(`^[0-9a-f]{64}$`)

// FrozenImportIdentity is the import identity for exact container bytes whose
// lowercase hexadecimal SHA-256 is containerSHA256. The same text serves a
// user import with or without an explicit staged_only policy and a local
// operator import; actor attribution belongs to the route key, not the hash.
func FrozenImportIdentity(containerSHA256 string) string {
	if !frozenSHA256Hex.MatchString(containerSHA256) {
		panic("frozen import identity requires a lowercase hexadecimal SHA-256")
	}
	return `{"container_sha256":"` + containerSHA256 + `","kind":"import","pack_keys":null,"pack_version":"","reason":null,"schema_id":"cartulary.reference_pack_verification_request.v2"}`
}

// FrozenIdentityHash returns the lowercase hexadecimal SHA-256 of one frozen
// identity, the value a retained receipt or Job admission stores.
func FrozenIdentityHash(identity string) string {
	sum := sha256.Sum256([]byte(identity))
	return hex.EncodeToString(sum[:])
}
