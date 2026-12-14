package importassembly

import (
	"context"
	"reflect"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/JochiRaider/cartulary/internal/app/indicatorassembly"
	"github.com/JochiRaider/cartulary/internal/modules/artifacts"
	artifactprojection "github.com/JochiRaider/cartulary/internal/modules/artifacts/workbookprojection"
	assessmentprojection "github.com/JochiRaider/cartulary/internal/modules/assessments/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	entityports "github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/imports/ownerfacade"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/indicators"
	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
	partyprojection "github.com/JochiRaider/cartulary/internal/modules/parties/workbookprojection"
	referencefixture "github.com/JochiRaider/cartulary/internal/modules/reference_data/testsupport"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	conflicttokens "github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/modules/tasksdecisions"
	taskdecisionprojection "github.com/JochiRaider/cartulary/internal/modules/tasksdecisions/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/timeline"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
)

func TestOwnerCreateRegistryComposesEveryCurrentViewTarget(t *testing.T) {
	t.Parallel()

	registry, err := NewOwnerCreateRegistry(OwnerRegistryDependencies{
		ConflictFields:          inertConflictFields{},
		Postgres:                inertOwnerRegistryDB{},
		RevisionAppender:        &revisions.Appender{},
		Collaboration:           inertIntentAppender{},
		Timeline:                inertTimelineFacade(),
		EntityProjections:       inertEntityProjectionWriter{},
		AssessmentProjections:   inertAssessmentProjectionRows{},
		ArtifactProjections:     inertArtifactProjectionRows{},
		Evidence:                inertEvidenceOwnerFacade(t),
		PartyProjections:        inertPartyProjectionRows{},
		TaskDecisionProjections: inertTaskDecisionProjectionRows{},
		Indicators:              inertIndicatorOwner(),
	})
	if err != nil {
		t.Fatalf("compose owner-create registry: %v", err)
	}
	bindings := registry.Bindings()
	byTarget := make(map[string]string, len(bindings))
	for _, binding := range bindings {
		if _, duplicate := byTarget[binding.TargetViewSchemaID]; duplicate {
			t.Fatalf("duplicate owner-create target %s", binding.TargetViewSchemaID)
		}
		byTarget[binding.TargetViewSchemaID] = binding.FacadeID
	}
	want := map[string]string{
		"cartulary.view.hosts.v1":         "entities.host.import_create",
		"cartulary.view.identities.v1":    "entities.identity.import_create",
		"cartulary.view.evidence.v1":      "evidence.import_create",
		"cartulary.view.indicators.v1":    "indicators.import_create",
		"cartulary.view.parties.v1":       "parties.import_create",
		"cartulary.view.task_requests.v1": "tasksdecisions.task_request.import_create",
		"cartulary.view.decisions.v1":     "tasksdecisions.decision.import_create",
		"cartulary.view.notes.v1":         "artifacts.note.import_create",
		"cartulary.view.timeline.v2":      "timeline.import_create",
		"cartulary.view.assessments.v1":   "assessments.import_create",
		"cartulary.view.comm_log.v1":      "artifacts.import_create",
		"cartulary.view.handoff.v1":       "artifacts.import_create",
		"cartulary.view.status_review.v1": "artifacts.import_create",
		"cartulary.view.lesson.v1":        "artifacts.import_create",
	}
	if !reflect.DeepEqual(byTarget, want) {
		t.Fatalf("owner-create bindings = %#v, want %#v", byTarget, want)
	}
}

func TestIndicatorOwnerContributionRejectsGeneratedCatalogIdentityDrift(t *testing.T) {
	t.Parallel()

	for _, test := range []struct {
		name         string
		viewSchemaID string
		facadeID     string
	}{
		{name: "view schema", viewSchemaID: "cartulary.view.indicators.v2", facadeID: "indicators.import_create"},
		{name: "facade", viewSchemaID: indicators.ViewSchemaID, facadeID: "indicators.import_create.v2"},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			facade, err := newOwnerCreateFacade(
				"module.indicators@1",
				test.viewSchemaID,
				test.facadeID,
				OwnerRegistryDependencies{Indicators: inertIndicatorOwner()},
				artifacts.ImportDependencies{},
				tasksdecisions.ImportDependencies{},
			)
			if err == nil || facade != nil {
				t.Fatalf("mismatched catalog contribution = %#v, error=%v", facade, err)
			}
		})
	}
}

func TestOwnerCreateRegistryConsumesNarrowEvidenceFacade(t *testing.T) {
	t.Parallel()

	dependencies := reflect.TypeOf(OwnerRegistryDependencies{})
	field, present := dependencies.FieldByName("Evidence")
	if !present {
		t.Fatal("owner registry dependencies omit the Evidence facade")
	}
	wantType := reflect.TypeOf((*ownerfacade.ImportOwnerCreateFacade)(nil)).Elem()
	if field.Type != wantType {
		t.Fatalf("Evidence dependency type = %v, want %v", field.Type, wantType)
	}
	if _, present := dependencies.FieldByName("EvidenceProjections"); present {
		t.Fatal("owner registry dependencies reconstruct Evidence from projection rows")
	}
}

func TestOwnerCreateRegistryRequiresCompositionDependencies(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		deps OwnerRegistryDependencies
	}{
		{
			name: "postgres",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "revisions",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "intents",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "timeline",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "entity projections",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "assessment projections",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "artifact projections",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "evidence owner facade",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "party projections",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
				Indicators:              inertIndicatorOwner(),
			},
		},
		{
			name: "task/decision projections",
			deps: OwnerRegistryDependencies{
				ConflictFields:        inertConflictFields{},
				Postgres:              inertOwnerRegistryDB{},
				RevisionAppender:      &revisions.Appender{},
				Collaboration:         inertIntentAppender{},
				Timeline:              inertTimelineFacade(),
				EntityProjections:     inertEntityProjectionWriter{},
				AssessmentProjections: inertAssessmentProjectionRows{},
				ArtifactProjections:   inertArtifactProjectionRows{},
				Evidence:              inertEvidenceOwnerFacade(t),
				PartyProjections:      inertPartyProjectionRows{},
				Indicators:            inertIndicatorOwner(),
			},
		},
		{
			name: "indicators",
			deps: OwnerRegistryDependencies{
				ConflictFields:          inertConflictFields{},
				Postgres:                inertOwnerRegistryDB{},
				RevisionAppender:        &revisions.Appender{},
				Collaboration:           inertIntentAppender{},
				Timeline:                inertTimelineFacade(),
				EntityProjections:       inertEntityProjectionWriter{},
				AssessmentProjections:   inertAssessmentProjectionRows{},
				ArtifactProjections:     inertArtifactProjectionRows{},
				Evidence:                inertEvidenceOwnerFacade(t),
				PartyProjections:        inertPartyProjectionRows{},
				TaskDecisionProjections: inertTaskDecisionProjectionRows{},
			},
		},
	}
	tests = append(tests, struct {
		name string
		deps OwnerRegistryDependencies
	}{
		name: "conflict fields",
		deps: OwnerRegistryDependencies{
			Postgres:                inertOwnerRegistryDB{},
			RevisionAppender:        &revisions.Appender{},
			Collaboration:           inertIntentAppender{},
			Timeline:                inertTimelineFacade(),
			EntityProjections:       inertEntityProjectionWriter{},
			AssessmentProjections:   inertAssessmentProjectionRows{},
			ArtifactProjections:     inertArtifactProjectionRows{},
			Evidence:                inertEvidenceOwnerFacade(t),
			PartyProjections:        inertPartyProjectionRows{},
			TaskDecisionProjections: inertTaskDecisionProjectionRows{},
			Indicators:              inertIndicatorOwner(),
		},
	})
	for _, test := range tests {
		test := test
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewOwnerCreateRegistry(test.deps); err == nil {
				t.Fatalf("missing %s dependency unexpectedly succeeded", test.name)
			}
		})
	}
}

type inertConflictFields struct {
	conflicttokens.FieldResolver
}

type inertEntityProjectionWriter struct {
	entityports.MutationRows
}

type inertAssessmentProjectionRows struct {
	assessmentprojection.Rows
}

type inertArtifactProjectionRows struct {
	artifactprojection.Rows
}

type inertPartyProjectionRows struct {
	partyprojection.Rows
}

type inertTaskDecisionProjectionRows struct {
	taskdecisionprojection.MutationRows
}

type inertIndicatorProjectionRows struct {
	indicatorprojection.Rows
}

type inertIndicatorSourceText struct {
	indicators.SourceTextPort
}

type inertIndicatorRecordEnvelopes struct {
	indicators.RecordEnvelopePort
}

func inertIndicatorOwner() *indicators.Application {
	owner, err := indicators.NewApplication(indicators.ApplicationDependencies{
		ReferencePacks:  referencefixture.IndicatorRegistry{},
		Postgres:        inertOwnerRegistryDB{},
		Idempotency:     indicatorassembly.NewIdempotencyPort(authn.NewStore(inertOwnerRegistryDB{})),
		IncidentState:   admission.NewChecker(inertOwnerRegistryDB{}),
		Revisions:       &revisions.Appender{},
		Collaboration:   inertIntentAppender{},
		RecordEnvelopes: inertIndicatorRecordEnvelopes{},
		Projections:     inertIndicatorProjectionRows{},
		SourceText:      inertIndicatorSourceText{},
		ConflictFields:  inertConflictFields{},
		Clock:           func() time.Time { return time.Unix(0, 0).UTC() },
	})
	if err != nil {
		panic(err)
	}
	return owner
}

func inertTimelineFacade() *timeline.Facade {
	return timeline.NewFacade(
		inertOwnerRegistryDB{},
		timeline.Collaborators{},
		conflicttokens.ConflictTokenCodec{},
	)
}

func inertEvidenceOwnerFacade(t testing.TB) ownerfacade.ImportOwnerCreateFacade {
	t.Helper()
	facade, err := ownerfacade.NewImportOwnerCreateFacade(
		ownerfacade.ImportOwnerCreateBinding{
			TargetViewSchemaID: "cartulary.view.evidence.v1",
			FacadeID:           "evidence.import_create",
		},
		func(context.Context, pgx.Tx, ownerfacade.ImportOwnerCreateCommand) (ownerfacade.ImportOwnerCreateResponse, error) {
			panic("owner registry construction must not invoke the Evidence facade")
		},
	)
	if err != nil {
		t.Fatalf("compose inert Evidence owner facade: %v", err)
	}
	return facade
}

type inertOwnerRegistryDB struct{}

func (inertOwnerRegistryDB) Exec(
	context.Context,
	string,
	...any,
) (pgconn.CommandTag, error) {
	panic("owner registry construction must not execute SQL")
}

func (inertOwnerRegistryDB) Query(
	context.Context,
	string,
	...any,
) (pgx.Rows, error) {
	panic("owner registry construction must not query SQL")
}

func (inertOwnerRegistryDB) QueryRow(
	context.Context,
	string,
	...any,
) pgx.Row {
	panic("owner registry construction must not query SQL")
}

func (inertOwnerRegistryDB) BeginTx(
	context.Context,
	pgx.TxOptions,
) (pgx.Tx, error) {
	panic("owner registry construction must not begin a transaction")
}

type inertIntentAppender struct{}

func (inertIntentAppender) AppendRecordChangedTx(
	context.Context,
	pgx.Tx,
	collaboration.RecordChangeIntentInput,
) error {
	panic("owner registry construction must not append intents")
}

func (inertIntentAppender) AppendRecordChangesTx(
	context.Context,
	pgx.Tx,
	[]collaboration.RecordChangeIntentInput,
) error {
	panic("owner registry construction must not append intents")
}
