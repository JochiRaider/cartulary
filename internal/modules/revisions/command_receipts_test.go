package revisions

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/santhosh-tekuri/jsonschema/v6"

	"github.com/JochiRaider/cartulary/internal/platform/contracttest"
)

const (
	receiptIncident  = "00000000-0000-4000-8000-000000000001"
	receiptRecord    = "00000000-0000-4000-8000-000000000002"
	receiptChangeSet = "00000000-0000-4000-8000-000000000003"
	receiptTarget    = "00000000-0000-4000-8000-000000000004"
	receiptActor     = "00000000-0000-4000-8000-000000000005"
	receiptPeer      = "00000000-0000-4000-8000-000000000006"

	deletedReceiptJSON  = `{"change_set_id":"` + receiptChangeSet + `","deleted":true,"deleted_at":"2026-12-12T00:00:00.123456Z","deleted_by_user_id":"` + receiptActor + `","incident_id":"` + receiptIncident + `","record_id":"` + receiptRecord + `","row_version":2}`
	rollbackReceiptJSON = `{"affected_record_ids":["` + receiptRecord + `","` + receiptPeer + `"],"incident_id":"` + receiptIncident + `","record_id":"` + receiptRecord + `","rollback_change_set_id":"` + receiptChangeSet + `","row_version":3,"target":{"change_set_id":"` + receiptTarget + `","kind":"change_set"},"target_change_set_id":"` + receiptTarget + `"}`
)

func TestCommandReceiptsMatchTheContract_Unit(t *testing.T) {
	incident, record := uuid.MustParse(receiptIncident), uuid.MustParse(receiptRecord)
	changeSet, target := uuid.MustParse(receiptChangeSet), uuid.MustParse(receiptTarget)
	actor, peer := uuid.MustParse(receiptActor), uuid.MustParse(receiptPeer)
	deletedAt := time.Date(2026, 12, 11, 19, 0, 0, 123456000, time.FixedZone("EST", -5*60*60))
	rollback := func(rollbackTarget RollbackTarget) RollbackReceipt {
		return newRollbackReceipt(
			RecordEnvelope{RecordID: record, IncidentID: incident, RowVersion: 2},
			rollbackTarget,
			rollbackPlan{Target: rollbackMutationTarget{ChangeSetID: target}, Affected: []uuid.UUID{peer, record}},
			rollbackApplyResult{ChangeSetID: changeSet, Changes: []rollbackRecordChange{{RecordID: peer, RowVersion: 7}, {RecordID: record, RowVersion: 3}}},
		)
	}
	withTarget := func(member string) string {
		return strings.Replace(rollbackReceiptJSON, `{"change_set_id":"`+receiptTarget+`","kind":"change_set"}`, member, 1)
	}

	t.Run("fresh receipts are the contract bodies and replay to the same bytes", func(t *testing.T) {
		deleteRestore, rollbackData := commandReceiptSchemas(t)
		requireReceiptContract(t, deleteRestore, newDeleteRestoreReceipt(RecordEnvelope{
			RecordID: record, IncidentID: incident, RowVersion: 2, DeletedAt: &deletedAt, DeletedByUserID: &actor,
		}, changeSet, true), deletedReceiptJSON)
		requireReceiptContract(t, deleteRestore, newDeleteRestoreReceipt(RecordEnvelope{
			RecordID: record, IncidentID: incident, RowVersion: 3,
		}, changeSet, false), `{"change_set_id":"`+receiptChangeSet+`","deleted":false,"deleted_at":null,"deleted_by_user_id":null,"incident_id":"`+receiptIncident+`","record_id":"`+receiptRecord+`","row_version":3}`)
		requireReceiptContract(t, rollbackData, rollback(RollbackTarget{Kind: "change_set", ChangeSetID: receiptTarget}), rollbackReceiptJSON)
		requireReceiptContract(t, rollbackData, rollback(RollbackTarget{Kind: "history_entry", HistoryEntryRef: "entry-ref"}), withTarget(`{"history_entry_ref":"entry-ref","kind":"history_entry"}`))
		requireReceiptContract(t, rollbackData, rollback(RollbackTarget{Kind: "row_restore", RestoreToRevisionNo: 1}), withTarget(`{"kind":"row_restore","restore_to_revision_no":1}`))
	})

	t.Run("replay keeps exact row versions", func(t *testing.T) {
		for _, version := range []string{"9007199254740993", "9223372036854775807"} {
			stored := strings.Replace(rollbackReceiptJSON, `"row_version":3`, `"row_version":`+version, 1)
			receipt, err := decodeCommandReceipt[RollbackReceipt]([]byte(stored))
			if err != nil {
				t.Fatalf("row version %s: %v", version, err)
			}
			if encoded, err := json.Marshal(receipt); err != nil || string(encoded) != stored {
				t.Errorf("row version %s replayed as %s, %v", version, encoded, err)
			}
		}
	})

	t.Run("a receipt that is not exactly its type fails the replay", func(t *testing.T) {
		structural := []string{"", "null", "[]", `{"record":`, "{} {}", "{} null", "{} invalid"}
		for _, stored := range structural {
			requireCorruptReceipt[DeleteRestoreReceipt](t, stored)
			requireCorruptReceipt[RollbackReceipt](t, stored)
		}
		deleted := map[string][2]string{
			"malformed uuid":           {`"change_set_id":"` + receiptChangeSet + `"`, `"change_set_id":"not-a-uuid"`},
			"non-canonical uuid":       {`"record_id":"` + receiptRecord + `"`, `"record_id":"{` + receiptRecord + `}"`},
			"nil uuid":                 {`"incident_id":"` + receiptIncident + `"`, `"incident_id":"` + uuid.Nil.String() + `"`},
			"missing member":           {`"deleted_by_user_id":"` + receiptActor + `",`, ``},
			"unknown member":           {`"row_version":2}`, `"row_version":2,"replayed":true}`},
			"case variant member":      {`"record_id"`, `"Record_ID"`},
			"zero row version":         {`"row_version":2`, `"row_version":0`},
			"fractional row version":   {`"row_version":2`, `"row_version":2.5`},
			"string row version":       {`"row_version":2`, `"row_version":"2"`},
			"tombstone without time":   {`"deleted_at":"2026-12-12T00:00:00.123456Z"`, `"deleted_at":null`},
			"restored with tombstone":  {`"deleted":true`, `"deleted":false`},
			"non-UTC tombstone time":   {`"deleted_at":"2026-12-12T00:00:00.123456Z"`, `"deleted_at":"2026-12-11T19:00:00.123456-05:00"`},
			"duplicate member":         {`"row_version":2}`, `"row_version":2,"row_version":2}`},
			"escaped duplicate member": {`"row_version":2}`, `"row_version":2,"\u0072ow_version":2}`},
		}
		for name, edit := range deleted {
			requireCorruptReceipt[DeleteRestoreReceipt](t, replaceOnce(t, name, deletedReceiptJSON, edit))
		}
		rolledBack := map[string][2]string{
			"malformed rollback change set": {`"rollback_change_set_id":"` + receiptChangeSet + `"`, `"rollback_change_set_id":"not-a-uuid"`},
			"null affected records":         {`["` + receiptRecord + `","` + receiptPeer + `"]`, `null`},
			"nil affected record":           {`["` + receiptRecord + `",`, `["` + uuid.Nil.String() + `",`},
			"target with a foreign member":  {`"kind":"change_set"}`, `"kind":"change_set","restore_to_revision_no":1}`},
			"target with an empty member":   {`"kind":"change_set"}`, `"kind":"change_set","history_entry_ref":""}`},
			"unknown target kind":           {`"kind":"change_set"}`, `"kind":"display_text"}`},
			"non-canonical target uuid":     {`{"change_set_id":"` + receiptTarget + `"`, `{"change_set_id":"{` + receiptTarget + `}"`},
			"duplicate target member":       {`"kind":"change_set"}`, `"kind":"change_set","kind":"change_set"}`},
		}
		for name, edit := range rolledBack {
			requireCorruptReceipt[RollbackReceipt](t, replaceOnce(t, name, rollbackReceiptJSON, edit))
		}
		// A free-text member is the one place an invalid escape could survive a
		// lax decode: it would become U+FFFD on both sides of the comparison.
		entryTarget := [2]string{`{"change_set_id":"` + receiptTarget + `","kind":"change_set"}`, `{"history_entry_ref":"entry-7","kind":"history_entry"}`}
		entryReceipt := replaceOnce(t, "history entry target", rollbackReceiptJSON, entryTarget)
		if _, err := decodeCommandReceipt[RollbackReceipt]([]byte(entryReceipt)); err != nil {
			t.Fatalf("history entry receipt does not replay: %v", err)
		}
		requireCorruptReceipt[RollbackReceipt](t, replaceOnce(t, "lone surrogate escape", entryReceipt, [2]string{`"entry-7"`, `"entry-7\ud800"`}))
		requireCorruptReceipt[RollbackReceipt](t, replaceOnce(t, "invalid UTF-8", entryReceipt, [2]string{`"entry-7"`, "\"entry-7\xff\""}))
		restored := `{"change_set_id":"` + receiptChangeSet + `","deleted":false,"deleted_at":null,"deleted_by_user_id":null,"incident_id":"` + receiptIncident + `","record_id":"` + receiptRecord + `","row_version":3}`
		if _, err := decodeCommandReceipt[DeleteRestoreReceipt]([]byte(restored)); err != nil {
			t.Fatalf("restore receipt does not replay: %v", err)
		}
		requireCorruptReceipt[DeleteRestoreReceipt](t, replaceOnce(t, "missing null member", restored, [2]string{`"deleted_at":null,`, ``}))
		requireCorruptReceipt[RollbackReceipt](t, withTarget(`{"kind":"row_restore","restore_to_revision_no":0}`))
		requireCorruptReceipt[RollbackReceipt](t, withTarget(`{"history_entry_ref":" ","kind":"history_entry"}`))
	})

	t.Run("an invalid receipt is never stored", func(t *testing.T) {
		if _, err := encodeCommandReceipt(DeleteRestoreReceipt{ChangeSetID: changeSet, IncidentID: incident, RecordID: record}); err == nil {
			t.Error("a delete receipt with row version 0 was encoded")
		}
		if _, err := encodeCommandReceipt(rollback(RollbackTarget{Kind: "change_set", ChangeSetID: "not-a-uuid"})); err == nil {
			t.Error("a rollback receipt with an invalid target was encoded")
		}
	})

	t.Run("the request hash keeps the target encoding", func(t *testing.T) {
		for target, member := range map[RollbackTarget]string{
			{Kind: "change_set", ChangeSetID: receiptTarget}:      `{"change_set_id":"` + receiptTarget + `","kind":"change_set"}`,
			{Kind: "history_entry", HistoryEntryRef: "entry-ref"}: `{"history_entry_ref":"entry-ref","kind":"history_entry"}`,
			{Kind: "row_restore", RestoreToRevisionNo: 4}:         `{"kind":"row_restore","restore_to_revision_no":4}`,
		} {
			want := sha256.Sum256([]byte(`{"base_row_version":2,"reason":null,"target":` + member + `}`))
			if got := RollbackRequestHash(RollbackRequest{BaseRowVersion: 2, ClientTxnID: "ignored", Target: target}); !bytes.Equal(got, want[:]) {
				t.Errorf("%s request hash changed", target.Kind)
			}
		}
	})
}

func requireReceiptContract[R commandReceipt](t *testing.T, schema *jsonschema.Schema, receipt R, want string) {
	t.Helper()
	encoded, err := encodeCommandReceipt(receipt)
	if err != nil || string(encoded) != want {
		t.Fatalf("receipt = %s, %v\nwant %s", encoded, err, want)
	}
	document, err := jsonschema.UnmarshalJSON(bytes.NewReader(encoded))
	if err != nil {
		t.Fatal(err)
	}
	if err := schema.Validate(document); err != nil {
		t.Fatalf("receipt %s violates the OpenAPI body: %v", encoded, err)
	}
	replayed, err := decodeCommandReceipt[R](encoded)
	if err != nil {
		t.Fatalf("receipt %s does not replay: %v", encoded, err)
	}
	if again, err := json.Marshal(replayed); err != nil || string(again) != want {
		t.Fatalf("replay = %s, %v\nwant %s", again, err, want)
	}
}

func requireCorruptReceipt[R commandReceipt](t *testing.T, stored string) {
	t.Helper()
	if receipt, err := decodeCommandReceipt[R]([]byte(stored)); err == nil {
		t.Errorf("corrupt receipt %q replayed as %#v", stored, receipt)
	}
}

func replaceOnce(t *testing.T, name string, document string, edit [2]string) string {
	t.Helper()
	if edit[0] == edit[1] || strings.Count(document, edit[0]) != 1 {
		t.Fatalf("%s: %q does not occur exactly once", name, edit[0])
	}
	return strings.Replace(document, edit[0], edit[1], 1)
}

// commandReceiptSchemas compiles the OpenAPI response bodies of the delete,
// restore and rollback routes.
func commandReceiptSchemas(t *testing.T) (deleteRestore *jsonschema.Schema, rollback *jsonschema.Schema) {
	t.Helper()
	document, err := jsonschema.UnmarshalJSON(strings.NewReader(contracttest.OpenAPIArtifactJSON(t)))
	if err != nil {
		t.Fatal(err)
	}
	compiler := jsonschema.NewCompiler()
	compiler.AssertFormat()
	const location = "https://openapi.invalid/cartulary.openapi.json"
	if err := compiler.AddResource(location, document); err != nil {
		t.Fatal(err)
	}
	compile := func(name string) *jsonschema.Schema {
		schema, err := compiler.Compile(location + "#/components/schemas/" + name)
		if err != nil {
			t.Fatalf("compile %s: %v", name, err)
		}
		return schema
	}
	return compile("RecordDeleteRestoreData"), compile("RecordRollbackData")
}
