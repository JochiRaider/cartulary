package packformat

import (
	"encoding/json"
	"errors"
	"time"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
)

var provenanceShape = compileProjection("provenance.v1.schema.json")

func admittedAuthority(profile Profile, value any) bool {
	if profile.Authority != "" {
		return value == profile.Authority
	}
	// Only a key that no profile reserves has no authority of its own. Its
	// manifest's kind chose one of the generic model's.
	if profile.Shape != genericShape {
		return false
	}
	for _, authority := range genericModel.authority {
		if value == authority {
			return true
		}
	}
	return false
}

// ManifestBinding is what one retained manifest states about its version: the
// member identity that a set must repeat, and the authority that a provenance
// anchor must repeat.
type ManifestBinding struct {
	Member    SetMember
	Authority string
}

// BindManifest derives the binding from an admitted manifest and its exact
// retained bytes.
func BindManifest(m Manifest, raw []byte) (ManifestBinding, error) {
	payload, err := PayloadDigest(m.Files)
	if err != nil {
		return ManifestBinding{}, err
	}
	authority, err := ManifestAuthority(m)
	if err != nil {
		return ManifestBinding{}, err
	}
	member := SetMember{Key: m.Key, Version: m.Version, ManifestSHA256: Digest(raw), PayloadSHA256: payload, Contract: m.Contract, ProfileID: m.ProfileID, ProfileVersion: m.ProfileVersion}
	return ManifestBinding{Member: member, Authority: authority}, nil
}

// ValidateProvenance additionally binds a local anchor of admitted provenance
// to the exact retained manifest. Portable source assertions without local
// bytes use the package-level ValidateProvenance alone and never acquire
// destination trust by doing so.
func (b ManifestBinding) ValidateProvenance(data []byte, member SetMember) error {
	var anchors []struct {
		Key       string `json:"pack_key"`
		Version   string `json:"pack_version"`
		Authority string `json:"authority_class"`
	}
	if json.Unmarshal(data, &anchors) != nil || b.Member != member {
		return fail("contract_incompatible")
	}
	for _, anchor := range anchors {
		if anchor.Key == member.Key && anchor.Version == member.Version && anchor.Authority == b.Authority {
			return nil
		}
	}
	return fail("contract_incompatible")
}

// SetBinding is the envelope under which another owner retains a pinned set:
// the set's identity and the provenance of its members.
type SetBinding struct {
	ID, SHA256 string
	// Provenance is the canonical encoding of the provenance member.
	Provenance []byte
}

// DecodeSetBinding admits the envelope. Its bytes come from another owner's
// JSONB column, so they are Postgres' serialization and not the canonical
// encoding. No compiled shape describes the envelope; its three members are
// checked here. The caller binds the identity to a retained set and admits the
// provenance against that set.
func DecodeSetBinding(data []byte) (SetBinding, error) {
	document, ok := admission{maxBytes: unboundedDocument, reserialized: true}.object(data)
	members, closed := formatschema.Exact(document, "pack_set_id", "pack_set_sha256", "provenance")
	id, _ := members["pack_set_id"].(string)
	digest, _ := members["pack_set_sha256"].(string)
	if !ok || !closed || id != "rpset_"+digest {
		return SetBinding{}, fail("contract_incompatible")
	}
	provenance, err := canonicaljson.Marshal(members["provenance"])
	if err != nil {
		return SetBinding{}, fail("contract_incompatible")
	}
	return SetBinding{ID: id, SHA256: digest, Provenance: provenance}, nil
}

// ValidateProvenance admits the exact immutable anchor for every member of an
// already admitted set. It does not authenticate source-supplied provenance.
func ValidateProvenance(data []byte, set Set) error {
	invalid := errors.New("reference pack: invalid retained provenance")
	// Provenance is read from the database and carries no byte bound (K12);
	// the member count of its set bounds it.
	anchors, ok := admission{shape: provenanceShape, maxBytes: unboundedDocument}.list(data)
	if !ok || len(anchors) != len(set.Members) {
		return invalid
	}
	for i, value := range anchors {
		a := value.(map[string]any)
		m := set.Members[i]
		p, known := ProfileForKey(m.Key)
		if !known || a["pack_set_id"] != set.ID || a["pack_key"] != m.Key || a["pack_version"] != m.Version ||
			a["manifest_sha256"] != m.ManifestSHA256 || a["payload_sha256"] != m.PayloadSHA256 ||
			a["pack_contract_version"] != m.Contract || a["content_profile_id"] != m.ProfileID ||
			a["content_profile_version"] != m.ProfileVersion || !admittedAuthority(p, a["authority_class"]) {
			return invalid
		}
		verified := documentTime(a["last_verified_at"])
		if verified.IsZero() {
			return invalid
		}
		if sourceTime, ok := a["source_as_of"].(string); ok {
			if _, err := time.Parse(time.RFC3339, sourceTime); err != nil {
				return invalid
			}
		}
		signers := a["verified_signer_key_ids"].([]any)
		if method, _ := a["verification_method"].(string); PackagedBuiltin.RecordedMethod(method) {
			if a["trust_valid_until"] != nil || len(signers) != 0 {
				return invalid
			}
		} else {
			if a["trust_valid_until"] == nil || len(signers) == 0 || !verified.Before(documentTime(a["trust_valid_until"])) || !strictlyAscending(signers) {
				return invalid
			}
		}
		encoded, err := canonicaljson.Marshal(a["license"])
		if err != nil {
			return invalid
		}
		var license License
		if json.Unmarshal(encoded, &license) != nil || !envelope.ValidLicense(license) {
			return invalid
		}
	}
	return nil
}
