package packformat

import (
	"encoding/json"
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
)

func Digest(data []byte) string { return envelope.Digest(data) }
func ValidateInventory(manifest Manifest, inventory Inventory, operator bool) error {
	return envelope.ValidateInventory(manifest, inventory, operator)
}

type SetMember struct {
	Key            string `json:"pack_key"`
	Version        string `json:"pack_version"`
	ManifestSHA256 string `json:"manifest_sha256"`
	PayloadSHA256  string `json:"payload_sha256"`
	Contract       string `json:"pack_contract_version"`
	ProfileID      string `json:"content_profile_id"`
	ProfileVersion string `json:"content_profile_version"`
}
type Set struct {
	SchemaID string      `json:"schema_id"`
	ID       string      `json:"pack_set_id"`
	SHA256   string      `json:"pack_set_sha256"`
	Members  []SetMember `json:"members"`
}

func admittedSetCardinality(count int) bool { return count >= 3 && count <= setMemberLimit }

var setShape = compileProjection("pack_set.v3.schema.json")

// DecodeSet admits immutable canonical bytes. Only BuildSet may normalize
// input. A set is read from the database and carries no byte bound of its own
// (K12); its shape bounds the member list.
func DecodeSet(data []byte) (Set, error) {
	if _, ok := (admission{shape: setShape, maxBytes: unboundedDocument}).object(data); !ok {
		return Set{}, fail("contract_incompatible")
	}
	var set Set
	if err := json.Unmarshal(data, &set); err != nil {
		return Set{}, fail("contract_incompatible")
	}
	if err := validateSet(set); err != nil {
		return Set{}, err
	}
	return set, nil
}

// DecodeBoundSet additionally binds canonical content to its retained or
// requested identity. Valid bytes for another set never satisfy that binding.
func DecodeBoundSet(data []byte, id, digest string) (Set, error) {
	set, err := DecodeSet(data)
	if err != nil {
		return Set{}, err
	}
	if set.ID != id || set.SHA256 != digest {
		return Set{}, fail("contract_incompatible")
	}
	return set, nil
}

// validateSet is shared with closed nested portable graphs after shape admission.
func validateSet(set Set) error {
	expected, err := BuildSet(set.Members)
	if err != nil {
		return err
	}
	if !canonicaljson.Equal(set, expected) {
		return fail("contract_incompatible")
	}
	return nil
}

func BuildSet(members []SetMember) (Set, error) {
	if !admittedSetCardinality(len(members)) {
		return Set{}, fail("contract_incompatible")
	}
	members = slices.Clone(members)
	slices.SortFunc(members, func(a, b SetMember) int { return strings.Compare(a.Key, b.Key) })
	seen := map[string]bool{}
	for _, member := range members {
		p, ok := ProfileForKey(member.Key)
		_, manifestOK := formatschema.HexBytes(member.ManifestSHA256, 32)
		_, payloadOK := formatschema.HexBytes(member.PayloadSHA256, 32)
		if !ok || seen[member.Key] || !envelope.ValidVersion(member.Version) || !manifestOK || !payloadOK || member.Contract != ContractID || member.ProfileID != p.ID || member.ProfileVersion != p.Version {
			return Set{}, fail("contract_incompatible")
		}
		seen[member.Key] = true
	}
	for _, key := range RequiredKeys() {
		if !seen[key] {
			return Set{}, fail("required_registry_gap")
		}
	}
	preimage, err := canonicaljson.Marshal(struct {
		Schema  string      `json:"schema_id"`
		Members []SetMember `json:"members"`
	}{"cartulary.reference_pack_set.v3", members})
	if err != nil {
		return Set{}, err
	}
	digest := Digest(preimage)
	return Set{SchemaID: "cartulary.reference_pack_set.v3", ID: "rpset_" + digest, SHA256: digest, Members: members}, nil
}
