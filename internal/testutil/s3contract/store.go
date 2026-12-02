// Package s3contract declares what a client of the test object store can
// observe: the image a store runs, the command that starts it and the files
// that command names, the one identity the store admits, the port it serves
// and the browser origins it admits by default. The code that starts a store
// takes these values from here. The client package states none of them, but
// what it observes follows from all of them, so it imports this package and
// every package that uses the client depends on these values with it.
//
// Nothing is stored under these values, so there is no digest over them: a
// store is created from them and discarded with its suite. The package imports
// the standard library only, so naming a value links neither an S3 client nor
// a container runtime.
package s3contract

import (
	"maps"
	"strconv"
	"strings"
)

// image is the SeaweedFS image a store is created from.
const image = "docker.io/chrislusf/seaweedfs:4.48@sha256:4e61d15fd35994cb1e43e1e553dff106794841fd9a99ade2fc8c8bfce4d7872d"

// Image is the image a store is created from.
func Image() string { return image }

// listenPort is the port the store's S3 listener serves inside its container.
const listenPort = 8333

// containerPort names the listener as a container publishes it.
var containerPort = strconv.Itoa(listenPort) + "/tcp"

// ListenPort is the port the S3 listener serves inside the container.
func ListenPort() int { return listenPort }

// Port names the S3 listener's port and protocol, as a container request
// exposes it and a port mapping is asked for.
func Port() string { return containerPort }

// A store admits one identity. It is disposable, like the store: the secret
// protects nothing that outlives a suite.
const (
	accessKey = "cartulary-local"
	secretKey = "cartulary-disposable-local-secret-32"
)

// AccessKey is the access key of the one identity a store admits.
func AccessKey() string { return accessKey }

// SecretKey is the secret key of the one identity a store admits.
func SecretKey() string { return secretKey }

// serverEnvironment gives the server its one identity.
var serverEnvironment = map[string]string{
	"AWS_ACCESS_KEY_ID":     accessKey,
	"AWS_SECRET_ACCESS_KEY": secretKey,
}

// ServerEnvironment is the environment a store's container starts with.
func ServerEnvironment() map[string]string { return maps.Clone(serverEnvironment) }

// noBrowserOrigin is a reserved (RFC 2606) origin that no browser serves.
// Browsers never reach the object store: uploads use the application's
// same-origin /api/v1/object-uploads capability. Keeping the flag explicit
// denies every real origin instead of falling back to a permissive default.
const noBrowserOrigin = "https://browser-cors-disabled.invalid"

// NoBrowserOrigin is the origin a store admits when its owner names none: one
// that no browser serves, so the store admits no browser at all.
func NoBrowserOrigin() string { return noBrowserOrigin }

// The server reads its certificate and key from these paths inside the
// container. The code that starts a store mounts the identity there.
const (
	serverCertificatePath = "/etc/cartulary-s3-tls/server.pem"
	serverKeyPath         = "/etc/cartulary-s3-tls/server.key"
)

// ServerCertificatePath is where the server reads its certificate.
func ServerCertificatePath() string { return serverCertificatePath }

// ServerKeyPath is where the server reads its private key.
func ServerKeyPath() string { return serverKeyPath }

// allowedOriginsPlaceholder stands in the declared server command for the
// browser origins each store is started with.
const allowedOriginsPlaceholder = "{allowed_origins}"

// serverCommand starts one process that is master, volume server, filer and
// S3 gateway. The disposable store has one master, bootstrapped explicitly.
// With port.https=0 and a key pair, SeaweedFS serves TLS on the main S3
// listener; a separate positive HTTPS port would leave plaintext open.
var serverCommand = []string{
	"server",
	"-master.peers=none",
	"-dir=/data",
	"-s3",
	"-s3.port=" + strconv.Itoa(listenPort),
	"-s3.allowedOrigins=" + allowedOriginsPlaceholder,
	"-s3.port.iceberg=0",
	"-webdav=false",
	"-s3.port.https=0",
	"-s3.cert.file=" + serverCertificatePath,
	"-s3.key.file=" + serverKeyPath,
}

// ServerCommand is the command that starts a store admitting allowedOrigins,
// a comma-separated list of browser origins.
func ServerCommand(allowedOrigins string) []string {
	arguments := make([]string, len(serverCommand))
	for index, argument := range serverCommand {
		arguments[index] = strings.ReplaceAll(argument, allowedOriginsPlaceholder, allowedOrigins)
	}
	return arguments
}
