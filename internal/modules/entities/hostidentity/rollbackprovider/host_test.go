package rollbackprovider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity/deleterestore"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
	"github.com/JochiRaider/cartulary/internal/platform/fieldnorm"
)

// entityRowCase is what the Host and Identity providers differ in: the shape
// half of the record type's snapshot admission, the text members its restore
// statement assigns in order, and the members that carry identifier claims.
type entityRowCase struct {
	recordType  string
	admit       rollbackcontract.SnapshotAdmission
	textMembers []string
	identifiers []string
	provider    func(rollbackcontract.SnapshotAdmission) entityRowProvider
}

type entityRowProvider interface {
	rollbackcontract.RowSourceProvider
	rollbackcontract.ReferenceClosureProvider
}

func hostRowCase() entityRowCase {
	return entityRowCase{
		recordType: "host", admit: deleterestore.ValidateHostSnapshotSource,
		textMembers: []string{"display_name", "hostname", "aad_device_id", "fqdn", "host_state", "location", "os_platform", "business_owner", "criticality", "containment_status"},
		identifiers: []string{"aad_device_id", "fqdn", "hostname"},
		provider:    func(admit rollbackcontract.SnapshotAdmission) entityRowProvider { return NewHostProvider(admit) },
	}
}

func identityRowCase() entityRowCase {
	return entityRowCase{
		recordType: "identity", admit: deleterestore.ValidateIdentitySnapshotSource,
		textMembers: []string{"display_name", "upn", "email", "sam_account_name", "aad_object_id", "sid", "privilege_level", "mfa_state", "reset_status", "identity_state"},
		identifiers: []string{"aad_object_id", "sid", "upn", "email", "sam_account_name"},
		provider:    func(admit rollbackcontract.SnapshotAdmission) entityRowProvider { return NewIdentityProvider(admit) },
	}
}

// retained returns a retained value of the record whose source holds every
// member of the row, each text member with a value of its own, after edit
// has changed it.
func (c entityRowCase) retained(recordID uuid.UUID, edit func(source map[string]any)) map[string]any {
	const incidentID, actorID = "00000000-0000-4000-8000-0000000000a1", "00000000-0000-4000-8000-0000000000a2"
	source := map[string]any{
		"record_id": recordID.String(), "incident_id": incidentID,
		"entity_origin": "manual", "seed_entity_mention_id": nil, "merged_into_record_id": nil,
		"row_version": json.Number("3"), "created_at": "2026-11-11T12:00:00Z", "updated_at": "2026-11-11T12:05:00Z",
		"created_by_user_id": actorID, "updated_by_user_id": actorID,
	}
	for _, member := range c.textMembers {
		source[member] = "retained " + member
	}
	source[c.recordType+"_state"] = "canonical"
	if edit != nil {
		edit(source)
	}
	return map[string]any{
		"snapshot_schema_id": "cartulary.revisions.snapshot." + c.recordType + ".v1",
		"record":             map[string]any{"record_id": recordID.String(), "incident_id": incidentID, "record_type": c.recordType},
		"source":             source,
	}
}

func TestHostSourceForRollbackValue(t *testing.T) {
	t.Parallel()
	assertEntityRowProvider(t, hostRowCase())
}

// assertEntityRowProvider holds a provider to the contract of a retained row:
// it restores the complete source that admission accepts, whole, and refuses
// every other value before it reads or writes.
func assertEntityRowProvider(t *testing.T, c entityRowCase) {
	t.Helper()
	t.Run("only an admitted complete source is restorable", func(t *testing.T) { assertEntitySourceAdmission(t, c) })
	t.Run("restore assigns every member", func(t *testing.T) { assertEntityRestoreWritesWholeRow(t, c) })
	t.Run("restore refuses before it writes", func(t *testing.T) { assertEntityRestoreRefusals(t, c) })
	t.Run("reference closure follows the restored state", func(t *testing.T) { assertEntityReferenceClosure(t, c) })
	t.Run("claims follow the restored identifiers", func(t *testing.T) { assertEntityClaimTuples(t, c) })
}

func assertEntitySourceAdmission(t *testing.T, c entityRowCase) {
	t.Helper()
	recordID := uuid.New()
	provider := c.provider(c.admit)
	complete := c.retained(recordID, nil)
	if err := provider.ValidateRollbackValue(complete); err != nil {
		t.Fatalf("a complete source is refused: %v", err)
	}
	nullable := c.retained(recordID, func(source map[string]any) {
		for _, member := range c.textMembers {
			if member != "display_name" && member != c.recordType+"_state" {
				source[member] = nil
			}
		}
	})
	if err := provider.ValidateRollbackValue(nullable); err != nil {
		t.Fatalf("a complete source with every nullable member null is refused: %v", err)
	}
	refuse := func(name string, value map[string]any) {
		t.Helper()
		if err := provider.ValidateRollbackValue(value); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
			t.Errorf("%s: error=%v, want not reversible", name, err)
		}
	}
	for member := range complete["source"].(map[string]any) {
		refuse("a source without "+member, c.retained(recordID, func(source map[string]any) { delete(source, member) }))
	}
	refuse("a member the row does not have", c.retained(recordID, func(source map[string]any) { source["unknown"] = "x" }))
	refuse("a state of the wrong kind", c.retained(recordID, func(source map[string]any) { source[c.recordType+"_state"] = 7 }))
	for _, invalid := range []any{"", " ", "not-a-uuid", uuid.Nil.String(), 7, false, []any{}, map[string]any{}} {
		refuse("a merge target that is no record", c.retained(recordID, func(source map[string]any) { source["merged_into_record_id"] = invalid }))
	}
	refuse("a value without a record", map[string]any{"source": complete["source"]})
	refuse("a value without a source", map[string]any{"record": complete["record"]})
	refuse("a source that is no object", map[string]any{"record": complete["record"], "source": []any{}})
	refuse("a row outside a retained value", complete["source"].(map[string]any))
	refuse("no value", nil)
	// What admission refuses is not restorable, whatever its reason, and a
	// provider without admission restores nothing.
	denied := errors.New("admission refused")
	if err := c.provider(func(_, _ map[string]any) error { return denied }).ValidateRollbackValue(complete); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Errorf("a value that admission refuses: error=%v, want not reversible", err)
	}
	if err := c.provider(nil).ValidateRollbackValue(complete); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Errorf("a provider without admission: error=%v, want not reversible", err)
	}
}

func assertEntityRestoreWritesWholeRow(t *testing.T, c entityRowCase) {
	t.Helper()
	first, second, target, actor := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 11, 12, 9, 0, 0, 0, time.UTC)
	requests := []rollbackcontract.RestoreRequest{
		{RecordID: first, ActorUserID: actor, Now: now, NextRowVersion: 7, RetainedValue: c.retained(first, func(source map[string]any) {
			for _, member := range c.textMembers {
				if member != "display_name" && member != c.recordType+"_state" {
					source[member] = nil
				}
			}
		})},
		{RecordID: second, ActorUserID: actor, Now: now, NextRowVersion: 4, RetainedValue: c.retained(second, func(source map[string]any) {
			source[c.recordType+"_state"], source["merged_into_record_id"] = "merged", target.String()
		})},
	}
	tx := &entityRowTx{}
	if err := c.provider(c.admit).RestoreRowsTx(context.Background(), tx, requests); err != nil {
		t.Fatalf("restore: %v", err)
	}
	if tx.reads != 0 || len(tx.writes) != 1 {
		t.Fatalf("restore made %d reads and %d writes, want one write", tx.reads, len(tx.writes))
	}
	// One parameter per column: the record, each text member, the merge
	// target, and the new version, clock and actor. Nothing says which
	// members to keep, because none is kept.
	want := [][]any{{first, second}}
	for _, member := range c.textMembers {
		var firstValue any
		if member == "display_name" {
			firstValue = "retained display_name"
		} else if member == c.recordType+"_state" {
			firstValue = "canonical"
		}
		secondValue := any("retained " + member)
		if member == c.recordType+"_state" {
			secondValue = "merged"
		}
		want = append(want, []any{firstValue, secondValue})
	}
	want = append(want, []any{(*uuid.UUID)(nil), &target}, []any{int64(7), int64(4)}, []any{now, now}, []any{actor, actor})
	got := tx.writes[0]
	if len(got) != len(want) {
		t.Fatalf("restore bound %d parameters, want %d", len(got), len(want))
	}
	for index := range want {
		if !reflect.DeepEqual(got[index], want[index]) {
			t.Errorf("parameter %d = %#v, want %#v", index+1, got[index], want[index])
		}
	}
}

func assertEntityRestoreRefusals(t *testing.T, c entityRowCase) {
	t.Helper()
	recordID := uuid.New()
	writeFailure := errors.New("write failed")
	request := func(value map[string]any) []rollbackcontract.RestoreRequest {
		return []rollbackcontract.RestoreRequest{{RecordID: recordID, ActorUserID: uuid.New(), Now: time.Now(), NextRowVersion: 2, RetainedValue: value}}
	}
	for _, tc := range []struct {
		name     string
		value    map[string]any
		tag      string
		writeErr error
		want     error
		writes   int
	}{
		{"a complete source", c.retained(recordID, nil), "UPDATE 1", nil, nil, 1},
		{"no source row", c.retained(recordID, nil), "UPDATE 0", nil, rollbackcontract.ErrTargetNotFound, 1},
		{"write failure", c.retained(recordID, nil), "", writeFailure, writeFailure, 1},
		{"a source without its state", c.retained(recordID, func(source map[string]any) { delete(source, c.recordType+"_state") }), "UPDATE 1", nil, rollbackcontract.ErrTargetNotReversible, 0},
		{"a source without its merge target", c.retained(recordID, func(source map[string]any) { delete(source, "merged_into_record_id") }), "UPDATE 1", nil, rollbackcontract.ErrTargetNotReversible, 0},
		{"a source with one member only", map[string]any{"record": c.retained(recordID, nil)["record"], "source": map[string]any{"display_name": "Preserved"}}, "UPDATE 1", nil, rollbackcontract.ErrTargetNotReversible, 0},
		{"the source of another record", c.retained(uuid.New(), nil), "UPDATE 1", nil, rollbackcontract.ErrTargetNotReversible, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := &entityRowTx{tag: tc.tag, writeErr: tc.writeErr}
			if err := c.provider(c.admit).RestoreRowsTx(context.Background(), tx, request(tc.value)); !errors.Is(err, tc.want) {
				t.Fatalf("restore error=%v, want %v", err, tc.want)
			}
			if tx.reads != 0 || len(tx.writes) != tc.writes {
				t.Fatalf("reads=%d writes=%d, want no read and %d writes", tx.reads, len(tx.writes), tc.writes)
			}
		})
	}
	// One refused request refuses the whole call before anything is written.
	tx := &entityRowTx{}
	both := append(request(c.retained(recordID, nil)), request(c.retained(recordID, func(source map[string]any) { delete(source, "display_name") }))...)
	if err := c.provider(c.admit).RestoreRowsTx(context.Background(), tx, both); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) || len(tx.writes) != 0 {
		t.Fatalf("a call with one refused request: error=%v writes=%d", err, len(tx.writes))
	}
}

// assertEntityReferenceClosure checks that an entity admits no live reference
// exactly when it is merged once the rollback is applied: by the state of its
// retained source when the rollback restores its row, and by its stored state
// otherwise.
func assertEntityReferenceClosure(t *testing.T, c entityRowCase) {
	t.Helper()
	recordID, target := uuid.New(), uuid.MustParse("00000000-0000-4000-8000-000000000123")
	stateKey := c.recordType + "_state"
	readFailure := errors.New("state read failed")
	merged := c.retained(recordID, func(source map[string]any) {
		source[stateKey], source["merged_into_record_id"] = "merged", target.String()
	})
	for _, tc := range []struct {
		name     string
		stored   string
		retained map[string]any
		read     error
		closed   bool
		want     error
	}{
		{"stored merged, not restored", "merged", nil, nil, true, nil},
		{"stored canonical, not restored", "canonical", nil, nil, false, nil},
		{"stored stub, not restored", "stub", nil, nil, false, nil},
		{"restored out of merged", "merged", c.retained(recordID, nil), nil, false, nil},
		{"restored into merged", "canonical", merged, nil, true, nil},
		{"a retained source without its state", "merged", c.retained(recordID, func(source map[string]any) { delete(source, stateKey) }), nil, false, rollbackcontract.ErrTargetNotReversible},
		{"a retained source with one member only", "canonical", map[string]any{"record": merged["record"], "source": map[string]any{"display_name": "Preserved"}}, nil, false, rollbackcontract.ErrTargetNotReversible},
		{"a retained value without a source", "canonical", map[string]any{"cells": map[string]any{}}, nil, false, rollbackcontract.ErrTargetNotReversible},
		{"a retained state of the wrong kind", "canonical", c.retained(recordID, func(source map[string]any) { source[stateKey] = 7 }), nil, false, rollbackcontract.ErrTargetNotReversible},
		{"no source row", "", nil, pgx.ErrNoRows, false, nil},
		{"no source row, restored into merged", "", merged, pgx.ErrNoRows, false, nil},
		{"read failure", "", nil, readFailure, false, readFailure},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tx := &entityRowTx{state: tc.stored, readErr: tc.read}
			closed, err := c.provider(c.admit).ClosedToLiveReferencesTx(context.Background(), tx, []rollbackcontract.ReferenceClosureRecord{{RecordID: recordID, RetainedValue: tc.retained}})
			if !errors.Is(err, tc.want) {
				t.Fatalf("closure error=%v, want %v", err, tc.want)
			}
			if got := len(closed) == 1 && closed[0] == recordID; got != tc.closed || len(closed) > 1 {
				t.Fatalf("closed=%v, want closed=%v", closed, tc.closed)
			}
			if len(tx.writes) != 0 {
				t.Fatalf("the closure read wrote %d times", len(tx.writes))
			}
		})
	}
}

// assertEntityClaimTuples checks which identifier claims a record holds once
// a rollback is applied: those of its retained source when the rollback
// restores its row, so an identifier the source holds as null is released,
// and its stored identifiers otherwise.
func assertEntityClaimTuples(t *testing.T, c entityRowCase) {
	t.Helper()
	recordID := uuid.New()
	kept, cleared := c.identifiers[0], c.identifiers[1]
	storedKept, storedCleared := "Stored-"+kept, "Stored-"+cleared
	current := map[uuid.UUID]map[string]*string{recordID: {}}
	for _, identifier := range c.identifiers {
		current[recordID][identifier] = nil
	}
	current[recordID][kept], current[recordID][cleared] = &storedKept, &storedCleared
	preserved := map[uuid.UUID][]claimTuple{recordID: {{identifierType: kept, normalizedValue: "preserved"}}}
	retained := c.retained(recordID, func(source map[string]any) {
		for _, identifier := range c.identifiers {
			source[identifier] = nil
		}
		source[kept] = "Retained-" + kept
	})
	tuplesOf := func(record rollbackcontract.IdentifierClaimRestoreRecord) ([]claimTuple, error) {
		tuples := map[claimTuple]struct{}{}
		err := addRollbackIdentifierTuples(tuples, c.admit, record, current, preserved)
		result := make([]claimTuple, 0, len(tuples))
		for tuple := range tuples {
			result = append(result, tuple)
		}
		slices.SortFunc(result, compareClaimTuples)
		return result, err
	}
	// The expected claim is the production normal form of the value the
	// record is expected to hold; which value that is, is what is checked.
	normalized := func(identifierType, raw string) claimTuple {
		t.Helper()
		value, valid := fieldnorm.NormalizeIdentifier(identifierType, raw)
		if !valid {
			t.Fatalf("fixture: %s %q has no normal form", identifierType, raw)
		}
		return claimTuple{identifierType: identifierType, normalizedValue: value}
	}
	sorted := func(tuples ...claimTuple) []claimTuple {
		slices.SortFunc(tuples, compareClaimTuples)
		return tuples
	}
	got, err := tuplesOf(rollbackcontract.IdentifierClaimRestoreRecord{RecordID: recordID})
	if want := sorted(normalized(kept, storedKept), normalized(cleared, storedCleared), preserved[recordID][0]); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("a record that is not restored claims %v (error=%v), want its stored identifiers %v", got, err, want)
	}
	got, err = tuplesOf(rollbackcontract.IdentifierClaimRestoreRecord{RecordID: recordID, RetainedValue: retained})
	if want := sorted(normalized(kept, "Retained-"+kept), preserved[recordID][0]); err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("a restored record claims %v (error=%v), want its retained identifiers %v", got, err, want)
	}
	sparse := c.retained(recordID, func(source map[string]any) { delete(source, cleared) })
	if got, err := tuplesOf(rollbackcontract.IdentifierClaimRestoreRecord{RecordID: recordID, RetainedValue: sparse}); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) || len(got) != 0 {
		t.Fatalf("a retained source without %s: tuples=%v error=%v, want not reversible", cleared, got, err)
	}
	if _, err := tuplesOf(rollbackcontract.IdentifierClaimRestoreRecord{RecordID: uuid.New(), RetainedValue: retained}); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("a record without a source row: error=%v, want no rows", err)
	}
}

// entityRowTx answers the state read of a reference closure with the
// configured state for the requested record, no row when readErr is
// pgx.ErrNoRows, or readErr; and it keeps the parameters of every write,
// which it answers with tag or writeErr.
type entityRowTx struct {
	pgx.Tx
	state    string
	readErr  error
	tag      string
	writeErr error
	reads    int
	writes   [][]any
}

func (tx *entityRowTx) Query(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
	tx.reads++
	if tx.readErr != nil && !errors.Is(tx.readErr, pgx.ErrNoRows) {
		return nil, tx.readErr
	}
	rows := &entityStateRows{state: tx.state}
	if tx.readErr == nil {
		rows.recordID, rows.remaining = args[0].([]uuid.UUID)[0], 1
	}
	return rows, nil
}

func (tx *entityRowTx) Exec(_ context.Context, _ string, args ...any) (pgconn.CommandTag, error) {
	tx.writes = append(tx.writes, args)
	if tx.writeErr != nil {
		return pgconn.CommandTag{}, tx.writeErr
	}
	tag := tx.tag
	if tag == "" {
		tag = fmt.Sprintf("UPDATE %d", len(args[0].([]any)))
	}
	return pgconn.NewCommandTag(tag), nil
}

type entityStateRows struct {
	pgx.Rows
	recordID  uuid.UUID
	state     string
	remaining int
}

func (rows *entityStateRows) Next() bool {
	if rows.remaining == 0 {
		return false
	}
	rows.remaining--
	return true
}

func (rows *entityStateRows) Scan(dest ...any) error {
	*dest[0].(*uuid.UUID), *dest[1].(*string) = rows.recordID, rows.state
	return nil
}

func (rows *entityStateRows) Close()     {}
func (rows *entityStateRows) Err() error { return nil }
