package database_migrations

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
)

// The migrate command reads a database over database/sql and a server reads it
// over pgx. Both send these statements and judge the answers in one place.
const (
	migrationTablesSQL = `
SELECT to_regclass('public.goose_db_version') IS NOT NULL,
       to_regclass('public.schema_migration_lineage') IS NOT NULL`

	// No authored version is negative, so a missing one cannot pass as Goose's zero row.
	migrationLedgerSQL = `
SELECT COALESCE(json_agg(json_build_object('version', COALESCE(version_id, -1), 'is_applied', is_applied) ORDER BY id), '[]')::text
FROM public.goose_db_version`

	migrationLineageSQL = `
SELECT COALESCE(json_agg(lineage_id ORDER BY lineage_id), '[]')::text
FROM public.schema_migration_lineage`
)

type stateRow interface{ Scan(dest ...any) error }

// migrationStateRows issues the three statements over one driver.
type migrationStateRows struct {
	tables, ledger, lineage func() stateRow
}

type sqlStateReader interface {
	QueryRowContext(context.Context, string, ...any) *sql.Row
}

func sqlStateRows(ctx context.Context, reader sqlStateReader) migrationStateRows {
	return migrationStateRows{
		tables:  func() stateRow { return reader.QueryRowContext(ctx, migrationTablesSQL) },
		ledger:  func() stateRow { return reader.QueryRowContext(ctx, migrationLedgerSQL) },
		lineage: func() stateRow { return reader.QueryRowContext(ctx, migrationLineageSQL) },
	}
}

func pgxStateRows(ctx context.Context, reader LedgerReader) migrationStateRows {
	return migrationStateRows{
		tables:  func() stateRow { return reader.QueryRow(ctx, migrationTablesSQL) },
		ledger:  func() stateRow { return reader.QueryRow(ctx, migrationLedgerSQL) },
		lineage: func() stateRow { return reader.QueryRow(ctx, migrationLineageSQL) },
	}
}

type migrationLedgerRow struct {
	Version   int64 `json:"version"`
	IsApplied bool  `json:"is_applied"`
}

type migrationStateSnapshot struct {
	LedgerTablePresent  bool
	LedgerRows          []migrationLedgerRow
	LineageTablePresent bool
	LineageIDs          []string
}

type migrationState uint8

const (
	migrationStatePristine migrationState = iota
	migrationStateBehind
	migrationStateCurrent
	migrationStateAhead
)

func readMigrationState(rows migrationStateRows) (migrationStateSnapshot, error) {
	var snapshot migrationStateSnapshot
	if err := rows.tables().Scan(&snapshot.LedgerTablePresent, &snapshot.LineageTablePresent); err != nil {
		return migrationStateSnapshot{}, fmt.Errorf("inspect migration state: %w", err)
	}
	if snapshot.LedgerTablePresent {
		if err := scanJSON(rows.ledger(), &snapshot.LedgerRows); err != nil {
			return migrationStateSnapshot{}, fmt.Errorf("read migration ledger: %w", err)
		}
	}
	if snapshot.LineageTablePresent {
		if err := scanJSON(rows.lineage(), &snapshot.LineageIDs); err != nil {
			return migrationStateSnapshot{}, fmt.Errorf("read migration lineage: %w", err)
		}
	}
	return snapshot, nil
}

func scanJSON(row stateRow, into any) error {
	var encoded string
	if err := row.Scan(&encoded); err != nil {
		return err
	}
	return json.Unmarshal([]byte(encoded), into)
}

func classifyMigrationState(source *Source, snapshot migrationStateSnapshot) (migrationState, error) {
	if err := validateSource(source); err != nil {
		return 0, newMigrationFailure(reasonMigrationSourceInvalid, err)
	}
	currentVersion, err := appliedMigrationVersion(snapshot)
	if err != nil {
		return 0, err
	}
	if currentVersion == 0 {
		if snapshot.LineageTablePresent || len(snapshot.LineageIDs) != 0 {
			return 0, invalidMigrationHistory()
		}
		return migrationStatePristine, nil
	}
	if len(snapshot.LineageIDs) != 1 || snapshot.LineageIDs[0] != source.lineageID {
		return 0, newMigrationLineageRemediationError(source, snapshot, currentVersion)
	}
	switch {
	case currentVersion < source.headVersion():
		return migrationStateBehind, nil
	case currentVersion == source.headVersion():
		return migrationStateCurrent, nil
	default:
		return migrationStateAhead, nil
	}
}

// appliedMigrationVersion returns the greatest version of an applied history,
// and zero for a database with none. A history is valid only when every row is
// applied and the versions run from one upwards without a gap or a repeat.
func appliedMigrationVersion(snapshot migrationStateSnapshot) (int64, error) {
	if (!snapshot.LedgerTablePresent && len(snapshot.LedgerRows) != 0) ||
		(!snapshot.LineageTablePresent && len(snapshot.LineageIDs) != 0) {
		return 0, invalidMigrationHistory()
	}

	seenVersions := make(map[int64]struct{}, len(snapshot.LedgerRows))
	expectedVersion := int64(1)
	seenZero := false
	currentVersion := int64(0)
	for index, row := range snapshot.LedgerRows {
		if !row.IsApplied {
			return 0, invalidMigrationHistory()
		}
		if row.Version == 0 {
			// Goose's single leading zero row is a control sentinel, not an
			// authored migration version.
			if seenZero || index != 0 || currentVersion != 0 {
				return 0, invalidMigrationHistory()
			}
			seenZero = true
			continue
		}
		if row.Version < 0 {
			return 0, invalidMigrationHistory()
		}
		if _, duplicate := seenVersions[row.Version]; duplicate {
			return 0, invalidMigrationHistory()
		}
		if row.Version != expectedVersion {
			return 0, invalidMigrationHistory()
		}
		seenVersions[row.Version] = struct{}{}
		currentVersion = row.Version
		expectedVersion++
	}
	return currentVersion, nil
}

func invalidMigrationHistory() error {
	return newMigrationFailure(reasonSchemaMigrationHistoryInvalid, nil)
}

// migrationWorkNeeded judges a database against source. It refuses every state
// from which source cannot continue, and reports whether migrations are pending.
func migrationWorkNeeded(ctx context.Context, reader sqlStateReader, source *Source) (bool, error) {
	snapshot, err := readMigrationState(sqlStateRows(ctx, reader))
	if err != nil {
		return false, newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	state, err := classifyMigrationState(source, snapshot)
	if err != nil {
		return false, err
	}
	if err := validateMigrationPrerequisites(ctx, reader); err != nil {
		return false, err
	}
	if state == migrationStatePristine {
		contaminated, contaminationErr := databaseHasPreexistingObjects(ctx, reader)
		if contaminationErr != nil {
			return false, contaminationErr
		}
		if contaminated {
			return false, newMigrationLineageRemediationError(source, migrationStateSnapshot{}, 0)
		}
	}
	switch state {
	case migrationStatePristine, migrationStateBehind:
		return true, nil
	case migrationStateCurrent:
		return false, nil
	case migrationStateAhead:
		return false, newMigrationFailure(reasonSchemaVersionAhead, nil)
	}
	return false, newMigrationFailure(reasonSchemaMigrationHistoryInvalid, nil)
}

func validateMigrationPrerequisites(ctx context.Context, reader sqlStateReader) error {
	var valid bool
	if err := reader.QueryRowContext(ctx, `
SELECT COUNT(*) = 2
   AND BOOL_AND(
       (extension.extname = 'pgcrypto' AND extension.extversion = '1.3')
       OR (extension.extname = 'citext' AND extension.extversion = '1.6')
   )
   AND BOOL_AND(namespace.nspname = 'public')
FROM pg_catalog.pg_extension AS extension
JOIN pg_catalog.pg_namespace AS namespace
  ON namespace.oid = extension.extnamespace
WHERE extension.extname IN ('pgcrypto', 'citext')
`).Scan(&valid); err != nil {
		return newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	if !valid {
		return newMigrationFailure(reasonSchemaExtensionPrerequisite, nil)
	}
	return nil
}

func databaseHasPreexistingObjects(ctx context.Context, reader sqlStateReader) (bool, error) {
	var contaminated bool
	if err := reader.QueryRowContext(ctx, `
WITH extension_objects AS (
    SELECT dependency.classid, dependency.objid
    FROM pg_catalog.pg_depend AS dependency
    JOIN pg_catalog.pg_extension AS extension
      ON extension.oid = dependency.refobjid
    WHERE dependency.deptype = 'e'
      AND extension.extname IN ('pgcrypto', 'citext')
), contamination AS (
    SELECT relation.oid
    FROM pg_catalog.pg_class AS relation
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = relation.relnamespace
    WHERE namespace.nspname = 'public'
      AND relation.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
      AND relation.relname NOT IN ('goose_db_version', 'goose_db_version_id_seq')
      AND NOT EXISTS (
          SELECT 1
          FROM extension_objects
          WHERE extension_objects.classid = 'pg_catalog.pg_class'::pg_catalog.regclass
            AND extension_objects.objid = relation.oid
      )
    UNION ALL
    SELECT procedure.oid
    FROM pg_catalog.pg_proc AS procedure
    JOIN pg_catalog.pg_namespace AS namespace
      ON namespace.oid = procedure.pronamespace
    WHERE namespace.nspname = 'public'
      AND NOT EXISTS (
          SELECT 1
          FROM extension_objects
          WHERE extension_objects.classid = 'pg_catalog.pg_proc'::pg_catalog.regclass
            AND extension_objects.objid = procedure.oid
      )
    UNION ALL
    SELECT namespace.oid
    FROM pg_catalog.pg_namespace AS namespace
    WHERE namespace.nspname NOT IN ('public', 'information_schema')
      AND namespace.nspname NOT LIKE 'pg\_%' ESCAPE E'\\'
)
SELECT EXISTS (SELECT 1 FROM contamination)
`).Scan(&contaminated); err != nil {
		return false, newMigrationFailure(reasonMigrationDatabaseUnavailable, err)
	}
	return contaminated, nil
}
