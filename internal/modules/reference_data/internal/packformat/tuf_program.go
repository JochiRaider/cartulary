package packformat

import (
	"time"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

func TrustChecks(files map[string][]byte, inventory Inventory, repository string, at time.Time, snapshot TrustSnapshot) (map[string]CheckFunc, func() TrustProposal) {
	p, r := envelope.TrustChecks(files, inventory, repository, at, snapshot)
	return formatChecks(p), r
}
