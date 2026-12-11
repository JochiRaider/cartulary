package pgcontract

import (
	"fmt"
	"strings"
)

// A cluster is one PostgreSQL server: the image it runs, how initdb creates
// it, the command that starts it, the files that command reads, and the
// logins a client presents certificates for.

// The image is the Debian build, whose C library is glibc. PostgreSQL frees
// its per-row memory after every row; musl's allocator returns each freed
// block to the kernel, so on the Alpine build a wide COPY maps and faults
// fresh pages for every row.
var image = declare("image", "docker.io/library/postgres:18.6@sha256:e3d24f6906d0760bf4da0dae872415391ededefad23fd471c47dc53b0ddf3c42")

// Image is the PostgreSQL image a cluster is created from.
func Image() string { return image.text }

var (
	adminLogin    = declare("admin_login", "cartulary")
	adminDatabase = declare("admin_database", "postgres")

	runtimeLogin   = declare("runtime_login", "cartulary_runtime_login")
	runtimeRole    = declare("runtime_role", "cartulary_runtime")
	migrationLogin = declare("migration_login", "cartulary_migration_login")
	migrationRole  = declare("migration_role", "cartulary_schema_owner")
	recoveryLogin  = declare("recovery_login", "cartulary_recovery_login")
	recoveryRole   = declare("recovery_role", "cartulary_recovery")
)

// AdminLogin is the superuser that owns a cluster's catalog.
func AdminLogin() string { return adminLogin.text }

// AdminDatabase is the maintenance database the administrator connects to.
func AdminDatabase() string { return adminDatabase.text }

// PurposeLogin is a login and the one role it may assume. Cluster
// prerequisites create both, with fixed, non-inheriting membership.
type PurposeLogin struct{ Login, Role string }

// RuntimeLogin is what the application connects as.
func RuntimeLogin() PurposeLogin { return PurposeLogin{runtimeLogin.text, runtimeRole.text} }

// MigrationLogin is what the migration engine connects as.
func MigrationLogin() PurposeLogin { return PurposeLogin{migrationLogin.text, migrationRole.text} }

// RecoveryLogin is what recovery connects as.
func RecoveryLogin() PurposeLogin { return PurposeLogin{recoveryLogin.text, recoveryRole.text} }

// Logins names every login a cluster issues a client certificate for: the
// administrator, then each purpose login.
func Logins() []string {
	return []string{adminLogin.text, runtimeLogin.text, migrationLogin.text, recoveryLogin.text}
}

// The database collation is PostgreSQL's own C.UTF-8: text orders by code
// point whatever C library the image carries, and the catalog records which
// provider ordered it. A libc locale of the same name orders by bytes under
// musl and linguistically under glibc.
var initdbArguments = declare("initdb_arguments", "--data-checksums --auth-host=reject --locale-provider=builtin --locale=C.UTF-8")

// The image's entrypoint reads this environment when it creates a cluster.
// The password exists only until the init script clears it.
var initdbEnvironment = declare("initdb_environment", strings.Join([]string{
	"POSTGRES_DB=" + adminDatabase.text,
	"POSTGRES_USER=" + adminLogin.text,
	"POSTGRES_PASSWORD=cartulary",
	"POSTGRES_INITDB_ARGS=" + initdbArguments.text,
}, "\n"))

// InitdbEnvironment is the environment of a cluster that runs initdb. A
// cluster started from a seed has its data directory already and takes none.
func InitdbEnvironment() map[string]string { return initdbEnvironment.assignments() }

var (
	initScript     = declare("init_script", "ALTER ROLE cartulary PASSWORD NULL;\n")
	initScriptPath = declare("init_script_path", "/docker-entrypoint-initdb.d/10-disable-password.sql")
)

// InitScript is the one-time script a cluster that runs initdb executes: it
// leaves the administrator with certificate authentication only.
func InitScript() string { return initScript.text }

// InitScriptPath is where the image's entrypoint finds InitScript.
func InitScriptPath() string { return initScriptPath.text }

var (
	tlsRoot = declare("tls_root", "/etc/cartulary-postgres-tls")

	rootCertificateFile   = declare("root_certificate_file", "root.pem")
	serverCertificateFile = declare("server_certificate_file", "server.pem")
	serverKeyFile         = declare("server_key_file", "server.key")
	hbaFile               = declare("hba_file", "pg_hba.conf")

	clientCertificateFile        = declare("client_certificate_file", "%s.pem")
	clientKeyFile                = declare("client_key_file", "%s.key")
	renewedClientCertificateFile = declare("renewed_client_certificate_file", "%s.renewed.pem")
	renewedClientKeyFile         = declare("renewed_client_key_file", "%s.renewed.key")

	hba = declare("hba", "local all all trust\nhostssl all all 0.0.0.0/0 cert\nhostssl all all ::/0 cert\nhostnossl all all 0.0.0.0/0 reject\nhostnossl all all ::/0 reject\n")
)

// TLSRoot is the server's directory for the files its command names: the
// root certificate, its own certificate and key, and the HBA file.
func TLSRoot() string { return tlsRoot.text }

// RootCertificateFile names the certificate authority's certificate, in the
// server's TLS root and in the directory a client's binding points at.
func RootCertificateFile() string { return rootCertificateFile.text }

// ServerCertificateFile names the server's certificate in its TLS root.
func ServerCertificateFile() string { return serverCertificateFile.text }

// ServerKeyFile names the server's private key in its TLS root.
func ServerKeyFile() string { return serverKeyFile.text }

// HBAFile names the host-based authentication file in the server's TLS root.
func HBAFile() string { return hbaFile.text }

// HBA is the host-based authentication policy: TLS clients present
// certificates, plain TCP is rejected, and only the local socket is trusted.
func HBA() string { return hba.text }

// ClientCertificateFile names a login's certificate, beside the root
// certificate in the directory a client's binding points at.
func ClientCertificateFile(login string) string {
	return fmt.Sprintf(clientCertificateFile.text, login)
}

// ClientKeyFile names a login's private key beside its certificate.
func ClientKeyFile(login string) string { return fmt.Sprintf(clientKeyFile.text, login) }

// RenewedClientCertificateFile names a login's second, independently keyed
// certificate, which lets a client renew without the authority's private key.
func RenewedClientCertificateFile(login string) string {
	return fmt.Sprintf(renewedClientCertificateFile.text, login)
}

// RenewedClientKeyFile names the private key of a login's second certificate.
func RenewedClientKeyFile(login string) string {
	return fmt.Sprintf(renewedClientKeyFile.text, login)
}

// clusterNamePlaceholder stands in the declared server command for the
// identity each generation is started with.
const clusterNamePlaceholder = "{cluster_name}"

// The server command is the cluster configuration. WAL_LOG clones log every
// template block as a full-page image; lz4 compresses those images (about 60%
// less WAL per clone) without changing which pages are logged, when WAL is
// flushed or how recovery replays it (TH-HARNESS-REQ-804). fsync, full-page
// writes and synchronous commit keep their defaults. The cluster name is a
// server setting, not data-directory state, so every generation copied from
// one seed remains distinguishable.
var serverCommand = declare("server_command", strings.Join([]string{
	"postgres",
	"-c", "ssl=on",
	"-c", "ssl_min_protocol_version=TLSv1.3",
	"-c", "ssl_max_protocol_version=TLSv1.3",
	"-c", "ssl_ecdh_curve=prime256v1",
	"-c", "ssl_ca_file=" + tlsRoot.text + "/" + rootCertificateFile.text,
	"-c", "ssl_cert_file=" + tlsRoot.text + "/" + serverCertificateFile.text,
	"-c", "ssl_key_file=" + tlsRoot.text + "/" + serverKeyFile.text,
	"-c", "hba_file=" + tlsRoot.text + "/" + hbaFile.text,
	"-c", "wal_compression=lz4",
	"-c", "cluster_name=" + clusterNamePlaceholder,
}, "\n"))

// ServerCommand is the command that starts a cluster reporting clusterName
// as its identity.
func ServerCommand(clusterName string) []string {
	arguments := serverCommand.lines()
	for index, argument := range arguments {
		arguments[index] = strings.ReplaceAll(argument, clusterNamePlaceholder, clusterName)
	}
	return arguments
}

// A seed is a data directory that the full provisioning and migration chain
// produced once; each generation starts from a private copy of it and adopts
// the template it holds. The format names that procedure: change it when the
// procedure changes, so every seed built the old way stops matching.
var (
	_                 = declare("seed_format", "cartulary.postgres_seed.v1")
	seedVolumeRoot    = declare("seed_volume_root", "/pgseed")
	seedDataDirectory = declare("seed_data_directory", seedVolumeRoot.text+"/data")
	seedTemplateName  = declare("seed_template_name", "ct_seed_template")
)

// SeedVolumeRoot is the directory a generation mounts its private copy of
// the seed over. It sits outside every volume the image declares, so a seed
// builder's data directory can be committed with its container.
func SeedVolumeRoot() string { return seedVolumeRoot.text }

// SeedDataDirectory is the data directory a seed holds.
func SeedDataDirectory() string { return seedDataDirectory.text }

// SeedTemplateName names the migrated, unsealed template a seed holds.
func SeedTemplateName() string { return seedTemplateName.text }

// A generation that is discarded with its run keeps its data in memory: it
// copies the seed's data directory into a memory-backed filesystem when it
// starts (TH-HARNESS-REQ-804). Durability settings are the same on either
// medium; what a client can see of the difference is this directory.
var memoryDataDirectory = declare("memory_data_directory", "/pgmem/data")

// MemoryDataDirectory is the data directory of a generation that keeps its
// data in memory. The filesystem that holds it is mounted over its parent.
func MemoryDataDirectory() string { return memoryDataDirectory.text }
