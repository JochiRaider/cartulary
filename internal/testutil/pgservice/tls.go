package pgservice

import (
	"crypto/x509"
	"errors"
	"net"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"

	testcontainers "github.com/testcontainers/testcontainers-go"

	"github.com/JochiRaider/cartulary/internal/testutil/pgcontract"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/tlstest"
)

// preparePostgresTLS issues fresh per-generation credentials and sets the
// command that starts the server under identity. Only a cluster that runs
// initdb receives the one-time init script.
func preparePostgresTLS(req testcontainers.ContainerRequest, identity string, initScript bool) (_ testcontainers.ContainerRequest, _ string, retErr error) {
	parent, _, err := suiteservices.ResolveSuiteRuntimeDir(nil)
	if err != nil {
		return req, "", err
	}
	directory, err := os.MkdirTemp(parent, "postgres-tls-")
	if err != nil {
		return req, "", err
	}
	ok := false
	defer func() {
		if !ok {
			retErr = errors.Join(retErr, os.RemoveAll(directory))
		}
	}()
	ca, err := tlstest.NewAuthority()
	if err != nil {
		return req, "", err
	}
	root, err := tlstest.WriteFile(directory, pgcontract.RootCertificateFile(), ca.CertificatePEM)
	if err != nil {
		return req, "", err
	}
	req.Files = append(req.Files, testcontainers.ContainerFile{HostFilePath: root, ContainerFilePath: path.Join(pgcontract.TLSRoot(), pgcontract.RootCertificateFile()), FileMode: 0o644})
	server, err := ca.Issue("postgres", []string{"localhost", "127.0.0.1", "::1", "postgres", "host.docker.internal", "gateway.docker.internal"}, x509.ExtKeyUsageServerAuth)
	if err != nil {
		return req, "", err
	}
	for _, item := range []struct {
		name string
		data []byte
		mode int64
	}{
		{pgcontract.ServerCertificateFile(), server.CertificatePEM, 0o644}, {pgcontract.ServerKeyFile(), server.PrivateKeyPEM, 0o600},
		{pgcontract.HBAFile(), []byte(pgcontract.HBA()), 0o644},
	} {
		hostPath, err := tlstest.WriteFile(directory, item.name, item.data)
		if err != nil {
			return req, "", err
		}
		req.Files = append(req.Files, testcontainers.ContainerFile{HostFilePath: hostPath, ContainerFilePath: path.Join(pgcontract.TLSRoot(), item.name), FileMode: item.mode})
	}
	for _, login := range pgcontract.Logins() {
		// A second independently keyed identity allows actual renewal tests
		// without exporting or retaining the fixture CA's private key.
		for _, files := range []struct{ certificate, key string }{
			{pgcontract.ClientCertificateFile(login), pgcontract.ClientKeyFile(login)},
			{pgcontract.RenewedClientCertificateFile(login), pgcontract.RenewedClientKeyFile(login)},
		} {
			issued, err := ca.Issue(login, nil, x509.ExtKeyUsageClientAuth)
			if err != nil {
				return req, "", err
			}
			if _, err = tlstest.WriteFile(directory, files.certificate, issued.CertificatePEM); err != nil {
				return req, "", err
			}
			if _, err = tlstest.WriteFile(directory, files.key, issued.PrivateKeyPEM); err != nil {
				return req, "", err
			}
		}
	}
	if initScript {
		initPath, err := tlstest.WriteFile(directory, "disable-admin-password.sql", []byte(pgcontract.InitScript()))
		if err != nil {
			return req, "", err
		}
		req.Files = append(req.Files, testcontainers.ContainerFile{HostFilePath: initPath, ContainerFilePath: pgcontract.InitScriptPath(), FileMode: 0o644})
	}
	steps := []string{"chown postgres:postgres " + path.Join(pgcontract.TLSRoot(), pgcontract.ServerKeyFile())}
	if req.Env["PGDATA"] == pgcontract.MemoryDataDirectory() {
		// Docker does not fill a tmpfs mount from the image, so a memory-backed
		// generation copies the seed in before PostgreSQL starts.
		steps = append(steps, "cp -a "+pgcontract.SeedDataDirectory()+" "+pgcontract.MemoryDataDirectory())
	}
	req.Entrypoint = []string{"/bin/sh", "-ec", strings.Join(steps, "; ") + "; exec /usr/local/bin/docker-entrypoint.sh \"$@\"", "--"}
	req.Cmd = pgcontract.ServerCommand(identity)
	ok = true
	return req, directory, nil
}

func certificateDSN(host, port, database, login, directory string) string {
	u := url.URL{Scheme: "postgres", User: url.User(login), Host: net.JoinHostPort(host, port), Path: "/" + database}
	u.RawQuery = url.Values{
		"sslmode": {"verify-full"}, "require_auth": {"none"},
		"sslrootcert": {filepath.Join(directory, pgcontract.RootCertificateFile())},
		"sslcert":     {filepath.Join(directory, pgcontract.ClientCertificateFile(login))},
		"sslkey":      {filepath.Join(directory, pgcontract.ClientKeyFile(login))},
	}.Encode()
	return u.String()
}

// CleanupFiles names only the certificate material needed by AdminDSN after
// ordinary consumers stop. Runtime, migration, renewal and server keys are not
// recovery authority and must not survive detail purging for this purpose.
func (h *Cluster) CleanupFiles() []string {
	if h.tlsDirectory == "" {
		return []string{}
	}
	return []string{
		filepath.Join(h.tlsDirectory, pgcontract.RootCertificateFile()),
		filepath.Join(h.tlsDirectory, pgcontract.ClientCertificateFile(h.User)),
		filepath.Join(h.tlsDirectory, pgcontract.ClientKeyFile(h.User)),
	}
}
