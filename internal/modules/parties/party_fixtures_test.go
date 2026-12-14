package parties_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

type partyFieldValue struct{ Text *string }

type partyCreateRequest struct {
	ViewSchemaID string
	ClientTxnID  string
	Values       map[string]partyFieldValue
}

type partyPatchRequest struct {
	ViewSchemaID   string
	BaseRowVersion int64
	ClientTxnID    string
	Changes        []partyPatchChange
}

type partyPatchChange struct {
	FieldKey string
	Value    *partyFieldValue
}

func textChange(value string) partyFieldValue {
	return partyFieldValue{Text: &value}
}

func fieldValuePointer(value partyFieldValue) *partyFieldValue { return &value }

func createPartyRow(
	ctx context.Context,
	owner *parties.MutationFacade,
	actor authn.UserRecord,
	incidentID uuid.UUID,
	request partyCreateRequest,
	requestID string,
	now time.Time,
) (parties.MutationResult, error) {
	admission, err := admitPartyCreateRequest(request)
	if err != nil {
		return parties.MutationResult{}, err
	}
	return owner.Create(ctx, parties.CreateCommand{
		ActorUserID: actor.ID, IncidentID: incidentID, Admission: admission, RequestID: requestID,
		Now: now,
	})
}

func admitPartyCreateRequest(request partyCreateRequest) (parties.CreateAdmission, error) {
	payload := map[string]any{"client_txn_id": request.ClientTxnID}
	for fieldKey, value := range request.Values {
		payload[fieldKey] = value.Text
	}
	encoded, err := json.Marshal(payload)
	if err != nil {
		return parties.CreateAdmission{}, fmt.Errorf("marshal Party create request: %w", err)
	}
	admission, apiErr := parties.AdmitCreateJSON(testMembers(string(encoded)))
	if apiErr != nil {
		return parties.CreateAdmission{}, fmt.Errorf("admit Party create request: %s", apiErr.ReasonCode)
	}
	return admission, nil
}

func admitPartyPatchRequest(request partyPatchRequest) (parties.PatchAdmission, error) {
	changes := make([]map[string]any, 0, len(request.Changes))
	for _, change := range request.Changes {
		var value any
		if change.Value != nil {
			value = change.Value.Text
		}
		changes = append(changes, map[string]any{"field_key": change.FieldKey, "value": value})
	}
	encoded, err := json.Marshal(map[string]any{
		"view_schema_id":   request.ViewSchemaID,
		"base_row_version": request.BaseRowVersion,
		"client_txn_id":    request.ClientTxnID,
		"changes":          changes,
	})
	if err != nil {
		return parties.PatchAdmission{}, fmt.Errorf("marshal Party patch request: %w", err)
	}
	admission, apiErr := parties.AdmitPatchJSON(testMembers(string(encoded)))
	if apiErr != nil {
		return parties.PatchAdmission{}, fmt.Errorf("admit Party patch request: %s", apiErr.ReasonCode)
	}
	return admission, nil
}

// softDeletePartyAtVersion deletes a Party through the Revisions command
// service, as the Workbook delete route does.
func softDeletePartyAtVersion(t testing.TB, harness *storesupport.StoreHarness, actor authn.UserRecord, recordID uuid.UUID, baseRowVersion int64, clientTxnID string, deletedAt time.Time) {
	t.Helper()
	request := revisions.DeleteRestoreRequest{BaseRowVersion: baseRowVersion, ClientTxnID: clientTxnID}
	if _, err := partyDeleteRestore(t, harness, deletedAt).SoftDeleteRecord(context.Background(), deleteRestoreCommand(actor, recordID, request)); err != nil {
		t.Fatalf("soft-delete party %s: %v", recordID, err)
	}
}

// restorePartyAtVersion restores a deleted Party through the Revisions command
// service and returns its refusal, if any.
func restorePartyAtVersion(t testing.TB, harness *storesupport.StoreHarness, actor authn.UserRecord, recordID uuid.UUID, baseRowVersion int64, clientTxnID string, restoredAt time.Time) error {
	t.Helper()
	request := revisions.DeleteRestoreRequest{BaseRowVersion: baseRowVersion, ClientTxnID: clientTxnID}
	_, err := partyDeleteRestore(t, harness, restoredAt).RestoreRecord(context.Background(), deleteRestoreCommand(actor, recordID, request))
	return err
}

func partyDeleteRestore(t testing.TB, harness *storesupport.StoreHarness, now time.Time) *revisions.CommandService {
	t.Helper()
	composition := revisionsupport.MustComposition(t)
	projections, err := projectionassembly.Build(harness.DB)
	if err != nil {
		t.Fatalf("compose Projections: %v", err)
	}
	service, err := composition.Runtime.NewCommandService(
		harness.DB,
		harness.DB,
		partyTestAttributionResolver{},
		projections.RevisionRows(),
		projections.RevisionLiveRecords(),
		func() time.Time { return now },
		composition.RecordChanges,
	)
	if err != nil {
		t.Fatalf("compose revisions command service: %v", err)
	}
	return service
}

func deleteRestoreCommand(actor authn.UserRecord, recordID uuid.UUID, request revisions.DeleteRestoreRequest) revisions.DeleteRestoreCommand {
	return revisions.DeleteRestoreCommand{
		Actor:       revisions.NewActorID(actor.ID),
		RecordID:    recordID,
		Request:     request,
		RequestHash: revisions.DeleteRestoreRequestHash(request),
		RequestID:   "req-" + request.ClientTxnID,
	}
}

// partyTestAttributionResolver answers for imported history, which these
// tests never restore.
type partyTestAttributionResolver struct{}

func (partyTestAttributionResolver) ResolvePortableSourceActors(context.Context, incidentportability.Queryer, uuid.UUID, string, string, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func (partyTestAttributionResolver) ResolveImportedHistoryActorsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, []string) (map[string]string, error) {
	return nil, nil
}
