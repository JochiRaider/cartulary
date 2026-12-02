package s3service

import (
	"strconv"

	"github.com/JochiRaider/cartulary/internal/testutil/s3contract"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

// These binding names have no other Go writer. rootCertificateEnv is the
// variable Go's certificate verifier reads its authorities from, so a process
// that receives the binding trusts the store with no code of its own. The
// proxy names lend the browser proxy an identity the same authority issued.
const (
	rootCertificateEnv  = "SSL_CERT_FILE"
	proxyCertificateEnv = "CARTULARY_S3TEST_PROXY_CERTIFICATE_PATH"
	proxyPrivateKeyEnv  = "CARTULARY_S3TEST_PROXY_PRIVATE_KEY_PATH"
)

// Binding is what a suite publishes for its object store: the connection that
// reaches the store, the probe namespace an attaching client admits itself
// against, and the TLS identity lent to the browser proxy. Its two methods are
// the only Go writers of the object-store binding names. The zero value is the
// binding of a suite without an object store.
type Binding struct {
	Endpoint             string
	AccessKey            string
	SecretKey            string
	Secure               bool
	RootCertificatePath  string
	ProxyCertificatePath string
	ProxyPrivateKeyPath  string
	ProbeBucket          string
}

// Binding returns what a suite publishes for this store. probeBucket is the
// namespace the suite bootstrapped through the store's client; a store that is
// not published yet has none.
func (s *Store) Binding(probeBucket string) Binding {
	proxyCertificate, proxyPrivateKey := s.ProxyTLSFiles()
	return Binding{
		Endpoint:             s.endpoint,
		AccessKey:            s3contract.AccessKey(),
		SecretKey:            s3contract.SecretKey(),
		Secure:               true,
		RootCertificatePath:  s.rootCertificatePath(),
		ProxyCertificatePath: proxyCertificate,
		ProxyPrivateKeyPath:  proxyPrivateKey,
		ProbeBucket:          probeBucket,
	}
}

// Environment is the binding as a suite lays it over a child's environment.
// The endpoint, the credentials, the TLS flag and the proxy identity are
// always named, so a suite without an object store clears what its
// environment inherited. The certificate authority and the probe namespace
// are named only when the binding has them.
func (b Binding) Environment() map[string]string {
	environment := b.Connection()
	environment[proxyCertificateEnv] = b.ProxyCertificatePath
	environment[proxyPrivateKeyEnv] = b.ProxyPrivateKeyPath
	if b.ProbeBucket != "" {
		environment[suiteservices.S3ProbeBucketEnv] = b.ProbeBucket
	}
	return environment
}

// Connection is the part of the binding that reaches the store: its endpoint,
// credentials, TLS flag and certificate authority. Recovery cleans a bucket
// through it without attaching, and the store's owner opens its own client
// with it.
func (b Binding) Connection() map[string]string {
	connection := map[string]string{
		suiteservices.S3EndpointEnv:  b.Endpoint,
		suiteservices.S3AccessKeyEnv: b.AccessKey,
		suiteservices.S3SecretKeyEnv: b.SecretKey,
		suiteservices.S3SecureEnv:    strconv.FormatBool(b.Secure),
	}
	if b.RootCertificatePath != "" {
		connection[rootCertificateEnv] = b.RootCertificatePath
	}
	return connection
}

// ownerConnection is the binding the store's owner opens its own client with.
// It names an empty probe namespace, so a namespace the owner's environment
// inherited from another suite never becomes this client's: its readiness
// probe creates and removes a namespace of its own.
func (s *Store) ownerConnection() map[string]string {
	connection := s.Binding("").Connection()
	connection[suiteservices.S3ProbeBucketEnv] = ""
	return connection
}
