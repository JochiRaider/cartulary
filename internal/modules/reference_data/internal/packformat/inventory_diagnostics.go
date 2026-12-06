package packformat

import (
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

func InventoryFindings(check string, m Manifest, inventory Inventory, operator bool, emit FindingSink) error {
	return formatError(envelope.InventoryFindings(check, m, inventory, operator, emit))
}

func TrustBindingFindings(m Manifest, manifestSHA, payloadSHA string, proposal TrustProposal, emit FindingSink) error {
	return formatError(envelope.TrustBindingFindings(m, manifestSHA, payloadSHA, proposal, emit))
}
