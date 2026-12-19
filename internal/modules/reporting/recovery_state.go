package reporting

import recoverystate "github.com/JochiRaider/cartulary/internal/platform/recoverystate"

func RecoveryStateContribution() recoverystate.Contribution {
	return recoverystate.NewContribution(
		"module.reporting",
		recoverystate.AuthoritativeTables(
			"reporting_release_reveal_maps",
			"reporting_job_payloads",
			"reporting_render_failure_records",
			"reporting_imported_artifact_files",
			"reporting_imported_artifact_chunks",
			"reporting_release_approvals",
			"reporting_releases",
			"reporting_render_bundle_file_chunks",
			"reporting_render_bundle_files",
			"reporting_render_bundles",
			"reporting_snapshots",
		),
	)
}
