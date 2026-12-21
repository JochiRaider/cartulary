package links

import (
	"github.com/JochiRaider/cartulary/internal/modules/links/internal/sourcestate"
	recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"
)

// RecoveryStateContribution returns the Links tables' contribution to recovery
// state.
func RecoveryStateContribution() (recoverystate.Contribution, error) {
	return sourcestate.RecoveryStateContribution()
}
