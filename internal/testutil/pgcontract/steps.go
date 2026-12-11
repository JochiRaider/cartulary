package pgcontract

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

// Execer runs a statement. A database, a connection and a transaction of
// database/sql each satisfy it; the caller chooses which, and so owns the
// connection, the transaction and any catalog admission around a step.
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Queryer reads one row, on the same handles as Execer.
type Queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

var clusterPrerequisites = declare("cluster_prerequisites", `
DO $cartulary_roles$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_schema_owner') THEN
        CREATE ROLE cartulary_schema_owner NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_runtime') THEN
        CREATE ROLE cartulary_runtime NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_recovery') THEN
        CREATE ROLE cartulary_recovery NOLOGIN;
    END IF;
	IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_migration_login') THEN
		CREATE ROLE cartulary_migration_login LOGIN PASSWORD NULL;
	END IF;
	IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_runtime_login') THEN
		CREATE ROLE cartulary_runtime_login LOGIN PASSWORD NULL;
	END IF;
	IF NOT EXISTS (SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'cartulary_recovery_login') THEN
		CREATE ROLE cartulary_recovery_login LOGIN PASSWORD NULL;
	END IF;
END
$cartulary_roles$;
ALTER ROLE cartulary_schema_owner NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
ALTER ROLE cartulary_runtime NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
ALTER ROLE cartulary_recovery NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS;
ALTER ROLE cartulary_migration_login LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD NULL;
ALTER ROLE cartulary_runtime_login LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD NULL;
ALTER ROLE cartulary_recovery_login LOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT NOREPLICATION NOBYPASSRLS PASSWORD NULL;
GRANT cartulary_schema_owner TO cartulary_migration_login WITH INHERIT FALSE, SET TRUE, ADMIN FALSE;
GRANT cartulary_runtime TO cartulary_runtime_login WITH INHERIT FALSE, SET TRUE, ADMIN FALSE;
GRANT cartulary_recovery TO cartulary_recovery_login WITH INHERIT FALSE, SET TRUE, ADMIN FALSE;
REVOKE cartulary_runtime, cartulary_recovery FROM cartulary_migration_login;
REVOKE cartulary_schema_owner, cartulary_recovery FROM cartulary_runtime_login;
REVOKE cartulary_schema_owner, cartulary_runtime FROM cartulary_recovery_login;
GRANT SET ON PARAMETER session_replication_role TO cartulary_recovery;`)

var clusterIdentity = declare("cluster_identity", `SELECT pg_catalog.current_setting('cluster_name')`)

var createDatabase = declare("create_database", `CREATE DATABASE "%s"`)

var freshDatabasePrerequisites = declare("fresh_database_prerequisites", `
CREATE EXTENSION IF NOT EXISTS pgcrypto WITH SCHEMA public VERSION '1.3';
CREATE EXTENSION IF NOT EXISTS citext WITH SCHEMA public VERSION '1.6';
ALTER SCHEMA public OWNER TO cartulary_schema_owner;
REVOKE CREATE, USAGE ON SCHEMA public FROM PUBLIC;
GRANT ALL ON SCHEMA public TO cartulary_schema_owner;
GRANT USAGE ON SCHEMA public TO cartulary_runtime, cartulary_recovery;
DO $extension_acl$
DECLARE
    routine pg_catalog.regprocedure;
BEGIN
    FOR routine IN
        SELECT procedure.oid::pg_catalog.regprocedure
          FROM pg_catalog.pg_proc AS procedure
          JOIN pg_catalog.pg_depend AS dependency
            ON dependency.classid = 'pg_catalog.pg_proc'::pg_catalog.regclass
           AND dependency.objid = procedure.oid
           AND dependency.deptype = 'e'
          JOIN pg_catalog.pg_extension AS extension
            ON extension.oid = dependency.refobjid
         WHERE extension.extname IN ('pgcrypto', 'citext')
         ORDER BY procedure.oid::pg_catalog.regprocedure::text
    LOOP
        EXECUTE format('REVOKE EXECUTE ON FUNCTION %s FROM PUBLIC', routine);
        EXECUTE format('GRANT EXECUTE ON FUNCTION %s TO cartulary_schema_owner, cartulary_runtime, cartulary_recovery', routine);
    END LOOP;
END
$extension_acl$;
DO $extension_type_acl$
DECLARE
    extension_type text;
BEGIN
    FOR extension_type IN
        SELECT format('%I.%I', type_namespace.nspname, candidate.typname)
          FROM pg_catalog.pg_type AS candidate
          JOIN pg_catalog.pg_namespace AS type_namespace
            ON type_namespace.oid = candidate.typnamespace
          JOIN pg_catalog.pg_depend AS dependency
            ON dependency.classid = 'pg_catalog.pg_type'::pg_catalog.regclass
           AND dependency.objid = candidate.oid
           AND dependency.deptype = 'e'
         JOIN pg_catalog.pg_extension AS extension
            ON extension.oid = dependency.refobjid
         WHERE extension.extname IN ('pgcrypto', 'citext')
           AND candidate.typelem = 0
         ORDER BY type_namespace.nspname, candidate.typname
    LOOP
        EXECUTE format('REVOKE USAGE ON TYPE %s FROM PUBLIC', extension_type);
        EXECUTE format('GRANT USAGE ON TYPE %s TO cartulary_schema_owner, cartulary_runtime, cartulary_recovery', extension_type);
    END LOOP;
END
$extension_type_acl$;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner IN SCHEMA public REVOKE ALL ON TABLES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner IN SCHEMA public REVOKE ALL ON SEQUENCES FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner REVOKE EXECUTE ON FUNCTIONS FROM PUBLIC;
ALTER DEFAULT PRIVILEGES FOR ROLE cartulary_schema_owner REVOKE USAGE ON TYPES FROM PUBLIC;
`)

var databaseGrants = declare("database_grants", `REVOKE CONNECT, TEMPORARY ON DATABASE %s FROM PUBLIC;
GRANT CONNECT ON DATABASE %s TO cartulary_migration_login, cartulary_runtime_login, cartulary_recovery_login;`)

var (
	templateTerminateConnections = declare("template_terminate_connections", `SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE datname = $1 AND pid <> pg_backend_pid()`)
	templateDisableConnections   = declare("template_disable_connections", `ALTER DATABASE %s WITH ALLOW_CONNECTIONS false`)
	templateMark                 = declare("template_mark", `ALTER DATABASE %s WITH IS_TEMPLATE true`)
	templateCheckpoint           = declare("template_checkpoint", `CHECKPOINT`)
)

var seedAdopt = declare("seed_adopt", `ALTER DATABASE %s RENAME TO %s`)

var serverFacts = declare("server_facts", `SELECT current_setting('server_version_num')::integer, current_setting('data_checksums')::text, COALESCE((SELECT 'lz4' = ANY(enumvals) FROM pg_catalog.pg_settings WHERE name = 'default_toast_compression'), false), COALESCE((SELECT datlocprovider = 'b' AND datlocale = 'C.UTF-8' FROM pg_catalog.pg_database WHERE datname = current_database()), false)`)

// quoteIdentifier quotes a database name as the PostgreSQL driver's
// identifier sanitizer does: NUL bytes dropped, double quotes doubled.
func quoteIdentifier(name string) string {
	return `"` + strings.ReplaceAll(strings.ReplaceAll(name, "\x00", ""), `"`, `""`) + `"`
}

// InitializeCluster creates the roles and logins every database of a cluster
// relies on. It runs once, in the cluster a seed is built from.
func InitializeCluster(ctx context.Context, e Execer) error {
	if _, err := e.ExecContext(ctx, clusterPrerequisites.text); err != nil {
		return fmt.Errorf("initialize postgres prerequisites: %w", err)
	}
	return nil
}

// ClusterIdentity returns the identity the server was started with. Seeded
// generations share data-directory identity, so the server setting is the
// only proof of which generation answered.
func ClusterIdentity(ctx context.Context, q Queryer) (string, error) {
	var identity string
	err := q.QueryRowContext(ctx, clusterIdentity.text).Scan(&identity)
	return identity, err
}

// CreateDatabase creates an empty database. The name is a harness-made
// identifier of lower-case letters, digits and underscores.
func CreateDatabase(ctx context.Context, e Execer, name string) error {
	if _, err := e.ExecContext(ctx, fmt.Sprintf(createDatabase.text, name)); err != nil {
		return fmt.Errorf("create test database %s: %w", name, err)
	}
	return nil
}

// PrepareFreshDatabase establishes database-local prerequisites before
// migrations: extensions, schema ownership and the grants of GrantDatabase.
// The handle is connected to the named database, and its cluster already has
// the prerequisites of InitializeCluster.
func PrepareFreshDatabase(ctx context.Context, e Execer, name string) error {
	if _, err := e.ExecContext(ctx, freshDatabasePrerequisites.text); err != nil {
		return fmt.Errorf("prepare fresh database prerequisites: %w", err)
	}
	return GrantDatabase(ctx, e, name)
}

// GrantDatabase limits connection to the purpose logins. A clone needs it
// too: database privileges are not copied from a template.
func GrantDatabase(ctx context.Context, e Execer, name string) error {
	quoted := quoteIdentifier(name)
	_, err := e.ExecContext(ctx, fmt.Sprintf(databaseGrants.text, quoted, quoted))
	return err
}

// SealTemplate makes a migrated database an immutable template: it ends the
// database's sessions, refuses new ones, marks it a template and settles its
// initialization with a checkpoint, which keeps that file-sync backlog out of
// the first borrower's bounded drop.
func SealTemplate(ctx context.Context, e Execer, name string) error {
	if _, err := e.ExecContext(ctx, templateTerminateConnections.text, name); err != nil {
		return fmt.Errorf("terminate template database connections: %w", err)
	}
	quoted := quoteIdentifier(name)
	if _, err := e.ExecContext(ctx, fmt.Sprintf(templateDisableConnections.text, quoted)); err != nil {
		return fmt.Errorf("disable template database connections: %w", err)
	}
	if _, err := e.ExecContext(ctx, fmt.Sprintf(templateMark.text, quoted)); err != nil {
		return fmt.Errorf("mark template database as template: %w", err)
	}
	if _, err := e.ExecContext(ctx, templateCheckpoint.text); err != nil {
		return fmt.Errorf("settle template initialization checkpoint: %w", err)
	}
	return nil
}

// AdoptSeedTemplate renames the template a seeded generation holds, seed, to
// the owner's template identity, name.
func AdoptSeedTemplate(ctx context.Context, e Execer, seed, name string) error {
	if _, err := e.ExecContext(ctx, fmt.Sprintf(seedAdopt.text, quoteIdentifier(seed), quoteIdentifier(name))); err != nil {
		return fmt.Errorf("adopt seed template %s: %w", name, err)
	}
	return nil
}

// A server fails verification for one of these reasons. They carry no cause:
// a caller restates each as the admission reason its own readers recognize.
var (
	ErrServerFactsUnreadable     = errors.New("postgres server facts are unreadable")
	ErrServerVersionMismatch     = errors.New("postgres server version differs from the required version")
	ErrDataChecksumsDisabled     = errors.New("postgres data checksums are disabled")
	ErrLZ4CompressionUnsupported = errors.New("postgres lz4 compression is unsupported")
	ErrDatabaseCollationMismatch = errors.New("postgres database collation is not builtin C.UTF-8")
)

// VerifyServer admits a server only when it runs the required version with
// data checksums on, lz4 compression available and the connected database
// collated by the builtin C.UTF-8 locale, as production admission requires.
// The required version is the caller's because the production package that
// states it is not a standard-library import.
func VerifyServer(ctx context.Context, q Queryer, requiredVersionNum int) error {
	var version int
	var checksums string
	var lz4, codePointCollation bool
	if err := q.QueryRowContext(ctx, serverFacts.text).Scan(&version, &checksums, &lz4, &codePointCollation); err != nil {
		return ErrServerFactsUnreadable
	}
	if version != requiredVersionNum {
		return ErrServerVersionMismatch
	}
	if checksums != "on" {
		return ErrDataChecksumsDisabled
	}
	if !lz4 {
		return ErrLZ4CompressionUnsupported
	}
	if !codePointCollation {
		return ErrDatabaseCollationMismatch
	}
	return nil
}
