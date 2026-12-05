package parties

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

// TestConcealedTargetsReturnErrPartyNotFound_Unit requires every concealed
// target to report ErrPartyNotFound, never a driver sentinel: a patch of a
// record that is not a Party, and conflict claims that name a record that is
// not a Party, another view, or a field Workbook cannot write.
func TestConcealedTargetsReturnErrPartyNotFound_Unit(t *testing.T) {
	t.Parallel()
	recordID := uuid.MustParse("55555555-5555-4555-8555-555555555555")
	facade := func(recordType string) *MutationFacade {
		dependencies := completeMutationDependencies()
		dependencies.RecordEnvelopes = classifiedEnvelope{recordType: recordType}
		facade, err := NewMutationContribution(beginningDB{}, conflicttokens.ConflictTokenCodec{}, dependencies)
		if err != nil {
			t.Fatalf("construct mutation facade: %v", err)
		}
		return facade
	}
	requireNotFound := func(t *testing.T, name string, err error) {
		t.Helper()
		if !errors.Is(err, ErrPartyNotFound) || errors.Is(err, pgx.ErrNoRows) {
			t.Fatalf("%s error = %v, want only %v", name, err, ErrPartyNotFound)
		}
	}

	_, err := facade("evidence").Patch(context.Background(), PatchCommand{
		RecordID:  recordID,
		Admission: PatchAdmission{admitted: true, operationID: workbookPatchOperation, baseRowVersion: 1, clientTxnID: "txn-concealed"},
	})
	requireNotFound(t, "patch of a non-Party record", err)

	for _, test := range []struct {
		name, recordType, viewSchemaID, fieldKey string
	}{
		{"conflict on a non-Party record", "evidence", ViewSchemaID, "party.display_name"},
		{"conflict claims for another view", "party", "cartulary.view.evidence.v1", "party.display_name"},
		{"conflict on a read-only field", "party", ViewSchemaID, "party.updated_at"},
		{"conflict on an unknown field", "party", ViewSchemaID, "party.unknown"},
	} {
		_, err := facade(test.recordType).loadConflictTarget(context.Background(), nil, conflicttokens.Command{
			RecordID: recordID,
			Claims:   conflicttokens.ConflictTokenClaims{ViewSchemaID: test.viewSchemaID, FieldKey: test.fieldKey},
		})
		requireNotFound(t, test.name, err)
	}
}

// classifiedEnvelope classifies every target as an open record of one type.
type classifiedEnvelope struct {
	compositionOperations
	recordType string
}

func (e classifiedEnvelope) ClassifyTargetTx(_ context.Context, _ pgx.Tx, recordID uuid.UUID, _ records.TargetLock) (recordenvelope.Envelope, error) {
	return recordenvelope.Envelope{RecordID: recordID, RecordType: e.recordType, IncidentID: uuid.New(), RowVersion: 1}, nil
}

// beginningDB opens a transaction that only rolls back.
type beginningDB struct{ compositionDB }

func (beginningDB) BeginTx(context.Context, pgx.TxOptions) (pgx.Tx, error) {
	return rollbackOnlyTx{}, nil
}

type rollbackOnlyTx struct{ pgx.Tx }

func (rollbackOnlyTx) Rollback(context.Context) error { return nil }

var _ dbport.DB = beginningDB{}
