package parties_test

import (
	"context"
	"database/sql"
	"fmt"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookroutetest"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func TestPartyReferenceTargetsRequireSameIncidentActiveParties_Integration(t *testing.T) {
	harness := storesupport.StartStore(t, "workbook_interaction-u-9-11-party-refs")
	store := workbooksupport.NewWorkbookCatalog(harness.DB, conflicttest.NewCodec("workbook"))
	evidenceOwner := workbooksupport.NewEvidenceMutationOwner(harness.DB, conflicttest.NewCodec("workbook"))
	partyOwner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "u911@example.test", DisplayName: "U911 Party Refs"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-u-9-11-incident", "IR-U911", "Workbook inspector party-storage")
	otherIncident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-workbook_interaction-u-9-11-other-incident", "IR-U911B", "Workbook inspector party-storage Other")

	activeParty := mustCreatePartyFor(t, partyOwner, actor, incident.ID, "txn-workbook_interaction-u-9-11-active-party", "Active Party")
	foreignParty := mustCreatePartyFor(t, partyOwner, actor, otherIncident.ID, "txn-workbook_interaction-u-9-11-foreign-party", "Foreign Party")
	deletedParty := mustCreatePartyFor(t, partyOwner, actor, incident.ID, "txn-workbook_interaction-u-9-11-deleted-party", "Deleted Party")
	envelopetest.SoftDeleteRecord(t, harness.DB, envelopetest.Tombstone{RecordID: deletedParty, DeletedBy: actor.ID, At: time.Date(2026, 5, 18, 13, 0, 0, 0, time.UTC)})
	wrongType := mustCreateEvidenceFor(t, evidenceOwner, actor, incident.ID, "txn-workbook_interaction-u-9-11-wrong-type-evidence", "Wrong type evidence")

	for _, tc := range []struct {
		name         string
		recordType   string
		viewSchemaID string
		recordID     uuid.UUID
		baseVersion  int64
		fieldKey     string
	}{
		{
			name:         "collector",
			recordType:   "evidence",
			viewSchemaID: evidence.ViewSchemaID,
			recordID:     mustCreateEvidenceFor(t, evidenceOwner, actor, incident.ID, "txn-workbook_interaction-u-9-11-collector-evidence", "Collector party ref"),
			baseVersion:  1,
			fieldKey:     "evidence.collector_party_id",
		},
		{
			name:         "source",
			recordType:   "evidence",
			viewSchemaID: evidence.ViewSchemaID,
			recordID:     mustCreateEvidenceFor(t, evidenceOwner, actor, incident.ID, "txn-workbook_interaction-u-9-11-source-evidence", "Source party ref"),
			baseVersion:  1,
			fieldKey:     "evidence.source_party_id",
		},
		{
			name:         "requester",
			recordType:   "task_request",
			viewSchemaID: tasksdecisions.TaskRequestsViewSchemaID,
			recordID:     mustCreateTaskFor(t, store, actor, incident.ID, "txn-workbook_interaction-u-9-11-requester-task", "Requester party ref"),
			baseVersion:  1,
			fieldKey:     "task.requester_party_id",
		},
	} {
		linked := mustPatchPartyRefFor(t, store, actor, tc.recordID, tc.recordType, tc.viewSchemaID, tc.baseVersion, tc.fieldKey, &activeParty, "txn-workbook_interaction-u-9-11-"+tc.name+"-link-active")
		requirePartyReferenceCellValue(t, linked, tc.fieldKey, activeParty.String())

		linkedVersion := mustRowVersion(t, linked)
		cleared := mustPatchPartyRefFor(t, store, actor, tc.recordID, tc.recordType, tc.viewSchemaID, linkedVersion, tc.fieldKey, nil, "txn-workbook_interaction-u-9-11-"+tc.name+"-clear")
		requirePartyReferenceCellValue(t, cleared, tc.fieldKey, nil)
		clearVersion := mustRowVersion(t, cleared)

		for _, invalid := range []struct {
			name string
			id   uuid.UUID
		}{
			{name: "foreign", id: foreignParty},
			{name: "deleted", id: deletedParty},
			{name: "wrong-type", id: wrongType},
			{name: "deployment-user", id: actor.ID},
		} {
			outcome, err := patchPartyRefResultFor(t, store, actor, tc.recordID, tc.recordType, tc.viewSchemaID, clearVersion, tc.fieldKey, &invalid.id, "txn-workbook_interaction-u-9-11-"+tc.name+"-"+invalid.name)
			if err != nil {
				t.Fatalf("patch operational failure: %v", err)
			}
			if err := outcome.Validate(); err != nil {
				t.Fatalf("invalid mutation outcome: %v", err)
			}
			failure, ok := outcome.Failure()
			if !ok {
				t.Fatal("expected rejected party reference")
			}
			field, reason, ok := failure.InvalidPayloadDetail()
			if !ok {
				t.Fatalf("expected invalid payload failure: %#v", failure)
			}
			if field != tc.fieldKey || reason != mutationreason.InvalidValue {
				t.Fatalf("%s %s: unexpected validation details: field=%q reason=%q", tc.name, invalid.name, field, reason)
			}
			value, version := mustLoadPartyRefState(t, harness.DB, tc.recordID, tc.fieldKey)
			if value != nil {
				t.Fatalf("%s %s invalid write changed %s: got %#v want nil", tc.name, invalid.name, tc.fieldKey, value)
			}
			if got := version; got != clearVersion {
				t.Fatalf("%s %s invalid write changed row version: got %d want %d", tc.name, invalid.name, got, clearVersion)
			}
		}
	}
}

func mustCreatePartyFor(t testing.TB, owner *parties.MutationFacade, actor authn.UserRecord, incidentID uuid.UUID, clientTxnID string, displayName string) uuid.UUID {
	t.Helper()
	admission, apiErr := parties.AdmitCreateJSON(testMembers(fmt.Sprintf(
		`{"client_txn_id":%q,"party.display_name":%q,"party.party_kind":"organization"}`,
		clientTxnID,
		displayName,
	)))
	if apiErr != nil {
		t.Fatalf("admit party %s: %#v", clientTxnID, apiErr)
	}
	result, err := owner.Create(context.Background(), parties.CreateCommand{
		ActorUserID: actor.ID, IncidentID: incidentID, Admission: admission, RequestID: "req-" + clientTxnID,
		Now: time.Date(2026, 5, 18, 12, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create party %s: %v", clientTxnID, err)
	}
	return result.RecordID
}

func mustCreateEvidenceFor(t testing.TB, owner evidence.MutationContribution, actor authn.UserRecord, incidentID uuid.UUID, clientTxnID string, title string) uuid.UUID {
	t.Helper()
	request, admissionFailure := evidence.AdmitCreateJSON(testMembers(fmt.Sprintf(
		`{"client_txn_id":%q,"evidence.title":%q}`,
		clientTxnID,
		title,
	)))
	if admissionFailure != nil {
		t.Fatalf("admit evidence %s: %#v", clientTxnID, admissionFailure)
	}
	result, err := owner.Create(context.Background(), evidence.CreateCommand{
		ActorUserID: actor.ID, IncidentID: incidentID, Admission: request,
		RequestID: "req-" + clientTxnID, Now: time.Date(2026, 5, 18, 12, 1, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create evidence %s: %v", clientTxnID, err)
	}
	return result.RecordID
}

func mustCreateTaskFor(t testing.TB, store *workbook.WorkbookContributionCatalog, actor authn.UserRecord, incidentID uuid.UUID, clientTxnID string, title string) uuid.UUID {
	t.Helper()
	createOutcome1, err := workbookroutetest.CreateWorkbookRow(store, context.Background(), workbook.CreateCommand{Actor: actor, IncidentID: incidentID, ViewSchemaID: tasksdecisions.TaskRequestsViewSchemaID, RequestID: "req-" + clientTxnID, Now: time.Date(2026, 5, 18, 12, 2, 0, 0, time.UTC)}, httptestx.JSONReader(t, map[string]any{"client_txn_id": clientTxnID,
		"task.title":     title,
		"task.task_kind": "request"}))
	result := workbookroutetest.RequireMutationResult(t, createOutcome1, err)
	return result.RecordID
}

func mustPatchPartyRefFor(t testing.TB, store *workbook.WorkbookContributionCatalog, actor authn.UserRecord, recordID uuid.UUID, recordType string, viewSchemaID string, baseRowVersion int64, fieldKey string, partyID *uuid.UUID, clientTxnID string) map[string]any {
	t.Helper()
	outcome, err := patchPartyRefResultFor(t, store, actor, recordID, recordType, viewSchemaID, baseRowVersion, fieldKey, partyID, clientTxnID)
	result := workbookroutetest.RequireMutationResult(t, outcome, err)
	return result.Payload["row"].(map[string]any)
}

func patchPartyRefResultFor(t testing.TB, store *workbook.WorkbookContributionCatalog, actor authn.UserRecord, recordID uuid.UUID, recordType string, viewSchemaID string, baseRowVersion int64, fieldKey string, partyID *uuid.UUID, clientTxnID string) (workbook.MutationOutcome, error) {
	return workbookroutetest.PatchWorkbookRow(store, context.Background(), workbook.PatchCommand{
		Actor: actor, RecordID: recordID, AuthoritativeRecordType: recordType,
		RequestID: "req-" + clientTxnID, Now: time.Date(2026, 5, 18, 12, 3, 0, 0, time.UTC),
	}, httptestx.JSONReader(t, map[string]any{
		"view_schema_id": viewSchemaID, "base_row_version": baseRowVersion, "client_txn_id": clientTxnID,
		"changes": []map[string]any{{"field_key": fieldKey, "value": partyID}},
	}))
}

func mustLoadPartyRefState(t testing.TB, db dbport.DB, recordID uuid.UUID, fieldKey string) (any, int64) {
	t.Helper()
	table, column := u911TableColumn(t, fieldKey)
	var (
		value      sql.NullString
		rowVersion int64
	)
	query := fmt.Sprintf(`
SELECT %s::text, r.row_version
  FROM %s s
  JOIN records r ON r.record_id = s.record_id
 WHERE s.record_id = $1
`, column, table)
	if err := db.QueryRow(context.Background(), query, recordID).Scan(&value, &rowVersion); err != nil {
		t.Fatalf("load %s state: %v", fieldKey, err)
	}
	if !value.Valid {
		return nil, rowVersion
	}
	return value.String, rowVersion
}

func u911TableColumn(t testing.TB, fieldKey string) (string, string) {
	t.Helper()
	switch fieldKey {
	case "evidence.collector_party_id":
		return "evidence", "collector_party_id"
	case "evidence.source_party_id":
		return "evidence", "source_party_id"
	case "task.requester_party_id":
		return "task_requests", "requester_party_id"
	default:
		t.Fatalf("unsupported field key %s", fieldKey)
		return "", ""
	}
}

func requirePartyReferenceCellValue(t testing.TB, row map[string]any, fieldKey string, want any) {
	t.Helper()
	got := row["cells"].(map[string]any)[fieldKey].(map[string]any)["value"]
	if got != want {
		t.Fatalf("unexpected %s value: got %#v want %#v", fieldKey, got, want)
	}
}

func mustRowVersion(t testing.TB, row map[string]any) int64 {
	t.Helper()
	switch value := row["row_version"].(type) {
	case int64:
		return value
	case int:
		return int64(value)
	case int32:
		return int64(value)
	case float64:
		return int64(value)
	default:
		t.Fatalf("unexpected row_version type %T", value)
		return 0
	}
}
