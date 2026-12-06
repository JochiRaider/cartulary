package reference_data

import (
	"errors"
	"slices"

	"github.com/JochiRaider/cartulary/internal/platform/canonicaljson"
)

// Durable request identity.
//
// The canonical text built here is the only input to request comparison. Its
// SHA-256 is committed as the route receipt's request hash and, for Job
// admissions, as the Job's normalized request hash. Committed receipts never
// expire and keep their original meaning (Core 01), so for every admitted
// request this text MUST stay byte-identical across releases. Transport
// adapters decode and validate wire values; they never build identity bytes.
//
// Defaults are represented by omission. The import route admits only the
// activation policy staged_only (RP-REQ-177), so the policy is absent from the
// import identity and omission compares equal to an explicit staged_only. A
// request member that ever admits a non-default value must participate in the
// identity under a new schema_id. That change needs a compatibility decision
// for existing receipts and Jobs; it is never a silent re-encoding.

// verificationRequestSchemaID names the import, reverify and refresh identity.
const verificationRequestSchemaID = "cartulary.reference_pack_verification_request.v2"

// verificationIdentity is the admitted, normalized form of one import,
// reverify or refresh request.
type verificationIdentity struct {
	// Canonical is the identity text whose SHA-256 is the request hash.
	Canonical []byte
	// Keys is the sorted, duplicate-free selector.
	Keys []string
	// Receipt is the route-scoped idempotency key.
	Receipt receiptKey
}

// verificationRequestIdentity normalizes the request selector and builds its
// durable identity. containerSHA256 is the digest of exact admitted bytes for
// an import and nil otherwise. Selector rejections are request statements:
// an empty explicit refresh selector and a malformed refresh key are invalid
// requests, while a malformed reverify path key is the route's not-found.
func verificationRequestIdentity(request VerificationRequest, containerSHA256 *string) (verificationIdentity, error) {
	switch request.Kind {
	case "import", "reverify", "refresh":
	default:
		return verificationIdentity{}, errors.New("reference pack: invalid verification operation")
	}
	keys := slices.Clone(request.PackKeys)
	slices.Sort(keys)
	keys = slices.Compact(keys)
	if request.Kind == "refresh" && request.KeysProvided && len(keys) == 0 {
		return verificationIdentity{}, &requestRejection{Field: "pack_keys", Reason: "empty_pack_keys"}
	}
	if request.Kind == "reverify" && (len(keys) != 1 || request.PackVersion == "") {
		return verificationIdentity{}, consumerError("invalid_pack_request")
	}
	for _, key := range keys {
		if !validConsumerKey(key) {
			return verificationIdentity{}, malformedPackKeyRejection(request.Kind)
		}
	}
	var selector any
	if request.KeysProvided || request.Kind == "reverify" {
		selector = keys
	}
	canonical, err := canonicaljson.Marshal(map[string]any{
		"schema_id":        verificationRequestSchemaID,
		"kind":             request.Kind,
		"pack_keys":        selector,
		"pack_version":     request.PackVersion,
		"container_sha256": containerSHA256,
		"reason":           request.Reason,
	})
	if err != nil {
		return verificationIdentity{}, err
	}
	receipt := receiptKey{RouteKey: "reference_packs." + request.Kind, ActorUserID: request.ActorUserID, ScopeKey: "deployment", ClientTxnID: request.ClientTxnID}
	if request.Kind == "reverify" {
		receipt.ScopeKey = keys[0] + ":" + request.PackVersion
	}
	return verificationIdentity{Canonical: canonical, Keys: keys, Receipt: receipt}, nil
}

// actionRequestIdentity binds an activate, disable or remove receipt to the
// exact version path and the admitted request, including its reason. The
// reason must already be normalized as ActionRequest requires: the admitting
// decoder maps an omitted, null or blank reason to nil, which encodes as null.
// A non-nil reason is encoded exactly as given.
func actionRequestIdentity(kind string, packKey string, packVersion string, request ActionRequest) ([]byte, error) {
	return canonicaljson.Marshal(map[string]any{
		"kind":         kind,
		"pack_key":     packKey,
		"pack_version": packVersion,
		"request": map[string]any{
			"client_txn_id": request.ClientTxnID,
			"reason":        optionalString(request.Reason),
		},
	})
}

func optionalString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}
