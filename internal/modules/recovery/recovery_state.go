package recovery

import recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"

func RecoveryStateContribution() recoverystate.Contribution {
	return recoverystate.NewContribution(
		"module.recovery",
		append(recoverystate.AuthoritativeTables("operator_recovery_journal"),
			recoverystate.RecoveryMetadataTables("recovery_target_state")...),
	)
}

// DeploymentAdminRecoveryStateContribution classifies the four tables of
// migration owner deployment_admin (migration 00005), which has no Go module.
// Recovery is the only Go writer of backup_sets and restore_verification_runs,
// and recovery assembly already composes the frozen catalog from this package,
// so the declaration lives here rather than in a one-declaration module or in
// composition. A move must keep the owner ID, the four classifications and the
// assembly order, so that the frozen catalog bytes and digest stay unchanged.
func DeploymentAdminRecoveryStateContribution() recoverystate.Contribution {
	tables := recoverystate.AuthoritativeTables(
		"deployment_admin_audit_events",
		"deployment_bootstrap_state",
	)
	tables = append(tables, recoverystate.RecoveryMetadataTables(
		"backup_sets",
		"restore_verification_runs",
	)...)
	return recoverystate.NewContribution("module.deployment_admin", tables)
}
