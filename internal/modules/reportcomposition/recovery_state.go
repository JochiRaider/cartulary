package reportcomposition

import recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"

func RecoveryStateContribution() recoverystate.Contribution {
	return recoverystate.NewContribution("module.reportcomposition", recoverystate.AuthoritativeTables(
		"report_composition_export_chunks",
		"report_composition_export_jobs",
		"report_composition_exports",
		"report_compositions",
	))
}
