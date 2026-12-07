package packformat

import (
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

// InventoryFindings enumerates the inventory findings of an operator-imported
// container, whose fixed members include the bundle and its TUF metadata. A
// packaged release is admitted through ValidateInventory and has no findings
// program.
func InventoryFindings(check string, m Manifest, inventory Inventory, emit FindingSink) error {
	return envelope.InventoryFindings(check, m, inventory, true, emit)
}

func TrustBindingFindings(m Manifest, manifestSHA, payloadSHA string, proposal TrustProposal, emit FindingSink) error {
	return envelope.TrustBindingFindings(m, manifestSHA, payloadSHA, proposal, emit)
}
