package s3service

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/JochiRaider/cartulary/internal/testutil/s3contract"
	"github.com/JochiRaider/cartulary/internal/testutil/s3test"
	"github.com/JochiRaider/cartulary/internal/testutil/suiteservices"
)

// A store publishes its own facts: the endpoint its container mapped, the
// declared identity, verified TLS, and the files of its TLS directory. The
// binding names them for a suite's children and, in part, for recovery.
func TestBindingNamesTheStoreForChildrenAndRecovery(t *testing.T) {
	directory := t.TempDir()
	store := &Store{endpoint: "127.0.0.1:49153", tlsDirectory: directory}
	root := filepath.Join(directory, "root.pem")
	proxyCertificate, proxyPrivateKey := store.ProxyTLSFiles()
	if proxyCertificate != filepath.Join(directory, "proxy.pem") || proxyPrivateKey != filepath.Join(directory, "proxy.key") {
		t.Fatalf("proxy identity = %q, %q", proxyCertificate, proxyPrivateKey)
	}

	binding := store.Binding("ct-suite-probe")
	if want := (Binding{
		Endpoint: "127.0.0.1:49153", AccessKey: s3contract.AccessKey(), SecretKey: s3contract.SecretKey(), Secure: true,
		RootCertificatePath: root, ProxyCertificatePath: proxyCertificate, ProxyPrivateKeyPath: proxyPrivateKey, ProbeBucket: "ct-suite-probe",
	}); binding != want {
		t.Fatalf("binding = %#v, want %#v", binding, want)
	}
	connection := map[string]string{
		suiteservices.S3EndpointEnv:  "127.0.0.1:49153",
		suiteservices.S3AccessKeyEnv: s3contract.AccessKey(),
		suiteservices.S3SecretKeyEnv: s3contract.SecretKey(),
		suiteservices.S3SecureEnv:    "true",
		"SSL_CERT_FILE":              root,
	}
	if got := binding.Connection(); !reflect.DeepEqual(got, connection) {
		t.Fatalf("connection = %#v, want %#v", got, connection)
	}
	environment := map[string]string{
		suiteservices.S3EndpointEnv:               "127.0.0.1:49153",
		suiteservices.S3AccessKeyEnv:              s3contract.AccessKey(),
		suiteservices.S3SecretKeyEnv:              s3contract.SecretKey(),
		suiteservices.S3SecureEnv:                 "true",
		"SSL_CERT_FILE":                           root,
		"CARTULARY_S3TEST_PROXY_CERTIFICATE_PATH": proxyCertificate,
		"CARTULARY_S3TEST_PROXY_PRIVATE_KEY_PATH": proxyPrivateKey,
		suiteservices.S3ProbeBucketEnv:            "ct-suite-probe",
	}
	if got := binding.Environment(); !reflect.DeepEqual(got, environment) {
		t.Fatalf("environment = %#v, want %#v", got, environment)
	}

	// A suite without an object store names the endpoint, the credentials,
	// the TLS flag and the proxy identity with no value, which clears what
	// its environment inherited. It names no authority and no namespace.
	none := map[string]string{
		suiteservices.S3EndpointEnv:               "",
		suiteservices.S3AccessKeyEnv:              "",
		suiteservices.S3SecretKeyEnv:              "",
		suiteservices.S3SecureEnv:                 "false",
		"CARTULARY_S3TEST_PROXY_CERTIFICATE_PATH": "",
		"CARTULARY_S3TEST_PROXY_PRIVATE_KEY_PATH": "",
	}
	if got := (Binding{}).Environment(); !reflect.DeepEqual(got, none) {
		t.Fatalf("environment without a store = %#v, want %#v", got, none)
	}

	// A store that failed before its container published an endpoint still
	// names its identity and authority, so its owner can settle it.
	if partial := (&Store{tlsDirectory: directory}).Binding(""); partial.Endpoint != "" || partial.AccessKey == "" || !partial.Secure || partial.RootCertificatePath != root || partial.ProbeBucket != "" {
		t.Fatalf("binding before an endpoint = %#v", partial)
	}

	// The owner opens its own client with the connection and no namespace,
	// whatever namespace its environment inherited.
	t.Setenv(suiteservices.S3ProbeBucketEnv, "ct-inherited-probe")
	owner := store.ownerConnection()
	if value, named := owner[suiteservices.S3ProbeBucketEnv]; !named || value != "" {
		t.Fatalf("the owner's connection names the probe namespace %q (named=%t), want it named empty", value, named)
	}
	client, err := s3test.Open(owner)
	if err != nil {
		t.Fatal(err)
	}
	if client.Endpoint != "127.0.0.1:49153" || client.AccessKey != s3contract.AccessKey() || client.SecretKey != s3contract.SecretKey() || !client.Secure || client.RootCertificatePath() != root {
		t.Fatalf("the owner's client is not bound to its store: %#v", client)
	}
}
