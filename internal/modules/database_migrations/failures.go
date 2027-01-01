package database_migrations

import (
	"context"
	"errors"
)

const (
	reasonMigrationContextInvalid        = "migration_context_invalid"
	reasonMigrationSourceInvalid         = "migration_source_invalid"
	reasonMigrationDatabaseUnavailable   = "migration_database_unavailable"
	reasonMigrationLockAcquisitionFailed = "migration_lock_acquisition_failed"
	reasonSchemaExtensionPrerequisite    = "schema_extension_prerequisite_invalid"
	reasonSchemaMigrationHistoryInvalid  = "schema_migration_history_invalid"
	reasonHistoricalMigrationLineage     = "historical_migration_lineage"
	reasonSchemaMigrationRequired        = "schema_migration_required"
	reasonSchemaVersionAhead             = "schema_version_ahead"
	reasonSchemaMigrationExecutionFailed = "schema_migration_execution_failed"
	reasonSchemaMigrationCleanupFailed   = "schema_migration_cleanup_failed"
	reasonSchemaMigrationPostcondition   = "schema_migration_postcondition_failed"
)

// FailureReasons returns the closed reason codes a migration failure reports
// as a code line (Core 04 REQ-04-176). historical_migration_lineage is absent:
// it is reported only inside the remediation report.
func FailureReasons() []string {
	return []string{
		reasonMigrationContextInvalid,
		reasonMigrationSourceInvalid,
		reasonMigrationDatabaseUnavailable,
		reasonMigrationLockAcquisitionFailed,
		reasonSchemaExtensionPrerequisite,
		reasonSchemaMigrationHistoryInvalid,
		reasonSchemaMigrationRequired,
		reasonSchemaVersionAhead,
		reasonSchemaMigrationExecutionFailed,
		reasonSchemaMigrationCleanupFailed,
		reasonSchemaMigrationPostcondition,
	}
}

// MigrationFailure is the closed, safe diagnostic surface for migration
// failures. Implementations never return vendor or deployment data from
// Error or ReasonCode.
type MigrationFailure interface {
	error
	ReasonCode() string
}

// RemediationReporter is a migration failure with a stable operator report.
type RemediationReporter interface {
	MigrationFailure
	RemediationReportJSON() string
}

type migrationFailure struct {
	reasonCode string
	safeCause  error
}

func newMigrationFailure(reasonCode string, cause error) error {
	failure := &migrationFailure{reasonCode: reasonCode}
	switch {
	case errors.Is(cause, context.Canceled):
		failure.safeCause = context.Canceled
	case errors.Is(cause, context.DeadlineExceeded):
		failure.safeCause = context.DeadlineExceeded
	}
	return failure
}

func (failure *migrationFailure) Error() string {
	return failure.reasonCode
}

func (failure *migrationFailure) ReasonCode() string {
	return failure.reasonCode
}

func (failure *migrationFailure) Unwrap() error {
	return failure.safeCause
}

// normalizeProviderFailure closes an error of the Goose provider. Goose joins
// the failure of its cleanup to the error that caused it, and the cause decides.
func normalizeProviderFailure(ctx context.Context, err error) error {
	for candidate := err; candidate != nil; candidate = errors.Unwrap(candidate) {
		if many, ok := candidate.(interface{ Unwrap() []error }); ok {
			if parts := many.Unwrap(); len(parts) > 0 && parts[0] != nil {
				err = parts[0]
			}
			break
		}
	}
	var failure MigrationFailure
	if errors.As(err, &failure) {
		return failure
	}
	if ctx.Err() != nil {
		err = ctx.Err()
	}
	return newMigrationFailure(reasonSchemaMigrationExecutionFailed, err)
}

var _ MigrationFailure = (*migrationFailure)(nil)
