package assessments_test

import (
	"testing"

	"github.com/JochiRaider/cartulary/internal/app/assessmentassembly"
	"github.com/JochiRaider/cartulary/internal/modules/assessments"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

func TestAssessmentAssemblyConstructorsRejectInvalidDependencies(t *testing.T) {
	t.Parallel()

	validDatabase := assessmentAssemblyDatabase{}
	for _, constructor := range []struct {
		name      string
		wantError string
		construct func(dbport.DB) (any, error)
	}{
		{
			name: "reference admission", wantError: "compose assessment reference admission: database is required",
			construct: func(database dbport.DB) (any, error) {
				return assessmentassembly.NewReferenceAdmission(database, hostidentity.NewSourceFacts())
			},
		},
		{
			name: "assessor validator", wantError: "compose assessment assessor validator: database is required",
			construct: func(database dbport.DB) (any, error) {
				return assessmentassembly.NewAssessorValidator(database)
			},
		},
		{
			name: "record-envelope creator", wantError: "compose assessment record-envelope creator: database is required",
			construct: func(database dbport.DB) (any, error) {
				return assessmentassembly.NewRecordEnvelopeCreator(database)
			},
		},
	} {
		constructor := constructor
		t.Run(constructor.name, func(t *testing.T) {
			t.Parallel()
			for _, database := range []dbport.DB{nil, (*typedNilAssemblyDatabase)(nil)} {
				value, err := constructor.construct(database)
				if value != nil || err == nil || err.Error() != constructor.wantError {
					t.Fatalf("construction = value:%v err:%v, want nil and %q", value, err, constructor.wantError)
				}
			}
			if value, err := constructor.construct(validDatabase); value == nil || err != nil {
				t.Fatalf("valid construction = value:%v err:%v", value, err)
			}
		})
	}

	if value, err := assessmentassembly.NewReferenceAdmission(validDatabase, nil); value != nil || err == nil || err.Error() != "compose assessment reference admission: entity source facts are required" {
		t.Fatalf("nil entity source facts = value:%v err:%v", value, err)
	}

	for _, rows := range []assessmentprojection.Rows{nil, (*typedNilAssessmentRows)(nil)} {
		value, err := assessmentassembly.NewProjectionPort(rows)
		if value != nil || err == nil || err.Error() != "compose assessment projection port: rows are required" {
			t.Fatalf("invalid projection rows = value:%v err:%v", value, err)
		}
	}
	if value, err := assessmentassembly.NewProjectionPort(assessmentAssemblyRows{}); value == nil || err != nil {
		t.Fatalf("valid projection port = value:%v err:%v", value, err)
	}

	// The history and publication adapters are shared by every create path, so
	// each refuses a missing dependency once, at composition.
	if value, err := assessmentassembly.NewRevisionHistory(nil, assessmentConstructorConflictFields{}); value != nil || err == nil || err.Error() != "compose assessment revision history: revision appender is required" {
		t.Fatalf("nil revision appender = value:%v err:%v", value, err)
	}
	for _, fields := range []conflicts.FieldResolver{nil, (*typedNilConflictFields)(nil)} {
		value, err := assessmentassembly.NewRevisionHistory(&revisions.Appender{}, fields)
		if value != nil || err == nil || err.Error() != "compose assessment revision history: conflict fields are required" {
			t.Fatalf("invalid conflict fields = value:%v err:%v", value, err)
		}
	}
	if value, err := assessmentassembly.NewRevisionHistory(&revisions.Appender{}, assessmentConstructorConflictFields{}); value == nil || err != nil {
		t.Fatalf("valid revision history = value:%v err:%v", value, err)
	}
	for _, publications := range []collaboration.RecordChangedAppender{nil, (*typedNilRecordChangedAppender)(nil)} {
		value, err := assessmentassembly.NewCreatePublisher(publications)
		if value != nil || err == nil || err.Error() != "compose assessment create publisher: collaboration publication appender is required" {
			t.Fatalf("invalid publication appender = value:%v err:%v", value, err)
		}
	}
	if value, err := assessmentassembly.NewCreatePublisher(assessmentConstructorPublications{}); value == nil || err != nil {
		t.Fatalf("valid create publisher = value:%v err:%v", value, err)
	}

	// One builder composes the participants every create path shares. It
	// refuses each missing input with the message of the adapter that needs it.
	validHistory, err := assessmentassembly.NewRevisionHistory(&revisions.Appender{}, assessmentConstructorConflictFields{})
	if err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name         string
		database     dbport.DB
		entities     *hostidentity.SourceFacts
		rows         assessmentprojection.Rows
		history      *assessmentassembly.RevisionHistory
		publications collaboration.RecordChangedAppender
		wantError    string
	}{
		{
			name: "no revision history", database: validDatabase, entities: hostidentity.NewSourceFacts(),
			rows: assessmentAssemblyRows{}, publications: assessmentConstructorPublications{},
			wantError: "compose assessment create dependencies: revision history is required",
		},
		{
			name: "no database", entities: hostidentity.NewSourceFacts(),
			rows: assessmentAssemblyRows{}, history: validHistory, publications: assessmentConstructorPublications{},
			wantError: "compose assessment reference admission: database is required",
		},
		{
			name: "no entity source facts", database: validDatabase,
			rows: assessmentAssemblyRows{}, history: validHistory, publications: assessmentConstructorPublications{},
			wantError: "compose assessment reference admission: entity source facts are required",
		},
		{
			name: "no projection rows", database: validDatabase, entities: hostidentity.NewSourceFacts(),
			history: validHistory, publications: assessmentConstructorPublications{},
			wantError: "compose assessment projection port: rows are required",
		},
		{
			name: "no publication appender", database: validDatabase, entities: hostidentity.NewSourceFacts(),
			rows: assessmentAssemblyRows{}, history: validHistory,
			wantError: "compose assessment create publisher: collaboration publication appender is required",
		},
	} {
		set, err := assessmentassembly.NewCreateDependencies(test.database, test.entities, test.rows, test.history, test.publications)
		if set != (assessments.CreateDependencies{}) || err == nil || err.Error() != test.wantError {
			t.Fatalf("create dependencies with %s = %#v err:%v, want none and %q", test.name, set, err, test.wantError)
		}
	}
	set, err := assessmentassembly.NewCreateDependencies(
		validDatabase, hostidentity.NewSourceFacts(), assessmentAssemblyRows{}, validHistory, assessmentConstructorPublications{},
	)
	if err != nil || set.History != assessments.CreateHistoryAppender(validHistory) {
		t.Fatalf("valid create dependencies = %#v err:%v", set, err)
	}
	// Both create facades accept the set as built: no participant is absent.
	if facade, err := assessments.NewImportCreateFacade(assessments.AssessmentsViewSchemaID, "assessments.import_create", set); facade == nil || err != nil {
		t.Fatalf("import facade over the built set = %v err:%v", facade, err)
	}

	// Rollback cannot admit a restored subject without the record-scope port.
	for _, scopes := range []assessments.RecordScopeReader{nil, (*typedNilRecordScopes)(nil)} {
		contribution, err := assessments.RevisionProviderContribution(scopes)
		if len(contribution.Records) != 0 || err == nil || err.Error() != "construct assessment revision contribution: record-scope reader is required" {
			t.Fatalf("invalid record-scope reader = records:%d err:%v", len(contribution.Records), err)
		}
	}
	contribution, err := assessments.RevisionProviderContribution(assessmentassembly.NewRecordScopeReader())
	if err != nil || len(contribution.Records) != 1 || contribution.Records[0].RowRollbackProvider == nil {
		t.Fatalf("valid revision contribution = %+v err:%v", contribution, err)
	}
	// The owner withholds whole-row restore; the provider serves the other scopes.
	if contribution.Records[0].WholeRowRestore != revisions.WholeRowRestoreNotLegal {
		t.Fatalf("assessment whole-row restore declaration = %v, want not legal", contribution.Records[0].WholeRowRestore)
	}

	// Incident Bundle apply cannot admit an imported row without it either.
	for _, scopes := range []assessments.RecordScopeReader{nil, (*typedNilRecordScopes)(nil)} {
		port, err := assessments.NewIncidentBundleSourcePort(scopes, assessmentassembly.NewMergedSubjectReader())
		if port != nil || err == nil || err.Error() != "construct assessment incident bundle source port: record-scope reader is required" {
			t.Fatalf("invalid record-scope reader = port:%v err:%v", port, err)
		}
	}
	// Nor can it refuse a subject that is a merged entity without the reader
	// that says which ones are.
	for _, merged := range []assessments.MergedSubjectReader{nil, (*typedNilMergedSubjects)(nil)} {
		port, err := assessments.NewIncidentBundleSourcePort(assessmentassembly.NewRecordScopeReader(), merged)
		if port != nil || err == nil || err.Error() != "construct assessment incident bundle source port: merged-subject reader is required" {
			t.Fatalf("invalid merged-subject reader = port:%v err:%v", port, err)
		}
	}
	if port, err := assessments.NewIncidentBundleSourcePort(assessmentassembly.NewRecordScopeReader(), assessmentassembly.NewMergedSubjectReader()); port == nil || err != nil {
		t.Fatalf("valid incident bundle source port = port:%v err:%v", port, err)
	}
}

func TestAssessmentMergeAssemblyRejectsNilAndTypedNilDependencies(t *testing.T) {
	t.Parallel()

	validRows := assessmentAssemblyRows{}
	validSnapshots := assessmentMergeSnapshotStub{}
	for _, rows := range []assessmentprojection.Rows{nil, (*typedNilAssessmentRows)(nil)} {
		effects, err := assessmentassembly.NewMergeEffects(rows, validSnapshots)
		if effects != nil || err == nil || err.Error() != "compose assessment merge effects: projection rows are required" {
			t.Fatalf("invalid merge rows = effects:%v err:%v", effects, err)
		}
	}
	for _, snapshots := range []assessments.MergeSnapshotCapturePort{nil, (*typedNilAssemblySnapshots)(nil)} {
		effects, err := assessmentassembly.NewMergeEffects(validRows, snapshots)
		if effects != nil || err == nil || err.Error() != "compose assessment merge effects: snapshot capture port is required" {
			t.Fatalf("invalid merge snapshots = effects:%v err:%v", effects, err)
		}
	}
	if effects, err := assessmentassembly.NewMergeEffects(validRows, validSnapshots); effects == nil || err != nil {
		t.Fatalf("valid merge assembly = effects:%v err:%v", effects, err)
	}
}

type assessmentAssemblyDatabase struct{ dbport.DB }
type typedNilAssemblyDatabase struct{ dbport.DB }
type assessmentAssemblyRows struct{ assessmentprojection.Rows }
type typedNilAssessmentRows struct{ assessmentprojection.Rows }
type typedNilRecordScopes struct{ assessments.RecordScopeReader }
type typedNilMergedSubjects struct {
	assessments.MergedSubjectReader
}
type typedNilAssemblySnapshots struct {
	assessments.MergeSnapshotCapturePort
}
