package packformat

import (
	"errors"
	"slices"

	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
)

var attestationShape = compileProjection("attestation.v1.schema.json")

// AttestationEventDefined reports whether the attestation contract defines the
// event kind and the result.
func AttestationEventDefined(kind, result string) bool {
	events, results := attestationShape.property("event_kind"), attestationShape.property("result")
	return events != nil && results != nil && events.matches(kind) && results.matches(result)
}

// ValidateAttestation admits the complete canonical historical object before
// publication or restore; an attestation is evidence, never a trust anchor.
func ValidateAttestation(data []byte) error {
	invalid := errors.New("reference pack: invalid historical attestation")
	object, ok := admission{shape: attestationShape, maxBytes: attestationMaxBytes}.object(data)
	if !ok {
		return invalid
	}
	// The shape admits the two timestamps and the two identifiers in
	// canonical form only.
	if (object["actor_kind"] == "user") != (object["actor_user_id"] != nil) || (object["actor_kind"] == "local_operator") != (object["operator_operation_id"] != nil) {
		return invalid
	}
	signers := object["verified_signer_key_ids"].([]any)
	if !strictlyAscending(signers) {
		return invalid
	}
	versions := object["trusted_metadata_versions"].(map[string]any)
	distribution := distributionOf(object["distribution_kind"])
	if method, _ := object["verification_method"].(string); !distribution.RecordedMethod(method) {
		return invalid
	}
	if distribution == PackagedBuiltin {
		if object["container_sha256"] != nil || object["trust_repository_id"] != nil || object["trust_valid_until"] != nil || len(signers) != 0 {
			return invalid
		}
		for _, v := range versions {
			if v != nil {
				return invalid
			}
		}
	}
	if !slices.Contains([]string{"import_verification", "reverification", "refresh_verification"}, object["event_kind"].(string)) && object["container_sha256"] != nil {
		return invalid
	}
	id := object["attestation_id"].(string)
	delete(object, "attestation_id")
	preimage, err := canonicaljson.Marshal(object)
	if err != nil || id != "rpa_"+Digest(preimage) {
		return invalid
	}
	return nil
}
