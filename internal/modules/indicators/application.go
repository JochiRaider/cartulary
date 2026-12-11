package indicators

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/JochiRaider/cartulary/internal/modules/collaboration"
	indicatorprojection "github.com/JochiRaider/cartulary/internal/modules/indicators/workbookprojection"
	"github.com/JochiRaider/cartulary/internal/modules/records"
	recordenvelope "github.com/JochiRaider/cartulary/internal/modules/records/enveloperead"
	"github.com/JochiRaider/cartulary/internal/modules/reference_data"
	"github.com/JochiRaider/cartulary/internal/modules/revisions/conflicts"
	"github.com/JochiRaider/cartulary/internal/platform/authn"
	"github.com/JochiRaider/cartulary/internal/platform/postgres/dbport"
)

type Application struct {
	registry        reference_data.RegistryAssignments
	pool            dbport.DB
	idempotency     IdempotencyPort
	incidentState   IncidentStatePort
	recordEnvelopes RecordEnvelopePort
	revisions       RevisionPort
	publications    collaboration.RecordChangedAppender
	projections     indicatorprojection.Rows
	sourceText      SourceTextPort
	conflictFields  conflicts.FieldResolver
	now             func() time.Time
}

type IdempotencyPort interface {
	GetRouteIdempotencyTx(context.Context, pgx.Tx, authn.RouteIdempotencyKey) (authn.RouteIdempotencyRecord, error)
	GetRouteIdempotency(context.Context, authn.RouteIdempotencyKey) (authn.RouteIdempotencyRecord, error)
	InsertRouteIdempotencyPayload(context.Context, pgx.Tx, authn.RouteIdempotencyKey, []byte, int, any) error
}

type RecordEnvelopePort interface {
	InsertTx(context.Context, pgx.Tx, records.InsertParams) (uuid.UUID, error)
	LoadEnvelopesTx(context.Context, pgx.Tx, []uuid.UUID, bool) (map[uuid.UUID]recordenvelope.Envelope, error)
	AdvanceVersionTx(context.Context, pgx.Tx, uuid.UUID, uuid.UUID, time.Time) (int64, error)
}

type IncidentStatePort interface {
	RequireOpenTx(context.Context, pgx.Tx, uuid.UUID) error
}

type ApplicationDependencies struct {
	ReferencePacks  reference_data.RegistryAssignments
	Postgres        dbport.DB
	Idempotency     IdempotencyPort
	IncidentState   IncidentStatePort
	Revisions       RevisionPort
	Collaboration   collaboration.RecordChangedAppender
	RecordEnvelopes RecordEnvelopePort
	Projections     indicatorprojection.Rows
	SourceText      SourceTextPort
	ConflictFields  conflicts.FieldResolver
	Clock           func() time.Time
}

func NewApplication(dependencies ApplicationDependencies) (*Application, error) {
	checks := []struct {
		name  string
		value any
	}{
		{name: "Postgres", value: dependencies.Postgres},
		{name: "ReferencePacks", value: dependencies.ReferencePacks},
		{name: "Idempotency", value: dependencies.Idempotency},
		{name: "IncidentState", value: dependencies.IncidentState},
		{name: "Revisions", value: dependencies.Revisions},
		{name: "Collaboration", value: dependencies.Collaboration},
		{name: "RecordEnvelopes", value: dependencies.RecordEnvelopes},
		{name: "Projections", value: dependencies.Projections},
		{name: "SourceText", value: dependencies.SourceText},
		{name: "ConflictFields", value: dependencies.ConflictFields},
		{name: "Clock", value: dependencies.Clock},
	}
	for _, check := range checks {
		if nilApplicationDependency(check.value) {
			return nil, fmt.Errorf("compose Indicators application: %s is required", check.name)
		}
	}
	return &Application{
		pool:            dependencies.Postgres,
		registry:        dependencies.ReferencePacks,
		idempotency:     dependencies.Idempotency,
		incidentState:   dependencies.IncidentState,
		recordEnvelopes: dependencies.RecordEnvelopes,
		revisions:       dependencies.Revisions,
		publications:    dependencies.Collaboration,
		projections:     dependencies.Projections,
		sourceText:      dependencies.SourceText,
		conflictFields:  dependencies.ConflictFields,
		now:             dependencies.Clock,
	}, nil
}

func nilApplicationDependency(dependency any) bool {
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

func (s *Application) refreshProjectionRowTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) error {
	return s.projections.RefreshIndicatorTx(ctx, tx, recordID)
}

func (s *Application) loadProjectionRowTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	return s.projections.LoadIndicatorTx(ctx, tx, recordID)
}

func (s *Application) refreshAndLoadProjectionRowTx(ctx context.Context, tx pgx.Tx, recordID uuid.UUID) (map[string]any, error) {
	if err := s.refreshProjectionRowTx(ctx, tx, recordID); err != nil {
		return nil, err
	}
	return s.loadProjectionRowTx(ctx, tx, recordID)
}
