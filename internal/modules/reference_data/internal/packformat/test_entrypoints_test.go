package packformat

import (
	"context"
	"time"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

// Test-only entry points. Production reaches these rules through Extract,
// TrustChecks run by RunChecks, and DecodeBootstrap. Tests call the format
// library's own entry points through the application error mapping to pin
// one rule at a time.

func ValidatePath(name string, directory bool) error {
	return formatError(envelope.ValidatePath(name, directory))
}

func AdmitBootstrap(data []byte) (TrustSnapshot, error) {
	v, e := envelope.AdmitBootstrap(data)
	return v, formatError(e)
}

func VerifyTrust(files map[string][]byte, inventory Inventory, repository string, at time.Time, snapshot TrustSnapshot) (TrustProposal, error) {
	v, e := envelope.VerifyTrust(context.Background(), files, inventory, repository, at, snapshot)
	return v, formatError(e)
}
