package hostidentity

import (
	"errors"
	"fmt"
	"reflect"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	"github.com/JochiRaider/cartulary/internal/modules/entities/projectionports"
	"github.com/JochiRaider/cartulary/internal/modules/incidents/admission"
	"github.com/JochiRaider/cartulary/internal/modules/links"
	"github.com/JochiRaider/cartulary/internal/modules/revisions"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

var (
	ErrInvalidCreateRequest       = errors.New("entities: invalid create request")
	ErrHostIdentityRecordNotFound = errors.New("entities: host/identity record not found")
)

type Store struct {
	*mutationCore
	pool              dbport.DB
	authStore         *authn.Store
	incidentAccess    *admission.Checker
	conflictTokens    conflicts.ConflictTokenCodec
	conflictSnapshots map[string]conflicts.RevisionSnapshotProjector
	keepSaved         conflicts.IdempotencyPort
	projectionReader  projectionports.QueryReader
}

type mutationCore struct {
	revisionAppender *revisions.Appender
	ports            entityStorePorts
	publications     collaboration.RecordChangedAppender
	conflictFields   conflicts.FieldResolver
	// partyLinks admits and applies party assignments with this owner's own
	// merged-entity facts.
	partyLinks *links.Store
}

type StoreDependencies struct {
	ConflictTokens         conflicts.ConflictTokenCodec
	ConflictFields         conflicts.FieldResolver
	Postgres               dbport.DB
	Revisions              *revisions.Appender
	ProjectionMutationRows projectionports.MutationRows
	ProjectionQueryReader  projectionports.QueryReader
	KeepSavedIdempotency   conflicts.IdempotencyPort
	Collaboration          collaboration.RecordChangedAppender
}

func NewStore(dependencies StoreDependencies) (*Store, error) {
	for _, dependency := range []struct {
		name  string
		value any
	}{
		{name: "Postgres", value: dependencies.Postgres},
		{name: "Revisions", value: dependencies.Revisions},
		{name: "ProjectionMutationRows", value: dependencies.ProjectionMutationRows},
		{name: "ProjectionQueryReader", value: dependencies.ProjectionQueryReader},
		{name: "KeepSavedIdempotency", value: dependencies.KeepSavedIdempotency},
		{name: "ConflictFields", value: dependencies.ConflictFields},
		{name: "Collaboration", value: dependencies.Collaboration},
	} {
		if isNilStoreDependency(dependency.value) {
			return nil, fmt.Errorf("compose Host/Identity store: %s is required", dependency.name)
		}
	}
	if reflect.ValueOf(dependencies.ConflictTokens).IsZero() {
		return nil, fmt.Errorf("compose Host/Identity store: ConflictTokens is required")
	}
	snapshots, err := newEntityConflictSnapshotProjectors()
	if err != nil {
		return nil, err
	}
	core, err := newMutationCore(dependencies.Revisions, dependencies.ProjectionMutationRows, dependencies.Collaboration, dependencies.ConflictFields)
	if err != nil {
		return nil, fmt.Errorf("compose Host/Identity store: %w", err)
	}
	return &Store{
		conflictTokens: dependencies.ConflictTokens, conflictSnapshots: snapshots,
		mutationCore:     core,
		pool:             dependencies.Postgres,
		authStore:        authn.NewStore(dependencies.Postgres),
		incidentAccess:   admission.NewChecker(dependencies.Postgres),
		keepSaved:        dependencies.KeepSavedIdempotency,
		projectionReader: dependencies.ProjectionQueryReader,
	}, nil
}

func newMutationCore(appender *revisions.Appender, projectionRows projectionports.MutationRows, publications collaboration.RecordChangedAppender, conflictFields conflicts.FieldResolver) (*mutationCore, error) {
	partyLinks, err := links.NewStore(NewSourceFacts())
	if err != nil {
		return nil, err
	}
	return &mutationCore{
		revisionAppender: appender,
		ports:            newEntityStorePorts(appender, projectionRows),
		publications:     publications,
		conflictFields:   conflictFields,
		partyLinks:       partyLinks,
	}, nil
}

func (core *mutationCore) revisionFacts(viewSchemaID string, before, after map[string]any) ([]revisions.RevisionConflictFact, error) {
	return entityWritableValueFacts(core.conflictFields, viewSchemaID, before, after)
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
