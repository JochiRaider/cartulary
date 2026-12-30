package hostidentity

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mutationadmission"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestCreateRequestAdmissionAndHashCompatibility(t *testing.T) {
	left, apiErr := DecodeCreateRequest(HostSurface(), testMembers(`{
		"client_txn_id":"txn-host",
		"host.display_name":" Gateway ",
		"host.hostname":"gateway"
	}`))
	if apiErr != nil {
		t.Fatalf("decode Host create: %#v", apiErr)
	}
	right, apiErr := DecodeCreateRequest(HostSurface(), testMembers(`{
		"host.hostname":"gateway",
		"host.display_name":"Gateway",
		"client_txn_id":"txn-host"
	}`))
	if apiErr != nil {
		t.Fatalf("decode reordered Host create: %#v", apiErr)
	}
	leftHash := CreateRequestHash(HostSurface(), left)
	if !bytes.Equal(leftHash, CreateRequestHash(HostSurface(), right)) {
		t.Fatal("member order changed Entity create replay hash")
	}
	want, err := hex.DecodeString("a2152bd8e7195652b82d4667706f01db5dd24c81be4f82963d4ff06621aea9ce")
	if err != nil {
		t.Fatalf("decode expected create hash: %v", err)
	}
	if !bytes.Equal(leftHash, want) {
		t.Fatalf("create hash = %x, want %x", leftHash, want)
	}

	t.Run("create-only identifiers remain admitted on Host and Identity create", func(t *testing.T) {
		host, apiErr := DecodeCreateRequest(HostSurface(), testMembers(`{
			"client_txn_id":"txn-host-create-only",
			"host.aad_device_id":"AAD-DEVICE-CREATE",
			"host.fqdn":"host.example.test"
		}`))
		if apiErr != nil || host.Values["host.aad_device_id"] != "AAD-DEVICE-CREATE" || host.Values["host.fqdn"] != "host.example.test" {
			t.Fatalf("Host create-only admission mismatch: request=%#v error=%#v", host, apiErr)
		}
		identity, apiErr := DecodeCreateRequest(IdentitySurface(), testMembers(`{
			"client_txn_id":"txn-identity-create-only",
			"identity.aad_object_id":"AAD-OBJECT-CREATE",
			"identity.sid":"S-1-5-21-100"
		}`))
		if apiErr != nil || identity.Values["identity.aad_object_id"] != "AAD-OBJECT-CREATE" || identity.Values["identity.sid"] != "S-1-5-21-100" {
			t.Fatalf("Identity create-only admission mismatch: request=%#v error=%#v", identity, apiErr)
		}
	})

	t.Run("clearable fields treat normalized-empty text as null on create", func(t *testing.T) {
		for _, tc := range clearableEntityFieldCases {
			var clearable, notClearable []string
			for _, descriptor := range entityFields.descriptors(tc.viewSchemaID) {
				if descriptor.patch != entityFieldPatchDirect {
					continue
				}
				if descriptor.clearable() {
					clearable = append(clearable, descriptor.fieldKey)
				} else {
					notClearable = append(notClearable, descriptor.fieldKey)
				}
			}
			if !slices.Equal(clearable, tc.clearable) || !slices.Equal(notClearable, append([]string{tc.display}, tc.notClearable...)) {
				t.Fatalf("%s direct field clearability changed: clearable=%#v not_clearable=%#v", tc.viewSchemaID, clearable, notClearable)
			}

			body := func(fieldKey string, value any) []byte {
				payload := map[string]any{"client_txn_id": "txn-clearable-create", tc.display: "Named"}
				payload[fieldKey] = value
				data, err := json.Marshal(payload)
				if err != nil {
					t.Fatalf("marshal create body: %v", err)
				}
				return data
			}
			named, failure := DecodeCreateRequest(testSurface(tc.viewSchemaID), testMembers(body(tc.display, "Named")))
			if failure != nil {
				t.Fatalf("decode %s create: %#v", tc.viewSchemaID, failure)
			}
			omittedHash := CreateRequestHash(testSurface(tc.viewSchemaID), named)
			for _, fieldKey := range tc.clearable {
				for _, value := range []any{nil, "", " \u2003\u00a0"} {
					request, failure := DecodeCreateRequest(testSurface(tc.viewSchemaID), testMembers(body(fieldKey, value)))
					if _, present := request.Values[fieldKey]; failure != nil || present {
						t.Fatalf("%s=%#v must leave the field unset on create: request=%#v failure=%#v", fieldKey, value, request, failure)
					}
					if !bytes.Equal(CreateRequestHash(testSurface(tc.viewSchemaID), request), omittedHash) {
						t.Fatalf("%s=%#v must hash like an omitted field", fieldKey, value)
					}
				}
			}
			for _, rejected := range tc.rejectedValues() {
				_, failure := DecodeCreateRequest(testSurface(tc.viewSchemaID), testMembers(body(rejected.fieldKey, rejected.value)))
				if failure == nil {
					t.Fatalf("%s=%q must stay invalid on create", rejected.fieldKey, truncatedForLog(rejected.value))
				}
				if field, _ := failure.Field(); field != rejected.fieldKey || failure.ReasonCode() != mutationreason.InvalidValue {
					t.Fatalf("%s=%q create failure = %#v", rejected.fieldKey, truncatedForLog(rejected.value), failure)
				}
			}
		}
	})

	t.Run("field partitions and materialized row shapes are exact", func(t *testing.T) {
		cases := []struct {
			viewSchemaID string
			createOnly   []string
			patchable    []string
			buildRow     func() map[string]any
		}{
			{
				viewSchemaID: entitycontract.HostsViewSchemaID,
				createOnly:   []string{"host.aad_device_id", "host.fqdn"},
				patchable: []string{
					"host.subject_party_ids", "host.responsible_party_ids", "host.observer_party_ids",
					"host.aliases", "host.business_owner", "host.containment_status", "host.criticality",
					"host.display_name", "host.hostname", "host.location", "host.os_platform",
				},
				buildRow: func() map[string]any {
					return buildHostRow(HostRecord{
						RecordID: uuid.MustParse("10000000-0000-4000-8000-000000000001"), RowVersion: 7,
						DisplayName: "Host Sentinel", AADDeviceID: testStringPointer("AAD-SENTINEL"), FQDN: testStringPointer("sentinel.example.test"),
						HostState: "canonical", LinkedEventCount: 2, EvidenceCount: 3, Location: nil,
						UpdatedAt: time.Date(2026, time.August, 21, 12, 0, 0, 0, time.UTC),
					})
				},
			},
			{
				viewSchemaID: entitycontract.IdentitiesViewSchemaID,
				createOnly:   []string{"identity.aad_object_id", "identity.sid"},
				patchable: []string{
					"identity.subject_party_ids", "identity.responsible_party_ids", "identity.observer_party_ids",
					"identity.aliases", "identity.display_name", "identity.email", "identity.mfa_state",
					"identity.privilege_level", "identity.reset_status", "identity.sam_account_name", "identity.upn",
				},
				buildRow: func() map[string]any {
					return buildIdentityRow(IdentityRecord{
						RecordID: uuid.MustParse("10000000-0000-4000-8000-000000000002"), RowVersion: 11,
						DisplayName: "Identity Sentinel", AADObjectID: testStringPointer("AAD-OBJECT-SENTINEL"), SID: testStringPointer("S-1-5-21-200"),
						IdentityState: "canonical", LinkedEventCount: 4, EvidenceCount: 5, PrivilegeLevel: nil,
						UpdatedAt: time.Date(2026, time.August, 21, 13, 0, 0, 0, time.UTC),
					})
				},
			},
		}
		for _, tc := range cases {
			t.Run(tc.viewSchemaID, func(t *testing.T) {
				schema, ok := viewschema.Lookup(tc.viewSchemaID)
				if !ok {
					t.Fatalf("missing view schema %s", tc.viewSchemaID)
				}
				fields := schema.Fields()
				if len(fields) != 18 {
					t.Fatalf("%s field count = %d, want 18", tc.viewSchemaID, len(fields))
				}
				var patchable, nonpatchable, createOnly []string
				for key, field := range fields {
					if field.Writable {
						patchable = append(patchable, key)
					} else {
						nonpatchable = append(nonpatchable, key)
					}
					if field.CreateWritable {
						createOnly = append(createOnly, key)
						if field.Writable || field.GridEditable || field.WriteKind != "direct_value" {
							t.Fatalf("create-only field %s has mismatched flags: %#v", key, field)
						}
					}
				}
				slices.Sort(tc.patchable)
				slices.Sort(patchable)
				slices.Sort(nonpatchable)
				slices.Sort(createOnly)
				if !slices.Equal(patchable, tc.patchable) || len(nonpatchable) != 7 || !slices.Equal(createOnly, tc.createOnly) {
					t.Fatalf("%s partition mismatch: patchable=%#v nonpatchable=%#v create_only=%#v", tc.viewSchemaID, patchable, nonpatchable, createOnly)
				}

				row := tc.buildRow()
				cells := row["cells"].(map[string]any)
				if len(cells) != 18 || len(row) != 4 || row["record_id"] == nil || row["row_version"] == nil {
					t.Fatalf("%s row must have exactly 18 cells and root technical members, got %#v", tc.viewSchemaID, row)
				}
				for key := range fields {
					if _, ok := cells[key]; !ok {
						t.Fatalf("%s materializer omitted %s", tc.viewSchemaID, key)
					}
				}
				for _, key := range []string{"record_id", "row_version"} {
					if _, leaked := cells[key]; leaked {
						t.Fatalf("technical member %s must remain outside cells", key)
					}
				}
				prefix := "host"
				if tc.viewSchemaID == entitycontract.IdentitiesViewSchemaID {
					prefix = "identity"
				}
				for _, key := range []string{prefix + ".aliases", prefix + ".reusable_identifiers"} {
					collection := cells[key].(map[string]any)["value"].(map[string]any)
					if collection["kind"] != "collection_value_v1" || collection["ordered"] != false || len(collection["items"].([]map[string]any)) != 0 {
						t.Fatalf("%s collection shape mismatch: %#v", key, collection)
					}
				}
			})
		}
	})

	// One scalar rule serves create, patch, conflict resolution and clipboard
	// paste (REQ-01-310): explicit null or text that normalizes to empty clears
	// a clearable field and is invalid for every other field.
	for _, entityCase := range []struct {
		viewSchemaID       string
		scalars, clearable int
	}{
		{entitycontract.HostsViewSchemaID, 9, 5},
		{entitycontract.IdentitiesViewSchemaID, 9, 3},
	} {
		scalars, clearable := 0, 0
		for _, descriptor := range entityFields.descriptors(entityCase.viewSchemaID) {
			if !descriptor.participatesInCreate() || descriptor.patch == entityFieldPatchCollection {
				continue
			}
			fieldKey, field := descriptor.fieldKey, descriptor.owner
			scalars++
			if field.Clearable {
				clearable++
			}
			sample, wantSample := `" Lab 3 "`, "Lab 3"
			if fieldKey == "identity.email" {
				sample, wantSample = `" Lab.3@Example.Test "`, "Lab.3@Example.Test"
			}
			if value, failure := decodeEntityScalarValue(fieldKey, field, []byte(sample)); failure != nil || value == nil || *value != wantSample {
				t.Fatalf("%s text must normalize: value=%v failure=%#v", fieldKey, value, failure)
			}
			// Each field declares its string contract, and the contract's
			// bound is the field's: text at the bound is kept whole and one
			// scalar more is invalid.
			want, declared := entityTextContracts[fieldKey]
			if !declared || field.StringContractID == nil || *field.StringContractID != want.contractID {
				t.Fatalf("%s declares string contract %v, want %q", fieldKey, field.StringContractID, want.contractID)
			}
			atBound := entityTextOfLength(fieldKey, want.maxScalars)
			quoted, err := json.Marshal(" " + atBound + "\u2003")
			if err != nil {
				t.Fatalf("marshal %s bound text: %v", fieldKey, err)
			}
			if value, failure := decodeEntityScalarValue(fieldKey, field, quoted); failure != nil || value == nil || *value != atBound {
				t.Fatalf("%s must keep %d scalars whole: failure=%#v", fieldKey, want.maxScalars, failure)
			}
			for _, invalid := range invalidEntityTexts(fieldKey) {
				quoted, err := json.Marshal(invalid)
				if err != nil {
					t.Fatalf("marshal %s invalid text: %v", fieldKey, err)
				}
				_, failure := decodeEntityScalarValue(fieldKey, field, quoted)
				if failure == nil {
					t.Fatalf("%s accepted %d scalars %q", fieldKey, utf8.RuneCountInString(invalid), truncatedForLog(invalid))
				}
				if failureField, _ := failure.Field(); failureField != fieldKey || failure.ReasonCode() != mutationreason.InvalidValue {
					t.Fatalf("%s refusal of %q = %#v", fieldKey, truncatedForLog(invalid), failure)
				}
			}
			if _, failure := decodeEntityScalarValue(fieldKey, field, []byte(`3`)); failure == nil || failure.ReasonCode() != mutationreason.InvalidValue {
				t.Fatalf("%s non-string value must stay invalid: %#v", fieldKey, failure)
			}
			for _, blank := range []string{`null`, `""`, "\" \u2003 \""} {
				value, failure := decodeEntityScalarValue(fieldKey, field, []byte(blank))
				switch {
				case field.Clearable:
					if failure != nil || value != nil {
						t.Fatalf("clearable %s must clear on %s: value=%v failure=%#v", fieldKey, blank, value, failure)
					}
				case failure == nil:
					t.Fatalf("required %s accepted %s", fieldKey, blank)
				default:
					want := "invalid_value"
					if blank == `null` {
						want = "field_not_nullable"
					}
					if failureField, _ := failure.Field(); failureField != fieldKey || failure.ReasonCode().String() != want {
						t.Fatalf("required %s on %s: %#v", fieldKey, blank, failure)
					}
				}
			}
		}
		if scalars != entityCase.scalars || clearable != entityCase.clearable {
			t.Fatalf("%s scalar fields = %d (%d clearable), want %d (%d)", entityCase.viewSchemaID, scalars, clearable, entityCase.scalars, entityCase.clearable)
		}
	}
	if len(entityTextContracts) != 18 {
		t.Fatalf("entity text contract expectations = %d, want the 18 scalar fields", len(entityTextContracts))
	}

	t.Run("an imported value meets its field's contract or the row is refused", testImportedEntityTextAdmission)
	t.Run("a created record's display name meets the display name contract", testCreateDisplayNameAdmission)
	t.Run("a source column holds only the text admission stores", testStoredEntityText)
}

// testStoredEntityText holds the rule for a writer that takes a stored row,
// such as an Incident Bundle or a rollback: a column's text is what admission
// would have stored, and nothing is repaired.
func testStoredEntityText(t *testing.T) {
	for fieldKey, want := range entityTextContracts {
		recordType, column, _ := strings.Cut(fieldKey, ".")
		atBound := entityTextOfLength(fieldKey, want.maxScalars)
		if !entitycontract.StoredText(recordType, column, atBound) {
			t.Fatalf("%s must hold %d scalars", fieldKey, want.maxScalars)
		}
		sample := entityTextOfLength(fieldKey, 12)
		refused := append(invalidEntityTexts(fieldKey),
			"", " "+sample, sample+"\n", "e\u0301"+sample, sample[:2]+"\u0007"+sample[2:])
		for _, text := range refused {
			if entitycontract.StoredText(recordType, column, text) {
				t.Fatalf("%s holds %q, which admission would not store", fieldKey, truncatedForLog(text))
			}
		}
		field, ok := viewschema.LookupField(map[string]string{"host": entitycontract.HostsViewSchemaID, "identity": entitycontract.IdentitiesViewSchemaID}[recordType], fieldKey)
		if !ok {
			t.Fatalf("%s is not a view field", fieldKey)
		}
		admitted, ok := entitycontract.NormalizeFieldText(field, " "+sample+"\u2003")
		if !ok || admitted != sample || !entitycontract.StoredText(recordType, column, admitted) {
			t.Fatalf("%s: admitted text %q is not storable", fieldKey, admitted)
		}
	}
	for _, other := range [][2]string{{"host", "entity_origin"}, {"host", "aliases"}, {"host", "upn"}, {"identity", "hostname"}, {"party", "display_name"}, {"", "display_name"}} {
		if entitycontract.StoredText(other[0], other[1], "text") {
			t.Fatalf("%s.%s is not a text column of a Host or Identity", other[0], other[1])
		}
	}
}

// entityTextContract is the string contract a Host or Identity scalar field
// declares and that contract's length bound in Unicode scalar values, written
// here from Core 01 §18 and not read from the code under test.
type entityTextContract struct {
	contractID string
	maxScalars int
}

var entityTextContracts = map[string]entityTextContract{
	"host.display_name":         {"display_name_line_v1", 256},
	"host.hostname":             {"entity_identifier_text_v1", 256},
	"host.aad_device_id":        {"entity_identifier_text_v1", 256},
	"host.fqdn":                 {"entity_identifier_text_v1", 256},
	"host.location":             {"single_line_title_v1", 512},
	"host.os_platform":          {"single_line_title_v1", 512},
	"host.business_owner":       {"single_line_title_v1", 512},
	"host.criticality":          {"single_line_title_v1", 512},
	"host.containment_status":   {"single_line_title_v1", 512},
	"identity.display_name":     {"display_name_line_v1", 256},
	"identity.aad_object_id":    {"entity_identifier_text_v1", 256},
	"identity.sid":              {"entity_identifier_text_v1", 256},
	"identity.upn":              {"entity_identifier_text_v1", 256},
	"identity.email":            {"email_address_v1", 320},
	"identity.sam_account_name": {"entity_identifier_text_v1", 256},
	"identity.privilege_level":  {"single_line_title_v1", 512},
	"identity.mfa_state":        {"single_line_title_v1", 512},
	"identity.reset_status":     {"single_line_title_v1", 512},
}

// entityIdentifierFields are the fields whose text must also form a claim key
// (Core 02 REQ-02-270), which a Unicode format character prevents.
var entityIdentifierFields = map[string]bool{
	"host.hostname": true, "host.aad_device_id": true, "host.fqdn": true,
	"identity.aad_object_id": true, "identity.sid": true, "identity.upn": true,
	"identity.email": true, "identity.sam_account_name": true,
}

// entityTextOfLength returns valid text of exactly the given number of
// two-byte scalars for the field, in email form for the email field.
func entityTextOfLength(fieldKey string, scalars int) string {
	if fieldKey == "identity.email" {
		const domain = "@b.test"
		return strings.Repeat("é", scalars-len(domain)) + domain
	}
	return strings.Repeat("é", scalars)
}

// invalidEntityTexts lists non-empty text the field's contract rejects: one
// scalar over the bound, a format character in an identifier, and text that
// is not an email address in the email field.
func invalidEntityTexts(fieldKey string) []string {
	atBound := entityTextOfLength(fieldKey, entityTextContracts[fieldKey].maxScalars)
	// A control code point at an edge is refused, not trimmed, and one that
	// stands alone clears nothing.
	invalid := []string{entityTextOfLength(fieldKey, entityTextContracts[fieldKey].maxScalars+1), "\v" + atBound, atBound + "\u0085", " \v "}
	if entityIdentifierFields[fieldKey] {
		if fieldKey == "identity.email" {
			invalid = append(invalid, "alex\u200d.analyst@example.test")
		} else {
			invalid = append(invalid, "ws\u200d01")
		}
	}
	if fieldKey == "identity.email" {
		invalid = append(invalid, "not an email", "alex.analyst", "alex@analyst@example.test", "alex analyst@example.test")
	}
	return invalid
}

func truncatedForLog(text string) string {
	if utf8.RuneCountInString(text) <= 40 {
		return text
	}
	return string([]rune(text)[:40]) + "..."
}

func testImportedEntityTextAdmission(t *testing.T) {
	imported := func(fieldKey string, text string) []ownerfacade.ImportFieldValue {
		return []ownerfacade.ImportFieldValue{{FieldKey: fieldKey, NormalizedValue: ownerfacade.NewTextImportScalar(text)}}
	}
	for _, viewSchemaID := range []string{entitycontract.HostsViewSchemaID, entitycontract.IdentitiesViewSchemaID} {
		checked := 0
		for _, descriptor := range entityFields.descriptors(viewSchemaID) {
			if !descriptor.participatesInCreate() || descriptor.patch == entityFieldPatchCollection {
				continue
			}
			checked++
			fieldKey := descriptor.fieldKey
			want := entityTextContracts[fieldKey]
			atBound := entityTextOfLength(fieldKey, want.maxScalars)
			request, err := entityCreateRequestFromImport(viewSchemaID, "txn-import", imported(fieldKey, atBound))
			if err != nil || request.Values[fieldKey] != atBound {
				t.Fatalf("imported %s must keep %d scalars whole: %v", fieldKey, want.maxScalars, err)
			}
			for _, invalid := range invalidEntityTexts(fieldKey) {
				_, err := entityCreateRequestFromImport(viewSchemaID, "txn-import", imported(fieldKey, invalid))
				var refusal *ownerfacade.ImportOwnerCreateError
				if !errors.As(err, &refusal) {
					t.Fatalf("imported %s accepted %q: %v", fieldKey, truncatedForLog(invalid), err)
				}
				if refusal.OwnerCode != ownerfacade.ImportOwnerCreateValidationFailed || refusal.ReasonCode != "invalid_text" ||
					refusal.Field != fieldKey || refusal.Guard != want.contractID || refusal.Retryable {
					t.Fatalf("imported %s refusal = %#v", fieldKey, refusal)
				}
				if _, safe := ownerfacade.ImportOwnerCreateErrorDetail(err); !safe {
					t.Fatalf("imported %s refusal is not a row validation detail: %#v", fieldKey, refusal)
				}
			}
		}
		if checked != 9 {
			t.Fatalf("%s imported scalar fields checked = %d, want 9", viewSchemaID, checked)
		}
	}
	// An alias and a key the upsert does not read pass as before.
	request, err := entityCreateRequestFromImport(entitycontract.HostsViewSchemaID, "txn-import", []ownerfacade.ImportFieldValue{
		{FieldKey: "host.aliases", NormalizedValue: ownerfacade.NewTextImportScalar("gw")},
		{FieldKey: "host.hostname", NormalizedValue: ownerfacade.NewTextImportScalar("gateway")},
	})
	if err != nil || request.Values["host.hostname"] != "gateway" || len(request.AliasAdds["host.aliases"]) != 1 {
		t.Fatalf("imported Host with an alias: request=%#v error=%v", request, err)
	}
}

func testCreateDisplayNameAdmission(t *testing.T) {
	// An Identity created from an email alone takes the email as its display
	// name. The email contract admits more text than a display name may hold,
	// so such a create is refused on the display name.
	longEmail := entityTextOfLength("identity.email", 257)
	_, err := identityInputFromCreateRequest(CreateRequest{Values: map[string]string{"identity.email": longEmail}})
	var failure *mutationadmission.Failure
	if !errors.As(err, &failure) {
		t.Fatalf("an email of 257 scalars became a display name: %v", err)
	}
	if field, _ := failure.Field(); field != "identity.display_name" || failure.ReasonCode() != mutationreason.InvalidValue {
		t.Fatalf("derived display name refusal = %#v", failure)
	}
	if refusal := importAdmissionError(entitycontract.IdentitiesViewSchemaID, err); func() bool {
		var owner *ownerfacade.ImportOwnerCreateError
		return !errors.As(refusal, &owner) || owner.ReasonCode != "invalid_text" || owner.Field != "identity.display_name" || owner.Guard != "display_name_line_v1"
	}() {
		t.Fatalf("an import must refuse the row on the display name: %#v", refusal)
	}
	fits := entityTextOfLength("identity.email", 256)
	input, err := identityInputFromCreateRequest(CreateRequest{Values: map[string]string{"identity.email": fits}})
	if err != nil || input.createDisplayName() != fits {
		t.Fatalf("an email of 256 scalars must name the Identity it creates: %v", err)
	}
	// With a supplied display name the long email is only an identifier.
	input, err = identityInputFromCreateRequest(CreateRequest{Values: map[string]string{"identity.display_name": "Alex Analyst", "identity.email": longEmail}})
	if err != nil || input.createDisplayName() != "Alex Analyst" {
		t.Fatalf("a supplied display name must stand beside a long email: %v", err)
	}
	host, err := hostInputFromCreateRequest(CreateRequest{Values: map[string]string{"host.fqdn": entityTextOfLength("host.fqdn", 256)}})
	if err != nil || utf8.RuneCountInString(host.createDisplayName()) != 256 {
		t.Fatalf("a Host identifier at its bound must name the Host it creates: %v", err)
	}
	if err := importAdmissionError(entitycontract.HostsViewSchemaID, ErrInvalidCreateRequest); !errors.Is(err, ErrInvalidCreateRequest) {
		t.Fatalf("another upsert error must pass through unchanged: %v", err)
	}
}

func testStringPointer(value string) *string { return &value }

// clearableEntityFieldCase lists, per view, the direct text fields the owner
// registry marks clearable and the ones it does not, display name aside.
type clearableEntityFieldCase struct {
	viewSchemaID, display string
	clearable             []string
	notClearable          []string
}

var clearableEntityFieldCases = []clearableEntityFieldCase{
	{
		viewSchemaID: entitycontract.HostsViewSchemaID, display: "host.display_name",
		clearable:    []string{"host.location", "host.os_platform", "host.business_owner", "host.criticality", "host.containment_status"},
		notClearable: []string{"host.hostname"},
	},
	{
		viewSchemaID: entitycontract.IdentitiesViewSchemaID, display: "identity.display_name",
		clearable:    []string{"identity.privilege_level", "identity.mfa_state", "identity.reset_status"},
		notClearable: []string{"identity.upn", "identity.email", "identity.sam_account_name"},
	},
}

type rejectedEntityValue struct{ fieldKey, value string }

// rejectedValues lists direct values that stay invalid: empty text in a field
// that is not clearable, control text in a clearable one, and text that
// breaks the field's string contract.
func (tc clearableEntityFieldCase) rejectedValues() []rejectedEntityValue {
	var rejected []rejectedEntityValue
	for _, fieldKey := range append([]string{tc.display}, tc.notClearable...) {
		rejected = append(rejected, rejectedEntityValue{fieldKey, ""}, rejectedEntityValue{fieldKey, " \u2003"})
	}
	for _, fieldKey := range tc.clearable {
		rejected = append(rejected, rejectedEntityValue{fieldKey, "bad\u0007value"})
	}
	for _, fieldKey := range tc.textFields() {
		for _, invalid := range invalidEntityTexts(fieldKey) {
			rejected = append(rejected, rejectedEntityValue{fieldKey, invalid})
		}
	}
	return rejected
}

// textFields lists the case's direct text fields that a patch may write.
func (tc clearableEntityFieldCase) textFields() []string {
	return append(append([]string{tc.display}, tc.notClearable...), tc.clearable...)
}

func TestWorkbookConflictResolveAdmissionAndHashCompatibility(t *testing.T) {
	claims := WorkbookConflictClaims{
		RecordID:     uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		ViewSchemaID: entitycontract.HostsViewSchemaID, FieldKey: "host.display_name", CurrentRowVersion: 3,
	}
	request, apiErr := decodeWorkbookConflictResolveRequest(testMembers(`{
		"conflict_token":"opaque",
		"resolution_kind":"use_unsaved",
		"client_txn_id":"txn-conflict",
		"resolved_value":" Gateway "
	}`), "opaque", claims)
	if apiErr != nil {
		t.Fatalf("decode Entity conflict: %#v", apiErr)
	}
	if request.Patch == nil || len(request.Patch.Changes) != 1 ||
		request.Patch.Changes[0].Value == nil || *request.Patch.Changes[0].Value != "Gateway" {
		t.Fatalf("unexpected conflict patch: %#v", request.Patch)
	}
	want, err := hex.DecodeString("7c4c5d36e0fd45670c9c83cf2fa7dc0f5f2fb485b09cc4b517fdd8b17b484f58")
	if err != nil {
		t.Fatalf("decode expected conflict hash: %v", err)
	}
	if got := WorkbookConflictResolveRequestHash(claims, request); !bytes.Equal(got, want) {
		t.Fatalf("conflict hash = %x, want %x", got, want)
	}

	aliasClaims := claims
	aliasClaims.FieldKey = "host.aliases"
	aliasRequest, apiErr := decodeWorkbookConflictResolveRequest(testMembers(`{
		"conflict_token":"opaque-alias",
		"resolution_kind":"merged_value",
		"client_txn_id":"txn-alias-conflict",
		"resolved_value":{"kind":"collection_actions_v1","actions":[
			{"op":"remove_alias","item_ref":"entity_alias:00000000-0000-4000-8000-000000000002"},
			{"op":"add_alias","alias_text":"  Cafe\u0301 Gateway  "}
		]}
	}`), "opaque-alias", aliasClaims)
	if apiErr != nil {
		t.Fatalf("decode Entity alias conflict: %#v", apiErr)
	}
	if aliasRequest.Patch == nil || len(aliasRequest.Patch.Changes[0].CollectionActions) != 2 ||
		aliasRequest.Patch.Changes[0].CollectionActions[1].NormalizedText != "Café Gateway" {
		t.Fatalf("unexpected alias conflict patch: %#v", aliasRequest.Patch)
	}

	// A clearable field's resolved value that normalizes to empty is a clear
	// and compares equal to JSON null (REQ-01-488).
	for _, tc := range clearableEntityFieldCases {
		for _, fieldKey := range tc.clearable {
			fieldClaims := claims
			fieldClaims.ViewSchemaID, fieldClaims.FieldKey = tc.viewSchemaID, fieldKey
			body := func(resolved string) string {
				return `{"conflict_token":"opaque","resolution_kind":"use_unsaved","client_txn_id":"txn-clear-conflict","resolved_value":` + resolved + `}`
			}
			cleared, failure := decodeWorkbookConflictResolveRequest(testMembers(body("null")), "opaque", fieldClaims)
			if failure != nil {
				t.Fatalf("decode %s null conflict: %#v", fieldKey, failure)
			}
			for _, resolved := range []string{`""`, `" \u2003\u00a0"`} {
				request, failure := decodeWorkbookConflictResolveRequest(testMembers(body(resolved)), "opaque", fieldClaims)
				if failure != nil || request.Patch == nil || request.Patch.Changes[0].Value != nil ||
					!bytes.Equal(WorkbookConflictResolveRequestHash(fieldClaims, request), WorkbookConflictResolveRequestHash(fieldClaims, cleared)) {
					t.Fatalf("%s resolved %s must clear like null: request=%#v failure=%#v", fieldKey, resolved, request.Patch, failure)
				}
			}
		}
	}
}

func TestWorkbookConflictResolveAdmissionRejectsInvalidEntityValues(t *testing.T) {
	claims := WorkbookConflictClaims{
		RecordID:     uuid.MustParse("00000000-0000-4000-8000-000000000001"),
		ViewSchemaID: entitycontract.HostsViewSchemaID, FieldKey: "host.aliases", CurrentRowVersion: 3,
	}
	tests := []struct {
		name   string
		claims WorkbookConflictClaims
		body   string
		field  string
	}{
		{
			name: "invalid alias reference", claims: claims, field: "host.aliases",
			body: `{"conflict_token":"opaque","resolution_kind":"use_unsaved","client_txn_id":"txn","resolved_value":{"kind":"collection_actions_v1","actions":[{"op":"remove_alias","item_ref":"entity_alias:not-a-uuid"}]}}`,
		},
		{
			name: "non-owner field", claims: func() WorkbookConflictClaims {
				value := claims
				value.FieldKey = "host.linked_event_count"
				return value
			}(), field: "field_key",
			body: `{"conflict_token":"opaque","resolution_kind":"use_unsaved","client_txn_id":"txn","resolved_value":1}`,
		},
	}
	for _, createOnly := range []struct {
		viewSchemaID string
		fieldKey     string
	}{
		{viewSchemaID: entitycontract.HostsViewSchemaID, fieldKey: "host.aad_device_id"},
		{viewSchemaID: entitycontract.HostsViewSchemaID, fieldKey: "host.fqdn"},
		{viewSchemaID: entitycontract.IdentitiesViewSchemaID, fieldKey: "identity.aad_object_id"},
		{viewSchemaID: entitycontract.IdentitiesViewSchemaID, fieldKey: "identity.sid"},
	} {
		createOnlyClaims := claims
		createOnlyClaims.ViewSchemaID = createOnly.viewSchemaID
		createOnlyClaims.FieldKey = createOnly.fieldKey
		tests = append(tests, struct {
			name   string
			claims WorkbookConflictClaims
			body   string
			field  string
		}{
			name:   "create-only " + createOnly.fieldKey,
			claims: createOnlyClaims,
			field:  "field_key",
			body:   `{"conflict_token":"opaque","resolution_kind":"use_unsaved","client_txn_id":"txn","resolved_value":{"malformed":true}}`,
		})
	}
	for _, tc := range clearableEntityFieldCases {
		for _, rejected := range tc.rejectedValues() {
			valueClaims := claims
			valueClaims.ViewSchemaID, valueClaims.FieldKey = tc.viewSchemaID, rejected.fieldKey
			resolved, err := json.Marshal(rejected.value)
			if err != nil {
				t.Fatalf("marshal resolved value: %v", err)
			}
			tests = append(tests, struct {
				name   string
				claims WorkbookConflictClaims
				body   string
				field  string
			}{
				name:   fmt.Sprintf("invalid %s %q", rejected.fieldKey, truncatedForLog(rejected.value)),
				claims: valueClaims,
				field:  rejected.fieldKey,
				body:   `{"conflict_token":"opaque","resolution_kind":"use_unsaved","client_txn_id":"txn","resolved_value":` + string(resolved) + `}`,
			})
		}
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, failure := decodeWorkbookConflictResolveRequest(testMembers(test.body), "opaque", test.claims)
			failureField, _ := failure.Field()
			if failure == nil || failureField != test.field {
				t.Fatalf("admission failure = %#v", failure)
			}
		})
	}
}
