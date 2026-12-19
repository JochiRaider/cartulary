package runtime_test

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	assessmenttest "github.com/JochiRaider/cartulary/internal/modules/assessments/testsupport"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	authflowtest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/flowtest"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/evidence"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	incidentstoretest "github.com/JochiRaider/cartulary/internal/modules/incidents/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/parties"
	"github.com/JochiRaider/cartulary/internal/modules/projections/internal/queryengine"
	projectiontestsupport "github.com/JochiRaider/cartulary/internal/modules/projections/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/workbook"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/platform/querypage"
	"github.com/JochiRaider/cartulary/internal/platform/viewquery"
	"github.com/JochiRaider/cartulary/internal/platform/viewschema"
	"github.com/JochiRaider/cartulary/internal/testutil/conflicttest"
	"github.com/JochiRaider/cartulary/internal/testutil/httptestx"
	"github.com/JochiRaider/cartulary/internal/testutil/pgtest"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbookroutetest"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func TestAssessmentFixtureMutationSQLTransaction(t *testing.T) {
	ctx := context.Background()
	harness := pgtest.Start(t)
	db := harness.OpenIsolatedDatabaseT(t, "assessment-projection-sql-fixture", postgres.PurposeRecovery)
	actorID := authflowtest.SeedActor(t, db, authflowtest.ActorAttributes{Email: "assessment-projection-sql@example.test", DisplayName: "Assessment Projection SQL"}).ID
	incidentID := uuid.MustParse(incidentstoretest.SeedIncidentMembershipSQL(
		t,
		db,
		actorID.String(),
		"assessment_projection_sql",
	))
	recordID := uuid.New()
	assessmenttest.SeedAssessment(
		t,
		db,
		incidentID,
		actorID,
		recordID,
		uuid.New(),
		"host",
		"suspected",
	)

	var rowCount int
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM assessment_grid_projection WHERE record_id = $1
`, recordID).Scan(&rowCount); err != nil {
		t.Fatalf("count upserted assessment projection fixture: %v", err)
	}
	if rowCount != 1 {
		t.Fatalf("upserted assessment projection fixture rows = %d, want 1", rowCount)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatalf("begin assessment projection fixture delete: %v", err)
	}
	defer func() { _ = tx.Rollback() }()
	if err := projectiontestsupport.ApplyAssessmentFixtureMutationSQLTx(
		ctx,
		tx,
		assessmentprojection.ProjectionMutation{
			Kind:     assessmentprojection.ProjectionMutationDelete,
			RecordID: recordID,
		},
	); err != nil {
		t.Fatalf("delete assessment projection fixture: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("commit assessment projection fixture delete: %v", err)
	}
	if err := db.QueryRowContext(ctx, `
SELECT COUNT(*) FROM assessment_grid_projection WHERE record_id = $1
`, recordID).Scan(&rowCount); err != nil {
		t.Fatalf("count deleted assessment projection fixture: %v", err)
	}
	if rowCount != 0 {
		t.Fatalf("deleted assessment projection fixture rows = %d, want 0", rowCount)
	}
}

func TestProjectionStoreQueryRowsAndLoadRowTxParity(t *testing.T) {
	ctx := context.Background()
	harness := storesupport.StartStore(t, "projection-query-load-row-parity")
	projectionCatalog := projectiontestsupport.MustBuild(t, harness.DB)
	workbookStore := workbooksupport.NewWorkbookCatalog(
		harness.DB,
		conflicttest.NewCodec("workbook"),
	)
	assessmentOwner := workbooksupport.NewAssessmentOwner(harness.DB)
	partyOwner := workbooksupport.NewPartyOwner(harness.DB, conflicttest.NewCodec("workbook"))
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "projection-parity@example.test", DisplayName: "Projection Parity"})
	incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "txn-projection-parity-incident", "IR-PROJECTION-PARITY", "Projection parity")

	hostID := uuid.New()
	supportID := uuid.New()
	entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, hostID, "Projection parity host", "projection-parity-host", "", "")
	identityID := uuid.New()
	entitytest.SeedIdentityRecord(t, harness.DB, incident.ID, actor.ID, identityID, "Analyst", "analyst@example.test", "", "")
	timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, supportID)
	// The seeds write source rows only. Build their projections, as every
	// production source write does, so REQ-01-333a support labels agree across
	// create, query and rebuild.
	if err := projectionCatalog.MaintenanceRebuilder().RebuildIncident(ctx, incident.ID); err != nil {
		t.Fatalf("rebuild seeded projections: %v", err)
	}

	confidenceScore := 75
	assessmentInput := assessments.CreateInput{
		ClientTxnID:     "txn-projection-parity-assessment",
		SubjectRef:      hostID,
		SubjectType:     "host",
		AssessmentState: "confirmed",
		ConfidenceScore: &confidenceScore,
		Rationale:       "Projection parity assessment.",
		SupportRefs:     []uuid.UUID{supportID},
	}
	assessment, err := assessmentOwner.Create(ctx, assessments.CreateCommand{
		ActorUserID: actor.ID,
		IncidentID:  incident.ID,
		Input:       assessmentInput,
		RequestID:   "req-projection-parity-assessment",
		Now:         time.Date(2026, 7, 1, 13, 0, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create assessment parity row: %v", err)
	}

	importedAssessment := createImportedAssessmentProjectionRow(
		t,
		ctx,
		harness.DB,
		projectionCatalog.AssessmentPorts().Rows,
		actor,
		incident.ID,
		hostID,
	)

	evidenceRequest, admissionFailure := evidence.AdmitCreateJSON(testMembers(`{
		"client_txn_id":"txn-projection-parity-evidence",
		"evidence.title":"Projection parity evidence"
	}`))
	if admissionFailure != nil {
		t.Fatalf("admit Evidence projection parity row: %#v", admissionFailure)
	}
	evidenceResult, err := workbooksupport.NewEvidenceMutationOwner(harness.DB, conflicttest.NewCodec("workbook")).Create(
		ctx,
		evidence.CreateCommand{
			ActorUserID: actor.ID, IncidentID: incident.ID, Admission: evidenceRequest,
			RequestID: "req-txn-projection-parity-evidence", Now: time.Date(2026, 7, 1, 13, 1, 0, 0, time.UTC),
		},
	)
	if err != nil {
		t.Fatalf("create Evidence projection parity row: %v", err)
	}
	note := mustCreateWorkbookProjectionRow(t, workbookStore, actor, incident.ID, artifacts.NotesViewSchemaID, "txn-projection-parity-note", map[string]any{"note.title": "Projection parity note",
		"note.body": "Projection parity note body."}, map[string]any{"note.tags": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_tag", "tag_name": "rough"}}}}, time.Date(2026, 7, 1, 13, 2, 0, 0, time.UTC))
	partyAdmission, apiErr := parties.AdmitCreateJSON(testMembers(fmt.Sprintf(
		`{"client_txn_id":"txn-projection-parity-party","party.display_name":%q,"party.party_kind":"person"}`,
		"Straße",
	)))
	if apiErr != nil {
		t.Fatalf("admit Party projection parity row: %#v", apiErr)
	}
	party, err := partyOwner.Create(ctx, parties.CreateCommand{
		ActorUserID: actor.ID, IncidentID: incident.ID, Admission: partyAdmission, RequestID: "req-txn-projection-parity-party",
		Now: time.Date(2026, 7, 1, 13, 3, 0, 0, time.UTC),
	})
	if err != nil {
		t.Fatalf("create Party projection parity row: %v", err)
	}
	// Exercise the public normalization and actual database readers together.
	if _, err := harness.DB.Exec(ctx, `UPDATE host_grid_projection SET location='Straße',business_owner='ꭰ' WHERE record_id=$1`, hostID); err != nil {
		t.Fatal(err)
	}
	if _, err := harness.DB.Exec(ctx, `UPDATE identity_grid_projection SET privilege_level='Straße' WHERE record_id=$1`, identityID); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ schema, key, op, value string }{
		{parties.ViewSchemaID, "party.display_name", "eq", "STRASSE"},
		{parties.ViewSchemaID, "party.display_name", "prefix", "STRASS"},
		{"cartulary.view.hosts.v1", "host.location", "eq", "STRASSE"},
		{"cartulary.view.hosts.v1", "host.location", "prefix", "STRASS"},
		{"cartulary.view.hosts.v1", "host.business_owner", "eq", "Ꭰ"},
		{"cartulary.view.identities.v1", "identity.privilege_level", "eq", "STRASSE"},
		{"cartulary.view.identities.v1", "identity.privilege_level", "prefix", "STRASS"},
		{artifacts.NotesViewSchemaID, "note.tags", "contains_any", "Rough"},
		{artifacts.NotesViewSchemaID, "note.tags", "contains_all", "Rough"},
	} {
		arg := fmt.Sprintf(`{"value":%q}`, tc.value)
		if tc.key == "note.tags" {
			arg = fmt.Sprintf(`{"values":[%q]}`, tc.value)
		}
		query, invalid := viewquery.Decode(map[string]json.RawMessage{"filters": json.RawMessage(fmt.Sprintf(`[{"field_key":%q,"op":%q,"arg":%s}]`, tc.key, tc.op, arg))}, tc.schema)
		if invalid != nil {
			t.Fatalf("%+v: %+v", tc, invalid)
		}
		count := 0
		var err error
		switch tc.schema {
		case "cartulary.view.hosts.v1":
			rows, e := queryengine.NewHostReader(harness.DB).SelectHostQueryProjections(ctx, incident.ID, query.Meta, querypage.Window{Limit: 10})
			count, err = len(rows), e
		case "cartulary.view.identities.v1":
			rows, e := queryengine.NewIdentityReader(harness.DB).SelectIdentityQueryProjections(ctx, incident.ID, query.Meta, querypage.Window{Limit: 10})
			count, err = len(rows), e
		default:
			rows, e := projectionCatalog.RestoreProbeQuery().QueryRows(ctx, incident.ID, tc.schema, query.Meta)
			count, err = len(rows), e
		}
		if err != nil || count != 1 {
			t.Errorf("%+v returned %d rows: %v", tc, count, err)
		}
	}
	decision := mustCreateWorkbookProjectionRow(t, workbookStore, actor, incident.ID, tasksdecisions.DecisionsViewSchemaID, "txn-projection-parity-decision", map[string]any{"decision.summary": "Projection parity decision",
		"decision.decision_type": "containment",
		"decision.rationale":     "Projection parity decision rationale."}, map[string]any{"decision.support_refs": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_record_ref", "linked_record_id": evidenceResult.RecordID}}}}, time.Date(2026, 7, 1, 13, 4, 0, 0, time.UTC))

	dueAt := time.Date(2026, 7, 3, 9, 0, 0, 0, time.UTC)
	task := mustCreateWorkbookProjectionRow(t, workbookStore, actor, incident.ID, tasksdecisions.TaskRequestsViewSchemaID, "txn-projection-parity-task", map[string]any{"task.title": "Projection parity task",
		"task.task_kind":          "collection",
		"task.due_at":             dueAt,
		"task.decision_record_id": decision.RecordID}, map[string]any{"task.linked_record_ids": map[string]any{"kind": "collection_actions_v1", "actions": []map[string]any{map[string]any{"op": "add_record_ref", "linked_record_id": evidenceResult.RecordID}}}}, time.Date(2026, 7, 1, 13, 5, 0, 0, time.UTC))

	targets := []struct {
		viewSchemaID string
		recordID     uuid.UUID
	}{
		{viewSchemaID: assessments.AssessmentsViewSchemaID, recordID: assessment.RecordID},
		{viewSchemaID: artifacts.NotesViewSchemaID, recordID: note.RecordID},
		{viewSchemaID: evidence.ViewSchemaID, recordID: evidenceResult.RecordID},
		{viewSchemaID: parties.ViewSchemaID, recordID: party.RecordID},
		{viewSchemaID: tasksdecisions.DecisionsViewSchemaID, recordID: decision.RecordID},
		{viewSchemaID: tasksdecisions.TaskRequestsViewSchemaID, recordID: task.RecordID},
	}
	for _, target := range targets {
		t.Run(target.viewSchemaID, func(t *testing.T) {
			queryRows, err := projectionCatalog.RestoreProbeQuery().QueryRows(ctx, incident.ID, target.viewSchemaID, defaultProjectionQuery(t, target.viewSchemaID))
			if err != nil {
				t.Fatalf("query projection rows: %v", err)
			}
			queried := requireProjectionRow(t, queryRows, target.recordID)
			loaded := loadProjectionRowTx(t, ctx, harness.DB, projectionCatalog.RevisionLiveRecords(), target.viewSchemaID, target.recordID)
			if !reflect.DeepEqual(queried, loaded) {
				t.Fatalf("QueryRows and LoadRowTx diverged for %s\nquery: %s\nload:  %s", target.viewSchemaID, prettyRow(queried), prettyRow(loaded))
			}
		})
	}

	createdAssessmentRow := assessment.CanonicalRow
	queriedAssessments, err := projectionCatalog.RestoreProbeQuery().QueryRows(
		ctx,
		incident.ID,
		assessments.AssessmentsViewSchemaID,
		defaultProjectionQuery(t, assessments.AssessmentsViewSchemaID),
	)
	if err != nil {
		t.Fatalf("query created assessment row: %v", err)
	}
	if queried := requireProjectionRow(t, queriedAssessments, assessment.RecordID); !reflect.DeepEqual(
		createdAssessmentRow,
		queried,
	) {
		t.Fatalf(
			"assessment create and query rows diverged\ncreate: %s\nquery:  %s",
			prettyRow(createdAssessmentRow),
			prettyRow(queried),
		)
	}
	if queried := requireProjectionRow(t, queriedAssessments, importedAssessment.RecordID); !reflect.DeepEqual(
		importedAssessment.RowRefresh,
		queried,
	) {
		t.Fatalf(
			"assessment import and query rows diverged\nimport: %s\nquery:  %s",
			prettyRow(importedAssessment.RowRefresh),
			prettyRow(queried),
		)
	}

	tx, err := harness.DB.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin assessment projection rebuild parity: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(
		ctx,
		`DELETE FROM assessment_grid_projection WHERE record_id = $1`,
		assessment.RecordID,
	); err != nil {
		t.Fatalf("clear assessment projection before rebuild: %v", err)
	}
	if err := projectionCatalog.ImportRebuilder().RebuildImportedIncidentTx(
		ctx,
		tx,
		incident.ID,
	); err != nil {
		t.Fatalf("rebuild assessment projection: %v", err)
	}
	rebuiltRows, err := projectionCatalog.RevisionLiveRecords().LoadRowsTx(
		ctx,
		tx,
		assessments.AssessmentsViewSchemaID,
		[]uuid.UUID{assessment.RecordID},
	)
	if err != nil {
		t.Fatalf("load rebuilt assessment projection: %v", err)
	}
	rebuilt, ok := rebuiltRows[assessment.RecordID]
	if !ok {
		t.Fatal("rebuilt assessment projection has no row")
	}
	if !reflect.DeepEqual(createdAssessmentRow, rebuilt) {
		t.Fatalf(
			"assessment create and rebuilt rows diverged\ncreate:  %s\nrebuild: %s",
			prettyRow(createdAssessmentRow),
			prettyRow(rebuilt),
		)
	}
}

func createImportedAssessmentProjectionRow(
	t testing.TB,
	ctx context.Context,
	db dbport.DB,
	rows assessmentprojection.Rows,
	actor authn.UserRecord,
	incidentID uuid.UUID,
	subjectID uuid.UUID,
) ownerfacade.ImportOwnerCreateResponse {
	t.Helper()
	recordID := uuid.New()
	assessmenttest.SeedAssessment(
		t,
		db,
		incidentID,
		actor.ID,
		recordID,
		subjectID,
		"host",
		"suspected",
	)

	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin imported assessment projection refresh: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if err := rows.RefreshAssessmentTx(ctx, tx, recordID); err != nil {
		t.Fatalf("refresh imported assessment projection: %v", err)
	}
	row, err := rows.LoadAssessmentTx(ctx, tx, recordID)
	if err != nil {
		t.Fatalf("load imported assessment projection: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit imported assessment projection refresh: %v", err)
	}
	return ownerfacade.ImportOwnerCreateResponse{
		RecordID:        recordID,
		RowVersion:      1,
		CreatedOrReused: "created",
		OwnerResultCode: "created",
		RowRefresh:      row,
	}
}

func mustCreateWorkbookProjectionRow(
	t testing.TB,
	store *workbook.WorkbookContributionCatalog,
	actor authn.UserRecord,
	incidentID uuid.UUID,
	viewSchemaID string,
	clientTxnID string,
	values map[string]any,
	collections map[string]any,
	now time.Time,
) workbook.MutationResult {
	t.Helper()

	createBody1 := map[string]any{"client_txn_id": clientTxnID}
	for key, value := range values {
		createBody1[key] = value
	}
	for key, value := range collections {
		createBody1[key] = value
	}
	createOutcome1, err := workbookroutetest.CreateWorkbookRow(store, context.Background(), workbook.CreateCommand{Actor: actor, IncidentID: incidentID, ViewSchemaID: viewSchemaID, RequestID: "req-" + clientTxnID, Now: now}, httptestx.JSONReader(t, createBody1))
	result := workbookroutetest.RequireMutationResult(t, createOutcome1, err)
	return result
}

func defaultProjectionQuery(t testing.TB, viewSchemaID string) viewschema.QueryMeta {
	t.Helper()

	schema, ok := viewschema.Lookup(viewSchemaID)
	if !ok {
		t.Fatalf("missing view schema %s", viewSchemaID)
	}
	return schema.DefaultQueryMeta()
}

func requireProjectionRow(t testing.TB, rows []map[string]any, recordID uuid.UUID) map[string]any {
	t.Helper()

	for _, row := range rows {
		if row["record_id"] == recordID.String() {
			return row
		}
	}
	t.Fatalf("missing projection row %s in %#v", recordID, rows)
	return nil
}

func loadProjectionRowTx(t testing.TB, ctx context.Context, db dbport.DB, store revisions.LiveRecordReader, viewSchemaID string, recordID uuid.UUID) map[string]any {
	t.Helper()

	tx, err := db.BeginTx(ctx, pgx.TxOptions{})
	if err != nil {
		t.Fatalf("begin projection load tx: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := store.LoadRowsTx(ctx, tx, viewSchemaID, []uuid.UUID{recordID})
	if err != nil {
		t.Fatalf("load projection row tx: %v", err)
	}
	row, ok := rows[recordID]
	if !ok {
		t.Fatalf("load projection row tx: %s has no %s row", recordID, viewSchemaID)
	}
	return row
}

func prettyRow(row map[string]any) string {
	data, err := json.MarshalIndent(row, "", "  ")
	if err != nil {
		return err.Error()
	}
	return string(data)
}
