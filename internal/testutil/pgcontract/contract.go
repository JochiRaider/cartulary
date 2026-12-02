// Package pgcontract declares what a client of the test PostgreSQL service can
// observe: the image, the cluster's configuration, its logins and certificate
// layout, and every statement that provisions a cluster, a database or a
// template. The client package and the code that starts clusters take these
// values and steps from here, and the provisioning digest covers every one of
// them, so a seed or a binding made by one build is never used by a build
// whose values differ. It imports the standard library only, so naming a
// value links neither a database driver nor a container runtime.
package pgcontract

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"slices"
	"strings"
)

// entry is one declared value: a fact a client can observe, under the name
// the provisioning digest frames it by.
type entry struct{ name, text string }

// declared holds every entry in the order package initialization made it.
var declared []entry

// declare is the only constructor of a client-visible value, so the
// provisioning digest covers each one without a list to keep in step. A
// structured value is declared in a canonical text form and read back through
// a typed accessor. Names are unique: a repeated one would hide a value.
func declare(name, text string) entry {
	if name == "" || slices.ContainsFunc(declared, func(existing entry) bool { return existing.name == name }) {
		panic("pgcontract: entry name " + name + " is empty or declared twice")
	}
	value := entry{name: name, text: text}
	declared = append(declared, value)
	return value
}

// lines reads a value declared as one item per line.
func (e entry) lines() []string { return strings.Split(e.text, "\n") }

// assignments reads a value declared as one KEY=VALUE per line.
func (e entry) assignments() map[string]string {
	values := map[string]string{}
	for _, line := range e.lines() {
		key, value, _ := strings.Cut(line, "=")
		values[key] = value
	}
	return values
}

// ProvisioningDigest identifies everything this build declares. A seed image
// and a suite binding carry it, and a client refuses one made under another.
// It is independent of repository paths and never reads documentation.
func ProvisioningDigest() string { return digest(declared) }

// digest is SHA-256 over the entries sorted by name, with each name and text
// preceded by its length, so the order of declaration does not enter it and
// no two sets of entries share a framing.
func digest(entries []entry) string {
	sorted := slices.Clone(entries)
	slices.SortFunc(sorted, func(a, b entry) int { return strings.Compare(a.name, b.name) })
	hash := sha256.New()
	var length [8]byte
	for _, value := range sorted {
		for _, field := range []string{value.name, value.text} {
			binary.BigEndian.PutUint64(length[:], uint64(len(field)))
			hash.Write(length[:])
			hash.Write([]byte(field))
		}
	}
	return hex.EncodeToString(hash.Sum(nil))
}

// TemplateDigest identifies a migrated template: the migration schema a
// caller hashed, provisioned as this build declares. The schema digest is the
// caller's because computing it links the migration engine.
func TemplateDigest(schemaDigest string) string {
	return templateDigest(schemaDigest, ProvisioningDigest())
}

func templateDigest(schemaDigest, provisioningDigest string) string {
	sum := sha256.Sum256([]byte(schemaDigest + "\x00" + provisioningDigest))
	return hex.EncodeToString(sum[:])
}

// GenerationMemoryDataBytes is the memory-backed data capacity of a broker
// generation whose allocation names none, such as a persistent session's. The
// topology's PostgreSQL resident claim covers it (TH-HARNESS-REQ-804).
const GenerationMemoryDataBytes = 4 << 30

// GenerationServerBytes is the server memory a broker generation's resident
// claim reserves beyond its memory-backed data.
const GenerationServerBytes = 256 << 20

// GenerationDataBytes is the memory-backed data capacity that a generation
// resident claim of memoryMB affords: the claim less the server budget, so a
// generation can never use more memory than admission charged for it.
func GenerationDataBytes(memoryMB int64) int64 {
	return max(0, memoryMB<<20-GenerationServerBytes)
}
