package postgres

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"

	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/rootedfs"
)

const (
	FilesystemRuntimeDSNFile   = "postgres.runtime.dsn"
	FilesystemMigrationDSNFile = "postgres.migration.dsn"
	FilesystemRecoveryDSNFile  = "postgres.recovery.dsn"

	filesystemRetiredDSNFile = "postgres.dsn"

	filesystemRootDSNMaximumBytes int64 = 65536
	managedServiceDSNPrefix             = "CARTULARY_POSTGRES_"
	managedServiceDSNSuffix             = "_DSN"
)

const (
	ReasonPurposeUnknown                     = "unsupported_postgres_purpose"
	ReasonBindingInvalid                     = "postgres_binding_invalid"
	ReasonRetiredCredentialPresent           = "retired_postgres_binding_present"
	ReasonUnselectedPurposeCredentialPresent = "cross_purpose_postgres_binding_present"
	ReasonSelectedCredentialMissing          = "postgres_binding_missing"
	ReasonSelectedCredentialInvalid          = "postgres_binding_invalid"
	ReasonEffectiveRoleMismatch              = "postgres_effective_role_mismatch"
	ReasonServerVersionMismatch              = "postgres_server_version_mismatch"
	ReasonDataChecksumsDisabled              = "postgres_data_checksums_disabled"
	ReasonLZ4CompressionUnsupported          = "postgres_lz4_compression_unsupported"
	ReasonDatabaseCollationMismatch          = "postgres_database_collation_mismatch"
	ReasonAdmissionFailed                    = "postgres_admission_failed"

	RequiredServerVersionNum = 180006
)

type Purpose uint8

const (
	PurposeRuntime Purpose = iota + 1
	PurposeMigration
	PurposeRecovery
)

type ConfigurationError struct {
	reason string
}

func (err *ConfigurationError) Error() string {
	return err.reason
}

func (err *ConfigurationError) Reason() string {
	return err.reason
}

func configurationError(reason string) error {
	return &ConfigurationError{reason: reason}
}

type Settings struct {
	BindingKind  string
	RootPath     string
	DSN          string
	ServiceRef   string
	Purpose      Purpose
	ExpectedRole string
	// MaxConnections bounds the admitted pool when positive. Zero keeps the
	// driver default for purposes without an explicit deployment setting.
	MaxConnections int32
}

type Binding struct {
	BindingKind string
	RootPath    string
	ServiceRef  string
}

func ResolveSettings(binding Binding, purpose Purpose, env map[string]string) (Settings, error) {
	selected, ok := purposeContractFor(purpose)
	if !ok {
		return Settings{}, configurationError(ReasonPurposeUnknown)
	}

	switch binding.BindingKind {
	case "filesystem_root":
		if binding.RootPath == "" || binding.ServiceRef != "" {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		root, err := rootedfs.Open(binding.RootPath)
		if err != nil {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		defer root.Close()

		retiredPresent, err := root.Exists(rootedfs.MustParseReference(filesystemRetiredDSNFile))
		if err != nil {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		if retiredPresent {
			return Settings{}, configurationError(ReasonRetiredCredentialPresent)
		}
		for _, candidate := range purposeContracts() {
			if candidate.purpose == purpose {
				continue
			}
			present, presenceErr := root.Exists(rootedfs.MustParseReference(candidate.file))
			if presenceErr != nil {
				return Settings{}, configurationError(ReasonBindingInvalid)
			}
			if present {
				return Settings{}, configurationError(ReasonUnselectedPurposeCredentialPresent)
			}
		}

		selectedReference := rootedfs.MustParseReference(selected.file)
		present, err := root.Exists(selectedReference)
		if err != nil {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		if !present {
			return Settings{}, configurationError(ReasonSelectedCredentialMissing)
		}
		payload, _, err := root.ReadRegular(selectedReference, filesystemRootDSNMaximumBytes)
		if err != nil {
			return Settings{}, configurationError(ReasonSelectedCredentialInvalid)
		}
		dsn, ok := decodeDSNFile(payload)
		if !ok || inheritedPostgresSettings(env) || !validDSN(dsn) {
			return Settings{}, configurationError(ReasonSelectedCredentialInvalid)
		}
		return Settings{
			BindingKind:  "filesystem_root",
			RootPath:     binding.RootPath,
			DSN:          dsn,
			Purpose:      purpose,
			ExpectedRole: selected.role,
		}, nil

	case "managed_service":
		if binding.RootPath != "" || normalizeServiceRef(binding.ServiceRef) == "" {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		retiredKey, ok := retiredEnvKeyForServiceRef(binding.ServiceRef)
		if !ok {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		if envPresent(env, retiredKey) {
			return Settings{}, configurationError(ReasonRetiredCredentialPresent)
		}
		for _, candidate := range purposeContracts() {
			if candidate.purpose == purpose {
				continue
			}
			key, keyErr := EnvKeyForServiceRef(binding.ServiceRef, candidate.purpose)
			if keyErr != nil {
				return Settings{}, configurationError(ReasonBindingInvalid)
			}
			if envPresent(env, key) {
				return Settings{}, configurationError(ReasonUnselectedPurposeCredentialPresent)
			}
		}
		key, err := EnvKeyForServiceRef(binding.ServiceRef, purpose)
		if err != nil {
			return Settings{}, configurationError(ReasonBindingInvalid)
		}
		dsn, present := lookupEnv(env, key)
		if !present {
			return Settings{}, configurationError(ReasonSelectedCredentialMissing)
		}
		if dsn == "" || inheritedPostgresSettings(env) || !validDSN(dsn) {
			return Settings{}, configurationError(ReasonSelectedCredentialInvalid)
		}
		return Settings{
			BindingKind:  "managed_service",
			DSN:          dsn,
			ServiceRef:   binding.ServiceRef,
			Purpose:      purpose,
			ExpectedRole: selected.role,
		}, nil
	default:
		return Settings{}, configurationError(ReasonBindingInvalid)
	}
}

var _ func(Binding, Purpose, map[string]string) (Settings, error) = ResolveSettings

// AdmittedPool is an opaque pool handle whose constructor establishes the
// complete purpose, server-version, and checksum admission contract before it
// returns. Its private marker prevents callers from wrapping an unadmitted
// raw pool.
type AdmittedPool interface {
	dbport.DB
	Close()
	Pool() *pgxpool.Pool
	Acquire(context.Context) (*pgxpool.Conn, error)
	Reset()
	admittedPool()
}

type admittedPool struct {
	pool *pgxpool.Pool
}

func (*admittedPool) admittedPool() {}

func (pool *admittedPool) Pool() *pgxpool.Pool {
	if pool == nil {
		return nil
	}
	return pool.pool
}

func (pool *admittedPool) Close() {
	if pool != nil && pool.pool != nil {
		pool.pool.Close()
	}
}

func (pool *admittedPool) Exec(ctx context.Context, sql string, arguments ...any) (pgconn.CommandTag, error) {
	return pool.pool.Exec(ctx, sql, arguments...)
}

func (pool *admittedPool) Query(ctx context.Context, sql string, arguments ...any) (pgx.Rows, error) {
	return pool.pool.Query(ctx, sql, arguments...)
}

func (pool *admittedPool) QueryRow(ctx context.Context, sql string, arguments ...any) pgx.Row {
	return pool.pool.QueryRow(ctx, sql, arguments...)
}

func (pool *admittedPool) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	return pool.pool.BeginTx(ctx, options)
}

func (pool *admittedPool) Acquire(ctx context.Context) (*pgxpool.Conn, error) {
	return pool.pool.Acquire(ctx)
}

func (pool *admittedPool) Reset() {
	pool.pool.Reset()
}

func Setup(ctx context.Context, settings Settings) (AdmittedPool, error) {
	if !validSettingsPurpose(settings) {
		return nil, configurationError(ReasonPurposeUnknown)
	}
	driverDSN, tlsConfig, err := connectionInputs(settings.DSN)
	if err != nil {
		return nil, err
	}
	poolConfig, err := pgxpool.ParseConfig(driverDSN)
	if err != nil {
		return nil, configurationError(ReasonSelectedCredentialInvalid)
	}
	poolConfig.ConnConfig.TLSConfig = tlsConfig
	poolConfig.ConnConfig.Fallbacks = nil
	poolConfig.AfterConnect = connectionInitializer(settings, poolConfig.ConnConfig.User)
	if settings.MaxConnections < 0 {
		return nil, configurationError(ReasonBindingInvalid)
	}
	if settings.MaxConnections > 0 {
		poolConfig.MaxConns = settings.MaxConnections
	}
	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, admittedConnectionError(err)
	}
	connection, err := pool.Acquire(ctx)
	if err != nil {
		pool.Close()
		return nil, admittedConnectionError(err)
	}
	connection.Release()
	return &admittedPool{pool: pool}, nil
}

// OpenDedicatedSession opens one session outside pool for a holder that keeps
// it for the process lifetime, such as a lease (Core 04 REQ-04-145) or the
// Collaboration replay listener, so the holder never consumes pool capacity.
// It applies the pool's own connection configuration and admission hooks, so
// the session has the same DSN, TLS, credentials, effective role and admission
// checks as a pooled connection. The caller owns and closes the session.
func OpenDedicatedSession(ctx context.Context, pool *pgxpool.Pool) (*pgx.Conn, error) {
	if pool == nil {
		return nil, errors.New("dedicated session requires a postgres pool")
	}
	config := pool.Config()
	connConfig := config.ConnConfig
	if config.BeforeConnect != nil {
		if err := config.BeforeConnect(ctx, connConfig); err != nil {
			return nil, err
		}
	}
	connection, err := pgx.ConnectConfig(ctx, connConfig)
	if err != nil {
		return nil, err
	}
	if config.AfterConnect != nil {
		if err := config.AfterConnect(ctx, connection); err != nil {
			closeContext, cancel := context.WithTimeout(context.Background(), time.Second)
			defer cancel()
			_ = connection.Close(closeContext)
			return nil, err
		}
	}
	return connection, nil
}

// OpenReservedPool opens a small pool of at most connections outside pool, with
// pool's own connection configuration and admission hooks, for work that must
// never wait behind the holders of pool's connections, such as Jobs lease
// renewal and execution observation (Core 04 REQ-04-145). It connects lazily;
// the caller owns and closes it.
func OpenReservedPool(ctx context.Context, pool *pgxpool.Pool, connections int32) (*pgxpool.Pool, error) {
	if pool == nil || connections < 1 {
		return nil, errors.New("reserved pool requires a postgres pool and a positive size")
	}
	config := pool.Config()
	config.MaxConns = connections
	config.MinConns = 0
	return pgxpool.NewWithConfig(ctx, config)
}

func OpenSQL(ctx context.Context, settings Settings) (*sql.DB, error) {
	if !validSettingsPurpose(settings) {
		return nil, configurationError(ReasonPurposeUnknown)
	}
	driverDSN, tlsConfig, err := connectionInputs(settings.DSN)
	if err != nil {
		return nil, err
	}
	config, err := pgx.ParseConfig(driverDSN)
	if err != nil {
		return nil, configurationError(ReasonSelectedCredentialInvalid)
	}
	config.TLSConfig = tlsConfig
	config.Fallbacks = nil
	db := stdlib.OpenDB(*config, stdlib.OptionAfterConnect(connectionInitializer(settings, config.User)))
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, admittedConnectionError(err)
	}
	return db, nil
}

func EnvKeyForServiceRef(serviceRef string, purpose Purpose) (string, error) {
	normalized := normalizeServiceRef(serviceRef)
	contract, ok := purposeContractFor(purpose)
	if normalized == "" || !ok {
		return "", configurationError(ReasonBindingInvalid)
	}
	return managedServiceDSNPrefix + normalized + "_" + contract.envSegment + managedServiceDSNSuffix, nil
}

type purposeContract struct {
	purpose    Purpose
	file       string
	envSegment string
	role       string
}

func purposeContracts() []purposeContract {
	return []purposeContract{
		{purpose: PurposeRuntime, file: FilesystemRuntimeDSNFile, envSegment: "RUNTIME", role: "cartulary_runtime"},
		{purpose: PurposeMigration, file: FilesystemMigrationDSNFile, envSegment: "MIGRATION", role: "cartulary_schema_owner"},
		{purpose: PurposeRecovery, file: FilesystemRecoveryDSNFile, envSegment: "RECOVERY", role: "cartulary_recovery"},
	}
}

func purposeContractFor(purpose Purpose) (purposeContract, bool) {
	for _, contract := range purposeContracts() {
		if contract.purpose == purpose {
			return contract, true
		}
	}
	return purposeContract{}, false
}

func validSettingsPurpose(settings Settings) bool {
	contract, ok := purposeContractFor(settings.Purpose)
	return ok && settings.ExpectedRole == contract.role
}

func connectionInitializer(settings Settings, expectedSessionUser string) func(context.Context, *pgx.Conn) error {
	return func(ctx context.Context, connection *pgx.Conn) error {
		registerUUIDEncoding(connection.TypeMap())
		contract, ok := purposeContractFor(settings.Purpose)
		if !ok || settings.ExpectedRole != contract.role || expectedSessionUser == "" {
			return configurationError(ReasonEffectiveRoleMismatch)
		}
		var roleSQL string
		switch settings.Purpose {
		case PurposeRuntime:
			roleSQL = "SET ROLE cartulary_runtime"
		case PurposeMigration:
			roleSQL = "SET ROLE cartulary_schema_owner"
		case PurposeRecovery:
			roleSQL = "SET ROLE cartulary_recovery"
		default:
			return configurationError(ReasonEffectiveRoleMismatch)
		}
		if _, err := connection.Exec(ctx, roleSQL); err != nil {
			return configurationError(ReasonEffectiveRoleMismatch)
		}
		facts := admissionFacts{}
		if err := connection.QueryRow(ctx, `
SELECT session_user::text,
       current_user::text,
       current_setting('server_version_num')::integer,
       current_setting('data_checksums')::text,
       COALESCE((SELECT 'lz4' = ANY(enumvals) FROM pg_catalog.pg_settings
                  WHERE name = 'default_toast_compression'), false),
       COALESCE((SELECT datlocprovider = 'b' AND datlocale = 'C.UTF-8' FROM pg_catalog.pg_database
                  WHERE datname = current_database()), false)
`).Scan(&facts.sessionUser, &facts.currentUser, &facts.serverVersionNum, &facts.dataChecksums, &facts.lz4, &facts.codePointCollation); err != nil {
			return configurationError(ReasonAdmissionFailed)
		}
		return validateAdmissionFacts(facts, expectedSessionUser, contract.role)
	}
}

type admissionFacts struct {
	sessionUser        string
	currentUser        string
	serverVersionNum   int
	dataChecksums      string
	lz4                bool
	codePointCollation bool
}

func validateAdmissionFacts(facts admissionFacts, expectedSessionUser string, expectedRole string) error {
	if facts.sessionUser != expectedSessionUser || facts.currentUser != expectedRole {
		return configurationError(ReasonEffectiveRoleMismatch)
	}
	if facts.serverVersionNum != RequiredServerVersionNum {
		return configurationError(ReasonServerVersionMismatch)
	}
	if facts.dataChecksums != "on" {
		return configurationError(ReasonDataChecksumsDisabled)
	}
	// Core 04 REQ-04-153: Network Flow row storage uses lz4 TOAST compression,
	// so a server built without it fails admission rather than migration.
	if !facts.lz4 {
		return configurationError(ReasonLZ4CompressionUnsupported)
	}
	// Text keys, unique indexes and default-collation sorts rely on code-point
	// order. Only the builtin C.UTF-8 locale gives it independently of the
	// server's C library, and a data directory created under a libc locale
	// keeps indexes in that library's order, so any other collation is refused.
	if !facts.codePointCollation {
		return configurationError(ReasonDatabaseCollationMismatch)
	}
	return nil
}

func admittedConnectionError(err error) error {
	var configurationErr *ConfigurationError
	if errors.As(err, &configurationErr) {
		return configurationErr
	}
	return configurationError(ReasonAdmissionFailed)
}

func decodeDSNFile(payload []byte) (string, bool) {
	if len(payload) == 0 || !utf8.Valid(payload) || strings.IndexByte(string(payload), 0) >= 0 {
		return "", false
	}
	if strings.HasSuffix(string(payload), "\r\n") {
		payload = payload[:len(payload)-2]
	} else if strings.HasSuffix(string(payload), "\n") {
		payload = payload[:len(payload)-1]
	}
	if len(payload) == 0 || strings.ContainsAny(string(payload), "\r\n") {
		return "", false
	}
	return string(payload), true
}

func validDSN(dsn string) bool {
	_, err := parseCertificateDSN(dsn)
	return err == nil
}

func retiredEnvKeyForServiceRef(serviceRef string) (string, bool) {
	normalized := normalizeServiceRef(serviceRef)
	if normalized == "" {
		return "", false
	}
	return managedServiceDSNPrefix + normalized + managedServiceDSNSuffix, true
}

func envPresent(env map[string]string, key string) bool {
	if env != nil {
		_, ok := env[key]
		return ok
	}
	_, ok := os.LookupEnv(key)
	return ok
}

func lookupEnv(env map[string]string, key string) (string, bool) {
	if env != nil {
		value, ok := env[key]
		return value, ok
	}
	return os.LookupEnv(key)
}

func normalizeServiceRef(value string) string {
	var builder strings.Builder
	previousUnderscore := false
	for i := 0; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= 'a' && c <= 'z':
			builder.WriteByte(c - ('a' - 'A'))
			previousUnderscore = false
		case c >= 'A' && c <= 'Z' || c >= '0' && c <= '9':
			builder.WriteByte(c)
			previousUnderscore = false
		case !previousUnderscore:
			builder.WriteByte('_')
			previousUnderscore = true
		}
	}

	return strings.Trim(builder.String(), "_")
}
