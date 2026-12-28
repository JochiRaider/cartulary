package evidence

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/google/uuid"
)

func TestEvidenceMutationAdmissionAndReplayHashing_Unit(t *testing.T) {
	requireEvidenceBoundTextAdmission(t)
	t.Run("create normalization and default are canonical", func(t *testing.T) {
		omitted, failure := AdmitCreateJSON(testMembers(`{
			"client_txn_id":"txn-evidence-create",
			"evidence.title":"  Disk image  "
		}`))
		if failure != nil {
			t.Fatalf("decode omitted-default create: %#v", failure)
		}
		explicit, failure := AdmitCreateJSON(testMembers(`{
			"client_txn_id":"txn-evidence-create-other",
			"evidence.lifecycle_state":"requested",
			"evidence.title":"Disk image"
		}`))
		if failure != nil {
			t.Fatalf("decode explicit-default create: %#v", failure)
		}
		if got := *omitted.requestValue().Values["evidence.title"].Text; got != "Disk image" {
			t.Fatalf("normalized title got %q", got)
		}
		omittedHash := hex.EncodeToString(omitted.requestHash())
		explicitHash := hex.EncodeToString(explicit.requestHash())
		const want = "29e3f59295df8149b5ada9c51cdde43dcfb30469a7a5c546af274a1e1e9a4df4"
		if omittedHash != want || explicitHash != want {
			t.Fatalf("create hashes got omitted=%s explicit=%s want=%s", omittedHash, explicitHash, want)
		}
	})

	t.Run("patch changes sort before hashing", func(t *testing.T) {
		admission, failure := AdmitPatchJSON(testMembers(`{
			"view_schema_id":"cartulary.view.evidence.v1",
			"base_row_version":3,
			"client_txn_id":"txn-evidence-patch",
			"changes":[
				{"field_key":"evidence.title","value":"Disk image"},
				{"field_key":"evidence.lifecycle_state","value":"received"}
			]
		}`))
		if failure != nil {
			t.Fatalf("decode patch: %#v", failure)
		}
		request := admission.requestValue()
		if request.Changes[0].FieldKey != "evidence.lifecycle_state" || request.Changes[1].FieldKey != "evidence.title" {
			t.Fatalf("patch changes are not canonical: %#v", request.Changes)
		}
		const want = "2687e07b9b9fd93ee54cfb6051cd6ff1224f523230c0e7dec6dafa8fbec61153"
		if got := hex.EncodeToString(admission.requestHash()); got != want {
			t.Fatalf("patch hash got %s want %s", got, want)
		}
	})

	t.Run("conflict claims and keep-saved hash stay owner-owned", func(t *testing.T) {
		now := time.Date(2026, time.August, 28, 12, 0, 0, 0, time.UTC)
		claims := ConflictAdmissionContext{
			Version:                 2,
			RecordID:                uuid.MustParse("00000000-0000-4000-8000-000000210101"),
			ViewSchemaID:            ViewSchemaID,
			RouteKey:                string(OperationConflictResolve),
			FieldKey:                "evidence.title",
			ConflictResolutionClass: "text_compare_merge",
			BaseRowVersion:          3,
			CurrentRowVersion:       4,
			OriginalRequestHash:     "opaque-original-hash",
			IssuedAt:                now,
			ExpiresAt:               now.Add(time.Hour),
		}
		admission, failure := admitConflictResolveJSON(
			testMembers(`{
				"conflict_token":"opaque-token",
				"resolution_kind":"keep_saved",
				"client_txn_id":"txn-evidence-conflict"
			}`),
			"opaque-token",
			claims,
		)
		if failure != nil {
			t.Fatalf("decode conflict resolution: %#v", failure)
		}
		const want = "5bf28191f2c841cb695adbf505fff2ea22c50a0b3f7e143c35276688c430ad5e"
		if got := hex.EncodeToString(admission.requestHash()); got != want {
			t.Fatalf("conflict hash got %s want %s", got, want)
		}
	})

	t.Run("anchor input is exact and hashed by presence", func(t *testing.T) {
		const omittedHash = "29e3f59295df8149b5ada9c51cdde43dcfb30469a7a5c546af274a1e1e9a4df4"
		anchorID := uuid.MustParse("a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d")
		otherID := uuid.MustParse("00000000-0000-4000-8000-000000210202")
		admit := func(anchor string) CreateAdmission {
			t.Helper()
			body := `{"client_txn_id":"txn-evidence-anchor","evidence.title":"Disk image"` + anchor + `}`
			admission, failure := AdmitCreateJSON(testMembers(body))
			if failure != nil {
				t.Fatalf("decode anchored create %s: %#v", body, failure)
			}
			return admission
		}
		omitted := admit("")
		if request := omitted.requestValue(); request.AnchorPresent || request.AnchorRecordID != nil {
			t.Fatalf("omitted anchor admitted as %#v", request)
		}
		if got := hex.EncodeToString(omitted.requestHash()); got != omittedHash {
			t.Fatalf("omitted anchor changed the create hash: %s", got)
		}
		explicitNull := admit(`,"evidence.anchor_record_id":null`)
		if request := explicitNull.requestValue(); !request.AnchorPresent || request.AnchorRecordID != nil {
			t.Fatalf("explicit null anchor admitted as %#v", request)
		}
		anchored := admit(`,"evidence.anchor_record_id":"` + anchorID.String() + `"`)
		if request := anchored.requestValue(); !request.AnchorPresent || request.AnchorRecordID == nil || *request.AnchorRecordID != anchorID {
			t.Fatalf("anchor identifier admitted as %#v", request)
		}
		other := admit(`,"evidence.anchor_record_id":"` + otherID.String() + `"`)
		hashes := map[string]string{}
		for name, admission := range map[string]CreateAdmission{
			"omitted": omitted, "null": explicitNull, "anchor": anchored, "other anchor": other,
		} {
			hash := hex.EncodeToString(admission.requestHash())
			if previous, seen := hashes[hash]; seen {
				t.Fatalf("%s and %s share request hash %s", previous, name, hash)
			}
			hashes[hash] = name
		}
		for name, value := range map[string]string{
			"number":      `42`,
			"object":      `{"record_id":"` + anchorID.String() + `"}`,
			"empty":       `""`,
			"uppercase":   `"` + strings.ToUpper(anchorID.String()) + `"`,
			"braced":      `"{` + anchorID.String() + `}"`,
			"urn":         `"urn:uuid:` + anchorID.String() + `"`,
			"padded":      `" ` + anchorID.String() + ` "`,
			"label":       `"HOST-0001"`,
			"unhyphenate": `"` + strings.ReplaceAll(anchorID.String(), "-", "") + `"`,
		} {
			t.Run(name, func(t *testing.T) {
				_, failure := AdmitCreateJSON(testMembers(`{"client_txn_id":"txn","evidence.title":"Disk image","evidence.anchor_record_id":` + value + `}`))
				if failure == nil || failure.ReasonCode() != mutationreason.InvalidValue {
					t.Fatalf("anchor %s admitted or wrong failure: %v", value, failure)
				}
				if key, present := failure.Field(); !present || key != AnchorInputKey {
					t.Fatalf("anchor failure names %q", key)
				}
			})
		}
	})

	t.Run("initial blob input is closed and typed", func(t *testing.T) {
		for name, body := range map[string]string{
			"null":      `{"client_txn_id":"txn","evidence.title":"Disk image","evidence.initial_object_blob_id":null}`,
			"malformed": `{"client_txn_id":"txn","evidence.title":"Disk image","evidence.initial_object_blob_id":"not-a-uuid"}`,
			"unknown":   `{"client_txn_id":"txn","evidence.title":"Disk image","evidence.unowned":true}`,
		} {
			t.Run(name, func(t *testing.T) {
				if _, failure := AdmitCreateJSON(testMembers(body)); failure == nil {
					t.Fatal("admission unexpectedly succeeded")
				}
			})
		}
	})
}

func requireEvidenceBoundTextAdmission(t *testing.T) {
	t.Helper()
	for _, field := range []struct {
		key      string
		limit    int
		conflict string
	}{
		{"evidence.title", 512, "text_compare_merge"},
		{"evidence.storage_ref", 1024, "atomic_replace"},
		{"evidence.collector_party_text", 256, "text_compare_merge"},
		{"evidence.source_party_text", 256, "text_compare_merge"},
	} {
		for _, mode := range []string{"create", "patch", "conflict"} {
			t.Run(field.key+" "+mode, func(t *testing.T) {
				admit := func(value any) (FieldValue, []byte, *AdmissionFailure) {
					t.Helper()
					body := map[string]any{"client_txn_id": "bound-text", field.key: value}
					if mode == "patch" {
						body = map[string]any{"client_txn_id": "bound-text", "view_schema_id": ViewSchemaID, "base_row_version": 1, "changes": []any{map[string]any{"field_key": field.key, "value": value}}}
					}
					if mode == "conflict" {
						body = map[string]any{"client_txn_id": "bound-text", "conflict_token": "opaque-token", "resolution_kind": "use_unsaved", "resolved_value": value}
					}
					encoded, err := json.Marshal(body)
					if err != nil {
						t.Fatal(err)
					}
					switch mode {
					case "create":
						result, failure := AdmitCreateJSON(testMembers(encoded))
						if failure != nil {
							return FieldValue{}, nil, failure
						}
						return result.requestValue().Values[field.key], result.requestHash(), nil
					case "patch":
						result, failure := AdmitPatchJSON(testMembers(encoded))
						if failure != nil {
							return FieldValue{}, nil, failure
						}
						return *result.requestValue().Changes[0].Value, result.requestHash(), nil
					default:
						now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
						claims := ConflictAdmissionContext{Version: 2, RecordID: uuid.MustParse("00000000-0000-4000-8000-000000000001"), ViewSchemaID: ViewSchemaID, RouteKey: string(OperationConflictResolve), FieldKey: field.key, ConflictResolutionClass: field.conflict, BaseRowVersion: 1, CurrentRowVersion: 2, OriginalRequestHash: "original", IssuedAt: now, ExpiresAt: now.Add(time.Hour)}
						result, failure := admitConflictResolveJSON(testMembers(encoded), "opaque-token", claims)
						if failure != nil {
							return FieldValue{}, nil, failure
						}
						return *result.requestValue().Patch.Changes[0].Value, result.requestHash(), nil
					}
				}
				for _, test := range []struct{ input, want string }{
					{" \u00a0Cafe\u0301  MiXeD\u200dText\u00a0 ", "Café  MiXeD\u200dText"},
					{strings.Repeat("😀", field.limit), strings.Repeat("😀", field.limit)},
					{strings.Repeat("e\u0301", field.limit), strings.Repeat("é", field.limit)},
				} {
					got, hash, failure := admit(test.input)
					if failure != nil || got.Text == nil || *got.Text != test.want {
						t.Fatalf("normalized value=%#v failure=%v want=%q", got, failure, test.want)
					}
					_, normalizedHash, failure := admit(test.want)
					if failure != nil || !bytes.Equal(hash, normalizedHash) {
						t.Fatal("normalized request hashes differ")
					}
					_, differentHash, failure := admit("Different text")
					if failure != nil || bytes.Equal(hash, differentHash) {
						t.Fatal("distinct source text has equal hash")
					}
				}
				_, nullHash, failure := admit(nil)
				if failure != nil {
					t.Fatal(failure)
				}
				for _, value := range []any{nil, "", " \u00a0\u2003 "} {
					got, hash, failure := admit(value)
					if failure != nil || !reflect.DeepEqual(got, FieldValue{}) || !bytes.Equal(hash, nullHash) {
						t.Fatalf("clear value=%#v failure=%v", got, failure)
					}
				}
				invalid := []string{strings.Repeat("😀", field.limit+1)}
				for control := rune(0); control <= 159; control++ {
					if control > 31 && control < 127 {
						continue
					}
					invalid = append(invalid, string(control)+"Text", "Te"+string(control)+"xt", "Text"+string(control))
				}
				for _, value := range invalid {
					_, _, failure := admit(value)
					if failure == nil || failure.ReasonCode() != mutationreason.InvalidValue {
						t.Fatalf("invalid text admitted or wrong failure: %v", failure)
					}
					key, present := failure.Field()
					if !present || key != field.key {
						t.Fatalf("failure field=%q", key)
					}
				}
			})
		}
	}
}
