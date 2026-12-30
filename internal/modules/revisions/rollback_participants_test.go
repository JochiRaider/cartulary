package revisions_test

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"slices"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/app/projectionassembly"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/incidentportability"
	"github.com/JochiRaider/cartulary/internal/modules/records/testsupport/envelopetest"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/collaborationsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/revisionsupport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
)

type rollbackTransactionWitness struct {
	dbport.DB
	tx        pgx.Tx
	committed int
}
type rollbackParticipantTx struct {
	pgx.Tx
	owner *rollbackTransactionWitness
}

func (w *rollbackTransactionWitness) BeginTx(ctx context.Context, options pgx.TxOptions) (pgx.Tx, error) {
	tx, err := w.DB.BeginTx(ctx, options)
	if err != nil {
		return nil, err
	}
	w.tx = &rollbackParticipantTx{Tx: tx, owner: w}
	return w.tx, nil
}
func (tx *rollbackParticipantTx) Commit(ctx context.Context) error {
	tx.owner.committed++
	return tx.Tx.Commit(ctx)
}

type rollbackProjectionWitness struct {
	revisions.ProjectionRefresher
	t        *testing.T
	runner   *rollbackTransactionWitness
	recordID uuid.UUID
	calls    int
	fail     error
}

func (w *rollbackProjectionWitness) RefreshRowsTx(ctx context.Context, tx pgx.Tx, view string, ids []uuid.UUID) error {
	w.calls++
	if revisions.BegunTxForTest(tx) != w.runner.tx || len(ids) != 1 || ids[0] != w.recordID || view != "cartulary.view.hosts.v1" {
		w.t.Fatalf("projection participant boundary: %v %s %v", revisions.BegunTxForTest(tx) == w.runner.tx, view, ids)
	}
	id := ids[0]
	var name string
	if err := tx.QueryRow(ctx, "SELECT display_name FROM hosts WHERE record_id=$1", id).Scan(&name); err != nil {
		return err
	}
	if name != "before" {
		w.t.Fatalf("projection cannot see restored source: %s", name)
	}
	if err := w.ProjectionRefresher.RefreshRowsTx(ctx, tx, view, ids); err != nil {
		return err
	}
	return w.fail
}

type rollbackPublicationWitness struct {
	collaboration.RecordChangedAppender
	t                         *testing.T
	runner                    *rollbackTransactionWitness
	recordID, incident, actor uuid.UUID
	calls                     int
	publicFieldKeys           []string
	fail                      error
}

func (w *rollbackPublicationWitness) AppendRecordChangesTx(ctx context.Context, tx pgx.Tx, inputs []collaboration.RecordChangeIntentInput) error {
	for _, input := range inputs {
		w.calls++
		if revisions.BegunTxForTest(tx) != w.runner.tx || input.RecordID != w.recordID || input.IncidentID != w.incident || input.ActorUserID != w.actor || input.RowVersion != 3 {
			w.t.Fatalf("publication participant boundary: tx=%v input=%#v", revisions.BegunTxForTest(tx) == w.runner.tx, input)
		}
		w.publicFieldKeys = slices.Clone(input.PublicFieldKeys)
	}
	if err := w.RecordChangedAppender.AppendRecordChangesTx(ctx, tx, inputs); err != nil {
		return err
	}
	return w.fail
}

type destructiveConflictFactExpectation struct {
	FieldKey      string
	BeforePresent bool
	BeforeValue   any
	AfterPresent  bool
	AfterValue    any
}

// requireIndependentDestructiveOutputs pins Core 04 AC-564 for the row-restore
// writer. The rollback restores the writable host.display_name and moves the
// read-only host.edited_at (the record's updated_at). The Revisions-private
// conflict facts cover only the writable value, with exact presence and stored
// values, and the conflict window reads them back; the public effect lists
// every changed served cell, including the read-only one.
func requireIndependentDestructiveOutputs(t *testing.T, ctx context.Context, db dbport.DB, recordID uuid.UUID, rowVersion int64, publicFieldKeys []string) {
	t.Helper()
	tx, err := db.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = tx.Rollback(ctx) }()
	window, err := conflicts.NewRevisionWindowReader().LoadRevisionWindowTx(ctx, tx, recordID, rowVersion, rowVersion)
	if err != nil || len(window) != 1 {
		t.Fatalf("rollback revision window = %#v, %v", window, err)
	}
	decode := func(present bool, raw []byte) any {
		if !present {
			if raw != nil {
				t.Fatalf("absent conflict value carries bytes %s", raw)
			}
			return nil
		}
		var value any
		if err := json.Unmarshal(raw, &value); err != nil {
			t.Fatalf("decode stored conflict value %s: %v", raw, err)
		}
		return value
	}
	gotFacts := make([]destructiveConflictFactExpectation, 0, len(window[0].ConflictFacts))
	for _, fact := range window[0].ConflictFacts {
		gotFacts = append(gotFacts, destructiveConflictFactExpectation{
			FieldKey:      fact.FieldKey,
			BeforePresent: fact.BeforePresent, BeforeValue: decode(fact.BeforePresent, fact.BeforeValue),
			AfterPresent: fact.AfterPresent, AfterValue: decode(fact.AfterPresent, fact.AfterValue),
		})
	}
	wantFacts := []destructiveConflictFactExpectation{{
		FieldKey:      "host.display_name",
		BeforePresent: true, BeforeValue: map[string]any{"value": "after"},
		AfterPresent: true, AfterValue: map[string]any{"value": "before"},
	}}
	if !reflect.DeepEqual(gotFacts, wantFacts) {
		t.Errorf("private conflict facts = %#v, want only the writable display-name change %#v", gotFacts, wantFacts)
	}
	if wantPublic := []string{"host.display_name", "host.edited_at"}; !slices.Equal(publicFieldKeys, wantPublic) {
		t.Errorf("public field keys = %v, want every changed served cell %v", publicFieldKeys, wantPublic)
	}
}

type rollbackNoImportedAttribution struct{}

func (rollbackNoImportedAttribution) ResolvePortableSourceActors(context.Context, incidentportability.Queryer, uuid.UUID, string, string, []string) (map[string]string, error) {
	return map[string]string{}, nil
}

func TestRollbackParticipantsAndRevisionAppend_Integration(t *testing.T) {
	t.Run("typed append requires complete after state", exerciseAppendAfterState)
	t.Run("append target ownership", exerciseAppenderTargetBoundaries)
	t.Run("revision versions match captured state", exerciseAppenderRevisionVersions)
	t.Run("row currentness spans admitted target kinds", exerciseRowTargetCurrentness)
	t.Run("task inverse validates current references", exerciseTaskInverseReferences)
	t.Run("task inverse preserves decision association", exerciseTaskInverseAssociation)
	t.Run("Decision inverse consumes owned Link facts", exerciseDecisionInverseFacts)
	for _, stage := range []string{"success", "projection failure", "publication failure"} {
		t.Run(stage, func(t *testing.T) {
			ctx := context.Background()
			harness := storesupport.StartStore(t, "rollback-participants")
			actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "rollback-participants@example.test", DisplayName: "Rollback participants"})
			incident := storesupport.CreateIncidentInStore(t, harness.DB, actor, "rollback-participants-incident", "IR-PARTICIPANTS", "Rollback participants")
			id := uuid.New()
			entitytest.SeedHostRecord(t, harness.DB, incident.ID, actor.ID, id, "before", "PARTICIPANT", "", "")
			composition := revisionsupport.MustComposition(t)
			appender := composition.Runtime.Appender()
			projections, err := projectionassembly.Build(harness.DB)
			if err != nil {
				t.Fatal(err)
			}
			now := time.Now().UTC().Truncate(time.Microsecond)
			tx, err := revisions.BeginTx(ctx, harness.DB, pgx.TxOptions{})
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = tx.Rollback(ctx) }()
			before, err := appender.CaptureRecordSnapshotTx(ctx, tx, id)
			if err != nil {
				t.Fatal(err)
			}
			changed, err := appender.AppendChangeSetTx(ctx, tx, revisions.AppendChangeSetParams{IncidentID: incident.ID, ActorUserID: actor.ID, Source: "workbook.records.patch", CreatedAt: now})
			if err != nil {
				t.Fatal(err)
			}
			envelopetest.AdvanceRecord(t, tx, envelopetest.Advance{RecordID: id, RowVersion: 2, At: now})
			if _, err := tx.Exec(ctx, "UPDATE hosts SET row_version=2,display_name='after',updated_at=$2 WHERE record_id=$1", id, now); err != nil {
				t.Fatal(err)
			}
			after, err := appender.CaptureRecordSnapshotTx(ctx, tx, id)
			if err != nil {
				t.Fatal(err)
			}
			if err := appender.AppendRecordMutationTx(ctx, tx, revisions.AppendRecordMutationParams{ChangeSetID: changed, SequenceNo: 1, TargetKind: "host", RecordID: id, OperationKind: "field_update", BeforeSnapshot: &before, AfterSnapshot: &after}); err != nil {
				t.Fatal(err)
			}
			if err := appender.AppendLiveRevisionTx(ctx, tx, revisions.LiveRevisionInput{ChangeSetID: changed, RecordID: id, RowVersion: 2, BeforeSnapshot: &before, AfterSnapshot: &after}); err != nil {
				t.Fatal(err)
			}
			if err := projections.RevisionRows().RefreshRowsTx(ctx, tx, "cartulary.view.hosts.v1", []uuid.UUID{id}); err != nil {
				t.Fatal(err)
			}
			if err := tx.Commit(ctx); err != nil {
				t.Fatal(err)
			}
			runner := &rollbackTransactionWitness{DB: harness.DB}
			projection := &rollbackProjectionWitness{ProjectionRefresher: projections.RevisionRows(), t: t, runner: runner, recordID: id}
			publication := &rollbackPublicationWitness{RecordChangedAppender: composition.RecordChanges, t: t, runner: runner, recordID: id, incident: incident.ID, actor: actor.ID}
			sentinel := errors.New("injected participant failure")
			if stage == "projection failure" {
				projection.fail = sentinel
			}
			if stage == "publication failure" {
				publication.fail = sentinel
			}
			service, err := composition.Runtime.NewCommandService(harness.DB, runner, rollbackNoImportedAttribution{}, projection, projections.RevisionLiveRecords(), func() time.Time { return now.Add(time.Minute) }, publication)
			if err != nil {
				t.Fatal(err)
			}
			state := func() map[string]string {
				result := map[string]string{}
				for _, table := range []string{"records", "hosts", "host_grid_projection", "change_sets", "change_set_mutations", "record_revisions", "record_revision_conflict_facts", "route_idempotency"} {
					var value string
					if err := harness.DB.QueryRow(ctx, "SELECT COALESCE(jsonb_agg(to_jsonb(t) ORDER BY to_jsonb(t)::text),'[]'::jsonb)::text FROM "+table+" t").Scan(&value); err != nil {
						t.Fatal(err)
					}
					result[table] = value
				}
				return result
			}
			initial, initialPublication := state(), collaborationsupport.SnapshotPublicationState(t, harness.DB, incident.ID)
			result, err := service.RollbackRecord(ctx, revisions.RollbackCommand{Actor: revisions.NewActorID(actor.ID), RecordID: id, RequestHash: []byte("rollback-participants-hash"), Request: revisions.RollbackRequest{BaseRowVersion: 2, ClientTxnID: "rollback-participants-command", Target: revisions.RollbackTarget{Kind: "change_set", ChangeSetID: changed.String()}}})
			if stage != "success" {
				if !errors.Is(err, sentinel) {
					t.Fatalf("participant failure=%v", err)
				}
				if runner.committed != 0 || !reflect.DeepEqual(initial, state()) || !reflect.DeepEqual(initialPublication, collaborationsupport.SnapshotPublicationState(t, harness.DB, incident.ID)) {
					t.Fatal("participant failure committed source/history/projection/publication/receipt effects")
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				if runner.committed != 1 {
					t.Fatalf("commits=%d", runner.committed)
				}
				var name string
				var version int64
				if err := harness.DB.QueryRow(ctx, "SELECT display_name,row_version FROM hosts WHERE record_id=$1", id).Scan(&name, &version); err != nil {
					t.Fatal(err)
				}
				if name != "before" || version != 3 {
					t.Fatalf("restored source=%s v%d result=%#v", name, version, result)
				}
				requireIndependentDestructiveOutputs(t, ctx, harness.DB, id, version, publication.publicFieldKeys)
				for _, table := range []string{"records", "host_grid_projection", "change_sets", "change_set_mutations", "record_revisions", "route_idempotency"} {
					if state()[table] == initial[table] {
						t.Fatalf("missing committed effect in %s", table)
					}
				}
				if reflect.DeepEqual(initialPublication, collaborationsupport.SnapshotPublicationState(t, harness.DB, incident.ID)) {
					t.Fatal("no committed publication")
				}
				// A revision append with no facts retains history without touching
				// live state, conflict facts or publication.
				live := state()
				published := collaborationsupport.SnapshotPublicationState(t, harness.DB, incident.ID)
				historical, err := revisions.BeginTx(ctx, harness.DB, pgx.TxOptions{})
				if err != nil {
					t.Fatal(err)
				}
				defer func() { _ = historical.Rollback(ctx) }()
				change, err := appender.AppendChangeSetTx(ctx, historical, revisions.AppendChangeSetParams{IncidentID: incident.ID, ActorUserID: actor.ID, Source: "history.import", CreatedAt: now.Add(-time.Hour)})
				if err != nil {
					t.Fatal(err)
				}
				if err := appender.AppendLiveRevisionTx(ctx, historical, revisions.LiveRevisionInput{ChangeSetID: change, RecordID: id, RowVersion: 1, AfterSnapshot: &before}); err != nil {
					t.Fatal(err)
				}
				if err := historical.Commit(ctx); err != nil {
					t.Fatal(err)
				}
				current := state()
				for _, table := range []string{"records", "hosts", "host_grid_projection", "record_revision_conflict_facts", "route_idempotency"} {
					if live[table] != current[table] {
						t.Fatalf("revision append without facts changed %s", table)
					}
				}
				if live["record_revisions"] == current["record_revisions"] || !reflect.DeepEqual(published, collaborationsupport.SnapshotPublicationState(t, harness.DB, incident.ID)) {
					t.Fatal("revision append without facts: history/publication isolation failed")
				}
			}
			expectedPublications := 1
			if stage == "projection failure" {
				expectedPublications = 0
			}
			if projection.calls != 1 || publication.calls != expectedPublications {
				t.Fatalf("participant calls: projection=%d publication=%d", projection.calls, publication.calls)
			}
		})
	}
}

func (rollbackNoImportedAttribution) ResolveImportedHistoryActorsTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, []string) (map[string]string, error) {
	return nil, nil
}
