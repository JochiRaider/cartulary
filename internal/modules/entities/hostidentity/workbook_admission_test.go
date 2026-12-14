package hostidentity

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/modules/entities/entitycontract"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
)

func TestCreateRequestAdmissionAndHashCompatibility(t *testing.T) {
	left, apiErr := DecodeCreateRequest(entitycontract.HostsViewSchemaID, testMembers(`{
		"client_txn_id":"txn-host",
		"host.display_name":" Gateway ",
		"host.hostname":"gateway"
	}`))
	if apiErr != nil {
		t.Fatalf("decode Host create: %#v", apiErr)
	}
	right, apiErr := DecodeCreateRequest(entitycontract.HostsViewSchemaID, testMembers(`{
		"host.hostname":"gateway",
		"host.display_name":"Gateway",
		"client_txn_id":"txn-host"
	}`))
	if apiErr != nil {
		t.Fatalf("decode reordered Host create: %#v", apiErr)
	}
	leftHash := CreateRequestHash(entitycontract.HostsViewSchemaID, left)
	if !bytes.Equal(leftHash, CreateRequestHash(entitycontract.HostsViewSchemaID, right)) {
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
		host, apiErr := DecodeCreateRequest(entitycontract.HostsViewSchemaID, testMembers(`{
			"client_txn_id":"txn-host-create-only",
			"host.aad_device_id":"AAD-DEVICE-CREATE",
			"host.fqdn":"host.example.test"
		}`))
		if apiErr != nil || host.Values["host.aad_device_id"] != "AAD-DEVICE-CREATE" || host.Values["host.fqdn"] != "host.example.test" {
			t.Fatalf("Host create-only admission mismatch: request=%#v error=%#v", host, apiErr)
		}
		identity, apiErr := DecodeCreateRequest(entitycontract.IdentitiesViewSchemaID, testMembers(`{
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
			named, failure := DecodeCreateRequest(tc.viewSchemaID, testMembers(body(tc.display, "Named")))
			if failure != nil {
				t.Fatalf("decode %s create: %#v", tc.viewSchemaID, failure)
			}
			omittedHash := CreateRequestHash(tc.viewSchemaID, named)
			for _, fieldKey := range tc.clearable {
				for _, value := range []any{nil, "", " \u2003\u00a0"} {
					request, failure := DecodeCreateRequest(tc.viewSchemaID, testMembers(body(fieldKey, value)))
					if _, present := request.Values[fieldKey]; failure != nil || present {
						t.Fatalf("%s=%#v must leave the field unset on create: request=%#v failure=%#v", fieldKey, value, request, failure)
					}
					if !bytes.Equal(CreateRequestHash(tc.viewSchemaID, request), omittedHash) {
						t.Fatalf("%s=%#v must hash like an omitted field", fieldKey, value)
					}
				}
			}
			for _, rejected := range tc.rejectedValues() {
				_, failure := DecodeCreateRequest(tc.viewSchemaID, testMembers(body(rejected.fieldKey, rejected.value)))
				if failure == nil {
					t.Fatalf("%s=%q must stay invalid on create", rejected.fieldKey, rejected.value)
				}
				if field, _ := failure.Field(); field != rejected.fieldKey || string(failure.ReasonCode()) != "invalid_value" {
					t.Fatalf("%s=%q create failure = %#v", rejected.fieldKey, rejected.value, failure)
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
			if value, failure := decodeEntityScalarValue(fieldKey, field, []byte(`" Lab 3 "`)); failure != nil || value == nil || *value != "Lab 3" {
				t.Fatalf("%s text must normalize: value=%v failure=%#v", fieldKey, value, failure)
			}
			if _, failure := decodeEntityScalarValue(fieldKey, field, []byte(`3`)); failure == nil || string(failure.ReasonCode()) != "invalid_value" {
				t.Fatalf("%s non-string value must stay invalid: %#v", fieldKey, failure)
			}
			for _, blank := range []string{`null`, `""`, `" \t "`} {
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
					if failureField, _ := failure.Field(); failureField != fieldKey || string(failure.ReasonCode()) != want {
						t.Fatalf("required %s on %s: %#v", fieldKey, blank, failure)
					}
				}
			}
		}
		if scalars != entityCase.scalars || clearable != entityCase.clearable {
			t.Fatalf("%s scalar fields = %d (%d clearable), want %d (%d)", entityCase.viewSchemaID, scalars, clearable, entityCase.scalars, entityCase.clearable)
		}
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
// that is not clearable, and control text in a clearable one.
func (tc clearableEntityFieldCase) rejectedValues() []rejectedEntityValue {
	var rejected []rejectedEntityValue
	for _, fieldKey := range append([]string{tc.display}, tc.notClearable...) {
		rejected = append(rejected, rejectedEntityValue{fieldKey, ""}, rejectedEntityValue{fieldKey, " \u2003"})
	}
	for _, fieldKey := range tc.clearable {
		rejected = append(rejected, rejectedEntityValue{fieldKey, "bad\u0007value"})
	}
	return rejected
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
				name:   fmt.Sprintf("invalid %s %q", rejected.fieldKey, rejected.value),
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
