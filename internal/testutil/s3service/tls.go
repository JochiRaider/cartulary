package s3service

import (
	"crypto/x509"
	"errors"
	"os"
	"path/filepath"

	"github.com/JochiRaider/cartulary/internal/testutil/s3contract"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
	"github.com/JochiRaider/cartulary/internal/testutil/tlstest"
	testcontainers "github.com/testcontainers/testcontainers-go"
)

// These name the files of a store's TLS directory on the host. The binding
// publishes the root certificate and the proxy identity by their full paths.
const (
	rootCertificateFile  = "root.pem"
	proxyCertificateFile = "proxy.pem"
	proxyPrivateKeyFile  = "proxy.key"
)

func prepareTLS(req testcontainers.ContainerRequest, inputs map[string]string) (_ testcontainers.ContainerRequest, _ string, retErr error) {
	parent, _, err := suiteservices.ResolveSuiteRuntimeDir(inputs)
	if err != nil {
		return req, "", err
	}
	directory, err := os.MkdirTemp(parent, "object-store-tls-")
	if err != nil {
		return req, "", err
	}
	success := false
	defer func() {
		if !success {
			retErr = errors.Join(retErr, os.RemoveAll(directory))
		}
	}()
	ca, err := tlstest.NewAuthority()
	if err != nil {
		return req, "", err
	}
	if _, err = tlstest.WriteFile(directory, rootCertificateFile, ca.CertificatePEM); err != nil {
		return req, "", err
	}
	identity, err := ca.Issue("object-store", []string{"localhost", "127.0.0.1", "::1", "object-store", "host.docker.internal", "gateway.docker.internal"}, x509.ExtKeyUsageServerAuth)
	if err != nil {
		return req, "", err
	}
	// The server command names where the server reads its identity; the files
	// are mounted there.
	for _, file := range []struct {
		name, containerPath string
		data                []byte
	}{
		{"server.pem", s3contract.ServerCertificatePath(), identity.CertificatePEM},
		{"server.key", s3contract.ServerKeyPath(), identity.PrivateKeyPEM},
	} {
		path, err := tlstest.WriteFile(directory, file.name, file.data)
		if err != nil {
			return req, "", err
		}
		req.Files = append(req.Files, testcontainers.ContainerFile{HostFilePath: path, ContainerFilePath: file.containerPath, FileMode: 0o600})
	}
	// A separate key serves the existing CORS proxy; the CA signing key stays
	// in memory and only the SeaweedFS identity enters the container.
	proxy, err := ca.Issue("object-store-cors-proxy", []string{"127.0.0.1", "localhost"}, x509.ExtKeyUsageServerAuth)
	if err != nil {
		return req, "", err
	}
	if _, err := tlstest.WriteFile(directory, proxyCertificateFile, proxy.CertificatePEM); err != nil {
		return req, "", err
	}
	if _, err := tlstest.WriteFile(directory, proxyPrivateKeyFile, proxy.PrivateKeyPEM); err != nil {
		return req, "", err
	}
	// The image entrypoint drops to its seaweed account. Give only that
	// account access to the private identity before retaining the normal entrypoint.
	req.Entrypoint = []string{"/bin/sh", "-ec", "chown seaweed:seaweed " + s3contract.ServerCertificatePath() + " " + s3contract.ServerKeyPath() + "; exec /entrypoint.sh \"$@\"", "--"}
	success = true
	return req, directory, nil
}

// rootCertificatePath is the certificate of the authority that issued the
// store's identity. A store without a TLS directory has none.
func (s *Store) rootCertificatePath() string {
	if s.tlsDirectory == "" {
		return ""
	}
	return filepath.Join(s.tlsDirectory, rootCertificateFile)
}

// ProxyTLSFiles returns owned fixture identities only; attached harnesses do
// not allocate or infer private key material.
func (s *Store) ProxyTLSFiles() (certificate, privateKey string) {
	if s.tlsDirectory == "" {
		return "", ""
	}
	return filepath.Join(s.tlsDirectory, proxyCertificateFile), filepath.Join(s.tlsDirectory, proxyPrivateKeyFile)
}
