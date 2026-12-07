package packformat

import (
	"fmt"
	"net/netip"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
	"golang.org/x/text/unicode/norm"
)

var registryToken = regexp.MustCompile(`^[a-z][a-z0-9_]{0,63}$`)
var stableToken = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,191}$`)
var cveToken = regexp.MustCompile(`^CVE-[0-9]{4}-[0-9]{4,}$`)
var serviceToken = regexp.MustCompile(`^[a-z][a-z0-9_.-]{0,127}$`)

// profileRules holds every content rule of one standardized profile that is
// not a dataset. The table is keyed by pack key and checked against the
// compiled profile catalog at package initialization, so adding a profile is
// one entry plus its rule functions, and a missing entry cannot pass silently.
type profileRules struct {
	// entryID admits an entry identifier named by an administrative request.
	entryID func(string) bool
	// aliases is nil when the profile's rows declare no aliases.
	aliases *aliasRule
	// entry checks one entry row and adds its lookup keys. Profiles whose
	// payload is objects and relationships have no entry rows.
	entry func(*entryRow)
	// registry checks one type-registry entry against the runtime algorithms,
	// and complete checks the registry as a whole. Both are nil outside the
	// type-registry kind.
	registry func(id string, m map[string]any, builtin bool, c *semanticChecks)
	complete func(ids map[string]bool, builtin bool, c *semanticChecks)
	// lookups admits a text query for each supported lookup kind and returns
	// its index value. inputs does the same for kinds whose query is an object.
	lookups map[string]lookupRule
	inputs  map[string]func(any) (string, bool)
}

type aliasRule struct {
	// trimQuery drops surrounding indicator whitespace from a lookup query
	// before the alias is admitted.
	trimQuery bool
	// lowerASCII requires aliases that are already lowercase ASCII.
	lowerASCII bool
	// key normalizes an alias to its lookup key.
	key func(string) string
}

type lookupRule func(string) (string, bool)

// The keys of the three Base registries. A source owner names its registry
// by one of them, and the content rules below are keyed by them.
const (
	HostRegistryKey      = "type_registry.host"
	EvidenceRegistryKey  = "type_registry.evidence"
	IndicatorRegistryKey = "type_registry.indicator"
)

var contentRules = checkedContentRules(map[string]profileRules{
	HostRegistryKey:     baseRegistryRules(),
	EvidenceRegistryKey: baseRegistryRules(),
	IndicatorRegistryKey: {
		entryID:  registryToken.MatchString,
		aliases:  &aliasRule{trimQuery: true, key: func(v string) string { return asciiLower(norm.NFC.String(trimIndicatorInput(v))) }},
		entry:    registryEntry,
		registry: indicatorRegistryEntry,
		complete: indicatorRegistryComplete,
		lookups:  map[string]lookupRule{"entry_id": matching(registryToken)},
	},
	"framework.d3fend": {
		entryID: stableToken.MatchString,
		aliases: lowercaseAliases,
		lookups: map[string]lookupRule{"object_id": matching(stableToken), "external_id": func(v string) (string, bool) { return v, true }},
	},
	"enrichment.tor": {
		entryID: canonicalPrefix,
		entry:   torEntry,
		lookups: map[string]lookupRule{"network": func(v string) (string, bool) { return v, canonicalPrefix(v) }, "ip_literal": ipLiteralLookup},
	},
	"enrichment.cisa_kev": {
		entryID: func(id string) bool { return len(id) <= 192 && cveToken.MatchString(id) },
		entry:   cisaKEVEntry,
		lookups: map[string]lookupRule{"cve_id": func(v string) (string, bool) {
			upper := asciiUpper(v)
			return upper, cveToken.MatchString(upper) && len(v) <= 192
		}},
	},
	"enrichment.ms_portals": {
		entryID: serviceToken.MatchString,
		aliases: lowercaseAliases,
		entry:   msPortalsEntry,
		lookups: map[string]lookupRule{"url_host": normalizeLookupHost, "service_id": matching(serviceToken)},
	},
	"enrichment.lolbas":  livingOffTheLandRules(),
	"enrichment.lolesxi": livingOffTheLandRules(),
	"enrichment.loldrivers": {
		entryID: stableToken.MatchString,
		aliases: lowercaseAliases,
		entry:   lolDriversEntry,
		lookups: map[string]lookupRule{"filename": lowered(basename), "driver_id": matching(stableToken)},
		inputs:  map[string]func(any) (string, bool){"hash": driverHashLookup},
	},
	"enrichment.hijacklibs": {
		entryID: stableToken.MatchString,
		entry:   hijackLibsEntry,
		lookups: map[string]lookupRule{"library_name": lowered(basename), "candidate_path": func(v string) (string, bool) { return windowsPathLookup(v), envelope.SingleLine(v, 1024) }},
	},
	"enrichment.windows_sids": {
		entryID: validSID,
		aliases: lowercaseAliases,
		entry:   windowsSIDEntry,
		lookups: map[string]lookupRule{"sid": func(v string) (string, bool) { return v, validSID(v) }, "name": lowered(commonLine)},
	},
})

var lowercaseAliases = &aliasRule{key: asciiLower}

func baseRegistryRules() profileRules {
	return profileRules{
		entryID:  registryToken.MatchString,
		aliases:  &aliasRule{lowerASCII: true, key: unchanged},
		entry:    registryEntry,
		registry: baseRegistryEntry,
		complete: baseRegistryComplete,
		lookups:  map[string]lookupRule{"entry_id": matching(registryToken)},
	}
}

func livingOffTheLandRules() profileRules {
	return profileRules{
		entryID: stableToken.MatchString,
		aliases: lowercaseAliases,
		entry:   livingOffTheLandEntry,
		lookups: map[string]lookupRule{"name": lowered(commonLine), "entry_id": matching(stableToken)},
	}
}

// checkedContentRules binds the rule table to the profile catalog: every
// standardized profile that is not a dataset has rules of its own payload
// shape, and no rules exist for any other key.
func checkedContentRules(rules map[string]profileRules) map[string]profileRules {
	for key, rule := range rules {
		p, ok := profiles[key]
		registry := p.Kind == "type_registry"
		if !ok || p.Shape == genericShape || rule.entryID == nil || (rule.entry != nil) != (payloadShapes[p.Shape].item == "entry") || (rule.registry != nil) != registry || (rule.complete != nil) != registry || len(rule.lookups) == 0 {
			panic("reference pack profile rules do not match the profile catalog: " + key)
		}
	}
	for key, p := range profiles {
		if _, ok := rules[key]; ok != (p.Shape != genericShape) {
			panic("reference pack profile catalog lacks content rules: " + key)
		}
	}
	return rules
}

// IsTypeRegistry reports whether key names a type-registry profile. It is the
// one registry-applicability rule.
func IsTypeRegistry(key string) bool { return profiles[key].Kind == "type_registry" }

func matching(pattern *regexp.Regexp) lookupRule {
	return func(v string) (string, bool) { return v, pattern.MatchString(v) }
}
func lowered(valid func(string) bool) lookupRule {
	return func(v string) (string, bool) { return asciiLower(v), valid(v) }
}
func canonicalPrefix(value string) bool {
	prefix, err := netip.ParsePrefix(value)
	return err == nil && prefix == prefix.Masked() && prefix.String() == value
}

var driverHashBytes = map[string]int{"md5": 16, "sha1": 20, "sha256": 32}

func ValidateEntryIdentity(key, id string) error {
	if p, ok := ProfileForKey(key); ok && p.Shape == genericShape {
		if len(id) <= genericModel.maxEntryID && envelope.SingleLine(id, genericModel.maxEntryID) {
			return nil
		}
		return fail("invalid_pack_request")
	}
	if rules, ok := contentRules[key]; ok && rules.entryID(id) {
		return nil
	}
	return fail("invalid_pack_request")
}

// Registry compatibility is intentionally later than ordinary row semantics.
// Algorithms and vocabulary are accepted only after all content has passed its
// structural and semantic checks.
func validateRegistryEntry(profile string, m map[string]any, builtin bool, c *semanticChecks) error {
	if check := contentRules[profile].registry; check != nil {
		check(m["entry_id"].(string), m, builtin, c)
	}
	return c.finish("type_registry_incompatible")
}

func baseRegistryEntry(id string, m map[string]any, builtin bool, c *semanticChecks) {
	if builtin && id == "unknown" {
		c.require(!m["deprecated"].(bool), ".deprecated")
		c.require(m["replacement_entry_id"] == nil, ".replacement_entry_id")
	}
}

func baseRegistryComplete(ids map[string]bool, builtin bool, c *semanticChecks) {
	if builtin {
		id := "unknown"
		c.id = &id
		c.require(ids[id], "")
	}
}

var indicatorSTIXMappings = map[string][2]string{"ipv4_addr": {"ipv4-addr", "value"}, "ipv6_addr": {"ipv6-addr", "value"}, "domain_name": {"domain-name", "value"}, "url": {"url", "value"}, "sha256": {"file", "hashes.'SHA-256'"}, "email_addr": {"email-addr", "value"}, "registry_key": {"windows-registry-key", "key"}, "process_name": {"process", "name"}}

func indicatorRegistryEntry(id string, m map[string]any, _ bool, c *semanticChecks) {
	text := func(name string) string { return m[name].(string) }
	p, ok := indicatorPolicies[id]
	c.require(ok, ".entry_id")
	c.require(!m["deprecated"].(bool), ".deprecated")
	c.require(m["replacement_entry_id"] == nil, ".replacement_entry_id")
	if !ok {
		return
	}
	c.require(slices.Equal(stringValues(m["allowed_value_kinds"]), p.Kinds), ".allowed_value_kinds")
	c.require(text("normalization_algorithm_id") == p.Normalize, ".normalization_algorithm_id")
	c.require(text("validation_algorithm_id") == p.Validate, ".validation_algorithm_id")
	c.require(text("defang_algorithm_id") == p.Defang, ".defang_algorithm_id")
	c.require(text("dedupe_algorithm_id") == p.Dedupe, ".dedupe_algorithm_id")
	if id == "text" {
		c.require(m["stix_mapping"] == nil, ".stix_mapping")
	} else if actual, ok := formatschema.Object(m["stix_mapping"]); ok {
		c.require(actual["stix_object_type"] == indicatorSTIXMappings[id][0], ".stix_mapping.stix_object_type")
		c.require(actual["pattern_property"] == indicatorSTIXMappings[id][1], ".stix_mapping.pattern_property")
	} else {
		c.require(false, ".stix_mapping")
	}
}

func indicatorRegistryComplete(ids map[string]bool, _ bool, c *semanticChecks) {
	c.require(len(ids) == 9, "")
	for id := range indicatorPolicies {
		c.id = &id
		c.require(ids[id], "")
	}
}

// entryRow is one schema-admitted entry row under semantic checks. Rule
// functions record failures in c and add the row's lookup keys.
type entryRow struct {
	id   string
	m    map[string]any
	c    *semanticChecks
	keys []LookupKey
}

func (e *entryRow) add(kind, value, order string) {
	e.keys = append(e.keys, LookupKey{kind, value, order})
}
func (e *entryRow) text(name string) string { return e.m[name].(string) }
func (e *entryRow) line(name string, max int) {
	e.c.require(envelope.SingleLine(e.text(name), max), "."+name)
}
func (e *entryRow) nullable(name string, max int, multi bool) {
	e.c.require(nullableText(e.m[name], max, multi), "."+name)
}
func (e *entryRow) array(name string, normalize func(string) string, valid func(string) bool) {
	e.c.ordered(e.m[name], "."+name, normalize, valid)
}
func stringValues(value any) []string {
	result := []string{}
	for _, v := range value.([]any) {
		result = append(result, v.(string))
	}
	return result
}

func validateProfileEntry(profile string, m map[string]any, c *semanticChecks) ([]LookupKey, error) {
	check := contentRules[profile].entry
	if check == nil {
		return nil, fail("contract_incompatible")
	}
	e := &entryRow{id: m["entry_id"].(string), m: m, c: c, keys: []LookupKey{}}
	check(e)
	if err := c.finish("content_semantic_invalid"); err != nil {
		return nil, err
	}
	// Distinct source values can produce the same lookup key for one entry.
	slices.SortFunc(e.keys, func(a, b LookupKey) int {
		if c := strings.Compare(a.Kind, b.Kind); c != 0 {
			return c
		}
		if c := strings.Compare(a.Value, b.Value); c != 0 {
			return c
		}
		return strings.Compare(a.Order, b.Order)
	})
	return slices.Compact(e.keys), nil
}

func registryEntry(e *entryRow) { e.add("entry_id", e.id, e.id) }

func torEntry(e *entryRow) {
	c, id := e.c, e.id
	p, err := netip.ParsePrefix(e.text("network"))
	c.require(err == nil && p.Masked() == p && p.String() == e.text("network"), ".network")
	c.require(e.text("network") == id, ".entry_id")
	if err == nil {
		family := "ipv6"
		if p.Addr().Is4() {
			family = "ipv4"
		}
		c.require(e.text("address_family") == family, ".address_family")
		_, code := normalizeIndicator(family, p.Addr().String())
		c.require(code == "", ".network")
		e.add("network", id, id)
		e.add("ip_literal", id, fmt.Sprintf("%03d\x00%s", 128-p.Bits(), id))
	}
	first, ok := dateValue(e.m["first_observed_at"])
	last, ok2 := dateValue(e.m["last_observed_at"])
	c.require(ok, ".first_observed_at")
	c.require(ok2 && (!ok || first == "" || last == "" || first <= last), ".last_observed_at")
}

func cisaKEVEntry(e *entryRow) {
	c, id := e.c, e.id
	c.require(id == e.text("cve_id"), ".entry_id")
	e.line("vendor_project", 256)
	e.line("product", 256)
	e.line("vulnerability_name", 512)
	c.require(multiline(e.text("short_description")), ".short_description")
	c.require(multiline(e.text("required_action")), ".required_action")
	e.nullable("notes", 8192, true)
	added, ok := dateValue(e.m["date_added"])
	due, ok2 := dateValue(e.m["due_date"])
	c.require(ok, ".date_added")
	c.require(ok2 && (!ok || due >= added), ".due_date")
	e.add("cve_id", id, id)
}

func msPortalsEntry(e *entryRow) {
	id := e.id
	e.c.require(id == e.text("service_id"), ".entry_id")
	e.array("portal_urls", unchanged, httpsReference)
	e.array("audiences", unchanged, commonLine)
	e.array("clouds", unchanged, commonLine)
	e.add("service_id", id, id)
	for _, v := range stringValues(e.m["portal_urls"]) {
		if u, err := url.Parse(v); err == nil {
			e.add("url_host", u.Hostname(), id)
		}
	}
}

func livingOffTheLandEntry(e *entryRow) {
	id := e.id
	e.line("name", 256)
	e.array("platforms", asciiLower, commonLine)
	e.array("categories", asciiLower, commonLine)
	e.c.usage(e.m["usage_examples"], ".usage_examples")
	e.array("references", unchanged, httpsReference)
	e.add("entry_id", id, id)
	e.add("name", asciiLower(e.text("name")), id)
}

func lolDriversEntry(e *entryRow) {
	c, id := e.c, e.id
	c.require(id == e.text("driver_id"), ".entry_id")
	e.array("filenames", asciiLower, basename)
	e.array("signer_names", asciiLower, commonLine)
	e.array("categories", asciiLower, commonLine)
	e.array("references", unchanged, httpsReference)
	previous := ""
	for i, value := range e.m["hashes"].([]any) {
		hash := value.(map[string]any)
		algorithm, digest := hash["algorithm"].(string), hash["value"].(string)
		_, ok := formatschema.HexBytes(digest, driverHashBytes[algorithm])
		rank := map[string]string{"md5": "0", "sha1": "1", "sha256": "2"}[algorithm]
		order := rank + digest
		c.require(ok && order > previous, ".hashes["+strconv.Itoa(i)+"]")
		previous = order
		e.add("hash", algorithm+"\x00"+digest, id)
	}
	e.add("driver_id", id, id)
	for _, v := range stringValues(e.m["filenames"]) {
		e.add("filename", asciiLower(v), id)
	}
}

func hijackLibsEntry(e *entryRow) {
	c, id := e.c, e.id
	c.require(basename(e.text("library_name")), ".library_name")
	e.array("candidate_paths", windowsPathLookup, func(v string) bool { return envelope.SingleLine(v, 1024) })
	e.array("categories", asciiLower, commonLine)
	c.usage(e.m["usage_examples"], ".usage_examples")
	e.array("references", unchanged, httpsReference)
	e.add("library_name", asciiLower(e.text("library_name")), id)
	for _, v := range stringValues(e.m["candidate_paths"]) {
		e.add("candidate_path", windowsPathLookup(v), id)
	}
}

func windowsSIDEntry(e *entryRow) {
	c, id := e.c, e.id
	c.require(validSID(e.text("sid")), ".sid")
	c.require(id == e.text("sid"), ".entry_id")
	e.line("name", 256)
	e.add("sid", id, id)
	e.add("name", asciiLower(e.text("name")), id)
}

func basename(value string) bool {
	return isASCII(value) && envelope.SingleLine(value, 260) && !strings.ContainsAny(value, `/\`)
}

// LookupInput returns a canonical index query without echoing malformed input.
// It does not choose a pack set or consult current deployment activation.
type LookupInput struct {
	Kind, Value    string
	NetworkAddress *netip.Addr
}

func NormalizeLookup(profile, kind string, input any) (LookupInput, error) {
	bad := func() (LookupInput, error) { return LookupInput{}, fail("invalid_pack_request") }
	unsupported := func() (LookupInput, error) { return LookupInput{}, fail("lookup_kind_unsupported") }
	rules, ok := contentRules[profile]
	if !ok {
		return unsupported()
	}
	if query, ok := rules.inputs[kind]; ok {
		value, ok := query(input)
		if !ok {
			return bad()
		}
		return LookupInput{Kind: kind, Value: value}, nil
	}
	value, ok := input.(string)
	if !ok || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 8192 || value == "" {
		return bad()
	}
	result := LookupInput{Kind: kind, Value: value}
	if kind == "alias" {
		alias := rules.aliases
		if alias == nil {
			return unsupported()
		}
		if alias.trimQuery {
			value = trimIndicatorInput(value)
		}
		value = norm.NFC.String(value)
		if !envelope.SingleLine(value, 256) || (alias.lowerASCII && (!isASCII(value) || value != asciiLower(value))) {
			return bad()
		}
		result.Value = alias.key(value)
		return result, nil
	}
	if kind == "candidate_path" {
		value = norm.NFC.String(trimIndicatorInput(value))
	}
	if !envelope.SingleLine(value, 8192) {
		return bad()
	}
	lookup, ok := rules.lookups[kind]
	if !ok {
		return unsupported()
	}
	if result.Value, ok = lookup(value); !ok {
		return bad()
	}
	if kind == "ip_literal" {
		// Network containment queries carry the parsed address beside the
		// canonical literal.
		address, _ := netip.ParseAddr(result.Value)
		result.NetworkAddress = &address
	}
	return result, nil
}

func ipLiteralLookup(value string) (string, bool) {
	family := "ipv4"
	if strings.Contains(value, ":") {
		family = "ipv6"
	}
	v, code := normalizeIndicator(family, value)
	return v, code == ""
}

func driverHashLookup(input any) (string, bool) {
	m, ok := formatschema.Exact(input, "algorithm", "value")
	if !ok {
		return "", false
	}
	algorithm, ok := m["algorithm"].(string)
	value, ok2 := m["value"].(string)
	size := driverHashBytes[algorithm]
	if !ok || !ok2 || size == 0 {
		return "", false
	}
	value = asciiLower(value)
	if _, ok := formatschema.HexBytes(value, size); !ok {
		return "", false
	}
	return algorithm + "\x00" + value, true
}

func normalizeLookupHost(value string) (string, bool) {
	if strings.Contains(value, ":") {
		v, code := normalizeIndicator("ipv6", value)
		return v, code == ""
	}
	result, ok := normalizeURL("https://" + value + "/")
	if !ok {
		return "", false
	}
	u, err := url.Parse(result)
	if err != nil {
		return "", false
	}
	return u.Hostname(), u.Port() == "" && u.Path == "/" && u.RawQuery == "" && u.Fragment == ""
}
