package parties

import recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"

// RecoveryStateContribution classifies the Party tables for recovery: parties
// is authoritative, and party_active_key_claims is rebuilt from it by
// parties.restore_active_key_claims.v1.
func RecoveryStateContribution() recoverystate.Contribution {
	tables := recoverystate.AuthoritativeTables("parties")
	tables = append(tables, recoverystate.RebuildableTables(
		"parties.restore_active_key_claims.v1",
		"party_active_key_claims",
	)...)
	return recoverystate.NewContribution("module.parties", tables)
}
