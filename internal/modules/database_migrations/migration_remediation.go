package database_migrations

import (
	"encoding/json"
	"strings"
)

const migrationRemediationSchemaID = "cartulary.migration_remediation_report.v1"

// historicalMigrationLineageHint names the current lineage's catalog, derived
// from the lineage identity so a later rebaseline cannot leave it stale (Core
// 01 §2.1A).
var historicalMigrationLineageHint = "Destroy and recreate this database, then apply the Production DDL Rebaseline " +
	strings.TrimPrefix(canonicalLineageID, "cartulary.prod_ddl_rebaseline.") + " catalog from version 1."

type migrationRemediationReport struct {
	SchemaID    string                        `json:"schema_id"`
	Boundary    string                        `json:"boundary"`
	FromVersion int64                         `json:"from_version"`
	ToVersion   int64                         `json:"to_version"`
	Findings    []migrationRemediationFinding `json:"findings"`
}

type migrationRemediationFinding struct {
	Field           string                    `json:"field"`
	RawValue        *string                   `json:"raw_value,omitempty"`
	RawValuePair    migrationRemediationFacts `json:"raw_value_pair"`
	ReasonCode      string                    `json:"reason_code"`
	RemediationHint string                    `json:"remediation_hint"`
}

type migrationRemediationFacts struct {
	CurrentVersion        int64    `json:"current_version"`
	ExpectedLineageID     string   `json:"expected_lineage_id"`
	LineageTablePresent   bool     `json:"lineage_table_present"`
	ObservedLineageIDs    []string `json:"observed_lineage_ids"`
	RepositoryHeadVersion int64    `json:"repository_head_version"`
	TargetVersion         int64    `json:"target_version"`
}

type migrationRemediationError struct {
	report migrationRemediationReport
}

func (err *migrationRemediationError) Error() string {
	return err.RemediationReportJSON()
}

func (err *migrationRemediationError) ReasonCode() string {
	return reasonHistoricalMigrationLineage
}

func (err *migrationRemediationError) RemediationReportJSON() string {
	encoded, _ := json.Marshal(err.report)
	return string(encoded)
}

// newMigrationLineageRemediationError reports a database that source cannot
// continue. The only way on is the whole catalog, so the report's target is the
// head of source.
func newMigrationLineageRemediationError(source *Source, snapshot migrationStateSnapshot, currentVersion int64) error {
	var rawValue *string
	if len(snapshot.LineageIDs) > 0 {
		rawValue = &snapshot.LineageIDs[0]
	}
	return &migrationRemediationError{report: migrationRemediationReport{
		SchemaID:    migrationRemediationSchemaID,
		Boundary:    source.lineageBoundary,
		FromVersion: currentVersion,
		ToVersion:   source.headVersion(),
		Findings: []migrationRemediationFinding{{
			Field:    "schema_migration_lineage",
			RawValue: rawValue,
			RawValuePair: migrationRemediationFacts{
				CurrentVersion:        currentVersion,
				ExpectedLineageID:     source.lineageID,
				LineageTablePresent:   snapshot.LineageTablePresent,
				ObservedLineageIDs:    append([]string{}, snapshot.LineageIDs...),
				RepositoryHeadVersion: source.headVersion(),
				TargetVersion:         source.headVersion(),
			},
			ReasonCode:      reasonHistoricalMigrationLineage,
			RemediationHint: historicalMigrationLineageHint,
		}},
	}}
}

var _ RemediationReporter = (*migrationRemediationError)(nil)
