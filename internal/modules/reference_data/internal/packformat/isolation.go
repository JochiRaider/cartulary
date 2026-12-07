package packformat

// A required registry is isolated. Its manifest declares no dependency and no
// conflict, and no manifest declares a conflict with it. A set can therefore
// always fall back to its Base registries, whatever else it holds.
//
// The two predicates below are the one statement of that rule. Manifest
// admission, the dependency checks and the resolution of an effective set
// apply them, each with its own verdict.

// IsRequiredRegistry reports whether key names a Base registry, which every
// set must contain.
func IsRequiredRegistry(key string) bool { return profiles[key].Required }

// BreaksRegistryIsolation reports whether m, the manifest retained for key,
// is a required registry's manifest that declares a dependency or a conflict.
func BreaksRegistryIsolation(key string, m Manifest) bool {
	return IsRequiredRegistry(key) && (len(m.Dependencies) != 0 || len(m.Conflicts) != 0)
}

// TargetsRequiredRegistry reports whether c is a conflict with a required
// registry.
func TargetsRequiredRegistry(c Conflict) bool { return IsRequiredRegistry(c.Key) }
