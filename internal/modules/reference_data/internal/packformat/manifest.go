package packformat

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	"golang.org/x/text/unicode/norm"
)

const ContractID = "cartulary.reference_pack_contract.v3"

// SafeManifestIdentity attributes a candidate without trusting its content or
// materializing producer defaults. Every other field remains unverified.
func SafeManifestIdentity(data []byte) (string, string) { return envelope.SafeManifestIdentity(data) }

type Profile struct {
	Key          string            `json:"pack_key"`
	Kind         string            `json:"pack_kind"`
	ID           string            `json:"content_profile_id"`
	Version      string            `json:"content_profile_version"`
	Shape        string            `json:"payload_shape"`
	Authority    string            `json:"authority_class"`
	Required     bool              `json:"required_base"`
	Schemas      map[string]string `json:"schemas"`
	MaxLineBytes int               `json:"max_line_bytes"`
}
type Manifest = envelope.Manifest
type SourceArtifact = envelope.SourceArtifact
type Dependency = envelope.Dependency
type Conflict = envelope.Conflict
type File = envelope.File
type License = envelope.License
type LicenseBinding = envelope.LicenseBinding

var profiles = loadProfiles()

// keyPattern, versionPattern and singleLine repeat rules that the format
// library keeps private. Reference Data needs them for profile lookup, set
// members, content fields and diagnostic safety; manifest admission itself
// runs in the library.
var keyPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,31}(\.[a-z][a-z0-9_]{0,31}){1,7}$`)
var versionPattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._+-]{0,127}$`)

func loadProfiles() map[string]Profile {
	var catalog struct {
		Profiles []Profile `json:"profiles"`
	}
	if err := json.Unmarshal(projection("profiles.v3.json"), &catalog); err != nil {
		panic("invalid reference pack profile projection")
	}
	result := map[string]Profile{}
	for _, profile := range catalog.Profiles {
		result[profile.Key] = profile
	}
	return result
}

// ProfileForKey reserves every standardized key and the registry namespace.
// Unregistered advisory keys share the generic model; content cannot invent
// registry authority or substitute a different profile for a reserved key.
func ProfileForKey(key string) (Profile, bool) {
	if p, ok := profiles[key]; ok {
		return p, true
	}
	if len(key) > 128 || !keyPattern.MatchString(key) || strings.HasPrefix(key, "type_registry.") {
		return Profile{}, false
	}
	return Profile{Key: key, ID: "cartulary.reference_pack.dataset.v1", Version: "1", Shape: "dataset", Schemas: map[string]string{"descriptor": "profiles/dataset.descriptor.v1.schema.json", "object": "profiles/dataset.object.v1.schema.json", "relationship": "profiles/dataset.relationship.v1.schema.json"}, MaxLineBytes: 4194304}, true
}

// ManifestAuthority resolves policy from an admitted manifest, not the name of
// an unregistered key. A content model alone cannot supply source meaning.
func ManifestAuthority(m Manifest) (string, error) {
	if err := validateManifestContract(m); err != nil {
		return "", err
	}
	if p, standard := profiles[m.Key]; standard {
		return p.Authority, nil
	}
	switch m.Kind {
	case "framework":
		return "framework_reference", nil
	case "enrichment":
		return "advisory_enrichment", nil
	default:
		return "", fail("contract_incompatible")
	}
}

// RequiredKeys returns the sorted keys of the Base profiles that every set
// must contain, derived from the compiled profile catalog.
func RequiredKeys() []string {
	keys := []string{}
	for key, p := range profiles {
		if p.Required {
			keys = append(keys, key)
		}
	}
	slices.Sort(keys)
	return keys
}

func Profiles() []Profile {
	result := make([]Profile, 0, len(profiles))
	for _, p := range profiles {
		result = append(result, p)
	}
	slices.SortFunc(result, func(a, b Profile) int { return strings.Compare(a.Key, b.Key) })
	return result
}
func DecodeHint(data []byte) (string, error) {
	repository, err := envelope.DecodeHint(data)
	return repository, formatError(err)
}
func singleLine(value string, max int) bool {
	if value == "" || !utf8.ValidString(value) || !norm.NFC.IsNormalString(value) || strings.TrimSpace(value) != value || utf8.RuneCountInString(value) > max {
		return false
	}
	for _, r := range value {
		if r < 32 || (r >= 127 && r <= 159) || r == 0x2028 || r == 0x2029 {
			return false
		}
	}
	return true
}
func DecodeManifest(data []byte, operator bool) (Manifest, error) {
	m, err := DecodeManifestSchema(data, operator)
	if err != nil {
		return m, err
	}
	for _, check := range []func(Manifest) error{validateManifestContract, validateManifestLicense, ValidateRuntimeCompatibility, validateManifestDependencies, validateManifestConflicts} {
		if err := check(m); err != nil {
			return m, err
		}
	}
	return m, nil
}

// DecodeManifestSchema admits syntax and the closed manifest shape only.
// Cross-phase checks are separate so the live verifier cannot let a later
// compatibility, license or dependency failure hide an earlier content check.
func DecodeManifestSchema(data []byte, operator bool) (Manifest, error) {
	manifest, err := envelope.DecodeManifestSchema(data, operator)
	return manifest, formatError(err)
}

func validateManifestContract(m Manifest) error {
	c := &semanticChecks{}
	manifestCompatibility(m, false, c)
	return c.finish("contract_incompatible")
}

func validateManifestLicense(m Manifest) error {
	return formatError(envelope.ValidateManifestLicense(m))
}

func ValidateRuntimeCompatibility(m Manifest) error {
	c := &semanticChecks{}
	manifestCompatibility(m, true, c)
	return c.finish("contract_incompatible")
}

func validateManifestDependencies(m Manifest) error {
	if profiles[m.Key].Required && (len(m.Dependencies) != 0 || len(m.Conflicts) != 0) {
		return fail("dependency_unsatisfied")
	}
	return nil
}

func validateManifestConflicts(m Manifest) error {
	for _, conflict := range m.Conflicts {
		if target, ok := profiles[conflict.Key]; ok && target.Required {
			return fail("pack_conflict")
		}
	}
	return nil
}

func PayloadDigest(files []File) (string, error) {
	value, err := envelope.PayloadDigest(files)
	return value, formatError(err)
}
func ValidateNotice(data []byte) error { return formatError(envelope.ValidateNotice(data)) }
