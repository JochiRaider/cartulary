package revisions

import (
	"context"
	"errors"
	"fmt"
	"reflect"
	"time"

	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
)

var errInvalidCommandServiceDependency = errors.New("revisions: invalid command service dependency")

type CommandServiceDependencies struct {
	Transactions                TransactionRunner
	Authorization               CommandAuthorizer
	Idempotency                 IdempotencyPort
	ImportedAttributionResolver ImportedAttributionResolver
	Projections                 ProjectionRefresher
	ProjectionDependencies      []ProjectionDependencyReader
	LiveRecords                 LiveRecordReader
	ConflictFields              conflicts.FieldResolver
	DeleteRestoreSources        *DeleteRestoreSourceCatalog
	TargetSemantics             *TargetSemanticsCatalog
	Appender                    *Appender
	RecordEnvelopes             RecordEnvelopePort
	RecordPublications          RecordPublicationPort
	Clock                       func() time.Time
}

type CommandService struct {
	commands *commandStore
	history  *historyStore
	now      func() time.Time
}

func NewCommandService(dependencies CommandServiceDependencies) (*CommandService, error) {
	checks := []struct {
		name  string
		value any
	}{
		{name: "transactions", value: dependencies.Transactions},
		{name: "authorization", value: dependencies.Authorization},
		{name: "idempotency", value: dependencies.Idempotency},
		{name: "imported attribution resolver", value: dependencies.ImportedAttributionResolver},
		{name: "projection services", value: dependencies.Projections},
		{name: "live record reader", value: dependencies.LiveRecords},
		{name: "conflict fields", value: dependencies.ConflictFields},
		{name: "delete/restore sources", value: dependencies.DeleteRestoreSources},
		{name: "target semantics", value: dependencies.TargetSemantics},
		{name: "appender", value: dependencies.Appender},
		{name: "record envelopes", value: dependencies.RecordEnvelopes},
		{name: "record publications", value: dependencies.RecordPublications},
		{name: "clock", value: dependencies.Clock},
	}
	for _, check := range checks {
		if nilDependency(check.value) {
			return nil, fmt.Errorf("%w: %s", errInvalidCommandServiceDependency, check.name)
		}
	}
	if len(dependencies.ProjectionDependencies) == 0 {
		return nil, fmt.Errorf("%w: projection dependencies", errInvalidCommandServiceDependency)
	}
	for _, reader := range dependencies.ProjectionDependencies {
		if nilDependency(reader) {
			return nil, fmt.Errorf("%w: projection dependency reader", errInvalidCommandServiceDependency)
		}
	}
	store := &commandStore{
		projectionDependencies: append([]ProjectionDependencyReader(nil), dependencies.ProjectionDependencies...),
		transactions:           dependencies.Transactions,
		appender:               dependencies.Appender,
		envelopes:              dependencies.RecordEnvelopes,
		authorization:          dependencies.Authorization,
		idempotency:            dependencies.Idempotency,
		projections:            dependencies.Projections,
		liveRecords:            dependencies.LiveRecords,
		conflictFields:         dependencies.ConflictFields,
		deleteRestoreSources:   dependencies.DeleteRestoreSources,
		targetSemantics:        dependencies.TargetSemantics,
		recordPublications:     dependencies.RecordPublications,
		importedAttributions:   dependencies.ImportedAttributionResolver,
	}
	return &CommandService{
		commands: store,
		history:  newHistoryStore(dependencies.Transactions, dependencies.RecordEnvelopes, dependencies.ImportedAttributionResolver, store),
		now:      dependencies.Clock,
	}, nil
}

func (s *CommandService) GetHistory(ctx context.Context, query HistoryQuery) (HistoryResult, error) {
	if err := query.validate(); err != nil {
		return HistoryResult{}, err
	}
	record, err := s.history.GetHistoryRecord(ctx, query.RecordID)
	if err != nil {
		return HistoryResult{}, err
	}
	return s.history.ListRecordHistory(ctx, record, query)
}

func (s *CommandService) RollbackRecord(ctx context.Context, command RollbackCommand) (RollbackReceipt, error) {
	command.effectiveAt = s.now().UTC()
	return s.commands.RollbackRecord(ctx, command)
}

func (s *CommandService) SoftDeleteRecord(ctx context.Context, command DeleteRestoreCommand) (DeleteRestoreReceipt, error) {
	command.effectiveAt = s.now().UTC()
	return s.commands.SoftDeleteRecord(ctx, command)
}

func (s *CommandService) RestoreRecord(ctx context.Context, command DeleteRestoreCommand) (DeleteRestoreReceipt, error) {
	command.effectiveAt = s.now().UTC()
	return s.commands.RestoreRecord(ctx, command)
}

// nilDependency is the module's one nil-dependency check: a nil interface or a
// typed nil of any nillable kind. Constructors and provider catalogs reject
// both.
func nilDependency(value any) bool {
	if value == nil {
		return true
	}
	reflected := reflect.ValueOf(value)
	switch reflected.Kind() {
	case reflect.Chan, reflect.Func, reflect.Interface, reflect.Map, reflect.Pointer, reflect.Slice:
		return reflected.IsNil()
	default:
		return false
	}
}
