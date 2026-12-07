package reference_data

import (
	"bytes"
	"encoding/json"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/reference_data/internal/packformat"
)

const successfulEnvelopeSchemaID = "cartulary.reference_pack_successful_envelope.v1"

// newSuccessfulEnvelope is the one constructor of a persisted successful
// envelope. Its distribution kind decides which of the container and trust
// fields the callers below add.
func newSuccessfulEnvelope(operationID uuid.UUID, content *verifiedContent, kind packformat.DistributionKind, verifiedAt time.Time) successfulEnvelope {
	return successfulEnvelope{SchemaID: successfulEnvelopeSchemaID, OperationID: operationID, PackKey: content.Manifest.Key, PackVersion: content.Manifest.Version, DistributionKind: kind, ManifestSHA256: content.ManifestSHA256, PayloadSHA256: content.PayloadSHA256, VerifiedAt: verifiedAt}
}

// builtinEnvelope records a packaged Base version, which has no container or
// trust state.
func builtinEnvelope(operationID uuid.UUID, content *verifiedContent, at time.Time) successfulEnvelope {
	return newSuccessfulEnvelope(operationID, content, packformat.PackagedBuiltin, at.UTC())
}

// importedEnvelope records an operator import with its retained container
// and the trust state it was verified under.
func importedEnvelope(operationID uuid.UUID, content *verifiedContent, containerRef string) successfulEnvelope {
	envelope := newSuccessfulEnvelope(operationID, content, packformat.OperatorImported, content.VerifiedAt)
	digest, expiry, snapshot := content.ContainerSHA256, content.Trust.ValidUntil, content.TrustSnapshot
	envelope.ContainerSHA256, envelope.ContainerRef = &digest, &containerRef
	envelope.TrustValidUntil, envelope.TrustSnapshot, envelope.TrustProposal = &expiry, &snapshot, &content.Trust
	return envelope
}

// envelopeID derives the identifier of a successful envelope from its
// canonical bytes. The identifier is persisted (D-7), so the derivation never
// changes.
func envelopeID(canonical []byte) string { return "rpenv_" + packformat.Digest(canonical) }

func decodeSuccessfulEnvelope(data []byte) (successfulEnvelope, error) {
	if err := packformat.ValidateSuccessfulEnvelope(data); err != nil {
		return successfulEnvelope{}, err
	}
	var envelope successfulEnvelope
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()
	if err := decoder.Decode(&envelope); err != nil {
		return successfulEnvelope{}, err
	}
	if envelope.ContainerRef != nil {
		if len(*envelope.ContainerRef) > 4096 {
			return successfulEnvelope{}, ErrInvalidReferencePackStorageReference
		}
		if _, err := ParseStorageRef(*envelope.ContainerRef); err != nil {
			return successfulEnvelope{}, err
		}
	}
	return envelope, nil
}
