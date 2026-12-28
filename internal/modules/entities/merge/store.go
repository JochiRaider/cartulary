package merge

import (
	"context"
	"fmt"
	"reflect"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/hostidentity"
	"github.com/JochiRaider/cartulary/internal/modules/entities/mentions"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type Store struct {
	pool           dbport.DB
	authStore      *authn.Store
	incidentAccess *admission.Checker
	hostIdentity   *hostidentity.MergeCapability
	ports          entityStorePorts
}

// RecordEffectsPort is the record bookkeeping Revisions shares between
// delete, restore, rollback and the merge (revisions.OperationEffects): the
// scope the merge locks, the commit of each assessment it repoints, and the
// refresh and publication of every record whose read model the merge changes.
type RecordEffectsPort interface {
	ScopeTx(context.Context, pgx.Tx, uuid.UUID, []uuid.UUID) ([]uuid.UUID, error)
	BeginTx(context.Context, pgx.Tx, revisions.OperationRecords) (*revisions.OperationRun, error)
}

type MentionEffectsPort interface {
	RepointMergedMentionsTx(context.Context, pgx.Tx, mentions.RepointMergedMentionsCommand) (mentions.RepointMergedMentionsResult, error)
}

// StoreDependencies are what the merge takes from outside its own package.
// The Host/Identity source boundary is Entities' own, so the store builds it
// from the conflict-field resolver and no assembly names it.
type StoreDependencies struct {
	Postgres       dbport.DB
	Revisions      *revisions.Appender
	RecordEffects  RecordEffectsPort
	ConflictFields conflicts.FieldResolver
	Assessments    AssessmentEffectsPort
	Mentions       MentionEffectsPort
	Links          LinkEffectsPort
	Collaboration  collaboration.RecordChangedAppender
}

func NewStore(dependencies StoreDependencies) (*Store, error) {
	for _, dependency := range []struct {
		name  string
		value any
	}{
		{name: "Postgres", value: dependencies.Postgres},
		{name: "Revisions", value: dependencies.Revisions},
		{name: "RecordEffects", value: dependencies.RecordEffects},
		{name: "ConflictFields", value: dependencies.ConflictFields},
		{name: "Assessments", value: dependencies.Assessments},
		{name: "Mentions", value: dependencies.Mentions},
		{name: "Links", value: dependencies.Links},
		{name: "Collaboration", value: dependencies.Collaboration},
	} {
		if isNilStoreDependency(dependency.value) {
			return nil, fmt.Errorf("compose Merge store: %s is required", dependency.name)
		}
	}
	hostIdentity, err := hostidentity.NewMergeCapability(dependencies.ConflictFields)
	if err != nil {
		return nil, fmt.Errorf("compose Merge store: %w", err)
	}
	ports := newEntityStorePorts(dependencies.Postgres, dependencies.Revisions)
	ports.effects = dependencies.RecordEffects
	ports.assessments = dependencies.Assessments
	ports.mentions = entityMentionAdapter{store: dependencies.Mentions}
	ports.links = dependencies.Links
	ports.collaboration = dependencies.Collaboration
	return &Store{
		pool:           dependencies.Postgres,
		authStore:      authn.NewStore(dependencies.Postgres),
		incidentAccess: admission.NewChecker(dependencies.Postgres),
		hostIdentity:   hostIdentity,
		ports:          ports,
	}, nil
}

func isNilStoreDependency(dependency any) bool {
	if dependency == nil {
		return true
	}
	value := reflect.ValueOf(dependency)
	switch value.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return value.IsNil()
	default:
		return false
	}
}
