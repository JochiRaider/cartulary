package recovery

// PhaseReporter receives each payload phase of Core 01 REQ-01-594 as that
// phase's work starts, so the last phase reported is the one that is running.
// A nil reporter reports nothing.
type PhaseReporter func(phase string)

func (report PhaseReporter) start(phase string) {
	if report != nil {
		report(phase)
	}
}

// The payload phases that capture, restore and restore verification report.
const (
	PhasePostgresBackup    = "postgres_backup"
	PhaseObjectBackup      = "object_backup"
	PhasePostgresRestore   = "postgres_restore"
	PhaseObjectRestore     = "object_restore"
	PhaseProjectionRebuild = "projection_rebuild"
	PhaseInvariantCheck    = "invariant_check"
	PhaseWorkbookProbe     = "workbook_probe"
	PhaseAttestationUpdate = "attestation_update"
)
