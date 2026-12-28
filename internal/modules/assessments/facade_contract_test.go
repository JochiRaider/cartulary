package assessments_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/gen/mutationreason"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	authstoretest "github.com/JochiRaider/cartulary/internal/modules/auth/testsupport/storetest"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	entitytest "github.com/JochiRaider/cartulary/internal/modules/entities/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	timelinetest "github.com/JochiRaider/cartulary/internal/modules/timeline/testsupport"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
	"github.com/JochiRaider/cartulary/internal/testutil/storesupport"
	"github.com/JochiRaider/cartulary/internal/testutil/workbooksupport"
)

func TestAssessmentFacadeParticipantFailuresRollbackAndReplayBypassesParticipants(t *testing.T) {
	harness := storesupport.StartStore(t, "assessments-facade-transaction")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "assessment-facade@example.test", DisplayName: "Assessment Facade"})
	incident := storesupport.CreateIncidentInStore(
		t,
		harness.DB,
		actor,
		"txn-assessment-facade-incident",
		"IR-ASSESSMENT-FACADE",
		"Assessment facade transaction",
	)
	subjectID := uuid.New()
	entitytest.SeedHostRecord(
		t,
		harness.DB,
		incident.ID,
		actor.ID,
		subjectID,
		"Assessment facade host",
		"assessment-facade-host",
		"",
		"",
	)

	for _, tc := range []struct {
		name   string
		result assessments.ReferenceAdmissionResult
		field  string
	}{
		{"subject before support", assessments.ReferenceAdmissionResult{}, "assessment.subject_ref"},
		{"subject before assessor", assessments.ReferenceAdmissionResult{SupportValid: true}, "assessment.subject_ref"},
		{"support before assessor", assessments.ReferenceAdmissionResult{SubjectValid: true}, "assessment.support_refs"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ports := &assessmentFacadePorts{referenceResult: &tc.result}
			facade := newAssessmentFacadeForTest(t, harness.DB, ports)
			command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, "txn-"+tc.name)
			support := uuid.New()
			command.Input.SupportRefs = []uuid.UUID{support, support, subjectID}
			_, err := facade.Create(t.Context(), command)
			var invalid *assessments.CreateValidationError
			if !errors.As(err, &invalid) || invalid.Field != tc.field || invalid.ReasonCode != mutationreason.InvalidValue {
				t.Fatalf("reference failure=%v, want %s invalid_value", err, tc.field)
			}
			if fmt.Sprint(ports.calls) != "[idempotency_lookup incident_lifecycle references]" {
				t.Fatalf("failed admission called downstream participants: %v", ports.calls)
			}
			got := ports.admittedReferences
			if got.SubjectRef != subjectID || got.SubjectType != "host" || len(got.SupportRefs) != 2 || got.SupportRefs[0] != support || got.SupportRefs[1] != subjectID {
				t.Fatalf("admitted references=%#v", got)
			}
			if len(command.Input.SupportRefs) != 3 || command.Input.SupportRefs[1] != support {
				t.Fatal("reference admission changed caller input")
			}
		})
	}

	for _, failure := range []string{
		"idempotency_lookup",
		"incident_lifecycle",
		"references",
		"assessor",
		"records",
		"support_links",
		"projection",
		"change_set",
		"history",
		"publication",
		"idempotency_store",
	} {
		t.Run(failure, func(t *testing.T) {
			ports := &assessmentFacadePorts{failure: failure}
			facade := newAssessmentFacadeForTest(t, harness.DB, ports)
			command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, "txn-"+failure)
			assessor := actor.ID
			command.Input.Assessor = &assessor

			if _, err := facade.Create(context.Background(), command); err == nil {
				t.Fatalf("expected injected %s failure", failure)
			}
			if got := storesupport.QueryCount(
				t,
				harness.DB,
				`SELECT COUNT(*) FROM assessments WHERE incident_id = $1`,
				incident.ID,
			); got != 0 {
				t.Fatalf("%s failure retained %d assessment rows", failure, got)
			}
			if got := storesupport.QueryCount(
				t,
				harness.DB,
				`SELECT COUNT(*) FROM records WHERE incident_id = $1 AND record_type = 'assessment'`,
				incident.ID,
			); got != 0 {
				t.Fatalf("%s failure retained %d assessment envelopes", failure, got)
			}
		})
	}

	t.Run("publication failure after the real history writes", func(t *testing.T) {
		// Every participant is the application's own except the publisher, which
		// fails last: the source row, envelope, support link, projection, change
		// set, mutations and revision are all written by then, and none may stay.
		supportID := uuid.New()
		timelinetest.SeedTimelineRecord(t, harness.DB, incident.ID, actor.ID, supportID)
		owner := workbooksupport.NewAssessmentOwnerPublishingTo(harness.DB, failingRecordChanges{})
		command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, "txn-publication-failure")
		command.Input.SupportRefs = []uuid.UUID{supportID}
		before := assessmentDurableStateOf(t, harness.DB, incident.ID)
		_, err := owner.Create(t.Context(), command)
		if err == nil || !strings.Contains(err.Error(), errInjectedPublication.Error()) {
			t.Fatalf("create with failing publication = %v, want the injected failure", err)
		}
		if after := assessmentDurableStateOf(t, harness.DB, incident.ID); after != before {
			t.Fatalf("failed publication left effects: before=%+v after=%+v", before, after)
		}
	})

	replayedRecordID := uuid.New()
	replayedChangeSetID := uuid.New()
	replayPorts := &assessmentFacadePorts{}
	facade := newAssessmentFacadeForTest(t, harness.DB, replayPorts)
	command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, "txn-replay")
	if _, err := facade.Create(t.Context(), command); err != nil {
		t.Fatalf("capture committed receipt: %v", err)
	}
	replayPorts.replay.Result = assessments.CreateResult{
		Outcome:      assessments.CreateOutcomeCommitted,
		CanonicalRow: map[string]any{"record_id": replayedRecordID.String(), "row_version": int64(4)},
		RecordID:     replayedRecordID,
		ChangeSetID:  replayedChangeSetID,
		RowVersion:   4,
	}
	replayPorts.participantCalls = 0
	beforeReplay := storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1`, incident.ID)
	result, err := facade.Create(
		context.Background(),
		command,
	)
	if err != nil {
		t.Fatalf("replay assessment create: %v", err)
	}
	if result.Outcome != assessments.CreateOutcomeReplayed ||
		result.RecordID != replayedRecordID ||
		result.ChangeSetID != replayedChangeSetID ||
		result.RowVersion != 4 {
		t.Fatalf("unexpected replay result: %#v", result)
	}
	if replayPorts.participantCalls != 0 {
		t.Fatalf("replay called %d transactional participants", replayPorts.participantCalls)
	}
	if afterReplay := storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1`, incident.ID); afterReplay != beforeReplay {
		t.Fatalf("replay appended another assessment: %d -> %d", beforeReplay, afterReplay)
	}

	// A receipt without its default assessment time cannot be compared (Core 01
	// REQ-01-061): the create fails closed. It is neither a replay nor a
	// conflict, and no participant runs.
	replayPorts.replay.DefaultAssessedAt = time.Time{}
	replayPorts.participantCalls = 0
	_, err = facade.Create(t.Context(), command)
	if err == nil || errors.Is(err, assessments.ErrClientTxnConflict) {
		t.Fatalf("replay of a receipt without default context = %v, want a failure that is not a conflict", err)
	}
	if replayPorts.participantCalls != 0 {
		t.Fatalf("refused replay called %d transactional participants", replayPorts.participantCalls)
	}
	if afterRefusal := storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1`, incident.ID); afterRefusal != beforeReplay {
		t.Fatalf("refused replay appended an assessment: %d -> %d", beforeReplay, afterRefusal)
	}
}

func TestAssessmentLiveRowVersionBoundary(t *testing.T) {
	harness := storesupport.StartStore(t, "assessments-live-row-version")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "assessment-row-version@example.test", DisplayName: "Assessment Row Version"})
	incident := storesupport.CreateIncidentInStore(
		t,
		harness.DB,
		actor,
		"txn-assessment-row-version-incident",
		"IR-ASSESSMENT-ROW-VERSION",
		"Assessment row version boundary",
	)
	subjectID := uuid.New()
	entitytest.SeedHostRecord(
		t,
		harness.DB,
		incident.ID,
		actor.ID,
		subjectID,
		"Assessment row version host",
		"assessment-row-version-host",
		"",
		"",
	)

	for index, test := range []struct {
		name   string
		value  any
		wantOK bool
	}{
		{name: "positive int64", value: int64(1), wantOK: true},
		{name: "int", value: int(1)},
		{name: "int32", value: int32(1)},
		{name: "float64 integral", value: float64(1)},
		{name: "float64 fractional", value: float64(1.5)},
		{name: "zero", value: int64(0)},
		{name: "negative", value: int64(-1)},
		{name: "nil", value: nil},
		{name: "string", value: "1"},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1`, incident.ID)
			ports := &assessmentFacadePorts{
				projectionRowVersion:    test.value,
				projectionRowVersionSet: true,
			}
			facade := newAssessmentFacadeForTest(t, harness.DB, ports)
			command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, fmt.Sprintf("txn-row-version-%d", index))
			_, err := facade.Create(context.Background(), command)
			if test.wantOK {
				if err != nil {
					t.Fatalf("positive int64 row version failed: %v", err)
				}
				if len(ports.histories) != 1 || len(ports.publications) != 1 || ports.idempotencyStoreCalls != 1 {
					t.Fatalf("valid row version finalization calls: history=%d publication=%d idempotency=%d", len(ports.histories), len(ports.publications), ports.idempotencyStoreCalls)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), "invalid row_version") {
				t.Fatalf("invalid live row version error = %v", err)
			}
			if len(ports.changeSets) != 0 || len(ports.histories) != 0 || len(ports.publications) != 0 || ports.idempotencyStoreCalls != 0 {
				t.Fatalf("invalid row version reached finalization: change sets=%d history=%d publication=%d idempotency=%d", len(ports.changeSets), len(ports.histories), len(ports.publications), ports.idempotencyStoreCalls)
			}
			after := storesupport.QueryCount(t, harness.DB, `SELECT COUNT(*) FROM assessments WHERE incident_id = $1`, incident.ID)
			if after != before {
				t.Fatalf("invalid row version retained assessment effects: before=%d after=%d", before, after)
			}
		})
	}
}

func TestAssessmentFacadeCreateParticipantOrder(t *testing.T) {
	harness := storesupport.StartStore(t, "assessments-facade-order")
	actor := authstoretest.SeedActor(t, harness.DB, authstoretest.ActorAttributes{Email: "assessment-order@example.test", DisplayName: "Assessment Order"})
	incident := storesupport.CreateIncidentInStore(
		t,
		harness.DB,
		actor,
		"txn-assessment-order-incident",
		"IR-ASSESSMENT-ORDER",
		"Assessment participant order",
	)
	subjectID := uuid.New()
	entitytest.SeedHostRecord(
		t,
		harness.DB,
		incident.ID,
		actor.ID,
		subjectID,
		"Assessment order host",
		"assessment-order-host",
		"",
		"",
	)

	ports := &assessmentFacadePorts{}
	facade := newAssessmentFacadeForTest(t, harness.DB, ports)
	command := assessmentFacadeCommand(actor.ID, incident.ID, subjectID, "txn-participant-order")
	result, err := facade.Create(context.Background(), command)
	if err != nil {
		t.Fatalf("create assessment in participant order test: %v", err)
	}
	want := []string{
		"idempotency_lookup",
		"incident_lifecycle",
		"references",
		"assessor",
		"records",
		"support_links",
		"projection",
		"change_set",
		"history",
		"publication",
		"idempotency_store",
	}
	if fmt.Sprint(ports.calls) != fmt.Sprint(want) {
		t.Fatalf("assessment participant order = %v, want %v", ports.calls, want)
	}

	// The owner states each effect itself: the change set it opens, the facts
	// Revisions records and the public effect Collaboration publishes.
	now := command.Now.UTC()
	if got := ports.changeSets[0]; got != (assessments.CreateChangeSet{
		IncidentID: incident.ID, ActorUserID: actor.ID, RouteKey: "assessments.rows.create",
		ClientTxnID: "txn-participant-order", RequestID: "req-txn-participant-order", CreatedAt: now,
	}) {
		t.Fatalf("opened change set = %+v", got)
	}
	history := ports.histories[0]
	if history.ChangeSetID != result.ChangeSetID || history.SequenceNo != 1 || history.RecordID != result.RecordID ||
		history.RowVersion != 1 || len(history.LinkMutations) != 0 || history.ServedRow["record_id"] != result.RecordID.String() {
		t.Fatalf("history facts = %+v, want the first mutation of change set %s for record %s", history, result.ChangeSetID, result.RecordID)
	}
	publication := ports.publications[0]
	if publication.IncidentID != incident.ID || publication.RecordID != result.RecordID || publication.ChangeSetID != result.ChangeSetID ||
		publication.ActorUserID != actor.ID || publication.RowVersion != 1 || publication.ClientTxnID != "txn-participant-order" ||
		publication.MutationOrdinal != 0 || !publication.CreatedAt.Equal(now) || publication.ServedRow["record_id"] != result.RecordID.String() {
		t.Fatalf("public effect = %+v", publication)
	}
	// Every cell the row serves changed, in sorted order.
	if got := fmt.Sprint(publication.ChangedFieldKeys); got != "[assessment.assessment_state assessment.rationale assessment.subject_ref]" {
		t.Fatalf("changed field keys = %s", got)
	}
}

var errInjectedPublication = errors.New("injected publication failure")

// failingRecordChanges refuses every record-changed intent.
type failingRecordChanges struct{}

func (failingRecordChanges) AppendRecordChangedTx(context.Context, pgx.Tx, collaboration.RecordChangeIntentInput) error {
	return errInjectedPublication
}

func (failingRecordChanges) AppendRecordChangesTx(context.Context, pgx.Tx, []collaboration.RecordChangeIntentInput) error {
	return errInjectedPublication
}

type assessmentFacadePorts struct {
	referenceResult         *assessments.ReferenceAdmissionResult
	admittedReferences      assessments.CreateReferences
	failure                 string
	replay                  *assessments.CreateIdempotencyRecord
	projectionRowVersion    any
	projectionRowVersionSet bool
	participantCalls        int
	idempotencyStoreCalls   int
	calls                   []string
	changeSets              []assessments.CreateChangeSet
	histories               []assessments.CreateHistory
	publications            []assessments.CreatePublication
}

func (p *assessmentFacadePorts) AdmitCreateTx(
	_ context.Context,
	_ pgx.Tx,
	_ assessments.CreateIdempotencyKey,
) (assessments.CreateIdempotencyRecord, bool, error) {
	p.call("idempotency_lookup")
	if p.failure == "idempotency_lookup" {
		return assessments.CreateIdempotencyRecord{}, false, errors.New("injected idempotency lookup failure")
	}
	if p.replay != nil {
		return *p.replay, true, nil
	}
	return assessments.CreateIdempotencyRecord{}, false, nil
}

func (p *assessmentFacadePorts) StoreCreateTx(
	_ context.Context,
	_ pgx.Tx,
	_ assessments.CreateIdempotencyKey,
	receipt assessments.CreateIdempotencyRecord,
) error {
	p.call("idempotency_store")
	p.participantCalls++
	p.idempotencyStoreCalls++
	if err := p.inject("idempotency_store"); err != nil {
		return err
	}
	p.replay = &receipt
	return nil
}

func (p *assessmentFacadePorts) AdmitAssessmentReferencesTx(
	_ context.Context,
	_ pgx.Tx,
	_ uuid.UUID,
	refs assessments.CreateReferences,
) (assessments.ReferenceAdmissionResult, error) {
	p.call("references")
	p.participantCalls++
	p.admittedReferences = refs
	if err := p.inject("references"); err != nil {
		return assessments.ReferenceAdmissionResult{}, err
	}
	if p.referenceResult != nil {
		return *p.referenceResult, nil
	}
	return assessments.ReferenceAdmissionResult{SubjectValid: true, SupportValid: true}, nil
}

// RequireOpenTx stands in for the incident lifecycle port. A committed replay
// must return before it (REQ-01-590), and a fresh create must reach it before
// any reference admission or write (REQ-01-591).
func (p *assessmentFacadePorts) RequireOpenTx(_ context.Context, _ pgx.Tx, _ uuid.UUID) error {
	p.call("incident_lifecycle")
	p.participantCalls++
	return p.inject("incident_lifecycle")
}

func (p *assessmentFacadePorts) ValidateAssessmentAssessorTx(
	_ context.Context,
	_ pgx.Tx,
	_ uuid.UUID,
	_ uuid.UUID,
) (bool, error) {
	p.call("assessor")
	p.participantCalls++
	if err := p.inject("assessor"); err != nil {
		return false, err
	}
	return true, nil
}

func (p *assessmentFacadePorts) CreateAssessmentEnvelopeTx(
	ctx context.Context,
	tx pgx.Tx,
	create assessments.RecordEnvelopeCreate,
) (uuid.UUID, error) {
	p.call("records")
	p.participantCalls++
	if err := p.inject("records"); err != nil {
		return uuid.Nil, err
	}
	return records.NewStore().InsertTx(ctx, tx, records.InsertParams{
		IncidentID:      create.IncidentID,
		RecordType:      "assessment",
		CreatedByUserID: create.ActorID,
		CreatedAt:       create.Now,
		UpdatedByUserID: create.ActorID,
		UpdatedAt:       create.Now,
		RowVersion:      1,
	})
}

func (p *assessmentFacadePorts) ApplyInitialAssessmentSupportLinksTx(
	_ context.Context,
	_ pgx.Tx,
	_ uuid.UUID,
	_ uuid.UUID,
	_ uuid.UUID,
	_ []uuid.UUID,
	_ time.Time,
) ([]assessments.SupportLinkMutation, error) {
	p.call("support_links")
	p.participantCalls++
	if err := p.inject("support_links"); err != nil {
		return nil, err
	}
	return []assessments.SupportLinkMutation{}, nil
}

func (p *assessmentFacadePorts) OpenAssessmentCreateChangeSetTx(
	_ context.Context,
	_ pgx.Tx,
	open assessments.CreateChangeSet,
) (uuid.UUID, error) {
	p.call("change_set")
	p.participantCalls++
	if err := p.inject("change_set"); err != nil {
		return uuid.Nil, err
	}
	p.changeSets = append(p.changeSets, open)
	return uuid.New(), nil
}

func (p *assessmentFacadePorts) AppendAssessmentCreateHistoryTx(
	_ context.Context,
	_ pgx.Tx,
	history assessments.CreateHistory,
) error {
	p.call("history")
	p.participantCalls++
	if err := p.inject("history"); err != nil {
		return err
	}
	p.histories = append(p.histories, history)
	return nil
}

func (p *assessmentFacadePorts) PublishAssessmentCreatedTx(
	_ context.Context,
	_ pgx.Tx,
	publication assessments.CreatePublication,
) error {
	p.call("publication")
	p.participantCalls++
	if err := p.inject("publication"); err != nil {
		return err
	}
	p.publications = append(p.publications, publication)
	return nil
}

func (p *assessmentFacadePorts) RefreshAndLoadAssessmentRowTx(
	_ context.Context,
	_ pgx.Tx,
	recordID uuid.UUID,
) (map[string]any, error) {
	p.call("projection")
	p.participantCalls++
	if err := p.inject("projection"); err != nil {
		return nil, err
	}
	rowVersion := any(int64(1))
	if p.projectionRowVersionSet {
		rowVersion = p.projectionRowVersion
	}
	return map[string]any{
		"record_id":   recordID.String(),
		"row_version": rowVersion,
		"cells": map[string]any{
			"assessment.subject_ref":      map[string]any{"value": "subject"},
			"assessment.rationale":        map[string]any{"value": "rationale"},
			"assessment.assessment_state": map[string]any{"value": "confirmed"},
		},
	}, nil
}

func (p *assessmentFacadePorts) inject(participant string) error {
	if p.failure == participant {
		return errors.New("injected " + participant + " failure")
	}
	return nil
}

func (p *assessmentFacadePorts) call(participant string) {
	p.calls = append(p.calls, participant)
}

func newAssessmentFacadeForTest(
	t *testing.T,
	database dbport.DB,
	ports *assessmentFacadePorts,
) *assessments.Facade {
	t.Helper()
	facade, err := assessments.NewFacade(database, assessments.FacadeDependencies{
		CreateDependencies: assessments.CreateDependencies{
			References:  ports,
			Assessors:   ports,
			Records:     ports,
			Projections: ports,
			History:     ports,
			Publisher:   ports,
		},
		Idempotency:  ports,
		Incidents:    ports,
		SupportLinks: ports,
		ChangeSets:   ports,
	})
	if err != nil {
		t.Fatalf("construct assessment facade: %v", err)
	}
	return facade
}

func assessmentFacadeCommand(
	actorID uuid.UUID,
	incidentID uuid.UUID,
	subjectID uuid.UUID,
	clientTxnID string,
) assessments.CreateCommand {
	return assessments.CreateCommand{
		ActorUserID: actorID,
		IncidentID:  incidentID,
		Input: assessments.CreateInput{
			ClientTxnID:     clientTxnID,
			SubjectRef:      subjectID,
			SubjectType:     "host",
			AssessmentState: "confirmed",
			Rationale:       "Assessment facade transaction rationale.",
		},
		RequestID: "req-" + clientTxnID,
		Now:       time.Date(2026, 7, 30, 18, 0, 0, 0, time.UTC),
	}
}
