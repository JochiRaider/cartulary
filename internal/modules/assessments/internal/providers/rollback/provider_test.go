package rollback

import (
	"context"
	"encoding/json"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/modules/assessments/internal/recordscope"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/rollbackcontract"
)

var retainedAssessor = uuid.MustParse("44444444-4444-4444-8444-444444444444")

// retainedValue is the retained value of a legal Assessment: its record
// envelope and its complete source. change edits the source.
func retainedValue(incident, assessment, subject uuid.UUID, change func(source map[string]any)) map[string]any {
	source := map[string]any{
		"record_id":          assessment.String(),
		"incident_id":        incident.String(),
		"subject_record_id":  subject.String(),
		"subject_type":       "host",
		"assessment_state":   "suspected",
		"confidence_score":   json.Number("25"),
		"rationale":          "Retained rationale.",
		"assessor_user_id":   retainedAssessor.String(),
		"assessed_at":        "2026-01-02T03:04:05.000006Z",
		"created_at":         "2026-01-01T00:00:00Z",
		"updated_at":         "2026-01-03T00:00:00Z",
		"deleted_at":         nil,
		"deleted_by_user_id": nil,
	}
	if change != nil {
		change(source)
	}
	return map[string]any{
		"snapshot_schema_id": "cartulary.revisions.snapshot.assessment.v1",
		"record": map[string]any{
			"record_id": assessment.String(), "incident_id": incident.String(), "record_type": "assessment",
		},
		"source": source,
	}
}

// set returns a source change that gives one member a value.
func set(member string, value any) func(map[string]any) {
	return func(source map[string]any) { source[member] = value }
}

func TestProviderRestoresTheRetainedSource(t *testing.T) {
	t.Parallel()
	incident, scoredID, unscoredID := uuid.New(), uuid.New(), uuid.New()
	host, identity, assessor := uuid.New(), uuid.New(), uuid.New()
	now := time.Date(2026, 2, 1, 12, 0, 0, 0, time.FixedZone("", 3600))
	scored := retainedValue(incident, scoredID, host, set("assessor_user_id", assessor.String()))
	// Derived cells beside the source are never read.
	scored["cells"] = map[string]any{
		"assessment.confidence_band":  map[string]any{"value": "high"},
		"assessment.confidence_score": map[string]any{"value": 99},
	}
	unscored := retainedValue(incident, unscoredID, identity, func(source map[string]any) {
		source["subject_type"], source["assessment_state"], source["confidence_score"] = "identity", "cleared", nil
		source["rationale"], source["assessed_at"] = "Evidence\n\tReason", "2000-01-01T00:00:00Z"
	})
	provider := NewProvider(fixedScopes{
		host:     {IncidentID: incident, RecordType: "host"},
		identity: {IncidentID: incident, RecordType: "identity"},
	})
	for _, value := range []map[string]any{scored, unscored} {
		if err := provider.ValidateRollbackValue(value); err != nil {
			t.Fatalf("complete retained value: %v", err)
		}
	}
	tx := &assessmentRestoreTx{current: map[uuid.UUID]uuid.UUID{scoredID: incident, unscoredID: incident}}
	if err := provider.RestoreRowsTx(t.Context(), tx, []rollbackcontract.RestoreRequest{
		{RecordID: scoredID, Now: now, RetainedValue: scored},
		{RecordID: unscoredID, Now: now, RetainedValue: unscored},
	}); err != nil {
		t.Fatal(err)
	}
	if tx.queries != 1 || tx.writes != 1 {
		t.Fatalf("restore ran %d source reads and %d writes, want one of each", tx.queries, tx.writes)
	}
	// Every restored column takes the retained member, whatever the stored
	// row holds; the score binds as an integer or as null.
	want := []restoredRow{
		{
			recordID: scoredID, subjectID: host, subjectType: "host", state: "suspected", score: 25,
			rationale: "Retained rationale.", assessor: assessor,
			assessedAt: "2026-01-02T03:04:05.000006Z", updatedAt: "2026-02-01T11:00:00Z",
		},
		{
			recordID: unscoredID, subjectID: identity, subjectType: "identity", state: "cleared", score: nil,
			rationale: "Evidence\n\tReason", assessor: retainedAssessor,
			assessedAt: "2000-01-01T00:00:00Z", updatedAt: "2026-02-01T11:00:00Z",
		},
	}
	if got := tx.restored(t); !reflect.DeepEqual(got, want) {
		t.Fatalf("restored rows = %#v, want %#v", got, want)
	}
	// A restore changes neither deletion member: whether an Assessment is
	// deleted is the delete and restore routes' to change.
	for _, column := range []string{"deleted_at", "deleted_by_user_id"} {
		if strings.Contains(tx.statement, column) {
			t.Fatalf("restore statement names %s:\n%s", column, tx.statement)
		}
	}
	// A projection row has no source and is not a retained value.
	projectionRow := map[string]any{"cells": map[string]any{"assessment.rationale": map[string]any{"value": "legacy"}}}
	if err := provider.ValidateRollbackValue(projectionRow); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
		t.Fatalf("projection row = %v, want target-not-reversible", err)
	}
}

func TestProviderRejectsInvalidOwnerInvariants(t *testing.T) {
	t.Parallel()
	incident, assessment, subject := uuid.New(), uuid.New(), uuid.New()
	provider := NewProvider(fixedScopes{subject: {IncidentID: incident, RecordType: "host"}})
	value := func(change func(map[string]any)) map[string]any {
		return retainedValue(incident, assessment, subject, change)
	}
	// A retained score is an exact integer of the confidence range or null,
	// and a retained rationale is in its stored form (REQ-01-491).
	for name, change := range map[string]func(map[string]any){
		"the least score":                     set("confidence_score", json.Number("0")),
		"an inner score":                      set("confidence_score", json.Number("25")),
		"the greatest score":                  set("confidence_score", json.Number("100")),
		"no score":                            set("confidence_score", nil),
		"a rationale with line and tab":       set("rationale", "Evidence\n\tReason"),
		"a rationale with a format character": set("rationale", "Reason\u200B"),
		"a rationale of the greatest length":  set("rationale", strings.Repeat("\u00e9", 16384)),
	} {
		if err := provider.ValidateRollbackValue(value(change)); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	// A refused value is refused by validation and by restore, and restore
	// neither reads nor writes for it.
	for name, refused := range map[string]map[string]any{
		"a subject type outside the vocabulary": value(set("subject_type", "artifact")),
		"a null subject":                        value(set("subject_record_id", nil)),
		"a state outside the vocabulary":        value(set("assessment_state", "open")),
		"a score below the range":               value(set("confidence_score", json.Number("-1"))),
		"a score above the range":               value(set("confidence_score", json.Number("101"))),
		"a score with a fraction":               value(set("confidence_score", json.Number("0.5"))),
		"a score beyond an integer":             value(set("confidence_score", json.Number("9223372036854775807"))),
		"a binary score above the range":        value(set("confidence_score", float64(101))),
		"a rationale that is not text":          value(set("rationale", 7)),
		"a null rationale":                      value(set("rationale", nil)),
		"an empty rationale":                    value(set("rationale", "")),
		"a rationale with outer spaces":         value(set("rationale", " Reason ")),
		"a rationale with a carriage return":    value(set("rationale", "Reason\rmore")),
		"a rationale with a C1 control":         value(set("rationale", "Reason\u0085")),
		"a rationale beyond the length":         value(set("rationale", strings.Repeat("x", 16385))),
		"a null assessment instant":             value(set("assessed_at", nil)),
		"a projection row without a source": {
			"cells": map[string]any{"assessment.rationale": map[string]any{"value": "legacy"}},
		},
		// A retained value is restored whole or refused: its source is the
		// complete stored value, of its own record envelope, of a legal
		// assessment.
		"a source with one member":         {"source": map[string]any{"rationale": "Retained rationale."}},
		"a source without a member":        value(func(source map[string]any) { delete(source, "created_at") }),
		"a source with a derived member":   value(set("confidence_band", "low")),
		"an instant that is not text":      value(set("assessed_at", 7)),
		"an instant with an offset":        value(set("assessed_at", "2026-01-02T04:04:05.000006+01:00")),
		"an upper-case identifier":         value(set("subject_record_id", strings.ToUpper(subject.String()))),
		"a binary score":                   value(set("confidence_score", float64(25))),
		"a score with a sign on zero":      value(set("confidence_score", json.Number("-0"))),
		"a source of another record":       value(set("record_id", uuid.NewString())),
		"a source of another incident":     value(set("incident_id", uuid.NewString())),
		"a subject that is the assessment": value(set("subject_record_id", assessment.String())),
		"an update before the creation":    value(set("updated_at", "2025-12-31T00:00:00Z")),
		"a deletion without its actor":     value(set("deleted_at", "2026-01-02T00:00:00Z")),
		"a value without a record envelope": func() map[string]any {
			bare := value(nil)
			delete(bare, "record")
			return bare
		}(),
	} {
		if err := provider.ValidateRollbackValue(refused); !errors.Is(err, rollbackcontract.ErrTargetNotReversible) {
			t.Fatalf("%s: validation = %v, want target-not-reversible", name, err)
		}
		tx := &assessmentRestoreTx{current: map[uuid.UUID]uuid.UUID{assessment: incident}}
		err := provider.RestoreRowsTx(t.Context(), tx, []rollbackcontract.RestoreRequest{{RecordID: assessment, RetainedValue: refused}})
		if !errors.Is(err, rollbackcontract.ErrTargetNotReversible) || tx.queries != 0 || tx.writes != 0 {
			t.Fatalf("%s: restore = %v with %d source reads and %d writes, want target-not-reversible and none", name, err, tx.queries, tx.writes)
		}
	}
	t.Run("a restored subject is admitted from its record scope", func(t *testing.T) {
		incident, foreign := uuid.New(), uuid.New()
		assessment, second, absent, moved := uuid.New(), uuid.New(), uuid.New(), uuid.New()
		currentSubject, retainedSubject := uuid.New(), uuid.New()
		current := map[uuid.UUID]uuid.UUID{assessment: incident, second: incident, moved: foreign}
		retained := func(record, subject uuid.UUID, subjectType string) map[string]any {
			return retainedValue(incident, record, subject, set("subject_type", subjectType))
		}
		for _, test := range []struct {
			name     string
			scopes   fixedScopes
			requests []rollbackcontract.RestoreRequest
			want     error
			// wantSubjects are the subject identifiers the port must be asked for.
			wantSubjects []uuid.UUID
			// noRead marks a request that is refused before the source read.
			noRead bool
		}{
			{
				name:     "a value restores only the record of its source",
				scopes:   fixedScopes{currentSubject: {IncidentID: incident, RecordType: "host"}},
				requests: []rollbackcontract.RestoreRequest{{RecordID: second, RetainedValue: retained(assessment, currentSubject, "host")}},
				want:     rollbackcontract.ErrTargetNotReversible,
				noRead:   true,
			},
			{
				name:     "a source row in another incident is not reversible",
				scopes:   fixedScopes{currentSubject: {IncidentID: incident, RecordType: "host"}},
				requests: []rollbackcontract.RestoreRequest{{RecordID: moved, RetainedValue: retained(moved, currentSubject, "host")}},
				want:     rollbackcontract.ErrTargetNotReversible,
			},
			{
				name:         "a retained subject and type replace the current ones",
				scopes:       fixedScopes{retainedSubject: {IncidentID: incident, RecordType: "identity"}},
				requests:     []rollbackcontract.RestoreRequest{{RecordID: assessment, RetainedValue: retained(assessment, retainedSubject, "identity")}},
				wantSubjects: []uuid.UUID{retainedSubject},
			},
			{
				name:     "an Assessment without a source row is not found",
				scopes:   fixedScopes{currentSubject: {IncidentID: incident, RecordType: "host"}},
				requests: []rollbackcontract.RestoreRequest{{RecordID: absent, RetainedValue: retained(absent, currentSubject, "host")}},
				want:     rollbackcontract.ErrTargetNotFound,
			},
			{
				name:         "a subject without an envelope is not reversible",
				scopes:       fixedScopes{},
				requests:     []rollbackcontract.RestoreRequest{{RecordID: assessment, RetainedValue: retained(assessment, retainedSubject, "host")}},
				want:         rollbackcontract.ErrTargetNotReversible,
				wantSubjects: []uuid.UUID{retainedSubject},
			},
			{
				name:         "a subject in another incident is not reversible",
				scopes:       fixedScopes{retainedSubject: {IncidentID: foreign, RecordType: "host"}},
				requests:     []rollbackcontract.RestoreRequest{{RecordID: assessment, RetainedValue: retained(assessment, retainedSubject, "host")}},
				want:         rollbackcontract.ErrTargetNotReversible,
				wantSubjects: []uuid.UUID{retainedSubject},
			},
			{
				name:         "a subject of another type is not reversible",
				scopes:       fixedScopes{retainedSubject: {IncidentID: incident, RecordType: "identity"}},
				requests:     []rollbackcontract.RestoreRequest{{RecordID: assessment, RetainedValue: retained(assessment, retainedSubject, "host")}},
				want:         rollbackcontract.ErrTargetNotReversible,
				wantSubjects: []uuid.UUID{retainedSubject},
			},
			{
				name:   "a batch whose last subject fails writes nothing",
				scopes: fixedScopes{currentSubject: {IncidentID: incident, RecordType: "host"}},
				requests: []rollbackcontract.RestoreRequest{
					{RecordID: assessment, RetainedValue: retained(assessment, currentSubject, "host")},
					{RecordID: second, RetainedValue: retained(second, retainedSubject, "host")},
				},
				want:         rollbackcontract.ErrTargetNotReversible,
				wantSubjects: []uuid.UUID{currentSubject, retainedSubject},
			},
		} {
			t.Run(test.name, func(t *testing.T) {
				tx := &assessmentRestoreTx{current: current}
				asked := &recordingScopes{scopes: test.scopes}
				err := NewProvider(asked).RestoreRowsTx(t.Context(), tx, test.requests)
				if !errors.Is(err, test.want) || (test.want == nil && err != nil) {
					t.Fatalf("restore = %v, want %v", err, test.want)
				}
				wantWrites := 1
				if test.want != nil {
					wantWrites = 0
				}
				wantReads := 1
				if test.noRead {
					wantReads = 0
				}
				if tx.queries != wantReads || tx.writes != wantWrites {
					t.Fatalf("restore ran %d source reads and %d writes, want %d and %d", tx.queries, tx.writes, wantReads, wantWrites)
				}
				if !reflect.DeepEqual(asked.asked, test.wantSubjects) {
					t.Fatalf("record scopes asked for %v, want %v", asked.asked, test.wantSubjects)
				}
			})
		}
	})
}

// fixedScopes answers the record-scope port from a fixed set of envelopes.
type fixedScopes map[uuid.UUID]recordscope.Scope

func (scopes fixedScopes) LoadRecordScopesTx(_ context.Context, _ pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]recordscope.Scope, error) {
	found := make(map[uuid.UUID]recordscope.Scope, len(recordIDs))
	for _, recordID := range recordIDs {
		if scope, ok := scopes[recordID]; ok {
			found[recordID] = scope
		}
	}
	return found, nil
}

// recordingScopes also keeps the identifiers of its one read.
type recordingScopes struct {
	scopes fixedScopes
	asked  []uuid.UUID
}

func (r *recordingScopes) LoadRecordScopesTx(ctx context.Context, tx pgx.Tx, recordIDs []uuid.UUID) (map[uuid.UUID]recordscope.Scope, error) {
	r.asked = append(r.asked, recordIDs...)
	return r.scopes.LoadRecordScopesTx(ctx, tx, recordIDs)
}

// This double witnesses the driver argument boundary, not database execution.
// Its one query is the provider's read of its own source rows: the incident
// of each requested Assessment that has one.
type assessmentRestoreTx struct {
	pgx.Tx
	current         map[uuid.UUID]uuid.UUID
	queries, writes int
	statement       string
	args            []any
}

func (tx *assessmentRestoreTx) Query(_ context.Context, _ string, args ...any) (pgx.Rows, error) {
	tx.queries++
	rows := &assessmentRestoreRows{}
	for _, recordID := range args[0].([]uuid.UUID) {
		incidentID, found := tx.current[recordID]
		if !found {
			continue
		}
		rows.scans = append(rows.scans, func(dest ...any) {
			*(dest[0].(*uuid.UUID)) = recordID
			*(dest[1].(*uuid.UUID)) = incidentID
		})
	}
	return rows, nil
}

func (tx *assessmentRestoreTx) Exec(_ context.Context, statement string, args ...any) (pgconn.CommandTag, error) {
	tx.writes++
	tx.statement = statement
	tx.args = append([]any(nil), args...)
	return pgconn.NewCommandTag("UPDATE 1"), nil
}

// restoredRow is what the restore statement writes to one Assessment. The
// score keeps its bound Go value; the instants are bound as timestamps and
// shown in RFC 3339 form.
type restoredRow struct {
	recordID, subjectID, assessor uuid.UUID
	subjectType, state, rationale string
	score                         any
	assessedAt, updatedAt         string
}

// restored reads the rows of the one restore statement from its parameters,
// one array for each parameter.
func (tx *assessmentRestoreTx) restored(t *testing.T) []restoredRow {
	t.Helper()
	if len(tx.args) != 9 {
		t.Fatalf("restore statement has %d parameters, want 9", len(tx.args))
	}
	column := func(index int) []any { return tx.args[index].([]any) }
	rows := make([]restoredRow, len(column(0)))
	for row := range rows {
		rows[row] = restoredRow{
			recordID: column(0)[row].(uuid.UUID), subjectID: column(1)[row].(uuid.UUID), assessor: column(6)[row].(uuid.UUID),
			subjectType: column(2)[row].(string), state: column(3)[row].(string), rationale: column(5)[row].(string),
			score:      column(4)[row],
			assessedAt: column(7)[row].(time.Time).Format(time.RFC3339Nano), updatedAt: column(8)[row].(time.Time).Format(time.RFC3339Nano),
		}
	}
	return rows
}

// assessmentRestoreRows yields one row for each scan.
type assessmentRestoreRows struct {
	pgx.Rows
	scans []func(...any)
	next  int
}

func (rows *assessmentRestoreRows) Next() bool {
	if rows.next >= len(rows.scans) {
		return false
	}
	rows.next++
	return true
}

func (rows *assessmentRestoreRows) Scan(dest ...any) error {
	rows.scans[rows.next-1](dest...)
	return nil
}

func (rows *assessmentRestoreRows) Close()     {}
func (rows *assessmentRestoreRows) Err() error { return nil }
