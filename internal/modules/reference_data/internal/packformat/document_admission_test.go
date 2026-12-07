package packformat

import (
	"bytes"
	"encoding/json"
	"math"
	"strings"
	"testing"

	"github.com/JochiRaider/cartulary/internal/gen/contractreferencepacks"
	"github.com/JochiRaider/cartulary/referencepacks/format/canonicaljson"
	"github.com/JochiRaider/cartulary/referencepacks/format/envelope"
	formatschema "github.com/JochiRaider/cartulary/referencepacks/format/schema"
)

// testDocumentAdmission records the one admission rule, the scalar rules, the
// catalog loader and the bounds that every document decoder shares.
func testDocumentAdmission(t *testing.T) {
	t.Run("rule", testAdmissionRule)
	t.Run("scalars", testDocumentScalars)
	t.Run("catalogs", testCatalogLoader)
	t.Run("bounds", testCatalogBounds)
	t.Run("provenance", testProvenanceVerdicts)
	t.Run("set binding", testSetBindingVerdicts)
}

func testAdmissionRule(t *testing.T) {
	retained := admission{maxBytes: 64}
	exchanged := admission{maxBytes: 64, reserialized: true}
	for _, tc := range []struct {
		name                       string
		data                       string
		object, list, reserialized bool
	}{
		{"canonical object", `{"a":1}`, true, false, true},
		{"canonical list", `[{"a":1}]`, false, true, true},
		{"empty list", `[]`, false, true, true},
		{"trailing newline", "{\"a\":1}\n", false, false, true},
		{"inner whitespace", `{"a": 1}`, false, false, true},
		{"member order", `{"b":1,"a":2}`, false, false, true},
		{"repeated member", `{"a":1,"a":2}`, false, false, false},
		{"data after the value", `{"a":1}{}`, false, false, false},
		{"empty", ``, false, false, false},
		{"scalar", `1`, false, false, false},
		{"list of scalars", `[1]`, false, false, false},
		{"unsafe integer", `{"a":9007199254740992}`, false, false, false},
		{"fraction", `{"a":1.5}`, false, false, false},
		{"exponent", `{"a":1e2}`, false, false, false},
		{"invalid unicode", "{\"a\":\"\xff\"}", false, false, false},
		{"over the bound", `{"a":"` + strings.Repeat("x", 64) + `"}`, false, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := []byte(tc.data)
			_, object := retained.object(data)
			_, list := retained.list(data)
			_, reserializedObject := exchanged.object(data)
			_, reserializedList := exchanged.list(data)
			if object != tc.object || list != tc.list || (reserializedObject || reserializedList) != tc.reserialized {
				t.Fatalf("object=%t list=%t reserialized=%t, want %t %t %t", object, list, reserializedObject || reserializedList, tc.object, tc.list, tc.reserialized)
			}
		})
	}
	if _, ok := (admission{}).object([]byte(`{}`)); ok {
		t.Fatal("a rule without a byte bound admitted a document")
	}
	result, err := EncodeAttemptResult("succeeded", 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	shaped := admission{shape: attemptResultShape, maxBytes: attemptResultMaxBytes}
	if _, ok := shaped.object(result); !ok {
		t.Fatal("a shaped document was rejected")
	}
	if _, ok := shaped.object([]byte(`{"a":1}`)); ok {
		t.Fatal("a document outside its shape was admitted")
	}
	if _, ok := (admission{shape: attemptResultShape, maxBytes: unboundedDocument}).list(append(append([]byte("["), result...), ']')); !ok {
		t.Fatal("a list of shaped documents was rejected")
	}
}

func testDocumentScalars(t *testing.T) {
	for value, want := range map[any]bool{
		"00000000-0000-4000-8000-000000000001":   true,
		"00000000-0000-0000-0000-000000000000":   false,
		"AAAAAAAA-AAAA-4AAA-8AAA-AAAAAAAAAAAA":   false,
		"{00000000-0000-4000-8000-000000000001}": false,
		"00000000000040008000000000000001":       false,
		"":                                       false,
		1:                                        false,
	} {
		if _, ok := documentUUID(value); ok != want {
			t.Fatal("canonical UUID rule", value, ok)
		}
	}
	for _, tc := range []struct {
		value any
		max   int
		want  []byte
	}{
		{"AA==", 1, []byte{0}},
		{"AAEC", 3, []byte{0, 1, 2}},
		{"", 1, nil},       // empty
		{"AB==", 1, nil},   // padding bits set
		{"AA", 1, nil},     // unpadded
		{"AA==\n", 1, nil}, // trailing newline
		{"AAEC", 2, nil},   // over the bound
		{1, 1, nil},        // not a string
	} {
		got, ok := documentBytes(tc.value, tc.max)
		if ok != (tc.want != nil) || !bytes.Equal(got, tc.want) {
			t.Fatal("canonical base64 rule", tc.value, got, ok)
		}
	}
	for _, tc := range []struct {
		list []any
		want bool
	}{
		{[]any{}, true}, {[]any{"a"}, true}, {[]any{"a", "b"}, true},
		{[]any{"b", "a"}, false}, {[]any{"a", "a"}, false}, {[]any{""}, false}, {[]any{1}, false},
	} {
		if strictlyAscending(tc.list) != tc.want {
			t.Fatal("ascending list rule", tc.list)
		}
	}
	if at := documentTime("2026-11-07T00:00:00.5Z"); at.IsZero() || at.Nanosecond() != 500000000 {
		t.Fatal("timestamp member not parsed", at)
	}
	if !documentTime("not a time").IsZero() || !documentTime(nil).IsZero() {
		t.Fatal("an untyped timestamp member did not yield the zero time")
	}
	testFormatLibraryRules(t)
}

// testFormatLibraryRules records the rules that the verifier takes from the
// format library and once copied. The producers call the same functions, so
// a value has one verdict on both sides.
func testFormatLibraryRules(t *testing.T) {
	for text, want := range map[string]bool{
		"0": true, "7": true, "-7": true, "9007199254740991": true, "-9007199254740991": true,
		"9007199254740992": false, "-0": false, "07": false, "7.0": false, "7e0": false, "+7": false, "": false,
	} {
		_, ok := formatschema.Integer(json.Number(text), -formatschema.MaxSafeInteger, formatschema.MaxSafeInteger)
		if ok != want || formatschema.SafeNumbers(map[string]any{"a": []any{json.Number(text)}}) != want {
			t.Fatal("integer rule", text, ok)
		}
	}
	if _, ok := formatschema.Integer(json.Number("5"), 6, 9); ok {
		t.Fatal("an integer under its bound was admitted")
	}
	if _, ok := formatschema.Integer("5", 0, 9); ok {
		t.Fatal("a string was admitted as an integer")
	}
	for value, want := range map[any]bool{
		strings.Repeat("ab", 32): true,
		strings.Repeat("AB", 32): false, // upper case
		strings.Repeat("ab", 31): false, // short
		strings.Repeat("ab", 33): false, // long
		strings.Repeat("zz", 32): false, // not hexadecimal
		32:                       false,
	} {
		if decoded, ok := formatschema.HexBytes(value, 32); ok != want || ok && len(decoded) != 32 {
			t.Fatal("lower-case digest rule", value, ok)
		}
	}
	closed := map[string]any{"a": json.Number("1"), "b": "x"}
	if _, ok := formatschema.Exact(closed, "a", "b"); !ok {
		t.Fatal("an object with exactly its members was rejected")
	}
	for _, names := range [][]string{{"a"}, {"a", "b", "c"}, {"a", "c"}} {
		if _, ok := formatschema.Exact(closed, names...); ok {
			t.Fatal("an object with other members was admitted", names)
		}
	}
	if _, ok := formatschema.Object([]any{}); ok {
		t.Fatal("an array was admitted as an object")
	}
	if !canonicaljson.Equal(closed, json.RawMessage(`{"b":"x","a":1}`)) {
		t.Fatal("member order changed canonical equality")
	}
	if canonicaljson.Equal(closed, map[string]any{"a": "1", "b": "x"}) {
		t.Fatal("a string equalled a number")
	}
	if canonicaljson.Equal(math.Inf(1), math.Inf(1)) {
		t.Fatal("a value with no canonical encoding equalled itself")
	}
	longest := "a" + strings.Repeat("0", 31) + strings.Repeat("."+"a"+strings.Repeat("0", 30), 3)
	for key, want := range map[string]bool{
		"a.b": true, "type_registry.host": true, "a0_b.c1": true, longest: len(longest) == 128,
		"a": false, "A.b": false, "a..b": false, "a.b.": false, "0a.b": false, "a.b.c.d.e.f.g.h.i": false,
		longest + "0": false,
	} {
		if envelope.ValidKey(key) != want {
			t.Fatal("pack key rule", key)
		}
	}
	for version, want := range map[string]bool{
		"1": true, "2026.11.07+build-1": true, strings.Repeat("1", 128): true,
		"": false, ".1": false, "1 2": false, strings.Repeat("1", 129): false,
	} {
		if envelope.ValidVersion(version) != want {
			t.Fatal("pack version rule", version)
		}
	}
	for _, tc := range []struct {
		value string
		max   int
		want  bool
	}{
		{"a", 1, true}, {"a b", 3, true}, {"\u00e9", 1, true},
		{"", 1, false}, {"ab", 1, false}, {" a", 2, false}, {"a ", 2, false},
		{"a\nb", 3, false}, {"a\u0085b", 3, false}, {"a\u2028b", 3, false}, {"a\u2029b", 3, false},
		{"e\u0301", 2, false}, // not in NFC
		{"\xff", 1, false},    // not UTF-8
	} {
		if envelope.SingleLine(tc.value, tc.max) != tc.want {
			t.Fatalf("single-line rule %q", tc.value)
		}
	}
}

func testCatalogLoader(t *testing.T) {
	panics := func(load func()) (panicked bool) {
		defer func() { panicked = recover() != nil }()
		load()
		return false
	}
	var complete limitsDocument
	if panics(func() { loadCatalog("limits.v3.json", "cartulary.reference_pack_limits.v3", &complete) }) || len(complete.Fixed) == 0 {
		t.Fatal("the complete declaration of a catalog was rejected")
	}
	var partial struct {
		SchemaID string         `json:"schema_id"`
		Fixed    map[string]int `json:"fixed"`
	}
	if !panics(func() { loadCatalog("limits.v3.json", "cartulary.reference_pack_limits.v3", &partial) }) {
		t.Fatal("a catalog member that the type does not declare was ignored")
	}
	if !panics(func() { loadCatalog("limits.v3.json", "cartulary.reference_pack_limits.v2", &complete) }) {
		t.Fatal("a catalog was loaded under another schema ID")
	}
}

func testCatalogBounds(t *testing.T) {
	// Each bound is read from the catalog. The table keeps a later literal
	// from standing in for its entry.
	for id, bound := range map[string]int{
		"max_manifest_json_bytes":                 ManifestMaxBytes,
		"max_bundle_json_bytes":                   BundleHintMaxBytes,
		"max_metadata_file_bytes":                 MetadataFileMaxBytes,
		"max_metadata_total_bytes":                MetadataTotalMaxBytes,
		"max_trust_bootstrap_bytes":               TrustBootstrapMaxBytes,
		"max_administrative_request_bytes":        AdministrativeRequestMaxBytes,
		"max_portable_sets":                       PortableSetLimit,
		"max_portable_versions":                   PortableVersionLimit,
		"max_successful_envelope_bytes":           successfulEnvelopeMaxBytes,
		"max_prepared_result_bytes":               preparedMaxBytes,
		"max_portable_reference_bytes":            portableReferencesMaxBytes,
		"max_portable_content_bytes":              portableContentMaxBytes,
		"max_portable_verification_context_bytes": portableContextMaxBytes,
		"max_attempt_result_bytes":                attemptResultMaxBytes,
		"max_validation_summary_bytes":            validationSummaryMaxBytes,
		"max_issues":                              diagnosticRetained,
		"max_set_members":                         setMemberLimit,
		"max_entries":                             entryLimit,
		"max_objects":                             objectLimit,
		"max_relationships":                       relationshipLimit,
	} {
		if declared, ok := limitsCatalog.Fixed[id]; !ok || declared != bound || bound <= 0 {
			t.Errorf("bound %s = %d, catalog %d (declared %t)", id, bound, declared, ok)
		}
	}
	if _, declared := limitsCatalog.Fixed["max_attestation_bytes"]; declared {
		t.Error("the catalog now fixes the attestation bound; read it from there")
	}
	// The operation-input contract states the timeout range a second time,
	// in keywords the shape language does not compile.
	var contract struct {
		Properties struct {
			Timeout struct {
				Minimum, Maximum int64
			} `json:"timeout_seconds"`
		} `json:"properties"`
	}
	for _, artifact := range contractreferencepacks.Artifacts {
		if artifact.Path == "contracts/reference-packs/operation_input.v4.schema.json" {
			if err := json.Unmarshal([]byte(artifact.JSON), &contract); err != nil {
				t.Fatal(err)
			}
		}
	}
	if timeout := contract.Properties.Timeout; VerificationSeconds != (Range{timeout.Minimum, timeout.Maximum}) || timeout.Minimum < 1 {
		t.Errorf("verification range %v, operation-input contract %v", VerificationSeconds, timeout)
	}
	for _, tc := range []struct {
		value int64
		want  bool
	}{{VerificationSeconds.Min - 1, false}, {VerificationSeconds.Min, true}, {VerificationSeconds.Max, true}, {VerificationSeconds.Max + 1, false}} {
		if VerificationSeconds.Admits(tc.value) != tc.want {
			t.Error("verification range admission", tc.value)
		}
	}
	if CompressionRatio.Min != 1 || CompressionRatio.Admits(0) || !CompressionRatio.Admits(CompressionRatio.Max) || CompressionRatio.Admits(CompressionRatio.Max+1) {
		t.Error("compression ratio range", CompressionRatio)
	}
	// The lookup request contract states the page-size range a second time.
	var lookup struct {
		Properties struct {
			Limit struct {
				Minimum, Maximum int64
			} `json:"limit"`
		} `json:"properties"`
	}
	for _, artifact := range contractreferencepacks.Artifacts {
		if artifact.Path == "contracts/reference-packs/lookup_pack_entries_request.v2.schema.json" {
			if err := json.Unmarshal([]byte(artifact.JSON), &lookup); err != nil {
				t.Fatal(err)
			}
		}
	}
	if limit := lookup.Properties.Limit; LookupLimit != (Range{limit.Minimum, limit.Maximum}) || limit.Minimum < 1 {
		t.Errorf("lookup range %v, lookup request contract %v", LookupLimit, limit)
	}
	if declared, _ := limitsCatalog.Defaults["lookup_limit"].(float64); declared != float64(LookupLimitDefault) || !LookupLimit.Admits(int64(LookupLimitDefault)) {
		t.Errorf("lookup default %d, catalog %v, range %v", LookupLimitDefault, declared, LookupLimit)
	}
}

// provenanceFixture returns a set of the mandatory registries and one
// operator-imported advisory pack, with an admitted provenance document.
func provenanceFixture(t *testing.T) (Set, []map[string]any) {
	t.Helper()
	digest := func(character string) string { return strings.Repeat(character, 64) }
	members := []SetMember{{Key: "enrichment.fixture_pack", Version: "1.0.0", ManifestSHA256: digest("a"), PayloadSHA256: digest("b"), Contract: ContractID, ProfileID: "cartulary.reference_pack.dataset.v1", ProfileVersion: "1"}}
	for key, profile := range profiles {
		if profile.Required {
			members = append(members, SetMember{Key: key, Version: "1.0.0", ManifestSHA256: digest("a"), PayloadSHA256: digest("b"), Contract: ContractID, ProfileID: profile.ID, ProfileVersion: profile.Version})
		}
	}
	set, err := BuildSet(members)
	if err != nil {
		t.Fatal(err)
	}
	anchors := []map[string]any{}
	for _, member := range set.Members {
		profile, _ := ProfileForKey(member.Key)
		anchor := map[string]any{
			"pack_set_id": set.ID, "pack_key": member.Key, "pack_version": member.Version,
			"manifest_sha256": member.ManifestSHA256, "payload_sha256": member.PayloadSHA256,
			"pack_contract_version": member.Contract, "content_profile_id": member.ProfileID, "content_profile_version": member.ProfileVersion,
			"authority_class": profile.Authority, "source_profile_id": "fixture.source", "source_profile_sha256": digest("c"),
			"source_identifier": "fixture", "source_version": "1", "source_as_of": nil,
			"source_artifacts":    []any{map[string]any{"source_ref": "fixture", "source_version": "1", "sha256": digest("d")}},
			"license":             map[string]any{"expression": "CC0-1.0", "license_list_version": "3.28.0", "redistribution": "allowed", "notice_paths": []any{}, "license_ref_bindings": []any{}},
			"verification_method": PackagedReleaseMethod, "last_verified_at": "2026-11-07T00:00:00Z", "trust_valid_until": nil, "verified_signer_key_ids": []any{},
		}
		if !profile.Required {
			anchor["authority_class"], anchor["verification_method"] = "advisory_enrichment", TUFBundleMethod
			anchor["trust_valid_until"], anchor["verified_signer_key_ids"] = "2027-01-01T00:00:00Z", []any{digest("1"), digest("2")}
		}
		anchors = append(anchors, anchor)
	}
	return set, anchors
}

func testProvenanceVerdicts(t *testing.T) {
	set, _ := provenanceFixture(t)
	encode := func(value any) []byte {
		t.Helper()
		data, err := canonicaljson.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	advisory := 0
	for i, member := range set.Members {
		if member.Key == "enrichment.fixture_pack" {
			advisory = i
		}
	}
	registry := (advisory + 1) % len(set.Members)
	valid := func() []map[string]any { _, anchors := provenanceFixture(t); return anchors }
	if err := ValidateProvenance(encode(valid()), set); err != nil {
		t.Fatal("valid provenance rejected", err)
	}
	for name, mutate := range map[string]func([]map[string]any) any{
		"an anchor is missing":        func(a []map[string]any) any { return a[:len(a)-1] },
		"anchors out of member order": func(a []map[string]any) any { a[0], a[1] = a[1], a[0]; return a },
		"not a list":                  func(a []map[string]any) any { return a[0] },
		"unknown member":              func(a []map[string]any) any { a[registry]["extra"] = true; return a },
		"another set": func(a []map[string]any) any {
			a[registry]["pack_set_id"] = "rpset_" + strings.Repeat("0", 64)
			return a
		},
		"another digest":                 func(a []map[string]any) any { a[registry]["manifest_sha256"] = strings.Repeat("0", 64); return a },
		"authority escalation":           func(a []map[string]any) any { a[advisory]["authority_class"] = "registry"; return a },
		"verified at with an offset":     func(a []map[string]any) any { a[registry]["last_verified_at"] = "2026-11-07T01:00:00+01:00"; return a },
		"verified at with padded zeros":  func(a []map[string]any) any { a[registry]["last_verified_at"] = "2026-11-07T00:00:00.500Z"; return a },
		"verified at the zero time":      func(a []map[string]any) any { a[registry]["last_verified_at"] = "0001-01-01T00:00:00Z"; return a },
		"source time outside a calendar": func(a []map[string]any) any { a[registry]["source_as_of"] = "2026-02-30T00:00:00Z"; return a },
		"packaged with an expiry":        func(a []map[string]any) any { a[registry]["trust_valid_until"] = "2027-01-01T00:00:00Z"; return a },
		"packaged with a signer": func(a []map[string]any) any {
			a[registry]["verified_signer_key_ids"] = []any{strings.Repeat("1", 64)}
			return a
		},
		"imported without an expiry":    func(a []map[string]any) any { a[advisory]["trust_valid_until"] = nil; return a },
		"imported without a signer":     func(a []map[string]any) any { a[advisory]["verified_signer_key_ids"] = []any{}; return a },
		"expiry with an offset":         func(a []map[string]any) any { a[advisory]["trust_valid_until"] = "2027-01-01T01:00:00+01:00"; return a },
		"expiry not after verification": func(a []map[string]any) any { a[advisory]["trust_valid_until"] = "2026-11-07T00:00:00Z"; return a },
		"signers out of order": func(a []map[string]any) any {
			s := a[advisory]["verified_signer_key_ids"].([]any)
			s[0], s[1] = s[1], s[0]
			return a
		},
		"a repeated signer": func(a []map[string]any) any {
			s := a[advisory]["verified_signer_key_ids"].([]any)
			s[1] = s[0]
			return a
		},
		"a license outside the SPDX rules": func(a []map[string]any) any {
			a[registry]["license"].(map[string]any)["expression"] = "not a license"
			return a
		},
	} {
		t.Run(name, func(t *testing.T) {
			if ValidateProvenance(encode(mutate(valid())), set) == nil {
				t.Fatal("invalid provenance admitted")
			}
		})
	}
	canonical := encode(valid())
	for name, data := range map[string][]byte{
		"trailing newline":     append(bytes.Clone(canonical), '\n'),
		"leading whitespace":   append([]byte(" "), canonical...),
		"data after the value": append(bytes.Clone(canonical), "[]"...),
		"a repeated member":    append([]byte(`[{"pack_key":"repeated",`), canonical[2:]...),
		"empty":                nil,
	} {
		t.Run(name, func(t *testing.T) {
			if ValidateProvenance(data, set) == nil {
				t.Fatal("provenance bytes outside the canonical form admitted")
			}
		})
	}
}

func testSetBindingVerdicts(t *testing.T) {
	digest := strings.Repeat("a", 64)
	envelope := `{"pack_set_id":"rpset_` + digest + `","pack_set_sha256":"` + digest + `","provenance":[]}`
	binding, err := DecodeSetBinding([]byte(envelope))
	if err != nil || binding.ID != "rpset_"+digest || binding.SHA256 != digest || string(binding.Provenance) != "[]" {
		t.Fatal("valid set binding rejected", binding, err)
	}
	// Another owner's JSONB column returns its own serialization: members in
	// its order, a space after each separator.
	reserialized := `{"provenance": [], "pack_set_id": "rpset_` + digest + `", "pack_set_sha256": "` + digest + `"}`
	if binding, err := DecodeSetBinding([]byte(reserialized)); err != nil || string(binding.Provenance) != "[]" {
		t.Fatal("a reserialized set binding was rejected", err)
	}
	for name, data := range map[string]string{
		"a repeated member":                  `{"pack_set_id":"rpset_` + strings.Repeat("0", 64) + `",` + envelope[1:],
		"data after the value":               envelope + ` {}`,
		"an unknown member":                  `{"extra":true,` + envelope[1:],
		"a missing member":                   `{"pack_set_id":"rpset_` + digest + `","pack_set_sha256":"` + digest + `"}`,
		"a member in other case":             strings.Replace(envelope, "pack_set_id", "PACK_SET_ID", 1),
		"an identity of another type":        `{"pack_set_id":1,"pack_set_sha256":"` + digest + `","provenance":[]}`,
		"an identity that is not the digest": strings.Replace(envelope, "rpset_a", "rpset_b", 1),
		"not an object":                      `[]`,
		"empty":                              ``,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := DecodeSetBinding([]byte(data)); err == nil {
				t.Fatal("invalid set binding admitted")
			}
		})
	}
}
