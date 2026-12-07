package packformat

import (
	"slices"
	"strings"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
)

const ContractID = envelope.ContractID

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

var profiles = checkedProfiles(loadProfiles())

func loadProfiles() map[string]Profile {
	var catalog struct {
		SchemaID string    `json:"schema_id"`
		Profiles []Profile `json:"profiles"`
	}
	loadCatalog("profiles.v3.json", "cartulary.reference_pack_profile_registry.v3", &catalog)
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
	if !envelope.ValidKey(key) || strings.HasPrefix(key, "type_registry.") {
		return Profile{}, false
	}
	p := genericModel.profile
	p.Key = key
	return p, true
}

// ManifestAuthority resolves policy from an admitted manifest, not the name of
// an unregistered key. A content model alone cannot supply source meaning.
func ManifestAuthority(m Manifest) (string, error) {
	if err := validateProfileContract(m); err != nil {
		return "", err
	}
	if p, standard := profiles[m.Key]; standard {
		return p.Authority, nil
	}
	if authority, admitted := genericModel.authority[m.Kind]; admitted {
		return authority, nil
	}
	return "", fail("contract_incompatible")
}

// RequiredKeys returns the sorted keys of the Base profiles that every set
// must contain, derived from the compiled profile catalog.
func RequiredKeys() []string {
	keys := []string{}
	for key := range profiles {
		if IsRequiredRegistry(key) {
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
	return envelope.DecodeHint(data)
}
func validateProfileContract(m Manifest) error {
	if err := envelope.ValidateManifestContract(m); err != nil {
		return err
	}
	c := &semanticChecks{}
	profileContract(m, c)
	return c.finish("contract_incompatible")
}

func ValidateRuntimeCompatibility(m Manifest) error {
	c := &semanticChecks{}
	runtimeCompatibility(m, c)
	return c.finish("contract_incompatible")
}

func validateManifestDependencies(m Manifest) error {
	if BreaksRegistryIsolation(m.Key, m) {
		return fail("dependency_unsatisfied")
	}
	return nil
}

func validateManifestConflicts(m Manifest) error {
	for _, conflict := range m.Conflicts {
		if TargetsRequiredRegistry(conflict) {
			return fail("pack_conflict")
		}
	}
	return nil
}

func PayloadDigest(files []File) (string, error) {
	return envelope.PayloadDigest(files)
}
func ValidateNotice(data []byte) error { return envelope.ValidateNotice(data) }
